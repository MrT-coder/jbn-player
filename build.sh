#!/bin/sh
# Builds bin/jbn-player for Linux (stripped, no cgo). At run time it needs the
# distribution's libmpv (libmpv.so.2) and WebKitGTK 4.1; see README.md.
set -eu
cd "$(dirname "$0")"
mkdir -p bin
go test ./...
CGO_ENABLED=0 go build -ldflags "-s -w" -o bin/jbn-player ./cmd/jbn-player
if [ -f .env ]; then cp .env bin/.env; fi
echo "OK -> bin/jbn-player"
