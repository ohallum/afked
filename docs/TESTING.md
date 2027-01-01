# Testing Record

## Before any push: the debug gate (2026-12-08)
```bash
./scripts/predeploy.sh      # must say GATE PASSED; the pre-push hook runs it automatically
./scripts/release.sh        # gate → rc/vX.Y.Z → CI real-Windows build + self-test → main → test kit
```
The gate covers gofmt, vet (Linux + Windows), tokens, siteexport freshness, `go test -race ./...`, every regression in `docs/REGRESSIONS.md` (each must exist and pass), version/site/report sync, the Windows build and a secrets scan. The Windows self-test (`AFKed.exe --selftest`) now replays founder-reported detection bugs with real processes (`selftest_scenarios_windows.go`): Epic Launcher/Riot Client helpers must not be games; `cod25.exe` must be Black Ops 7; `_forever_\Wow.exe` must be WoW Forever.

## Performance on real Windows: GitHub Actions windows-latest, 2026-12-08
Hardware: GitHub-hosted runner, Microsoft Windows Server 2025, 4 vCPU (Azure), no GPU. Method: `AFKed.exe --selftest` in CI (`ci.yml`, Windows job) on the v0.32.0 code.
| Measure | Result | Budget |
|---|---|---|
| Idle CPU per poll | 1.6 ms (≈ 0.08% of one core) | < 1% |
| Idle memory | working set 17.1 MB, private 19.8 MB | < 50 MB |
| Memory after rendering the overlay | 40.6 MB working set | < 80 MB |
| Loading animation frame (build + GDI+ draw) | 7.3 ms | 33 ms (30 fps) |
| Briefing build (flagship, live sources) | 8–43 ms (WoW 43 ms, COD 38 ms) | < 250 ms |
| Detection replays (real processes) | 12 / 12 pass | all |
No regressions from this week's features (tab indicators, viewed state, Steam lookup, feedback). A real gaming PC still needs a run (testkit).

## How to run
```powershell
# On any Windows PC: real renderer, real detection, CPU/RAM, Steam News. Installs nothing.
AFKed.exe --selftest C:\afked-test     # then open C:\afked-test\report.txt and the PNGs
```
```bash
go test -race ./...                          # all platform-neutral tests
GOOS=windows GOARCH=amd64 go vet ./...       # Windows code incl. Win32 struct-size guards
./scripts/build.sh                           # dist/AFKed.exe
go run ./cmd/afked-preview -out docs/design     # overlay design renders (SVG)
```

## First real-Windows evidence — 2026-12-06 (founder's PC)
Build 0.4.0, commit `3084d1c`, `AFKed.exe --selftest` via RUN-SELFTEST.cmd. Windows 11 Pro 26H2 (build 26300), 100% scaling (DPI 96). Hardware details not yet recorded.

| Check | Result (actual) |
|---|---|
| Installs nothing | Reported by founder; self-test path has no install code |
| Launcher discovery | ✅ 10 installed: Steam 6 (incl. one Steam runtime, since filtered), Epic 2, EA 2; Windows game list 21 entries |
| Idle CPU | ✅ 7,500 µs per poll ≈ 0.375 % of one core (pessimistic: included the first full process scan; measurement fixed to warm up first) |
| Idle memory | ✅ working set 14.3 MB, private 17.8 MB |
| Memory with overlay rendered | ✅ 27.6 MB working set |
| Real GDI/GDI+ rendering at 100 %, 150 %, system DPI; caught-up state | ✅ PNGs produced and non-blank (visual review of the PNGs still pending) |
| Overlay window shown without taking focus | ✅ visible=true, took focus=false |
| Live Steam News (CS2) | ✅ 20 official items, classified PATCH |
| **Bug found from real data** | Valve titles every CS2 patch "Counter-Strike 2 Update"; headline dedupe would have collapsed them to one. Fixed (dedupe by link, or headline + same day); regression test added |

Not yet tested on hardware: real game launch/exit, other launchers (Battle.net, Riot, Ubisoft), multi-monitor, 125–200 % DPI, fullscreen modes, install/uninstall, gameplay impact.

