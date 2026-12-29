package core

import (
	"fmt"
	"syscall"
	"unsafe"
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	modOle32       = syscall.NewLazyDLL("ole32.dll")
	modMFPlat      = syscall.NewLazyDLL("mfplat.dll")
	modMF          = syscall.NewLazyDLL("mf.dll")
	modMFReadWrite = syscall.NewLazyDLL("mfreadwrite.dll")

	procCoInitializeEx    = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize    = modOle32.NewProc("CoUninitialize")
	procCoTaskMemFree     = modOle32.NewProc("CoTaskMemFree")
	procMFStartup         = modMFPlat.NewProc("MFStartup")
	procMFShutdown        = modMFPlat.NewProc("MFShutdown")
	procMFCreateAttrs     = modMFPlat.NewProc("MFCreateAttributes")
	procMFCreateMediaType = modMFPlat.NewProc("MFCreateMediaType")
	procMFEnumDevices     = modMF.NewProc("MFEnumDeviceSources")
	procMFCreateReader    = modMFReadWrite.NewProc("MFCreateSourceReaderFromMediaSource")
)

const (
	mfVersion           = 0x00020070
	coinitMultithreaded = 0x0
	mfFirstVideoStream  = 0xFFFFFFFC

	fourccNV12 = 0x3231564E // 'NV12'
	fourccYUY2 = 0x32595559 // 'YUY2'
	fourccRGB32 = 0x00000016
)

// Standard Windows Media Foundation GUIDs
var (
	guidMFDevSourceType             = guid{0xC60AC5FE, 0x252A, 0x478F, [8]byte{0xA0, 0xEF, 0xBC, 0x8F, 0xA5, 0xF7, 0xCA, 0xD3}}
	guidMFDevSourceTypeVidCap       = guid{0x8AC3587A, 0x4AE7, 0x42D8, [8]byte{0x99, 0xE0, 0x0A, 0x60, 0x13, 0xEE, 0xF9, 0x0F}}
	guidMFDevFriendlyName           = guid{0x60D0E559, 0x52F8, 0x4FA2, [8]byte{0xBB, 0xCE, 0xAC, 0xDB, 0x34, 0xA8, 0xEC, 0x01}}
	guidIIDIMFMediaSource           = guid{0x279A808D, 0xAEC7, 0x40C8, [8]byte{0x9C, 0x6B, 0xA6, 0xB4, 0x92, 0xC7, 0x8A, 0x66}}
	guidMFSourceReaderEnableVidProc = guid{0xFB394F3D, 0xCCF1, 0x42EE, [8]byte{0xBB, 0xB3, 0xF9, 0xB8, 0x45, 0xD5, 0x68, 0x1D}}
	guidMFMTMajorType               = guid{0x48EBA18E, 0xF8C9, 0x4687, [8]byte{0xBF, 0x11, 0x0A, 0x74, 0xC9, 0xF9, 0x6A, 0x8F}}
	guidMFMTSubtype                 = guid{0xF7E34C9A, 0x42E8, 0x4714, [8]byte{0xB7, 0x4B, 0xCB, 0x29, 0xD7, 0x2C, 0x35, 0xE5}}
	guidMFMTFrameSize               = guid{0x1652C33D, 0xD6B2, 0x4012, [8]byte{0xB8, 0x34, 0x72, 0x03, 0x08, 0x49, 0xA3, 0x7D}}
	guidMFMTDefaultStride           = guid{0x644B4E48, 0x1E02, 0x4516, [8]byte{0xB0, 0xEB, 0xC0, 0x1C, 0xA9, 0xD4, 0x9A, 0xC6}}
	guidMFMediaTypeVideo            = guid{0x73646976, 0x0000, 0x0010, [8]byte{0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}}
	guidMFVideoFormatRGB32          = guid{0x00000016, 0x0000, 0x0010, [8]byte{0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}}
)

type CameraInfo struct {
	Index int
	Name  string
}

func comVTable(obj uintptr) *[64]uintptr {
	return *(**[64]uintptr)(unsafe.Pointer(obj))
}

func comRelease(obj uintptr) {
	if obj != 0 {
		syscall.SyscallN(comVTable(obj)[2], obj)
	}
}

func mfInit() {
	procCoInitializeEx.Call(0, coinitMultithreaded)
	procMFStartup.Call(mfVersion, 0)
}

