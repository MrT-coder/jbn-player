package island

import "testing"

func TestPlaceNearStaysInsideTheWorkArea(t *testing.T) {
	// 1920x1040 work area under a bottom panel, popup 500x725 (scale 1.25).
	const w, h = 500, 725
	cases := []struct {
		name         string
		cx, cy       int
		wantX, wantY int
	}{
		{"tray at the bottom right", 1880, 1060, 1920 - w - popupMargin, 1040 - h - popupMargin},
		{"panel at the top left", 30, 10, popupMargin, popupMargin},
		{"middle of the bottom", 960, 1050, 960 - w/2, 1040 - h - popupMargin},
	}
	for _, c := range cases {
		x, y := placeNear(c.cx, c.cy, w, h, 0, 0, 1920, 1040)
		if x != c.wantX || y != c.wantY {
			t.Errorf("%s: (%d,%d), want (%d,%d)", c.name, x, y, c.wantX, c.wantY)
		}
	}
}

func TestScaleForDPI(t *testing.T) {
	cases := []struct {
		dpi, want float64
	}{
		{120, 1.25}, // KDE at 125%: Xft.dpi 120
		{96, 1},
		{-1, 1},  // GDK: resolution not set
		{0, 1},   // nonsense
		{960, 3}, // capped
		{48, 1},  // never shrink below the designed size
	}
	for _, c := range cases {
		if got := scaleFor(c.dpi); got != c.want {
			t.Errorf("scaleFor(%v) = %v, want %v", c.dpi, got, c.want)
		}
	}
}
