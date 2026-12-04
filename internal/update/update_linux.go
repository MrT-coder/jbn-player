package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// installedPath is where install.sh puts the binary.
func installedPath() string {
	dir := os.Getenv("XDG_BIN_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".local", "bin")
	}
	return filepath.Join(dir, "jbn-player")
}

func installable() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	exe, _ = filepath.EvalSymlinks(exe)
	want, _ := filepath.EvalSymlinks(installedPath())
	return want != "" && exe == want
}

// runInstaller runs `curl ... install.sh | sh` in its own session, so it
// outlives this process when the installer stops jbn-player.
func runInstaller(log *os.File) error {
	cmd := exec.Command("sh", "-c", `curl -fsSL "$0" | sh`, scriptBase+"install.sh")
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
