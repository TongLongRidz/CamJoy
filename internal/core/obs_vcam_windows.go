package core

import (
	"encoding/binary"
	"syscall"
	"unsafe"
)

var (
	modKernel32          = syscall.NewLazyDLL("kernel32.dll")
	procCreateFileMapW   = modKernel32.NewProc("CreateFileMappingW")
	procMapViewOfFile    = modKernel32.NewProc("MapViewOfFile")
	procUnmapViewOfFile  = modKernel32.NewProc("UnmapViewOfFile")
	modAdvapi32          = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW    = modAdvapi32.NewProc("RegOpenKeyExW")
	procRegCloseKey      = modAdvapi32.NewProc("RegCloseKey")
)

const (
	pageReadWrite   = 0x04
	fileMapAll      = 0xF001F
	hkeyClassesRoot = uintptr(0x80000000)
	keyRead         = 0x20019

	obsFrameHeaderSize = 32
	obsStateStarting   = 1
	obsStateReady      = 2
	obsStateStopping   = 3
)

type obsQueueHeader struct {
	WriteIdx uint32
	ReadIdx  uint32
	State    uint32
	Offsets  [3]uint32
	Type     uint32
	CX       uint32
	CY       uint32
	Interval uint64
	Reserved [8]uint32
}

// ObsVirtualCam writes NV12 frames into the OBS Studio Virtual Camera shared-memory queue.
type ObsVirtualCam struct {
	mapping       syscall.Handle
	base          uintptr
	totalSize     uint32
	width         int
	height        int
	interval100ns uint64
	frameCount    uint64
	active        bool
	errMsg        string
}

func IsObsDriverInstalled() bool {
	subkey, _ := syscall.UTF16PtrFromString(`CLSID\{A3FCE0F5-3493-419F-958A-ABA1250EC20B}`)
	var hkey uintptr
	rc, _, _ := procRegOpenKeyExW.Call(hkeyClassesRoot, uintptr(unsafe.Pointer(subkey)), 0, keyRead, uintptr(unsafe.Pointer(&hkey)))
	if rc == 0 {
		procRegCloseKey.Call(hkey)
		return true
	}
	return false
}

func align32(v uint32) uint32 {
	return (v + 31) &^ 31
}

func (v *ObsVirtualCam) Open(width, height, fps int) bool {
	v.Close()
	if width <= 0 || height <= 0 || (width&1) != 0 || (height&1) != 0 {
		v.errMsg = "requires even width & height"
		return false
	}
	if !IsObsDriverInstalled() {
		v.errMsg = "install OBS Studio for Virtual Cam"
		return false
	}

	if fps < 1 {
		fps = 30
	}
	v.width = width
	v.height = height
	v.interval100ns = uint64(10000000 / fps)

	hdrSize := align32(uint32(unsafe.Sizeof(obsQueueHeader{})))
	nv12Size := uint32(width*height*3) / 2
	slotSize := align32(nv12Size + obsFrameHeaderSize)
	totalSize := hdrSize + slotSize*3

	namePtr, _ := syscall.UTF16PtrFromString("OBSVirtualCamVideo")
	h, _, _ := procCreateFileMapW.Call(
		uintptr(syscall.InvalidHandle),
		0,
		pageReadWrite,
		0,
		uintptr(totalSize),
		uintptr(unsafe.Pointer(namePtr)),
	)
	if h == 0 {
		v.errMsg = "CreateFileMappingW failed"
		return false
	}

	base, _, _ := procMapViewOfFile.Call(h, fileMapAll, 0, 0, uintptr(totalSize))
	if base == 0 {
		syscall.CloseHandle(syscall.Handle(h))
		v.errMsg = "MapViewOfFile failed"
		return false
	}

	v.mapping = syscall.Handle(h)
	v.base = base
	v.totalSize = totalSize

	mem := unsafe.Slice((*byte)(unsafe.Pointer(base)), totalSize)
	for i := uint32(0); i < hdrSize; i++ {
		mem[i] = 0
	}

	hdr := (*obsQueueHeader)(unsafe.Pointer(base))
	hdr.WriteIdx = 0
	hdr.ReadIdx = 0
	hdr.State = obsStateStarting
	hdr.Offsets[0] = hdrSize
	hdr.Offsets[1] = hdrSize + slotSize
	hdr.Offsets[2] = hdrSize + slotSize*2
	hdr.Type = 0 // NV12
	hdr.CX = uint32(width)
	hdr.CY = uint32(height)
	hdr.Interval = v.interval100ns

	v.frameCount = 0
	v.active = true
	v.errMsg = ""
	return true
}

func (v *ObsVirtualCam) Send(bgr Frame) {
	if !v.active || v.base == 0 || bgr.Width != v.width || bgr.Height != v.height {
		return
	}
	hdr := (*obsQueueHeader)(unsafe.Pointer(v.base))
	inc := hdr.WriteIdx + 1
	hdr.WriteIdx = inc
	idx := inc % 3

	slotOff := hdr.Offsets[idx]
	mem := unsafe.Slice((*byte)(unsafe.Pointer(v.base)), v.totalSize)
	ts := v.frameCount * v.interval100ns
	binary.LittleEndian.PutUint64(mem[slotOff:slotOff+8], ts)

	yOff := slotOff + obsFrameHeaderSize
	uvOff := yOff + uint32(v.width*v.height)
	bgrToNV12(bgr.Data, v.width, v.height, mem[yOff:uvOff], mem[uvOff:uvOff+uint32(v.width*v.height/2)])

	hdr.ReadIdx = inc
	hdr.State = obsStateReady
	v.frameCount++
}

func (v *ObsVirtualCam) Close() {
	if v.base != 0 {
		hdr := (*obsQueueHeader)(unsafe.Pointer(v.base))
		hdr.State = obsStateStopping
		procUnmapViewOfFile.Call(v.base)
		v.base = 0
	}
	if v.mapping != 0 {
		syscall.CloseHandle(v.mapping)
		v.mapping = 0
	}
	v.active = false
}

func (v *ObsVirtualCam) Active() bool  { return v.active }
func (v *ObsVirtualCam) Error() string { return v.errMsg }

func bgrToNV12(bgr []byte, w, h int, yOut, uvOut []byte) {
	if w <= 0 || h <= 0 {
		return
	}
	_ = bgr[w*h*3-1]
	_ = yOut[w*h-1]
	_ = uvOut[w*(h/2)-1]

	p := 0
	yi := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			b := int(bgr[p])
			g := int(bgr[p+1])
			r := int(bgr[p+2])
			yOut[yi] = clampU8(((66*r + 129*g + 25*b + 128) >> 8) + 16)
			p += 3
			yi++
		}
	}
	stride := w * 3
	uvi := 0
	for y := 0; y < h; y += 2 {
		r0 := y * stride
		r1 := r0 + stride
		for x := 0; x < w; x += 2 {
			b := (int(bgr[r0]) + int(bgr[r0+3]) + int(bgr[r1]) + int(bgr[r1+3])) >> 2
			g := (int(bgr[r0+1]) + int(bgr[r0+4]) + int(bgr[r1+1]) + int(bgr[r1+4])) >> 2
			r := (int(bgr[r0+2]) + int(bgr[r0+5]) + int(bgr[r1+2]) + int(bgr[r1+5])) >> 2
			uvOut[uvi] = clampU8(((-38*r - 74*g + 112*b + 128) >> 8) + 128)
			uvOut[uvi+1] = clampU8(((112*r - 94*g - 18*b + 128) >> 8) + 128)
			r0 += 6
			r1 += 6
			uvi += 2
		}
	}
}
