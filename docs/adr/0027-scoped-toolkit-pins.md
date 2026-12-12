# ADR 0027: Toolkit stars and pins belong to a game

Date: 2026-12-12 · Status: accepted (v0.71.0, P0.5). Supersedes the global favorites of 2026-12-11.

## Context
v0.70 kept `favTools` and `pinTools` as global arrays (founder, 2026-12-11:
"if I favorite wowhead and go into COD, I can see it there"). The v0.71
handoff (P0.5) reports the result: the CurseForge (WoW addons) pin sat on
the banner and Toolkit of Call of Duty, CS2 and Fall Guys.

## Decision
- Stars and pins are saved per game key: `favToolsByGame` and
  `pinToolsByGame` (new JSON names rather than reshaping `favTools` /
  `pinTools`: an older build reading an object into an array would fail
  to load the whole state.json).
- Migration 003 (schema 4) places each global star or pin on the games
  where the resource is mapped and the player opened it (`resOpened`),
  else on the mapped games they played. A pin with no star is starred
  from the registry. What it can't place stays in the old lists (kept,
  never shown). The founder's file: `{"bnet-wow@forever": ["curseforge-wow"]}`.
- "Pin for all WoW editions" (`ToggleResourcePinAll`) appears only on a
  pinned site that serves more than one edition of the same game
  (`resources.EditionKeys`); it never crosses families. Pressing it again
  keeps the pin on this edition only.
- Render guard: a registry resource shows on a game only if mapped to it
  (`resources.ServesKey`); otherwise it is dropped and logged once.

## Consequences
- A site starred on WoW Forever no longer shows on CoD. This reverses the
  2026-12-11 behaviour, as the handoff asks; flagged in the release report.
- Tests: `store:TestMigrateScopedTools`, `store:TestMigrateScopedToolsKeepsUnplaced`,
  `app:TestToolkitPinsStayWithTheGame` (20 games), `resources:TestPinScope`,
  `layout:TestMiniTools`.
