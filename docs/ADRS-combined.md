# ADR-0001: Local-first, no backend

Status: Accepted (2026-12-06)

## Context
The top business requirement is near-zero marginal cost: growing from 100 to 100,000 users must not grow infrastructure spend. Gamers must not need an account, and no paid AI API or cloud database may be required.

## Decision
All detection, fetching, ranking, personalization and storage run on the user's PC. Each install fetches news directly from approved public sources, for the games its owner plays only. AFKed operates no API server or database. The only planned hosted asset is a static, signed catalog file (ADR-0004).

## Consequences
+ Cost per install is effectively zero; no scaling work, no on-call, no user-data liability.
+ Privacy by construction: nothing about the player leaves the machine.
− Ranking can't use cross-user signals (e.g. "trending"). If ever wanted, it must come from sources that publish such signals, or an opt-in, aggregated design reviewed with the founder.
− Each source sees requests from many IPs; we must respect per-source terms and rate limits (staggered jitter, cache-first, ≤ 12 targets).


---

# ADR-0002: Go + raw Win32, zero third-party dependencies

Status: Accepted (2026-12-06) — revisit for richer media (see below)

## Context
Requirements: extremely lightweight, Windows desktop, overlay, tray, no runtime installs. Candidates considered:

| Option | Footprint | Notes |
|---|---|---|
| Electron | 150 MB+, 150 MB+ RAM | Violates "extremely lightweight". |
| Tauri / Wails (WebView2) | ~5–10 MB, 60–120 MB RAM when visible | Good; relies on WebView2 runtime; heavier toolchain. Rust Windows target and Go WebView2 modules could not be fetched in the build environment. |
| C# WPF / WinUI | Needs .NET runtime or 60 MB+ self-contained | Not available in build environment. |
| **Go + Win32 via `syscall`** | ~6.7 MB exe, est. 15–35 MB RAM | Stdlib only; cross-compiles from any OS; full control of window behaviour. |

## Decision
Go standard library only. Win32 (user32/gdi32/GDI+/shell32/advapi32/dwmapi) through `syscall.NewLazyDLL`. GDI+ for antialiased shapes, GDI ClearType for text. Win32 struct sizes are asserted at compile time.

The overlay layout is computed by a platform-neutral engine (`internal/layout`) that also renders SVG, so the design is testable and reviewable on any OS.

## Consequences
+ No supply-chain dependencies, tiny binary, no browser engine resident.
+ ~80% of code unit-tested cross-platform.
− Rich media (thumbnails, animated content) must be drawn by hand. JPEG/PNG decoding exists in Go's stdlib and can be blitted via `StretchDIBits`; video/GIFs would need another approach.
− If the approved visual reference requires web-grade typography/effects, revisit with WebView2 hosting the same layout content (reversible: only `internal/overlay` changes).


---

# ADR-0003: Game detection strategy

Status: Accepted (2026-12-06)

## Decision
Poll every 2 s (one Toolhelp snapshot + one HKCU registry read). Recognise a game, in order:
1. **Steam running flag** — `HKCU\Software\Valve\Steam\RunningAppID` (written by Steam itself).
2. **Install-directory match** — a process's image path is inside a Steam library app folder (`libraryfolders.vdf` + `appmanifest_*.acf`) or an Epic install (`*.item` manifests). This auto-supports every installed Steam/Epic game with no curation.
3. **Curated exe names** — for launchers without readable libraries (Riot, Battle.net, Minecraft, standalone).

Ignore lists (catalog) exclude helpers (crash handlers, anti-cheat services, redistributables, launchers) and Steam tools (Wallpaper Engine, SteamVR, runtimes, Proton).

A start or stop must persist for two consecutive polls. Image paths are looked up once per new PID. Libraries are rescanned every 15 min, or immediately (max once/min) when an unknown process appears under `steamapps/common`.

## Alternatives rejected
- WMI process events: COM-heavy, higher idle cost in practice, more failure modes.
- ETW / kernel callbacks / hooks: excessive privilege; anti-cheat risk.
- Window-title matching: brittle and localised.

## Consequences
Zero-configuration for Steam and Epic libraries. Non-Steam/Epic games need catalog entries (exe names should be verified against real installs).


---

# ADR-0004: Content sources and catalog updates

Status: Accepted for prototype (2026-12-06); legal review pending before public launch

## Decision
- Sources are pluggable `Fetcher`s. Each must have an entry in `docs/SOURCES.md` showing it is commercially permitted before it can ship.
- **Launch source: Steam News (`ISteamNews/GetNewsForApp`)**, official developer announcements only (`feeds=steam_community_announcements`). Third-party press articles that Steam aggregates are excluded.
- We show title, a short cleaned excerpt (≤ 260 chars), source attribution and a link to the original. No full-text republication.
- Cache-first; background refresh only when the cache is > 20 min old; prefetch ≤ 12 recently played games every ~3 h ± 20% jitter, with 5–30 s between requests.
- The catalog ships embedded. **Future:** daily conditional GET of a signed `catalog.json` from static hosting (GitHub Releases/Pages or a CDN free tier), verified with an embedded Ed25519 public key. This needs a hosting account → founder decision.

## Consequences
Games not on Steam (Valorant, LoL, Fortnite, Minecraft, WoW) are recognised but show an honest "We're not tracking news for this game yet" state until a permitted source is approved for them.


---

# ADR-0005: Overlay windowing model

Status: Accepted (2026-12-06)

## Decision
A separate top-level popup window: `WS_POPUP` with `WS_EX_TOPMOST | WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW`; `WM_MOUSEACTIVATE → MA_NOACTIVATE`; shown with `SW_SHOWNOACTIVATE`. Rounded corners via DWM on Windows 11, window region on Windows 10. Per-monitor-v2 DPI aware. Positioned in the configured corner (default top-right) of the monitor showing the game; re-asserts topmost once per second while visible (no activation), because games often create their window after the overlay appears.

## Rejected
- In-game overlays (DirectX/Vulkan hooking, DLL injection): forbidden by requirements, and anti-cheat risk.
- Layered per-pixel-alpha window: higher complexity, and GDI ClearType text doesn't compose with per-pixel alpha.

## Consequences
Works over windowed and borderless-fullscreen games. Exclusive-fullscreen games may cover it; mouse-locked games may hide the cursor (see ARCHITECTURE §6 for mitigations).


---

