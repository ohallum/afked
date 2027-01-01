# AFKed product excellence backlog (single, prioritized)

**Governing rules:**
- Governed by `docs/PRODUCT-EXCELLENCE-DIRECTIVE.md`.
- Built from `docs/AUDIT-2026-12-14-product-excellence.md`, which holds the evidence, scorecard and roadmap.
- **P3 needs founder approval.** Ideas found mid-work go to P3, never into the code.
- The previous backlog is archived in `docs/archive/BACKLOG-phase2-2026-12-08.md`.

**Legend:**
- **Effort:** S is under one session, M is 1–2 sessions, L is 3 or more.
- **Status:** ⏭ next, 🔨 in progress, ✅ done (with evidence), ⏸ blocked (reason).

## Pre-launch roadmap (founder + QA, approved 2026-12-27; one theme per build)
| Build | Theme | Status |
|---|---|---|
| v0.94.9 | Polish: side-menu slide, GTA V Watch, R21 blocking, accent search, NARAKA headline | 🔨 RC1 (a0d86562) at QA's gate. cb646e8d (Discord list test) lands on main after promotion if RC1 passes, else in RC2 |
| v0.95.0 | Fortnite + games missing patch feeds + weak tail titles + GTA VI PC-first rule (unreleased non-PC games out of the playable PC catalog; QA 2026-12-28) | 🔨 branch `v0950`; scope `docs/scope/v0.95.0.md`; source decisions to the founder, no unapproved sources |
| v0.95.1 | Archive and remove The Tavern (`archive/tavern` branch + tag; strip all Tavern challenges and XP hooks; WoW Forever 8 → 7 tabs; Tavern copy off afked.ai) | ⏭ |
| v0.95.2 | Quest-based XP and leveling rework (visit games, read news, open a video, share, send feedback, minimize instead of exit) | ⏭ |
| v0.95.3 | More unlockable animated logos in the Locker | ⏭ |
| Watch sources (launch-readiness, QA for the founder 2027-01-01) | **Before the Microsoft Store submission:** fill thin Watch pages (32 catalog games under 8, No Man's Sky and Path of Exile empty at v0.95.2-RC8) without loosening relevance or recency (14 days, 30 when under 8, then the honest line). Sources: each thin game's official and developer channels with a per-game relevance filter (a publisher channel's video must name the game, as R33 already does), and credible single-game creators verified by hand in `catalog.json` and `docs/SOURCES.md`; then tuned video-job searches. Acceptance: running-app screenshots of the Watch counts, and no game loses a video. For v0.95.2 promotion an honest empty or short-page line is acceptable if nothing regresses | ⏭ next build after v0.95.2 |
| Site-only | afked.ai Adaptive Menus section with real multi-game captures | ⏭ between builds |
| Feedback | "Help make AFKed better": mailto feedback@afked.ai, founder's inbox is the approval queue; quest wired in v0.95.2 ("opened the feedback email", never "sent"); feedback kept 12 months | ✅ forwarding live 2026-12-28 (feedback@ and privacy@afked.ai, ImprovMX free, $0) |
| Sign-in | **Required** Discord sign-in for everyone (founder via Head of Marketing, 2026-12-30: "We require single sign on with discord"), `identify` only, local profile, no email or extra data stored, no email sign-in; privacy policy and site claims updated (held commit on site-repositioning) for sign-off | ⏸ after v0.95.2 is cut, before the Microsoft Store submission; v0.95.2 and v0.95.3 stay first. Discord app "AFKed", Client ID 1587066396955639912, Public Client (PKCE, no secret), redirect http://127.0.0.1 |

## Found during v0.94.9-RC3 (not in RC3)
- P2: Watch's "Top creators" row shows a creator's latest video even when it's about another game (Tarkov: Pestily's latest is a Path of Exile 2 video). Fits a Watch build.

## P0: critical (inaccurate intelligence, broken core functions)
| # | Item | Evidence | Effort | Status |
|---|---|---|---|---|
| P0-1 | Fact provenance: a story's lines come from the article shown. Merged stories mixed facts ("Druid Arcane Shot", a Hunter ability) | Founder's cache, 2026-12-14; INTEL-RULES | M | ✅ 2026-12-14: facts record their article (`intel.Fact.Src`), the class carry resets per article, and a named ability gives its own class (never on boss lines). Founder cache: "▼ Druid Arcane Shot" → "▼ Hunter Arcane Shot"; "▲ Lacerate weapon damage per stack" → "▲ Druid Lacerate"; "Stormstrike damage, Shaman Rage of the Storm" → "Shaman Stormstrike and Rage of the Storm"; the other 45 games unchanged; benchmark 65.6 → 65.6. `briefing.TestClassNeverCarriesWrong` |
| P0-2 | Game name and edition: "EA SPORTS FC 25" while EA sells FC 26/27 | Founder audit rule 8 | S | ⏸ founder answer: show the series name or the current edition? |

## P1: high impact (quality, relevance, personalization, speed, reliability)
| # | Item | Expected user impact | Effort | Dependencies | Risk | Status |
|---|---|---|
| P1-0 | **Smooth scrolling** (founder, 2026-12-15, "still super choppy"). Cause found: every wheel notch jumps a full step with no glide and calls `relayout()`, a full `layout.Build` (every line measured) plus a full GDI+ repaint into a new bitmap. Fix: (1) wheel → `setScroll` toward a target with a glide timer, one debounced relayout after scrolling stops; (2) draw the scrolling content once into a cached bitmap per relayout, so a scroll frame is a blit plus the fixed header; reserve image boxes so late pictures don't shift rows. Measure in the Windows self-test: paint time per frame on the 4 WoW Forever tabs, target 0 frames > 50 ms (founder's test). Next release, with adaptive menus. 🔨 2026-12-15 built: wheel glide (8 ms timer, 30% of the gap per tick, one relayout when it stops; reduced motion jumps), content cache (3 screens, built only while scrolling, freed 1.5 s after and on hide), off-screen ops skipped. Windows self-test "smooth scrolling" times 120 frames of a text-heavy page, cached vs direct. **Waiting on CI numbers + the founder's feel test.** `overlay.TestWheelGlidesWithoutRebuilding` | M |---|---|---|---|
| P1-1 | Briefing quality benchmark: the checker finds what humans find; per-game score each run | Makes every intelligence fix measurable | M | — | False positives | ✅ 2026-12-14: `briefing.Quality` + `afked-audit` (default) + CI flagship report. Baseline on founder cache: **65.6/100 over 47 games; correlation with founder hand scores r = 0.54 (36 games)**; 38 findings (18 empty Watch, 7 text artifacts, 5 empty Catch Up, 4 misfiled topics, 3 low-value leads, 1 leak near top). `briefing.TestQualityFindsFounderDefects` |
| P1-2 | Lead-story relevance for the 15 most-played games (no promotion, drama, TikTok or leak leads; fewer rows, not filler) | First 45 s for most new users | M | P1-1 | Over-filtering | 🔨 2026-12-14 first pass: TikTok, viral, meme, cosplay, drama and collab-trailer stories are asides; a freebie stays below changes. Founder cache: low-value leads 3 → 0, leak near top 1 → 0, benchmark 65.6 → 66.8. Minecraft now leads with "new throwing disc weapon and off-hand support". **Next:** Fortnite's catch-up is now thin (disputed + leak only); re-check the top 15 against the next founder audit. `briefing.TestNoLowValueLeads` |
| P1-3 | Cold load ≤ 2.5 s for any game: per-source time budgets, progressive first paint (no prefetch, per founder) | Slow first loads read as broken (3.6–6.3 s now) | M | — | Late items must update in place | ⏭ |
| P1-4 | Category coverage for the top 15 games from approved sources, or one uniform honest empty state | 0/156 fully populated; 65 link-out only | L | SOURCES.md approvals | Scope creep into new sources | ⏭ |
| P1-5 | Navigation: Esc on home collapses to mini; tab clicks re-show Catch Up (PoE 2, GTA, ARC, DbD); raider page Esc | Friction every session | S–M | — | Low | ⏭ |
| P1-6 | Real-Windows round: kits AE/AF/AG, re-measure CPU and memory (Tavern art, boss fights), exclusive-fullscreen hotkey | Stability claims stay true | S + founder 30 min | Founder's PC | — | ⏸ founder |
| P1-7 | Personalization from existing signals (opens, viewed, ignored) to order topics and stories; must-know items always kept | Value grows with use | M | P1-1 | Filter bubble | ⏭ |
| P1-8 | Watch: verified official channels for Hearthstone, OSRS, FC, TF2, Deadlock and SF6, or a uniform honest empty state | Empty tab on 6 games | S | — | Wrong handles (verify each) | ⏭ |
| P1-9 | Founder decision: publish the shared edge cache (legal per source, DNS api.afked.ai, `EDGE_PUBLISH=yes`) | Scales without per-user source load; faster loads | Decision | Founder | Redistribution terms | ⏸ founder |
| P1-10 | TF2 Catch Up has no rows; Genshin has no 30-second section | Empty core screen | S | — | — | ⏭ |
| P1-12 | ▲/▼ markers on lines that aren't changes (WoW "Removed and Hidden Talents": a sentence about a video got ▼) | Misleads in the place that says what changed | S | P1-1 | — | ⏭ |
| P1-13 | Decide where "For <game>" lives (founder question 2026-12-14): it repeats What's New and Meta on Catch Up | Shorter, clearer Catch Up | S | Founder decision | Removes a familiar block | ⏸ founder |
| P1-14 | **D29 Discover merge + Coming up** (founder, 2026-12-15): one Discover tab with What's New folded in for games without a profile; "Back from AFK: N days"; "While you were AFK" top 3; Coming up (official, dated, next 14 days, countdown → Live → gone) | One page answers "what did I miss, what's next" | M | Adaptive menus (D26) | Fewer tabs on unprofiled games | 🔨 2026-12-16 on branch `d29-discover`: built and tested (`layout.TestDiscoverIsDefault`, `layout.TestComingUpSeason41`, `briefing.TestComingUpRules`). Blizzard D3/Classic news added; PoE forum and HoYoverse skipped (SOURCES.md). **Next:** merge with v0.94; real-PC self-test of the two new Blizzard pages; marketing copy. ⏸ founder: callofduty.com terms §3 C.iii and GGG §7 vs the existing CoD and PoE feeds (SOURCES.md). |
| P1-11 | Discover "Your games" omits WoW Forever (playing now); Fortnite, Halo Infinite and HSR have no art | Discover looks broken for the game you're in | S | — | — | ⏭ |

