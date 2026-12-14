# Requirements status — reconciled with Master Handoff v1.0

Governing: `docs/spec/master-handoff-v1.0.md`. Status meanings:
- **Implemented**: code exists and is covered by automated tests on Linux and/or a Windows cross-build. Not proof it works on a PC.
- **Verified**: observed working on real Windows with recorded evidence. **Nothing is Verified yet**: no Windows run has happened (P0 blocker).
- **Blocked**: needs a founder action.
- **Deferred**: intentionally later, per the handoff.

Last updated 2026-12-06 · build 0.4.0 (reproducible; SHA-256 in the test kit's `SHA256SUMS.txt`).

## 01 Founder mandate / P0
| Requirement | Status | Evidence / note |
|---|---|---|
| Inventory repo, reconcile master | Implemented | This file; PROGRESS.md M2.0 |
| Reproducible Windows build + test package | Implemented | `scripts/build.sh`, `scripts/make-testkit.sh`; two clean builds of one commit → identical SHA-256 (exact hash in the kit's `BUILD-INFO.txt`) |
| Run self-test + physical PC validation | **Blocked** | Needs a Windows PC: user-run kit, or folder access, or GitHub CI (founder authorization) |

## 02 Product experience
| Requirement | Status | Evidence / note |
|---|---|---|
| Learn games from OS/launcher metadata + launches; no credentials, no unrelated file scanning | Implemented | Steam/Epic/GOG/EA/Ubisoft/Rockstar/Battle.net/Riot/Xbox metadata, Windows game list, catalog (`internal/detect`, `cmd/afked/system_windows.go`); tests `detect_test.go` |
| No game-file inspection | Implemented | Engine-file and exe-version reads now **opt-in** (`deepDetection`, default off); test `TestPathOnlyDetectionWithoutFileInspection`, `TestWindowsGameListAndEngineHeuristics` |
| One top-right, non-focus-stealing briefing | Implemented | `WS_EX_NOACTIVATE`, `MA_NOACTIVATE`, `SW_SHOWNOACTIVATE`; self-test checks focus (not yet run) |
| Dismiss via × or Time to Play; Esc when focused | Implemented | layout hit tests; `WM_KEYDOWN` VK_ESCAPE |
| No gameplay inputs | Implemented | No input APIs used |
| Session: detected → shown → dismissed → ended; dedupe helpers; no reset on focus/refresh/monitor; manual reopen; close on exit | Implemented | `app_test.go` lifecycle tests; debounce 2 polls; 116 helper/launcher exes ignored; tray "Open latest briefing" |
| Fresh first; "All caught up. Time to play." only with fresh data | Implemented | `briefing.State`; `TestHonestFreshnessStates`, `TestFirstLaunchOfflineIsUnavailableNotCaughtUp` |
| Offline: honest cached age / unavailable | Implemented | "Saved 3h ago · Couldn't check for updates right now"; "Couldn't check for updates right now." |
| Global/per-game disable, pause, quit, position, size | Implemented | Tray: Pause, Quit, Settings › Position/Size; footer "Show this when I launch …"; `TestPauseClearAndReset`, `TestShowCheckboxIsReversibleAndKeepsBriefingOpen` |
| No mid-game notifications, auto-reopen or forced click | Implemented | Updates only while visible; no reopen code path |
| Fullscreen fallback at launch | Deferred | Not built; exclusive-fullscreen behaviour to be measured first (checklist D3) |

## 04–05 Design system & components
| Requirement | Status | Evidence / note |
|---|---|---|
| Shared semantic tokens for desktop + web | Implemented | `design-tokens/tokens.json` → `internal/layout/tokens_gen.go`, `site/tokens.css`; CI `tokengen -check` |
| Type 20/26, 15/21, 14/20, 12/16; 4 px base; 8 px cards/buttons; 12 px panel | Implemented | tokens + `theme.go` |
| Width 400 default, 320–480, 16 px inset, ≤ 80 % work area, DPI-aware | Implemented | `store.normalise`, `TestWidthBoundsRender`; per-monitor-v2 DPI |
| Fixed header (wordmark, game, elapsed, While You Were AFK…, ×), fixed footer Time to Play, single scrolling feed | Implemented | `layout.Build`; renders in `docs/design/` |
| Story card: 12 px padding, 8 px radius, category, headline, 1–3 line summary, source, age, expand inline, open original | Implemented | `layout.card`; http(s)-only link opening test |
| Optional licensed 64 px thumbnail | Deferred | Needs licensed imagery |
| States: cached, loading, fresh, empty, unavailable, long text, sponsored | Implemented | State tests; wrap/ellipsis tests |
| States: missing image, spoiler | Deferred | No images/spoiler sources yet |
| Keyboard focus & labels, WCAG AA, reduced motion, no autoplay, 44 px primary, 120–180 ms transitions | Partial | 44 px Time to Play; token colours pass AA; no animation at all; Esc. **Not yet:** Tab focus navigation, screen-reader labels (needs UI Automation) |
| Tray: Open latest briefing, Pause, Settings, Check for updates, Quit | Implemented | `cmd/afked/main_windows.go`; "Check for updates" honestly says updates arrive with the signed release |
| Settings: privacy, reset, accessibility, per-game | Implemented | Privacy…, Clear local data…, Reset settings…, Larger text, per-game |
| SVG wordmark, mono variants, ICO, favicon, social avatar, 16:9 template; icon 16/24/32/256 | **Waiting on brand kit** | Founder is sending the brand kit; building from it rather than inventing |
| Verify font/imagery rights | Implemented (desktop) | Segoe UI (system font, not redistributed). Site uses Inter (OFL) via Google Fonts; switch to self-hosted for the static release |

## Marketing website
| Requirement | Status | Evidence / note |
|---|---|---|
| Approved copy & sequence | Implemented | Design canvas "AFKed.ai landing page"; `site/project/Main.dc.html` |
| Tokens, 1120 px max, labelled fixtures, supported games + Windows requirements, no unsupported claims | **Next** | To align after the brand kit lands |
| Replace [DOWNLOAD LINK], [PRIVACY POLICY], [CONTACT] | Blocked | Founder: URLs, privacy policy, contact |

## 06 Content & local architecture
| Requirement | Status | Evidence / note |
|---|---|---|
| Priority order; distinguish official/opinion/rumor | Partial | Official-only source today, labelled OFFICIAL; ranking weights per spec; opinion/rumor labels arrive with such sources |
| Permitted official feeds + Steam News | Implemented | Steam News (official announcements only) |
| Evaluate Wowhead, Blizzard, Icy Veins, Maxroll… | Deferred to P2 | Needs written permission/terms review |
| Adapter registry: terms, fields, attribution, TTL, limits, kill switch | Implemented | `internal/sources/registry.go`, catalog `disabledSources`; `TestGuardKillSwitchBackoffAndCap` |
| Link to original, no full articles; dedupe by canonical URL/headline | Implemented | ≤ 260-char excerpts; `TestDedupeByCanonicalURL` |
| Local storage: games, sessions, prefs, cached stories, seen IDs, schedules; clear data | Implemented (JSON, "equivalent") | `internal/store`; published vs fetched tracked (Steam gives no updated time); Clear local data |
| Deterministic ranking, no model/paid AI | Implemented | `briefing.Score` |
| Bounded async fetches, conditional GET, jitter, backoff, cancellation, cache expiry; no heavy work during play | Implemented | 8 s timeout, ETag/Last-Modified, Guard backoff with jitter, ctx cancellation, 20 min TTL; `TestSteamConditionalGET` |
| Signed manifests/updates | Deferred to P3 | Needs signing + hosting |
| Cost guardrails documented | Implemented | `docs/COST-MODEL.md` |

## 07 Validation & CI
| Requirement | Status | Evidence / note |
|---|---|---|
| Manual self-test | Implemented, **not run** | `--selftest`; `testkit/RUN-SELFTEST.cmd` |
| CI on Windows runner with artifacts + SHA | Implemented, **blocked** | `.github/workflows/ci.yml`; needs founder-authorized private repo |
| Launcher launch/exit, multi-monitor, DPI, fullscreen modes, offline/malformed feeds, benchmarks | **Blocked** | `testkit/TEST-CHECKLIST.md` ready |
| No hidden telemetry, no admin runtime, safe uninstall, update rollback | Implemented (no telemetry, per-user install, uninstall); rollback deferred | Update mechanism not built yet |

## 08 Release
| Requirement | Status |
|---|---|
| Domain | Done: founder confirmed ownership of AFKed.ai (2026-12-06) |
| Trademark | Founder searched 2026-12-06: no existing mark found. Recommend professional clearance + filing before launch |
| Publisher identity | Hallum Investment Company LLC; Microsoft Store Company account in progress (founder) |
| Privacy policy, contact, source rights, signing, distribution | Blocked (founder) |
| Signed installer, checksums, staged updates | Checksums implemented; rest P3 |
| Sign-in, ads | Deferred (not in MVP) |

## Founder intelligence brief (2026-12-06) — status

| Requirement | Status | Evidence |
|---|---|---|
| The Big Picture | Implemented | `briefing.bigPicture`, preview |
| Game Updates (patches, buffs, nerfs) | Implemented | `intel.Classify`, `extractFacts`, `TestBuffNerfSemantics` |
| Meta Watch | Implemented (from meta/news sites + Reddit flair) | `TestClassifySections` |
| Community Buzz (Reddit) | Implemented; Discord/X blocked (access/paid API) | `TestRedditListing` |
| Funny & Viral | Implemented (Reddit clips/memes, creators) | `TestClassifySections` |
| Discoveries & Guides | Implemented | `TestClassifySections` |
| Events & Rewards (with end dates) | Implemented | `TestEventsEndAndExpire` |
| Developer Watch (announcements, dev responses) | Implemented | `TestRedditListing`, preview |
| Game Discovery | Implemented (local catalog tags) | `TestRecommend` |
| Per-game source profiles, expandable without code | Implemented (catalog data) | ADR 0008 |
| Verify, never fabricate | Implemented (verification labels; source text only; empty sections hidden) | `TestClusterVerifiesAcrossSources`, `TestEmptySectionsStayEmpty` |
| Remember last played, never repeat | Implemented (all merged IDs marked seen) | briefing tests |
| Fixed navigation order (Overview → Updates → Meta → Events → Guides → Videos → Community → More) | Implemented (v0.29.0) | `TestContextualCategories`, `TestMoreTabLast` |
| Intelligent tab indicators, read/unread per game, persisted | Implemented (v0.29.0); real-PC check pending (testkit L) | `indicators_test.go`, `TestViewedPersistsAcrossSessions` |
| Official publisher logos for non-Steam games | Implemented for 5 games (v0.28.1) | `TestBrandLogoExactEditionOnly`, header renders |
| Unknown games resolved on Steam; "Not the right game?"; installed games in My Games | Implemented (v0.30.0) | `TestUnknownGameResolvedOnSteam`, `TestFixGameRemembersIdentity`, `TestMyGamesShowsInstalled` |
| Usefulness feedback, reading time, UPDATED badges, scoring table (Product Evolution §1–4) + settings | Implemented (v0.31.0–v0.33.0) | `TestUpdatedStoriesAndFeedback`, `TestFeatureSettingsAndReset` |
| Detection across stores (EA app, Ubisoft, GOG, Xbox) | Verified in CI on real Windows (12 replays) | `selftest_scenarios_windows.go`, `TestOtherStoresLayouts` |
| Debug gate before every push; regression registry | Implemented (2026-12-08) | `scripts/predeploy.sh`, `docs/REGRESSIONS.md` |
| Screen-reader support (UI Automation / MSAA) | **Deferred**: needs a UIA provider for the self-drawn overlay; tooltips show on keyboard focus today | — |
| Verified on real Windows | **Pending** (v0.8.0 test kit) | — |

## v0.67.0 additions (2026-12-12)
| Requirement | Status | Evidence |
|---|---|---|
| AFKed XP: universal progression, local, can be switched off | Implemented | internal/xp tests (curve, caps, prestige, mastery, achievements, simulation); TestJourneyAndHeader |
| Build Lab: save, favorite, duplicate, compare, edit, import (previewed), share as code, link, file and image | Implemented | TestShareRoundTrip, TestLibrary, TestBuildLabFlow |
| WoW Retail talent calculator on permitted data (Blizzard Game Data API) | Implemented; real-Windows pass pending | TestRetailTalents, TestTalentCalculatorFlow; CI build: 40 specs, 2,895 nodes |
| WoW Classic and Forever talent trees | Blocked: no permitted data source | Text-only tool in place |
| Personality Engine V2 footer and share copy; +50 share XP once per local day | Implemented; real-Windows clipboard pass pending | TestFooterPersonality, TestShareXPDaily |

## AFK Arcade (founder handoff, 2026-12-13)
| Requirement | Status | Evidence |
|---|---|---|
| Arcade tab (controller icon); landing: level + XP bar, Daily Sweat, game cards, personal bests, recent unlocks | Implemented | layout:TestArcadeLanding |
| Don't Stand in the Fire (replaced by the Endless Raid in v0.79.0, below) | Implemented; real-Windows pass pending | arcade:TestRaidFair, TestRaidDodgeable; layout:TestArcadeRuns |
| Skill Issue (30 s ranked seed, stats, 100/−25/streak cap, ≥0, tiers) | Implemented; real-Windows pass pending | arcade:TestAimScoring |
| Loot Goblin (6 rarities, drag, rotate, replace, 60 s, value scoring, daily seed) | Implemented; real-Windows pass pending | arcade:TestLootBag; layout:TestArcadeRuns |
| Name That NPC (5 × 3 clues, 100/75/50, one daily answer, verified bank only) | Engine implemented; **blocked** on founder question review (79 drafts) | arcade:TestTriviaVerifiedOnly, TestShippedBanksAreDrafts |
| Flight Path Trivia (founder add-on: a timed multiple-choice quiz for while you're on a flight path) | Implemented; **blocked** on review (58 drafts) | arcade:TestQuizFlight; layout:TestArcadeTrivia |
| Trivia multiple choice, really hard (founder) | Implemented | arcade:TestTriviaVerifiedOnly, TestShippedBanksAreDrafts |
| 500 verified NPC questions | **Deferred**: 79 drafts so far; each needs a human reviewer | banks/wow-forever-npc.json |
| Global leaderboards, anti-cheat, identity | **Blocked**: founder approval (spend, account, personal data); designed + costed | docs/proposals/ARCADE-LEADERBOARDS.md |
| XP integration (configurable values, 300 cap, anti-farm) | Implemented | xp:TestArcadeXP |
| Achievements and cosmetics | Implemented (28 achievements, 14 cosmetics) | xp:TestAchievements, layout:TestEveryItemShows |
| Daily Sweat (UTC rotation, streak, +100 XP) | Implemented | arcade:TestRecordsAndSweat |
| Share score (text + picture) | Implemented; clipboard/picture real-Windows pass pending | layout:TestArcadeRuns |
| Offline practice; no game interference; pause on focus loss/minimize | Implemented; real-Windows pass pending | overlay/arcade_windows.go |
| Arcade analytics | Deferred (no reporting off the PC without founder approval) | — |

## Don't Stand in the Fire: Endless Raid (founder spec, 2026-12-13)
| Requirement | Status | Evidence |
|---|---|---|
| 20 encounters in fixed order, Don't Stand in the Fire first, Everything Is on Fire last; each a primary mechanic + abilities (spec §4) | Implemented (Phases 1–2); real-Windows pass pending | arcade:TestRaidTiers, TestRaidFair |
| Infinite raid tiers, names, scaling (speed, damage, potions, warnings) with soft caps; abilities unlock at tiers 3/5/8/11; procedural combinations from tier 16 (§5–6) | Implemented | arcade:TestRaidTiers, TestRaidEndless |
| Continuous enemy spawns with warnings, never on the player, capped counts (§7) | Implemented | arcade:TestRaidFair |
| Durations: 10 s encounters, 18 s final, 2.5 s warning, ≈4 min tier (§8) | Implemented (constants in raid.go) | arcade/raid.go |
| 100 HP, portrait, bar colours, heartbeat < 10%, red flash / green glow, brief immunity (§9) | Implemented | layout:TestArcadeRuns |
| Potions 25 HP, greater 50 HP (15%), expiry, fewer by tier, never above max (§10) | Implemented | arcade:TestRaidEndless |
| Ranked Gauntlet (daily seed, standardized, replayable) and Practice Arena (reached encounters, unlimited retries, own records, never ranked) (§3) | Implemented | arcade:TestRaidFair; layout:TestArcadeRuns |
| Raid camp between tiers (+25 HP) (§16, basic) | Implemented | arcade:TestRaidEndless |
| Raid warnings and new-ability announcements, clear of active hazards (§20) | Implemented | layout:TestArcadeRuns |
| YOU WIPED., death lines, results, Pull Again, Practice Mechanic (§24) | Implemented (no level/equipment/rank rows until Adventure and leaderboards) | layout:TestArcadeRuns |
| Achievements (§23) except World First | Implemented (18) | xp:TestArcadeXP |
| Endless Adventure: character level (infinite), XP, an upgrade choice every second level from the spec's 16-upgrade pool with rank limits (§11) | Implemented (v0.80.0); real-Windows pass pending | arcade:TestHeroGear |
| Loot: 30% per encounter, guaranteed on a tier clear; six slots; eleven stats; item levels with no maximum; the spec's rarity table, Legendary the top (§12–13) | Implemented | arcade:TestLootTable, TestAdventure |
| The ten Legendaries with their effects; loot beam and announcement; collection; no invulnerability combos (§14) | Implemented (no sound: AFKed plays none yet) | arcade:TestLegendaryEffects |
| Character screen: slots, stats, recent loot, rarity, item level, compare, effects; Equip, Favorite, Salvage; quick-equip recommendation that can be turned off; never mid-fight (§15) | Implemented | layout:TestAdventureScreens |
| Raid camp: RAID CLEARED, guaranteed potion and gear, upgrade choice, stats, next tier, Continue, save and return (§16) | Implemented | layout:TestAdventureScreens |
| Three separate progressions shown apart: AFKed level, raider level, raid tier (§17) | Implemented | layout:TestAdventureScreens |
| Save and resume: character, gear, bag, upgrades and the tier checkpoint saved locally; loot saved as it drops; no rerolls (§18) | Implemented (resumes at the tier's checkpoint, not mid-tier) | arcade:TestAdventure |
| Global leaderboards, World First (§19) | **Blocked**: founder approval (score server) | docs/proposals/ARCADE-LEADERBOARDS.md |
| Audio, balancing, multi-hour endurance (§30 Phase 5) | Deferred | — |
| Original names and shapes only; no Blizzard boss names or art (§29) | Implemented (encounter names are AFKed's own) | arcade/raid_encounters.go |

## The Tavern (founder handoff, 2026-12-13)
| Requirement | Status | Evidence |
|---|---|---|
| Side Quests rename; The Tavern for WoW Forever; tankard icon; reusable theme config | Implemented | layout:TestTavern; arcade/themes.go |
| A WoW-only Tavern tab on the WoW Forever briefing (founder) | Implemented | layout:TestTavern |
| Tavern header (streak, quest, best, XP to earn), gold and amber, hearth glow, Back to Azeroth | Implemented | layout:TestTavern |
| Loremaster Trivia: four choices, shuffled, explanations, no repeats in a session, accuracy, XP | Implemented; 537 questions approved by the founder 2026-12-13 | arcade:TestQuizFlight, TestNoRepeatedTrivia |
| 1,000+ questions incl. Forever-exclusive | **Deferred**: 538 drafts; Forever-exclusive facts need a verified source | banks/wow-forever-flight.json |
| Name That NPC: portrait/image | **Deferred**: an original mystery silhouette until licensed NPC art exists | — |
| Name That NPC: four names, location and description after answering, rising difficulty | Implemented | arcade:TestTriviaVerifiedOnly |
| Today's Tavern Quest: same for all, UTC reset, streak, bonus XP, ranked vs practice | Implemented (ranking display needs leaderboards) | arcade:TestTavernQuest; xp:TestTavernXP |
| Hall of Legends with validated scores | **Blocked**: founder approval of the score server; personal bests and accuracy shown | docs/proposals/ARCADE-LEADERBOARDS.md |
| Tavern titles (10) | 9 implemented; Tavern Legend blocked on leaderboards | xp:TestTavernXP |
| Guess the Loot, Lost in Azeroth, Name That Spell | Deferred (future expansion) | — |

## Obie's v0.79.0 beta audit (2026-12-14): the 9 news rules
| Requirement | Status | Evidence |
|---|---|---|
| Rule 9: every news fix in the shared pipeline (one relevance step, one clean-up pass) for all games and surfaces | Implemented | layout:TestNewsRulesEverySurface; sources:TestBO7TitleScope |
| Rules 3–5: balance lines name their subject with numbers, no prefixes/timestamps/typos, Catch Up rows state the change | Implemented | layout:TestNewsRulesEverySurface; briefing:TestCatchUpRowsStateSomething; layout:TestPatchCardWholeLines |
| Rule 1: leaks/disputed below confirmed; never established | Implemented | briefing:TestLeaksRankLast |
| Rule 8: right game/edition only (CoD titles, RS3, comparisons, communities) | Implemented | sources:TestOSRSNoRS3, TestLeaksAndComparisons; catalog:TestCommunitiesOwnGameOnly |
| Honest states: checking resolves, failed checks and empty sources say so | Implemented | app:TestCheckingAlwaysResolves; layout:TestHeaderNeverFalselyChecking, TestEmptyCatchUpExplains, TestWatchEmptyExplains, TestMetaOnlyMeta |
| Cold load ≤ 2.5 s with progress | Decided (founder, 2026-12-14): no prefetch, only the game you're in ("dont want lots of API calls"). Progress shows from the first frame | app:TestFirstOpenShowsProgress |
| Build Lab audit items (focus, loadouts, class gear, talents, compare/share/import, stats, enchants) | Implemented; item icons and BiS enchant data depend on the weekly data jobs | layout:TestLabFieldFocus and the 2026-12-14 rows in REGRESSIONS.md |
| FC 25 install shows FC 27 news | Deferred: product decision | — |

## The Tavern UI/UX Redesign (founder, 2026-12-14)
| Requirement | Status | Evidence |
|---|---|---|
| New hierarchy, one global XP bar, works at the overlay's sizes | Implemented; real-Windows scaling pending | layout:TestTavernHierarchy |
| Gameplay in one or two clicks; mode picker; Quick Play | Implemented | layout:TestTavernTwoClicks |
| Endless Adventure featured; returning players resume | Implemented | layout:TestTavernAdventure |
| Daily quest states, no repeat claims | Implemented | layout:TestTavernQuestStates |
| Achievements as recognizable badges | Implemented | layout:TestTavernBadges |
| No fictional leaderboards | Implemented | layout:TestTavernNoFictionalBoards |
| Reusable for every game | Implemented | layout:TestSideQuestsSameLayout |
| Original, bundled, lightweight artwork | Implemented (ADR 0031) | internal/art, tools/artgen |

## Founder audit v0.81.1 (2026-12-14)
| Acceptance | Status | Evidence |
|---|---|---|
| 1. 6-attachment build round-trips; card shows all 6 | Implemented | layout:TestCoDCodeRoundTrip |
| 2. XM4 selectable by click and Enter; pool covers current-title guns | Implemented | layout:TestWeaponPickByClickAndEnter |
| 3. Living Bomb standing still fails with HP loss | Implemented | arcade:TestPracticeCanFail |
| 4. No MW4 strings unless announced | Not a defect: MW4 released 2026-10-23 (Activision); per-title filtering applies to every edition game | — |
| 5. No unique item twice | Implemented | buildlab:TestNoItemTwice, layout:TestUniqueByHand |
| 6. One stat row per stat | Implemented | buildlab:TestOneRowPerStat |
| 7. Unsaved changes ask before opening | Implemented | layout:TestOpenAsksWhenUnsaved |
| 8. Compare XP once per pair per day | Implemented (once per pair, ever) | app:TestCompareXPOncePerPair |
| 9. "honkai star rail" matches; zero label names the query | Implemented | layout:TestSearchIgnoresPunctuation |
| 10. Chip polarity; rows have a body | Implemented for Buff/Nerf rows (other rows keep their stated line by earlier decisions) | briefing:TestChipPolarity |
| 11. Compact pill restores AFKed | Implemented | overlay:TestRestClickOpensAFKed |
| 12. Watch empty → widen or hide | Partly: 5 verified channels added; 6 games still link out | — |
