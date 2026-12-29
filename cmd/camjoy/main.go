package main

import (
	_ "embed"
	"fmt"
	"math"
	"runtime"
	"syscall"
	"unsafe"

	"camjoy/internal/core"
)

//go:embed fonts/IBMPlexSansThai-Regular.ttf
var fontRegularTTF []byte

//go:embed fonts/IBMPlexSansThai-Bold.ttf
var fontBoldTTF []byte

var (
	modUser32 = syscall.NewLazyDLL("user32.dll")
	modGdi32  = syscall.NewLazyDLL("gdi32.dll")
	modDwmAPI = syscall.NewLazyDLL("dwmapi.dll")

	procSetProcessDPIAware = modUser32.NewProc("SetProcessDPIAware")
	procGetDpiForWindow    = modUser32.NewProc("GetDpiForWindow")
	procRegisterClassExW   = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW    = modUser32.NewProc("CreateWindowExW")
	procShowWindow         = modUser32.NewProc("ShowWindow")
	procUpdateWindow       = modUser32.NewProc("UpdateWindow")
	procGetMessageW        = modUser32.NewProc("GetMessageW")
	procTranslateMessage   = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW   = modUser32.NewProc("DispatchMessageW")
	procDefWindowProcW     = modUser32.NewProc("DefWindowProcW")
	procPostQuitMessage    = modUser32.NewProc("PostQuitMessage")
	procLoadCursorW        = modUser32.NewProc("LoadCursorW")
	procSetCursor          = modUser32.NewProc("SetCursor")
	procBeginPaint         = modUser32.NewProc("BeginPaint")
	procEndPaint           = modUser32.NewProc("EndPaint")
	procGetClientRect      = modUser32.NewProc("GetClientRect")
	procInvalidateRect     = modUser32.NewProc("InvalidateRect")
	procFillRect           = modUser32.NewProc("FillRect")
	procDrawTextW          = modUser32.NewProc("DrawTextW")
	procMoveWindow         = modUser32.NewProc("MoveWindow")
	procSendMessageW       = modUser32.NewProc("SendMessageW")
	procSetTimer           = modUser32.NewProc("SetTimer")
	procKillTimer          = modUser32.NewProc("KillTimer")
	procRegisterHotKey     = modUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey   = modUser32.NewProc("UnregisterHotKey")
	procTrackMouseEvent    = modUser32.NewProc("TrackMouseEvent")

	procCreateCompatibleDC     = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
	procDeleteDC               = modGdi32.NewProc("DeleteDC")
	procBitBlt                 = modGdi32.NewProc("BitBlt")
	procCreateSolidBrush       = modGdi32.NewProc("CreateSolidBrush")
	procCreatePen              = modGdi32.NewProc("CreatePen")
	procRoundRect              = modGdi32.NewProc("RoundRect")
	procEllipse                = modGdi32.NewProc("Ellipse")
	procMoveToEx               = modGdi32.NewProc("MoveToEx")
	procLineTo                 = modGdi32.NewProc("LineTo")
	procPolygon                = modGdi32.NewProc("Polygon")
	procGetStockObject         = modGdi32.NewProc("GetStockObject")
	procSetBkMode              = modGdi32.NewProc("SetBkMode")
	procSetTextColor           = modGdi32.NewProc("SetTextColor")
	procCreateFontW            = modGdi32.NewProc("CreateFontW")
	procAddFontMemResourceEx   = modGdi32.NewProc("AddFontMemResourceEx")
	procRemoveFontMemResEx     = modGdi32.NewProc("RemoveFontMemResourceEx")
	procSetStretchBltMode      = modGdi32.NewProc("SetStretchBltMode")
	procStretchDIBits          = modGdi32.NewProc("StretchDIBits")

	procDwmSetWindowAttribute = modDwmAPI.NewProc("DwmSetWindowAttribute")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVScroll          = 0x00200000
	cbsDropdownList    = 0x0003
	cwUseDefault       = 0x80000000
	swHide             = 0
	swShow             = 5
	idcArrow           = 32512
	idcHand            = 32649

	wmCreate        = 0x0001
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmPaint         = 0x000F
	wmEraseBkgnd    = 0x0014
	wmGetMinMaxInfo = 0x0024
	wmSetFont       = 0x0030
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmMouseLeave    = 0x02A3
	wmHotKey        = 0x0312

	tmeLeave = 0x00000002

	cbnSelChange   = 1
	cbAddString    = 0x0143
	cbGetCurSel    = 0x0147
	cbResetContent = 0x014B
	cbSetCurSel    = 0x014E

	dtLeft       = 0x0000
	dtCenter     = 0x0001
	dtRight      = 0x0002
	dtVCenter    = 0x0004
	dtWordBreak  = 0x0010
	dtSingleLine = 0x0020

	transparent = 1
	nullBrush   = 5
	nullPen     = 8
	psSolid     = 0
	halftone    = 4
	srcCopy     = 0x00CC0020
	dibRGBColor = 0
	biRGB       = 0

	vkF8 = 0x77
	vkF9 = 0x78

	idComboCamera   = 1004
	idComboDuration = 1005
	idComboGlitch   = 1006

	hotkeyRecordLeave = 1
	hotkeyToggle      = 2
	timerUITick       = 1

	fontFamilyName = "IBM Plex Sans Thai"
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

type msgStruct struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	Hdc        uintptr
	Erase      int32
	RcPaint    rect
	Restore    int32
	IncUpdate  int32
	RgbReserve [32]byte
}

