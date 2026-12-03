package island

import "syscall"

// AllowForeground is a no-op on Linux: the compositor decides focus, and a
// newly mapped window normally gets it.
func AllowForeground(pid int) {}

// Close asks the popup process pid to close its window. The popup handles
// SIGTERM by leaving the GTK main loop, so WebKit shuts down cleanly. It
// reports whether the signal was delivered.
func Close(pid int) bool { return syscall.Kill(pid, syscall.SIGTERM) == nil }
