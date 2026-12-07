# ADR 0013: Overview opens on every launch; game tabs under the banner

Date: 2026-12-07 · Status: Accepted. Founder correction to ADR 0012. References: `docs/spec/approved-dashboard-tabs-reference.png` and `docs/spec/approved-loading-animation.html`.

## Audit
- The launch view (curated top + "Everything else") was already the most complete game view. It became **Overview** instead of being rebuilt.
- The section pages of the old full view are reused as the other tabs.
- The single-column "compact" view is no longer reachable. Its code is kept until the next cleanup.

## Decisions
- **Overview opens on every launch** (`Build`: tab 0 → Overview). Nothing has to be clicked.
- **Persistent game header.** The banner is followed by a horizontal tab bar (`gameHeader`) that stays in place while content scrolls, on every tab.
- **Contextual tabs** (`gameTabs`):
  - The usual order is Overview, Meta, Loadouts, Reddit, Videos, Guides, Events, Rewards, Patches, More.
  - RPGs and MMOs put Guides second.
  - Sandbox games lead with Updates and Discoveries, and use Builds instead of Meta.
  - Empty tabs are hidden, except the founder's always-on Meta, Guides, Videos and Patches.
  - Loadouts appears only when builds were actually extracted from sources.
  - Events and Rewards split the Rewards section: events (by category or title) versus things to claim.
  - More stacks Discoveries, Coming Soon, Health, Dev and Culture.
- **No duplicates in Overview.** Its lower half leaves out the stories already in the curated top (`UIState.Exclude`).
- **The sidebar is global only:** Home (this game's Overview), My Games, Discover games (the existing Game Discovery as a page) and Settings.
- **The loading animation matches the approved HTML:**
  - Elements: a conic comet ring (1.8 s per turn), an inner counter-ring (2.8 s), 15 particles (5 s) and an 86 px pulsing wordmark.
  - Phrases change every 2.4 s with a fade-and-rise reveal.
  - On completion: the rings accelerate, then collapse (scale 0.05, rotate 140°, fade). A lock swell and ripple follow, then Update Complete with a gradient bar (#6944CC→#C4B5FD), a shine and 100%.
  - The completion sequence starts at readiness (no fixed wait) and lasts 2.0 s.
- **Footer:** Update Complete with a bar and 100%, plus a compact Time to Play button. It is the same on every tab.

## Consequences
- The per-game "Show this when I launch" footer checkbox is gone, as the footer spec asks. Muting a game remains possible through the Settings menu ("Show briefings for all games again" resets).
