# Audit: Product Intelligence, Experience & Retention Upgrade vs AFKed v0.20.4

Spec: `docs/spec/intelligence-experience-retention-upgrade.md`. Audited 2026-12-07 against the code, the ADRs (0001–0013), all handoffs and both permanent mandates (cost, continuous iteration).

Legend: ✅ exists · 🟡 partial · ❌ missing · ⚠️ conflict with an earlier founder decision.

| § | Requirement | Status before | What exists (reused) | Phase / plan |
|---|---|---|---|---|
| 4 | One shared normalized model | 🟡 | `sources.Item` → `briefing.Story` feeds every tab: ID, game key, edition, category, section, source, role, dates, Facts (provenance), Evidence, Confidence, Claim, Older/Earlier/Fresh, Shown map, Discord, Loadout | Extend fields as needed (compatibility, evergreen), no parallel model |
| 4 | Generated links never shown as retrieved intelligence | ✅ | `briefing.Link` (Reddit, Discord search) rendered as link chips with "Opens in your browser" and "Find …" labels; never cards | Keep |
| 5 | Exact game / edition / franchise | 🟡 | Catalog editions (WoW Retail/Classic/Forever), cross-game gate, franchise terms | Phase 2: mode split (CoD MP vs Warzone) via catalog mode keywords |
| 6 | Concise Overview, no empty space | 🟡 | Curated top (Edge, Before You Play ≤3, up to 4 modules, masonry), "Everything else" below | **v0.21.0:** last-checked status, wording fix. Later: briefing length setting |
| 6 | Replace completed progress indicator with last-checked | ⚠️ | Footer had "Update Complete. ▬ 100%" (founder-approved signature) | **v0.21.0:** footer = "● Update Complete. / Checked 10m ago". The bar + 100% stays in the launch/refresh animation, which keeps the signature |
| 6 | Redundant session language | ❌ (bug) | Banner showed "Since your last session since last played" | **Fixed v0.21.0:** "Last played 6 days ago"; Edge says "New for you" |
| 7 | Smart briefing modes | 🟡 | Per-game on/off, pause, refresh, hotkey; launch animation on every launch (founder decision) | Phase 2: Smart / Every launch / Returning / Manual, migrating existing users as "Every launch" (no silent change) |
| 8 | Session-aware thresholds | 🟡 | `Mode` Short / Days / Returning, SincePatches, StillOpen | Phase 2: make thresholds configurable rules; add 180+ days |
| 9 | Meta: verified / recent / potentially outdated / evergreen | 🟡 | Library with "Older" labels; "Possibly outdated" warnings for guides predating a balance patch | Phase 2: group the Meta tab into these four |
| 10 | Optimize | 🟡 | `intel.IsOptimizeTitle`, coverage family; separate Optimize handoff received | **Next (Phase 2):** Stage A links/resources → B hardware → C optional hardware-aware search (with disclosure) → D saved |
| 11 | Genre-aware categories | 🟡 | `profileOf` (shooter / RPG-MMO / sandbox / default), tab order + labels | Phase 2: racing, strategy, survival, older-game profiles |
| 12 | Community by intent | 🟡 | Community hub: verified Discord (18), Discord from official posts, Reddit subreddit + intent searches | Phase 2: broaden Reddit searches beyond the subreddit; "Find players", "Mods" intents |
| 13 | Videos by intent, no unverified "most watched" | 🟡 | Top videos ranked by views (only when views are known), creator relevance gate | Phase 2: intent groups (Get better / Optimize / Catch up / Discover / Entertainment); creator diversity cap |
| 14 | Updates classification, dedupe, honest coverage | 🟡 | buff/nerf/fix/change facts, Quantify with validated numbers, TL;DR | **v0.21.0:** visual / performance / QoL / content kinds (never buffs); fixes first; each change shown once; tab renamed "Updates". Later: "partial notes" note |
| 15 | Evergreen fallback hierarchy | ✅ | `mostRecent` up to 3 years for quiet games, "Still useful" Overview block, Discord/Reddit discovery links, honest "nothing found" | Keep |
| 16 | Local personalization + explicit feedback | 🟡 | Local click signals, reset in Settings | Phase 3: Useful / Not interested |
| 17 | Saved resources | ❌ | — | Phase 3 (also requested by Retention handoff) |
| 18 | My Games | 🟡 | Page with last played, opens cached briefing | Phase 3: evidence-based unread counts, saved items |
| 19 | Deterministic ranking with documented weights | 🟡 | `intel` scoring (section weights, recency, corroboration, velocity, views), hard exclusions (wrong game, expired, duplicate, Reddit) | Phase 2: document weights in an ADR and align with the proposed 25/20/15/10/10/10/10 |
| 20 | Source audit, bounded concurrency, negative caching | ✅ | `docs/COST-REGISTRY.md`, `SOURCES.md`, polite layer (Retry-After, Cache-Control, circuit breaker = negative caching), 6-way concurrency, jittered schedules | Keep current |
| 21 | Performance (cached < 2 s, no focus steal) | 🟡 | Saved briefing behind the animation, 12 s max, no focus steal (search only on click) | ⚠️ The founder chose the animation on every launch (min 1.4 s). Baselines from the founder's PC run still needed |
| 22 | Privacy & URL safety | ✅ | Only http/https opened; no downloads of mods/executables; local only | Keep |
| 23 | Settings: frequency, length, interests, spoilers, hardware discovery, reset | 🟡 | Settings page (per-game, hotkey, position, size, text, reset) | Phase 2/3 |
| 25 | Regression fixtures | 🟡 | Unit tests + live CI for 16 games (FPS, MMO multi-version, RPG, older, survival, racing via Rocket League) | Add fixtures as each phase lands |

## Conflicts recorded (founder to confirm if needed)
1. **Footer "Update Complete. ▬ 100%" vs "last-checked status" (§6).** Resolved without losing the signature: the footer shows "Update Complete." with "Checked X ago"; the bar and 100% play in the animation.
2. **"Cached briefing visible within two seconds" (§21) vs "launch animation on every launch" (founder, 2026-12-07).** Kept the animation (minimum 1.4 s orbit, completes as soon as the check is done, saved briefing revealed by 12 s at the latest). Founder to confirm.
