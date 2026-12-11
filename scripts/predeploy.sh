#!/usr/bin/env bash
# AFKed pre-push debug gate (founder, 2026-12-08: "a debug we do before we
# push anything"). Runs before every push (git pre-push hook) and before
# every release (scripts/release.sh). Any failure blocks the push.
#
#   ./scripts/predeploy.sh          full gate
#   ./scripts/predeploy.sh --quick  skip the race detector (faster; hooks
#                                   still run the full gate)
set -uo pipefail
cd "$(dirname "$0")/.."

quick=0
[ "${1:-}" = "--quick" ] && quick=1
fails=()
step() { printf '\n\033[1m▶ %s\033[0m\n' "$1"; }
ok()   { printf '  \033[32m✓\033[0m %s\n' "$1"; }
bad()  { printf '  \033[31m✗ %s\033[0m\n' "$1"; fails+=("$1"); }

step "1. Formatting (gofmt)"
unformatted=$(gofmt -l cmd internal 2>/dev/null)
if [ -z "$unformatted" ]; then ok "all Go files formatted"; else bad "gofmt needed: $unformatted"; fi

step "2. Vet (Linux and Windows, incl. Win32 struct-size guards)"
if go vet ./... >/tmp/afked-vet.txt 2>&1; then ok "go vet"; else bad "go vet"; cat /tmp/afked-vet.txt; fi
if GOOS=windows go vet ./cmd/... ./internal/... >/tmp/afked-vetw.txt 2>&1; then ok "go vet (windows)"; else bad "go vet (windows)"; cat /tmp/afked-vetw.txt; fi

step "3. Design tokens generated from tokens.json"
if go run ./cmd/tokengen -check >/dev/null 2>&1; then ok "tokens current"; else bad "tokens stale: go run ./cmd/tokengen"; fi

step "4. Marketing site regenerated (siteexport)"
go run ./cmd/siteexport >/dev/null 2>&1 || bad "siteexport failed"
if git diff --quiet -- site/public; then ok "site/public matches the repo data"; else bad "site/public was stale: regenerated. Commit it."; fi

step "5. All tests$([ $quick = 1 ] && echo '' || echo ' (race detector)')"
race="-race"; [ $quick = 1 ] && race=""
if go test $race ./... >/tmp/afked-test.txt 2>&1; then
  ok "$(grep -c '^ok' /tmp/afked-test.txt) packages pass"
else
  bad "tests failing"; grep -E '^(---|FAIL|panic|\s+\S+_test.go)' /tmp/afked-test.txt | head -40
fi

