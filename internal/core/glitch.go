package core

import (
	"math"
	"math/rand"
)

type GlitchConfig struct {
	Duration    float64 // Total transition seconds
	Intensity   float32 // 0.2 .. 1.0
	SwitchPoint float64 // 0..1 progress where source swaps to target
}

func DefaultGlitchConfig() GlitchConfig {
	return GlitchConfig{
		Duration:    1.8,
		Intensity:   0.80,
		SwitchPoint: 0.55,
	}
}

// BadSignalTransition simulates authentic Discord/Zoom/Meet poor-connection lag:
// choppy FPS stutter -> freeze -> soft low-res blur + blocky pixelation -> stepped bitrate recovery.
type BadSignalTransition struct {
	cfg        GlitchConfig
	startTime  float64
	lastUpdate float64
	active     bool
	held       Frame
	prevHeld   Frame
	rng        *rand.Rand
}

func NewBadSignalTransition(cfg GlitchConfig) *BadSignalTransition {
	return &BadSignalTransition{
		cfg: cfg,
		rng: rand.New(rand.NewSource(42)),
	}
}

func (g *BadSignalTransition) SetConfig(cfg GlitchConfig) { g.cfg = cfg }
func (g *BadSignalTransition) Config() GlitchConfig       { return g.cfg }
func (g *BadSignalTransition) Active() bool               { return g.active }
func (g *BadSignalTransition) StartTime() float64         { return g.startTime }

func (g *BadSignalTransition) Start(nowSec float64) {
	g.startTime = nowSec
	g.lastUpdate = nowSec
	g.held = Frame{}
	g.prevHeld = Frame{}
	g.active = true
	g.rng = rand.New(rand.NewSource(int64(nowSec*1000) ^ 0x517cc1b7))
}

func (g *BadSignalTransition) Cancel() {
	g.active = false
	g.held = Frame{}
	g.prevHeld = Frame{}
}

func (g *BadSignalTransition) Progress(nowSec float64) float64 {
	if !g.active {
		return 1.0
	}
	dur := g.cfg.Duration
	if dur < 0.2 {
		dur = 0.2
	}
	p := (nowSec - g.startTime) / dur
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}

func (g *BadSignalTransition) ShouldUseTarget(nowSec float64) bool {
	return g.Progress(nowSec) >= g.cfg.SwitchPoint
}

// Process renders one frame of realistic stuttering + blurry + pixelated webcam lag.
func (g *BadSignalTransition) Process(src, dst Frame, nowSec float64) (Frame, bool) {
	p := g.Progress(nowSec)
	if p >= 1.0 {
		g.active = false
		g.held = Frame{}
		g.prevHeld = Frame{}
		return dst, true
	}

	base := src
	if p >= g.cfg.SwitchPoint {
		base = dst
	}
	inten := g.cfg.Intensity
	if inten < 0.2 {
		inten = 0.2
	} else if inten > 1.0 {
		inten = 1.0
	}

	// Phase 1 (0.00 - 0.30): Camera starts stuttering (drops to ~4-6 FPS) and softening/blurring
	if p < 0.30 {
		stutterDt := 0.14 + 0.12*float64(inten)
		if g.held.Empty() || (nowSec-g.lastUpdate) >= stutterDt {
			g.prevHeld = g.held
			g.held = base.Clone()
			g.lastUpdate = nowSec
		}
		t := float32(p / 0.30)
		blurAmt := (0.25 + 0.45*t) * inten
		pixelAmt := (0.15 + 0.40*t) * inten
		return applyLagBlurPixelate(g.held, blurAmt, pixelAmt, g.rng), false
	}

	// Phase 2 (0.30 - 0.68): Connection stalls/freezes, heavily blurred + blocky pixelated
	if p < 0.68 {
		// Hold frozen on source until SwitchPoint, then grab one heavily blurred/pixelated target frame
		swappedNow := p >= g.cfg.SwitchPoint && (nowSec-g.lastUpdate) > 0.24
		if g.held.Empty() || swappedNow {
			g.prevHeld = g.held
			g.held = base.Clone()
			g.lastUpdate = nowSec
		}
		// Subtle ghost blend right at the swap so there's no harsh snap
		frameToDegrade := g.held
		if p >= g.cfg.SwitchPoint && !g.prevHeld.Empty() && p < g.cfg.SwitchPoint+0.08 {
			blendAlpha := float32((p - g.cfg.SwitchPoint) / 0.08)
			frameToDegrade = BlendFrames(g.prevHeld, g.held, blendAlpha)
		}
		peak := float32(1.0 - math.Abs(p-0.50)/0.30)
		blurAmt := float32(math.Min(1.0, float64((0.72+0.28*peak)*inten)))
		pixelAmt := float32(math.Min(1.0, float64((0.70+0.30*peak)*inten)))
		return applyLagBlurPixelate(frameToDegrade, blurAmt, pixelAmt, g.rng), false
	}

	// Phase 3 (0.68 - 1.00): Bitrate recovering in choppy steps (blurry/pixelated -> sharp live)
	rec := float32((p - 0.68) / 0.32) // 0 -> 1
	// Quantize recovery into 3 distinct WebRTC quality steps so it feels like real bandwidth recovery
	stepped := float32(1.0) - float32(math.Floor(float64(rec*3.5))/3.5)
	if stepped < 0.08 {
		return base, false
	}
	stutterDt := float64(stepped) * (0.16 * float64(inten))
	if g.held.Empty() || (nowSec-g.lastUpdate) >= stutterDt {
		g.held = base.Clone()
		g.lastUpdate = nowSec
	}
	blurAmt := stepped * 0.78 * inten
	pixelAmt := stepped * 0.72 * inten
	return applyLagBlurPixelate(g.held, blurAmt, pixelAmt, g.rng), false
}

