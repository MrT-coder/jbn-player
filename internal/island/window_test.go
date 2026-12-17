package island

import "testing"

func TestRegrowKeepsTheCornerNextToTheTray(t *testing.T) {
	wa := box{0, 0, 1920, 1040}
	corner := box{1920 - 400 - 12, 1040 - 580 - 12, 400, 580}
	wide := regrow(corner, 960, 680, wa)
	if wide != (box{1920 - 960 - 12, 1040 - 680 - 12, 960, 680}) {
		t.Fatalf("got %+v", wide)
	}
	if back := regrow(wide, 400, 580, wa); back != corner {
		t.Fatalf("back: got %+v", back)
	}
	if b := regrow(box{12, 12, 400, 580}, 960, 680, wa); b != (box{12, 12, 960, 680}) {
		t.Fatalf("top left: got %+v", b)
	}
	// Never larger than the screen, never outside it (second monitor included).
	if b := regrow(box{1300, 100, 400, 580}, 5000, 5000, box{1280, 0, 1280, 800}); b.X < 1280 || b.X+b.W > 2560 || b.Y < 0 || b.Y+b.H > 800 {
		t.Fatalf("too large: got %+v", b)
	}
}

func TestStretchMovesOnlyTheGrabbedEdges(t *testing.T) {
	b := box{100, 100, 400, 600}
	cases := []struct {
		edge   string
		dx, dy int
		want   box
	}{
		{"e", 50, 99, box{100, 100, 450, 600}},
		{"s", 99, 50, box{100, 100, 400, 650}},
		{"w", -50, 99, box{50, 100, 450, 600}},
		{"n", 99, -50, box{100, 50, 400, 650}},
		{"nw", -50, -50, box{50, 50, 450, 650}},
		{"se", 50, 50, box{100, 100, 450, 650}},
		{"w", 900, 0, box{140, 100, 360, 600}}, // at the minimum the right edge stays still
		{"se", -900, -900, box{100, 100, 360, 440}},
	}
	for _, c := range cases {
		if got := stretch(b, c.edge, c.dx, c.dy, 360, 440); got != c.want {
			t.Errorf("%s %d,%d: got %+v, want %+v", c.edge, c.dx, c.dy, got, c.want)
		}
	}
}

func TestWindowSizesSurviveReopening(t *testing.T) {
	t.Setenv("JBN_PLAYER_WINDOW", t.TempDir()+"/window.json")
	s := loadWindowSizes()
	s.record(500, 700)
	if got := s.toggle(); !s.Wide || got.W != 960 {
		t.Fatalf("toggle: %+v", got)
	}
	s = loadWindowSizes()
	if !s.Wide {
		t.Fatal("it must reopen wide")
	}
	if got := s.toggle(); got.W != 500 || got.H != 700 {
		t.Fatalf("back to compact: %+v", got)
	}
}
