# AFKed Resources: universal gaming toolkit

Founder handoff "AFKed Resources Engine" (2026-12-10). Built in phases 1–3 of its §08: schema and seed validation; UI and local persistence; game matching. Phases 4–5 (contextual briefing links, bounded discovery) are planned below.

## What it is
Drawer › **Resources**, immediately above Settings. "Your gaming toolkit / Everything worth bookmarking for <game>". Search, intent chips, category chips (all combine). **My Toolkit** (starred, saved on this PC), **Essentials** (up to 8, not a forced minimum), then everything by category. Compact rows: letter icon (no favicon calls), name, edition note ("Retail only", "Retail & Classic"), price label only when verified, one purpose line, star, open. Links open in the default browser only on click. Empty state is honest. "Suggest a resource" opens the existing feedback page.

## Architecture (`internal/resources`)
- `registry.json` (bundled, versioned): resources with stable IDs, separate from game mappings. A mapping lists exact keys. `game@edition` matches only that edition; `shared: true` covers every edition of a base game. An unknown edition gets shared resources only.
- **Universal layer** for every catalog game, from data AFKed already verified, never guessed URLs:
  - official news page (catalog);
  - Steam Community hub and Steam Guides;
  - PCGamingWiki and SteamDB by Steam app ID;
  - the catalog's subreddits;
  - CI-verified Discord servers.
- Safety: HTTPS only, public hosts only (no localhost, IPs, `.local`), no credentials in URLs, no executables or archives, duplicate URLs merged.
- Ranking (§05): exact compatibility 35, usefulness 25, credibility 20, maintenance 10, local preference 10.
- Validation: `cmd/resourcecheck` runs in CI weekly (`resources.yml`), never on players' PCs.
  - Its checks: HTTPS, at most 3 redirects that stay HTTPS, connections to private addresses refused after DNS, bounded 256 KB read.
  - It writes `status.json`. One failure keeps last-known-good; two in a row mark a link unavailable.
- Local persistence: `GameState.ResFav`, `GameState.ResOpened` (per game; never sent).

## Coverage (measured 2026-12-10)
- 147 of 147 catalog games get a toolkit; 0 are empty (`TestEveryGameHasAToolkit`).
- 31 games have curated tools: 95 resources mapped to 33 game/edition keys. The rest get the universal layer.
- Link check: 95 of 95 curated URLs passed (CI run 48650900329).
- Editions: WoW Retail, Classic and WoW Forever are kept apart; Path of Exile 1 and 2 are separate; CS2 is separate (`TestEditionsAreSeparate`).

## Not done yet / unresolved
- The handoff's `resource_candidates.json` (93 candidates) was not in the upload (the .docx had no attachment). It will be validated and merged when provided.
- Contextual briefing links (gear change → Raidbots, and similar) are planned for phase 4.
- Bounded candidate discovery from existing adapters is planned for phase 5. New third-party domains need founder approval before Essentials.
- Comprehension testing and 125%/150% scaling screenshots on a real PC.

## Cost (§17)
$0. Players' PCs make no resource requests: the registry is bundled and links open only on click. The weekly CI link check is about 95 requests on GitHub's free runners. No paid APIs.

## Rollback
Remove the drawer item (`navItems`) and the page is gone. The registry and status files are data only.