func mfShutdown() {
	procMFShutdown.Call()
	procCoUninitialize.Call()
}

func EnumerateCameras() []CameraInfo {
	mfInit()
	defer mfShutdown()
	return enumerateCamerasInMF()
}

func enumerateCamerasInMF() []CameraInfo {
	var attrs uintptr
	hr, _, _ := procMFCreateAttrs.Call(uintptr(unsafe.Pointer(&attrs)), 1)
	if int32(hr) < 0 || attrs == 0 {
		return nil
	}
	defer comRelease(attrs)

	hr, _, _ = syscall.SyscallN(comVTable(attrs)[24], attrs, uintptr(unsafe.Pointer(&guidMFDevSourceType)), uintptr(unsafe.Pointer(&guidMFDevSourceTypeVidCap)))
	if int32(hr) < 0 {
		return nil
	}

	var devicesPtr uintptr
	var count uint32
	hr, _, _ = procMFEnumDevices.Call(attrs, uintptr(unsafe.Pointer(&devicesPtr)), uintptr(unsafe.Pointer(&count)))
	if int32(hr) < 0 || count == 0 || devicesPtr == 0 {
		return nil
	}
	defer procCoTaskMemFree.Call(devicesPtr)

	devices := unsafe.Slice((*uintptr)(unsafe.Pointer(devicesPtr)), count)
	out := make([]CameraInfo, 0, count)
	for i := uint32(0); i < count; i++ {
		dev := devices[i]
		name := fmt.Sprintf("Camera %d", i)
		var wstr uintptr
		var cch uint32
		r, _, _ := syscall.SyscallN(comVTable(dev)[13], dev, uintptr(unsafe.Pointer(&guidMFDevFriendlyName)), uintptr(unsafe.Pointer(&wstr)), uintptr(unsafe.Pointer(&cch)))
		if int32(r) >= 0 && wstr != 0 {
			u16 := unsafe.Slice((*uint16)(unsafe.Pointer(wstr)), cch)
			name = syscall.UTF16ToString(u16)
			procCoTaskMemFree.Call(wstr)
		}
		out = append(out, CameraInfo{Index: int(i), Name: name})
		comRelease(dev)
	}
	return out
}

type WebcamCapture struct {
	reader        uintptr
	width         int
	height        int
	defaultStride int32
	subtype       uint32
	opened        bool
	lastHR        uint32
	ring          [2]Frame
	ringIdx       int
}

// Open opens the webcam using its fast native NV12/YUY2 stream first (zero MFT overhead),
// falling back to Media Foundation RGB32 conversion only if needed (e.g. MJPG-only cameras).
func (c *WebcamCapture) Open(cameraIndex, desiredW, desiredH int) bool {
	c.Close()

	var enumAttrs uintptr
	hr, _, _ := procMFCreateAttrs.Call(uintptr(unsafe.Pointer(&enumAttrs)), 1)
	if int32(hr) < 0 || enumAttrs == 0 {
		return false
	}
	defer comRelease(enumAttrs)

	syscall.SyscallN(comVTable(enumAttrs)[24], enumAttrs, uintptr(unsafe.Pointer(&guidMFDevSourceType)), uintptr(unsafe.Pointer(&guidMFDevSourceTypeVidCap)))

	var devicesPtr uintptr
	var count uint32
	hr, _, _ = procMFEnumDevices.Call(enumAttrs, uintptr(unsafe.Pointer(&devicesPtr)), uintptr(unsafe.Pointer(&count)))
	if int32(hr) < 0 || count == 0 || devicesPtr == 0 {
		return false
	}
	devices := unsafe.Slice((*uintptr)(unsafe.Pointer(devicesPtr)), count)
	if cameraIndex < 0 || uint32(cameraIndex) >= count {
		for _, d := range devices {
			comRelease(d)
		}
		procCoTaskMemFree.Call(devicesPtr)
		return false
	}

	var source uintptr
	hr, _, _ = syscall.SyscallN(comVTable(devices[cameraIndex])[33], devices[cameraIndex], uintptr(unsafe.Pointer(&guidIIDIMFMediaSource)), uintptr(unsafe.Pointer(&source)))
	for _, d := range devices {
		comRelease(d)
	}
	procCoTaskMemFree.Call(devicesPtr)
	if int32(hr) < 0 || source == 0 {
		return false
	}
	defer comRelease(source)

	// 1. Try fast native reader first (no software color converter MFT!)
	if c.openNative(source, desiredW, desiredH) {
		return true
	}

	// 2. Fallback: enable MF video processing and request RGB32 (for MJPG-only USB cams)
	return c.openRGB32Fallback(source, desiredW, desiredH)
}