### First end-to-end game launch — 2026-12-06 (founder's PC, v0.4.1)
✅ Game recognised and briefing overlay appeared. ❗ It said "All caught up" — the check succeeded but a first launch only considered the last 30 days, so a player returning after a long break saw nothing. Fixed in 0.5.0: the first briefing covers everything since the launcher's last-played time (max 1 year); regression test `TestFirstBriefingCoversTimeSinceLauncherLastPlayed`. Retest pending.

### Real overlay on the founder's PC — 2026-12-06 (v0.5.x)
✅ Evidence: `docs/testing/evidence/2026-12-06-overlay-mcc-real-windows.png` (AFKed's window only). Halo: The Master Chief Collection recognised from the Steam library; overlay top-right over the desktop; vector two-tone wordmark, headline, game name, "All caught up. Time to play.", "Update Complete." bar, footer checkbox (label wraps to 2 lines) and Time to Play all render correctly with real GDI/GDI+ at 100 % scaling. "Since your last session" reflects the session AFKed recorded minutes earlier.
Open: whether MCC had any official Steam announcements in the window (per-game news check added to the self-test in 0.5.1); founder reported "didn't see anything" on one launch (game/display mode not yet known — suspect exclusive fullscreen).

### Real briefing with live news — 2026-12-06 (Call of Duty)
✅ Evidence: `docs/testing/evidence/2026-12-06-overlay-cod-real-news.png`. Call of Duty recognised; 4 official Steam News posts (Season 1 Reloaded patch notes for MW4 and Warzone, event, news), patches ranked first, "Update Complete. · 4 new updates", OFFICIAL chips, sources linked. ❗ Bug: Steam's shortened text glued headings to sentences ("WARZONEEVENTSWar on Christmas"). Fixed in 0.6.1: fetch full text, our own cleaning with heading breaks (`TestCleanTextKeepsHeadingBreaks`).

## GitHub Actions (windows-latest) — 2026-12-06
First run (commit `0b9…`, brand amendment): Linux race tests ✅; Windows `go test` ❌ in `internal/detect`: the test fixture wrote unescaped Windows paths into a fake `libraryfolders.vdf` (real Steam escapes backslashes), and with that library unreadable Wallpaper Engine was treated as a game. Fixed the fixture and added a Steam-tool-folder ignore list (`TestSteamToolsIgnoredWithoutLibrary`).

Second run (commit `35c5783`): ✅ all jobs. Self-test on Windows Server 2025 Datacenter 24H2 (build 26100), DPI 96: 14/14 PASS; idle CPU 1,719 µs/poll ≈ 0.086 % of one core (with warm-up); memory 15.0 MB idle, 24.4 MB after rendering; overlay visible without taking focus; live Steam News 20 items. (Runner has no games installed, so launcher discovery is 0 there by design.)

Third run (MSIX, commit `bf13f1d`): ✅ all jobs; `dist/AFKed.msix` built with makeappx on windows-latest (unsigned, for Store upload; development identity until Partner Center values are set).

## Milestone 2.0 (master handoff reconciliation) — 2026-12-06, Linux build machine
| Area | Result |
|---|---|
| Freshness states (8 cases) incl. "never caught up without data" | ✅ pass (`TestHonestFreshnessStates`, `TestFirstLaunchOfflineIsUnavailableNotCaughtUp`) |
| Path-only detection with file inspection off; engine evidence only when opted in | ✅ pass |
| Footer checkbox reversible; pause/clear data/reset | ✅ pass |
| Source guard: kill switch, backoff, daily cap; Steam conditional GET 304; canonical-URL dedupe | ✅ pass |
| Overlay widths 320/400/480 without text overflow (approx. metrics) | ✅ pass |
| Tokens generated and current (`tokengen -check`) | ✅ pass |
| Full suite under `-race`; Windows vet incl. struct-size guards | ✅ pass |
| Reproducible build: two builds from a cleared Go cache, same commit | ✅ identical SHA-256 |
| **Real Windows: self-test, install/uninstall, launchers, DPI, monitors, fullscreen, performance** | ⛔ NOT RUN (no Windows access yet) |

## Continuous integration
`.github/workflows/ci.yml` runs the unit tests under the race detector on Linux, then on a real **windows-latest** machine: vet, tests, build, and `AFKed.exe --selftest`. The `AFKed.exe`, overlay screenshots and report are uploaded as build artifacts. Activates once the founder authorizes a **private** GitHub repo (handoff: do not publish source just for free CI). Check the plan's included Windows minutes (Windows minutes count at a higher rate) and artifact storage. CI does not replace physical gaming-PC validation.

## Milestone 1.2 (any game, install once, ad slot) — 2026-12-06
| Area | Result |
|---|---|
| Battle.net (Diablo IV) and GOG (Witcher 3) library installs, mapped to Steam News by name | ✅ pass |
| League of Legends: launcher/client ignored, game recognised; Counter-Strike 2 via Steam library | ✅ pass |
| Windows game list (Game Bar) detection of a DRM-free game | ✅ pass |
| Unity (itch.io-style) and Unreal shipping builds recognised by engine files | ✅ pass |
| Weak evidence needs fullscreen; fullscreen Chrome never triggers; fullscreen state queried only when needed | ✅ pass |
| Riot product-settings and Xbox `MicrosoftGame.config` scanners | ✅ pass |
| Name guessing from paths (Unreal, bin/x64 nesting, Riot live folder) | ✅ pass |
| Sponsored slot: position, never first, not in caught-up, not marked seen, opt-out, 24 h cap, ad clicks separate from personalisation | ✅ pass |
| Full suite under `-race`; Windows vet/build incl. struct guards → `AFKed.exe` v0.3.0 (6.9 MB) | ✅ pass |

Still pending a real Windows PC: everything in "Not yet validated" below, plus self-install/uninstall, registry launcher reads (GOG/EA/Ubisoft/Rockstar/Battle.net), Windows game list, exe product names and fullscreen detection.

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

## 2026-12-06 — v0.9.0 self-test on GitHub Actions windows-latest (run 47713313037)
**Method:** `AFKed.exe --selftest` on windows-latest (Windows Server, data-centre network, no games installed).
**Result:** all checks PASS. These include two new checks:
- *render wide + images*: 760×1400, GDI+ drew 18,706 saturated picture samples.
- *image download*: real Steam header for CS2, 460×215, decoded and cached.

Other measurements:
- idle CPU 0.066% of a core;
- idle working set 15.8 MB, and 49.0 MB after rendering eight overlays;
- 15 official CS2 items from Steam News.

**Content sources:** 38 feeds OK, 7 failed.

| Source | Items | With images | With extracted changes |
|---|---|---|---|
| CharlieIntel (CoD) | 15 | 15 | 12 |
| Dexerto per-game | 15 | 15 | 8 (CoD) / 4 (WoW) |
| Wowhead | 20 | 20 | 20 |

- **Dot Esports:** HTTP 403 for both the per-game and general feeds (bot protection). Disabled via the catalog kill switch `dotesports`.
- **Reddit:** HTTP 429/404 from the data-centre IP (Reddit throttles cloud ranges). Reddit must be verified on a home PC (founder's report pending).
- **General news sites:** keyword matches only, with 0–7 per game per site, as expected. The dedicated game sites carry the substance.

## 2026-12-07 — v0.10.0 live flagship validation (CI run 47732608524)
**Method:**
- Linux job: `go run ./cmd/afked-validate` against live sources. Full report: `docs/testing/flagship-latest.md`.
- Windows job (windows-latest): `AFKed.exe --selftest`.

**Result:** all PASS, including:
- *render wide + real image*: the real CS2 Steam header drawn by GDI+, 2,184 picture samples;
- the five flagship checks:

| Game | Source families | Stories | Non-Steam | Duplicates merged | Build |
|---|---|---|---|---|---|
| Call of Duty | 5 | 4 | 75% | 4 | 34 ms |
| World of Warcraft | 3 | 23 | 100% | 3 | 37 ms |
| Counter-Strike 2 | 4 | 9 | 33% | 0 | 18 ms |
| League of Legends | 4 | 7 | 100% | 0 | 8 ms |
| Fortnite | 3 | 19 | 100% | 9 | 26 ms |

Every story carries a source link.

**Not verified:**
- Reddit (HTTP 429/404 from data-centre IPs): needs the founder's home-PC run.
- Epic news page (403 from CI).
- Activision patch page (timeout).

## CI build cache (2026-12-09)
Method: GitHub Actions job durations (REST `actions/runs/{id}/jobs`), 3 runs before (v0.36.0 rc + main pushes, no cache) vs 4 runs after `cache-dependency-path: go.mod`.
| job | before | after |
|---|---|---|
| Unit tests (race detector) | 101–106 s (avg 104) | 58–67 s (avg 63) |
| Windows build + self-test | 131–163 s (avg 144) | 115–133 s (avg 126) |
Releases wait on the longer job: ~20 s saved per run.

## Screen-reader provider (2026-12-09, v0.37.0)
Real Windows (GitHub windows-latest, CI run 48349699929), self-test: `[PASS] screen reader (UI Automation) provider answers Name="AFKed briefing: Self-test", announce err=<nil>` (52 checks, 0 failed). Proves the COM vtable answers a client's QueryInterface + GetPropertyValue. Not yet heard with Narrator/NVDA by a person.


## Notification sound loudness vs Discord (v0.51.0, 2026-12-11)

- **Asset (measured):** afked-nudge.wav as supplied, SHA-256 7c90c340…fa36, mono 16-bit 48 kHz, 235 ms; peak −25.1 dBFS, RMS −39.7 dBFS over the file. Bundled byte for byte (`notify.TestBundledSoundUntouched`); played with PlaySound at the OS mixer level, no gain.
- **Comparison with Discord's chat notification:** NOT VERIFIED. Discord's audio isn't available here to measure, and the check must happen on the same device and mixer settings (handoff §05). Method for the founder's PC: play a Discord message ping and AFKed's sound (Settings › Notification sound, then a new item while minimized) at the same system volume; record both with a loopback recorder (e.g. Audacity WASAPI loopback) and compare short-event peak and RMS. Pass: AFKed at least ~2 dB quieter in both. Result: pending.

## Soft Landing (v0.59.0, 2026-12-11)

Acceptance criteria from the approved 09E handoff, with where each is checked:

| # | Criterion | Evidence | Status |
|---|---|---|---|
| 1 | Expanded through 5,999 ms, starts at 6,000 ms, settled at 7,625 ms | `overlay.TestSoftLandingStartsAtSixSeconds` (simulated clock) | PASS (logic) |
| 2 | Hover in any phase: no jump, awake within 250 ms, never lands while hovered | `overlay.TestSoftLandingHoverWakesFromCurrentPose` (every 100 ms of the landing) | PASS (logic) |
| 3 | Eligible notification wakes at once and holds 10 s from the latest | `overlay.TestSoftLandingNotificationHold` | PASS (logic) |
| 4 | Filtered or DND events don't wake; unread unchanged | code path: filters, then `QuietHours()` return before any wake; the wake never touches `MiniSeen` | Reviewed; NOT VERIFIED on Windows |
| 5 | Repeated events: no duplicate timers or stuck controls | `overlay.TestSoftLandingRepeatedEvents`; timers re-set by id (one each) | PASS (logic) |
| 6 | Same bounds and anchor; final lockup centred | `layout.TestSoftLandingContainerAndMotion` (every 60 fps frame, with and without Discord and the badge) | PASS (layout) |
| 7 | Silent, no focus theft, no idle animation, no network | No sound call on either path; `WS_EX_NOACTIVATE` + `MA_NOACTIVATE` unchanged; the frame timer stops when settled; no network code | Reviewed; NOT VERIFIED on Windows |
| 8 | Keyboard, reduced motion, cleanup, hidden hit targets | `overlay.TestSoftLandingReducedMotion`; `layout.TestSoftLandingHitsAndWake`; timers killed in `hide`/`restoreFromMini` | PASS (logic) |

- **Recording:** `AFKed-soft-landing-before-after.mp4`, 60 fps at real speed, rendered from the real layout code (v0.58.2 vs v0.59.0) with the SVG renderer, not captured from Windows.
- **Real-Windows feel** (GDI+ frame pacing on the founder's PC, drag area hover, Focus Assist): NOT VERIFIED.

## Briefing quality benchmark baseline (2026-12-14, Linux replay of the founder's cache)
- **Method:** `go run ./cmd/afked-audit -cache <founder cache, staged 2026-12-14 02:17>` (v0.84.0 + main). Same data, no fetching.
- **Result:**
  - Average 65.6/100 over 47 games.
  - Weakest: Escape from Tarkov 30, TF2 30, Genshin 40, VALORANT 47, Fortnite 49, Minecraft 50, Roblox 50.
- **Agreement with the founder's v0.81.1 hand scores:** Pearson r = 0.54 over 36 games both scored. Founder average 48.4; the benchmark is more generous because it can't judge depth or load time.
- **Findings (38):** 18 empty Watch, 7 text artifacts, 5 empty Catch Up, 4 misfiled topics, 3 low-value leads, 1 leak near the top.
- **Caveat:** automated and deterministic. It is not a substitute for a hand audit, and it's labelled that way everywhere it prints.

### Smooth scrolling — CI real Windows (GitHub windows-latest), 2026-12-15, commit df852be3
Method: `AFKed.exe --selftest`, check "smooth scrolling": the demo briefing with every story open, 760×960 at 100 %, 120 scroll frames a quarter wheel step apart, painted directly (old path) and from the content cache.
Result: cached p95 11.3 ms, worst 13.7 ms, 0 frames over 50 ms (cache build 16.3 ms, once); direct p95 17.0 ms, worst 54.0 ms, 1 frame over 50 ms. Not measured here: the old per-notch `layout.Build` (removed from the wheel path), which is the larger cost on long pages. Founder's feel test on WoW Forever Catch Up still to do.

## 2027-01-01: loading completion and the seasonal theme switch, real Windows (self-test "loading fade")
- **Hardware / OS:** GitHub Actions windows-latest, Windows Server 2025 Datacenter 24H2 (build 26100), DPI 96, reduce motion = on. CI run 53185622699, build 4eae2bff9 (RC7 app code `50d55b3d6` + self-test hooks; no behaviour change).
- **Method:** the real overlay window is driven through a normal refresh three times: briefing shown → Refresh (manual loading screen) → ready → fade → briefing. Runs: no theme change; Christmas→Fireworks the moment the check completes (Dec 30 23:59:59 → Dec 31); Fireworks→Frostbite in the middle of the fade (Jan 1 → Jan 2). `CaptureFrame` composes exactly what WM_PAINT draws, every ~15 ms. The loading screen's own drawing (pixels ≥60 brighter than the briefing and panel) is measured in every fade frame against a fade from an empty panel. A control run uses RC6's fade (from the loading frame).
- **Numbers:** RC7 fade: 12/12/13 fade frames over 234/227/231 ms; loading screen never came back after the fade; the fade starts from 0 loading-screen ops; loading-content brightness 1.0/0.9/1.0 (limit 8). Control (RC6 fade): 110/106/110 loading ops under the briefing, brightness 125.3/129.2/135.9, so the check fails RC6 as it should. The theme changed in both switch runs (logos seen: christmas+fireworks, fireworks+frostbite). 63 checks, 0 failed.
- **Limit:** reduce motion is on in CI, so the logo's animation timer (`fireFrame`) doesn't run there. The theme was applied through `logoSync`. `fireFrame`'s date-rollover path is covered by `TestThemeSwitchLeavesLoadingAndFadeAlone` (it never touches loading or fade state), and by QA's live pass with animations on.