type minMaxInfo struct {
	Reserved     point
	MaxSize      point
	MaxPosition  point
	MinTrackSize point
	MaxTrackSize point
}

type trackMouseEventStruct struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

const (
	btnRecLeave = 1
	btnToggle   = 2
	btnPiP      = 3
	btnSettings = 4
)

type iconButton struct {
	id      int
	rc      rect
	bg      uintptr
	bgHover uintptr
	fg      uintptr
	tooltip string
	hotkey  string
	enabled bool
	active  bool
}

type appState struct {
	engine      *core.CameraEngine
	cameras     []core.CameraInfo
	hwnd        uintptr
	comboCam    uintptr
	comboDur    uintptr
	comboGlitch uintptr

	fontMemHandles []uintptr
	fontBadge      uintptr
	fontTip        uintptr
	fontKey        uintptr
	fontCombo      uintptr

	cursorArrow uintptr
	cursorHand  uintptr

	cachedLive    core.Frame
	cachedOut     core.Frame
	lastFrameSeq  uint64
	status        core.EngineStatus
	recSec        float64
	camerasLoaded bool

	// Cached GDI double-buffer (avoids recreating 4MB bitmap 30x/sec)
	memDC  uintptr
	memBmp uintptr
	memW   int32
	memH   int32

	showPiP      bool
	showSettings bool

	dpi           int32
	buttons       [4]iconButton
	hoverBtn      int
	pressedBtn    int
	trackingMouse bool
	clientW       int32
	clientH       int32
}

var app appState

func rgb(r, g, b byte) uintptr {
	return uintptr(r) | (uintptr(g) << 8) | (uintptr(b) << 16)
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func ptInRect(r rect, x, y int32) bool {
	return x >= r.Left && x <= r.Right && y >= r.Top && y <= r.Bottom
}

func dp(px int32) int32 {
	if app.dpi <= 0 {
		return px
	}
	return (px*app.dpi + 48) / 96
}

func loadEmbeddedFonts() {
	for _, data := range [][]byte{fontRegularTTF, fontBoldTTF} {
		if len(data) == 0 {
			continue
		}
		var count uint32
		h, _, _ := procAddFontMemResourceEx.Call(
			uintptr(unsafe.Pointer(&data[0])),
			uintptr(len(data)),
			0,
			uintptr(unsafe.Pointer(&count)),
		)
		if h != 0 {
			app.fontMemHandles = append(app.fontMemHandles, h)
		}
	}
}

func makeFont(pxHeight, weight int32) uintptr {
	h := -dp(pxHeight)
	face := u16(fontFamilyName)
	f, _, _ := procCreateFontW.Call(
		uintptr(h), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(face)),
	)
	runtime.KeepAlive(face)
	return f
}

func drawText(hdc uintptr, text string, r rect, flags uintptr) {
	u, err := syscall.UTF16FromString(text)
	if err != nil || len(u) <= 1 {
		return
	}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), flags)
	runtime.KeepAlive(u)
}

func fillRectColor(hdc uintptr, r rect, col uintptr) {
	br, _, _ := procCreateSolidBrush.Call(col)
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), br)
	procDeleteObject.Call(br)
}

func drawRoundBox(hdc uintptr, r rect, radius int32, fillCol, borderCol uintptr, borderWidth int32) {
	br, _, _ := procCreateSolidBrush.Call(fillCol)
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	var pen, oldPen uintptr
	if borderWidth > 0 {
		pen, _, _ = procCreatePen.Call(psSolid, uintptr(borderWidth), borderCol)
		oldPen, _, _ = procSelectObject.Call(hdc, pen)
	} else {
		np, _, _ := procGetStockObject.Call(nullPen)
		oldPen, _, _ = procSelectObject.Call(hdc, np)
	}
	rad := dp(radius)
	procRoundRect.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(rad), uintptr(rad))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldBr)
	procDeleteObject.Call(br)
	if pen != 0 {
		procDeleteObject.Call(pen)
	}
}

func drawCircle(hdc uintptr, cx, cy, r int32, col uintptr) {
	br, _, _ := procCreateSolidBrush.Call(col)
	np, _, _ := procGetStockObject.Call(nullPen)
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, np)
	procEllipse.Call(hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldBr)
	procDeleteObject.Call(br)
}

