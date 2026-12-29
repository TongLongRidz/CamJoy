package core

import "math"

type LoopResult struct {
	Frames          []Frame
	StartIndex      int
	EndIndex        int
	SeamScore       float32
	CrossfadeFrames int
}

const (
	thumbW    = 48
	thumbH    = 27
	thumbSize = thumbW * thumbH
)

func makeGrayThumb(f Frame, dst []float32) {
	w, h := f.Width, f.Height
	src := f.Data
	for ty := 0; ty < thumbH; ty++ {
		sy := (ty * h) / thumbH
		rowOff := sy * w * 3
		for tx := 0; tx < thumbW; tx++ {
			sx := (tx * w) / thumbW
			idx := rowOff + sx*3
			dst[ty*thumbW+tx] = 0.114*float32(src[idx]) + 0.587*float32(src[idx+1]) + 0.299*float32(src[idx+2])
		}
	}
}

func thumbMAE(a, b []float32) float32 {
	var acc float32
	for i := 0; i < thumbSize; i++ {
		d := a[i] - b[i]
		if d < 0 {
			d = -d
		}
		acc += d
	}
	return acc / float32(thumbSize)
}

// BuildSmartLoop prepares a clean clip for seamless Ping-Pong (Forward -> Reverse -> Forward) playback.
// It trims shaky button-press edges and picks the calmest (lowest-motion) turnaround frames
// near the start and end so reversing direction looks completely natural.
func BuildSmartLoop(raw []Frame, fps float32, minLoopSec float32, _ float32) LoopResult {
	n := len(raw)
	if n == 0 {
		return LoopResult{}
	}
	if n < 6 {
		out := make([]Frame, n)
		for i := range raw {
			out[i] = raw[i].Clone()
		}
		return LoopResult{Frames: out, StartIndex: 0, EndIndex: n - 1}
	}

	thumbs := make([]float32, n*thumbSize)
	for i := 0; i < n; i++ {
		makeGrayThumb(raw[i], thumbs[i*thumbSize:(i+1)*thumbSize])
	}

	// Compute frame-to-frame motion energy so we can pick calm turnaround points
	motion := make([]float32, n)
	for i := 1; i < n; i++ {
		motion[i] = thumbMAE(
			thumbs[(i-1)*thumbSize:i*thumbSize],
			thumbs[i*thumbSize:(i+1)*thumbSize],
		)
	}
	motion[0] = motion[1]

	// Trim ~0.35s from the very start/end (when user presses F8 or prepares to stand up) if clip is long enough
	edgeTrim := int(fps * 0.35)
	if edgeTrim > n/8 {
		edgeTrim = n / 8
	}
	searchWindow := int(fps * 1.2)
	if searchWindow > n/4 {
		searchWindow = n / 4
	}
	if searchWindow < 2 {
		searchWindow = 2
	}

	// Find calmest start frame in [edgeTrim .. edgeTrim+searchWindow]
	bestStart := edgeTrim
	bestStartMotion := float32(math.MaxFloat32)
	startMax := edgeTrim + searchWindow
	if startMax >= n/2 {
		startMax = n/2 - 1
	}
	for i := edgeTrim; i <= startMax; i++ {
		if motion[i] < bestStartMotion {
			bestStartMotion = motion[i]
			bestStart = i
		}
	}

	// Find calmest end frame in [n-1-edgeTrim-searchWindow .. n-1-edgeTrim]
	endMax := n - 1 - edgeTrim
	endMin := endMax - searchWindow
	minEnd := bestStart + max(4, int(fps*minLoopSec))
	if minEnd > endMax {
		minEnd = bestStart + max(4, n/2)
	}
	if endMin < minEnd {
		endMin = minEnd
	}
	if endMin > endMax {
		endMin = endMax
	}

	bestEnd := endMax
	bestEndMotion := float32(math.MaxFloat32)
	for j := endMin; j <= endMax; j++ {
		if motion[j] < bestEndMotion {
			bestEndMotion = motion[j]
			bestEnd = j
		}
	}

	if bestEnd <= bestStart+2 {
		bestStart = 0
		bestEnd = n - 1
	}

	loopLen := bestEnd - bestStart + 1
	frames := make([]Frame, loopLen)
	for i := 0; i < loopLen; i++ {
		frames[i] = raw[bestStart+i].Clone()
	}

	return LoopResult{
		Frames:          frames,
		StartIndex:      bestStart,
		EndIndex:        bestEnd,
		SeamScore:       (bestStartMotion + bestEndMotion) * 0.5,
		CrossfadeFrames: 0,
	}
}
