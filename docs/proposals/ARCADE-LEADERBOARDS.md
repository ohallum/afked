# AFK Arcade global leaderboards: design and cost model (for founder approval)

Status: **proposed, nothing deployed.** The founder chose "local first, model costs" on 2026-12-13. The Arcade ships with local personal records, the Daily Sweat and XP; the app makes no Arcade network requests. This document is the §8 cost model and §9 integrity design the handoff asks for before production.

Prices are from Cloudflare's published pages, checked 2026-12-13 [published]:
- **Workers Free:** 100,000 requests a day.
- **Workers Paid:** $5 a month minimum, 10 M requests a month included, then $0.30 per million. CPU: 30 M CPU-ms included, then $0.02 per million.
- **D1 Free:** 5 M rows read and 100,000 rows written a day.
- **D1 Paid:** 25 B rows read and 50 M rows written a month included, then $0.001 per million reads and $1.00 per million writes. Storage: $0.75 per GB-month after 5 GB.

## 1. What runs where

| Where | What |
|---|---|
| Player's PC (already built) | All gameplay, rendering, physics, practice, personal records, achievements, XP, share cards. Daily runs are already seeded per UTC day and logged as compact inputs (`arcade.FireInput`, `AimClick`, `LootMove`), and `ReplayFire` / `ReplayAim` / `ReplayLoot` re-run a log to its score. |
| Server (proposed) | Anonymous install ID, the day's ranked config (seed, rules version), session tokens, score submission, validation, best-score storage, top 100 and your own position, abuse controls. |

There are no game servers, no WebSockets and no polling. Leaderboards are fetched only when opened. The server reuses the Worker + D1 account already planned for AFKed Pulse (COST-REGISTRY #17), so it adds no new vendor.

## 2. Endpoints

All requests go to the same Worker.
- `POST /v1/arcade/session {install, game}`: returns `{run, seed, rules, expires}`. It is issued only when the player clicks Daily; the token expires after 15 minutes.
- `POST /v1/arcade/score {run, game, score, log}`:
  1. checks the token, that the run is unused, and the rate limit;
  2. replays the log where that's practical (all three skill games replay deterministically in under 5 ms of CPU);
  3. stores the best row and returns `{rank, percentile, top100Entered}`.
- `GET /v1/arcade/board/{game}/{today|week|all}`: the top 100, cached at the edge for 5 minutes. A cron job rebuilds the snapshot rather than querying on every view.
- `GET /v1/arcade/me/{game}`: your own position from a score histogram. It is rebuilt every 5 minutes, so no full-table counts are needed.

## 3. Integrity (handoff §9)

- **Session controls:** server-issued seeds, versioned rules (`arcade.RulesVersion`), unique run IDs, expiring tokens and replay protection (a token is spent on use).
- **Validation:** deterministic replay for Fire, Skill Issue and Loot Goblin. Trivia: answers are checked server-side and the clue count is part of the token.
- **Limits:** plausibility caps (for example, no aim score above a perfect run's ceiling for the seed) and per-install and per-IP rate limits. One daily trivia submission per install.
- **Review and removal:** suspicious scores are flagged for review before prestige cosmetics are awarded, and an admin can remove scores.
- A modified client can still fabricate a plausible log. These are abuse controls, not proof against cheating.
- No process scanning, no memory reads, no kernel anti-cheat.

## 4. Identity and names (needs founder approval: personal data)

- The ID is anonymous, random and generated per install. Only its SHA-256 is stored.
- The player picks a display name on their first ranked submission, filtered against a word list, with a Report button.
- No email or account. Account linking stays future work (see docs/proposals/sso.md).
- Stored: the install hash, display name, level, equipped title and border, best scores per game, day and week. Raw run logs expire after 7 days.

## 5. Cost model

**Assumptions [modeled]:** each Arcade daily player makes 4 ranked submissions (the handoff's worst case; the client only submits a daily run that beats its own best for the day, so the real number is likely 1.5–2).
- **Requests per submission:** 2 Worker requests (session and score).
- **Leaderboard views:** 2 per player per day, served from the edge cache.
- **Writes per submission:** 3 rows (best row, its index, run log).
- **CPU:** 5 ms per request.

| Arcade daily players | Worker requests / month | D1 rows written / month | Plan | Modeled cost / month | Per daily player / month |
|---|---|---|---|---|---|
| 10,000 | 2.4 M | 3.6 M | Free covers requests (80k/day); writes 120k/day exceed the free 100k → **Paid** | **$5** | $0.0005 |
| 100,000 | 24 M | 36 M | Paid | **≈ $11** ($5 + $4.20 requests + $1.80 CPU) | $0.0001 |
| 1,000,000 | 240 M | 360 M | Paid | **≈ $411** ($5 + $69 requests + $23 CPU + $310 writes + ~$4 storage) | $0.0004 |

With realistic deduplication (1.5 submissions a day), the 1 M row falls to about $126 a month. On the free plan with hard caps, roughly **8,000 daily players** stay within free writes. Over the cap, submissions fail until midnight UTC: no bill, and the game still plays offline.

**Spending safeguards:**
- A Cloudflare billing notification at $10.
- A server-side daily submission cap.
- A catalog kill switch (`arcade-board`) that hides leaderboards in every installed app within an hour.
- Submissions are retried at most once and never block play.

## 6. Decisions needed

1. **Approve the free plan with hard caps** (no payment method, $0, roughly the first 8k daily players), or the paid plan with a $10 alert.
2. **Approve storing the anonymous install hash and public display names** (personal data rule).
3. **Credentials:** the Cloudflare account and API token are added by you as GitHub secrets (shared with Pulse).

Until then, the Arcade shows personal bests only and makes no claims about ranks.
