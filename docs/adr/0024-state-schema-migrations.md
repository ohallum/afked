# ADR 0024: versioned state.json and one-way, idempotent migrations

Date: 2026-12-12 · Status: accepted (v0.71.0, P0.1)

## Context
v0.68 changed the XP pace (founder: "365 days to level 100"). Its in-place
rule migration re-derived the level from a capped lifetime, so the founder
went from Lv 15 (v0.67, 07:36) to Lv 4 (v0.69, 09:07). Nothing was deleted:
the XP sat in `xp.carry`, which the slower pace pays out at ≤100 a day, and
`ach:level-10` stayed unlocked. But the level visibly dropped, and the root
`version` was always forced to 1, so there was no schema version to migrate
against. The streak counted only challenge days, so 4 days of briefings
showed as "1 / best 1".

## Decision
- `state.json` gets a root `schemaVersion` (2 in v0.71) next to `version`
  (kept at 1 for older builds) and `appVersionLastRun`. `xp.ruleVersion`
  stays separate.
- `internal/store/migrate.go` keeps an ordered list of migrations that run
  inside `LoadState`, before any XP code sees the state. Before the first
  one: a byte-for-byte backup `state.json.bak-v{lastApp}-{yyyyMMddHHmmss}`
  (newest 5 kept). Then each runs once, records `metrics.migrations[]`
  (`from, to, name, at, ok, backup, restoredLevel, fromCarry, streak`), and
  the result is written atomically (tmp → fsync → rename). Every JSON file
  the store writes now uses the same atomic path.
- Shipped migrations are never edited; a schema change appends one.
- **XP rule changes never lower a level** (`xp.HoldLevel`): when a new rule
  would put a player lower, the old level is held, the XP it represents is
  paid from `carry` first (founder decision 2026-12-12: "Lv 15, paid from
  carry"), any shortfall is granted, and `xp.grandfathered` records it.
  Queued level notices at or below the level are dropped; one "Progress
  restored" notice replaces them. No level-down animation is possible.
- Migration 001 (`001_xp_repair_v071`) restores the highest proven level:
  `ach:level-N` unlocks or the player's own `afked.log`/`.old`
  ("→ level L" lines), and rebuilds the streak from the briefing days
  (`activeDays`) plus the challenge days already counted (founder decision:
  a briefing day or a challenge done both count). From now on a briefing
  day keeps the streak alive (`xp.MarkActiveDay`).

## Consequences
- Founder's PC: Lv 5 → Lv 15 (3,165 XP from carry, 4,830 still queued),
  streak 4/4, 3-day streak reward paid once. Dry-run on the real file.
- A player who never lost a level sees nothing: the repair is a no-op.
- The PR-4 curve change (founder: faster start, still about a year to 100)
  goes through the same rule: `newLevel = max(curve(lifetime), old)`.
