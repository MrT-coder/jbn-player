package player

import "github.com/ebitengine/purego"

// openLib loads libmpv. name may be a path (a copy next to the binary) or a
// bare soname that the dynamic linker finds in the system library path.
func openLib(name string) (uintptr, error) {
	return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}