## Done (founder-approved, 2026-12-14)
| Item | Evidence |
|---|---|
| For <game> topics: a topic's own words decide before generic kind words (a raid guide sat under Best Builds) | `catalog.TestTopicOwnWordsFirst` |
| Empty "()" from text cached before the cleaning fix | `briefing.TestStoredTextTidied`; 0 "()" in all 47 replayed games |
| Path of Exile 2 (founder, 2026-12-14). **Before:** a Nov 29 interview led, the 1.0 launch row showed Destructoid's "91GB", "958,000 Concurrent Players!" filled a row, "Fully Releases Soon" stayed, "Free PC games : Freebie fest" sat under a guide, and a "Crafting" heading had nothing under it. **After:** "1.0 Full Release is Here!" leads with GGG's own "With the epic conclusion to the campaign, two new playable classes, four new Ascendancy Classes."; the rest is gone. Benchmark 75 → 79. The same rules fixed WoW (superseded "Consumable Cost Coming", empty "Gear Progression") and ELDEN RING's spacing | `briefing.TestPoE2Launch`, `TestNoEmptyTopic`, `sources.TestNavLine`, `TestSpaceBeforePunct` |
| The Tavern only through WoW Forever: menu entry removed (the tab stays); site copy and FAQ corrected | `layout.TestTavern`, `layout.TestArcadeLanding` |

