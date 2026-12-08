# ADR-0018: Detection follows the player; identity can be resolved or picked

Date: 2026-12-08 · Status: accepted · Supersedes parts of ADR-0003 (recognition order)

## Context
Real-PC reports on 2026-12-07 showed the single-active-game watcher failing in ordinary situations:
- COD left running in the background kept the briefing on COD.
- A friend playing WoW Forever got only "Epic Games Launcher": a launcher helper inside `Epic Games/Launcher` passed the engine/folder heuristic, and the watcher locked onto it.
- Black Ops 7 showed as "cod25", with no sources.
- COD's own process hand-offs re-triggered the briefing after the player closed it.

## Decision
1. **Launchers' own program folders are never games** (`detect.InLauncherApp`): Epic Launcher/EOS, Rockstar Launcher/Social Club, Riot Client, EA Desktop, Origin, GOG Galaxy, Ubisoft launcher, Battle.net, Steam outside `steamapps`, Amazon Games, Overwolf, Xbox app. Their games subfolders still count.
2. **Recognised beats guessed.** Launcher library, catalog and Steam's running flag rank above guesses (Windows game list, engine folders, fullscreen), at first detection and while a guess is active.
3. **The game on screen wins** when several recognised games run (fullscreen foreground owner, debounced like a start).
4. **Families and hubs** (`catalog.family`/`hub`; COD HQ + BO6 + BO7): no hand-back to the hub shell; a hand-off within a family keeps a closed briefing closed. A catalog exe match names the specific game inside a hub folder.
5. **Closing sticks.** A re-detection within 10 minutes of the player closing the briefing, with no real break, doesn't reopen it.
6. **Identity for unknown games:** one background Steam store lookup by exact name (`sources.SteamSearch`). Otherwise the player picks with "Not the right game?", and the pick is stored as `settings.gameAliases` (detected key → game).

## Consequences
- Every reported case is a regression test (`docs/REGRESSIONS.md`). Detection cases are also replayed with real processes on Windows in CI (`selftest_scenarios_windows.go`, 12 scenarios), gated by `scripts/release.sh`.
- Windowed games behind another game can't be told apart by the foreground check; recognised-beats-guessed still applies.
- No new data leaves the PC. The Steam lookup sends only a game's name to Steam's public store search, once.
