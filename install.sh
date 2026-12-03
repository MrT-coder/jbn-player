#!/bin/sh
# jbn-player installer for Linux. Usage:
#   curl -fsSL https://raw.githubusercontent.com/MrT-coder/jbn-player/main/install.sh | sh
# Installs ~/.local/bin/jbn-player and a menu entry, no root needed. Re-run to
# update. It does not install system packages: it tells you which ones are
# missing (libmpv for audio, WebKitGTK 4.1 for the window).
set -eu

repo="MrT-coder/jbn-player"
bin_dir="${XDG_BIN_HOME:-$HOME/.local/bin}"
app_dir="${XDG_DATA_HOME:-$HOME/.local/share}/applications"

has_lib() { ldconfig -p 2>/dev/null | grep -q "$1"; }

missing=""
has_lib 'libmpv\.so\.2 ' || missing="$missing libmpv"
has_lib 'libwebkit2gtk-4\.1\.so\.0 ' || missing="$missing webkitgtk"
if [ -n "$missing" ]; then
	echo "Missing system libraries:$missing"
	echo "Install them with your package manager, then run this again:"
	echo "  Arch / CachyOS / Manjaro: sudo pacman -S --needed mpv webkit2gtk-4.1"
	echo "  Debian / Ubuntu:          sudo apt install libmpv2 libwebkit2gtk-4.1-0"
	echo "  Fedora:                   sudo dnf install mpv-libs webkit2gtk4.1"
	exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading jbn-player..."
url=$(curl -fsSL -H "User-Agent: jbn-player-installer" "https://api.github.com/repos/$repo/releases/latest" |
	grep -o '"browser_download_url": *"[^"]*jbn-player-linux-x64[^"]*\.tar\.gz"' |
	head -n 1 | sed 's/.*"\(https[^"]*\)"/\1/')
if [ -z "$url" ]; then
	echo "No Linux build in the latest release of $repo." >&2
	exit 1
fi
curl -fsSL -o "$tmp/app.tar.gz" "$url"
tar -xzf "$tmp/app.tar.gz" -C "$tmp"

pkill -x jbn-player 2>/dev/null && sleep 1 || true
mkdir -p "$bin_dir" "$app_dir"
install -m 0755 "$tmp/jbn-player" "$bin_dir/jbn-player"
sed "s|^Exec=jbn-player|Exec=$bin_dir/jbn-player|" "$tmp/jbn-player.desktop" >"$app_dir/jbn-player.desktop"

echo "Installed $bin_dir/jbn-player. Starting it (look for the tray icon)."
case ":$PATH:" in *":$bin_dir:"*) ;; *) echo "Note: $bin_dir is not in your PATH." ;; esac
nohup "$bin_dir/jbn-player" >/dev/null 2>&1 &
