// Package island is the small popup opened from the tray icon. It runs in its
// own short-lived process (jbn-player --island): when the window closes the
// process exits and every web view child process goes with it. The window is
// WebView2 on Windows and WebKitGTK on Linux; the page and the Go functions it
// calls are the same on both.
package island

import (
	"embed"
	"path/filepath"
	"strings"

	"jbnplayer/internal/settings"
)

// popupMargin is the popup's gap to the screen edges (sizes: settings.Window).
const popupMargin = 12

//go:embed ui/index.html ui/style.css ui/app.js ui/vendor/preact-htm.js
var uiFS embed.FS

// page inlines CSS and scripts into one document: SetHtml has no origin, so
// relative file references would not load.
func page() (string, error) {
	read := func(name string) (string, error) {
		b, err := uiFS.ReadFile("ui/" + name)
		return string(b), err
	}
	index, err := read("index.html")
	if err != nil {
		return "", err
	}
	for _, a := range [][2]string{{"/*__CSS__*/", "style.css"}, {"/*__VENDOR__*/", "vendor/preact-htm.js"}, {"/*__APP__*/", "app.js"}} {
		body, err := read(a[1])
		if err != nil {
			return "", err
		}
		index = strings.Replace(index, a[0], body, 1)
	}
	return index, nil
}

// newService builds the service behind the page. cache is the user cache dir.
func openService(serversPath, ipcPath, cache string) (*service, error) {
	appearancePath, err := settings.AppearancePath()
	if err != nil {
		return nil, err
	}
	return &service{path: serversPath, ipcPath: ipcPath, libDir: filepath.Join(cache, "jbn-player"), appearancePath: appearancePath}, nil
}

// bindings are the Go functions the page calls as window.<name>(...), each
// returning a promise. The window adds closeIsland, startDrag,
// startResize and toggleWide.
func (svc *service) bindings() map[string]any {
	return map[string]any{
		"getServers":       svc.GetServers,
		"testServer":       svc.TestServer,
		"saveServer":       svc.SaveServer,
		"deleteServer":     svc.DeleteServer,
		"setActive":        svc.SetActive,
		"albums":           svc.Albums,
		"albumTracks":      svc.AlbumTracks,
		"searchLibrary":    svc.SearchLibrary,
		"playerState":      svc.PlayerState,
		"playerQueue":      svc.PlayerQueue,
		"getAppearance":    svc.GetAppearance,
		"setAppearance":    svc.SetAppearance,
		"audioInfo":        svc.AudioInfo,
		"audioDo":          svc.AudioDo,
		"syncInfo":         svc.SyncInfo,
		"syncLibrary":      svc.SyncLibrary,
		"songs":            svc.Songs,
		"playlists":        svc.Playlists,
		"playlistTracks":   svc.PlaylistTracks,
		"playAll":          svc.PlayAll,
		"playerDo":         svc.PlayerDo,
		"offlineStatus":    svc.OfflineStatus,
		"offlineIDs":       svc.OfflineIDs,
		"offlineDo":        svc.OfflineDo,
		"offlineAll":       svc.OfflineAll,
		"getSongkey":       svc.GetSongkey,
		"saveSongkey":      svc.SaveSongkey,
		"songkeyAdd":       svc.SongkeyAdd,
		"songkeyJobs":      svc.SongkeyJobs,
		"songkeyDismiss":   svc.SongkeyDismiss,
		"songkeyDownloads": svc.SongkeyDownloads,
		"songkeyPlaylists": svc.SongkeyPlaylists,
		"songkeyClear":     svc.SongkeyClear,
		"songkeyRetry":     svc.SongkeyRetry,
		"getHotkey":        svc.GetHotkey,
		"hotkeyDo":         svc.HotkeyDo,
		"serverStatus":     svc.ServerStatus,
		"mixOptions":       svc.MixOptions,
		"mixCount":         svc.MixCount,
		"playMix":          svc.PlayMix,
		"updateInfo":       svc.UpdateInfo,
		"updateDo":         svc.UpdateDo,
	}
}
