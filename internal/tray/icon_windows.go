package tray

import (
	"bytes"
	"encoding/binary"
)

// icon builds a 16x16 32-bit solid-color ICO in memory (no asset files yet).
func icon(hex string) []byte {
	red, green, blue := rgbOf(hex)
	const w, h = 16, 16
	var b bytes.Buffer
	le := binary.LittleEndian
	pixels, mask := w*h*4, 4*h
	_ = binary.Write(&b, le, [3]uint16{0, 1, 1}) // reserved, type=icon, count=1
	b.Write([]byte{w, h, 0, 0})
	_ = binary.Write(&b, le, [2]uint16{1, 32})
	_ = binary.Write(&b, le, uint32(40+pixels+mask))
	_ = binary.Write(&b, le, uint32(22))
	_ = binary.Write(&b, le, uint32(40))
	_ = binary.Write(&b, le, [2]int32{w, h * 2})
	_ = binary.Write(&b, le, [2]uint16{1, 32})
	_ = binary.Write(&b, le, [6]uint32{0, uint32(pixels + mask), 0, 0, 0, 0})
	for i := 0; i < w*h; i++ {
		b.Write([]byte{blue, green, red, 0xFF}) // BGRA
	}
	b.Write(make([]byte, mask))
	return b.Bytes()
}
