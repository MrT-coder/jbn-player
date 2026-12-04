#!/bin/sh
# Builds bin/jbn-player for Linux (stripped, no cgo). At run time it needs the
# distribution's libmpv (libmpv.so.2) and WebKitGTK 4.1; see README.md.
# Usage: ./build.sh [version]. Without a version ("dev") the build never
# looks for updates; pass an older tag (./build.sh v0.1.0) to try the notice.
set -eu
version="${1:-dev}"
cd "$(dirname "$0")"
mkdir -p bin
go test ./...
CGO_ENABLED=0 go build -ldflags "-s -w -X jbnplayer/internal/update.Version=$version" -o bin/jbn-player ./cmd/jbn-player
if [ -f .env ]; then cp .env bin/.env; fi
echo "OK -> bin/jbn-player"
