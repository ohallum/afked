# ADR 0017: Meta Intelligence V2, shared model for Overview and Meta

- **Status:** accepted, 2026-12-07 (v0.25.0)
- **Spec:** `docs/spec/meta-intelligence-v2.html`

## Context
The handoff asks for a change-first Overview and an actionable Meta tab, both served by one intelligence engine. It also forbids invented tiers, mixing evidence types, and unpermitted sources. AFKed already extracted builds (`sources.ExtractLoadout`), quantified patch changes (`intel.Quantify`/`Summarize`) and showed a latest-patch card.

## Decision
- **One model, `briefing.MetaFor(b)`,** derived from the briefing:
  - **Picks:** published builds, plus permitted statistics. Each pick carries its evidence type: official, expert, community or statistical (labels: Official / Expert pick / Community favorite / By the numbers).
  - **Movers:** official patch buffs and nerfs, labelled "not performance rankings".
  - **Validation context:** the patch, and when it was checked.
  - A buff is never turned into a "pick". With no builds and no statistics there are no picks.
- **Overview:**
  - A new official patch leads (v0.24.1).
  - "Top picks right now" (up to 3) deep-links to that exact build in the Meta tab (`ActBuild`, `UIState.BuildOpen`).
  - The old Featured Loadout module hides when picks show, so nothing is duplicated.
- **Meta tab:**
  - A validation line.
  - Expandable build cards: the essentials first; expanded, the complete slot configuration, Copy build (Win32 clipboard) and the source.
  - Patch movers.
  - "By the numbers": a statistics table with source, bracket, window, sample and fetch time.
- **Statistics:** OpenDota for Dota 2 (free, no key). Cache-first: the launch never waits; refresh in the background every 12 h; kill switch.
- **Analytics:** local aggregate counters only (Meta opens, build expands, copies, deep links). Remote aggregate analytics wait for the founder's decision.

## Consequences
- Every game gets movers whenever its patch notes have numbers. Picks appear only where a permitted source publishes builds or statistics. Today that's Dota 2 (statistics) and any game whose feeds publish complete loadouts.
- Proprietary meta sites (u.gg, mobalytics, maxroll…) stay link-out. Data APIs that need keys (Riot, Blizzard, Bungie, Warcraft Logs, tracker.gg) are founder decisions (`docs/SOURCE-VALIDATION.md`).
- Visual assets: the rights-aware asset records and Riot Data Dragon icons come next. Dota portraits wait for a rights review. No generated stand-ins.
