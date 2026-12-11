# ADR-0020: Game exit keeps AFKed open (or minimizes it), never closes it

Date: 2026-12-11 · Status: accepted (founder decision) · Supersedes the brief's "automatic closure when the game exits"

## Context
The original brief listed "Automatic closure when the game exits", and `app.onStop` hid the overlay. On 2026-12-11 the founder specified a setting, Settings › General › **When I exit a game**: "Keep AFKed open" (default) or "Automatically minimize AFKed". The overlay is never closed by a game exit.

## Decision
- `store.Overlay.ExitMinimize` (default false). `app.onStop` no longer calls `UI.Hide`. The last game's briefing becomes `a.last` (visible), so the shortcut and tray toggle it as before.
- With minimize on, the app calls the overlay's `Minimize()`, which runs the existing `minimize()` (same icon, Soft Landing, notifications). It does nothing if AFKed is already minimized, closed or loading.
- Content, tab and scroll are untouched (the overlay keeps its state). The next launch switches games through the existing show path.

## Consequences
- After a game exits, AFKed stays on screen by default. `Metrics.AutoClosed` no longer counts game exits.
- Background checks stop with the game, as before, so no notifications arrive after exit.
- Test: app `TestExitGameSetting`; `TestLaunchShowsThenRefreshesThenAutoCloses` now expects no hide by default.
