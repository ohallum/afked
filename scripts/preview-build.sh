#!/usr/bin/env sh
# Private partnership-preview build (never released, never pushed).
# Usage: scripts/preview-build.sh /path/to/partner-preview.json
# Copies the private sponsor config in, builds dist/preview/AFKed.exe with
# -tags sponsorpreview, then removes the copy so it can't be committed.
set -eu
cd "$(dirname "$0")/.."
[ -f "${1:-}" ] || { echo "usage: $0 partner-preview.json" >&2; exit 1; }
cp "$1" internal/sponsor/partner-preview.json
trap 'rm -f internal/sponsor/partner-preview.json' EXIT
v=$(grep -oE 'version *= *"[0-9]+\.[0-9]+\.[0-9]+' cmd/afked/main_windows.go | grep -oE '[0-9.]+$')
mkdir -p dist/preview
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags sponsorpreview -trimpath -buildvcs=false \
  -ldflags "-H windowsgui -s -w -buildid= -X main.version=${v}-preview" -o dist/preview/AFKed.exe ./cmd/afked
echo "built dist/preview/AFKed.exe (private preview, ${v}-preview)"
