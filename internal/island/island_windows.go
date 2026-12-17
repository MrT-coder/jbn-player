//go:build windows

package island

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/jchv/go-webview2"

	"jbnplayer/internal/ipc"
	"jbnplayer/internal/store"
)

// Run opens the popup and blocks until it is closed.
func Run() error {
	runtime.LockOSThread() // the window, its hook and its message loop must share one OS thread
	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	// A popup that was just closed may still be shutting its WebView2 down and
	// holding the data folder: retry for a few seconds before giving up.
	sizes := loadWindowSizes()
	size := sizes.Size()
	unhook := placeAtCreation(size.W, size.H, sizes.Wide) // the window is born in its final place, no jump from the left
	var w webview2.WebView
	for attempt := 0; attempt < 8 && w == nil; attempt++ {
		if attempt > 0 {
			time.Sleep(400 * time.Millisecond)
		}
		w = webview2.NewWithOptions(webview2.WebViewOptions{
			AutoFocus: true,
			DataPath:  filepath.Join(cache, "jbn-player", "webview"),
			WindowOptions: webview2.WindowOptions{
				Title: "jbn-player", Width: uint(size.W), Height: uint(size.H),
			},
		})
	}
	unhook()
	if w == nil {
		return errors.New("WebView2 runtime is not available")
	}
	defer w.Destroy()

	ipcPath, err := ipc.DefaultPath()
	if err != nil {
		return err
	}
	closeWindow := func() { w.Dispatch(w.Terminate) }
	if err := w.Bind("closeIsland", closeWindow); err != nil {
		return err
	}
	if err := w.Bind("startDrag", func() { dragWindow(uintptr(w.Window())) }); err != nil {
		return err
	}
	hwnd := uintptr(w.Window())
	var sizesMu sync.Mutex // the page's calls, the resize loop and watchFocus
	locked := func(f func()) { sizesMu.Lock(); defer sizesMu.Unlock(); f() }
	isWide := func() (wide bool) { locked(func() { wide = sizes.Wide }); return wide }
	for name, fn := range map[string]any{
		"startResize": func(edge string) {
			go func() {
				resizeWindow(hwnd, edge, isWide())
				locked(func() {
					b, was := windowBox(hwnd), sizes.Wide
					sizes.record(b.W, b.H)
					if sizes.Wide != was {
						moveTo(hwnd, b, sizes.Wide)
						setListed(hwnd, sizes.Wide)
					}
				})
			}()
		},
		// Off the window's thread: SetWindowPos sends it messages, and
		// WebView2 is inside this very call.
		"toggleWide": func() { go locked(func() { toggleWide(hwnd, sizes) }) },
	} {
		if err := w.Bind(name, fn); err != nil {
			return err
		}
	}
	stylePopup(hwnd, sizes)
	watchFocus(hwnd, isWide, closeWindow)

	svc, err := openService(path, ipcPath, cache)
	if err != nil {
		return err
	}
	for name, fn := range svc.bindings() {
		if err := w.Bind(name, fn); err != nil {
			return err
		}
	}
	doc, err := page()
	if err != nil {
		return err
	}
	w.SetHtml(doc)
	w.Run()
	return nil
}
