#!/bin/sh
# Builds the release assets into dist/:
#   jbn-player-linux-x64.tar.gz    jbn-player, jbn-player.desktop, LICENSE
#   jbn-player-windows-x64.zip     jbn-player.exe, LICENSE (same as package.ps1)
# Neither carries libmpv: install.sh / install.ps1 get it. Upload them to a
# GitHub Release. Usage:
#   ./package.sh v0.7.0 && gh release create v0.7.0 dist/*
# The version is built into the binaries: the popup compares it with the
# latest release to offer updates.
set -eu
version="${1:?usage: ./package.sh vX.Y.Z}"
echo "$version" | grep -Eqx 'v[0-9]+\.[0-9]+\.[0-9]+' || { echo "version must look like v1.2.3" >&2; exit 1; }
cd "$(dirname "$0")"
go test ./...
rm -rf dist && mkdir -p dist/linux dist/windows

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w -X jbnplayer/internal/update.Version=$version" -o dist/linux/jbn-player ./cmd/jbn-player
cp LICENSE packaging/jbn-player.desktop dist/linux/
tar -C dist/linux -czf dist/jbn-player-linux-x64.tar.gz jbn-player jbn-player.desktop LICENSE

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -s -w -X jbnplayer/internal/update.Version=$version" -o dist/windows/jbn-player.exe ./cmd/jbn-player
cp LICENSE dist/windows/
if command -v zip >/dev/null 2>&1; then
	(cd dist/windows && zip -q ../jbn-player-windows-x64.zip jbn-player.exe LICENSE)
else
	bsdtar -C dist/windows --format zip -cf dist/jbn-player-windows-x64.zip jbn-player.exe LICENSE
fi

rm -rf dist/linux dist/windows
ls -l dist