func drawRing(hdc uintptr, cx, cy, r, width int32, col uintptr) {
	nb, _, _ := procGetStockObject.Call(nullBrush)
	pen, _, _ := procCreatePen.Call(psSolid, uintptr(width), col)
	oldBr, _, _ := procSelectObject.Call(hdc, nb)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procEllipse.Call(hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldBr)
	procDeleteObject.Call(pen)
}

func drawLine(hdc uintptr, x1, y1, x2, y2, width int32, col uintptr) {
	pen, _, _ := procCreatePen.Call(psSolid, uintptr(width), col)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procMoveToEx.Call(hdc, uintptr(x1), uintptr(y1), 0)
	procLineTo.Call(hdc, uintptr(x2), uintptr(y2))
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(pen)
}

// ---------------- Clean Vector Icons ----------------

func drawIconRecord(hdc uintptr, cx, cy int32, col uintptr) {
	drawRing(hdc, cx, cy, dp(10), dp(2), col)
	drawCircle(hdc, cx, cy, dp(5), col)
}

func drawIconStop(hdc uintptr, cx, cy int32, col uintptr) {
	s := dp(7)
	drawRoundBox(hdc, rect{cx - s, cy - s, cx + s, cy + s}, 3, col, col, 0)
}

func drawIconCamera(hdc uintptr, cx, cy int32, col uintptr) {
	// Camera body
	bw, bh := dp(8), dp(6)
	drawRoundBox(hdc, rect{cx - bw - dp(2), cy - bh, cx + bw - dp(2), cy + bh}, 3, col, col, 0)
	// Lens triangle
	pts := [3]point{
		{cx + bw - dp(3), cy},
		{cx + bw + dp(5), cy - dp(5)},
		{cx + bw + dp(5), cy + dp(5)},
	}
	br, _, _ := procCreateSolidBrush.Call(col)
	np, _, _ := procGetStockObject.Call(nullPen)
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, np)
	procPolygon.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), 3)
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldBr)
	procDeleteObject.Call(br)
}

func drawIconLoop(hdc uintptr, cx, cy int32, col uintptr) {
	// Rounded loop rectangle with two arrowheads
	w, h := dp(9), dp(6)
	pw := dp(2)
	// Top bar -> right arrow
	drawLine(hdc, cx-w, cy-h, cx+w-dp(2), cy-h, pw, col)
	drawLine(hdc, cx-w, cy-h, cx-w, cy-dp(1), pw, col)
	drawLine(hdc, cx+w-dp(5), cy-h-dp(3), cx+w, cy-h, pw, col)
	drawLine(hdc, cx+w-dp(5), cy-h+dp(3), cx+w, cy-h, pw, col)
	// Bottom bar -> left arrow
	drawLine(hdc, cx+w, cy+h, cx-w+dp(2), cy+h, pw, col)
	drawLine(hdc, cx+w, cy+h, cx+w, cy+dp(1), pw, col)
	drawLine(hdc, cx-w+dp(5), cy+h-dp(3), cx-w, cy+h, pw, col)
	drawLine(hdc, cx-w+dp(5), cy+h+dp(3), cx-w, cy+h, pw, col)
}

func drawIconPiP(hdc uintptr, cx, cy int32, col uintptr) {
	w, h := dp(10), dp(7)
	nb, _, _ := procGetStockObject.Call(nullBrush)
	pen, _, _ := procCreatePen.Call(psSolid, uintptr(dp(2)), col)
	oldBr, _, _ := procSelectObject.Call(hdc, nb)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procRoundRect.Call(hdc, uintptr(cx-w), uintptr(cy-h), uintptr(cx+w), uintptr(cy+h), uintptr(dp(3)), uintptr(dp(3)))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldBr)
	procDeleteObject.Call(pen)
	// Inner mini rectangle
	drawRoundBox(hdc, rect{cx + dp(1), cy, cx + w - dp(3), cy + h - dp(3)}, 2, col, col, 0)
}

func drawIconSliders(hdc uintptr, cx, cy int32, col uintptr) {
	w := dp(9)
	pw := dp(2)
	ys := [3]int32{cy - dp(6), cy, cy + dp(6)}
	kx := [3]int32{cx - dp(3), cx + dp(4), cx - dp(1)}
	for i := 0; i < 3; i++ {
		drawLine(hdc, cx-w, ys[i], cx+w, ys[i], pw, col)
		drawCircle(hdc, kx[i], ys[i], dp(3), col)
	}
}

