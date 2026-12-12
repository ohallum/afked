# ADR-0023: Build Lab, and WoW Retail talent data from Blizzard's API

Date: 2026-12-12 · Status: accepted

## Context
The Build Lab handoff asks for a sidebar tab where players make, save, compare and share builds for every game, starting with a WoW talent calculator. The handoff also rules out fabricated data. AFKed is local-first and has no paid services.

## Decision
- **One package, data-agnostic tools** (`internal/buildlab`):
  - A `Build` is a game, a tool, a mode, a name and a `Config` of string fields.
  - The library is a local `builds.json`. It keeps the last 5 versions of each build and supports favorite, duplicate, delete and compare.
  - Sharing uses four formats, all built from the same payload, so a build round-trips through any of them:
    - a code (`AFK1-` followed by deflate + base64url);
    - a link (`afked.ai/build/#code`);
    - an `.afkedbuild` file;
    - a PNG card.
  - Imports are bounded (length, fields, characters) and always previewed before they're saved.
- **Tools:**
  - Loadout Builder, TTK calculator, OSRS XP planner, production ratios, crop profit, Valorant comp planner, and a Build Sheet for any game.
  - These use only the player's own inputs, public formulas or public rosters. No invented stats.
- **WoW Retail talents use Blizzard's official Game Data API**, under the founder's free developer client:
  - Only CI calls Blizzard: `cmd/wowtalents`, run by `pages.yml` at every deploy and at least weekly.
  - Players' PCs read one static file, `afked.ai/data/wow-talents.json`.
  - The file is never committed, because Blizzard's terms cap stored data at 30 days. The app refuses a copy older than 30 days and deletes it.
  - Rules engine (`buildlab/retail.go`):
    - class, spec and hero trees;
    - a node unlocks when any one of its prerequisites is maxed;
    - choice nodes (swapping sides costs nothing);
    - row gates, where `restricted_row` is the last row before the gate;
    - removals that would orphan or un-gate other points are refused;
    - hero entry nodes are granted;
    - hero nodes are removed from the API's spec lists.
  - Point budgets (34/34/13) don't come from the API. They are The War Within's totals plus the additions Blizzard announced for Midnight, with the source in code.
- **Classic-era and Forever** keep the text-only Talent Calculator (save, compare and share talent strings) until a permitted data source exists.
- **XP:** building, customizing, importing and sharing builds earn XP through the existing AFKed XP rules.

## Consequences
- $0 cost.
- Blizzard's §2.8 bars using the data in advertising or promotion. So there are no talent screenshots on the marketing site and no sponsor placement on Build Lab screens. **This needs founder review before any sponsorship near Build Lab.**
- §2.13 requires a visible Blizzard credit without implied endorsement. The credit appears on every talent screen.
- The calculator uses no Blizzard art. Node faces show the talent's initials, with the full name and description in the tooltip.
- 41 of 2,895 nodes come back from the API with no talent text. These are other specs' starter nodes, and they are hidden.
- Risk: the data file is publicly reachable on afked.ai. It is meant for the app, and the site doesn't render it.
