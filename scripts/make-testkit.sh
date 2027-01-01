#!/usr/bin/env sh
# Builds dist/AFKed-test-kit-v$VERSION.zip: exe, checksums, build info,
# self-test runner, checklist and results template.
set -eu
cd "$(dirname "$0")/.."
VERSION="${VERSION:-$(sed -n 's/.*version *= *"\([0-9.]*\).*/\1/p' cmd/afked/main_windows.go | head -1)}"
./scripts/build.sh >/dev/null
COMMIT="$(git rev-parse HEAD)"
# KIT_LABEL names a release candidate's kit (QA v0.95.2-RC5: "Name the
# next kit AFKed-test-kit-v0.95.2-RC6.zip"): KIT_LABEL=RC6.
LABEL="${KIT_LABEL:+-$KIT_LABEL}"
K="dist/AFKed-test-kit-v${VERSION}${LABEL}"
rm -rf "$K" "$K.zip"
mkdir -p "$K"
cp dist/AFKed.exe testkit/TEST-CHECKLIST.md testkit/RESULTS-TEMPLATE.md testkit/RUN-SELFTEST.cmd "$K/"
# The candidate's Watch data (QA, 2026-12-18): the gate checks it on the
# running app from the kit, never from afked.ai. Generated here, not
# tracked, so the cleaning sweep's script list stays as it is.
cp site/public/data/top-videos.json "$K/top-videos.json"
go run ./cmd/videosnap -prune "$K/top-videos.json"   # R27: no game that isn't out on PC (QA v0.95.0-RC1)
printf '%s\r\n' '@echo off' \
  'rem Points AFKed'"'"'s Watch at this kit'"'"'s video data (top-videos.json) instead of afked.ai.' \
  'rem Nothing else changes. STOP-KIT-WATCH-DATA.cmd goes back to afked.ai.' \
  'if not exist "%LOCALAPPDATA%\AFKed" mkdir "%LOCALAPPDATA%\AFKed"' \
  'copy /y "%~dp0top-videos.json" "%LOCALAPPDATA%\AFKed\top-videos.test.json" >nul' \
  'echo AFKed now reads Watch videos from this kit. Quit AFKed from its tray icon and start it again.' \
  'pause' > "$K/USE-KIT-WATCH-DATA.cmd"
printf '%s\r\n' '@echo off' \
  'rem Back to afked.ai for Watch videos.' \
  'del /q "%LOCALAPPDATA%\AFKed\top-videos.test.json" 2>nul' \
  'echo AFKed reads Watch videos from afked.ai again. Quit AFKed from its tray icon and start it again.' \
  'pause' > "$K/STOP-KIT-WATCH-DATA.cmd"
(cd "$K" && sha256sum AFKed.exe top-videos.json > SHA256SUMS.txt)
cat > "$K/BUILD-INFO.txt" <<INFO
AFKed test build
Version:   ${VERSION}
Commit:    ${COMMIT}$(git diff --quiet || echo " (dirty)")
Go:        $(go version | awk '{print $3}') (stdlib only, no third-party modules)
Target:    windows/amd64, GUI subsystem
SHA-256:   $(grep AFKed.exe "$K/SHA256SUMS.txt" | cut -d' ' -f1)
Watch data: top-videos.json, $(python3 -c "import json,sys;d=json.load(open('$K/top-videos.json'));print(max(s['updated'] for s in d.values() if s.get('updated'))[:16].replace('T',' ')+' UTC')" 2>/dev/null) (run USE-KIT-WATCH-DATA.cmd to use it)
Reproduce: git checkout ${COMMIT} && VERSION=${VERSION} ./scripts/build.sh
Signing:   UNSIGNED test build. Windows SmartScreen will warn ("More info" > "Run anyway").
INFO
(cd dist && zip -qr "AFKed-test-kit-v${VERSION}${LABEL}.zip" "AFKed-test-kit-v${VERSION}${LABEL}")
# The zip's own checksum, said as such (QA v0.95.2-RC5: the .sha256 held
# AFKed.exe's hash, not the zip's). AFKed.exe's is in SHA256SUMS.txt inside.
Z="AFKed-test-kit-v${VERSION}${LABEL}.zip"
(cd dist && printf 'SHA-256 of the zip file %s (not AFKed.exe; its hash is in SHA256SUMS.txt inside the zip):\n%s  %s\n' "$Z" "$(sha256sum "$Z" | cut -d' ' -f1)" "$Z" > "$Z.sha256")
ls -l "$K.zip"
cat "dist/$Z.sha256"
cat "$K/BUILD-INFO.txt"