func stateAccentAndTag(st core.EngineState) (uintptr, string) {
	switch st {
	case core.StateLive:
		return rgb(34, 197, 94), "LIVE"
	case core.StateRecording:
		rem := math.Max(0, app.recSec*(1.0-float64(app.status.RecordProgress)))
		return rgb(239, 68, 68), fmt.Sprintf("REC %.1fs", rem)
	case core.StateBuildingLoop:
		return rgb(234, 179, 8), "LOOP..."
	case core.StateTransitionToLoop, core.StateTransitionToLive:
		return rgb(245, 158, 11), "LAG"
	case core.StateLooping:
		return rgb(139, 92, 246), "LOOP"
	default:
		return rgb(100, 116, 139), "IDLE"
	}
}

func settingsBoxRect(cw, ch int32) rect {
	w := dp(250)
	h := dp(132)
	dockTop := ch - dp(80)
	left := (cw - w) / 2
	return rect{left, dockTop - h - dp(12), left + w, dockTop - dp(12)}
}

func layoutSettingsCombos(cw, ch int32) {
	if app.comboCam == 0 {
		return
	}
	if !app.showSettings {
		procShowWindow.Call(app.comboCam, swHide)
		procShowWindow.Call(app.comboDur, swHide)
		procShowWindow.Call(app.comboGlitch, swHide)
		return
	}
	box := settingsBoxRect(cw, ch)
	cbX := box.Left + dp(14)
	cbW := (box.Right - box.Left) - dp(28)
	procMoveWindow.Call(app.comboCam, uintptr(cbX), uintptr(box.Top+dp(14)), uintptr(cbW), uintptr(dp(160)), 1)
	procMoveWindow.Call(app.comboDur, uintptr(cbX), uintptr(box.Top+dp(52)), uintptr(cbW), uintptr(dp(160)), 1)
	procMoveWindow.Call(app.comboGlitch, uintptr(cbX), uintptr(box.Top+dp(90)), uintptr(cbW), uintptr(dp(160)), 1)
	procShowWindow.Call(app.comboCam, swShow)
	procShowWindow.Call(app.comboDur, swShow)
	procShowWindow.Call(app.comboGlitch, swShow)
}

func updateButtons(cw, ch int32) {
	app.clientW = cw
	app.clientH = ch

	btnSz := dp(48)
	gap := dp(14)
	totalW := btnSz*4 + gap*3
	startX := (cw - totalW) / 2
	topY := ch - dp(72)

	st := app.status.State
	hasLoop := app.status.HasLoop

	// 1. Record & Step Away [F8]
	b1 := iconButton{
		id:      btnRecLeave,
		rc:      rect{startX, topY, startX + btnSz, topY + btnSz},
		fg:      rgb(255, 255, 255),
		hotkey:  "F8",
		enabled: st == core.StateLive || st == core.StateRecording,
	}
	if st == core.StateRecording {
		b1.bg = rgb(220, 38, 38)
		b1.bgHover = rgb(239, 68, 68)
		b1.tooltip = "ยกเลิกการอัด"
	} else if st == core.StateLive {
		b1.bg = rgb(124, 58, 237)
		b1.bgHover = rgb(139, 92, 246)
		b1.tooltip = "อัดลูปแล้วลุก [F8]"
	} else {
		b1.bg = rgb(36, 44, 58)
		b1.bgHover = b1.bg
		b1.fg = rgb(100, 116, 139)
		b1.tooltip = "อัดลูป [F8]"
	}

	// 2. Toggle Loop <-> Live [F9]
	x2 := startX + btnSz + gap
	b2 := iconButton{
		id:      btnToggle,
		rc:      rect{x2, topY, x2 + btnSz, topY + btnSz},
		fg:      rgb(255, 255, 255),
		hotkey:  "F9",
		enabled: st == core.StateLooping || (st == core.StateLive && hasLoop),
	}
	if st == core.StateLooping {
		b2.bg = rgb(22, 163, 74)
		b2.bgHover = rgb(34, 197, 94)
		b2.tooltip = "กลับมากล้องจริง [F9]"
	} else if st == core.StateLive && hasLoop {
		b2.bg = rgb(51, 65, 85)
		b2.bgHover = rgb(71, 85, 105)
		b2.tooltip = "ใช้ลูปเดิม [F9]"
	} else {
		b2.bg = rgb(36, 44, 58)
		b2.bgHover = b2.bg
		b2.fg = rgb(100, 116, 139)
		b2.tooltip = "สลับลูป [F9]"
	}

	// 3. PiP real webcam monitor toggle
	x3 := x2 + btnSz + gap
	b3 := iconButton{
		id:      btnPiP,
		rc:      rect{x3, topY, x3 + btnSz, topY + btnSz},
		bg:      rgb(38, 48, 64),
		bgHover: rgb(56, 69, 90),
		fg:      rgb(226, 232, 240),
		tooltip: "กล้องจริงมุมจอ",
		enabled: true,
		active:  app.showPiP,
	}
	if app.showPiP {
		b3.bg = rgb(59, 130, 246)
		b3.bgHover = rgb(96, 165, 250)
		b3.fg = rgb(255, 255, 255)
	}

	// 4. Settings popover toggle
	x4 := x3 + btnSz + gap
	b4 := iconButton{
		id:      btnSettings,
		rc:      rect{x4, topY, x4 + btnSz, topY + btnSz},
		bg:      rgb(38, 48, 64),
		bgHover: rgb(56, 69, 90),
		fg:      rgb(226, 232, 240),
		tooltip: "ตั้งค่า",
		enabled: true,
		active:  app.showSettings,
	}
	if app.showSettings {
		b4.bg = rgb(71, 85, 105)
		b4.bgHover = rgb(100, 116, 139)
		b4.fg = rgb(255, 255, 255)
	}

	app.buttons = [4]iconButton{b1, b2, b3, b4}
}

