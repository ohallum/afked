# AFKed product excellence audit (2026-12-14, v0.84.0)

Written under `docs/PRODUCT-EXCELLENCE-DIRECTIVE.md` §16. No code was changed for this audit.

## Evidence base

Every claim below is labelled.

- **[Measured]**: a number from a run, a CI job or the founder's own test.
- **[Founder audit]**: Obie's v0.81.1 ranked scorecard: 41 games, real PC, 2026-12-14.
- **[Code]**: read in the codebase today.
- **[Assessed]**: my judgement. It is not a measurement.

| Source | What it gives |
|---|---|
| `AFKed-v0.81.1-ranked-scorecard.md` [Founder audit] | **Average across 41 games: 47.8/100.** Only 3 games reach 70: Destiny 2 75, WoW 72, Build Lab WoW 78. |
| `docs/DISCOVER-COVERAGE.md` [Measured, CI, live sources] | **156 games: 0 fully populated, 91 partial, 65 link-out only.** A "primary category" counts only when today's real briefing answers it. |
| `go run ./cmd/afked-audit` on the founder's cache [Measured] | **47 games, 0 issues.** The founder found dozens on the same day, so the automated checker is blind to most real defects. |
| `docs/TESTING.md` [Measured] | Idle CPU 0.08% of a core; idle working set 14–17 MB; overlay 28–41 MB; briefing build 8–43 ms. **Last measured 2026-12-06/08, before the Tavern art, Build Lab and boss fights.** |
| Founder load times [Founder audit] | **Cached ≈ 1.45 s. Cold:** TFT 3.6 s, Hearthstone 5.0 s, DayZ 5.7 s, WoW Classic 6.3 s, CP77/MHW/SDV ≈ 4.2 s. The REQUIREMENTS target is ≤ 2.5 s. |
| Repo [Measured] | 97k lines of Go, 33 packages, standard library only. 440 regression rows, each replayed by the gate. Releases v0.81.0 to v0.84.0 shipped today. |
| `docs/COST-REGISTRY.md` [Code] | $0 recurring. The shared edge cache (ADR 0029) is **built but not published**: it needs `EDGE_PUBLISH`, legal confirmation per source, and DNS for api.afked.ai. |

## 1. Product health assessment

**In one line:** the platform is sound and cheap. The core promise, "you were AFK, we kept up", is only met for a handful of games. Recent effort has gone disproportionately into the Tavern and Build Lab, not the briefing.

### Working exceptionally well
- **Cost and architecture:**
  - $0 per user, local-first, standard library only, ~17 MB idle [Measured].
  - The release gate: 440 replayed regressions, a Windows build and self-test in CI, and Defender and ClamAV scans on every build.
- **Honesty rules:**
  - Freshness is never invented ("All caught up" only after a successful check).
  - Source text is capped, articles link out, and no invented claims.
  - These hold in code and tests [Code].
- **Game detection:** library scan plus process matching, with CI scenario replays [Measured in CI]. No detection failures were reported in the latest founder audit [Founder audit].
- **WoW Forever and Destiny 2 briefings** are B-grade [Founder audit]. The WoW pipeline (sized changes, class grouping, Story View) is the template for what every game should get.

### Working but needs refinement
- **Catch Up's 30-second card:**
  - Right when a game has patch notes with numbers.
  - Weak when it has to choose between promotions, drama, leaks and real news.
  - Examples: Minecraft "Minecraft Mommy" TikTok, the GTA free-car promo, the Fortnite leak as #2, WoW Classic drama [Founder audit].
- **Build Lab:** WoW is B+ 78. CoD is C+ 64: the data is thin, with every creator pick from one creator and no attachments [Founder audit].
- **Search:** works; today's fixes landed. Suggestion chips aren't game-aware [Founder audit].
- **The minimized pill and Soft Landing:** logic-tested only, with no real-Windows pass recorded [Measured: TESTING.md says "PASS (logic)"].

### Incomplete
- **"For <game>" topics:**
  - 0 of 156 games have every primary category answered.
  - 65 games are link-out only [Measured].
  - Popular games miss their most-wanted category: LoL best champions and builds, Fortnite updates and weapons, Genshin everything, BG3 everything.
