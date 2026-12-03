package tray

import (
	"bytes"
	"image/png"
	"testing"
)

func TestIconIsAPNGOfTheAccentColor(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(icon("#ff8000")))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, a := img.At(5, 5).RGBA()
	if r>>8 != 0xff || g>>8 != 0x80 || b>>8 != 0x00 || a>>8 != 0xff {
		t.Fatalf("pixel = %x %x %x %x", r>>8, g>>8, b>>8, a>>8)
	}
}
