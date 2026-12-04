package hotkey

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeSession stands in for the desktop portal.
type fakeSession struct {
	mu         sync.Mutex
	preferred  string
	trigger    string
	bindErr    error
	closed     bool
	configured int
	ev         events
}

func (f *fakeSession) Bind(preferred string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.preferred = preferred
	return f.trigger, f.bindErr
}
func (f *fakeSession) Configure() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.configured++
	return nil
}
func (f *fakeSession) Configurable() bool { return true }
func (f *fakeSession) Close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
}

// usePortal makes Start talk to the given sessions, one per bind, and returns
// the list of sessions opened so far.
func usePortal(t *testing.T, next func() (*fakeSession, error)) *[]*fakeSession {
	t.Helper()
	var opened []*fakeSession
	old := openSession
	openSession = func(ev events) (session, error) {
		s, err := next()
		if err != nil {
			return nil, err
		}
		s.ev = ev
		opened = append(opened, s)
		return s, nil
	}
	t.Cleanup(func() { openSession = old })
	return &opened
}

// waitStatus polls until ok holds (the bind runs on its own goroutine).
func waitStatus(t *testing.T, m *Manager, ok func(Status) bool) Status {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		st := m.Status()
		if ok(st) {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("status never matched: %+v", st)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestPortalTrigger(t *testing.T) {
	for in, want := range map[string]string{
		"Ctrl+Alt+J":       "CTRL+ALT+j",
		"Alt+Shift+F5":     "ALT+SHIFT+F5",
		"Ctrl+Shift+7":     "CTRL+SHIFT+7",
		"Ctrl+Alt+F12":     "CTRL+ALT+F12",
		"Shift+Ctrl+Z":     "CTRL+SHIFT+z",
		"alt+ctrl+shift+a": "CTRL+ALT+SHIFT+a",
	} {
		c, err := Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := portalTrigger(c); got != want {
			t.Errorf("portalTrigger(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestLinuxBindsThroughThePortal(t *testing.T) {
	fs := &fakeSession{trigger: "Meta+Z, Ctrl+Alt+L"}
	opened := usePortal(t, func() (*fakeSession, error) { return fs, nil })
	pressed := make(chan struct{}, 1)
	m := Start(func() { pressed <- struct{}{} })
	defer m.Stop()

	c, _ := Parse(Default)
	if err := m.SetChoice(c); err != nil {
		t.Fatal(err)
	}
	st := waitStatus(t, m, func(s Status) bool { return s.Active })
	// The desktop owns the keys: the window shows what it assigned.
	if st.Hotkey != "Meta+Z, Ctrl+Alt+L" || !st.Desktop || st.Off || st.Unsupported || !st.Configurable || st.Default != Default {
		t.Fatalf("status = %+v", st)
	}
	if fs.preferred != "CTRL+ALT+j" {
		t.Fatalf("preferred trigger = %q", fs.preferred)
	}

	fs.ev.pressed()
	select {
	case <-pressed:
	case <-time.After(2 * time.Second):
		t.Fatal("onPress did not run")
	}

	fs.ev.changed("Ctrl+Alt+K")
	if st := m.Status(); st.Hotkey != "Ctrl+Alt+K" {
		t.Fatalf("after ShortcutsChanged: %+v", st)
	}

	if err := m.Configure(); err != nil || fs.configured != 1 {
		t.Fatalf("configure: %v, %d", err, fs.configured)
	}

	if err := m.Set(Combo{}); err != nil {
		t.Fatal(err)
	}
	if st := m.Status(); !st.Off || st.Active || st.Hotkey != "" || !fs.closed {
		t.Fatalf("turned off: %+v, closed=%v", st, fs.closed)
	}
	if err := m.Configure(); err == nil {
		t.Fatal("configure while off must fail")
	}

	// Turning it on again opens a fresh session.
	fs2 := &fakeSession{trigger: "Ctrl+Alt+K"}
	usePortal(t, func() (*fakeSession, error) { return fs2, nil })
	if err := m.Set(c); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, func(s Status) bool { return s.Active && s.Hotkey == "Ctrl+Alt+K" })
	if len(*opened) != 1 {
		t.Fatalf("first portal opened %d sessions", len(*opened))
	}
}

func TestLinuxCancelledBindHasNoKeys(t *testing.T) {
	usePortal(t, func() (*fakeSession, error) { return &fakeSession{bindErr: errors.New("cancelled")}, nil })
	m := Start(func() {})
	defer m.Stop()
	c, _ := Parse(Default)
	if err := m.SetChoice(c); err != nil {
		t.Fatal(err)
	}
	st := waitStatus(t, m, func(s Status) bool { return s.Failure != "" })
	if st.Active || st.Hotkey != "" || st.Off || !st.Desktop {
		t.Fatalf("status = %+v", st)
	}
}

func TestLinuxWithoutPortalIsUnsupported(t *testing.T) {
	usePortal(t, func() (*fakeSession, error) { return nil, ErrUnsupported })
	m := Start(func() { t.Fatal("onPress fired") })
	defer m.Stop()
	c, _ := Parse(Default)
	if err := m.SetChoice(c); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("SetChoice = %v, want ErrUnsupported", err)
	}
	st := m.Status()
	if !st.Unsupported || st.Active || st.Desktop || st.Default != Default {
		t.Fatalf("status = %+v", st)
	}
	if err := m.Set(c); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Set = %v, want ErrUnsupported", err)
	}
	if err := m.Set(Combo{}); err != nil || !m.Status().Off {
		t.Fatalf("turning it off: %v, %+v", err, m.Status())
	}
}