func (c *WebcamCapture) openNative(source uintptr, desiredW, desiredH int) bool {
	var reader uintptr
	hr, _, _ := procMFCreateReader.Call(source, 0, uintptr(unsafe.Pointer(&reader)))
	if int32(hr) < 0 || reader == 0 {
		return false
	}

	// Pick best native NV12 or YUY2 mode closest to desiredW x desiredH (preferring <= 1280x720)
	var bestType uintptr
	bestScore := int(1 << 30)
	var bestSub uint32

	for idx := uint32(0); idx < 48; idx++ {
		var nt uintptr
		// IMFSourceReader::GetNativeMediaType (vtable index 5)
		r, _, _ := syscall.SyscallN(comVTable(reader)[5], reader, mfFirstVideoStream, uintptr(idx), uintptr(unsafe.Pointer(&nt)))
		if int32(r) < 0 || nt == 0 {
			break
		}
		var sub guid
		var sz uint64
		syscall.SyscallN(comVTable(nt)[10], nt, uintptr(unsafe.Pointer(&guidMFMTSubtype)), uintptr(unsafe.Pointer(&sub)))
		syscall.SyscallN(comVTable(nt)[8], nt, uintptr(unsafe.Pointer(&guidMFMTFrameSize)), uintptr(unsafe.Pointer(&sz)))
		w := int(sz >> 32)
		h := int(uint32(sz & 0xFFFFFFFF))

		if sub.Data1 == fourccNV12 || sub.Data1 == fourccYUY2 {
			dw := w - desiredW
			if dw < 0 {
				dw = -dw
			}
			dh := h - desiredH
			if dh < 0 {
				dh = -dh
			}
			score := dw + dh
			if sub.Data1 == fourccYUY2 {
				score += 50 // slight preference for NV12 (fastest + matches OBS VirtualCam)
			}
			if score < bestScore {
				bestScore = score
				if bestType != 0 {
					comRelease(bestType)
				}
				bestType = nt
				bestSub = sub.Data1
				continue
			}
		}
		comRelease(nt)
	}

	if bestType == 0 {
		comRelease(reader)
		return false
	}

	hr, _, _ = syscall.SyscallN(comVTable(reader)[7], reader, mfFirstVideoStream, 0, bestType)
	comRelease(bestType)
	if int32(hr) < 0 {
		comRelease(reader)
		return false
	}

	c.reader = reader
	c.subtype = bestSub
	if !c.queryCurrentFormat() {
		c.Close()
		return false
	}
	c.opened = true
	return true
}

func (c *WebcamCapture) openRGB32Fallback(source uintptr, desiredW, desiredH int) bool {
	var readerAttrs uintptr
	if r, _, _ := procMFCreateAttrs.Call(uintptr(unsafe.Pointer(&readerAttrs)), 1); int32(r) >= 0 && readerAttrs != 0 {
		syscall.SyscallN(comVTable(readerAttrs)[21], readerAttrs, uintptr(unsafe.Pointer(&guidMFSourceReaderEnableVidProc)), 1)
		defer comRelease(readerAttrs)
	}

	var reader uintptr
	hr, _, _ := procMFCreateReader.Call(source, readerAttrs, uintptr(unsafe.Pointer(&reader)))
	if int32(hr) < 0 || reader == 0 {
		return false
	}

	var mtype uintptr
	if r, _, _ := procMFCreateMediaType.Call(uintptr(unsafe.Pointer(&mtype))); int32(r) >= 0 && mtype != 0 {
		syscall.SyscallN(comVTable(mtype)[24], mtype, uintptr(unsafe.Pointer(&guidMFMTMajorType)), uintptr(unsafe.Pointer(&guidMFMediaTypeVideo)))
		syscall.SyscallN(comVTable(mtype)[24], mtype, uintptr(unsafe.Pointer(&guidMFMTSubtype)), uintptr(unsafe.Pointer(&guidMFVideoFormatRGB32)))
		packedSize := (uint64(desiredW) << 32) | uint64(uint32(desiredH))
		syscall.SyscallN(comVTable(mtype)[22], mtype, uintptr(unsafe.Pointer(&guidMFMTFrameSize)), uintptr(packedSize))

		hr, _, _ = syscall.SyscallN(comVTable(reader)[7], reader, mfFirstVideoStream, 0, mtype)
		if int32(hr) < 0 {
			syscall.SyscallN(comVTable(mtype)[19], mtype, uintptr(unsafe.Pointer(&guidMFMTFrameSize)))
			hr, _, _ = syscall.SyscallN(comVTable(reader)[7], reader, mfFirstVideoStream, 0, mtype)
		}
		comRelease(mtype)
	}
	if int32(hr) < 0 {
		comRelease(reader)
		return false
	}

	c.reader = reader
	c.subtype = fourccRGB32
	if !c.queryCurrentFormat() {
		c.Close()
		return false
	}
	c.opened = true
	return true
}

