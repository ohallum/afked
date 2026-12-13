# ADR-0030: AFK Arcade

Date: 2026-12-13 · Status: accepted (local first) · Founder handoff "AFK Arcade" (Arcade V1), plus Flight Path Trivia (founder, same day)

## Context
The founder asked for four mini-games inside AFKed, then a fifth: WoW flight path trivia. The handoff also asks for:
- global leaderboards and the Daily Sweat;
- XP, achievements and cosmetics;
- share cards;
- offline practice.

Constraints: zero marginal cost, no account, no game interaction, no unverified generated content.

## Decision
- **A package `internal/arcade`.** It is platform-neutral, deterministic and standard library only. Each game is a simulation stepped at a fixed 60 Hz from a seed: Fire, Skill Issue (Aim), Loot Goblin, and a shared trivia engine for Name That NPC and Flight Path Trivia.
  - Daily runs use `Seed(game, UTC day)`, so everyone gets the same run.
  - Practice uses a fresh seed.
  - Runs log compact inputs, and `Replay*` re-runs a log to its score. That is the future server's validator.
- **Layout and overlay.** `layout.ArcadeState` holds the UI state. The overlay supplies a 16 ms frame timer (only while a run is on screen), the keyboard (taken only when the player clicks Play) and the pointer. Losing focus, minimizing, hiding or changing page pauses the run.
- **Records.** Personal records, statistics and the Daily Sweat are stored in `arcade.json` (app), not sent anywhere.
- **XP.** `xp.ApplyArcade` uses the handoff's values, all configurable:
  - 10 / 25 / 25 / 50 under a 300-a-day Arcade cap;
  - Daily Sweat 100;
  - 7-day streak 250 (100 now, the rest carried).
  - Runs under 10 s pay nothing.
  - 28 Arcade achievements and 14 cosmetics go into the existing catalog (no second leveling system).
- **Trivia banks** (`internal/arcade/banks/*.json`): every question carries an answer, aliases, three clues, a difficulty, the game version checked and a reviewer's reference link.
  - Only `status: verified` questions with a reviewer and a date are ever played.
  - The shipped drafts (79 NPCs, 49 flight points) await the founder's review. Until 5 are verified, those games show "being checked".
  - Reviewer links point at Wowhead searches. They are for the human reviewer only; the app never fetches them.
- **Leaderboards** are designed and costed in `docs/proposals/ARCADE-LEADERBOARDS.md` but not built or deployed (founder: "local first, model costs"). The app makes no ranking claims.

## Consequences
- The XP pace changes. With Arcade play, level 100 can come sooner than the year set in v0.71. The site FAQ says so, and the values are one table to retune.
- No new dependency, no network use, $0.
- The overlay redraws at 60 fps during a run only. Pause and the frame clock stops.