- **Watch:** six games still have no channel (Hearthstone, OSRS, FC, TF2, Deadlock, SF6) [Code]. TF2's Catch Up has no rows [Founder audit].
- **Real-Windows verification:**
  - Test kits AE (v0.82), AF (v0.83) and AG (v0.84) haven't been run.
  - The fullscreen hotkey is still pending since v0.17 [Code: old BACKLOG].
- **Referrals:** not built by design (`share.go`: "no referral code, no tracking"). Sharing exists. Listed in the directive; not something to build without approval.

### Inconsistent
- **Navigation:**
  - Esc on home collapses to mini in 3 presses.
  - Tab clicks sometimes re-show Catch Up (PoE 2, GTA, ARC, DbD).
  - Esc from the raider page goes to the briefing, not the Tavern [Founder audit].
- **Naming:** "FC 25" while EA's page sells FC 26/27 (waiting on your answer); "World of Warcraft" vs "WoW Forever" on a legacy import [Founder audit].
- **Empty states:** some games hide an empty section, others show it with a link-out, others show "No list yet". The rule isn't uniform [Assessed].

### Unnecessarily complicated
- **`overlay_windows.go`:** 3,678 lines, one file, one message loop handling every page [Measured].
- **`app.go`:** 3,075 lines [Measured].
- Both work and are tested, so per the directive **no rewrite**. New code goes into existing small files.
- **The Tavern:** five games, Endless Adventure, gear, talents, camps and now boss fights. Its surface area rivals the briefing's [Assessed]. It's a retention asset, but it competes for development time with the thing gamers launch AFKed for.

### Slow or unreliable
- **Cold loads:** 3.6–6.3 s for less-common games against a ≤ 2.5 s target [Founder audit]. Prefetch was ruled out (founder, 2026-12-14), so the cause is the live fetch path itself.
- **Regressions resurface:**
  - The Warrior double-trinket fix didn't reach Rogue.
  - The Buff chip polarity bug.
  - The same class of bug fixed in one place reappears elsewhere [Founder audit].
  - The gate replays exact reports, not the class of bug.

### What creates friction
- **Extra presses:** Esc and tab misfires (above).
- **Link-outs where AFKed should answer in place:** 65 link-out-only games.
- **Bare headlines in the 30-second card:** partly fixed today; still the norm for outlet articles, which must link out [Founder audit, Code].

### What hurts information quality most
1. **Lead selection:** low-value items outrank real changes for top-played games [Founder audit].
2. **No fact provenance:** a story merged from several articles mixes their facts, which yields "Druid Arcane Shot" (a Hunter ability) [Code: `intel.Fact` has no article field]. This breaks INTEL rule "a headline's details come from its own article".
3. **Category coverage:** most categories have nothing to show [Measured].
4. **The automated checker:** finds 0 issues where humans find dozens. Quality can't be measured between founder audits [Measured].

### Scalability risk
- **Direct-from-PC fetching:** every install fetches every source itself.
  - At 100,000+ users, that's 100,000× the requests to Steam News, YouTube RSS and publisher sites.
  - Rate limits or blocks would hit real users, and there's no shared fallback.
  - The edge cache that fixes this is built; publishing waits on your approvals (legal per source, DNS) [Code, COST-REGISTRY].
- **Cost stays $0** either way [Code].

### Greatest retention risk
**The most-played games give the weakest briefings:**

| Game | Rank | Score |
|---|---|---|
| Fortnite | #1 | 40 |
| Minecraft | #6 | 42 |
| Counter-Strike 2 | #3 | 52 |
| Roblox | #9 | 42 |
| GTA V | #12 | 40 |
| PUBG | #10 | 44 |

[Founder audit] A new user's first launch is most likely one of these. If the first 45 seconds look like aggregated noise, they won't come back.

## 2. Product excellence scorecard

Scores are 1–10. The basis column says whether each score is measured or judged.

