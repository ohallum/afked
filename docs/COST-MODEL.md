# Cost model

Master handoff §06 target: **$0 mandatory AI/API/database fees** and **< $100/month** recurring owner infrastructure at 100k active installs (excluding labor, domain, signing, legal). Estimates, not guarantees; re-check host pricing before release.

## What scales with users
| Item | Who pays | Per install | At 100k | At 1M | Notes |
|---|---|---|---|---|---|
| Game detection, ranking, storage, overlay | User's PC | ~0 | $0 | $0 | Local only |
| News requests (Steam News) | Source (free public API) | ≤ 12 games × ~8 refresh/day worst case ≈ ≤ 100 req/day; typical 2–10 | ≤ 10M req/day worst case, ~1M typical | 10× | Direct from PC; TTL 20 min, cap 300/day/install, backoff, conditional GET. Steam's 100k/day limit is per API key; this endpoint needs no key and each PC is its own client. **Open question:** confirm acceptable aggregate usage with Valve before scale (handoff: "do not evade quotas"). |
| AFKed server / database | — | none | $0 | $0 | None exists |
| Catalog + kill-switch file (future) | Owner | 1 conditional GET/day, ~30 KB | 3 GB/month | 30 GB/month | Static host free tier (GitHub Pages/Releases, Cloudflare Pages) |
| Sponsor file (future) | Owner | same pattern | same | same | Static, signed |
| App downloads | Owner | ~7 MB (+ updates) | 0.7 TB per 100k downloads | 7 TB | GitHub Releases: no stated bandwidth charge; Cloudflare R2: no egress fees. Verify current terms. |
| Website AFKed.ai | Owner | — | static | static | Free static hosting |
| Code signing | Owner | — | ~$200–400/yr (OV) or more (EV) | same | Founder decision |
| Domain | Owner | — | ~$70–100/yr for .ai | same | Founder |

## Monthly estimate at 100k installs
Hosting: $0–$20 (free tiers + optional CDN). Signing/domain amortised: ~$25–40. **Total ≈ $25–60/month**, under the $100 target, provided downloads stay on a no-egress-fee host.

## At 1M installs
Bandwidth for downloads/updates becomes the main cost driver; a no-egress-fee object store keeps it near $0–$50/month. Upstream request volume (≈ 10M/day typical) is the real risk: needs a written understanding with Valve or a permitted shared static snapshot (one fetch, many readers) before reaching that scale.
