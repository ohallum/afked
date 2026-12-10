# AFKed.ai SEO and organic growth: roadmap and implementation tracker

Permanent strategy (founder, 2026-12-07). It supersedes earlier SEO directives and keeps every existing improvement. This file is a working tracker, not a strategy essay: each line is shipped, in progress, or queued. It is mirrored to the master project as `claude/SEO-TRACKER.md`.

**Rules**
- Execute, test, verify, iterate. Every site deploy passes `internal/sitecheck` (SEO regression tests) before `pages.yml` publishes it.
- Reuse what exists: the canvas source → `cmd/siteexport` → `site/public` → `gh-pages`. Pages are generated from repo data (catalog, verified Discord lists, FAQ), so the site grows with the app automatically.
- Claim only what the app really does. Copy nothing from sources (text rule). No Reddit content. No invented numbers.
- $0: no paid SEO tools or APIs without founder approval. Free protocols only (sitemaps, IndexNow).
- The public site stays separate from private beta functionality (no beta links, builds or tester pages are indexed).

## How it works
| Piece | Where |
|---|---|
| Metadata (title, description, canonical, Open Graph, Twitter, JSON-LD) | `internal/siteexport/seo.go` (`Meta.head`) |
| Game pages + hub (`/games/`, one page per catalog game) | `internal/siteexport/games.go` |
| Share image, icons, WebP copies | `scripts/site-graphics.py` (WebP in CI via `marketing-images.sh`) |
| Sitemap (with lastmod from verification dates), robots, 404, manifest | `siteexport.Build` |
| Search-console tokens, IndexNow key | `site/marketing/seo.json` |
| Regression tests | `internal/sitecheck/seo_test.go` (runs in `ci.yml` and gates `pages.yml`) |
| Auto-refresh | `discord-communities.yml` (weekly) and `marketing-images.yml` (each release) regenerate the site; `pages.yml` republishes after them and pings IndexNow |

## Tracker
| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Unique titles (10–70 chars) and descriptions (50–165), one H1, `lang` on every page | ✅ shipped 2026-12-07 | `TestSEOMetadata` |
| 2 | Canonical URLs on HTTPS apex; `noindex` only on 404 | ✅ | `TestSEOMetadata` |
| 3 | Open Graph + `summary_large_image` share image (1200×630) | ✅ | `/img/og-afked.png` |
| 4 | JSON-LD: Organization, WebSite, SoftwareApplication (offer = PreOrder until a signed build ships), FAQPage mirroring the page FAQ, BreadcrumbList, ItemList | ✅ | `TestSEOStructuredData` |
| 5 | Sitemap of every indexable page, lastmod on game pages; robots.txt with the sitemap | ✅ | `TestSEOSitemapAndRobots` |
| 6 | Images: WebP (2.7 MB → 0.7 MB), width/height, lazy loading, hero `fetchpriority=high` | ✅ | `TestSEOImages` |
| 7 | Favicon SVG, apple-touch icon, web manifest, 404 page | ✅ | `site/public` |
| 8 | Game pages for all 75 catalog games: real source list, CI-verified top Discord servers, related games; targets "<game> patch notes / update / discord server" | ✅ | `TestSEOGamePagesCoverCatalog` |
| 21 | FAQ covers stores, wrong-game fix and local learning (mirrored in FAQPage JSON-LD) | ✅ 2026-12-08 | `TestSEOStructuredData` |
| 9 | Internal links: footer "Games" on every page, home → hub, hub → every game, related games | ✅ | tests |
| 10 | IndexNow ping after every deploy (Bing, Yandex, Seznam…) | ✅ wired; first run verifies | `pages.yml` log |
| 11 | HTTPS enforced | ✅ founder ticked Enforce HTTPS, 2026-12-07 | GitHub Pages settings |
| 12 | Google Search Console + Bing Webmaster verification, sitemap submitted | ⏳ **founder**: needs your Google/Microsoft sign-in. Paste the meta tokens into `site/marketing/seo.json`, or add the DNS TXT records | — |
| 13 | Per-game share images (game name on the card) | ✅ 2026-12-08: one 1200×630 card per catalog game, drawn once by `site-graphics.py` from `img/og/games.json`, used as the game page `og:image` | `TestSEOGameShareCards` |
| 14 | Edition pages (WoW Forever / Classic) as their own URLs | queued: Classic already has its own page; Forever's only distinct content is Warcraft Logs class builds, which wait for Warcraft Logs' commercial-use approval (cost registry #20) | — |
| 15 | "Latest <game> update" freshness block from AFKed's own condensed facts (not source text), refreshed in CI | ✅ 2026-12-08: weekly `site-latest.yml` runs AFKed's pipeline for every game; official patch ≤60 days old, ≤3 facts ≤200 chars, dated, credited, linked | `TestLatestUpdateBlock` |
| 16 | Core Web Vitals check in CI (Lighthouse CI, free) with budgets | ✅ 2026-12-08: `lighthouse.yml` audits home, hub, a game page and download on every site change; SEO < 95 fails, performance/a11y/best-practices warn | run artifacts |
| 17 | Self-host fonts (removes third-party render-blocking request) | ✅ 2026-12-08: Inter, Space Grotesk, JetBrains Mono variable woff2 (SIL OFL, Fontsource) in `/fonts`, inline `@font-face`, body font preloaded | `TestSEOSelfHostedFonts` |
| 18 | Download page → real signed download, then SoftwareApplication offer → InStock | blocked on code signing (founder) | — |
| 20 | Hero shows real patch changes only (official LATEST PATCH cards), auto-picked from 28 captured games twice a week | ✅ 2026-12-07 | `scripts/hero-changes.sh`, `hero.json` |
| 19 | Grow catalog coverage: every new catalog game gets a page automatically | ongoing | `TestSEOGamePagesCoverCatalog` |

## Change log
- 2026-12-07: hero switched to patch-change screenshots (founder: "focus on what has changed").
- 2026-12-07: full technical SEO layer, 75 game pages + hub, regression tests gating deploys, IndexNow, WebP. Cost $0.
- 2026-12-08 (v0.36.0): 147 game pages (44 new), /whats-new/ patch-notes page (one section per version, in the sitemap, breadcrumb JSON-LD). Cost $0.
- 2026-12-10: /whats-new/ now shows only the latest release (founder). changelog.json keeps the history as data; older versions are no longer published. Cost $0.
- 2026-12-08: 103 game pages (27 new games), per-game share cards, self-hosted fonts, Lighthouse budgets in CI (all four audited pages within budget on first run), FAQ entries for other stores, the wrong-game fix and local learning. Cost $0.
