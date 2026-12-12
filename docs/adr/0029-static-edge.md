# ADR 0029: the $0 static edge on Cloudflare Pages

Date: 2026-12-12 · Status: built; publishing waits for the founder (v0.71.0, PR-6c)

## Context
Every AFKed install reads every publisher directly (handoff §2C): at
100,000 players that is millions of requests a day from home connections,
which publishers would rate-limit or block. The founder chose a "$0
static edge" (2026-12-12): GitHub Actions jobs and Cloudflare Pages, no
server, no database, no bill.

## Decision
- `cmd/afkedge` reads every catalog game's sources once (the same
  fetchers and catalog the app uses) and writes `v1/games/<key>.json`
  (generatedAt, items) and `v1/manifest.json` (etag per game), plus a
  `_headers` file with the §2C.7 cache rules.
- `.github/workflows/edge.yml` runs it every 2 hours and deploys to the
  Pages project `afked-api` with the founder's Pages-only token. The free
  plan allows 500 deploys a month: 12 a day is ~372. A run that read fewer
  than 20 games never replaces the edge.
- Publishing rules: only what the app may show **and may redistribute**.
  Serving a source from our own host is redistribution (COST-REGISTRY's
  licensing blocker), so the edge carries official items only (Steam News
  under the Steam Web API terms, publishers' own feeds and channels);
  press sites stay direct-from-PC until the founder confirms their terms.
  Summaries cut to the text rule, no Reddit, no discussion lines,
  Blizzard-sourced items at most 30 days old.
- **Nothing is published until the founder says so**: the workflow deploys
  only when the repository variable `EDGE_PUBLISH` is `yes`. Until then each
  run builds and reports the files. (A first test run built 151 of 155
  games; its deploy was cancelled before publishing when the registry's
  licensing note was found.)
- `sources.EdgeFetcher` reads a game's file with a conditional GET. The app
  uses it only with Settings › Advanced › "Read news through AFKed's edge
  (beta)" on; any failure, a file older than 5 hours or an empty one falls
  back to the direct sources. With the edge answering, no publisher is read.

## Consequences and what is not done yet
- Freshness at the edge is 2 hours (the free deploy budget), slower than
  the app's own 30-minute patch-note checks, so the switch stays off by
  default. Faster edges need a paid plan or a different host: a founder
  decision.
- Not yet: the living-document hotfix differ (§2C.5), Tier A/C schedules,
  the manifest-driven client, and removing direct fetching
  (`client_no_third_party_hosts`). They follow once the edge has run for a
  week and `api.afked.ai` (DNS CNAME to `afked-api.pages.dev`, the
  founder's step) is live.
- Cost: $0 (GitHub Actions on a public repo; Cloudflare Pages free plan,
  which refuses deploys past its limit and never bills).
