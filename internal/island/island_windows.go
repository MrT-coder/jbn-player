//go:build windows

package island

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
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
	unhook := placeAtCreation() // the window is born in its final place, no jump from the left
	var w webview2.WebView
	for attempt := 0; attempt < 8 && w == nil; attempt++ {
		if attempt > 0 {
			time.Sleep(400 * time.Millisecond)
		}
		w = webview2.NewWithOptions(webview2.WebViewOptions{
			AutoFocus: true,
			DataPath:  filepath.Join(cache, "jbn-player", "webview"),
			WindowOptions: webview2.WindowOptions{
				Title: "jbn-player", Width: popupW, Height: popupH,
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
	stylePopup(uintptr(w.Window()))
	watchFocus(uintptr(w.Window()), closeWindow)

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
