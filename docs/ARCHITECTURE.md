# AFKed — Technical Architecture

_Game time is for gaming. Not catching up._ Life nerfed your game time. We buffed it. Built by sweaty no-lifers. For hardcore casuals. Governing spec: `docs/spec/master-handoff-v1.0.md` (brand: `docs/spec/brand-afked.md`). Design tokens: `design-tokens/tokens.json`.

_Status: Milestone 1 (Windows prototype). Last updated 2026-12-06._

## 1. Shape of the system

AFKed is **one small Windows executable** that runs in the notification area. No AFKed server sits in the request path at any time.

```
 ┌──────────────────────────── User's PC ─────────────────────────────┐
 │                                                                    │
 │  AFKed.exe  (Go, stdlib only, no runtime to install)               │
 │                                                                    │
 │   Watcher ──► App orchestrator ──► Briefing ranker ──► Overlay     │
 │   (every 2s:     (sessions,          (new-since-last,   (Win32 +   │
 │   process list,   cache, metrics)     priority, dedupe)  GDI/GDI+) │
 │   Steam flag)        │                                             │
 │       │              ├──► Local store  %LOCALAPPDATA%\AFKed    │
 │       │              │    settings.json · state.json · cache\      │
 │       ▼              ▼                                             │
 │   Launcher libraries     Source fetchers (direct HTTPS)            │
 │   (Steam .vdf/.acf,      ─────────────────────────────────┐        │
 │    Epic .item; read-only)                                 │        │
 └───────────────────────────────────────────────────────────┼────────┘
                                                             ▼
                                       api.steampowered.com (ISteamNews)
                                       … further approved sources later
 Optional, static, free-tier hosting (future): signed catalog.json updates
```

### Why this meets the cost requirement
| Growth driver | Cost to AFKed |
|---|---|
| More installs | $0 — each PC detects, fetches, ranks and stores for itself. |
| More news requests | $0 — requests go from the user's PC directly to the source; each PC only asks about games its owner plays (≤ 12 prefetch targets, staggered with jitter). |
| Personalization | $0 — counters live in `state.json` on the user's disk. |
| Catalog updates (future) | ≈$0 — one static, signed JSON on a CDN/GitHub Releases; one small conditional GET per install per day. |

There is no account system, database, AI API or backend to scale.

## 2. Components

| Package | Responsibility | Platform |
|---|---|---|
| `internal/detect` | Read Steam/Epic libraries (read-only), list processes, recognise the running game, debounce start/stop. | neutral (OS behind `System` interface) |
| `internal/catalog` | Embedded curated catalog: non-Steam exe names, tool/helper ignore lists, Steam-ID mapping. | neutral |
| `internal/sources` | Approved source fetchers (Steam News), text cleaning, category classification. | neutral |
| `internal/briefing` | "While You Were AFK..." assembly: never recycle stories, priority ranking, dedupe, copy. | neutral |
| `internal/store` | Atomic JSON persistence: settings, learned state, local metrics, news cache. | neutral |
| `internal/layout` | Overlay display list (cards, badges, wrapped text, hit-regions, scroll). SVG renderer for previews. | neutral |
| `internal/app` | Orchestrates watcher → cache-first briefing → background refresh → overlay; prefetch loop. | neutral |
| `internal/winapi` | Win32 bindings via `syscall` only; compile-time struct-size guards. | Windows |
| `internal/overlay` | Topmost, non-activating, DPI-aware overlay window; GDI+ shapes, ClearType text. | Windows |
| `internal/tray` | Notification-area icon and menu (the only persistent UI). | Windows |
| `cmd/afked` | Windows entry point and wiring. | Windows |
| `cmd/afked-preview` | Renders the overlay to SVG on any OS for design review. | neutral |

~80% of the code is platform-neutral and unit-tested on any OS.

## 3. Key flows

