# Product Evolution v1: assessment, backlog and acceptance tests

Spec: `docs/spec/product-evolution-v1.md` (founder handoff, 2026-12-07). This is the living plan; items move to `docs/PROGRESS.md` when shipped. Status key: ✅ exists · 🟡 partial · ❌ missing · 🔐 needs founder.

## 1. Architecture (as built, v0.27)
- **Local-first Go app:** Win32/GDI+ overlay, tray, launcher and process detection (`internal/detect`), embedded catalog with editions and kill switches (`internal/catalog`).
- **Sources:** permitted adapters only (`internal/sources`: Steam News, RSS/Atom, YouTube channel feeds, official pages, OpenDota, Data Dragon, `DataFile` from afked.ai). A guard enforces TTL, backoff and daily caps; conditional requests are used.
- **Intelligence:** `internal/intel` extracts facts and clusters stories across sources (merged members, confidence, disputes). `internal/briefing` handles ranking, never-recycle, freshness states, Edge, Meta V2 model, digests (in-app reader) and footer status.
- **Shared vs personal (§32):** shared artifacts are built in CI and published as static files on GitHub Pages (Discord lists, WoW class builds, screenshots); $0. Personal state is local JSON (`internal/store`): seen items, interests, metrics.
- **Rendering:** a platform-neutral layout (`internal/layout`) shared by the app, the SVG preview, CI captures and the marketing site images.

## 2. Feature inventory vs handoff
| Handoff concept | Status | Where / gap |
|---|---|---|
| While You Were AFK (§9C) | ✅ v0.26 leads the Overview | the reading-time estimate (§9A) is missing |
| The AFKed Edge (§9B) | ✅ | hidden when nothing qualifies ✅ |
| Meta Snapshot / Top picks (§9D, §11) | ✅ v0.25 | builds, creator picks, OpenDota stats, WoW class builds |
| Meta Movement (§12) | 🟡 | official buffs/nerfs only. Statistical rising/falling needs a snapshot history (next) |
| Patch impact report (§13) | ✅ | Latest Patch card, TL;DR, counts, reader breakdown; player-specific priority 🟡 |
| Opportunity Radar (§14) | ✅ | expiry handling ✅. Twitch drops ❌ (no permitted source yet) |
| Don't Waste Your Time (§15) | ✅ | confirmed vs reported labels ✅ |
| Game Health (§26) | 🟡 | from official posts; no status-page adapters yet |
| Worth Watching (§24) | ✅ | ranks relevance, freshness and views; creator diversity 🟡 |
| Community Discovery (§25) | ✅ v0.24 | CI-verified Discord top 10; Reddit link-out |
| Dedup / clustering (§8) | ✅ | URL canonicalization, near-duplicates, clustering, never-recycle, cross-section dedupe. Material-change detection 🟡 |
| Intelligence object (§6) | 🟡 | `briefing.Story` covers most fields; urgency, actionability and expiry are spread across helpers |
| Scoring (§7) | 🟡 | `Score` combines impact, relevance, freshness and credibility; weights aren't in one transparent table yet |
| Briefing format what/why/do (§10) | 🟡 | reader has key points and "What to do" (founder removed "Why it matters" labels, 2026-12-07; keep it implicit) |
| Profiles per genre (§16) | ✅ | `layout/profile.go` + catalog tags; editions are distinct (WoW Forever ≠ Retail) ✅ |
| Older games / evergreen (§17) | 🟡 | "Most recent available" honesty ✅; rotation of evergreen discoveries ❌ |
| Personalization (§18–19) | 🟡 | local interest learning and reset ✅; explicit game prefs (class/spec/role) ❌ |
| Adaptive depth (§20) | ❌ | Quick / Daily / Deep |
| Repeat-launch behaviour (§21) | ❌ | **every launch shows the full briefing** (Phase 1 #1) |
| Performance (§22) | 🟡 | cached first paint plus background refresh ✅; **no real-PC benchmark numbers yet** (testkit) |
| Time to Play (§23) | ✅ | Orbital Collapse, reduced motion, Esc |
| Feedback (§35) | ❌ | Useful / Not relevant / Already knew / Outdated / Wrong game |
| Founder analytics (§33–34) | 🔐 | local counters only; remote aggregate check-in awaits the founder's yes and a Cloudflare account |
| Sponsorship (§36) | ✅ slot exists | provider nil; Warcraft Logs / OpenDota / Raider.IO commercial approvals first |
| SEO / growth (§37) | ✅ | 75 game pages, sitemap, IndexNow; shareable intelligence ❌ |

## 3. Source coverage
Live: Steam News (every Steam game), about 40 RSS publishers, official pages, YouTube channel feeds (creators per game), Discord invite lookup (CI), OpenDota, Riot Data Dragon, Warcraft Logs (CI; Forever via recent logs, because the API has no Forever rankings). Link-out only: Reddit. Blocked on the founder: Blizzard, Riot API, Bungie. Not permitted: proprietary meta sites (see `docs/SOURCE-VALIDATION.md`).

## 4. Performance baseline
Measured in CI and preview only. Layout of a full briefing takes milliseconds; images are cached. **No real-Windows numbers are recorded**: cold start, cached first paint and idle CPU/RAM need testkit runs on a low-end, a mid-range and a high-end PC (`docs/TESTING.md`). Nothing will be claimed until then.

## 5. Privacy and cost
No account, no telemetry. Everything personal stays in `%APPDATA%\AFKed`. Marginal cost per player is $0: each PC fetches public feeds with TTLs, and shared artifacts are static files on GitHub Pages. Risks: some APIs require commercial approval before sponsorship (COST-REGISTRY #19, #20). Remote analytics is a founder decision.

## 6. Prioritized backlog (Phase 1 first; smallest meaningful step each)
1. **Smart relaunch (§21):** don't re-open the full briefing when the same game was briefed recently and nothing is new. Setting: "On relaunch: only when something's new (default) / always". ← in progress
2. **Usefulness feedback (§35):** one-tap Useful / Not relevant / Already knew / Outdated / Wrong game on cards, feeding local ranking.
3. **Reading-time estimate and counts in the game header (§9A).**
4. **Transparent scoring table (§7):** one `Score` breakdown (impact, relevance, novelty, urgency, credibility, actionability, freshness), visible in debug and the testkit.
5. **Material-change detection (§8):** a seen story that changes shows "Updated: what changed".
6. **Analytics (§33):** 🔐 founder yes for an anonymous daily check-in; the local metrics already distinguish opens from engagement.
7. **Phase 2:** adaptive depth; Meta Movement from snapshot history; evergreen rotation; explicit class/spec/role preferences (also orders class builds).
8. **Phase 3:** status-page adapters for Game Health; performance intelligence; session recommendations; shareable cards.

## 7. Acceptance tests (mapped to §40)
| # | Test | How |
|---|---|---|
| A1 | No repeated story | `intel` cluster tests + capture review per release |
| A2 | Editions distinct | catalog edition tests, `ClassBuildsFor` exact-edition test |
| A3 | One-week return gets a catch-up | briefing tests with `AwayFrom` 7 days |
| A4 | Relaunch isn't intrusive | app test: relaunch within the window and nothing new → no overlay (this release) |
| A5 | Older game: labelled evergreen | "Most recent available" tests; rotation test (Phase 2) |
| A6 | Meta evidence and freshness | Meta V2 tests (evidence label, sample, date) |
| A7 | Expired opportunities removed | events expiry tests |
| A8 | Cached data when a source fails | refresh-failure path test |
| A9 | No performance regression | testkit real-PC numbers (pending) |
| A10 | $0 new recurring cost | release cost report + COST-REGISTRY |
