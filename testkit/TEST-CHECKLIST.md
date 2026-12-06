# AFKed v0.4.0 — Windows validation checklist

Master handoff §07. Record **actual** results only. Untested = leave blank, never PASS.
Fill in `RESULTS-TEMPLATE.md` as you go. Screenshots: AFKed's own window only, never gameplay.

## A. Automated self-test (installs nothing)
1. Unzip this kit anywhere (e.g. `C:\afked-test`).
2. Double-click `RUN-SELFTEST.cmd` (or run `AFKed.exe --selftest C:\afked-test\selftest-results` in a terminal in this folder).
3. Confirm: nothing was installed (no AFKed under Settings › Apps, no tray icon, no `%LOCALAPPDATA%\Programs\AFKed`).
4. Open `selftest-results\report.txt` and the PNGs. **Before sharing, check the report for anything private** (it lists installed game names, not file paths).

## B. Install, first run, uninstall
| # | Step | Expected |
|---|---|---|
| B1 | Double-click `AFKed.exe` | SmartScreen warning (unsigned). After "Run anyway": tray icon, toast "You're set. Just play." |
| B2 | Settings › Apps | "AFKed" listed, publisher AFKed |
| B3 | Task Manager › Startup apps | AFKed enabled |
| B4 | Tray › Preview a sample briefing | Overlay top-right, game keeps focus, wheel scrolls, × and Time to Play close it |
| B5 | Settings › Apps › AFKed › Uninstall | Removed from Apps and startup, `%LOCALAPPDATA%\Programs\AFKed` and `%LOCALAPPDATA%\AFKed` deleted, "uninstalled" message |
| B6 | No admin prompt at any step | No UAC dialog |

## C. Launch lifecycle per launcher (one game each, as available)
For each: launch → overlay appears within ~4 s of the game process starting, top-right, **game keeps focus**; scroll; open one source (browser opens); Time to Play closes it; alt-tab back and forth (overlay must not reappear); quit game → nothing left on screen; relaunch same game → "All caught up. Time to play." unless new stories exist.

| Launcher | Game tested | Detected? | Correct name? | News shown / state | Closed on exit? | Notes |
|---|---|---|---|---|---|---|
| Steam (e.g. Counter-Strike 2) | | | | | | |
| Battle.net (e.g. Overwatch 2 / WoW) | | | | | | |
| Riot (League of Legends / VALORANT) | | | | | | |
| EA app | | | | | | |
| Ubisoft Connect | | | | | | |
| Epic | | | | | | |
| GOG / Xbox / other | | | | | | |
| Launcher open, no game running | | must NOT trigger | | | | |
| Unsupported / non-game fullscreen app (YouTube in browser) | | must NOT trigger | | | | |

## D. Display and input
| # | Case | Expected |
|---|---|---|
| D1 | Borderless fullscreen game | Overlay visible above game |
| D2 | Windowed game | Overlay visible, game usable |
| D3 | Exclusive fullscreen game | Record what happens (known limitation: may be hidden) |
| D4 | Second monitor, game on monitor 2 | Overlay follows the game's monitor |
| D5 | 100% / 125% / 150% / 200% scaling | Crisp text, nothing clipped |
| D6 | 720p, 1080p, 1440p, 4K | Max 80% of screen height, scrolls |
| D7 | Click inside overlay, press Esc | Closes |
| D8 | Tray › Settings › Position / Size / Larger text | Applies on next briefing |
| D9 | Untick "Show this when I launch …", relaunch | No briefing; Tray › Settings › Show briefings for all games again restores |

## E. Content states
| # | Case | Expected |
|---|---|---|
| E1 | First launch of a Steam game, online | "Checking for updates…" then stories, status "N new updates" |
| E2 | First launch, network off | "Couldn't check for updates right now." (never "All caught up") |
| E3 | Launch with old cache, network off | Cached stories + "Saved Xh ago · Couldn't check…" |
| E4 | Non-Steam game with no source (e.g. VALORANT) | "No briefing sources for this game yet. Game on." |

## F. Performance (record hardware and method)
| Metric | Target | How | Result |
|---|---|---|---|
| Idle CPU | < 1% | self-test `idle cpu`; Task Manager over 5 min | |
| RAM idle | ≤ 100 MB | Task Manager › Details › AFKed › Memory (private) | |
| RAM with overlay | ≤ 100 MB | same, overlay open | |
| Cached briefing latency | ≤ 2 s | launch → overlay visible (stopwatch/video) | |
| Gameplay impact | none measurable | in-game FPS counter with/without AFKed | |
| Download size | ≤ 20 MB | AFKed.exe size | ~7 MB |