// applyLagBlurPixelate combines:
// 1. Bilinear downscale + bilinear upscale (authentic low-res webcam blur)
// 2. Macroblock pixelation + subtle 8x8 block compression noise (authentic WebRTC low-bitrate break-up)
func applyLagBlurPixelate(in Frame, blurAmt, pixelAmt float32, rng *rand.Rand) Frame {
	w, h := in.Width, in.Height
	if w <= 0 || h <= 0 {
		return in
	}

	// Step 1: Soft low-res blur via downscale + bilinear upscale
	scale := 1.0 - 0.86*blurAmt
	if scale < 0.08 {
		scale = 0.08
	}
	sw := int(float32(w) * scale)
	sh := int(float32(h) * scale)
	if sw < 28 {
		sw = 28
	}
	if sh < 16 {
		sh = 16
	}

	small := resizeAreaDown(in, sw, sh)
	blurred := resizeBilinearUp(small, w, h)

	// Step 2: Blocky macroblock pixelation (mix 65% blocky + 35% soft blur so it looks blurry AND pixelated)
	block := int(2 + pixelAmt*16.0)
	if block < 2 {
		return blurred
	}
	quant := int(1 + pixelAmt*18.0)
	if quant < 1 {
		quant = 1
	}

	out := NewFrame(w, h)
	src := blurred.Data
	dst := out.Data

	for by := 0; by < h; by += block {
		bh := block
		if by+bh > h {
			bh = h - by
		}
		cy := by + bh/2
		for bx := 0; bx < w; bx += block {
			bw := block
			if bx+bw > w {
				bw = w - bx
			}
			cx := bx + bw/2
			cIdx := (cy*w + cx) * 3

			// Macroblock color with slight DCT quantization + tiny luma jitter
			jitter := 0
			if pixelAmt > 0.45 && rng.Intn(5) == 0 {
				jitter = rng.Intn(13) - 6
			}
			mb := int(clampU8((int(src[cIdx])/quant)*quant + jitter))
			mg := int(clampU8((int(src[cIdx+1])/quant)*quant + jitter))
			mr := int(clampU8((int(src[cIdx+2])/quant)*quant + jitter))

			// Blend macroblock (65%) with bilinear blurred pixel (35%) for genuine WebRTC blurry-blocky look
			for y := by; y < by+bh; y++ {
				rowOff := (y*w + bx) * 3
				for x := 0; x < bw; x++ {
					p := rowOff + x*3
					dst[p] = byte((mb*166 + int(src[p])*90) >> 8)
					dst[p+1] = byte((mg*166 + int(src[p+1])*90) >> 8)
					dst[p+2] = byte((mr*166 + int(src[p+2])*90) >> 8)
				}
			}
		}
	}
	return out
}

func resizeAreaDown(in Frame, dw, dh int) Frame {
	out := NewFrame(dw, dh)
	sw, sh := in.Width, in.Height
	src, dst := in.Data, out.Data
	for y := 0; y < dh; y++ {
		y0 := (y * sh) / dh
		y1 := ((y + 1) * sh) / dh
		if y1 <= y0 {
			y1 = y0 + 1
		}
		if y1 > sh {
			y1 = sh
		}
		for x := 0; x < dw; x++ {
			x0 := (x * sw) / dw
			x1 := ((x + 1) * sw) / dw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if x1 > sw {
				x1 = sw
			}
			var sb, sg, sr, cnt int
			for sy := y0; sy < y1; sy++ {
				row := sy * sw * 3
				for sx := x0; sx < x1; sx++ {
					i := row + sx*3
					sb += int(src[i])
					sg += int(src[i+1])
					sr += int(src[i+2])
					cnt++
				}
			}
			if cnt == 0 {
				cnt = 1
			}
			di := (y*dw + x) * 3
			dst[di] = byte(sb / cnt)
			dst[di+1] = byte(sg / cnt)
			dst[di+2] = byte(sr / cnt)
		}
	}
	return out
}

func resizeBilinearUp(in Frame, dw, dh int) Frame {
	out := NewFrame(dw, dh)
	sw, sh := in.Width, in.Height
	src, dst := in.Data, out.Data

	xScale := float32(sw-1) / float32(max(1, dw-1))
	yScale := float32(sh-1) / float32(max(1, dh-1))

	for y := 0; y < dh; y++ {
		fy := float32(y) * yScale
		y0 := int(fy)
		y1 := y0 + 1
		if y1 >= sh {
			y1 = sh - 1
		}
		wy := int((fy - float32(y0)) * 256)
		iwy := 256 - wy
		row0 := y0 * sw * 3
		row1 := y1 * sw * 3
		dRow := y * dw * 3

		for x := 0; x < dw; x++ {
			fx := float32(x) * xScale
			x0 := int(fx)
			x1 := x0 + 1
			if x1 >= sw {
				x1 = sw - 1
			}
			wx := int((fx - float32(x0)) * 256)
			iwx := 256 - wx

			i00 := row0 + x0*3
			i01 := row0 + x1*3
			i10 := row1 + x0*3
			i11 := row1 + x1*3
			di := dRow + x*3

			for c := 0; c < 3; c++ {
				top := (int(src[i00+c])*iwx + int(src[i01+c])*wx) >> 8
				bot := (int(src[i10+c])*iwx + int(src[i11+c])*wx) >> 8
				dst[di+c] = byte((top*iwy + bot*wy) >> 8)
			}
		}
	}
	return out
}