func drawFrameInBox(hdc uintptr, f core.Frame, box rect, borderCol uintptr, borderW int32, emptyMsg string) {
	drawRoundBox(hdc, box, 14, rgb(10, 14, 22), borderCol, borderW)

	if f.Empty() {
		if emptyMsg != "" {
			procSetBkMode.Call(hdc, transparent)
			procSelectObject.Call(hdc, app.fontTip)
			procSetTextColor.Call(hdc, rgb(203, 213, 225))
			drawText(hdc, emptyMsg, box, dtCenter|dtVCenter|dtSingleLine)
		}
		return
	}

	pad := dp(3)
	availW := int(box.Right-box.Left) - int(pad*2)
	availH := int(box.Bottom-box.Top) - int(pad*2)
	if availW <= 0 || availH <= 0 {
		return
	}
	sx := float64(availW) / float64(f.Width)
	sy := float64(availH) / float64(f.Height)
	sc := sx
	if sy < sc {
		sc = sy
	}
	dw := max(1, int(float64(f.Width)*sc))
	dh := max(1, int(float64(f.Height)*sc))
	dx := int(box.Left) + int(pad) + (availW-dw)/2
	dy := int(box.Top) + int(pad) + (availH-dh)/2

	var bmi bitmapInfo
	bmi.Header.Size = uint32(unsafe.Sizeof(bitmapInfoHeader{}))
	bmi.Header.Width = int32(f.Width)
	bmi.Header.Height = -int32(f.Height)
	bmi.Header.Planes = 1
	bmi.Header.BitCount = 24
	bmi.Header.Compression = biRGB

	procSetStretchBltMode.Call(hdc, halftone)
	procStretchDIBits.Call(
		hdc,
		uintptr(dx), uintptr(dy), uintptr(dw), uintptr(dh),
		0, 0, uintptr(f.Width), uintptr(f.Height),
		uintptr(unsafe.Pointer(&f.Data[0])),
		uintptr(unsafe.Pointer(&bmi)),
		dibRGBColor,
		srcCopy,
	)
}

func ensureBackBuffer(hdc uintptr, cw, ch int32) uintptr {
	if app.memDC != 0 && app.memW == cw && app.memH == ch {
		return app.memDC
	}
	if app.memBmp != 0 {
		procDeleteObject.Call(app.memBmp)
		app.memBmp = 0
	}
	if app.memDC == 0 {
		app.memDC, _, _ = procCreateCompatibleDC.Call(hdc)
	}
	app.memBmp, _, _ = procCreateCompatibleBitmap.Call(hdc, uintptr(cw), uintptr(ch))
	procSelectObject.Call(app.memDC, app.memBmp)
	app.memW = cw
	app.memH = ch
	return app.memDC
}

