# Product Requirements & Acceptance Criteria

Sources: founder brief (2026-12-06); **`docs/spec/brand-afked.md` (governing brand source of truth)**; `docs/spec/brand-positioning.md` (earlier positioning, superseded where they differ). The original Master Project Handoff and its approved overlay image have **not yet been received**.

| # | Requirement | Acceptance criterion | Status |
|---|---|---|---|
| R1 | Free, no mandatory account | App runs fully with no sign-in; no account code exists | ✅ |
| R2 | No required paid AI APIs / cloud DB | No AI calls; all storage local JSON | ✅ |
| R3 | No game interaction | Only process names/paths read; separate non-activating window (ARCHITECTURE §4) | ✅ by design · ⏳ verify on Windows |
| R4 | Automatic detection of any game | Steam, Epic, GOG, EA, Ubisoft, Rockstar, Battle.net, Riot, Xbox/Game Pass libraries; Windows game list; engine heuristics; 71-game catalog; debounced (ADR-0003) | ✅ tested · ⏳ real-PC check |
| R5 | Top-right scrollable overlay | Default corner top-right; wheel scroll; scrollbar | ✅ layout tested · ⏳ Windows paint |
| R6 | Briefing on every recognised launch | Overlay shown on every `GameStarted` (unless the player muted that game) | ✅ tested |
| R7 | One-click dismissal | "Time to Play" button and × both dismiss | ✅ |
| R8 | Auto-close on game exit | Hidden on `GameStopped` | ✅ tested |
| R9 | Local personalisation & storage | Category toggles, mute per game, click affinity, overlay size/corner in `settings.json` | ✅ |
| R10 | Lightweight | ~6.7 MB exe, no browser engine, 2 s poll | ✅ build · ⏳ measure RAM/CPU |
| R11 | Commercially permitted sources only | `docs/SOURCES.md` register; official Steam announcements only | ✅ · ⚖ legal review before launch |
| B0 | Brand is AFKed (AFKed.ai); no GameIntel references | App, exe, data folder, tray, docs renamed; legacy autostart entry removed on start | ✅ |
| B1 | Header "While You Were AFK..." with game and time away ("— 3 days", "— Since yesterday", "— Since your last session") | `briefing.AwayFor` + header layout | ✅ tested |
| B2 | Dismiss button "Time to Play" | Footer button | ✅ |
| B3 | Nothing new: compact confirmation, no recycled stories | Stories never re-shown; "All caught up. Game on." | ✅ tested |
| B3a | Microcopy: returning "Welcome back. Here's what you missed."; first game "Found your game. We've got you."; install "You're set. Just play."; offline "Couldn't check for updates right now." | Overlay + first-run notification | ✅ |
| B4 | Content hierarchy (AFKed spec §5) | Missed/live issues > patches > events > upcoming > news > sales (meta/community/guides/memes pending sources) | ✅ partial |
| B5 | Expand stories, visit original sources | Click card to expand; "Open source →" | ✅ |
| B6 | Distinguish official / community / rumor / sponsored | "OFFICIAL" tag on every Steam story; other labels when such sources exist | ✅ partial |
| B7 | Premium dark, restrained electric-purple, compact cards; lowercase "afked." wordmark with accent period | Theme in `internal/layout/theme.go`; `docs/design/wordmark-concept.png` | ✅ provisional until reference image |
| B8 | Configurable size & placement | `overlay.width`, `maxHeightPct`, `corner`, `margin` | ✅ settings file · UI pending |
| B9 | Recognisable game branding, media thumbnails | — | ⏳ needs source-permitted art (SOURCES.md) |
| B10 | Share stories ("Send this to your squad.") | — | ⏳ later milestone, never forced |
| B12 | Monetization room: clearly labelled sponsored discovery, modular | One SPONSORED card slot (position 3, never first, never in caught-up state, 24 h frequency cap, opt-out); provider off until a sponsor source exists (ADR-0006) | ✅ slot built · ⏳ sponsor source |
| B13 | Install once | First run self-installs per-user to `%LOCALAPPDATA%\Programs\AFKed`, appears in Settings › Apps with Uninstall, starts with Windows | ✅ built · ⏳ verify on Windows |
| B14 | Optional sign-in (Discord / Google) | Never mandatory; see `docs/proposals/sso.md` | ⏸ founder decision |
| B11 | Privacy-conscious metrics | Local-only counters in `state.json`; no telemetry | ✅ |
