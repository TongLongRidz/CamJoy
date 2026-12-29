# CamJoy

Ultra-lightweight (~1.9 MB) standalone Windows virtual camera app that records a **Ping-Pong Smart Sitting Loop** (Forward → Reverse → Forward) and transitions seamlessly between your live webcam and loop using a realistic **Discord/Zoom bad-signal lag effect** (stutter, freeze, soft blur & macroblock pixelation).

## Features
- **Zero External Dependencies:** Pure Go (`CGO_ENABLED=0`, 100% standard library) calling Windows Media Foundation, Win32/GDI, and OBS Virtual Camera shared memory directly — no Python, OpenCV, Electron, or .NET runtime required.
- **Ping-Pong Smart Loop:** Trims shaky button-press edges and picks the calmest start/end turnaround frames, then plays Forward → Reverse → Forward seamlessly without jump cuts.
- **Realistic Bad-Signal Transition:** Simulates genuine poor-connection webcam lag (FPS stutter → freeze → low-res bilinear blur + blocky pixelation → stepped bitrate recovery) when switching `Live ↔ Loop`.
- **Ultra-Minimal Icon UI:** Full-bleed video preview with a floating 4-icon bottom dock, embedded `IBM Plex Sans Thai` font, DPI scaling, optional corner PiP monitor, and global hotkeys (`F8` / `F9`).
- **Low CPU / Zero-Alloc Capture Loop:** Reusable 2-slot frame ring buffer + cached GDI backbuffer + native `NV12`/`YUY2` capture.

## Usage with Discord / Zoom / Google Meet / OBS
1. Install **OBS Studio** once (you do **not** need to keep OBS open — CamJoy writes directly to the `OBS Virtual Camera` shared-memory driver).
2. Run `CamJoy.exe`. When the top-right status dot turns green, `OBS Virtual Camera` is live.
3. In **Discord / Zoom / Meet / Teams**, select **`OBS Virtual Camera`** as your camera.
4. **Controls & Global Hotkeys** (work even while Discord/Zoom is focused):
   - **`F8`** (Purple Record icon): Record sitting loop (8s default while staying live) → glitch → enter Ping-Pong Loop.
   - **`F9`** (Green Camera / Loop icon): Glitch back to Live Camera (or reuse your saved loop).
   - **PiP icon**: Toggle private real-webcam corner monitor.
   - **Sliders icon**: Change camera, loop duration (`6s–15s`), or lag intensity.

## Build from Source (Windows)
Requires Go 1.24+:
```powershell
.\build.bat
```
Or manually:
```powershell
$env:CGO_ENABLED="0"
go test -v ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o CamJoy.exe ./cmd/camjoy
```
