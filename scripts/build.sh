#!/usr/bin/env sh
# Reproducible Windows build of AFKed.exe from any OS (Go stdlib only).
# Same commit + same Go version => byte-identical exe (see docs/TESTING.md).
set -eu
cd "$(dirname "$0")/.."
VERSION="${VERSION:-0.20.4}"
COMMIT="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
DIRTY=""
git diff --quiet 2>/dev/null || DIRTY="-dirty"
go run ./cmd/tokengen -check
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
go test ./...
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags "-H windowsgui -s -w -buildid= -X main.version=${VERSION} -X main.commit=${COMMIT}${DIRTY}" \
  -o dist/AFKed.exe ./cmd/afked
ls -l dist/AFKed.exe
sha256sum dist/AFKed.exe
