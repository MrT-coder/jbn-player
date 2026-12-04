package hotkey

import (
	"errors"
	"strings"
	"sync"
)

// On Linux the shortcut goes through the XDG GlobalShortcuts portal (KDE
// Plasma 6, GNOME 48+, Hyprland). The app only proposes keys: the desktop asks
// the user once, then owns the assignment, which the user changes in the
// desktop's own settings. So the window shows the keys the desktop reports
// instead of recording new ones. Without the portal (Sway, older GNOME, X11
// window managers) `jbn-player --toggle` bound in the desktop settings is the
// way to go.

// ErrUnsupported means the desktop has no GlobalShortcuts portal.
var ErrUnsupported = errors.New("this desktop does not let apps register global shortcuts: bind `jbn-player --toggle` to a shortcut in your desktop settings")

var errOff = errors.New("the shortcut is turned off")

// session is one portal session holding the "toggle" shortcut.
type session interface {
	// Bind proposes the keys and waits until the desktop answers (the first
	// time it asks the user). It returns the keys actually assigned.
	Bind(preferred string) (trigger string, err error)
	Configure() error   // opens the desktop's dialog to change the keys
	Configurable() bool // the portal supports Configure (version 2)
	Close()
}

// events are the portal signals a session forwards.
type events struct {
	pressed func()               // the shortcut was pressed
	changed func(trigger string) // the user assigned other keys
}

// openSession connects to the portal; tests replace it.
var openSession = openPortal

// Manager owns the portal session. Pressing the shortcut wakes a D-Bus
// goroutine, nothing polls.
type Manager struct {
	onPress func()

	mu          sync.Mutex
	combo       Combo
	s           session
	gen         int // bumped by every change, so a late Bind answer is dropped
	bound       bool
	trigger     string
	failure     string
	unsupported bool
}

// Start returns a Manager; nothing talks to the desktop until SetChoice.
func Start(onPress func()) *Manager { return &Manager{onPress: onPress} }

// Set turns the shortcut on (c proposed as its keys) or off. It fails only
// when the desktop has no portal.
func (m *Manager) Set(c Combo) error { return m.SetChoice(c) }

// SetChoice records c and, unless it is off, opens a session and binds it in
// the background: the first bind waits for the user to answer the desktop.
func (m *Manager) SetChoice(c Combo) error {
	m.mu.Lock()
	old := m.s
	m.gen++
	gen := m.gen
	m.combo, m.s, m.bound, m.trigger, m.failure = c, nil, false, "", ""
	m.mu.Unlock()
	if old != nil {
		old.Close()
	}
	if c.IsZero() {
		return nil
	}

	s, err := openSession(events{
		pressed: func() { go m.onPress() },
		changed: func(t string) { m.set(gen, func() { m.trigger = t }) },
	})
	m.mu.Lock()
	m.unsupported = errors.Is(err, ErrUnsupported)
	if err != nil || m.gen != gen {
		if err != nil && !m.unsupported {
			m.failure = err.Error()
		}
		m.mu.Unlock()
		if s != nil {
			s.Close()
		}
		return err
	}
	m.s = s
	m.mu.Unlock()

	go func() {
		t, err := s.Bind(portalTrigger(c))
		m.set(gen, func() {
			m.bound, m.trigger = err == nil, t
			if err != nil {
				m.failure = err.Error()
			}
		})
	}()
	return nil
}

// set applies f unless a newer change replaced the session it belongs to.
func (m *Manager) set(gen int, f func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.gen == gen {
		f()
	}
}

// Configure opens the desktop's dialog to change the keys.
func (m *Manager) Configure() error {
	m.mu.Lock()
	s := m.s
	m.mu.Unlock()
	if s == nil {
		return errOff
	}
	return s.Configure()
}

// The window records nothing on Linux, so there is nothing to release.
func (m *Manager) Suspend() {}
func (m *Manager) Resume()  {}

// Status reports the keys the desktop assigned.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.unsupported {
		return Status{Hotkey: m.combo.String(), Default: Default, Unsupported: true, Off: m.combo.IsZero()}
	}
	return Status{
		Hotkey:       m.trigger,
		Active:       m.bound,
		Default:      Default,
		Desktop:      true,
		Off:          m.combo.IsZero(),
		Configurable: m.s != nil && m.s.Configurable(),
		Failure:      m.failure,
	}
}

// Stop closes the session.
func (m *Manager) Stop() {
	m.mu.Lock()
	s := m.s
	m.s = nil
	m.gen++
	m.mu.Unlock()
	if s != nil {
		s.Close()
	}
}

// portalTrigger spells c the way the shortcuts specification wants it
// ("CTRL+ALT+j": modifier names, then the xkb key name).
func portalTrigger(c Combo) string {
	var parts []string
	if c.Mods&ModCtrl != 0 {
		parts = append(parts, "CTRL")
	}
	if c.Mods&ModAlt != 0 {
		parts = append(parts, "ALT")
	}
	if c.Mods&ModShift != 0 {
		parts = append(parts, "SHIFT")
	}
	key := keyName(c.Key)
	if len(key) == 1 {
		key = strings.ToLower(key) // xkb letters are lower case; F1-F12 are not
	}
	return strings.Join(append(parts, key), "+")
}
