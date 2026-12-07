# ADR 0011 — Watch YouTube inside AFKed (embedded player)

Date: 2026-12-07 · Status: **Proposed**. The founder requested it ("like in the Blizzard launcher"). It's a significant architectural addition, so it is recorded here before it is built.

## Context
- The overlay is pure Win32 + GDI+ with no browser engine, so it cannot play video.
- YouTube allows embedding through its official IFrame player (the embed URL). Downloading or re-hosting video is not allowed.

## Decision (proposed)
- **WebView2.** Host the official player in WebView2, the Microsoft Edge runtime that ships with Windows 10 and 11. Use the privacy-enhanced `youtube-nocookie.com/embed/<id>`.
- **No cgo, no third-party module.** WebView2 is driven through its COM interfaces from Go via `syscall`, using the same approach as the existing Win32 code.
- **Created only on demand.** The player starts when the player clicks Play on a video, appears as a panel inside the overlay with a "Watch on YouTube" / channel link, and is destroyed when closed. Memory cost (about 60–120 MB) exists only while watching. Idle AFKed stays at about 16 MB.
- **Fallback.** If the WebView2 runtime is missing, Play opens the video in the browser (current behaviour).
- **Never auto-plays.** It plays only when the player chooses, and never while the game is in exclusive fullscreen.

## Consequences
- This is the first browser-engine dependency (a system component, not bundled).
- More code to maintain: COM vtables. They will be covered by the Windows CI self-test, which will create a player, load an embed and check that it navigates.
