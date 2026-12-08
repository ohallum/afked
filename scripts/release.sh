#!/usr/bin/env bash
# AFKed release: nothing reaches main (and so the live site or a test kit)
# until it has passed the local debug gate AND real Windows.
#   1. scripts/predeploy.sh (local gate)
#   2. push to a release-candidate branch rc/vX.Y.Z
#   3. wait for CI on that exact commit: Linux tests + Windows build +
#      Windows self-test with the scenario replays
#   4. only then push to main and build the test kit
set -euo pipefail
cd "$(dirname "$0")/.."
# Start from the latest main (CI bots commit screenshots/data to it).
git pull -q --rebase origin main
./scripts/predeploy.sh
v=$(grep -oE 'version *= *"[0-9]+\.[0-9]+\.[0-9]+' cmd/afked/main_windows.go | grep -oE '[0-9.]+$')
sha=$(git rev-parse HEAD)
branch="rc/v$v"
echo "▶ pushing $sha to $branch for the real-Windows check"
AFKED_GATE_DONE=1 git push -q -f origin "HEAD:refs/heads/$branch"
repo=$(git remote get-url origin | sed -E 's#(git@github.com:|https://[^/]*github.com/)##; s#\.git$##' | grep -oE '[^/]+/[^/]+$')
run=""
for _ in $(seq 1 30); do
  run=$(gh api "repos/$repo/actions/workflows/ci.yml/runs?head_sha=$sha&per_page=1" --jq '.workflow_runs[0].id // empty')
  [ -n "$run" ] && break; sleep 5
done
[ -n "$run" ] || { echo "✗ CI did not start for $sha"; exit 1; }
echo "▶ waiting for CI run $run (Linux + Windows self-test)"
while :; do
  st=$(gh api "repos/$repo/actions/runs/$run" --jq '.status+" "+(.conclusion // "")')
  [[ $st == completed* ]] && break
  sleep 15
done
gh api "repos/$repo/actions/runs/$run/jobs" --jq '.jobs[]|"  \(if .conclusion=="success" then "✓" else "✗" end) \(.name): \(.conclusion)"'
if [ "$st" != "completed success" ]; then
  echo "✗ CI failed on $branch: main untouched. Run: gh api repos/$repo/actions/runs/$run/jobs"; exit 1
fi
echo "▶ CI green: pushing to main"
if ! AFKED_GATE_DONE=1 git push -q origin HEAD:main; then
  echo "✗ main moved while CI ran (a bot commit). Nothing was released: run ./scripts/release.sh again."
  exit 1
fi
AFKED_GATE_DONE=1 git push -q origin --delete "$branch" || true
./scripts/make-testkit.sh | grep -E "SHA|zip" || true
echo "✓ released v$v ($sha). Republish the marketing canvas and send the test kit."
