# ADR-0019: Soft Landing for the minimized icon

Date: 2026-12-11 · Status: accepted · Replaces the v0.57–v0.58 "compact icon" crossfade

## Context
The founder approved animation 09E "Soft Landing" at 0.4× speed (handoff `AFKed_Soft_Landing_Claude_Handoff.zip`) for the small icon's rest state. The earlier implementation polled the pointer every 400 ms, waited 10 s, faded the controls to the panel colour (300 ms), swapped to a separate "powered by" layout and faded it in (150 ms). The handoff fixes the timing (6 s + 1,625 ms, 250 ms wake from the current pose), forbids polling, and asks for one inactivity timer and one animation controller.

## Decision
1. **One pose, drawn by one builder.** `layout.MiniLand{Tools, Logo, Label, Suffix}` (0 = full controls, 1 = landed) is the single input to `buildMini`. `layout.LandAt(ms)` gives the approved choreography on `cubic-bezier(.12,.8,.15,1)`. There is no separate compact layout, so the container, anchor and hit area never change.
2. **Opacity by colour mixing.** GDI text can't take per-element alpha, and the pill is one solid colour. A part's opacity is drawn by mixing its own colours toward the pill colour; pictures get a veil over just themselves. The label's right-to-left clip is a pill-coloured mask drawn under the controls and the wordmark, so it never covers a neighbour. The wordmark is always drawn last.
3. **One state machine.** `overlay.lander` (expanded → collapsing → standby → waking) answers `due()` = max(last interaction + 6 s, latest eligible notification + 10 s) and `step(now)`. The window uses one one-shot inactivity timer (`compactID`) and one 16 ms frame timer (`veilID`) that runs only while it moves. Both are re-set by id, so they never stack. Every callback reads the current state, so stale callbacks can't act.
4. **Events, not polling.** Client and non-client (drag area) enter/leave tracking (`TrackMouseLeave`, `TrackMouseLeaveNC`). A leave that is still inside the window (moving between the two parts) is ignored. A drag counts as interaction.
5. **Do Not Disturb.** An eligible notification during Focus Assist or a full-screen presentation doesn't wake a landed icon (the count still updates). Category filters were already applied before the wake.

## Consequences
- Text keeps whole-pixel font sizes while the controls scale to .94, so the badge's number moves but doesn't shrink (6 %, not visible at 60 fps).
- The count badge fades with the controls, as in the approved screenshots. A new item still turns the pill's border purple.
- Tests: `layout` (timing table, container and continuity at 60 fps, centring, hidden hit targets, teaser) and `overlay` (acceptance timings, hover in every phase, notification hold, repeated events, reduced motion). Real-Windows feel and focus behaviour: NOT VERIFIED until tested on the founder's PC.
