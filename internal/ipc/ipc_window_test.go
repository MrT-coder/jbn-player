package ipc

import "testing"

type winFake struct {
	*fake
	toggles int
	opens   int
}

func (w *winFake) ToggleWindow() { w.toggles++ }
func (w *winFake) OpenWindow()   { w.opens++ }

func TestToggleWindow(t *testing.T) {
	w := &winFake{fake: &fake{}}
	c := serveOffline(t, w)
	for i := 1; i <= 2; i++ {
		if err := c.ToggleWindow(); err != nil {
			t.Fatal(err)
		}
		if w.toggles != i {
			t.Fatalf("toggles = %d, want %d", w.toggles, i)
		}
	}
}

func TestToggleWindowUnsupported(t *testing.T) {
	c := serveOffline(t, &fake{})
	if err := c.ToggleWindow(); err == nil {
		t.Fatal("a controller without Window must answer an error")
	}
}
