package core

// Frame holds a top-down 24-bit BGR image (3 bytes per pixel: B, G, R).
type Frame struct {
	Width  int
	Height int
	Data   []byte
}

func NewFrame(w, h int) Frame {
	return Frame{
		Width:  w,
		Height: h,
		Data:   make([]byte, w*h*3),
	}
}

func (f Frame) Empty() bool {
	return f.Width <= 0 || f.Height <= 0 || len(f.Data) < f.Width*f.Height*3
}

func (f Frame) Clone() Frame {
	if f.Empty() {
		return Frame{}
	}
	cp := make([]byte, len(f.Data))
	copy(cp, f.Data)
	return Frame{Width: f.Width, Height: f.Height, Data: cp}
}

func (f Frame) Fill(b, g, r byte) {
	d := f.Data
	for i := 0; i+2 < len(d); i += 3 {
		d[i] = b
		d[i+1] = g
		d[i+2] = r
	}
}

func clampU8(v int) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

func BlendFrames(a, b Frame, alphaB float32) Frame {
	if a.Width != b.Width || a.Height != b.Height || a.Empty() {
		return a.Clone()
	}
	if alphaB < 0 {
		alphaB = 0
	} else if alphaB > 1 {
		alphaB = 1
	}
	wb := int(alphaB * 256)
	wa := 256 - wb
	out := NewFrame(a.Width, a.Height)
	da, db, do := a.Data, b.Data, out.Data
	for i := 0; i < len(da); i++ {
		do[i] = byte((int(da[i])*wa + int(db[i])*wb) >> 8)
	}
	return out
}
