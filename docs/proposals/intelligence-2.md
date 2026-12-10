# AFKed Intelligence Engine 2.0: audit and plan

Handoff: "AFKed Intelligence Engine 2.0" (START_HERE, MASTER_SPEC, RENDERERS, ACCEPTANCE), received 2026-12-10. It's an evolution, not a rebuild. Everything stays local, deterministic and free.

## What already exists (audit, 2026-12-10)

| Spec item | Status | Where |
|---|---|---|
| Discover → retrieve via existing adapters | Built | `internal/sources` (registry, guard: TTL, back-off, caps) |
| Exact game / edition gating | Built | `internal/catalog` editions, `briefing` quality gate (`GameTerms`, off-topic) |
| Facts with provenance, before/after values | Built | `intel.Fact`, `intel.Quantify` (From → To, %, units), `briefing.Digest` (attributed quotes) |
| Classify | Built | `intel.Classify` (12 sections) |
| Cluster duplicates; syndication not corroboration | Built | `intel.cluster`, `Confidence` (Confirmed needs 2+ independent publishers), `briefing.mergeRelated` |
| Conflicting evidence | Built | `intel.Evidence` (contradiction, limitation), `ClaimDisputed` |
| Dates, expiry | Built | `intel.endDate`, `EndsIn`; expired rewards dropped |
| Ranking | Built, different weights | `intel` score (importance, recency, corroboration, engagement, trust) |
| Never recycle, seen tracking, honest caught-up | Built | `briefing` never-recycle, `State`, "All caught up" only after a successful check |
| Absence awareness | Partly | "While you were AFK" + time away; "Since you left" patch list; no long-absence current-state summary |
| Renderers | Partly | Balance (patch card), Meta/Build (Meta tab, top picks), Reward (Don't Miss Out), Warning (Don't Waste Your Time), Media (Worth Watching), Optimize (tab). No Historical or Action-plan renderer |
| In-app reading | Built | Reader + Digest (no need to leave) |
| Older games | Built | "Still useful for …" evergreen library, labelled Older |
| Pulse feedback | Phase 1 built | `internal/pulse`; per-card "Was this useful?" in the reader |

## Gaps found (render of today's launch overview, 760 px)

1. **The same story appears in several places.** The Winter Solstice event shows four times (Before You Play, Don't Miss Out, Opportunity Radar, What to Try Today). The patch shows twice, and the recoil change twice. The spec says to avoid repeated stories.
2. **No ten-second answer.** Edge, Before You Play, Top picks and the patch card have similar weight, so nothing reads as *the* top development.
3. **Three overlapping action lists** (Before You Play, Opportunity Radar, What to Try Today) instead of one ranked "Your Next Move".
4. **No depth control** (Quick / Full / Sweaty).
5. **No long-absence state** ("Season 1 → Season 3, what to do now").
6. Ranking weights aren't the spec's (impact 30, relevance 20, absence 15, actionability 15, urgency 10, credibility 5, community 5), and impact, urgency and confidence aren't kept as separate fields.

## Plan (incremental; each phase ships on its own)

**Phase 1: composition (this release).** `briefing.Compose` builds one plan per briefing:
- a critical alert (confirmed outage or major bug only);
- a 30-second catch-up of 3–5 rows, the top development first;
- Your Next Move (one ranked list that replaces three);
- a "used" set, so each story appears once on the page.

Catch-up rows expand in place (progressive disclosure: conclusion → why it matters, what to do, source). Depth is Quick, Full or Sweaty, from the same cached data, remembered on this PC.

Files: `internal/briefing/compose.go` (+ tests), `internal/layout/brief.go`, `internal/layout/catchup.go`, `internal/overlay`, `cmd/afked` (depth setting).

**Phase 2: scoring model.** Separate impact, urgency, confidence and popularity fields on stories. Add the spec's weights, configurable in one table, and a superseded-change penalty. Fixture tests for duplicates (11 reports → 1), incompatible patches and expired rewards.

**Phase 3: renderers.** Historical (when you left vs today) and Action plan. Use the qualitative fallback when numbers are missing.

**Phase 4: tabs and older games.** Apply the composition rules to each tab.

**Phase 5: Pulse card feedback.** Useful, irrelevant, already knew, outdated, incorrect. Learned locally; sharing only with consent.

## Blockers and limits

- **Comprehension tests** (ten seconds, thirty seconds) need real players. I can verify structure (top item first, at most five rows, no repeats) but not comprehension.
- **Performance baseline and 125% / 150% screenshots** need the Windows CI self-test and a real PC. Numbers go in `docs/TESTING.md`; none are claimed until measured.
- **Launcher last-played times** are only as good as what launchers expose. Unknown absences are stated as unknown.
- **On-device AI:** not needed for any phase. Nothing is downloaded.

## Cost (§17)

No new services, requests or dependencies. Composition reuses data already cached on the PC, so changing depth never triggers a fetch. Incremental cost per user: $0.

## Rollback

Each phase is one commit. Phase 1 keeps the old modules' renderers, so reverting `brief.go` restores today's overview.
