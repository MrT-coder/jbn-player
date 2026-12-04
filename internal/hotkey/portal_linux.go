package hotkey

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
)

// The XDG GlobalShortcuts portal, spoken over the session bus:
// https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.GlobalShortcuts.html

const (
	portalDest     = "org.freedesktop.portal.Desktop"
	portalPath     = "/org/freedesktop/portal/desktop"
	ifaceShortcuts = "org.freedesktop.portal.GlobalShortcuts"
	ifaceRequest   = "org.freedesktop.portal.Request"
	appID          = "jbn-player" // the .desktop file name
	shortcutID     = "toggle"
	shortcutText   = "Open the jbn-player window"
)

var errClosed = errors.New("the shortcut session was closed")

type response struct {
	code    uint32
	results map[string]dbus.Variant
}

// portal is one D-Bus connection holding one GlobalShortcuts session. A
// goroutine reads its signals: request answers, presses and key changes.
type portal struct {
	conn    *dbus.Conn
	obj     dbus.BusObject
	version uint32
	sender  string // our unique bus name, as request paths spell it
	session dbus.ObjectPath
	ev      events

	n       atomic.Uint64
	mu      sync.Mutex
	waiting map[dbus.ObjectPath]chan response
	done    chan struct{}
	once    sync.Once
}

// openPortal connects, checks that the desktop has the portal and creates a
// session. It returns ErrUnsupported when there is no portal.
func openPortal(ev events) (session, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", ErrUnsupported, err)
	}
	obj := conn.Object(portalDest, portalPath)
	v, err := obj.GetProperty(ifaceShortcuts + ".version")
	if err != nil {
		conn.Close()
		return nil, ErrUnsupported
	}
	p := &portal{
		conn:    conn,
		obj:     obj,
		sender:  strings.ReplaceAll(strings.TrimPrefix(conn.Names()[0], ":"), ".", "_"),
		ev:      ev,
		waiting: map[dbus.ObjectPath]chan response{},
		done:    make(chan struct{}),
	}
	p.version, _ = v.Value().(uint32)

	ch := make(chan *dbus.Signal, 16)
	conn.Signal(ch)
	for _, opt := range [][]dbus.MatchOption{
		{dbus.WithMatchInterface(ifaceRequest), dbus.WithMatchMember("Response")},
		{dbus.WithMatchInterface(ifaceShortcuts)},
	} {
		if err := conn.AddMatchSignal(opt...); err != nil {
			conn.Close()
			return nil, err
		}
	}
	go p.dispatch(ch)

	// An app outside Flatpak names itself so the desktop lists the shortcut
	// under it; portals without this registry simply refuse the call.
	_ = obj.Call("org.freedesktop.host.portal.Registry.Register", 0, appID, map[string]dbus.Variant{}).Err

	r, err := p.request(func(token string) error {
		return obj.Call(ifaceShortcuts+".CreateSession", 0, map[string]dbus.Variant{
			"handle_token":         dbus.MakeVariant(token),
			"session_handle_token": dbus.MakeVariant(token),
		}).Err
	})
	if err != nil {
		p.Close()
		return nil, fmt.Errorf("create shortcut session: %w", err)
	}
	switch h := r.results["session_handle"].Value().(type) {
	case string:
		p.session = dbus.ObjectPath(h)
	case dbus.ObjectPath:
		p.session = h
	}
	if !p.session.IsValid() {
		p.Close()
		return nil, errors.New("create shortcut session: no session handle")
	}
	return p, nil
}

// dispatch routes signals until the connection closes (godbus then closes ch).
func (p *portal) dispatch(ch chan *dbus.Signal) {
	for sig := range ch {
		switch sig.Name {
		case ifaceRequest + ".Response":
			if len(sig.Body) < 2 {
				continue
			}
			code, _ := sig.Body[0].(uint32)
			results, _ := sig.Body[1].(map[string]dbus.Variant)
			p.mu.Lock()
			w := p.waiting[sig.Path]
			p.mu.Unlock()
			if w != nil {
				w <- response{code, results}
			}
		case ifaceShortcuts + ".Activated":
			if len(sig.Body) >= 2 && p.ours(sig.Body[0]) && sig.Body[1] == shortcutID {
				p.ev.pressed()
			}
		case ifaceShortcuts + ".ShortcutsChanged":
			if len(sig.Body) >= 2 && p.ours(sig.Body[0]) {
				p.ev.changed(triggerOf(sig.Body[1]))
			}
		}
	}
}

func (p *portal) ours(v any) bool {
	h, _ := v.(dbus.ObjectPath)
	return p.session != "" && h == p.session
}

// request runs a portal method that answers later through a Request object,
// and waits for that answer.
func (p *portal) request(call func(token string) error) (response, error) {
	token := fmt.Sprintf("jbnplayer%d", p.n.Add(1))
	path := dbus.ObjectPath(fmt.Sprintf("%s/request/%s/%s", portalPath, p.sender, token))
	w := make(chan response, 1)
	p.mu.Lock()
	p.waiting[path] = w // before the call: the answer may come at once
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.waiting, path)
		p.mu.Unlock()
	}()
	if err := call(token); err != nil {
		return response{}, err
	}
	select {
	case r := <-w:
		switch r.code {
		case 0:
			return r, nil
		case 1:
			return r, errors.New("the desktop request was cancelled")
		default:
			return r, errors.New("the desktop refused the request")
		}
	case <-p.done:
		return response{}, errClosed
	}
}

// Bind proposes the keys; the desktop asks the user the first time only and
// keeps the user's choice afterwards.
func (p *portal) Bind(preferred string) (string, error) {
	type shortcut struct {
		ID   string
		Opts map[string]dbus.Variant
	}
	r, err := p.request(func(token string) error {
		return p.obj.Call(ifaceShortcuts+".BindShortcuts", 0, p.session,
			[]shortcut{{shortcutID, map[string]dbus.Variant{
				"description":       dbus.MakeVariant(shortcutText),
				"preferred_trigger": dbus.MakeVariant(preferred),
			}}},
			"", map[string]dbus.Variant{"handle_token": dbus.MakeVariant(token)}).Err
	})
	if err != nil {
		return "", err
	}
	return triggerOf(r.results["shortcuts"].Value()), nil
}

func (p *portal) Configurable() bool { return p.version >= 2 }

// Configure opens the desktop's dialog for our shortcut (portal version 2).
func (p *portal) Configure() error {
	if !p.Configurable() {
		return errors.New("this desktop changes shortcuts only in its own settings")
	}
	return p.obj.Call(ifaceShortcuts+".ConfigureShortcuts", 0, p.session, "", map[string]dbus.Variant{}).Err
}

// Close ends the session (the desktop keeps the keys for next time) and the
// connection.
func (p *portal) Close() {
	p.once.Do(func() {
		if p.session.IsValid() {
			_ = p.conn.Object(portalDest, p.session).Call("org.freedesktop.portal.Session.Close", 0).Err
		}
		close(p.done)
		p.conn.Close()
	})
}

// triggerOf reads the keys of our shortcut from an a(sa{sv}) list.
func triggerOf(v any) string {
	list, _ := v.([][]any)
	for _, item := range list {
		if len(item) < 2 || item[0] != shortcutID {
			continue
		}
		opts, _ := item[1].(map[string]dbus.Variant)
		t, _ := opts["trigger_description"].Value().(string)
		return t
	}
	return ""
}
