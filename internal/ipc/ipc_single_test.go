package ipc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenWindow(t *testing.T) {
	w := &winFake{fake: &fake{}}
	c := serveOffline(t, w)
	if err := c.OpenWindow(); err != nil {
		t.Fatal(err)
	}
	if w.opens != 1 || w.toggles != 0 {
		t.Fatalf("opens = %d, toggles = %d", w.opens, w.toggles)
	}
}

func TestRunning(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ipc.json")
	if _, ok := Running(path); ok {
		t.Fatal("no endpoint file: nothing is running")
	}
	stop, err := Serve(path, &fake{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := Running(path); !ok {
		t.Fatal("a served player must be found")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	stop()
	// Killed without cleaning up: the file stays, the player does not.
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := Running(path); ok {
		t.Fatal("a leftover endpoint file is not a running player")
	}
}

// A copy that ends must not take away the endpoint file of another one.
func TestStopKeepsAnotherPlayersFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ipc.json")
	stopOld, err := Serve(path, &fake{})
	if err != nil {
		t.Fatal(err)
	}
	stopNew, err := Serve(path, &fake{})
	if err != nil {
		t.Fatal(err)
	}
	stopOld()
	if _, ok := Running(path); !ok {
		t.Fatal("the newer player can no longer be found")
	}
	stopNew()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("its own file must be removed")
	}
}
