package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// icon builds a 22x22 solid-color PNG in memory (StatusNotifierItem hosts
// such as KDE Plasma scale it; 22 px is their native panel size).
func icon(hex string) []byte {
	r, g, b := rgbOf(hex)
	const size = 22
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	c := color.NRGBA{R: r, G: g, B: b, A: 0xFF}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img) // cannot fail for an in-memory NRGBA image
	return buf.Bytes()
}
