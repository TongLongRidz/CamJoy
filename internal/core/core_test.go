package core

import (
	"bytes"
	"math"
	"testing"
	"time"
)

func makeSyntheticClip(n, w, h int) []Frame {
	frames := make([]Frame, n)
	for i := 0; i < n; i++ {
		f := NewFrame(w, h)
		f.Fill(35, 38, 45)
		cx := w/2 + int(22.0*math.Sin(2.0*math.Pi*float64(i)/60.0))
		cy := h/2 + int(6.0*math.Cos(2.0*math.Pi*float64(i)/60.0))
		for y := cy - 28; y <= cy+28; y++ {
			if y < 0 || y >= h {
				continue
			}
			for x := cx - 28; x <= cx+28; x++ {
				if x < 0 || x >= w {
					continue
				}
				dx, dy := x-cx, y-cy
				if dx*dx+dy*dy <= 28*28 {
					idx := (y*w + x) * 3
					f.Data[idx] = 175
					f.Data[idx+1] = 195
					f.Data[idx+2] = 225
				}
			}
		}
		frames[i] = f
	}
	return frames
}

func TestSmartLoopPingPongTurnarounds(t *testing.T) {
	clip := makeSyntheticClip(120, 320, 180)
	res := BuildSmartLoop(clip, 30.0, 1.5, 0.3)
	if len(res.Frames) < 45 {
		t.Fatalf("expected >=45 loop frames, got %d", len(res.Frames))
	}
	if res.EndIndex <= res.StartIndex {
		t.Fatalf("invalid range [%d..%d]", res.StartIndex, res.EndIndex)
	}
}

func TestPingPongPlaybackOrder(t *testing.T) {
	eng := NewCameraEngine(false)
	frames := make([]Frame, 4)
	for i := 0; i < 4; i++ {
		f := NewFrame(8, 8)
		f.Fill(byte(i*50), byte(i*50), byte(i*50))
		frames[i] = f
	}
	eng.loopResult = LoopResult{Frames: frames}
	eng.loopCursor = 0
	eng.loopDir = 1
	eng.state = StateLooping

	// Expected sequence: 0, 1, 2, 3, 2, 1, 0, 1, 2
	want := []byte{0, 50, 100, 150, 100, 50, 0, 50, 100}
	dummy := NewFrame(8, 8)
	for step, w := range want {
		out := eng.StepFrame(dummy, float64(step)*0.033)
		if out.Data[0] != w {
			t.Fatalf("step %d: expected %d, got %d", step, w, out.Data[0])
		}
	}
}

func TestBadSignalTransition(t *testing.T) {
	fx := NewBadSignalTransition(GlitchConfig{Duration: 1.0, Intensity: 0.8, SwitchPoint: 0.55})
	src := NewFrame(320, 180)
	dst := NewFrame(320, 180)
	src.Fill(20, 180, 20)
	dst.Fill(200, 40, 40)

	fx.Start(100.0)
	if _, done := fx.Process(src, dst, 100.15); done {
		t.Fatal("should not finish at 0.15")
	}
	if _, done := fx.Process(src, dst, 100.50); done {
		t.Fatal("should not finish at 0.50")
	}
	if _, done := fx.Process(src, dst, 100.85); done {
		t.Fatal("should not finish at 0.85")
	}
	if !fx.ShouldUseTarget(100.85) {
		t.Fatal("expected target after switch point")
	}
	out, done := fx.Process(src, dst, 101.05)
	if !done || fx.Active() {
		t.Fatal("expected transition to complete")
	}
	if !bytes.Equal(out.Data, dst.Data) {
		t.Fatal("expected final frame to equal destination")
	}
}

func TestCameraEngineStateMachine(t *testing.T) {
	eng := NewCameraEngine(false)
	eng.SetRecordDuration(0.4)
	eng.SetGlitch(0.5, 0.7)
	clip := makeSyntheticClip(30, 320, 180)

	if eng.GetStatus().State != StateLive {
		t.Fatal("expected initial LIVE state")
	}
	if !eng.StartRecordLoop(true, 10.0) {
		t.Fatal("failed to start recording")
	}
	for i := 0; i < 15; i++ {
		eng.StepFrame(clip[i%len(clip)], 10.0+float64(i)*0.033)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if eng.GetStatus().State == StateTransitionToLoop {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if eng.GetStatus().State != StateTransitionToLoop {
		t.Fatalf("expected StateTransitionToLoop, got %v", eng.GetStatus().State)
	}

	tStart := eng.TransitionStartTime()
	eng.StepFrame(clip[0], tStart+0.60)
	if eng.GetStatus().State != StateLooping {
		t.Fatalf("expected StateLooping, got %v", eng.GetStatus().State)
	}

	if !eng.ReturnToLive(20.0) {
		t.Fatal("failed to trigger ReturnToLive")
	}
	eng.StepFrame(clip[5], 20.60)
	if eng.GetStatus().State != StateLive {
		t.Fatalf("expected StateLive, got %v", eng.GetStatus().State)
	}
}
