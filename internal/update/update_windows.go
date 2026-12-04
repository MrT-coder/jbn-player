package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
)

// installedPath is where install.ps1 puts the binary.
func installedPath() string {
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "Programs", "jbn-player", "jbn-player.exe")
}

func installable() bool {
	exe, err := os.Executable()
	want := installedPath()
	return err == nil && want != "" && strings.EqualFold(filepath.Clean(exe), filepath.Clean(want))
}

// runInstaller runs `irm ... install.ps1 | iex` in a hidden PowerShell that
// outlives this process when the installer stops jbn-player.
func runInstaller(log *os.File) error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden",
		"-Command", "irm '"+scriptBase+"install.ps1' | iex")
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNewProcessGroup | createNoWindow}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
