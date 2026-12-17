package island

import (
	"log"
	"strings"

	"jbnplayer/internal/settings"
)

// The geometry shared by both platforms. The window is resized by its edges
// (the page draws the handles, see .rz in style.css) or switched between its
// compact and wide sizes with a button or Ctrl+E.

// box is a rectangle on the screen.
type box struct{ X, Y, W, H int }

// fit shrinks a size to what the work area can show.
func fit(w, h int, wa box) (int, int) {
	return min(w, wa.W-2*popupMargin), min(h, wa.H-2*popupMargin)
}

// regrow gives b a new size, keeping still the edges closest to the screen's:
// a popup in the bottom-right corner grows up and to the left.
func regrow(b box, w, h int, wa box) box {
	w, h = fit(w, h, wa)
	n := box{X: b.X, Y: b.Y, W: w, H: h}
	if b.X+b.W/2 >= wa.X+wa.W/2 {
		n.X = b.X + b.W - w
	}
	if b.Y+b.H/2 >= wa.Y+wa.H/2 {
		n.Y = b.Y + b.H - h
	}
	n.X = clamp(n.X, wa.X, wa.X+wa.W-w)
	n.Y = clamp(n.Y, wa.Y, wa.Y+wa.H-h)
	return n
}

// stretch moves the edges named in edge ("n", "se"...) of b by (dx, dy); the
// opposite edges stay still and the size never goes below the minimum.
func stretch(b box, edge string, dx, dy, minW, minH int) box {
	n := b
	if strings.Contains(edge, "e") {
		n.W = max(minW, b.W+dx)
	}
	if strings.Contains(edge, "s") {
		n.H = max(minH, b.H+dy)
	}
	if strings.Contains(edge, "w") {
		n.W = max(minW, b.W-dx)
		n.X = b.X + b.W - n.W
	}
	if strings.Contains(edge, "n") {
		n.H = max(minH, b.H-dy)
		n.Y = b.Y + b.H - n.H
	}
	return n
}

// windowSizes remembers the sizes in window.json. Not safe for concurrent
// use: each platform calls it from a single goroutine or thread.
type windowSizes struct {
	path string
	settings.Window
}

func loadWindowSizes() *windowSizes {
	s := &windowSizes{Window: settings.DefaultWindow()}
	path, err := settings.WindowPath()
	if err != nil {
		log.Printf("window size: %v", err)
		return s
	}
	s.path = path
	if s.Window, err = settings.LoadWindow(path); err != nil {
		log.Printf("window size: %v", err)
	}
	return s
}

func (s *windowSizes) record(w, h int) {
	s.Record(settings.Size{W: w, H: h})
	s.save()
}

// toggle switches between compact and wide and returns the size to take.
func (s *windowSizes) toggle() settings.Size {
	s.Wide = !s.Wide
	s.save()
	return s.Size()
}

func (s *windowSizes) save() {
	if s.path == "" {
		return
	}
	if err := settings.SaveWindow(s.path, s.Window); err != nil {
		log.Printf("window size: %v", err)
	}
}
