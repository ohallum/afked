# ADR 0032: Animated seasonal logo themes

Date: 2026-12-14 · Status: accepted (founder brief and calendar approved 2026-12-14)

## Context
The founder asked for animated seasonal logos on the main window's header and on the small icon while it shows AFKed (never on Standby's "powered by"). The themes are Christmas, Frostbite, Haunted, Lucky, Fireworks, Cosmic, Overcharged, Autumn, Valentine's, Easter and Summer, plus the existing AFKed Inferno and the standard logo.
- Automatic Seasonal is the default, any theme can be picked all year, and the choice is saved locally.
- The brief requires the themes to be lightweight, bundled and to reuse the fire logo's architecture.
- AFKed Inferno stays the level 100 reward (founder, 2026-12-14).

## Decision
- **One slot, no new system:** the themes are entries in the XP Locker's existing "Logo effect" slot (`xp.FreeLogos`).
  - Everyone owns them; AFKed Inferno is still unlocked at level 100.
  - The slot's default is `logo:seasonal`; a player's own pick is kept.
  - With XP off, the calendar decides.
- **Calendar:** `layout.SeasonalLogo(local date)`:
  - Fireworks: Jan 1, Jul 1–4 and Dec 31.
  - Frostbite: January.
  - Valentine's: Feb 7–14.
  - Lucky: Mar 10–17. It keeps those days where Easter's fortnight overlaps them.
  - Easter: the two weeks before Easter Sunday, and the day.
  - Summer: June to August.
  - Autumn: Sep 1 to Oct 20.
  - Haunted: Oct 21–31.
  - Christmas: Dec 1–30.
  - The rest of the year: the standard logo.
- **Drawing:** `layout.LogoFX` draws each theme in code from a few fixed unit shapes placed by position and scale, as AFKed Inferno does.
  - There are no image files.
  - Spinning shapes use a fixed set of pre-rotated outlines, so the Windows renderer's outline cache stays small.
- **Animation, reusing the Inferno timer (`fireID`, about 12 fps):**
  - **When it runs:** only while the logo is on screen: the window is open, or the small icon has no part of Soft Landing showing. It stops once landing starts, while the window is hidden, and when Windows' reduced motion is on (a still frame then).
  - **What a frame does:** each frame swaps only the logo's shapes (`layout.AnimateLogo`, about 17 µs) and repaints only the logo's box. The paint skips operations outside the rows being repainted.
  - **Why:** rebuilding the page every frame (the old Inferno path) cost about 51 ms per frame with a real briefing, over half a CPU core at 12 fps.
- **Fixes found along the way:**
  - The Windows outline cache grew without limit while AFKed Inferno ran (new outlines every frame). It is now capped.
  - Paths now support transparency on Windows and in SVG previews.

## Unchanged
Standby's "powered by", sponsor placement, the six-second landing delay, the landing animation, notifications, overlay sizes, XP rules, navigation and the taskbar icon.

## Cost
- No new requests, dependencies or services: $0.
- Animation runs only while visible, at a few dozen shapes a frame.
