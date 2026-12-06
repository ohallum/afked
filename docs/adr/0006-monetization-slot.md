# ADR-0006: Reserved sponsored slot (monetization-ready, off by default)

Status: Accepted (2026-12-06)

## Context
The founder wants room for ads. The AFKed brand doc (§13) allows clearly labelled sponsored game discovery, publisher partnerships and affiliate links, built modularly, never intrusive, never at the expense of usefulness.

## Decision
- One **Sponsored** card at most per briefing, at position 3 (`briefing.SponsorSlot = 2`, zero-based), after the must-know stories, never first.
- Never shown in the compact "All caught up" state, so a briefing never exists just to show an ad.
- Always labelled: "SPONSORED" badge, "Sponsored · {advertiser}", "Learn more →". Never shows the OFFICIAL chip.
- Frequency cap: the same sponsored card at most once per 24 hours per install.
- Ad clicks never feed personalisation; impressions and clicks are counted locally (`sponsoredShown`, `sponsoredClicks`).
- Player opt-out: `showSponsored` in settings.
- Delivery is pluggable through `app.SponsorProvider`, which is nil today, so no ads ship. The intended zero-cost provider is a signed static sponsor file on the same static host as catalog updates, with targeting done on the PC by game name. No ad network SDK, no tracking, no per-user ad requests.

## Consequences
+ Monetization can be switched on with a sponsor file and no app redesign.
+ Privacy stays intact; infrastructure cost stays flat.
− Reporting is limited to what installs could report through future opt-in, aggregated telemetry. Founder decision when we get there.
