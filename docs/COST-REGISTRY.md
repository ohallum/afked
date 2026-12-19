# AFKed cost & dependency registry (Founder Cost Mandate §16)

Every external service and dependency AFKed uses or has evaluated. Keep it current with every release. Prices last checked **2026-12-07**.

Labels: **[measured]** from code/CI, **[published]** provider's price page or docs, **[modeled]** estimate, **[assumption]** unverified.

## Summary
| # | Dependency | Status | Owner cost at 1k / 10k / 100k / 1M / 10M users | Billing exposure | Founder approval |
|---|---|---|---|---|---|
| 1 | Steam News API (keyless) | In use | $0 at every scale [published] | None (no key, no account) | Approved (2026-12-06 public feeds) |
| 2 | Steam CDN images | In use | $0 | None | In use; terms to confirm (SOURCES.md) |
| 3 | Publisher news pages/feeds (Blizzard, Riot, Activision, Jagex, Halo Waypoint, Bungie, Wowhead, HLTV…) | In use | $0 | None | Approved (public feeds); legal review pending |
| 3b | YouTube Data API key (CI only, top videos) | In use once the key is added | $0 at every scale: one daily CI job, independent of user count [Google free quota 10,000 units/day; search 100 calls/day] | None (project has no billing account; going over quota fails safely, it never bills) | Approved 2026-12-14 (founder created the key) |
| 3c | Second YouTube Data API key (`YT_API_KEY_2`, CI only, `videos.yml`) | In use from v0.94.8 | $0 at every scale: the same CI job, used only after the first key's free units run out [Google free quota 10,000 units/day per project] | None (its own Google Cloud project with no billing account; over quota it fails safely and never bills) | Approved 2026-12-18 (founder created the key) |
| 4 | Gaming press RSS (17 general + per-game sites) | In use | $0 | None | Approved (public feeds); legal review pending |
| 5 | YouTube channel RSS + @handle page | In use | $0 | None (keyless) | Approved (official/creator feeds) |
| 6 | Reddit | **Link-out only** since v0.19.0 | $0 | None while `RedditDataAuthorized=false`. Data access would cost $0.24/1,000 calls [published] | Data access **not approved** (mandate §9) |
| 7 | YouTube Data API | Not active (code exists: `cmd/videosnap`) | $0 within 10,000 units/day [published] | None if the key's project has no billing account | Needs a founder credential |
| 8 | GitHub (repo, Actions CI) | In use | $0: public repo, standard runners free [published] | None (no paid plan, no larger runners) | In use |
| 9 | Microsoft Store (company account, distribution, MSIX signing) | Account in verification | $0: company registration free since May 2026 [published]; Store hosts and signs | None | Approved |
| 10 | Cloudflare Pages (proposed static intel packs + site) | **Evaluated only** | $0: free plan, unlimited static requests and bandwidth [published] | None for static files; Functions/Workers must stay off or fail-closed | Needs a founder account |
| 11 | Cloudflare R2 | Evaluated, **not recommended** | $0–~$60/month at 1M [published rates] | Usage-billed, no hard cap: violates §14 | Not to be activated |
| 30 | GitHub Releases (signed automatic updates, v0.52.0) | Built; **off** until the founder adds `UPDATE_SIGNING_KEY` and `UPDATES_PUBLISH` (docs/UPDATES.md) | $0: public repo releases are free, no bandwidth bill [published] | None | Needs founder setup (secret + publishing) |
| 31 | DuckDuckGo icon service (last-resort site icons, v0.50.0) | In use | $0, keyless | None | Reversible; flagged to founder |
| 32 | Cloudflare Workers + D1 for AFK Arcade leaderboards (v0.76.0) | **Proposed, not built or deployed** (docs/proposals/ARCADE-LEADERBOARDS.md) | Free plan: $0 up to ~8k Arcade daily players (hard caps). Paid: $5 at 10k, ≈ $11 at 100k, ≈ $126–411 at 1M daily players per month [modeled from published 2026-12-13] | None until a payment method is added; paid plan has no hard cap (alert at $10 + kill switch) | **Needs founder approval** (spend, account, personal data: install hash + display names) |
| 12 | Azure Artifact Signing | Not active | Price not shown on Microsoft's page (historically ~$10/month) [assumption] | Subscription | Only if distributing outside the Store; founder decision |
| 13 | Domain afked.ai | Owned | Fixed business expense (excluded) | Annual renewal | Founder |
| 14 | Go toolchain / standard library only | In use | $0 (no third-party modules) | None | — |
| 15 | AI inference (cloud or local) | **None** | $0 | None | Mandate §7: never required |
| 16 | Discord public invite lookup (catalog verification + weekly top-servers list, v0.24.0) | CI only: ~150 requests once a week (`discord-communities.yml`), plus ~25 per validation run | $0 at every scale: never from players' PCs | None (no account, no token) | Low volume; Discord terms to confirm before release |
| 17 | Cloudflare Workers + D1, free plan (AFKed Pulse feedback) | **Built, not deployed** | $0 at every scale; free limits are hard caps (100k requests/day, 100k rows written/day, 500 MB per DB) [published 2026-12-10] | None while the account has no payment method; over the limit requests fail and the app retries | Founder chose it 2026-12-10; account + secrets still needed |
| 18 | Resources link check (CI only, `resources.yml`) | In use (weekly) | $0: ~95 HTTPS requests a week on GitHub's free runners | None; players' PCs make no resource requests | Built 2026-12-10 |
| 19 | YouTube Data API for top creators (CI only, `creators.yml`) | **Built, off** | $0 within the free 10,000 units/day: ~9,000 units twice a week [published quota] | None if the key's Google Cloud project has no billing account | Needs a founder key (`YT_API_KEY` secret) |
| 20 | Warcraft Logs API (WoW talent builds, CI only) | Weekly CI job; budget well under 1,000 points per hour | $0 | Founder's free WCL account; client secret in GitHub Actions secrets only | **Email RPGLogs for approval before any sponsorship or ads** (their terms: commercial use needs approval) |
| 21 | Official publisher logos (Blizzard Press Center, Riot press assets) | CI download on change only; static PNGs on GitHub Pages; app fetches index.json daily | $0 | None | Logos unaltered except size; no implied affiliation. Re-check each publisher's terms before ads or sponsorship |
| 23 | Blizzard Game Data API (WoW Retail + WoW Forever talent trees, CI only) | In use: built at each site deploy, weekly at least (~55 calls per build) | $0 (free developer client; limit 36,000 calls/hour) | None; players' PCs never call Blizzard | Terms §2.8: the data may not be used in advertising or promotion. **Re-check before sponsorship near Build Lab.** Blizzard reserves the right to charge in future (§2.2) |
| 22 | Steam store search (game identity for unrecognised games; "Which game is this?") | Per PC: one lookup per unknown game (retried after 30 days if unmatched), plus searches the player types; nothing from our servers | $0 | None | Identity only (app ID, store name); news still comes from Steam News. Kill switch `steamsearch` |
| 19 | OpenDota heroStats (Dota 2 statistics) | Per PC: ≤2 calls/day (TTL 12 h, cached) | $0 (free tier is per caller) | None (no key) | Re-review terms before paid sponsorship |
| 18 | IndexNow (search-engine change pings) | CI only, one POST per site deploy | $0 at every scale | None (own key file, no account) | — |
| 17 | Discord / DuckDuckGo / Reddit links | Link-out only (opened in the player's browser) | $0 | None | — |

## Details

### 1. Steam News API
- **Purpose:** official announcements and patch notes. **Provider:** Valve.
- **Endpoint:** `api.steampowered.com/ISteamNews/GetNewsForApp/v2`, no key.
- **Usage [measured]:** 1 request per game refresh. About 1.5 launches + ~1 background refresh per recently played game per day ≈ 3–4/user/day.
- **Commercial permission:** Steam Web API Terms allow applications to show Steam data to end users for personal use (SOURCES.md).
- **Rate limits:** published per-key limits don't apply to keyless calls. Acceptable aggregate volume is **unconfirmed** [assumption], ~4M/day at 1M users [modeled].
- **Failure behaviour:** polite layer (Retry-After, circuit breaker), stale cache, rest of AFKed unaffected.
- **Alternatives:** shared static packs (§B below), publisher pages.
- **Spending protection:** none needed.

### 3–5. Publisher pages, press RSS, YouTube RSS
- **Usage [measured]:** ~20 requests per game refresh in total (§COST-MODEL), conditional GET.
- **Sharing:** press feeds are shared across games for 15 min, or longer if Cache-Control says so.
- **Commercial permission:** headline + ≤260-char excerpt + attribution + link only. Per-source terms are pending legal review (SOURCES.md).
- **Scale risk:** third-party load, not dollars. ~100 requests/user/day ≈ 100M/day at 1M users [modeled]. Shared packs remove this.
- **Failure behaviour:** per-site circuit breaker (15 min → 6 h), Retry-After honoured, cached items kept, unaffected sites carry on.
- **Known blocks today [measured]:** Dot Esports 403 (disabled), Epic 403, Minecraft.net (HTML to bots), Facepunch RSS empty.

### 6. Reddit
- **Since v0.19.0:** no Reddit requests, content, scores, comments or summaries. Cached Reddit items are filtered out.
- **What remains:** game-specific links generated on the PC (subreddits: hot, top today, top week; searches for meta and builds, settings, farming, tips, bugs, memes; site-wide search). They open in the browser.
- **Code:** `briefing.RedditLinks`, `sources.RedditDataAuthorized=false` (the adapter is kept, switched off).
- **Cost if data access is ever approved:** $0.24 per 1,000 calls [published], with reports of a ~$12k/month commercial minimum [published, conflicting]. With per-PC access that is ~$1k / $10k / $100k / $1M+ at 10k / 100k / 1M / 10M users [modeled]. A shared licensed snapshot would be flat, ~$400/month PAYG [modeled].

### 7. YouTube Data API
- **Allowance:** 10,000 units/day free; search.list has its own 100/day bucket; more needs a compliance audit [published].
- **Planned use:** one shared daily job, not per user.
- **Spending protection:** use a Google Cloud project **without a billing account**. Quota exhaustion then fails closed, and AFKed falls back to RSS and search links.

### 8. GitHub
- Standard GitHub-hosted runners are free for public repositories [published]. The repo is public [measured].
- GitHub Pages has a soft limit of 100 GB/month [published]: fine for the website, too small for intel packs at scale.

### 10. Cloudflare Pages (evaluated for "fetch once, serve many")
- **Free plan [published]:**
  - unlimited static requests and bandwidth;
  - 500 builds/month;
  - 25 MiB max file size;
  - Functions share the Workers free quota of 100k requests/day, and can fail closed at the limit.
- **Usage-billed parts must stay off** (no Functions), so the free plan cannot generate a bill.
- Approval needed for the account.

## B. Shared static intel packs: evaluation (not deployed)
**Design:**
1. A scheduled GitHub Actions job (public repo: free minutes) fetches permitted sources once per interval.
2. It normalises, de-duplicates and gates relevance.
3. It writes one gzipped JSON per game (~10–40 KB) plus a manifest.
4. It deploys to Cloudflare Pages: static only, unlimited free bandwidth.

**On the PC:** AFKed downloads only its games' packs with conditional GET, then ranks and personalises locally. Direct fetching stays as the fallback.

**Load [modeled]:**

| Users | Pack downloads/day (4 per user) | Third-party requests/day |
|---|---|---|
| 1k | 4k | ~2k–3k (once per source) |
| 1M | 4M | ~2k–3k |
| 10M | 40M | ~2k–3k |

Owner cost on the free plan: **$0 at every scale** [published limits]. Third-party load grows with the number of sources, not users.

**Limits to validate before deployment:**
- 500 builds/month allows a deploy every ~90 min. Direct uploads vs Git builds need checking.
- Per-site file count.
- GitHub's acceptable-use terms for scheduled jobs doing fetching/packaging, and the 60-day inactivity pause on scheduled workflows [assumption, to verify].

**Licensing blocker:** serving headlines and excerpts from our own host is **redistribution**. Only sources whose terms allow it can go in a pack. Start with Steam News (Steam Web API terms), official publisher feeds with attribution (to confirm per publisher) and YouTube official channel metadata (titles, links, thumbnail URLs). Press sites need permission or stay direct-from-PC.

**Founder approvals needed:**
- a Cloudflare account (no billing details);
- legal confirmation of redistribution per source;
- the start of the pack job.

## v0.71.0: the static edge is built, not published (ADR 0029)
- `cmd/afkedge` + `.github/workflows/edge.yml` (every 2 h; ≤ 372 deploys/month of Cloudflare Pages' free 500). $0: GitHub Actions on a public repo; the Pages free plan never bills.
- Official items only (Steam News, publishers' own feeds); press stays direct-from-PC.
- **Publishing is off** until the founder sets the repository variable `EDGE_PUBLISH=yes` after confirming redistribution terms. The app's switch (Settings › Advanced, beta) is off by default and falls back to direct sources.
- Cloudflare account and Pages-only token: done by the founder (2026-12-12). DNS for api.afked.ai: not yet.

## Release checklist (every release)
1. Update the table above if anything changed.
2. Write `docs/releases/vX.Y.Z-cost.md` from the template.
3. Note any new request per user per day in the COST-MODEL.
