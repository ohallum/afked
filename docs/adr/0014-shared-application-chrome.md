# ADR 0014: Shared application chrome (header, footer, controls)

Status: accepted (2026-12-07). Source: founder handoff "Header, Footer & Global Control Layout Refinement" (`docs/spec/header-footer-layout-refinement.md`).

## Decision
- **One module, `internal/layout/chrome.go`, builds the header and footer for every page.** Metrics come from the `chrome` tokens group in `design-tokens/tokens.json`, generated as `TokChrome*` and `--afk-chrome-*`. Sizes adapt per overlay size via `ChromeFor(width)`. A new page calls `headerBar(&L, b, st, m, width)` and, for game pages, `gameFooter`.
- **Header** (52 px): ☰ menu and the afked. logo (goes to Home) on the left; search, settings, profile avatar and × on the right. Hit areas are 36 px with 8 px spacing.
  - The tagline is gone.
  - The tracked-game count moved to the drawer's My Games item.
  - The username moved into the profile menu.
  - The lock moved to the profile menu. While unlocked, the header shows a "Drag to move" chip that locks again on click. Default stays locked.
- **Footer** (60 px): status dot, a user-facing title and the last-checked time on the left; refresh icon and Time to Play on the right.
  - States: current, new, refreshing, cached, offline, unavailable, no source (`briefing.FooterStatus`).
  - "You're caught up" appears only after a successful check.
  - Progress shows only while a check runs: sources answered of total, no percentage.
  - The refresh button is inert while a check runs. Time to Play is always available.
- **Offline** is distinguished from "sources didn't respond" by Windows' `InternetGetConnectedState`. This runs locally and makes no request.
- **Hierarchy:** filled purple is only for Time to Play and selected controls. Utilities are neutral icon buttons. Active tabs are underlined. The banner's status pill was removed; status lives in the footer.
- **Accessibility:**
  - Every icon-only control has a tooltip (`Hit.Tip`), shown on hover or keyboard focus.
  - Tab / Shift+Tab / Enter / Space move between and activate controls while AFKed has the keyboard (`Layout.FocusOrder`), with a visible focus ring.
  - AFKed still never takes focus from a game by itself.

## Supersedes
- The header part of ADR 0012 (tagline, profile chip, header lock).
- The footer's "Update Complete. ▬ 100%". That moment stays in the launch and refresh animation.

## Cost
UI only. $0 at any scale.
