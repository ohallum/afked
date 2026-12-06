# ADR 0008 — Local intelligence engine with per-game source profiles

Date: 2026-12-06 · Status: Accepted (founder brief: "build a universal
intelligence engine with game-specific source profiles")

## Decision
- **Source profiles are data.**
  - Each game lists its ecosystem in `catalog.json` (`feeds[].role`), plus subreddits, official channels and keyword-filtered general sites.
  - New games and sources ship as catalog updates; the engine doesn't change.
- **One engine for every game** (`internal/intel`). It is deterministic and local: classify → cluster → verify → extract facts → filter for relevance → rank → Big Picture.
- **No language model in v1.**
  - The handoff forbids paid AI APIs and cloud cost.
  - Rule-based extraction can be audited, uses no extra RAM or CPU worth mentioning, and cannot hallucinate: every line shown is source text.
  - A local small model for abstractive one-line summaries is a possible later option, behind the same interfaces. It would need its own ADR covering RAM, disk and the never-fabricate guarantee.
- **Verification is shown, never assumed.**
  - Labels: OFFICIAL, CONFIRMED (two or more independent publishers), REPORTED, PLAYER REPORT.
  - Clustering only merges titles of 3+ meaningful words published within 4 days.
- **Reddit**: public listing JSON, for the signals RSS lacks; RSS is the fallback. Kill switch: `reddit`.

## Consequences
- Coverage grows per game without code: add profile feeds and verify them with the self-test.
- Quality depends on the source profiles, so the profiles are the product's core asset.
- Fewer requests per PC: shared general sites are fetched once and filtered per game.
