package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Size is a window size, in the page's own pixels (before display scaling).
type Size struct {
	W int `json:"w"`
	H int `json:"h"`
}

// Window is how the user left the popup. From WideFrom on the window is
// "wide": it has its own remembered size and stays open when it loses the
// focus. Like appearance.json, window.json is written by the window process.
type Window struct {
	Wide        bool `json:"wide"` // the one to open with
	CompactSize Size `json:"compact"`
	WideSize    Size `json:"wideSize"`
}

// Limits of the popup. The page's wide layout starts at the same width
// (style.css, min-width: 640px).
const (
	MinWidth  = 360
	MinHeight = 440
	WideFrom  = 640
	maxSide   = 10000
)

// DefaultWindow is what a fresh install uses.
func DefaultWindow() Window {
	return Window{CompactSize: Size{400, 580}, WideSize: Size{960, 680}}
}

// Size returns the size for the current mode.
func (w Window) Size() Size {
	if w.Wide {
		return w.WideSize
	}
	return w.CompactSize
}

// Record stores s as the size of the mode its width belongs to.
func (w *Window) Record(s Size) {
	w.Wide = s.W >= WideFrom
	if w.Wide {
		w.WideSize = s
	} else {
		w.CompactSize = s
	}
	w.Normalize()
}

// Normalize replaces a size that makes no sense with the default one.
func (w *Window) Normalize() {
	def := DefaultWindow()
	if s := w.CompactSize; s.W < MinWidth || s.W >= WideFrom || s.H < MinHeight || s.H > maxSide {
		w.CompactSize = def.CompactSize
	}
	if s := w.WideSize; s.W < WideFrom || s.W > maxSide || s.H < MinHeight || s.H > maxSide {
		w.WideSize = def.WideSize
	}
}

// WindowPath is where window.json lives (next to settings.json).
func WindowPath() (string, error) {
	if p := os.Getenv("JBN_PLAYER_WINDOW"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jbn-player", "window.json"), nil
}

// LoadWindow reads the file; a missing or corrupt file gives the defaults.
func LoadWindow(path string) (Window, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultWindow(), nil
	}
	if err != nil {
		return DefaultWindow(), err
	}
	w := DefaultWindow()
	if err := json.Unmarshal(raw, &w); err != nil {
		return DefaultWindow(), fmt.Errorf("parse %s: %w", path, err)
	}
	w.Normalize()
	return w, nil
}

// SaveWindow writes the file atomically.
func SaveWindow(path string, w Window) error {
	w.Normalize()
	return writeJSON(path, w)
}

// writeJSON writes v to path atomically.
func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