**Game launch**
1. Watcher sees a new process (path fetched once per PID) or Steam's `RunningAppID` flag.
2. Recognition order: player's alias ("Not the right game?") → Steam flag → install-dir prefix match against launcher libraries → curated exe name (a specific game wins inside a hub folder) → guesses (Windows game list, engine folders, fullscreen). Launchers' own program folders, helpers, anti-cheat and tools are never games. Recognised beats guessed; with several games running, the one on screen wins (ADR-0018).
3. Must persist for 2 polls (~4 s) → `GameStarted`.
4. App snapshots what this player has already been shown, builds a briefing **from cache immediately** and shows the overlay (the game is still loading).
5. If the cache is older than 20 min, fetch in the background (8 s timeout) and update the overlay in place. Offline → keep cached stories and note "Couldn't check for updates right now."
6. Stories shown are recorded per game, so a relaunch with nothing new gets the compact **"All caught up. Game on."** state rather than recycled stories.

**Game exit** — process gone for 2 polls → overlay hides automatically, `LastEnd` recorded.

**Dismissal**: "Time to Play" or × hides our window. Nothing is ever sent to the game. A re-detection within 10 minutes without a real break doesn't reopen it.

**Unknown game**: one background Steam store lookup by exact name gives it Steam news and art. Otherwise "Not the right game?" lets the player pick, remembered on this PC.

## 3a. Briefing freshness states
Loading (nothing cached, first check running) → Fresh / Caught up after a successful check; Refreshing (cached stories shown while checking); Cached (check failed, age shown); Unavailable (no data and check failed); No source. "All caught up. Time to play." is only shown after a successful check.

## 3b. Content adapters
Each source has a registry entry (`internal/sources/registry.go`): terms URL + date checked, allowed fields, attribution, TTL, per-install daily cap, kill switch (catalog `disabledSources`). A `Guard` applies the cap and exponential backoff with jitter; adapters use conditional GET.

## 4. Non-interference guarantees
- Only `CreateToolhelp32Snapshot` (names/PIDs) and `OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION)` + `QueryFullProcessImageNameW` — the same access Task Manager uses. No memory reads, no injection, no hooks, no input simulation, no game files written.
- The overlay is a separate desktop window (`WS_EX_TOPMOST | WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW`) that returns `MA_NOACTIVATE`, so clicking it never takes focus from the game.
- Launcher metadata (Steam `.vdf/.acf`, Epic `.item`, Riot `.product_settings.yaml`, Xbox `MicrosoftGame.config`, launcher registry keys, Windows Game Bar list) is read, never written.
- **No game-file inspection by default.** Reading file names next to an unknown exe, or its version resource, happens only if the player turns on Settings › Deep detection.

## 5. Resource budget (targets; to be measured on Windows — see TESTING.md)
| Metric | Target |
|---|---|
| Idle CPU | < 0.1% average (one snapshot + one registry read every 2 s) |
| Idle RAM (working set) | < 25 MB |
| Overlay visible RAM | < 40 MB (no browser engine) |
| Disk | one native exe (about 17 MB unsigned; measure the signed build) + < 2 MB data |
| Network | Only on game launch / staggered prefetch of ≤ 12 played games every ~3 h |

## 6. Known platform limitations
- **Exclusive fullscreen** games can cover any desktop window, ours included. Most modern games default to borderless/windowed fullscreen, where the overlay works. Proper fix without injection: a desktop notification fallback (planned).
- **Mouse-captured games** (FPS) may hide the cursor once gameplay starts; the briefing appears during loading/menus when the cursor is free. A global hotkey to scroll/dismiss is planned (registered hotkey, no game interaction).

## 7. Decisions
See `docs/adr/`. Summary:
- ADR-0001 Local-first, no backend.
- ADR-0002 Go + raw Win32, zero third-party dependencies.
- ADR-0003 Game detection strategy.
- ADR-0004 Content sources & catalog updates.
- ADR-0005 Overlay windowing model.
- ADR-0018 Detection follows the player; identity resolved on Steam or picked by the player.
