# jbn-player

A very light music player for Windows and Linux that lives in the system tray and plays from
your own [Navidrome](https://www.navidrome.org/) server (Subsonic API).

Think of it as a desktop companion for people who already stream their library
from Navidrome on their phone and want the same thing on the PC without running
a heavy app all day.

> Early version (v0.x): expect rough edges.

## What problem it solves

Most desktop players are either a full app that sits on hundreds of MB of RAM,
or a browser tab you have to keep open. jbn-player takes a different approach:

- **Light as a process.** The background process only plays audio: a tray icon
  and a menu. No UI toolkit is loaded while it is idle, and CPU stays near 0%
  while a song plays.
- **A small popup instead of a full app.** Left-click the tray icon and a compact
  window opens next to the tray. When you close it, the window process
  exits and its memory is released.
- **Works when the server is off.** Mark songs, albums or playlists as offline
  and they play from local files. If a local copy exists it is used; otherwise
  the song is streamed. When the server cannot be reached (no network, server
  off, wrong address or password), the popup switches to offline mode: a small
  no-network icon appears in its top-right corner, and albums, songs, playlists
  and search show only the downloaded music, with their covers. Click the icon
  to check again; the popup also checks on open and every 30 seconds while it
  is open. While the server is reachable and the popup is open, the covers of
  downloaded songs are saved next to them (one per album, only once).

## Features

- Browse albums, search, all-songs list and playlists
- One play queue: play next, add to queue, shuffle, drag to reorder; clicking a
  song plays it inside the queue you already have instead of replacing it
- Smarter shuffle: shuffle spreads each artist across the queue; "Shuffle all"
  plays favorites, high ratings and often played songs first more often and
  rests what you played in the last week; "Mix" (Songs tab) plays the genres
  and decades you pick, the same way. Run a library sync once after updating
  so the local copy has genres, years and listening stats.
- Seek bar in Now playing and a progress line on the mini player
- Offline copies per song, album or playlist, with "Download all" and a select
  mode; only fetches what is not stored yet; custom offline folder
- Add music from YouTube through [songkey](https://github.com/MrT-coder/songkey):
  paste a link in Playlists and follow it until the song reaches your library
  playlist; a YouTube playlist is followed song by song, and a download that
  failed shows when it is tried again (set the songkey URL and API token in
  Settings; the token is stored encrypted and never reaches the window's web
  page)
- A global keyboard shortcut (Ctrl+Alt+J by default) opens and closes the
  popup from anywhere, even inside a game; change it or turn it off in
  Settings > Shortcut, which refuses a combination another application already
  registered (Windows). On Linux the desktop asks you once and then owns the
  keys (see "Keyboard shortcut on Linux" below)
- Every link goes to songkey's library playlist; with a songkey that supports it
  you can also pick one more playlist for it
- Downloads tab: everything songkey is doing, including what you sent from the
  phone, plus what failed (and why, with a retry button) or finished in the
  last 24 hours. "Clear" empties a list here and in MeTube (the latter needs a
  songkey with that feature; the files are kept unless MeTube runs with
  `DELETE_FILE_ON_TRASHCAN=true`)
- Resizable window: drag any edge, or press Ctrl+E (or the corner button) to
  switch between a compact and a wide size; both are remembered. The compact
  one closes when you click elsewhere, the wide one stays until you close it
  and shows up in Alt+Tab
- Volume, output device selection and equalizer
- Accent color and background tone
- Multiple formats and gapless playback (through libmpv)
- Passwords and the songkey token are stored encrypted (Windows DPAPI; on
  Linux AES-GCM with a key only your user can read)

## Install

You need a Navidrome server you can reach by URL.

### Windows

Requires Windows 11 (64-bit). Open PowerShell and run:

```powershell
irm https://raw.githubusercontent.com/MrT-coder/jbn-player/main/install.ps1 | iex
```

It installs to `%LOCALAPPDATA%\Programs\jbn-player` (no admin needed), downloads
the audio engine (`libmpv-2.dll`) from its upstream build project, adds a Start
menu shortcut and starts the player. Run it again to update.

Prefer to read before you run? The script is [`install.ps1`](install.ps1). You can
also download `jbn-player-windows-x64.zip` from the Releases page and put
`libmpv-2.dll` next to `jbn-player.exe` yourself.

### Linux

Requires a 64-bit desktop with a system tray (KDE Plasma, or GNOME with the
AppIndicator extension, and most others), plus two packages from your
distribution: libmpv (audio) and WebKitGTK 4.1 (the popup).

```sh
# Arch / CachyOS / Manjaro
sudo pacman -S --needed mpv webkit2gtk-4.1
# Debian / Ubuntu
sudo apt install libmpv2 libwebkit2gtk-4.1-0
# Fedora
sudo dnf install mpv-libs webkit2gtk4.1
```

Then run:

```sh
curl -fsSL https://raw.githubusercontent.com/MrT-coder/jbn-player/main/install.sh | sh
```

It installs `~/.local/bin/jbn-player` and a menu entry (no root needed) and
starts the player. Run it again to update. The script is
[`install.sh`](install.sh); you can also unpack `jbn-player-linux-x64.tar.gz`
from the Releases page by hand. To start it with your session, copy
`~/.local/share/applications/jbn-player.desktop` into `~/.config/autostart/`.

Manual install from the Releases page:

```sh
tar -xzf jbn-player-linux-x64.tar.gz
install -Dm755 jbn-player ~/.local/bin/jbn-player
mkdir -p ~/.local/share/applications
sed "s|^Exec=jbn-player|Exec=$HOME/.local/bin/jbn-player|" jbn-player.desktop \
  > ~/.local/share/applications/jbn-player.desktop
~/.local/bin/jbn-player &
```

To uninstall, quit it from the tray menu and delete `~/.local/bin/jbn-player`
and `~/.local/share/applications/jbn-player.desktop` (your settings are in
`~/.config/jbn-player`, offline songs in `~/.local/share/jbn-player`).

**Keyboard shortcut on Linux.** jbn-player asks the desktop for its shortcut
through the XDG GlobalShortcuts portal. Tested on KDE Plasma 6 (Wayland);
desktops whose portal offers GlobalShortcuts (GNOME 48+, Hyprland) should work
the same way.

- The first time the player starts, the desktop asks you to confirm the
  shortcut (Ctrl+Alt+J is proposed). From then on the desktop owns the keys:
  Settings > Shortcut in the popup shows them, and Change opens the desktop's
  own dialog. On KDE you can also use System Settings > Keyboard > Shortcuts >
  jbn-player; press Apply there, or nothing is saved.
- A focused window that captures the whole keyboard (virtual machines, remote
  desktops) keeps the shortcut from firing while it has the focus.

Without the portal (Sway, GNOME before 48, X11 window managers), Settings >
Shortcut says so; add a shortcut in your desktop settings that runs:

```sh
/home/<your user>/.local/bin/jbn-player --toggle
```

Use the full path (shortcut settings do not expand `~`; `echo ~/.local/bin`
prints yours). It opens the popup, or closes it if it is open (the player must
be running).

- KDE Plasma: System Settings > Keyboard > Shortcuts > Add New > Command or
  Script, paste the command, then assign the keys.
- GNOME: Settings > Keyboard > View and Customize Shortcuts > Custom
  Shortcuts > +.

Other Linux notes:

- The popup runs through XWayland when it is available, so it can open next to
  the tray. Set `GDK_BACKEND=wayland` to run it as a native Wayland window (the
  compositor then decides where it opens).

### Update

When a new release is out, the popup shows a notice with an **Update** button
(Settings > About also shows your version and a **Check now** button). Update
runs the same install command shown above in the background: jbn-player closes
and starts again on the new version a few seconds later. If you installed it by
hand somewhere else, the notice asks you to run the install command instead.
Versions before v0.7.0 do not have this yet: update them once with the install
command.

## Use

1. Start jbn-player and look for the tray icon.
2. Left-click the icon, or press Ctrl+Alt+J (on Linux, the keys your desktop
   assigned), to open the popup (right-click for the menu: play/pause, next,
   previous, open, quit).
3. First run opens the server setup: enter your Navidrome URL, user and password.
4. Run a library sync, then browse or search and play.
5. For offline use, use the download action on a song, album or playlist, or the
   "Download all" / "Select" buttons in the Songs tab.

Settings live in `%APPDATA%\jbn-player` (Linux: `~/.config/jbn-player`).
Offline songs are stored in `%LOCALAPPDATA%\jbn-player\offline\<server id>`
(Linux: `~/.local/share/jbn-player/offline/<server id>`) unless you choose another
folder in Settings > Offline.

## Privacy and safety

- It talks to the server you configure and, to look for updates, to GitHub:
  at most once a day, only while the popup is open, it reads the latest release
  of this repository (no data about you or your library is sent). No telemetry,
  no accounts. A development build (`./build.sh` without a version) never
  checks.
- Server passwords are encrypted: with DPAPI on Windows, tied to your Windows
  user; on Linux with AES-GCM under a random key in
  `~/.config/jbn-player/secret.key` that only your user can read. Copying
  `servers.json` alone does not reveal them. They are never stored in the repo.
- The popup and the tray process talk over a loopback-only HTTP endpoint that
  requires a random token readable only by your user.
- Offline downloads are read-only: the player never modifies or deletes anything
  on the server.

## How it works

- **Go, no cgo.** One executable per platform.
- **Audio:** libmpv (`libmpv-2.dll` on Windows, the system `libmpv.so.2` on
  Linux), loaded at runtime with [purego](https://github.com/ebitengine/purego).
- **Tray:** [energye/systray](https://github.com/energye/systray)
  (StatusNotifierItem on Linux).
- **Popup UI:** Preact + htm vendored (no build step) in a web view running as a
  short-lived process (`jbn-player --island`): WebView2
  ([go-webview2](https://github.com/jchv/go-webview2)) on Windows, WebKitGTK
  (loaded at runtime with purego) on Linux.

Rough numbers from early measurements (10 s samples, noisy): libmpv playing is
about 45 MB RAM and 0.2-0.3% CPU.

```
cmd/jbn-player        entry point, wiring
internal/store        saved servers (encrypted passwords)
internal/subsonic     Subsonic API client (token auth)
internal/settings     volume, output device, equalizer, appearance
internal/library      local copy of songs + playlists (sync), search
internal/player       libmpv wrapper + queue
internal/offline      offline copies
internal/ipc          loopback HTTP + token between the popup and the player
internal/tray         tray icon and menu
internal/hotkey       global shortcut that toggles the popup (RegisterHotKey; Linux: XDG portal)
internal/island       popup window (WebView2 / WebKitGTK) and its UI
packaging/            Linux desktop entry
spikes/               throwaway measurements; own modules
```

## Build from source

Requires Go. Both platforms build from either one (`CGO_ENABLED=0`).

Windows (needs the WebView2 runtime, included in Windows 11):

1. Put `libmpv-2.dll` in `bin/` (from the
   [shinchiro mpv-winbuild](https://github.com/shinchiro/mpv-winbuild-cmake/releases)
   `mpv-dev-x86_64` archive).
2. Run `./build.ps1` (runs the tests, then builds `bin/jbn-player.exe`).
3. Optional: `./package.ps1 v1.2.3` builds the release zip in `dist/` with
   that version built in (the popup compares it with the latest release).

Linux (needs the libmpv and WebKitGTK packages listed in Install):

1. Run `./build.sh` (runs the tests, then builds `bin/jbn-player`).
2. Optional: `./package.sh v1.2.3` builds both release assets (Linux tarball
   and Windows zip) in `dist/` with that version built in.

Instead of the UI setup you can copy `env.example` to `.env` (next to the exe);
it is imported once as the first server. Never commit `.env`.

## Not planned for now

macOS and mobile; downloading new music into the server; remote access
(the server just needs to be reachable by URL).

## Licenses

jbn-player is released under the [MIT License](LICENSE).

`libmpv` is **not** part of this repository and is not redistributed here. The
installer downloads it from its own project, and it has its own license (mpv
builds are typically GPL/LGPL; check the build you use).

This project is not affiliated with Navidrome or Symfonium.
