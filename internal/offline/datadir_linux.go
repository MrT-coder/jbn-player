package offline

import (
	"errors"
	"os"
	"path/filepath"
)

// dataDir is $XDG_DATA_HOME (~/.local/share), not the cache dir: cleanup
// tools empty ~/.cache freely, and downloaded music must survive them.
func dataDir() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("no home directory")
	}
	return filepath.Join(home, ".local", "share"), nil
}