func paintWindow(hwnd, hdc uintptr) {
	var rc rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	cw := rc.Right - rc.Left
	ch := rc.Bottom - rc.Top
	if cw <= 0 || ch <= 0 {
		return
	}
	updateButtons(cw, ch)

	mem := ensureBackBuffer(hdc, cw, ch)

	// Deep minimal canvas background
	fillRectColor(mem, rc, rgb(12, 16, 24))

	accent, tag := stateAccentAndTag(app.status.State)

	// Full-bleed video canvas
	m := dp(12)
	vidBox := rect{m, m, cw - m, ch - m}
	emptyMsg := "กำลังเชื่อมต่อกล้อง..."
	if app.status.CameraError != "" {
		emptyMsg = app.status.CameraError
	}
	drawFrameInBox(mem, app.cachedOut, vidBox, accent, dp(2), emptyMsg)

	// Top-left minimal status pill (dot + short tag)
	stPill := rect{vidBox.Left + dp(14), vidBox.Top + dp(14), vidBox.Left + dp(112), vidBox.Top + dp(42)}
	drawRoundBox(mem, stPill, 14, rgb(18, 24, 36), accent, dp(1))
	drawCircle(mem, stPill.Left+dp(14), (stPill.Top+stPill.Bottom)/2, dp(4), accent)
	procSetBkMode.Call(mem, transparent)
	procSelectObject.Call(mem, app.fontBadge)
	procSetTextColor.Call(mem, rgb(255, 255, 255))
	drawText(mem, tag, rect{stPill.Left + dp(24), stPill.Top, stPill.Right - dp(8), stPill.Bottom}, dtLeft|dtVCenter|dtSingleLine)

	// Top-right minimal Virtual Cam icon + FPS pill
	vcPill := rect{vidBox.Right - dp(104), vidBox.Top + dp(14), vidBox.Right - dp(14), vidBox.Top + dp(42)}
	vcCol := rgb(245, 158, 11)
	if app.status.VCamActive {
		vcCol = rgb(34, 197, 94)
	}
	drawRoundBox(mem, vcPill, 14, rgb(18, 24, 36), rgb(40, 50, 68), dp(1))
	drawCircle(mem, vcPill.Left+dp(14), (vcPill.Top+vcPill.Bottom)/2, dp(4), vcCol)
	procSelectObject.Call(mem, app.fontBadge)
	procSetTextColor.Call(mem, rgb(226, 232, 240))
	drawText(mem, fmt.Sprintf("%.0f FPS", app.status.FPS), rect{vcPill.Left + dp(24), vcPill.Top, vcPill.Right - dp(10), vcPill.Bottom}, dtRight|dtVCenter|dtSingleLine)

	// Optional floating PiP (real webcam) in bottom-right corner
	if app.showPiP || app.status.State == core.StateLooping {
		pw := dp(196)
		ph := dp(112)
		pipBox := rect{vidBox.Right - pw - dp(14), vidBox.Bottom - ph - dp(18), vidBox.Right - dp(14), vidBox.Bottom - dp(18)}
		drawFrameInBox(mem, app.cachedLive, pipBox, rgb(71, 85, 105), dp(2), "")
	}

	// Recording progress line along bottom edge of video
	if app.status.State == core.StateRecording && app.status.RecordProgress > 0 {
		barW := int32(float32(vidBox.Right-vidBox.Left-dp(16)) * min(float32(1.0), app.status.RecordProgress))
		if barW > dp(4) {
			drawRoundBox(mem, rect{vidBox.Left + dp(8), vidBox.Bottom - dp(8), vidBox.Left + dp(8) + barW, vidBox.Bottom - dp(4)}, 2, accent, accent, 0)
		}
	}

	// Floating Settings Popover Card (only visible when Settings icon is toggled)
	if app.showSettings {
		sbox := settingsBoxRect(cw, ch)
		drawRoundBox(mem, sbox, 14, rgb(20, 27, 40), rgb(56, 70, 92), dp(1))
	}

	// Floating Bottom-Center Icon Dock
	bFirst := app.buttons[0].rc
	bLast := app.buttons[len(app.buttons)-1].rc
	dock := rect{bFirst.Left - dp(14), bFirst.Top - dp(10), bLast.Right + dp(14), bLast.Bottom + dp(10)}
	drawRoundBox(mem, dock, 22, rgb(18, 24, 36), rgb(48, 60, 82), dp(1))

	// Draw icon buttons
	for _, b := range app.buttons {
		col := b.bg
		if b.enabled && app.hoverBtn == b.id && app.pressedBtn != b.id {
			col = b.bgHover
		}
		drawRoundBox(mem, b.rc, 24, col, col, 0)

		cx := (b.rc.Left + b.rc.Right) / 2
		cy := (b.rc.Top + b.rc.Bottom) / 2
		switch b.id {
		case btnRecLeave:
			if app.status.State == core.StateRecording {
				drawIconStop(mem, cx, cy, b.fg)
			} else {
				drawIconRecord(mem, cx, cy, b.fg)
			}
		case btnToggle:
			if app.status.State == core.StateLooping {
				drawIconCamera(mem, cx, cy, b.fg)
			} else {
				drawIconLoop(mem, cx, cy, b.fg)
			}
		case btnPiP:
			drawIconPiP(mem, cx, cy, b.fg)
		case btnSettings:
			drawIconSliders(mem, cx, cy, b.fg)
		}

		// Hover tooltip pill above hovered icon
		if app.hoverBtn == b.id && !app.showSettings && b.tooltip != "" {
			tw := dp(156)
			th := dp(28)
			tr := rect{cx - tw/2, dock.Top - th - dp(8), cx + tw/2, dock.Top - dp(8)}
			drawRoundBox(mem, tr, 10, rgb(15, 21, 32), rgb(60, 74, 98), dp(1))
			procSelectObject.Call(mem, app.fontTip)
			procSetTextColor.Call(mem, rgb(248, 250, 252))
			drawText(mem, b.tooltip, tr, dtCenter|dtVCenter|dtSingleLine)
		}
	}

	procBitBlt.Call(hdc, 0, 0, uintptr(cw), uintptr(ch), mem, 0, 0, srcCopy)
}

