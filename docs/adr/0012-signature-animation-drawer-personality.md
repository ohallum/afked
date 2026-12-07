# ADR 0012: Signature loading animation, navigation drawer, personality engine

Date: 2026-12-07 · Status: Accepted. Implements the UI & Animation Handoff (`docs/spec/ui-animation-handoff-v1.md`), Phase One.

## Decisions
- **Native animation, no web view and no GIF.** The orbital animation is drawn by the existing display list.
  - The display list gains a stroked polyline (`OpStroke`). It is drawn by GDI+ (`GdipDrawLines`) and by the SVG previews.
  - Frames are a pure function of time (`UIState.AnimT/ReadyT`), so they are unit-testable and previewable on any OS.
  - Frame rate is 30 fps, and only while the loading screen is visible. Animation frames reuse the window geometry; nothing else repaints.
- **Completion is driven by readiness.** There is no minimum loading time (the old 0.9 s minimum was removed).
  - Phrases rotate only while the sources are really being checked.
  - Once the briefing is ready, the completion sequence runs in 1.3 s: collapse, pulse and ripple, then Update Complete with the bar and 100%. A 0.3 s reveal follows.
  - The loading screen never shows percentages or source counts.
- **Reduced motion.** When Windows "Show animations" is off (`SPI_GETCLIENTAREAANIMATION`), the rings hold still, the drawer opens instantly, and completion takes 0.55 s.
- **Skip the loading screen** when the game's intelligence was prepared within the last 3 minutes (a quick relaunch).
- **Personality engine.** A local registry (`internal/personality/phrases.json`) holds 128 founder-approved lines across 18 franchises, universal lines and discovery lines.
  - Each line has an ID, scope, text, humor, first-launch eligibility and an optional season.
  - Games match by whole words in their names.
  - Recently shown IDs are stored locally (`state.json` › `recentPhrases`, last 60), so the opening lines don't repeat across consecutive launches.
  - No AI calls.
- **Drawer instead of a sidebar.** It is hidden by default and opened by the menu icon. It closes on a destination, a click outside it, Escape or the menu icon.
  - Destinations without content are hidden (§17).
  - "Rewards" and "Events" are one destination, "Events & Rewards", because they are one section of the engine. Splitting them is a reversible follow-up.
- **Contextual categories by game kind**, taken from the catalog's genre tags:
  - shooters lead with the meta;
  - RPGs and MMOs lead with meta and guides;
  - sandbox games lead with updates and discoveries, and show "Builds" instead of "Meta".
  - The founder's always-on tabs stay (Meta, Guides, Videos, Patches), except Meta for sandbox games.
- **Update Complete appears only in the footer** (§16), as a thin bar with 100% beside it. The banner shows a status only when there is an honest problem (cached or unavailable).
- **Creator videos must be about the game** (§22). A video is kept only if its title names the game, or its description names the game and its title doesn't name another catalog game. Identical titles appear once.

## Not done here (Phase Two)
- Search.
- Maps/Classes categories (no source for them yet).
- Universal discovery of unknown games' ecosystems.
- Manrope/Inter fonts (OFL files to bundle).
- WebView2 video player (ADR 0011).
