#!/usr/bin/env sh
# Builds dist/AFKed-test-kit-v$VERSION.zip: exe, checksums, build info,
# self-test runner, checklist and results template.
set -eu
cd "$(dirname "$0")/.."
VERSION="${VERSION:-$(sed -n 's/.*version *= *"\([0-9.]*\).*/\1/p' cmd/afked/main_windows.go | head -1)}"
./scripts/build.sh >/dev/null
COMMIT="$(git rev-parse HEAD)"
K="dist/AFKed-test-kit-v${VERSION}"
rm -rf "$K" "$K.zip"
mkdir -p "$K"
cp dist/AFKed.exe testkit/TEST-CHECKLIST.md testkit/RESULTS-TEMPLATE.md testkit/RUN-SELFTEST.cmd "$K/"
(cd "$K" && sha256sum AFKed.exe > SHA256SUMS.txt)
cat > "$K/BUILD-INFO.txt" <<INFO
AFKed test build
Version:   ${VERSION}
Commit:    ${COMMIT}$(git diff --quiet || echo " (dirty)")
Go:        $(go version | awk '{print $3}') (stdlib only, no third-party modules)
Target:    windows/amd64, GUI subsystem
SHA-256:   $(cut -d' ' -f1 "$K/SHA256SUMS.txt")
Reproduce: git checkout ${COMMIT} && VERSION=${VERSION} ./scripts/build.sh
Signing:   UNSIGNED test build. Windows SmartScreen will warn ("More info" > "Run anyway").
INFO
(cd dist && zip -qr "AFKed-test-kit-v${VERSION}.zip" "AFKed-test-kit-v${VERSION}")
ls -l "$K.zip"
cat "$K/BUILD-INFO.txt"
