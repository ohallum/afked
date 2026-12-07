# ADR 0016: Orbital Collapse dismissal

Status: accepted (2026-12-07). Founder-approved signature exit. Spec `docs/spec/orbital-collapse-exit.md`; approved prototype `docs/spec/approved-orbital-collapse.html`.

## Decision
- **Trigger:** Time to Play plays Orbital Collapse (720 ms), then dismisses. The button, footer and wording are unchanged.
- **Implementation:** `internal/layout/exit.go`, a pure function of `UIState.ExitT` like the loading animation (no new framework). It follows the prototype's keyframes and easings:
  - dashboard scales 100%→95% and fades out over 0–216 ms;
  - the outer comet ring (216 px) turns clockwise and the inner ring (190 px) counter-clockwise, 180° opposite; both use the conic trail transparent 0–43%, #6944CC 13% at 65%, #A78BFA 95%, #F5EEFF 98%;
  - 15 particles (radius 109–121 px, 2–4 px, 35–95% opacity) spiral in;
  - the wordmark contracts;
  - an 8 px #F5EEFF point appears at about 76–84% and is gone by 720 ms.
- **Overlay:** `startExit` and `finishExit` run a 16 ms (~60 fps) timer. Repeated clicks are ignored, and nothing is clickable during the animation.
- **Fallbacks:** hide at 1.5 s even if the timer stalls. Reduced motion (Windows setting) and Escape dismiss immediately.
- **After the animation:** the window is hidden (SW_HIDE), so nothing sits over the game. AFKed keeps running in the tray. The hotkey reopens the overlay with the same cached briefing and tab. Manual refresh keeps the loading animation.
- **Cost:** none. No assets, requests or dependencies.
