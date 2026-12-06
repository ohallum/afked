# Development Progress

## Milestone 1 — Architecture, repo, functional Windows prototype (2026-12-06)
**Status: built and unit-validated; awaiting first hands-on Windows run.**

Delivered
- Architecture + 5 ADRs, source licensing register, requirements/acceptance matrix, testing record.
- Zero-dependency Go codebase; `GameIntel.exe` (Windows x64, ~6.7 MB, no installer runtime).
- Detection (Steam flag, Steam/Epic libraries, catalog), Steam News fetcher (official only), ranking with never-recycle rule, local store, overlay, tray menu, autostart, first-run notification, single-instance guard, logging.
- Brand spec integrated: copy, priority order, dismissal label, compact caught-up state, official labels, purple accent.
- Design renders in `docs/design/`.

Engineering decisions made independently (reversible)
- Go + raw Win32 instead of a web-view framework (ADR-0002).
- Official Steam announcements only; third-party press excluded (ADR-0004).
- Autostart on by default (install-and-forget), toggle in tray.

Known limitations
- Not yet run on real Windows (sandbox couldn't run Wine).
- Exclusive-fullscreen games may cover the overlay; mouse-locked games hide the cursor once gameplay starts.
- No installer yet (single exe); not code-signed (SmartScreen warning).
- Non-Steam games show "not tracking news yet".

## Next milestones (proposed)
- **M2 — Windows validation & polish:** hands-on run, resource measurements, DPI/multi-monitor checks, fix findings; global hotkey (scroll/dismiss) for mouse-locked games; small settings panel for size/placement/categories.
- **M3 — Installer & updates:** per-user installer (no admin), Start-menu entry, clean uninstall; signed catalog updates from static hosting; signed binaries.
- **M4 — Content depth:** more permitted sources (publisher feeds, game-specific sites with permission), game header art if licensed, thumbnails, "what's good right now" sources.

## Founder decisions needed
1. Send the original Master Project Handoff + approved overlay reference image.
2. Code-signing certificate (cost ~$200–400/yr; removes SmartScreen warning) — when to buy.
3. Static hosting account for catalog updates and downloads (free tiers exist; needs an account/credentials).
4. Legal review of `docs/SOURCES.md` before public release.
