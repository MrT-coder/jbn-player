package island

import (
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"

	"jbnplayer/internal/ipc"
	"jbnplayer/internal/settings"
	"jbnplayer/internal/store"
)

// On Linux the popup is a GTK 3 window holding a WebKitGTK web view. Both
// libraries are loaded at runtime with purego (no cgo), like libmpv. GTK must
// be driven from one OS thread: the one that runs Run. Go code that is not on
// it (the service calls, which can block on the network) hands its GTK work
// to that thread with dispatch.

func init() {
	// The main goroutine stays on the main OS thread, where GTK expects to
	// run. Harmless for the tray process, which does not load GTK.
	runtime.LockOSThread()
}

// gList is GList.
type gList struct {
	data       uintptr
	next, prev *gList
}

// gdkRect is GdkRectangle.
type gdkRect struct{ X, Y, W, H int32 }

// GTK, GDK, GLib and WebKitGTK entry points, filled in by loadGTK.
var (
	gdkSetAllowedBackends       func(backends string)
	gtkInitCheck                func(argc, argv uintptr) bool
	gtkWindowNew                func(typ int32) uintptr
	gtkWindowSetTitle           func(w uintptr, title string)
	gtkWindowSetDefaultSize     func(w uintptr, width, height int32)
	gtkWindowSetDecorated       func(w uintptr, on bool)
	gtkWindowSetResizable       func(w uintptr, on bool)
	gtkWindowSetTypeHint        func(w uintptr, hint int32)
	gtkWindowSetKeepAbove       func(w uintptr, on bool)
	gtkWindowSetSkipTaskbarHint func(w uintptr, on bool)
	gtkWindowSetSkipPagerHint   func(w uintptr, on bool)
	gtkWindowMove               func(w uintptr, x, y int32)
	gtkWindowIsActive           func(w uintptr) bool
	gtkWindowBeginMoveDrag      func(w uintptr, button, rootX, rootY int32, timestamp uint32)
	gtkWindowBeginResizeDrag    func(w uintptr, edge, button, rootX, rootY int32, timestamp uint32)
	gtkWindowResize             func(w uintptr, width, height int32)
	gtkWindowGetSize            func(w uintptr, width, height *int32)
	gtkWindowGetPosition        func(w uintptr, x, y *int32)
	gtkWidgetSetSizeRequest     func(w uintptr, width, height int32)
	gtkWindowPresent            func(w uintptr)
	gtkContainerAdd             func(container, child uintptr)
	gtkWidgetShowAll            func(w uintptr)
	gtkWidgetDestroy            func(w uintptr)
	gtkWidgetGetMapped          func(w uintptr) bool
	gtkWindowListToplevels      func() *gList
	gtkGrabGetCurrent           func() uintptr
	gtkMain                     func()
	gtkMainQuit                 func()

	gdkDisplayGetDefault        func() uintptr
	gdkDisplayGetDefaultSeat    func(d uintptr) uintptr
	gdkSeatGetPointer           func(seat uintptr) uintptr
	gdkDeviceGetPosition        func(dev, screen uintptr, x, y *int32)
	gdkDisplayGetMonitorAtPoint func(d uintptr, x, y int32) uintptr
	gdkMonitorGetWorkarea       func(m uintptr, r *gdkRect)
	gdkScreenGetDefault         func() uintptr
	gdkScreenGetResolution      func(screen uintptr) float64

	gSignalConnectData func(instance uintptr, signal string, handler, data, destroy uintptr, flags int32) uint64
	gIdleAdd           func(fn, data uintptr) uint32
	gTimeoutAdd        func(ms uint32, fn, data uintptr) uint32
	gFree              func(p *byte)
	gListFree          func(l *gList)

	wkUCMNew             func() uintptr
	wkUCMRegisterHandler func(ucm uintptr, name string) bool
	wkUCMAddScript       func(ucm, script uintptr)
	wkUserScriptNew      func(source string, frames, when int32, allow, block uintptr) uintptr
	wkUserScriptUnref    func(script uintptr)
	wkUserStyleNew       func(source string, frames, level int32, allow, block uintptr) uintptr
	wkUserStyleUnref     func(sheet uintptr)
	wkUCMAddStyle        func(ucm, sheet uintptr)
	wkViewNewWithUCM     func(ucm uintptr) uintptr
	wkViewLoadHTML       func(view uintptr, html string, baseURI uintptr)
	wkViewSetZoomLevel   func(view uintptr, level float64)
	wkViewEvaluateJS     func(view uintptr, script string, length int64, world, sourceURI, cancellable, cb, data uintptr)
	wkViewRunJS          func(view uintptr, script string, cancellable, cb, data uintptr)
	wkJSResultGetValue   func(result uintptr) uintptr
	jscValueToString     func(value uintptr) *byte
)

