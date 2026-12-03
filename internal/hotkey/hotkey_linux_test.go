package hotkey

import (
	"errors"
	"testing"
)

func TestLinuxManagerReportsUnsupported(t *testing.T) {
	m := Start(func() { t.Fatal("onPress fired") })
	defer m.Stop()
	c, _ := Parse(Default)
	if err := m.SetChoice(c); err != nil {
		t.Fatal(err)
	}
	st := m.Status()
	if !st.Unsupported || st.Active || st.Hotkey != Default || st.Default != Default {
		t.Fatalf("status = %+v", st)
	}
	if err := m.Set(c); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Set(%s) = %v, want ErrUnsupported", c, err)
	}
	if err := m.Set(Combo{}); err != nil || m.Status().Hotkey != "" {
		t.Fatalf("turning it off: %v, %+v", err, m.Status())
	}
}
