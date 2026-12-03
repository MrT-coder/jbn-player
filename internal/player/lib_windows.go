package player

import "syscall"

// openLib loads the libmpv DLL at path.
func openLib(path string) (uintptr, error) {
	h, err := syscall.LoadLibrary(path)
	return uintptr(h), err
}
