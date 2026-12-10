# AFKed Pulse: "Make AFKed Better" (Phase 1)

Status: **app side built (v0.38.0 candidate); service built, not deployed.** Founder choices (2026-12-10): Cloudflare free plan (Workers + D1) for ingestion; a private Claude page for the dashboard, refreshed by a scheduled Claude session.

## What the player sees
- Header button **Make AFKed Better** (purple sparkle), left of the lock. Label when there's room, icon when narrow; the partner line keeps priority.
- Page: "Help us level up.", four categories (Feature idea, Something's broken, Missing content, Something else), a text box (up to 2,000 characters), **Include technical details** (unchecked by default; ticking shows the exact JSON that will be sent), **Send Feedback**, "No account needed. No personal information required.", and the company tagline.
- After sending: a rotating confirmation ("Feedback received. XP earned.", …) that never promises a feature, then the page closes by itself.

## Privacy by construction
- Only the `Submission` and `Diagnostics` fields can leave the PC (allowlist in `internal/pulse`; the Worker drops anything else again).
- Diagnostics (game, launcher, section, timeframe, Windows version, resolution, scaling, content status, AFKed error codes) only when ticked.
- Text is cleaned before it leaves: Windows user names in paths and key-like strings are removed.
- Install ID: random (crypto/rand), never hardware-derived, shown in the preview, resettable in Settings › Privacy & data.
- No IP addresses stored: abuse limits use a hash with a daily-rotating salt.
- Feedback is untrusted data: stored and shown as text, never executed. Clustering suggestions are never implemented automatically.

## Resilience
Feedback waits in `pulse.json` in the data folder (max 50, 30 days) and is retried with back-off (1 min → 6 h). With no endpoint (today), the kill switch on (`"pulse"` in catalog `disabledSources`), or the service down, AFKed works exactly the same. Client limits: 5/hour, 20/day, duplicates within 24 h refused.

## Cost (Founder Cost Mandate §17)
1. **New expense?** None. Workers Free + D1 Free, no billing details on the account.
2. **Scales with users?** Requests and rows do, but free-plan limits are hard caps: past them, requests fail and nothing is billed (Workers: 100,000 requests/day; D1: 5M rows read/day, 100,000 rows written/day, 500 MB per database, 5 GB per account) [published, checked 2026-12-10]. The app keeps feedback queued and retries.
3. **Volume model** [modeled: 5% of active users send one piece of feedback a month, ~2 KB each, 3 rows written each]:

| Active users | Feedback/day | Requests/day | Rows written/day | Storage growth/month | Cost |
|---|---|---|---|---|---|
| 1,000 | ~2 | ~5 | ~6 | ~0.1 MB | $0 |
| 10,000 | ~17 | ~40 | ~50 | ~1 MB | $0 |
| 100,000 | ~170 | ~400 | ~500 | ~10 MB | $0 |
| 1,000,000 | ~1,700 | ~4,000 | ~5,000 | ~100 MB | $0 |
| 10,000,000 | ~17,000 | ~40,000 | ~50,000 | ~1 GB | $0, **storage needs pruning** |

4. **Risk:** storage per database (500 MB) is the first limit, at roughly 1M users after 5 months. Mitigation before then: export reviewed feedback to the repo's private archive and delete rows older than 180 days (a `DELETE` in the review session), or add databases (10 allowed).
5. **Billing protection:** never add a payment method to the Cloudflare account. Without one, the free limits cannot turn into charges.

## Founder steps to go live (approval needed: account + credentials)
1. Create a free Cloudflare account (no payment method).
2. Create an API token with *Workers Scripts: Edit* and *D1: Edit* only.
3. In GitHub › Settings › Secrets › Actions add `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`, `PULSE_ADMIN_TOKEN` (any long random string) and `PULSE_RATE_SALT` (another random string).
4. Run **Actions › Pulse Worker › Run workflow**. It creates the D1 database, applies `schema.sql` and deploys. Then I set `pulse.Endpoint` to the Worker URL in the next release.

## Dashboard (Phase 2, after go-live)
A scheduled Claude session (daily) calls `GET /v1/export` with the admin token, clusters new feedback into themes, scores them (reach × severity × recency), writes themes back with `POST /v1/clusters`, and refreshes a private Claude page for the founder. Nothing is built or shipped from it without the founder.

## Files
`internal/pulse` (model, sanitising, outbox, sender), `internal/layout/pulse.go` (button + page), `internal/overlay/pulse.go` and `overlay_windows.go` (wiring, text entry, paste), `cmd/afked/pulse.go` (app client), `services/pulse-worker` (Worker, D1 schema, tests), `.github/workflows/pulse-worker.yml` (manual deploy).
