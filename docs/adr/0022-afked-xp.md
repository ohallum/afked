# ADR 0022: AFKed XP, a local universal progression

- **Status:** accepted, 2026-12-12 (v0.67.0)
- **Spec:** founder handoff "AFKed XP" (2026-12-12)

## Decision
- **`internal/xp`** is a pure package with no I/O:
  - rules and caps;
  - the level curve, exactly as the handoff gives it: round to 25 of 100 + 25(L−1) + 0.12(L−1)², which is 169,400 XP to level 100;
  - ranks, prestige I–IX and Prestige Master;
  - game mastery tiers: Bronze 100 → Legendary 10,000;
  - 116 original achievements;
  - about 100 cosmetics in 11 collections;
  - legacy rules, including a frozen 153-game original roster.

  `State.Apply(event)` handles dedupe, eligibility, XP, levels, mastery, unlocks and achievements in one step.
- **Caps** (handoff §02, tunable):
  - 400 XP a day from repeatable actions;
  - one-time discoveries and achievement bonuses sit outside the cap;
  - per-kind daily limits and shared groups (views 8 a day, links 5 a day);
  - unique content IDs;
  - once per game per day for launches;
  - shares once a week.

  Nothing pays for refreshes, idle time, settings or repeated clicks. Clock rollback doesn't reopen a day.
- **Events come from actions that already succeeded** in `internal/app`, never from screens being drawn:
  - AFKed opened;
  - a game launch was detected, and the first launch of each game;
  - a game's briefing was opened for the first time;
  - a fresh catch-up was seen;
  - Time to Play from a fresh briefing;
  - a build, guide or patch was opened (unique);
  - a Toolkit or creator link was opened;
  - a video was saved;
  - a creator was favorited;
  - AFKed's link was copied (the clipboard write succeeded);
  - the player came back after 7 or more days away.
- **UI:**
  - The header pill shows the emblem, the level and a thin bar. Exact progress is in the tooltip, and "+XP" floats for 1.8 s.
  - "Your Journey" has four tabs:
    - Overview: the hero with frame, emblem, title and calling card; the next unlock; stats; today's XP against the cap; how XP is earned; prestige with a confirm step.
    - Locker: 8 slots, each item with preview, rarity, lock state and unlock condition; equip, and restore default.
    - Achievements: progress bars, with hidden achievements revealed at 80%.
    - Passport: games explored and launched, genre coverage and mastery.
  - Celebrations queue in the overlay and show only while the full overlay is visible, so nothing pops over a game or steals focus. They show one at a time, and reduced motion skips the entrance animation.
- **Art:** every emblem, insignia, frame, card, bar and badge is drawn from polygons in `layout/emblem.go`. No game's assets or names are used.
- **Settings:** "AFKed XP" On/Off is the feature flag. The state is stored in `state.json` (`xp`, versioned).

## Consequences
- **Simulation** (`xp.TestSimulation`): a casual player reaches about level 44 in a year, a regular player about 84, and a heavy player who hits every cap reaches level 100 in about a year. Level 10 comes in 2–15 days.
- Local state can be edited, so there are no leaderboards, no verified referral rewards and no claims of entitlement. Legacy cosmetics say "local history, not verified".
- No new requests and no new costs.
- Still to come: export/import backup and a local share card image (alongside Build Lab's image export), plus sounds, which follow the existing sound settings and are off for now.
