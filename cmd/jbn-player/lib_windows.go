package main

import "path/filepath"

// libmpvPath is the libmpv DLL that install.ps1 puts next to the executable.
func libmpvPath(exeDir string) string { return filepath.Join(exeDir, "libmpv-2.dll") }
