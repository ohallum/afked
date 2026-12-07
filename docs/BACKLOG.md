# AFKed backlog: Phase 2 + Retention (prioritised)

Sources: `docs/spec/phase2-indispensable.md` and `docs/spec/retention-instant-access.md`. Status: ✅ done (with evidence), 🔨 in progress, ⏭ next, ⏸ blocked (reason).

## Retention P0, done first per the handoff
| Item | Status | Evidence |
|---|---|---|
| Repair Settings: real in-overlay Settings page (same commands as the tray) | ✅ v0.17.0 | `TestRetentionControls`, `docs/design/overlay-settings.svg` |
| Hotkey: configurable or off, conflict fallback, restores the last tab, no animation replay, hint beside Time to Play, not counted as a launch | ✅ v0.17.0 | tray `SetHotkey`, overlay `kept`, metrics `hotkeyOpens` |
| Manual refresh: real check, orbital animation, refresh humor, back to the same tab, NEW chips, caught-up/failure notes, one at a time, never reopens after dismissal | ✅ v0.17.0 | `TestManualRefresh` |
| Hotkey on real fullscreen games (exclusive vs borderless) | ⏸ needs the founder's PC run | existing Covered fallback notification |

## Zero-friction direction (2026-12-07), P1 convenience
| Item | Status | Evidence |
|---|---|---|
| Cached intelligence shows instantly; the check runs underneath and updates in place ("1 new just came in"); animation only for a first look or a manual refresh | ✅ v0.18.0 | `TestCachedLaunchIsInstant`, `TestLoadingScreen` |
| Functional Quick Intel search (header icon, Ctrl+K while focused): local, synonyms, suggestions, honest no-results with YouTube/Reddit link-outs; keyboard returned to the game after | ✅ v0.18.0 | `TestSearch`, `docs/design/overlay-search*.svg` |
| Fewer background requests (top 4 games, no Reddit comment threads in background) | ✅ v0.18.0 | COST-MODEL §5 |
| Gaming Radar (Steam charts: most played, best sellers, rising) | ⏭ P3 | needs a source review (Steam charts endpoints) |

## Phase 2, Priority 1: reliability
| Item | Status | Evidence |
|---|---|---|
| Cross-game quality gate (all sources and cached items, franchise words, videos naming another game excluded) | ✅ v0.17.0 | `TestCrossGameContamination`, `TestCallOfDutyNeverShowsGTA` |
| Centralised dedupe | ✅ (engine clustering + canonical URL + normalized title + Overview exclusion) | `TestDedupeByCanonicalURL`, `TestOverviewNoDuplicates` |
| Source coverage matrix (official, community, video, builds/meta, optimization, events) per game, with blockers | ✅ v0.17.0 | CI `flagship.md` › Source coverage matrix |
| 10-game live validation (WoW, CoD, Fortnite, Minecraft, CS2, Rust, GTA, LoL, OSRS, Elden Ring) | ✅ in CI | `validate.Flagship` |
| Close coverage gaps shown by the matrix | ⏭ | per-game source additions, each recorded in SOURCES.md |

## Phase 2, Priority 2: Optimize
| Item | Status | Notes |
|---|---|---|
| Optimization classifier | ✅ (`intel.IsOptimizeTitle`) | used by the coverage matrix |
| Hardware identification (CPU, GPU, VRAM, RAM, display, refresh, driver) via the registry and Win32 | ⏭ next | local only, never uploaded |
| Optimize tab: profiles, sourced settings ("Setting: value" lines quoted from sources with date), copy and save | ⏭ next | no invented values or FPS numbers |
| Verified pro-player configurations | ⏸ needs a licensed source | e.g. a site with permission or an API |

## Later (Phase 2 P3–P5, Retention P1–P2)
- Quick Intel search (Ctrl+K) over the local index.
- Personal library: saved builds, settings, videos and rewards, with flags when a patch outdates them.
- Saved opportunities with deadlines.
- Personalization priorities from local signals (with a reset, already in Settings).
- Returning-player first steps.
- YouTube takeaways (needs authorized transcripts or the API: founder credential).
- Optional weekly brief, inside the app only.
- Background preparation tuned by play frequency.

## From the genuine-briefing capture (2026-12-07)
- **WoW Forever edition leak:** a 2nd capture showed a retail item ("1.24.16 Mythic Plus updates", Blizzard) and a retail podcast video ("12.1.7! 12.2 News!"). Add retail markers (Mythic+, 12.x patch numbers, Midnight) to the Forever exclusion for Blizzard news and creator feeds.
- **Weak Before You Play lines:** sentence extraction produced fragments, e.g. "In the video, he provides the example of Improved Serpent Sting" and "Blizzard has been promising (or threatening?) it since…". Require a self-contained sentence (subject plus the change), or fall back to the headline.
- **No AFKed Edge and no latest patch for WoW Forever,** despite an official "WoW: Forever Hotfixes - December 4, 2026" post. Treat hotfix posts as patches.
- **Destructoid returns 403 to automated requests:** check whether the Fortnite feed items still open in a browser, and keep them only if they do.
