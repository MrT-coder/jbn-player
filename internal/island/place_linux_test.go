package island

import "testing"

func TestPlaceNearStaysInsideTheWorkArea(t *testing.T) {
	// 1920x1040 work area under a bottom panel.
	cases := []struct {
		name         string
		cx, cy       int
		wantX, wantY int
	}{
		{"tray at the bottom right", 1880, 1060, 1920 - popupW - popupMargin, 1040 - popupH - popupMargin},
		{"panel at the top left", 30, 10, popupMargin, popupMargin},
		{"middle of the bottom", 960, 1050, 960 - popupW/2, 1040 - popupH - popupMargin},
	}
	for _, c := range cases {
		x, y := placeNear(c.cx, c.cy, 0, 0, 1920, 1040)
		if x != c.wantX || y != c.wantY {
			t.Errorf("%s: (%d,%d), want (%d,%d)", c.name, x, y, c.wantX, c.wantY)
		}
	}
}