| Category | Score | Basis | Evidence |
|---|---|---|---|
| Intelligence accuracy | 5 | Founder audit + Code | Wrong-class merge, edition/name errors, bare rows; WoW numbers are accurate |
| Information relevance | 4 | Founder audit | Low-value leads on the top-played games |
| Information freshness | 7 | Code + tests | Honest states; stale-while-revalidate; never-recycle |
| Personalization | 4 | Code | Last played, seen, pins, favourite creators and titles exist; engagement and ignoring barely shape ranking (only a topic open counter) |
| Briefing usefulness | 4 | Founder audit + Measured | Average 47.8/100; 0/156 games fully populated |
| Game detection | 7 | CI + Founder audit | No failures reported; fullscreen hotkey unverified |
| Loading speed | 5 | Founder audit | Cached 1.45 s ✓; cold 3.6–6.3 s ✗ (target 2.5 s) |
| Navigation | 5 | Founder audit | Esc stack, tab misfires, stale labels |
| Visual consistency | 6 | Assessed | Token system; many surfaces built at different times |
| Stability | 6 | Founder audit + CI | No crashes reported; a class of regressions recurs; v0.82–0.84 untested on a real PC |
| Resource consumption | 8* | Measured (dated) | *Measured 2026-12-08, before the latest features; re-measure |
| Gameplay interference | 7 | Code + CI | Separate window, never takes focus; exclusive fullscreen untested |
| Infrastructure efficiency | 8 | Code | $0, local; direct fetching scales linearly at the sources |
| Existing feature completeness | 6 | Code + Measured | Features exist; Watch, topics and CoD Build Lab only half-populated |
| User retention | — | No data | AFKed keeps local metrics only; nothing measures retention, so I won't score it |

**Weakest high-impact categories:** information relevance, briefing usefulness and personalization, all 4. Then accuracy and loading speed, both 5.

## 3. Ten highest-impact improvements (ranked)

Effort: S is under one session, M is 1–2 sessions, L is 3 or more.