func addCombo(ctrl uintptr, items []string, sel int) {
	for _, s := range items {
		procSendMessageW.Call(ctrl, cbAddString, 0, uintptr(unsafe.Pointer(u16(s))))
	}
	procSendMessageW.Call(ctrl, cbSetCurSel, uintptr(sel), 0)
}

func hitTestButton(x, y int32) int {
	for _, b := range app.buttons {
		if b.enabled && ptInRect(b.rc, x, y) {
			return b.id
		}
	}
	return 0
}

func handleButtonClick(id int) {
	if app.engine == nil {
		return
	}
	switch id {
	case btnRecLeave:
		if app.status.State == core.StateRecording {
			app.engine.ReturnToLive(-1)
		} else {
			app.engine.StartRecordLoop(true, -1)
		}
	case btnToggle:
		app.engine.ToggleLoopOrRecord()
	case btnPiP:
		app.showPiP = !app.showPiP
	case btnSettings:
		app.showSettings = !app.showSettings
		layoutSettingsCombos(app.clientW, app.clientH)
	}
}

func wndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmCreate:
		dark := int32(1)
		procDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)

		app.dpi = 96
		if procGetDpiForWindow.Find() == nil {
			d, _, _ := procGetDpiForWindow.Call(hwnd)
			if d >= 72 && d <= 384 {
				app.dpi = int32(d)
			}
		}

		loadEmbeddedFonts()
		app.recSec = 8.0
		app.fontBadge = makeFont(13, 700)
		app.fontTip = makeFont(13, 400)
		app.fontKey = makeFont(11, 700)
		app.fontCombo = makeFont(14, 400)

		app.cursorArrow, _, _ = procLoadCursorW.Call(0, idcArrow)
		app.cursorHand, _, _ = procLoadCursorW.Call(0, idcHand)

		// Settings dropdowns (hidden by default until gear icon clicked)
		app.comboCam, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("COMBOBOX"))), 0,
			wsChild|cbsDropdownList|wsVScroll, 0, 0, uintptr(dp(200)), uintptr(dp(160)), hwnd, idComboCamera, 0, 0)
		app.comboDur, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("COMBOBOX"))), 0,
			wsChild|cbsDropdownList, 0, 0, uintptr(dp(200)), uintptr(dp(160)), hwnd, idComboDuration, 0, 0)
		app.comboGlitch, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("COMBOBOX"))), 0,
			wsChild|cbsDropdownList, 0, 0, uintptr(dp(200)), uintptr(dp(160)), hwnd, idComboGlitch, 0, 0)

		for _, c := range []uintptr{app.comboCam, app.comboDur, app.comboGlitch} {
			procSendMessageW.Call(c, wmSetFont, app.fontCombo, 1)
		}

		app.engine = core.NewCameraEngine(true)
		app.engine.Start(0)

		addCombo(app.comboCam, []string{"กำลังค้นหากล้อง..."}, 0)
		addCombo(app.comboDur, []string{"ลูป 6 วิ", "ลูป 8 วิ (แนะนำ)", "ลูป 12 วิ", "ลูป 15 วิ"}, 1)
		addCombo(app.comboGlitch, []string{"กระตุกเบา (1.2 วิ)", "เบลอแตกสมจริง (1.8 วิ)", "ค้างหนัก (2.4 วิ)"}, 1)

		procRegisterHotKey.Call(hwnd, hotkeyRecordLeave, 0, vkF8)
		procRegisterHotKey.Call(hwnd, hotkeyToggle, 0, vkF9)

		procSetTimer.Call(hwnd, timerUITick, 33, 0)
		return 0

	case wmSize:
		cw := int32(lp & 0xFFFF)
		ch := int32((lp >> 16) & 0xFFFF)
		updateButtons(cw, ch)
		layoutSettingsCombos(cw, ch)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmMouseMove:
		x := int32(int16(lp & 0xFFFF))
		y := int32(int16((lp >> 16) & 0xFFFF))
		if !app.trackingMouse {
			tme := trackMouseEventStruct{
				CbSize:    uint32(unsafe.Sizeof(trackMouseEventStruct{})),
				DwFlags:   tmeLeave,
				HwndTrack: hwnd,
			}
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			app.trackingMouse = true
		}
		hit := hitTestButton(x, y)
		if hit != app.hoverBtn {
			app.hoverBtn = hit
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		if hit != 0 {
			procSetCursor.Call(app.cursorHand)
		} else {
			procSetCursor.Call(app.cursorArrow)
		}
		return 0

	case wmMouseLeave:
		app.trackingMouse = false
		if app.hoverBtn != 0 || app.pressedBtn != 0 {
			app.hoverBtn = 0
			app.pressedBtn = 0
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case wmLButtonDown:
		x := int32(int16(lp & 0xFFFF))
		y := int32(int16((lp >> 16) & 0xFFFF))
		app.pressedBtn = hitTestButton(x, y)
		if app.pressedBtn == 0 && app.showSettings && !ptInRect(settingsBoxRect(app.clientW, app.clientH), x, y) {
			app.showSettings = false
			layoutSettingsCombos(app.clientW, app.clientH)
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmLButtonUp:
		x := int32(int16(lp & 0xFFFF))
		y := int32(int16((lp >> 16) & 0xFFFF))
		hit := hitTestButton(x, y)
		wasPressed := app.pressedBtn
		app.pressedBtn = 0
		if hit != 0 && hit == wasPressed {
			handleButtonClick(hit)
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmHotKey:
		if app.engine != nil {
			if wp == hotkeyRecordLeave {
				app.engine.StartRecordLoop(true, -1)
			} else if wp == hotkeyToggle {
				app.engine.ToggleLoopOrRecord()
			}
		}
		return 0

	case wmCommand:
		id := int(wp & 0xFFFF)
		code := int((wp >> 16) & 0xFFFF)
		if app.engine == nil {
			break
		}
		switch {
		case id == idComboCamera && code == cbnSelChange:
			sel, _, _ := procSendMessageW.Call(app.comboCam, cbGetCurSel, 0, 0)
			if int32(sel) >= 0 {
				app.engine.SwitchCamera(int(sel))
			}
		case id == idComboDuration && code == cbnSelChange:
			sel, _, _ := procSendMessageW.Call(app.comboDur, cbGetCurSel, 0, 0)
			durs := []float64{6.0, 8.0, 12.0, 15.0}
			if int(sel) >= 0 && int(sel) < len(durs) {
				app.recSec = durs[sel]
				app.engine.SetRecordDuration(durs[sel])
			}
		case id == idComboGlitch && code == cbnSelChange:
			sel, _, _ := procSendMessageW.Call(app.comboGlitch, cbGetCurSel, 0, 0)
			switch int(sel) {
			case 0:
				app.engine.SetGlitch(1.2, 0.55)
			case 1:
				app.engine.SetGlitch(1.8, 0.80)
			case 2:
				app.engine.SetGlitch(2.4, 1.00)
			}
		}
		return 0

	case wmTimer:
		if wp == timerUITick && app.engine != nil {
			needPaint := false
			if !app.camerasLoaded {
				cams := app.engine.GetCameras()
				if len(cams) > 0 {
					app.cameras = cams
					app.camerasLoaded = true
					procSendMessageW.Call(app.comboCam, cbResetContent, 0, 0)
					names := make([]string, 0, len(cams))
					for _, c := range cams {
						names = append(names, c.Name)
					}
					addCombo(app.comboCam, names, 0)
					needPaint = true
				}
			}
			live, out, seq := app.engine.GetPreviews()
			st := app.engine.GetStatus()
			if seq != app.lastFrameSeq || st != app.status {
				app.cachedLive = live
				app.cachedOut = out
				app.lastFrameSeq = seq
				app.status = st
				needPaint = true
			}
			if needPaint {
				procInvalidateRect.Call(hwnd, 0, 0)
			}
		}
		return 0

	case wmEraseBkgnd:
		return 1

	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		paintWindow(hwnd, hdc)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lp))
		mmi.MinTrackSize.X = dp(640)
		mmi.MinTrackSize.Y = dp(400)
		return 0

	case wmDestroy:
		procKillTimer.Call(hwnd, timerUITick)
		procUnregisterHotKey.Call(hwnd, hotkeyRecordLeave)
		procUnregisterHotKey.Call(hwnd, hotkeyToggle)
		if app.engine != nil {
			app.engine.Stop()
		}
		if app.memBmp != 0 {
			procDeleteObject.Call(app.memBmp)
		}
		if app.memDC != 0 {
			procDeleteDC.Call(app.memDC)
		}
		for _, f := range []uintptr{app.fontBadge, app.fontTip, app.fontKey, app.fontCombo} {
			if f != 0 {
				procDeleteObject.Call(f)
			}
		}
		for _, h := range app.fontMemHandles {
			procRemoveFontMemResEx.Call(h)
		}
		procPostQuitMessage.Call(0)
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
	return r
}

func main() {
	runtime.LockOSThread()
	procSetProcessDPIAware.Call()

	className := u16("CamJoyMinimalWindow")
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)

	wc := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		WndProc:   syscall.NewCallback(wndProc),
		Cursor:    cursor,
		ClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("CamJoy"))),
		wsOverlappedWindow,
		cwUseDefault, cwUseDefault, 860, 520,
		0, 0, 0, 0,
	)
	if hwnd == 0 {
		return
	}
	app.hwnd = hwnd
	if app.dpi > 96 {
		procMoveWindow.Call(hwnd, 100, 80, uintptr(dp(860)), uintptr(dp(520)), 1)
	}
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var m msgStruct
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