## Path of Exile 2: still open
- **Currency Farming, Crafting, Endgame & Bosses:** no rows (primary topics 2/5). Their sources need checking against SOURCES.md (P1-4).
- **Path of Exile 1 (steam-238960):** not checked yet; it gets the same rules.
- **The Conquerors of Wraeclast league:** no league summary from GGG's own post (the Steam summary is clipped at source).

## From the founder's live test, 2026-12-14 (v0.86.0): still open
- **Fortnite logo:** needs Epic's official logo file from its press kit, plus its usage terms (founder to supply the file; same process as the WoW, League and VALORANT logos).
- **Path of Exile (original):** its catch-up shows Path of Exile 2 guides ("Path of Exile" matches both). Low priority: PoE 2 is what players play.
- **Watch rework and a Creators tab:** founder asked; plan proposed. Ranking every video AFKed finds needs a YouTube API key (credential decision).
- **New sources:** any permitted feed or official channel can be added per game (catalog + docs/SOURCES.md); the founder to say which games feel thin.

## Content audit 2026-12-14: still open after the first pass
- **P0-5 official changelogs not yet read:**
  - Genshin/HSR: HoYoLAB notices (a JSON API, needs a parser and a terms check).
  - GTA: Rockstar Newswire weekly (the page is rendered by JavaScript).
  - R6: Ubisoft news.
  - PUBG: follow "Read the full announcement here".
  - ARC 2.9.0 body; TF2 Smissmas; CS2 blog plus HLTV results.
  - Marvel Rivals: the balance post.
  - LoL: parse the whole of the 26.24 notes, not the first six changes.
  - VALORANT: the notes' opener (TPM/Secure Boot).
  - Done: Minecraft.net RSS and Hearthstone's dated article list.
