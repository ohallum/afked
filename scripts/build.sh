#!/usr/bin/env sh
# Builds dist/GameIntel.exe (Windows x64) from any OS. Stdlib only.
set -eu
cd "$(dirname "$0")/.."
VERSION="${VERSION:-0.1.0}"
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
go test ./...
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-H windowsgui -s -w -X main.version=${VERSION}" \
  -o dist/GameIntel.exe ./cmd/gameintel
ls -l dist/GameIntel.exe
