package island

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain keeps the tests that save servers away from the user's real
// password key (store seals passwords with it on Linux).
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "jbn-island-key-")
	if err != nil {
		panic(err)
	}
	os.Setenv("JBN_PLAYER_KEY", filepath.Join(dir, "secret.key"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
