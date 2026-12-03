package hotkey

import "errors"

// ErrInUse means another application already registered the combination.
var ErrInUse = errors.New("another application already uses this shortcut")

// ErrUnsupported: Linux desktops (Wayland above all) give applications no
// RegisterHotKey equivalent. Bind `jbn-player --toggle` to a shortcut in the
// desktop settings instead.
var ErrUnsupported = errors.New("global shortcuts are not available on Linux: bind `jbn-player --toggle` to a shortcut in your desktop settings")

// Manager keeps the saved choice so it survives a trip to Windows, but never
// registers anything.
type Manager struct{ combo Combo }

// Start returns a Manager that never fires onPress.
func Start(onPress func()) *Manager { return &Manager{} }

// Set accepts only "off" (the zero Combo).
func (m *Manager) Set(c Combo) error {
	if !c.IsZero() {
		return ErrUnsupported
	}
	m.combo = c
	return nil
}

func (m *Manager) Suspend() {}
func (m *Manager) Resume()  {}

// Status reports the saved choice as inactive and the platform as unsupported.
func (m *Manager) Status() Status {
	return Status{Hotkey: m.combo.String(), Default: Default, Unsupported: true}
}

// SetChoice records c without registering it.
func (m *Manager) SetChoice(c Combo) error {
	m.combo = c
	return nil
}

func (m *Manager) Stop() {}
