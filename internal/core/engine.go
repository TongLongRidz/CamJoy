package core

import (
	"runtime"
	"sync"
	"time"
)

type EngineState int

const (
	StateLive EngineState = iota
	StateRecording
	StateBuildingLoop
	StateTransitionToLoop
	StateLooping
	StateTransitionToLive
)

type EngineStatus struct {
	State           EngineState
	CameraConnected bool
	CameraError     string
	VCamActive      bool
	VCamInfo        string
	HasLoop         bool
	LoopFrames      int
	LoopDurationSec float32
	LoopSeamScore   float32
	RecordProgress  float32
	FPS             float32
	Width           int
	Height          int
}

var startEpoch = time.Now()

func MonotonicSeconds() float64 {
	return time.Since(startEpoch).Seconds()
}

type CameraEngine struct {
	mu          sync.Mutex
	enableVCam  bool
	cameraIndex int
	targetFPS   int
	width       int
	height      int

	stopCh chan struct{}
	doneCh chan struct{}

	state                  EngineState
	recordDuration         float64
	recordStart            float64
	autoSwitchAfterRecord  bool
	recordBuf              []Frame
	loopResult             LoopResult
	loopCursor             int
	loopDir                int // +1 forward, -1 reverse (ping-pong)
	transition             *BadSignalTransition
	latestLive             Frame
	latestOutput           Frame
	frameSeq               uint64
	cameras                []CameraInfo
	camConnected           bool
	camError               string
	vcamActive             bool
	vcamInfo               string
	measuredFPS            float32
}

func NewCameraEngine(enableVCam bool) *CameraEngine {
	return &CameraEngine{
		enableVCam:     enableVCam,
		targetFPS:      30,
		width:          1280,
		height:         720,
		state:          StateLive,
		recordDuration: 8.0,
		transition:     NewBadSignalTransition(DefaultGlitchConfig()),
		vcamInfo:       "Initializing...",
		measuredFPS:    30.0,
	}
}

func (e *CameraEngine) Start(cameraIndex int) {
	e.Stop()
	e.mu.Lock()
	e.cameraIndex = cameraIndex
	e.stopCh = make(chan struct{})
	e.doneCh = make(chan struct{})
	stopCh := e.stopCh
	doneCh := e.doneCh
	e.mu.Unlock()

	go e.runLoop(stopCh, doneCh)
}

func (e *CameraEngine) Stop() {
	e.mu.Lock()
	stopCh := e.stopCh
	doneCh := e.doneCh
	e.stopCh = nil
	e.doneCh = nil
	e.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	if doneCh != nil {
		<-doneCh
	}
}

func (e *CameraEngine) SwitchCamera(newIdx int) {
	e.Stop()
	e.mu.Lock()
	e.state = StateLive
	e.recordBuf = nil
	e.transition.Cancel()
	e.mu.Unlock()
	e.Start(newIdx)
}

func (e *CameraEngine) SetRecordDuration(sec float64) {
	if sec < 0.3 {
		sec = 0.3
	} else if sec > 25.0 {
		sec = 25.0
	}
	e.mu.Lock()
	e.recordDuration = sec
	e.mu.Unlock()
}

func (e *CameraEngine) SetGlitch(duration float64, intensity float32) {
	e.mu.Lock()
	cfg := e.transition.Config()
	cfg.Duration = duration
	cfg.Intensity = intensity
	e.transition.SetConfig(cfg)
	e.mu.Unlock()
}

func (e *CameraEngine) StartRecordLoop(autoSwitch bool, nowOverride float64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.state == StateRecording || e.state == StateBuildingLoop {
		return false
	}
	now := nowOverride
	if now < 0 {
		now = MonotonicSeconds()
	}
	e.recordBuf = nil
	e.recordStart = now
	e.autoSwitchAfterRecord = autoSwitch
	e.transition.Cancel()
	e.state = StateRecording
	return true
}

func (e *CameraEngine) SwitchToLoop(nowOverride float64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.loopResult.Frames) == 0 {
		return false
	}
	if e.state == StateLooping || e.state == StateTransitionToLoop {
		return false
	}
	now := nowOverride
	if now < 0 {
		now = MonotonicSeconds()
	}
	e.loopCursor = 0
	e.loopDir = 1
	e.transition.Start(now)
	e.state = StateTransitionToLoop
	return true
}

