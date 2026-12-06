# Testing Record

## How to run
```bash
go test -race ./...                          # all platform-neutral tests
GOOS=windows GOARCH=amd64 go vet ./...       # Windows code incl. Win32 struct-size guards
./scripts/build.sh                           # dist/AFKed.exe
go run ./cmd/afked-preview -out docs/design     # overlay design renders (SVG)
```

## Milestone 1.1 (AFKed rebrand) — 2026-12-06
| Area | Result |
|---|---|
| Full suite under `-race` after rename + copy changes | ✅ pass |
| New: `AwayFor` headline durations (hours → "Since your last session", 1 day → "Since yesterday", days, weeks, months, years) | ✅ pass |
| Layout render contains "afked" wordmark, "All caught up. Game on.", "Time to Play" | ✅ pass |
| Windows vet + build incl. struct-size guards → `AFKed.exe` | ✅ pass |
| Design renders regenerated (`docs/design/`) and reviewed | ✅ |

## Milestone 1 — 2026-12-06 (cloud Linux build machine)

| Area | Tests | Result |
|---|---|---|
| VDF parser | nesting, escapes, case-insensitive keys, comments, conditionals, malformed input | ✅ pass |
| Library scan | Steam main + secondary library, Epic manifests, non-game Epic items filtered, missing launchers | ✅ pass |
| Watcher | debounce start/stop, PID path caching (no repeat lookups), helper/tool ignore lists, Steam running flag, catalog exe match, new install picked up, Epic match | ✅ pass |
| Steam News client | query params, official-only filter, BBCode/HTML/image/URL cleaning, HTTP errors (httptest server) | ✅ pass |
| Classifier | patch/hotfix/maintenance/event/sale/update/news + body fallback | ✅ pass |
| Briefing | priority order, must-know highlights, never re-show stories, same-day relaunch → caught up, long-break lookback, category filters, dedupe, click affinity, stale maintenance demotion, relative times | ✅ pass |
| Store | defaults, invalid settings normalised, corrupt files preserved and recovered, state round-trip, 180-day prune, cache path sanitising | ✅ pass |
| Layout | wrapping/ellipsis/hard-break, max-height + scroll, hit-testing incl. scrolled content, expand grows card, compact caught-up state | ✅ pass |
| App orchestration | show-from-cache then background update, auto-close on exit, metrics, fresh-cache no refetch, offline fallback, no-source honesty, dismiss, http(s)-only link opening, mute/unmute, prefetch targeting | ✅ pass |
| Concurrency | full suite under `-race`, 3 iterations | ✅ pass |
| Windows build | `GOOS=windows go vet` + build; Win32 struct sizes asserted at compile time (NOTIFYICONDATAW 976, MSG 48, WNDCLASSEXW 80, PAINTSTRUCT 72, MONITORINFO 40, TRACKMOUSEEVENT 24, ICONINFO 32, BITMAPINFOHEADER 40) | ✅ pass |
| Visual design | SVG renders of briefing, scrolled+expanded+hover, caught-up (`docs/design/`) | ✅ reviewed |

### Not yet validated (requires a real Windows PC)
Wine could not run in the build sandbox, so these are pending a hands-on run:

| Check | How |
|---|---|
| App starts, tray icon + first-run notification appear | Run `AFKed.exe` |
| Overlay paints correctly (fonts, rounded corners, DPI 100/125/150%) | Tray → "Preview a sample briefing" |
| Overlay never steals focus; wheel scroll; hover; expand; "Open source →"; × and "Time to Play" | Over a windowed app / game |
| Real game detection + auto-close on exit | Launch and quit a Steam game |
| Real Steam News fetch and ranking | Same, online |
| Idle CPU/RAM, overlay RAM | Task Manager / `Get-Process AFKed` |
| Autostart entry and `--uninstall` | Sign out/in; run with `--uninstall` |