func (c *WebcamCapture) queryCurrentFormat() bool {
	var curType uintptr
	hr, _, _ := syscall.SyscallN(comVTable(c.reader)[6], c.reader, mfFirstVideoStream, uintptr(unsafe.Pointer(&curType)))
	if int32(hr) < 0 || curType == 0 {
		return false
	}
	defer comRelease(curType)

	var sz uint64
	if r, _, _ := syscall.SyscallN(comVTable(curType)[8], curType, uintptr(unsafe.Pointer(&guidMFMTFrameSize)), uintptr(unsafe.Pointer(&sz))); int32(r) >= 0 {
		c.width = int(sz >> 32)
		c.height = int(uint32(sz & 0xFFFFFFFF))
	}
	var stride uint32
	if r, _, _ := syscall.SyscallN(comVTable(curType)[7], curType, uintptr(unsafe.Pointer(&guidMFMTDefaultStride)), uintptr(unsafe.Pointer(&stride))); int32(r) >= 0 {
		c.defaultStride = int32(stride)
	} else {
		switch c.subtype {
		case fourccNV12:
			c.defaultStride = int32(c.width)
		case fourccYUY2:
			c.defaultStride = int32(c.width * 2)
		default:
			c.defaultStride = int32(c.width * 4)
		}
	}
	return c.width > 0 && c.height > 0
}

func (c *WebcamCapture) Read() (Frame, bool) {
	if !c.opened || c.reader == 0 {
		return Frame{}, false
	}

	var streamIdx, flags uint32
	var ts int64
	var sample uintptr
	hr, _, _ := syscall.SyscallN(
		comVTable(c.reader)[9],
		c.reader,
		mfFirstVideoStream,
		0,
		uintptr(unsafe.Pointer(&streamIdx)),
		uintptr(unsafe.Pointer(&flags)),
		uintptr(unsafe.Pointer(&ts)),
		uintptr(unsafe.Pointer(&sample)),
	)
	c.lastHR = uint32(hr)
	if int32(hr) < 0 || sample == 0 {
		return Frame{}, false
	}
	defer comRelease(sample)

	var buf uintptr
	hr, _, _ = syscall.SyscallN(comVTable(sample)[41], sample, uintptr(unsafe.Pointer(&buf)))
	if int32(hr) < 0 || buf == 0 {
		return Frame{}, false
	}
	defer comRelease(buf)

	var dataPtr uintptr
	var maxLen, curLen uint32
	hr, _, _ = syscall.SyscallN(comVTable(buf)[3], buf, uintptr(unsafe.Pointer(&dataPtr)), uintptr(unsafe.Pointer(&maxLen)), uintptr(unsafe.Pointer(&curLen)))
	if int32(hr) < 0 || dataPtr == 0 {
		return Frame{}, false
	}
	defer syscall.SyscallN(comVTable(buf)[4], buf)

	raw := unsafe.Slice((*byte)(unsafe.Pointer(dataPtr)), curLen)
	outW := c.width &^ 1
	outH := c.height &^ 1

	// Reuse preallocated 2-slot ring buffer to eliminate ~80 MB/s GC churn at 720p30
	slot := &c.ring[c.ringIdx&1]
	c.ringIdx++
	need := outW * outH * 3
	if slot.Width != outW || slot.Height != outH || len(slot.Data) != need {
		*slot = NewFrame(outW, outH)
	}
	frame := *slot

	switch c.subtype {
	case fourccNV12:
		stride := int(c.defaultStride)
		if stride <= 0 {
			stride = c.width
		}
		ySize := stride * c.height
		if int(curLen) < ySize+(stride*(c.height/2)) {
			return Frame{}, false
		}
		nv12ToBGR(raw[:ySize], raw[ySize:], stride, outW, outH, frame.Data)
		return frame, true

	case fourccYUY2:
		stride := int(c.defaultStride)
		if stride <= 0 {
			stride = c.width * 2
		}
		if int(curLen) < stride*c.height {
			return Frame{}, false
		}
		yuy2ToBGR(raw, stride, outW, outH, frame.Data)
		return frame, true

	default:
		absStride := int(c.defaultStride)
		bottomUp := false
		if absStride < 0 {
			absStride = -absStride
			bottomUp = true
		}
		if int(curLen) < absStride*c.height {
			return Frame{}, false
		}
		dst := frame.Data
		for y := 0; y < outH; y++ {
			srcY := y
			if bottomUp {
				srcY = c.height - 1 - y
			}
			sRow := srcY * absStride
			dRow := y * outW * 3
			for x := 0; x < outW; x++ {
				dst[dRow+x*3] = raw[sRow+x*4]
				dst[dRow+x*3+1] = raw[sRow+x*4+1]
				dst[dRow+x*3+2] = raw[sRow+x*4+2]
			}
		}
		return frame, true
	}
}

