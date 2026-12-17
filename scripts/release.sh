#!/usr/bin/env bash
# AFKed release: nothing reaches main (and so the live site or a test kit)
# until it has passed the local debug gate AND real Windows.
#   1. scripts/predeploy.sh (local gate)
#   2. push to a release-candidate branch rc/vX.Y.Z
#   3. wait for CI on that exact commit: Linux tests + Windows build +
#      Windows self-test with the scenario replays
#   4. only then push to main and build the test kit
#
# Pre-ship QA gate (founder, 2026-12-17):
#   ./scripts/release.sh --rc       steps 1-3, then the RC test kit and the
#                                   CI full-catalog report; main untouched.
#   ./scripts/release.sh --promote  after the QA bot's pre-ship pass: pushes
#                                   the CI-green rc/vX.Y.Z commit to main.
set -euo pipefail
cd "$(dirname "$0")/.."
mode="${1:-}"
if [ "$mode" = "--promote" ]; then
  v=$(grep -oE 'version *= *"[0-9]+\.[0-9]+\.[0-9]+' cmd/afked/main_windows.go | grep -oE '[0-9.]+$')
  branch="rc/v$v"
  git fetch -q origin "$branch" main
  [ "$(git rev-parse HEAD)" = "$(git rev-parse "origin/$branch")" ] || { echo "✗ HEAD is not the CI-green $branch commit: nothing promoted"; exit 1; }
  if ! git merge-base --is-ancestor origin/main HEAD; then
    other=$(git diff --name-only HEAD...origin/main | grep -vE '^(site/public/|site/marketing/latest\.json$|internal/catalog/communities\.json$|internal/resources/status\.json$|internal/catalog/top_creators\.json$)' || true)
    [ -z "$other" ] || { echo "✗ main moved with code changes ($other): nothing promoted"; exit 1; }
    git rebase -q origin/main
  fi
  AFKED_GATE_DONE=1 git push -q origin HEAD:main
  AFKED_GATE_DONE=1 git push -q origin --delete "$branch" || true
  echo "✓ $branch promoted to main"
  exit 0
fi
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
if [ "$mode" = "--rc" ]; then
  mkdir -p dist
  job=$(gh api "repos/$repo/actions/runs/$run/jobs" --jq '.jobs[]|select(.name|test("Quality gate"))|.id' | head -1)
  if [ -n "$job" ]; then
    gh api "repos/$repo/actions/jobs/$job/logs" 2>/dev/null | sed -n '/AFKED-QUALITY-REPORT/,/::endgroup::/p' | sed 's/^[0-9TZ:.-]* //' > "dist/quality-report-rc-v$v.md" || true
    echo "▶ full-catalog report: dist/quality-report-rc-v$v.md ($(wc -l < "dist/quality-report-rc-v$v.md") lines)"
  fi
  ./scripts/make-testkit.sh | grep -E "SHA|zip" || true
  echo "✓ RC v$v is CI-green on $branch. Main untouched: run ./scripts/release.sh --promote after the pre-ship QA pass."
  exit 0
fi
echo "▶ CI green: pushing to main"
if ! AFKED_GATE_DONE=1 git push -q origin HEAD:main; then
  # Main moved while CI ran. If every new commit only touches generated
  # data (bots: screenshots, site data, Discord lists), the tested code is
  # unchanged: rebase onto it and push. Anything else needs a new run.
  git fetch -q origin main
  other=$(git diff --name-only HEAD...origin/main | grep -vE '^(site/public/|site/marketing/latest\.json$|internal/catalog/communities\.json$|internal/resources/status\.json$|internal/catalog/top_creators\.json$)' || true)
  if [ -n "$other" ]; then
    echo "✗ main moved while CI ran with code changes ($other). Nothing was released: run ./scripts/release.sh again."
    exit 1
  fi
  echo "▶ main moved with data-only bot commits: rebasing onto them"
  git rebase -q origin/main
  AFKED_GATE_DONE=1 git push -q origin HEAD:main || { echo "✗ push failed again: run ./scripts/release.sh again."; exit 1; }
fi
AFKED_GATE_DONE=1 git push -q origin --delete "$branch" || true
./scripts/make-testkit.sh | grep -E "SHA|zip" || true
echo "✓ released v$v ($sha). Republish the marketing canvas and send the test kit."