1. **Lead-story relevance for the 15 most-played games.**
   - **Change:** promotions, store updates, drama, TikTok items and leaks never lead over real changes. A game with only weak items shows fewer rows rather than filler.
   - **User impact:** highest. It is the first 45 seconds for most new users.
   - **Effort:** M.
   - **Dependencies:** the quality benchmark (#2) to measure it.
   - **Risk:** over-filtering hides real news; mitigated by per-game replay checks.
2. **A briefing quality benchmark: make the checker see what humans see.**
   - **Change:** encode the founder's rubric as automated checks over replayed caches: bare rows, chip polarity, wrong class, promotion leads, edition and name, empty sections. Produce a per-game score each run.
   - **User impact:** indirect but compounding: every later improvement becomes measurable, and whole classes of regression get caught.
   - **Effort:** M. **Dependencies:** none.
   - **Risk:** false positives; tune against the founder's audit.
3. **Fact provenance.**
   - **Change:** each fact records its article, and a story's lines come only from the article they are shown under.
   - **User impact:** high for accuracy. Ends "Druid Arcane Shot"-type errors, ahead of the Holy Paladin / Resto Shaman tuning the tester is watching for.
   - **Effort:** M. **Dependencies:** none.
   - **Risk:** touches extraction and clustering (read INTEL-RULES first); fewer merged facts per story.
4. **Cold load ≤ 2.5 s for every game.**
   - **Change:** measure per-source latency, give each source a time budget, and show what's ready progressively. No prefetch, per your decision.
   - **User impact:** high. Slow first loads read as broken.
   - **Effort:** M.
   - **Dependencies:** none for the budget work. The edge cache (P1 decision) would cut it further.
   - **Risk:** a slow source's items arrive after the first paint; it must update in place.
5. **Category coverage for the top 15 games.**
   - **Change:** answer each game's most-wanted category from already-approved sources, or show one honest, uniform empty state.
   - **User impact:** high. 65 link-out-only games.
   - **Effort:** L, done game by game.
   - **Dependencies:** SOURCES.md approval for any new source (founder).
   - **Risk:** scope creep into new sources; keep to approved ones.
6. **Navigation reliability.**
   - **Change:** fix the Esc stack (home → mini), tab clicks that re-show Catch Up, and the raider page's Esc.
   - **User impact:** medium-high; friction on every session.
   - **Effort:** S–M. **Dependencies:** none. **Risk:** low.
7. **A real-Windows verification round.**
   - **Change:** run kits AE, AF and AG; re-measure CPU and memory with the Tavern art and boss fights; test the fullscreen hotkey.
   - **User impact:** protects stability claims.
   - **Effort:** S for me, but it needs about 30 minutes of your time on your PC.
   - **Dependencies:** you. **Risk:** none.
8. **Personalization from existing signals.**
   - **Change:** rank topics and stories by what this player opens and ignores (signals already stored), with no new UI.
   - **User impact:** medium, and it grows over time.
   - **Effort:** M. **Dependencies:** #2 to verify it doesn't hurt relevance.
   - **Risk:** filter bubbles; always keep must-know items (patches, expiring rewards).
9. **Watch coverage.**
   - **Change:** verified official channels for the remaining six games, or a uniform honest empty state.
   - **User impact:** medium. **Effort:** S. **Dependencies:** none.
   - **Risk:** wrong handles (verify each, as today).
10. **Build Lab data quality.**
    - **Change:** CoD loadouts with attachments from more than one creator; WoW item pickers filtered by armour type and primary stat (Warrior cloth, Mage Strength sword).
    - **User impact:** medium, for Build Lab users. **Effort:** M.
    - **Dependencies:** creator data availability. **Risk:** source terms; keep to approved sources.

**Founder decision with the largest long-term impact:** publishing the shared edge cache (scalability and load speed). It needs:
- legal confirmation per source;
- DNS for api.afked.ai;
- `EDGE_PUBLISH=yes`.

It isn't a code task.

## 4. Backlog

The prioritized P0–P3 backlog is in `docs/BACKLOG.md`.

## 5. 30-day roadmap (2026-12-14 → 2027-01-13)

| Week | Focus | Items | Done when |
|---|---|---|---|
| 1 | Measure, then accuracy | #2 quality benchmark; P0 accuracy (#3 provenance, FC naming) | The benchmark scores all replayed games and reproduces most of the founder's findings; zero wrong-class lines in replays |
| 2 | First 45 seconds | #1 lead relevance (top 15 games); #6 navigation | Benchmark relevance up on the top 15; no promotion or drama leads; Esc and tab fixes pass |
| 3 | Speed | #4 cold-load budgets; #7 real-Windows round (with you) | Cold load ≤ 2.5 s on the founder's PC for TFT, HS, WoW Classic and DayZ; CPU and memory re-measured |
| 4 | Coverage and personal | #5 coverage for the top 5 games; #9 Watch; #8 engagement ranking (if time) | Top-5 games have their most-wanted category answered; Watch never empty without a reason; re-score with the benchmark and a founder pass |

**Feature freeze:** no new Tavern or Build Lab systems during these 30 days. Bug fixes only.

## 6. Recommendation: the first improvement

**#2, the briefing quality benchmark, with the P0 fact-provenance fix verified by it.**

- **Problem:** quality is measured only when you spend hours auditing by hand. The automated checker reports 0 issues where you found dozens, so fixes land blind and regress.
- **Why first:** every intelligence improvement on this list (40% of our effort) needs a number to prove it worked.
- **Change:**
  - extend `cmd/afked-audit` with checks for the defect classes in your last three audits;
  - output a per-game score;
  - add it to the gate as a non-blocking report first.
- **Files:**
  - `cmd/afked-audit`;
  - possibly `internal/sources/relevant.go` helpers;
  - `docs/INTEL-RULES.md`.
  - No user-facing change.
- **Regressions:** none possible for users. Gate time grows by about 30 s.
- **Verification:** on your 2026-12-14 cache, the benchmark flags at least 80% of the P1 information-quality items in your v0.81.1 audit that still reproduce.

**Then:** fact provenance (P0), checked by that benchmark.

## Pushback

1. **The Tavern and boss fights.** Today's boss fights were a new system. You approved them, but under this directive that kind of addition now waits. The Tavern should get bug fixes only while the briefing averages a D.
2. **"8 out of 10 gamers" copy.** The directive's "never fabricate" applies to marketing too. If you want that line, we'd first need a real way to count submissions, which is an architecture and cost question.
3. **More games before better games.** There are 156 catalog games and 0 fully populated. Don't add games until the top 15 are excellent.
