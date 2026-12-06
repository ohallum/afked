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
