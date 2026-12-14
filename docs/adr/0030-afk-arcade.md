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

## Amendment (v0.77.0, founder 2026-12-13)
- **Trivia is multiple choice and hard.** Each question has four choices. The wrong NPC names are the same kind of NPC (raid bosses against raid bosses), or hand-picked where the bank has too few of that kind.
- **Flight Path Trivia is trivia to play while on a flight path,** not trivia about flight points. You pick the flight (1, 2 or 3 minutes; the daily flight is 2) and answer timed questions (12 s each, 100 points plus up to 60 for speed) until you land. The flight-point bank was replaced by 58 draft quiz questions.

## Amendment (v0.78.0, founder handoff "The Tavern")
- **Side Quests:** the Arcade is now called Side Quests. A theme system (`arcade.Theme`) names, icons, colours and words it per game.
- **The Tavern (WoW Forever):**
  - a tankard icon, antique gold and amber, a restrained hearth glow;
  - a tab on the WoW Forever briefing with the WoW games only: Loremaster Trivia (the flight quiz), Name That NPC, Don't Stand in the Fire;
  - Today's Tavern Quest, with its own streak, beside The Daily Sweat;
  - nine Tavern titles (Tavern Legend waits for leaderboards);
  - the handoff's lines, and "Back to Azeroth".
- **Hall of Legends** shows personal bests and accuracy only. Global rankings need the score server (docs/proposals/ARCADE-LEADERBOARDS.md).
- **Trivia:**
  - practice asks questions you haven't seen first;
  - a run goes from easier to harder;
  - explanations show after a quiz answer;
  - an NPC's clues all show after the answer;
  - right answers pay 2 XP each (up to 20) under the Side Quests cap.

## Amendment (v0.79.0, founder spec "Don't Stand in the Fire — Endless Raid")
- **The old 7-hazard survival game is replaced** by an endless raid: 20 encounters per tier, then the next tier, forever. It keeps the game ID (`fire`), the keys and the mouse steering; its old seconds records are set aside (`RulesFor`).
- **Encounters are data** (`raid_encounters.go`): a primary mechanic, up to four abilities unlocking at tiers 3, 5, 8 and 11, and a lighter "borrow" form that tier 16+ mixes into other encounters. All are built from six systems in `raid.go`: ground effects, beams, projectiles, enemies, pickups and player debuffs.
- **Fairness:** everything that hurts warns first (≥0.75 s for ground effects, 0.9 s for spawns); counts are capped; scaling has soft caps; a seed is the same raid for everyone and a logged run replays.
- **Modes now:** Ranked Gauntlet (today's seed, from tier 1) and the Practice Arena (encounters you've reached; its own records; never ranked). Endless Adventure (levels, loot, Legendaries, save and resume) is the next round.
- **Names:** the encounters use AFKed's own names (Living Bomb, Deep Breath…), not boss names from any game, and original shapes (spec §29).
- **Score:** encounters completed × 1000 + progress through the current one + health left; shown as "Tier T · E/20".

## Amendment (v0.80.0, Endless Adventure; founder: "I want the characters to be able to get loot to make them better in the boss fights")
- **A raid character** (`arcade.Hero`, saved in arcade.json) with an infinite level, six gear slots, a 30-item bag, upgrades and a Legendary collection. Only Adventure runs use it; Ranked and the Practice Arena stay standardized.
- **Gear changes the fight** through one set of stats with soft caps (damage reduction below 60%, resistances below 75%, …) applied in `RaidRun.take`, movement, potions and pickup reach. Legendary and upgrade effects run on cooldowns; a test checks that all ten Legendaries together can still die.
- **No rerolls:** each encounter's loot roll is seeded by the character's seed, tier and encounter and is marked rolled before the result is known; loot goes into the bag (and is saved) the moment it drops. Level-up offers are seeded too.
- **Checkpoints, not mid-tier saves:** a wipe or a quit resumes at the start of the tier you reached. Saving a fight mid-encounter (every hazard and enemy) wasn't worth the complexity; a tier is about four minutes.
- **Adventure doesn't touch the ranked best;** it does count toward the raid achievements.

## Consequences
- The XP pace changes. With Arcade play, level 100 can come sooner than the year set in v0.71. The site FAQ says so, and the values are one table to retune.
- No new dependency, no network use, $0.
- The overlay redraws at 60 fps during a run only. Pause and the frame clock stops.
