package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowRemembersOneSizePerMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "window.json")
	w, err := LoadWindow(path)
	if err != nil || w != DefaultWindow() || w.Size() != (Size{400, 580}) {
		t.Fatalf("fresh install: %+v %v", w, err)
	}
	w.Record(Size{500, 700})
	w.Record(Size{1200, 800})
	if err := SaveWindow(path, w); err != nil {
		t.Fatal(err)
	}
	w, err = LoadWindow(path)
	if err != nil || !w.Wide || w.Size() != (Size{1200, 800}) || w.CompactSize != (Size{500, 700}) {
		t.Fatalf("got %+v %v", w, err)
	}
	w.Record(Size{WideFrom - 1, 600})
	if w.Wide || w.WideSize != (Size{1200, 800}) {
		t.Fatalf("a narrow window is compact again: %+v", w)
	}
}

func TestWindowIgnoresNonsense(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	os.WriteFile(path, []byte(`{"wide":true,"compact":{"w":5,"h":5},"wideSize":{"w":99999,"h":-1}}`), 0o600)
	w, err := LoadWindow(path)
	def := DefaultWindow()
	if err != nil || w.CompactSize != def.CompactSize || w.WideSize != def.WideSize {
		t.Fatalf("got %+v %v", w, err)
	}
	os.WriteFile(path, []byte(`{`), 0o600)
	if w, err = LoadWindow(path); err == nil || w != def {
		t.Fatalf("corrupt file: %+v %v", w, err)
	}
}
