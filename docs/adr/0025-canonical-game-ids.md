# ADR 0025: one identity per game; hubs have titles

Date: 2026-12-12 · Status: accepted (v0.71.0, P0.2)

## Context
Black Ops 7 had three identities on the founder's PC: `steam-1938090` (the
Call of Duty hub), `steam-3606480` (its catalog entry) and `local-cod25` (a
guess from Windows' game list on Dec 7, before the catalog knew `cod25`).
Favorites, mastery and builds split across them, My Games listed CoD twice,
and BO7's keywords ("Call of Duty", "Warzone", "COD") let every CoD story
in, Modern Warfare 4 included.

## Decision
- `catalog.Canonical` resolves any detected key. Entries that are a title
  of another game carry `canonical` (`steam-3606480` → `steam-1938090@bo7`,
  `bnet-wowclassic` → `bnet-wow@classic`); `local-…` keys the catalog knows
  become the catalog key. Other launcher keys stay as saved (no churn).
- Call of Duty uses the existing edition model (WoW): `bo7` and `bo6` are
  editions of the hub, found by exe path (`/cod25/`, `/cod24/`). Editions
  marked `strict` filter every source, Steam News included
  (`sources.InScope`): an item must name the title; a headline naming
  another title and not this one is dropped. Hub-only stories (Warzone,
  "Call of Duty") stay in the hub's briefing.
- Mastery and My Games group by `MasteryKey` (a hub's titles add up under
  the hub; WoW's editions stay separate games).
- Launcher entries that aren't games (playtests, PTR, servers, benchmarks,
  raw Epic IDs) are dropped from detection and the library.
- Migration 002 merges saved keys everywhere (games, favorites, pins,
  sponsorship counts, mastery, unlocks, badges, seen IDs, builds.json).

## Consequences
The founder's CoD mastery becomes one 380; the BO7 builds move to
`steam-1938090@bo7`. The BO6/BO7 catalog entries stay for their exe names,
site pages and profiles (now keyed by the title key). The Warzone mode
toggle that would add hub Warzone stories into a title view is left for
the mode-filter work (not needed for P0.2's acceptance).