func nv12ToBGR(yPlane, uvPlane []byte, stride, w, h int, bgr []byte) {
	if w <= 0 || h <= 0 {
		return
	}
	_ = bgr[w*h*3-1]
	for y := 0; y < h; y++ {
		yRow := y * stride
		uvRow := (y >> 1) * stride
		p := y * w * 3
		for x := 0; x < w; x += 2 {
			uvIdx := uvRow + x
			u := int(uvPlane[uvIdx]) - 128
			v := int(uvPlane[uvIdx+1]) - 128

			rOff := 409*v + 128
			gOff := -100*u - 208*v + 128
			bOff := 516*u + 128

			yv0 := int(yPlane[yRow+x]) - 16
			if yv0 < 0 {
				yv0 = 0
			}
			c0 := 298 * yv0
			bgr[p] = clampU8((c0 + bOff) >> 8)
			bgr[p+1] = clampU8((c0 + gOff) >> 8)
			bgr[p+2] = clampU8((c0 + rOff) >> 8)

			yv1 := int(yPlane[yRow+x+1]) - 16
			if yv1 < 0 {
				yv1 = 0
			}
			c1 := 298 * yv1
			bgr[p+3] = clampU8((c1 + bOff) >> 8)
			bgr[p+4] = clampU8((c1 + gOff) >> 8)
			bgr[p+5] = clampU8((c1 + rOff) >> 8)
			p += 6
		}
	}
}

func yuy2ToBGR(src []byte, stride, w, h int, bgr []byte) {
	for y := 0; y < h; y++ {
		sRow := y * stride
		dRow := y * w * 3
		for x := 0; x < w; x += 2 {
			i := sRow + x*2
			y0 := int(src[i]) - 16
			u := int(src[i+1]) - 128
			y1 := int(src[i+2]) - 16
			v := int(src[i+3]) - 128
			if y0 < 0 {
				y0 = 0
			}
			if y1 < 0 {
				y1 = 0
			}
			c0 := 298 * y0
			p0 := dRow + x*3
			bgr[p0] = clampU8((c0 + 516*u + 128) >> 8)
			bgr[p0+1] = clampU8((c0 - 100*u - 208*v + 128) >> 8)
			bgr[p0+2] = clampU8((c0 + 409*v + 128) >> 8)

			c1 := 298 * y1
			p1 := p0 + 3
			bgr[p1] = clampU8((c1 + 516*u + 128) >> 8)
			bgr[p1+1] = clampU8((c1 - 100*u - 208*v + 128) >> 8)
			bgr[p1+2] = clampU8((c1 + 409*v + 128) >> 8)
		}
	}
}

func (c *WebcamCapture) Close() {
	if c.reader != 0 {
		comRelease(c.reader)
		c.reader = 0
	}
	c.opened = false
	c.width = 0
	c.height = 0
}

func (c *WebcamCapture) Width() int     { return c.width &^ 1 }
func (c *WebcamCapture) Height() int    { return c.height &^ 1 }
func (c *WebcamCapture) LastHR() uint32 { return c.lastHR }
