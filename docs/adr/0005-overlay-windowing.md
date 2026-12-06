# ADR-0005: Overlay windowing model

Status: Accepted (2026-12-06)

## Decision
A separate top-level popup window: `WS_POPUP` with `WS_EX_TOPMOST | WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW`; `WM_MOUSEACTIVATE → MA_NOACTIVATE`; shown with `SW_SHOWNOACTIVATE`. Rounded corners via DWM on Windows 11, window region on Windows 10. Per-monitor-v2 DPI aware. Positioned in the configured corner (default top-right) of the monitor showing the game; re-asserts topmost once per second while visible (no activation), because games often create their window after the overlay appears.

## Rejected
- In-game overlays (DirectX/Vulkan hooking, DLL injection): forbidden by requirements, and anti-cheat risk.
- Layered per-pixel-alpha window: higher complexity, and GDI ClearType text doesn't compose with per-pixel alpha.

## Consequences
Works over windowed and borderless-fullscreen games. Exclusive-fullscreen games may cover it; mouse-locked games may hide the cursor (see ARCHITECTURE §6 for mitigations).
