package offline

import (
	"path/filepath"
	"testing"
)

func TestDefaultRootIsInTheDataDirNotTheCache(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/data")
	if got, want := DefaultRoot(), filepath.FromSlash("/data/jbn-player/offline"); got != want {
		t.Fatalf("DefaultRoot = %s, want %s", got, want)
	}
	t.Setenv("XDG_DATA_HOME", "relative/ignored")
	t.Setenv("HOME", "/home/me")
	if got, want := DefaultRoot(), "/home/me/.local/share/jbn-player/offline"; got != want {
		t.Fatalf("DefaultRoot = %s, want %s", got, want)
	}
}