func (e *CameraEngine) ReturnToLive(nowOverride float64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.state == StateLive || e.state == StateTransitionToLive {
		return false
	}
	if e.state == StateRecording {
		e.recordBuf = nil
		e.state = StateLive
		return true
	}
	now := nowOverride
	if now < 0 {
		now = MonotonicSeconds()
	}
	e.transition.Start(now)
	e.state = StateTransitionToLive
	return true
}

func (e *CameraEngine) ToggleLoopOrRecord() {
	e.mu.Lock()
	st := e.state
	hasLoop := len(e.loopResult.Frames) > 0
	e.mu.Unlock()

	if st == StateLooping {
		e.ReturnToLive(-1)
	} else if st == StateLive {
		if hasLoop {
			e.SwitchToLoop(-1)
		} else {
			e.StartRecordLoop(true, -1)
		}
	}
}

func (e *CameraEngine) TransitionStartTime() float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.transition.StartTime()
}

func (e *CameraEngine) nextLoopFrameLocked(fallback Frame) Frame {
	n := len(e.loopResult.Frames)
	if n == 0 {
		return fallback
	}
	if n == 1 {
		return e.loopResult.Frames[0]
	}
	if e.loopDir == 0 {
		e.loopDir = 1
	}
	if e.loopCursor < 0 {
		e.loopCursor = 0
	} else if e.loopCursor >= n {
		e.loopCursor = n - 1
	}

	f := e.loopResult.Frames[e.loopCursor]

	// Ping-pong step: 0 -> 1 -> ... -> n-1 -> n-2 -> ... -> 0 -> 1 ...
	next := e.loopCursor + e.loopDir
	if next >= n {
		e.loopDir = -1
		next = n - 2
	} else if next < 0 {
		e.loopDir = 1
		next = 1
	}
	e.loopCursor = next
	return f
}

func (e *CameraEngine) StepFrame(live Frame, nowSec float64) Frame {
	e.mu.Lock()
	defer e.mu.Unlock()

	var out Frame
	switch e.state {
	case StateLive:
		out = live

	case StateRecording:
		e.recordBuf = append(e.recordBuf, live.Clone())
		out = live
		if (nowSec - e.recordStart) >= e.recordDuration {
			captured := e.recordBuf
			e.recordBuf = nil
			autoSw := e.autoSwitchAfterRecord
			fpsEst := e.measuredFPS
			if fpsEst < 10 {
				fpsEst = 30
			}
			e.state = StateBuildingLoop
			go func() {
				res := BuildSmartLoop(captured, fpsEst, 3.0, 0.45)
				e.mu.Lock()
				e.loopResult = res
				e.loopCursor = 0
				e.loopDir = 1
				if autoSw && len(res.Frames) > 0 {
					e.transition.Start(MonotonicSeconds())
					e.state = StateTransitionToLoop
				} else {
					e.state = StateLive
				}
				e.mu.Unlock()
			}()
		}

	case StateBuildingLoop:
		out = live

	case StateTransitionToLoop:
		lf := e.nextLoopFrameLocked(live)
		var done bool
		out, done = e.transition.Process(live, lf, nowSec)
		if done {
			e.state = StateLooping
		}

	case StateLooping:
		out = e.nextLoopFrameLocked(live)

	case StateTransitionToLive:
		lf := e.nextLoopFrameLocked(live)
		var done bool
		out, done = e.transition.Process(lf, live, nowSec)
		if done {
			e.state = StateLive
		}
	}

	e.latestLive = live
	e.latestOutput = out
	e.frameSeq++
	return out
}

func (e *CameraEngine) GetPreviews() (Frame, Frame, uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.latestLive, e.latestOutput, e.frameSeq
}

func (e *CameraEngine) GetCameras() []CameraInfo {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]CameraInfo, len(e.cameras))
	copy(out, e.cameras)
	return out
}

func (e *CameraEngine) GetStatus() EngineStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	hasLoop := len(e.loopResult.Frames) > 0
	var loopDur float32
	if hasLoop && e.measuredFPS > 0 {
		loopDur = float32(len(e.loopResult.Frames)) / e.measuredFPS
	}
	var prog float32
	if e.state == StateRecording && e.recordDuration > 0 {
		p := (MonotonicSeconds() - e.recordStart) / e.recordDuration
		if p < 0 {
			p = 0
		} else if p > 1 {
			p = 1
		}
		prog = float32(p)
	} else if e.state == StateLooping {
		prog = 1.0
	}
	return EngineStatus{
		State:           e.state,
		CameraConnected: e.camConnected,
		CameraError:     e.camError,
		VCamActive:      e.vcamActive,
		VCamInfo:        e.vcamInfo,
		HasLoop:         hasLoop,
		LoopFrames:      len(e.loopResult.Frames),
		LoopDurationSec: loopDur,
		LoopSeamScore:   e.loopResult.SeamScore,
		RecordProgress:  prog,
		FPS:             e.measuredFPS,
		Width:           e.width,
		Height:          e.height,
	}
}

