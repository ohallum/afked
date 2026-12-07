# Cost model and scale audit (v0.17.0, 2026-12-07)

Target (master handoff §06, Phase 2 §27): free for gamers, no mandatory paid AI, API or database, and owner infrastructure that does not grow in proportion to users. These are estimates from the code as it is today and from published prices checked on 2026-12-07. Re-check prices before release.

## 1. What AFKed does per user today (measured from the code)
Everything runs on the gamer's PC: detection, ranking, storage, the overlay and the intelligence engine. There is no AFKed server or database and no AI calls.

**One game refresh is about 20 HTTP requests from the gamer's PC** (popular game, typical catalog entry):

| Source family | Requests per refresh | Notes |
|---|---|---|
| Reddit | ~5 | 1–2 subreddit listings + top-3 comment threads (TL;DR) |
| YouTube | ~3.5 | creator + official channel RSS (no API key) |
| Publisher / official pages | ~2 | page + up to 2 article reads for patch notes |
| Steam News | 1 | keyless public endpoint |
| Game sites + general press | ~8 | 17 press feeds shared across games for 15 min, conditional GET |

**Refreshes per active user per day:** about 6.
- 1.5 game launches (every launch refreshes unless the cache is under 3 minutes old).
- About 4.5 background refreshes: up to 12 recently played Steam games every ~3.3 h while the PC is on, skipped when the cache is under 20 minutes old. Assumes 5 h/day of PC use and 3 recently played games.

**Per active user:**
- **≈ 120 requests/day**, of which **≈ 30 are Reddit** (≈ 1,000/month) and ≈ 21 YouTube.
- The gamer's own bandwidth is roughly 5–15 MB/day.

## 2. Published prices relied on
| Item | Price | Source |
|---|---|---|
| Microsoft Store company account | Free (the $99 fee was removed May 7, 2026) | Windows Developer Blog |
| Cloudflare R2 | Egress free; storage $0.015/GB-month; reads $0.36 per million after 10M/month free | Cloudflare R2 pricing |
| GitHub Pages | Soft limit of 100 GB/month | GitHub docs |
| YouTube Data API | 10,000 units/day free per project; search.list has its own 100/day bucket; more needs a compliance audit | Google developer docs |
| Reddit Data API (commercial) | $0.24 per 1,000 calls; reports differ on whether a ~$12,000/month minimum bundle applies; app review required | TechTarget, Reddit-API pricing guides |
| Azure Artifact Signing | Basic 5,000 signatures/month; the price wasn't rendered on Microsoft's page (historically about $10/month): confirm in the Azure portal | Microsoft Azure pricing page |

## 3. The audit: owner cost per month
"Users" means active installs.

### A. Today's architecture as-is (every PC fetches every source directly)
| | 10k users | 100k users | 1M+ users |
|---|---|---|---|
| Distribution (Microsoft Store hosts and signs, or R2 with free egress) | $0 | $0 | $0–5 |
| Catalog / kill-switch / sponsor file (1 GET/install/day) | $0 | $0 | ~$7 (R2 reads) |
| Domain + signing + CI (fixed) | ~$25–55 | ~$25–55 | ~$25–55 |
| **Dollar total** | **~$25–55** | **~$25–55** | **~$30–70** |
| Reddit, if billed per call under a commercial agreement (~1,000 calls/user/month) | ~$2,400 | ~$24,000 | ~$240,000 |
| Requests hitting third-party sites per day | ~1.2M | ~12M | ~120M |

The dollar line looks near-zero, but this architecture does not survive scale:
1. **Reddit:** commercial use requires an agreement. Billed per call from every PC, it grows linearly with users.
2. **Source blocking:** sites already block automated readers (Dot Esports and Epic return 403; Reddit returns 429 from data centres). At 100k+ users, ~12M+ requests/day spread over the same ~100 hosts will draw rate limits or blocks. YouTube RSS alone would see ~2M/day at 100k and ~21M/day at 1M.
3. **Steam:** ~6 requests/user/day is ~6M/day at 1M users, against a keyless endpoint whose acceptable aggregate use Valve hasn't confirmed (open since v0.1).

### B. Recommended: fetch once, serve many (shared static intelligence snapshots)
- A tiny scheduled worker fetches each source once per interval: ~2,000 feeds every 20–30 min ≈ 100–150k fetches/day.
- It publishes per-game JSON bundles (headline + ≤260-char excerpt + link + metadata) to object storage behind a CDN.
- PCs download only their games' bundles (about 6/day, mostly "not modified").
- Ranking, personalization and everything else stay local.

| | 10k users | 100k users | 1M+ users |
|---|---|---|---|
| Worker (Cloudflare Workers paid plan or a small VPS) | ~$5–10 | ~$5–10 | ~$5–25 |
| Bundle storage (≈200 MB) | $0 (free tier) | $0 | $0 |
| Bundle reads (~180 per user/month; CDN-cached) | $0 | ~$3 | ~$60 or less with CDN caching |
| Reddit via one licensed account (~300 subreddits × 4 calls × every 30 min ≈ 1.7M calls/month, independent of users) | ~$415 PAYG, or $12,000 if the minimum bundle applies | same | same |
| YouTube Data API for trending/top videos (one shared job) | $0 (free quota, ≤100 searches/day; more after audit) | $0 | $0 |
| Distribution, catalog file, domain, signing, CI | ~$25–55 | ~$25–55 | ~$30–70 |
| **Total without Reddit** | **~$30–65** | **~$35–70** | **~$100–180** |
| **Total with Reddit (PAYG)** | **~$450** | **~$450** | **~$520–600** |

Costs are now close to flat from 10k to 1M+ users. Requests to each source drop from millions per day to one fetch per interval, which is also what most publishers will accept.

### C. Without Reddit data
Reddit can stay a link-out instead of data: "Trending on r/CallOfDuty →" opens Reddit. That costs $0, and the community column becomes thinner. Totals are the section B figures without the Reddit row.

## 4. What this needs from the founder (none of it is done yet)
1. **Architecture approval:** a shared snapshot worker is a recurring cost (~$5–25/month) and the first AFKed-hosted service. It is the main change in this audit (ADR to follow on approval).
2. **Licensing:** serving headlines and excerpts from our own storage is redistribution, which is different from each PC reading a public feed. Each source in the snapshot needs terms that allow it (SOURCES.md), and Reddit needs its commercial agreement either way.
3. **Reddit decision:** a licensed snapshot (~$415/month PAYG, or ~$12k/month if the minimum applies), link-out only ($0), or community sources other than Reddit.
4. Accounts: Cloudflare (or similar), Azure Artifact Signing if distributing outside the Store, and a YouTube API key.

## 5. Engineering that lowers cost and load now (no spending, reversible)
**Done in v0.18.0:**
- Background preparation covers the 4 games you play most (by frequency and recency), not up to 12.
- Reddit comment threads (TL;DR) are fetched only when you're looking, never in background refreshes.

**Measured from the code:**
- Reddit calls drop from ~30 to ~14 per user per day (−55%, ~420/month).
- Total requests drop from ~120 to ~104 per user per day (−13%).
- Reddit-per-call exposure in section A becomes ~$1,000 / ~$10,000 / ~$100,000 per month at 10k / 100k / 1M users: still linear in users.

**Not done:** fetching general press feeds only for games each site covers would bring the total to ~45/day. It needs per-site coverage data in the catalog, since keyword filtering is what finds stories today. Section B (shared snapshots) remains the only option that keeps costs flat.

## 6. Costs that are not infrastructure
- Legal review of sources and the privacy policy.
- Trademark.
- Support email.
- Labor.

These are outside this model.