- **Meta providers per genre (§4): founder approval needed per source.** METAsrc, MetaTFT, tactics.tools, HSReplay, wzstats, Game8, Prydwen, Overbuff, tier-list sites and poe.ninja are third-party commercial sites. Under SOURCES rules each needs permission or published terms that allow reuse. Next step: a one-page list of which ones publish an API or terms that allow it, for approval. Until then, Meta stays empty rather than showing off-topic items.
- **R1 (subjects at the source):** TFT and Marvel Rivals put unit and hero names outside headings, so their lines still lack subjects. The catch-up now drops those lines; reading the names from the page structure is next.
- **R4 counts and R5 series collapse ("Anastasya trailers (6 clips)"):** partly covered by the existing skeleton dedupe; the "(N clips)" label is not done.
- **P2 copy:** "N minutes away" next to "All caught up", the "expect the meta to shift" line, the share CTA once per session, and hotfix labels.

- **Waiting on Ubisoft: Siege named changes** (founder sending the permission request, 2026-12-16 6:29 PM). Today `ubisoft-r6-news` is headlines only (`titlesOnly`), because Ubisoft's Terms of Use §9 bar reproducing content without permission. If Ubisoft says yes: set `titlesOnly` to false for `ubisoft-r6-news` in `internal/catalog/catalog.json`, record the permission in docs/SOURCES.md, and the next build shows "Osa: Talon-8 Shield count 2 → 3"-style lines. If no: stays headlines + link.

## P2: refinement
| # | Item | Effort |
|---|---|---|
| P2-0 | **Blank popup after scrolling** (founder, 2026-12-15, v0.92 WoW Forever Catch Up): the "daily" hover popup stays drawn as an empty black box over the stories when you scroll down. Close or re-place hover popups on scroll; repaint the region they covered. | S |
| P2-1 | Build Lab data: CoD loadouts with attachments from more than one creator; WoW pickers filtered by armour type and primary stat (Warrior cloth, Mage Strength sword) | M |
| P2-2 | Text polish: "ELDEN RING ." spacing; Apex "time increased" names no weapon; ARC repeats "Our take:"; Story View "and…" cuts; filler "Reported by 2 sources" | S |
| P2-3 | Search suggestion chips aren't game-aware | S |
| P2-4 | WoW item icons missing; "Where it's from" truncated; legacy import labelled "World of Warcraft"; Creator builds tab empty | S |
| P2-5 | XP popover blank area; "Daily challenges 0 of 3" shows only 1 | S |
| P2-6 | The What's New badge count matches the list | S |
| P2-7 | Uniform empty-state rule across tabs (hide vs. link-out vs. "no list yet") | S |
| P2-8 | Boss fight balance after the founder plays it (boss HP, mana numbers) | S |
| P2-9 | CoD "Hunter:" trailing colon (not reproduced on current data; needs a screenshot) | S |
| P2-10 | **Game name on artwork headers** (QA v0.94.7-RC1/RC2, founder 2026-12-18: deferred, carry into the polish build, do not drop): a game with Steam header art shows only the art. DARK SOULS: REMASTERED's art reads "DARK SOULS" with "REMASTERED" small under it, so the page doesn't clearly name the edition. Show the catalog name with the art on every game; check every Top-30 header against the previous RC before shipping. | S |

- **Other languages** (founder request, 2026-12-14: "we need other language support as well"). Before building, agree on the scope:
  - App text: overlay, tray and settings strings, which today are hard-coded English. They would move to per-language tables, starting with the most-played languages (ES, PT-BR, DE, FR).
  - Content: briefings in the player's language. That means the sources' own localized feeds (Blizzard, Riot, Steam and others publish per locale), not machine translation, because a paid translation API would break the Cost Mandate.
  - Distillation: the buff/nerf and number rules are English patterns, so each language needs its own patterns and tests.
  - Marketing site and SEO pages per language.

## P3: future opportunities (approval required; do not build)
- Referral codes or tracking (sharing exists; the no-referral design is deliberate).
- Gaming Radar (Steam charts); leaderboards (wait on score verification).
- More catalog games: hold until the top 15 are excellent.
- New Tavern games or systems (feature freeze).
- A counted "how many players gave feedback" stat: needs a way to count submissions first (architecture and cost decision).
- Hold-to-channel boss "abilities" or classes beyond Space attack.
- Coming up from HoYoverse (Genshin, HSR) banners and version dates: needs a readable official feed or written permission (D29 check, 2026-12-16).
