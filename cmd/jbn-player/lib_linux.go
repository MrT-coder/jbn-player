package main

import (
	"os"
	"path/filepath"
)

// libmpvPath prefers a copy next to the executable and otherwise lets the
// dynamic linker find the distribution's libmpv (package mpv or libmpv2).
func libmpvPath(exeDir string) string {
	if p := filepath.Join(exeDir, "libmpv.so.2"); fileExists(p) {
		return p
	}
	return "libmpv.so.2"
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