func (e *CameraEngine) runLoop(stopCh, doneCh chan struct{}) {
	defer close(doneCh)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	mfInit()
	defer mfShutdown()

	// Enumerate cameras on the single Media Foundation thread (avoids COM/MF races with UI thread)
	cams := enumerateCamerasInMF()
	e.mu.Lock()
	e.cameras = cams
	camIdx := e.cameraIndex
	enableVCam := e.enableVCam
	targetFPS := e.targetFPS
	e.mu.Unlock()

	var cap WebcamCapture

	ok := cap.Open(camIdx, 1280, 720)
	w, h := 640, 360
	if ok {
		w, h = cap.Width(), cap.Height()
	}

	e.mu.Lock()
	e.camConnected = ok
	if !ok {
		e.camError = "ไม่พบกล้องเว็บแคม หรือถูกแอปอื่นใช้งานอยู่"
	} else {
		e.camError = ""
	}
	e.width = w
	e.height = h
	e.mu.Unlock()

	var vcam ObsVirtualCam
	if enableVCam {
		vok := vcam.Open(w, h, targetFPS)
		e.mu.Lock()
		e.vcamActive = vok
		if vok {
			e.vcamInfo = "OBS Virtual Camera (Active)"
		} else {
			e.vcamInfo = "Preview Only (" + vcam.Error() + ")"
		}
		e.mu.Unlock()
	}
	defer vcam.Close()
	defer cap.Close()

	frameInterval := time.Second / time.Duration(targetFPS)
	fpsCnt := 0
	fpsT0 := MonotonicSeconds()
	consecutiveFails := 0
	lastRetry := time.Now()

	for {
		select {
		case <-stopCh:
			return
		default:
		}

		t0 := time.Now()
		nowSec := MonotonicSeconds()

		var live Frame
		gotRealFrame := false
		if ok {
			if f, rok := cap.Read(); rok && !f.Empty() {
				live = f
				gotRealFrame = true
				if consecutiveFails > 0 {
					consecutiveFails = 0
					e.mu.Lock()
					e.camConnected = true
					e.camError = ""
					e.mu.Unlock()
				}
			} else {
				consecutiveFails++
				if consecutiveFails >= 8 && time.Since(lastRetry) >= 1500*time.Millisecond {
					lastRetry = time.Now()
					e.mu.Lock()
					e.camConnected = false
					if cap.LastHR() == 0xC00D3704 {
						e.camError = "กล้องถูกแอปอื่นใช้งานอยู่ — ปิดแอปกล้องอื่นแล้วรอสักครู่..."
					} else {
						e.camError = "กำลังเชื่อมต่อกล้องใหม่..."
					}
					e.mu.Unlock()
					cap.Close()
					ok = cap.Open(camIdx, 1280, 720)
				}
			}
		} else if time.Since(lastRetry) >= 1500*time.Millisecond {
			lastRetry = time.Now()
			ok = cap.Open(camIdx, 1280, 720)
			if ok {
				w, h = cap.Width(), cap.Height()
				e.mu.Lock()
				e.camConnected = true
				e.camError = ""
				e.width = w
				e.height = h
				e.mu.Unlock()
				if enableVCam && !vcam.Active() {
					if vcam.Open(w, h, targetFPS) {
						e.mu.Lock()
						e.vcamActive = true
						e.vcamInfo = "OBS Virtual Camera (Active)"
						e.mu.Unlock()
					}
				}
			}
		}

		if gotRealFrame {
			out := e.StepFrame(live, nowSec)
			if vcam.Active() {
				vcam.Send(out)
			}
			fpsCnt++
		}

		if dt := MonotonicSeconds() - fpsT0; dt >= 1.0 {
			e.mu.Lock()
			e.measuredFPS = float32(float64(fpsCnt) / dt)
			e.mu.Unlock()
			fpsCnt = 0
			fpsT0 = MonotonicSeconds()
		}

		if spent := time.Since(t0); spent < frameInterval {
			time.Sleep(frameInterval - spent)
		}
	}
}