// openFirst dlopens the first library of names that exists.
func openFirst(names ...string) (uintptr, error) {
	var last error
	for _, n := range names {
		h, err := purego.Dlopen(n, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		last = err
	}
	return 0, last
}

// bindSym points fptr at symbol name of lib; unlike purego.RegisterLibFunc it
// reports a missing symbol instead of panicking.
func bindSym(lib uintptr, fptr any, name string) error {
	sym, err := purego.Dlsym(lib, name)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	purego.RegisterFunc(fptr, sym)
	return nil
}

const installHint = "install WebKitGTK 4.1 (Arch: webkit2gtk-4.1, Debian/Ubuntu: libwebkit2gtk-4.1-0, Fedora: webkit2gtk4.1)"

func loadGTK() error {
	gtk, err := openFirst("libgtk-3.so.0")
	if err != nil {
		return fmt.Errorf("GTK 3 not found (%v): %s", err, installHint)
	}
	gdk, err := openFirst("libgdk-3.so.0")
	if err != nil {
		return err
	}
	gobject, err := openFirst("libgobject-2.0.so.0")
	if err != nil {
		return err
	}
	glib, err := openFirst("libglib-2.0.so.0")
	if err != nil {
		return err
	}
	wk, err := openFirst("libwebkit2gtk-4.1.so.0", "libwebkit2gtk-4.0.so.37")
	if err != nil {
		return fmt.Errorf("WebKitGTK not found (%v): %s", err, installHint)
	}
	jsc, err := openFirst("libjavascriptcoregtk-4.1.so.0", "libjavascriptcoregtk-4.0.so.18")
	if err != nil {
		return err
	}
	syms := []struct {
		lib  uintptr
		fptr any
		name string
	}{
		{gdk, &gdkSetAllowedBackends, "gdk_set_allowed_backends"},
		{gtk, &gtkInitCheck, "gtk_init_check"},
		{gtk, &gtkWindowNew, "gtk_window_new"},
		{gtk, &gtkWindowSetTitle, "gtk_window_set_title"},
		{gtk, &gtkWindowSetDefaultSize, "gtk_window_set_default_size"},
		{gtk, &gtkWindowSetDecorated, "gtk_window_set_decorated"},
		{gtk, &gtkWindowSetResizable, "gtk_window_set_resizable"},
		{gtk, &gtkWindowSetTypeHint, "gtk_window_set_type_hint"},
		{gtk, &gtkWindowSetKeepAbove, "gtk_window_set_keep_above"},
		{gtk, &gtkWindowSetSkipTaskbarHint, "gtk_window_set_skip_taskbar_hint"},
		{gtk, &gtkWindowSetSkipPagerHint, "gtk_window_set_skip_pager_hint"},
		{gtk, &gtkWindowMove, "gtk_window_move"},
		{gtk, &gtkWindowIsActive, "gtk_window_is_active"},
		{gtk, &gtkWindowBeginMoveDrag, "gtk_window_begin_move_drag"},
		{gtk, &gtkWindowBeginResizeDrag, "gtk_window_begin_resize_drag"},
		{gtk, &gtkWindowResize, "gtk_window_resize"},
		{gtk, &gtkWindowGetSize, "gtk_window_get_size"},
		{gtk, &gtkWindowGetPosition, "gtk_window_get_position"},
		{gtk, &gtkWidgetSetSizeRequest, "gtk_widget_set_size_request"},
		{gtk, &gtkWindowPresent, "gtk_window_present"},
		{gtk, &gtkContainerAdd, "gtk_container_add"},
		{gtk, &gtkWidgetShowAll, "gtk_widget_show_all"},
		{gtk, &gtkWidgetDestroy, "gtk_widget_destroy"},
		{gtk, &gtkWidgetGetMapped, "gtk_widget_get_mapped"},
		{gtk, &gtkWindowListToplevels, "gtk_window_list_toplevels"},
		{gtk, &gtkGrabGetCurrent, "gtk_grab_get_current"},
		{gtk, &gtkMain, "gtk_main"},
		{gtk, &gtkMainQuit, "gtk_main_quit"},
		{gdk, &gdkDisplayGetDefault, "gdk_display_get_default"},
		{gdk, &gdkDisplayGetDefaultSeat, "gdk_display_get_default_seat"},
		{gdk, &gdkSeatGetPointer, "gdk_seat_get_pointer"},
		{gdk, &gdkDeviceGetPosition, "gdk_device_get_position"},
		{gdk, &gdkDisplayGetMonitorAtPoint, "gdk_display_get_monitor_at_point"},
		{gdk, &gdkMonitorGetWorkarea, "gdk_monitor_get_workarea"},
		{gdk, &gdkScreenGetDefault, "gdk_screen_get_default"},
		{gdk, &gdkScreenGetResolution, "gdk_screen_get_resolution"},
		{gobject, &gSignalConnectData, "g_signal_connect_data"},
		{glib, &gIdleAdd, "g_idle_add"},
		{glib, &gTimeoutAdd, "g_timeout_add"},
		{glib, &gFree, "g_free"},
		{glib, &gListFree, "g_list_free"},
		{wk, &wkUCMNew, "webkit_user_content_manager_new"},
		{wk, &wkUCMRegisterHandler, "webkit_user_content_manager_register_script_message_handler"},
		{wk, &wkUCMAddScript, "webkit_user_content_manager_add_script"},
		{wk, &wkUserScriptNew, "webkit_user_script_new"},
		{wk, &wkUserScriptUnref, "webkit_user_script_unref"},
		{wk, &wkUserStyleNew, "webkit_user_style_sheet_new"},
		{wk, &wkUserStyleUnref, "webkit_user_style_sheet_unref"},
		{wk, &wkUCMAddStyle, "webkit_user_content_manager_add_style_sheet"},
		{wk, &wkViewNewWithUCM, "webkit_web_view_new_with_user_content_manager"},
		{wk, &wkViewLoadHTML, "webkit_web_view_load_html"},
		{wk, &wkViewSetZoomLevel, "webkit_web_view_set_zoom_level"},
		{wk, &wkJSResultGetValue, "webkit_javascript_result_get_js_value"},
		{jsc, &jscValueToString, "jsc_value_to_string"},
	}
	for _, s := range syms {
		if err := bindSym(s.lib, s.fptr, s.name); err != nil {
			return err
		}
	}
	// evaluate_javascript is WebKitGTK 2.40+; run_javascript is older (and
	// deprecated since).
	if bindSym(wk, &wkViewEvaluateJS, "webkit_web_view_evaluate_javascript") != nil {
		wkViewEvaluateJS = nil
		if err := bindSym(wk, &wkViewRunJS, "webkit_web_view_run_javascript"); err != nil {
			return err
		}
	}
	return nil
}

// gtkCSS fixes what WebKitGTK draws differently from WebView2: a <select>
// keeps the light GTK theme unless its native look is turned off, so draw
// the arrow here (the page's own CSS stays the same on both platforms).
const gtkCSS = `select {
  -webkit-appearance: none !important; appearance: none !important; padding-right: 30px;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='6'%3E%3Cpath d='M0 0l5 6 5-6z' fill='%239a9aa8'/%3E%3C/svg%3E") !important;
  background-repeat: no-repeat !important; background-position: right 11px center !important;
}`

// goString copies a NUL-terminated C string.
func goString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

// dispatch runs f on the GTK thread (g_idle_add is safe from any thread).
var (
	queueMu sync.Mutex
	queue   []func()
	idleCB  = purego.NewCallback(func(data uintptr) uintptr {
		queueMu.Lock()
		fs := queue
		queue = nil
		queueMu.Unlock()
		for _, f := range fs {
			f()
		}
		return 0 // G_SOURCE_REMOVE
	})
)

func dispatch(f func()) {
	queueMu.Lock()
	queue = append(queue, f)
	first := len(queue) == 1
	queueMu.Unlock()
	if first {
		gIdleAdd(idleCB, 0)
	}
}

// popup is the window; only touched on the GTK thread.
type popup struct {
	win, view uintptr
	scale     float64 // GTK units per page pixel
	sizes     *windowSizes
	set       [2]int32 // the size the program gave the window, in GTK units
	changes   int      // configure events waiting for resized
	hadFocus  bool
	closed    bool
}

func (p *popup) close() {
	if !p.closed {
		p.closed = true
		gtkWidgetDestroy(p.win) // "destroy" quits the main loop
	}
}

// menuShowing reports whether another window of this process is on screen,
// or holds a grab: the list of an open <select>.
func (p *popup) menuShowing() bool {
	if gtkGrabGetCurrent() != 0 {
		return true
	}
	list := gtkWindowListToplevels()
	defer gListFree(list)
	for n := list; n != nil; n = n.next {
		if n.data != p.win && gtkWidgetGetMapped(n.data) {
			return true
		}
	}
	return false
}

func (p *popup) eval(script string) {
	if p.closed || script == "" {
		return
	}
	if wkViewEvaluateJS != nil {
		wkViewEvaluateJS(p.view, script, -1, 0, 0, 0, 0, 0)
	} else {
		wkViewRunJS(p.view, script, 0, 0, 0)
	}
}

// pointer returns the mouse position in screen coordinates.
func pointer() (x, y int32) {
	d := gdkDisplayGetDefault()
	if d == 0 {
		return 0, 0
	}
	gdkDeviceGetPosition(gdkSeatGetPointer(gdkDisplayGetDefaultSeat(d)), 0, &x, &y)
	return x, y
}

// place puts the window next to the mouse (which just clicked the tray icon)
// on the side of the screen where the panel is. Under X11 (XWayland
// included) the window manager honors it; a native Wayland window is placed
// by the compositor and this has no effect.
func (p *popup) place() {
	cx, cy := pointer()
	mon := gdkDisplayGetMonitorAtPoint(gdkDisplayGetDefault(), cx, cy)
	if mon == 0 {
		return
	}
	wa := workArea(mon)
	s := p.sizes.Size()
	w, h := fit(p.units(s.W), p.units(s.H), wa)
	x, y := placeNear(int(cx), int(cy), w, h, wa.X, wa.Y, wa.W, wa.H)
	p.resize(w, h)
	gtkWindowMove(p.win, int32(x), int32(y))
}

func workArea(mon uintptr) box {
	var r gdkRect
	gdkMonitorGetWorkarea(mon, &r)
	return box{int(r.X), int(r.Y), int(r.W), int(r.H)}
}

// units turns page pixels into GTK units.
func (p *popup) units(px int) int { return int(math.Round(float64(px) * p.scale)) }

// applyMode makes a compact window behave like a tray popup and a wide one
// like a normal window, which other windows may cover and the taskbar and
// Alt+Tab list. A utility window is in neither, but tiling window managers
// (i3, sway...) float it instead of tiling it like an app.
func (p *popup) applyMode() {
	hint := int32(5) // GDK_WINDOW_TYPE_HINT_UTILITY
	if p.sizes.Wide {
		hint = 0 // GDK_WINDOW_TYPE_HINT_NORMAL
	}
	gtkWindowSetTypeHint(p.win, hint)
	gtkWindowSetKeepAbove(p.win, !p.sizes.Wide)
	gtkWindowSetSkipTaskbarHint(p.win, !p.sizes.Wide)
	gtkWindowSetSkipPagerHint(p.win, !p.sizes.Wide)
}

func (p *popup) resize(w, h int) {
	p.set = [2]int32{int32(w), int32(h)}
	gtkWindowResize(p.win, p.set[0], p.set[1])
}

// resized remembers the size the user left the window at.
func (p *popup) resized() {
	if p.closed {
		return
	}
	var w, h int32
	gtkWindowGetSize(p.win, &w, &h)
	if p.set == [2]int32{w, h} {
		return // not the user's doing; it may be smaller than theirs to fit this screen
	}
	p.set = [2]int32{w, h}
	p.sizes.record(int(math.Round(float64(w)/p.scale)), int(math.Round(float64(h)/p.scale)))
	p.applyMode()
}

// toggleWide switches between the compact and the wide size.
func (p *popup) toggleWide() {
	if p.closed {
		return
	}
	var x, y, w, h int32
	gtkWindowGetPosition(p.win, &x, &y)
	gtkWindowGetSize(p.win, &w, &h)
	s := p.sizes.toggle()
	nw, nh := p.units(s.W), p.units(s.H)
	if mon := gdkDisplayGetMonitorAtPoint(gdkDisplayGetDefault(), x+w/2, y+h/2); mon != 0 {
		b := regrow(box{int(x), int(y), int(w), int(h)}, nw, nh, workArea(mon))
		nw, nh = b.W, b.H
		gtkWindowMove(p.win, int32(b.X), int32(b.Y))
	}
	p.resize(nw, nh)
	p.applyMode()
}

// gdkEdges maps the page's handles to GdkWindowEdge.
var gdkEdges = map[string]int32{"nw": 0, "n": 1, "ne": 2, "w": 3, "e": 4, "sw": 5, "s": 6, "se": 7}

// placeNear computes the top-left corner of a w x h popup for a click at
// (cx, cy) on a work area: centered on the click horizontally, against the
// bottom or top edge (whichever is closer to the click), always inside it.
func placeNear(cx, cy, w, h, waX, waY, waW, waH int) (x, y int) {
	x = clamp(cx-w/2, waX+popupMargin, waX+waW-w-popupMargin)
	if cy >= waY+waH/2 {
		y = waY + waH - h - popupMargin
	} else {
		y = waY + popupMargin
	}
	return x, clamp(y, waY, waY+waH-h)
}

// scaleFor turns the screen resolution GDK reports (Xft.dpi; -1 when unset)
// into the factor the popup is drawn at. Under X11, XWayland included, GTK 3
// leaves scaling to the application: KDE at 125% sets Xft.dpi to 120 and
// expects the window and its contents 1.25 times larger. WebView2 does this
// on its own on Windows. Under native Wayland GTK scales the window itself
// and the resolution stays at 96, so the factor is 1.
func scaleFor(dpi float64) float64 {
	if dpi <= 96 {
		return 1
	}
	return min(dpi/96, 3)
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	return max(lo, min(v, hi))
}

// Run opens the popup and blocks until it is closed.
func Run() error {
	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	ipcPath, err := ipc.DefaultPath()
	if err != nil {
		return err
	}
	svc, err := openService(path, ipcPath, cache)
	if err != nil {
		return err
	}
	doc, err := page()
	if err != nil {
		return err
	}
	if err := loadGTK(); err != nil {
		return err
	}

	// Prefer X11 (XWayland under a Wayland session): only there can a window
	// place itself next to the tray and start a move from the page. A
	// GDK_BACKEND set by the user is left alone.
	if os.Getenv("GDK_BACKEND") == "" {
		gdkSetAllowedBackends("x11,*")
	}
	if !gtkInitCheck(0, 0) {
		return errors.New("GTK could not open a display")
	}

	scale := scaleFor(gdkScreenGetResolution(gdkScreenGetDefault()))
	p := &popup{win: gtkWindowNew(0), scale: scale, sizes: loadWindowSizes()} // GTK_WINDOW_TOPLEVEL
	size := p.sizes.Size()
	gtkWindowSetTitle(p.win, "jbn-player")
	gtkWindowSetDefaultSize(p.win, int32(p.units(size.W)), int32(p.units(size.H)))
	log.Printf("popup %dx%d (scale %.2f)", size.W, size.H, scale)
	gtkWindowSetDecorated(p.win, false)
	gtkWindowSetResizable(p.win, true)
	gtkWidgetSetSizeRequest(p.win, int32(p.units(settings.MinWidth)), int32(p.units(settings.MinHeight)))
	p.applyMode()

	bindings := svc.bindings()
	bindings["closeIsland"] = func() { dispatch(p.close) }
	bindings["startDrag"] = func() {
		dispatch(func() {
			if p.closed {
				return
			}
			x, y := pointer()
			gtkWindowBeginMoveDrag(p.win, 1, x, y, 0) // button 1, GDK_CURRENT_TIME
		})
	}
	bindings["startResize"] = func(edge string) {
		dispatch(func() {
			if e, ok := gdkEdges[edge]; ok && !p.closed {
				x, y := pointer()
				gtkWindowBeginResizeDrag(p.win, e, 1, x, y, 0)
			}
		})
	}
	bindings["toggleWide"] = func() { dispatch(p.toggleWide) }
	names := make([]string, 0, len(bindings))
	for n := range bindings {
		names = append(names, n)
	}

	ucm := wkUCMNew()
	script := wkUserScriptNew(bridgeScript(names), 1, 0, 0, 0) // top frame, at document start
	wkUCMAddScript(ucm, script)
	wkUserScriptUnref(script)
	sheet := wkUserStyleNew(gtkCSS, 1, 1, 0, 0) // top frame, author level
	wkUCMAddStyle(ucm, sheet)
	wkUserStyleUnref(sheet)
	if !wkUCMRegisterHandler(ucm, "jbn") {
		return errors.New("WebKitGTK refused the script message handler")
	}
	// Calls arrive on the GTK thread; run them elsewhere (they may wait on the
	// network) and settle the promise back on the GTK thread.
	gSignalConnectData(ucm, "script-message-received::jbn", purego.NewCallback(func(_, result, _ uintptr) uintptr {
		s := jscValueToString(wkJSResultGetValue(result))
		msg := goString(s)
		gFree(s)
		go func() {
			if reply := handleCall(msg, bindings); reply != "" {
				dispatch(func() { p.eval(reply) })
			}
		}()
		return 0
	}), 0, 0, 0)

	p.view = wkViewNewWithUCM(ucm)
	wkViewSetZoomLevel(p.view, scale) // the page fills the scaled window at the size it was designed for
	gtkContainerAdd(p.win, p.view)
	// No "Reload / Inspect" menu on right click.
	gSignalConnectData(p.view, "context-menu", purego.NewCallback(func(_, _, _, _, _ uintptr) uintptr { return 1 }), 0, 0, 0)

	gSignalConnectData(p.win, "destroy", purego.NewCallback(func(_, _ uintptr) uintptr {
		p.closed = true
		gtkMainQuit()
		return 0
	}), 0, 0, 0)
	// Close when another window takes the focus, like a tray popup; a wide
	// window is there to work with and stays until it is closed. It never
	// fires before the popup had the focus once. A <select> list is a window
	// of its own (WebKitGTK shows it as a GTK menu) and takes the focus: while
	// one is showing, look again a moment later instead of closing, so a click
	// outside that dismisses the list still closes the popup afterwards.
	var focusCheck uintptr
	focusCheck = purego.NewCallback(func(_ uintptr) uintptr {
		switch {
		case p.closed || p.sizes.Wide || gtkWindowIsActive(p.win):
		case p.menuShowing():
			gTimeoutAdd(250, focusCheck, 0)
		default:
			p.close()
		}
		return 0
	})
	gSignalConnectData(p.win, "focus-in-event", purego.NewCallback(func(_, _, _ uintptr) uintptr {
		p.hadFocus = true
		return 0
	}), 0, 0, 0)
	gSignalConnectData(p.win, "focus-out-event", purego.NewCallback(func(_, _, _ uintptr) uintptr {
		if p.hadFocus {
			gTimeoutAdd(250, focusCheck, 0)
		}
		return 0
	}), 0, 0, 0)
	// A drag of the window's edges sends many of these: look once it is over.
	settled := purego.NewCallback(func(_ uintptr) uintptr {
		if p.changes--; p.changes == 0 {
			p.resized()
		}
		return 0
	})
	gSignalConnectData(p.win, "configure-event", purego.NewCallback(func(_, _, _ uintptr) uintptr {
		p.changes++
		gTimeoutAdd(250, settled, 0)
		return 0
	}), 0, 0, 0)
	// The tray process closes the popup with SIGTERM (island.Close). Go
	// receives it (glib's own handler would replace the Go runtime's) and
	// hands the close to the GTK thread.
	term := make(chan os.Signal, 1)
	signal.Notify(term, syscall.SIGTERM)
	go func() {
		<-term
		dispatch(p.close)
	}()

	p.place()
	wkViewLoadHTML(p.view, doc, 0)
	gtkWidgetShowAll(p.win)
	gtkWindowPresent(p.win)
	gtkMain()
	log.Println("popup closed")
	return nil
}
