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

## Decision (updated 2026-12-06: "any game on the PC")
Poll every 2 s (one Toolhelp snapshot + one HKCU registry read). Recognise a game, in order:
1. **Steam running flag** — `HKCU\Software\Valve\Steam\RunningAppID` (written by Steam itself).
2. **Launcher libraries (install-folder match)** — Steam (`libraryfolders.vdf`, `appmanifest_*.acf`), Epic (`*.item`), GOG (`HKLM\…\GOG.com\Games`), EA app/Origin (`HKLM\…\Electronic Arts`, `EA Games`), Ubisoft Connect (`HKLM\…\Ubisoft\Launcher\Installs`), Rockstar (`HKLM\…\Rockstar Games`), Battle.net and other publishers (Windows uninstall entries filtered by game publisher), Riot (`ProgramData\Riot Games\Metadata\*.product_settings.yaml`), Xbox app/Game Pass (`<drive>:\XboxGames\*\Content\MicrosoftGame.config`). Every installed game from these is supported with no curation. Library reads are refreshed every 15 min.
3. **Curated exe names** — catalog of popular games (League of Legends, VALORANT, Overwatch 2, WoW, Fortnite, Minecraft, Roblox, Genshin…) for launchers without readable libraries.
4. **Windows' own game list** — exe paths Windows Game Bar/Game Mode has recognised (`HKCU\System\GameConfigStore\Children\*\MatchedExeFullPath`).
5. **Engine evidence** — files next to the exe: Unity (`UnityPlayer.dll`, `<exe>_Data`), Unreal (`*-Win64-Shipping.exe`, `Engine`/`Content`), game SDKs (Steamworks, GOG Galaxy, EOS, Bink, FMOD, PhysX, DLSS/FSR/XeSS), or a launcher install folder in the path. Two pieces of evidence = game.
6. **One piece of evidence + fullscreen** — the process owns the foreground window and it is fullscreen (Windows reports a full-screen/D3D app, or the window covers the monitor).

Names for generic detections come from the exe's version resource (ProductName), else the install folder. Games bought outside Steam are mapped to their Steam app by name (catalog aliases, then installed Steam library), so they still get official Steam News.

Ignore lists (catalog) exclude helpers (crash handlers, anti-cheat services, redistributables, launchers) and Steam tools (Wallpaper Engine, SteamVR, runtimes, Proton).

A start or stop must persist for two consecutive polls. Image paths are looked up once per new PID. Libraries are rescanned every 15 min, or immediately (max once/min) when an unknown process appears under `steamapps/common`.

## Alternatives rejected
- WMI process events: COM-heavy, higher idle cost in practice, more failure modes.
- ETW / kernel callbacks / hooks: excessive privilege; anti-cheat risk.
- Window-title matching: brittle and localised.

## False-positive guards
116 known non-game exes ignored (browsers, video players, Discord, OBS, launchers and their helpers, overlays, editors, anti-cheat). Anything under `\Windows\` is never a game. Fullscreen alone never counts. A player can always "Mute this game".

## Consequences
Every major launcher is zero-configuration, and unknown/DRM-free games are recognised by engine evidence. Catalog exe names should still be verified against real installs.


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

# ADR-0006: Reserved sponsored slot (monetization-ready, off by default)

Status: Accepted (2026-12-06)

## Context
The founder wants room for ads. The AFKed brand doc (§13) allows clearly labelled sponsored game discovery, publisher partnerships and affiliate links, built modularly, never intrusive, never at the expense of usefulness.

## Decision
- One **Sponsored** card at most per briefing, at position 3 (`briefing.SponsorSlot = 2`, zero-based), after the must-know stories, never first.
- Never shown in the compact "All caught up" state, so a briefing never exists just to show an ad.
- Always labelled: "SPONSORED" badge, "Sponsored · {advertiser}", "Learn more →". Never shows the OFFICIAL chip.
- Frequency cap: the same sponsored card at most once per 24 hours per install.
- Ad clicks never feed personalisation; impressions and clicks are counted locally (`sponsoredShown`, `sponsoredClicks`).
- Player opt-out: `showSponsored` in settings.
- Delivery is pluggable through `app.SponsorProvider`, which is nil today, so no ads ship. The intended zero-cost provider is a signed static sponsor file on the same static host as catalog updates, with targeting done on the PC by game name. No ad network SDK, no tracking, no per-user ad requests.

## Consequences
+ Monetization can be switched on with a sponsor file and no app redesign.
+ Privacy stays intact; infrastructure cost stays flat.
− Reporting is limited to what installs could report through future opt-in, aggregated telemetry. Founder decision when we get there.


---

