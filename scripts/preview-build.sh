#!/usr/bin/env sh
# Private partnership-preview build (never released, never pushed).
# Usage: scripts/preview-build.sh /path/to/partner-preview.json
# The config's folder may hold partner-logo.png (referenced in the config as
# "embedded:partner-logo.png"). Both are copied in for the build, then
# removed so they can't be committed. Output: dist/preview/AFKed.exe.
set -eu
cd "$(dirname "$0")/.."
[ -f "${1:-}" ] || { echo "usage: $0 partner-preview.json" >&2; exit 1; }
cp "$1" internal/sponsor/partner-preview.json
logo="$(dirname "$1")/partner-logo.png"
if [ -f "$logo" ]; then cp "$logo" internal/sponsor/partner-logo.png; else printf '' > internal/sponsor/partner-logo.png; fi
trap 'rm -f internal/sponsor/partner-preview.json internal/sponsor/partner-logo.png' EXIT
v=$(grep -oE 'version *= *"[0-9]+\.[0-9]+\.[0-9]+' cmd/afked/main_windows.go | grep -oE '[0-9.]+$')
mkdir -p dist/preview
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags sponsorpreview -trimpath -buildvcs=false \
  -ldflags "-H windowsgui -s -w -buildid= -X main.version=${v}-preview" -o dist/preview/AFKed.exe ./cmd/afked
echo "built dist/preview/AFKed.exe (private preview, ${v}-preview)"