step "6. Regression registry (docs/REGRESSIONS.md): every reported bug replayed"
missing=0; ran=0
while IFS= read -r spec; do
  pkg=${spec%%:*}; name=${spec##*:}
  out=$(go test -count=1 -run "^${name}\$" -v "./$pkg" 2>&1)
  if grep -q -- "--- PASS: ${name} " <<<"$out"; then
    ran=$((ran+1))
  elif grep -q -- "--- FAIL: ${name} " <<<"$out"; then
    bad "regression FAILS: $pkg $name"; missing=1
  else
    bad "regression test missing: $pkg $name"; missing=1
  fi
done < <(grep -E '^\| 20' docs/REGRESSIONS.md | awk -F'|' '{print $4}' | tr ',' '\n' | sed 's/^ *//;s/ *$//' | grep ':Test' | sort -u)
[ $missing = 0 ] && ok "$ran regression tests found and passing"

step "7. Version, release report, site and test kit in sync"
v=$(grep -oE 'version *= *"[0-9]+\.[0-9]+\.[0-9]+' cmd/afked/main_windows.go | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
if [ -z "$v" ]; then bad "no version in cmd/afked/main_windows.go"; else
  [ -f "docs/releases/v$v-cost.md" ] && ok "release report docs/releases/v$v-cost.md" || bad "missing docs/releases/v$v-cost.md"
  grep -q "data-site-version=\"$v\"" site/marketing/project/Main.dc.html && ok "marketing site shows v$v" || bad "marketing site (Main.dc.html) doesn't mention v$v"
  grep -q "data-site-version=\"$v\"" site/marketing/project/Download.dc.html && ok "download page shows v$v" || bad "Download.dc.html doesn't mention v$v"
  grep -q "v$v" docs/PROGRESS.md && ok "PROGRESS.md has v$v" || bad "docs/PROGRESS.md has no v$v entry"
  top=$(python3 -c "import json;print(json.load(open('site/marketing/changelog.json'))[0]['version'])" 2>/dev/null)
  [ "$top" = "$v" ] && ok "public patch notes (changelog.json) lead with v$v" || bad "site/marketing/changelog.json must start with v$v (it starts with ${top:-nothing})"
  grep -q "Cost change" "docs/releases/v$v-cost.md" 2>/dev/null && ok "cost change stated" || bad "release report lacks 'Cost change'"
fi

step "8. Windows build (AFKed.exe cross-compiles)"
if GOOS=windows GOARCH=amd64 go build -o /tmp/afked-gate.exe ./cmd/afked 2>/tmp/afked-build.txt; then
  ok "AFKed.exe builds ($(du -h /tmp/afked-gate.exe | cut -f1))"
  pn="${AFKED_PRIVATE_NAMES:-$HOME/.afked-private-names}"
  if [ -f "$pn" ] && LC_ALL=C grep -a -i -q -F -f "$pn" /tmp/afked-gate.exe; then
    bad "public AFKed.exe contains an unannounced partner name"
  fi
else bad "Windows build"; cat /tmp/afked-build.txt; fi

step "9. No secrets in the change"
range=$(git rev-parse -q --verify '@{u}' >/dev/null 2>&1 && echo '@{u}' || echo 'HEAD~1')
if { git diff "$range" HEAD; git diff HEAD; } 2>/dev/null | grep '^+' | grep -nEi '(client_secret|api[_-]?key|secret)\s*[:=]\s*["'"'"'][A-Za-z0-9]{16,}' >/dev/null; then
  bad "possible secret in the change (check the diff)"
else ok "no secret-looking values in the change"; fi
# Unannounced partners (2026-12-09): names listed one per line in an
# untracked file must not appear in anything tracked (the repo is public).
pn="${AFKED_PRIVATE_NAMES:-$HOME/.afked-private-names}"
if [ -f "$pn" ]; then
  hit=$(git grep -l -i -F -f "$pn" -- . ':!*.png' 2>/dev/null | head -3)
  [ -z "$hit" ] && ok "no unannounced partner names in tracked files" || bad "unannounced partner name in: $hit"
  git diff --cached -U0 2>/dev/null | grep '^+' | grep -qiF -f "$pn" && bad "unannounced partner name in the staged change"
fi

step "10. Cleaning sweep (founder, 2026-12-11: at every publish)"
# Local half: nothing executable sneaks into the repo, no third-party Go
# code, AFKed.exe carries its version details and manifest (mksyso test).
# CI half (.github/workflows/ci.yml): Microsoft Defender and ClamAV scan
# the build and the test kit files, govulncheck checks the code; releases
# wait for CI, so a finding blocks the release.
allowed_exec='^(scripts/msix\.ps1|testkit/RUN-SELFTEST\.cmd|services/pulse-worker/(src|test)/[a-z.-]+\.js)$'
unexpected=$(git ls-files | grep -iE '\.(exe|dll|msi|scr|com|bat|cmd|ps1|vbs|js|jar|lnk|hta|sys|bin)$' | grep -vE '^(site/|node_modules/)' | grep -vE "$allowed_exec" | head -5)
if [ -z "$unexpected" ]; then ok "no unexpected executables or scripts tracked"; else bad "unexpected executable/script tracked: $unexpected"; fi
if grep -qE '^\s*require' go.mod; then bad "go.mod requires third-party modules (review before shipping)"; else ok "standard library only (no third-party Go code)"; fi
if go test ./cmd/mksyso >/dev/null 2>&1; then ok "AFKed.exe version details + manifest current"; else bad "resource stale: go run ./cmd/mksyso brand/icons/app/afked.ico cmd/afked/rsrc_windows_amd64.syso"; fi

echo
if [ ${#fails[@]} -eq 0 ]; then
  printf '\033[32m\033[1mGATE PASSED\033[0m: safe to push (Windows self-test + scenario replays run in CI on the pushed branch).\n'
  exit 0
fi
printf '\033[31m\033[1mGATE FAILED (%d)\033[0m: do not push.\n' "${#fails[@]}"
for f in "${fails[@]}"; do echo "  - $f"; done
exit 1
