# ADR 0026: XP rule 3, real play only

Date: 2026-12-12 · Status: accepted (v0.71.0, P0.4); amends ADR 0022

## Context
On v0.67 the founder went from Lv 2 to Lv 15 in 17 minutes: tile clicks
in Discover and My Games paid +50 each, genre "exploration" unlocked
achievements, and one build_tool event paid +1600 through stacked
achievements. Rule 2 (v0.68) slowed the pace but kept the sources, so the
overflow piled up in carry (7,945 by v0.70).

The handoff's curve (150 × L^1.35) misses its own targets (Lv 10 in 80+
days, Lv 100 in ~60 years). The founder chose a faster start that still
takes about a year to Lv 100 (2026-12-12).

## Decision
- XP sources: check-in 25 (1/day); a launch 20 once the game ran 5
  minutes (3/day, 1 per game); Time to Play 15 when the briefing was on
  screen 10 s (3/day); complete useful actions 10 (save, valid build,
  import, customize, compare, share a build; 5/day together); sharing
  AFKed 25 (1/day, kept from the Personality Engine). Everything else is a
  0-XP signal (tiles, reading, links, first tool opens, first looks).
- No single event, achievement or reward pays more than 100. An event
  that pays nothing pays nothing through the achievements it unlocks.
- Daily challenges ask only for real play; one weekly challenge (100 XP).
- Tourist / Variety Streamer and the genre badges count genres of games
  played 5+ minutes, not tiles viewed.
- Curve: Need(L) = round5(100 + 14.75(L−1) + 0.093(L−1)²): Lv 10 at
  1,450 XP (day 7–12 of a normal day), Lv 20 at 4,615, Lv 100 at 111,075 =
  day 365 at the daily maximum (205 everyday + 100 rewards).
- Moving to rule 3 re-derives the level from lifetime XP and never lowers
  it (HoldLevel). History entries are HMAC-signed with a per-install salt.

## Consequences
Removes the v0.69 video / minimize / search / Meta / link challenges the
founder had asked for (the handoff's newer rule wins; flagged in the PR
report). Old unlocks stay unlocked. Queued carry still pays ≤100 a day.
