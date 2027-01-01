# Learned rules

Every beta finding becomes a general rule that applies to every game. Each rule has a check in the quality gate (`internal/quality`, run by `cmd/qualitygate`). The founder's north star (2026-12-15): "build a system that writes good briefings for any game, any patch, any day… Stop one-off fixes."

**How a finding becomes a rule:**
1. Name the class of defect, not the game. "LoL showed 3/3" becomes "counts come from parsed rows and match the source's totals".
2. Write the rule here with an ID.
3. Add a check for it in `internal/quality/quality.go` (rule constant + `Rules` entry).
4. Fix the cause in the code, once, for every game.
5. Run the gate and record the before → after counts.
6. List at least 3 games the tester didn't report that the fix changed. That is the proof the fix generalized.
7. Fixes are scored **generalized** (the class is gone across the catalog) or **one-off** (only the reported game changed).

**Running the gate:**
- In CI: `go run ./cmd/qualitygate -live` fetches every catalog game. It runs on `rc/*` and `main`, and releases wait for it.
- Locally: `go run ./cmd/qualitygate -cache <AFKed cache folder>` replays a player's cache.
- Reports go to `docs/quality/report.md` and `report.json`.
- `docs/quality/baseline.json`:
  - Rules in `zero` must stay at 0.
  - Rules with a `max` may only go down. `-update` lowers `max` and refuses to raise it.
- Reports: `docs/quality/v0.91.0-report.md` is the v0.91.0 code on the founder's Dec 15 cache, as found. `v0.92.0-report.md` is the same cache after this release.

## R1. Only gameplay fills the card, its first row and Your Next Move

**Found:**
- B03, B21, B33, B34, B39, B43, B44, B49, B61, B62, B66, B68 (v0.72 → v0.91).
- Promos, trailers, events, esports and headlines took the 30-second card and Next Move. Examples: GTA's free car, Fortnite's Winterfest, "Join Fortnite Shatters Records", Apex's trailer, Roblox codes, PUBG's PGC.

**Rule:**
- Every item gets a type: `intel.TypeOf`, one classifier for the whole app. The types are balance, content, event, esports, store, trailer, video or news.
- Only balance and content (`briefing.Gameplay`) may be a card row (`cardOK`, `quietOK`, `patchRow`) or a Next Move (`addMove`).
- A news-typed story counts as gameplay when the engine filed it as an update or meta guide with parsed changes or groups.
- With no gameplay item, the card hides and Catch Up says "No balance changes since you last played."
- Events, esports, store and videos keep their own tabs. The game's topic module (XP events, guides) still shows them.

**How the type is decided:**
- In order: video → trailer → esports → store (unless the title also names a balance or content change) → balance → strong content ("new … map/mode/class", "Season N", expansion) → event → weak content ("is live", "out now") → the source's patch tag → news.
- News about a patch ("Patch 12.2 Delayed", "patch 2.51 writes modders into the credits") isn't patch notes.

**Checks:** `R1.card-gameplay`, `R1.move-gameplay`, `R1.move-verb` (all must stay 0).

**Evidence (58 games, founder cache Dec 15):**

| Check | v0.91.0 | v0.92.0 |
|---|---|---|
| `R1.card-gameplay` | 38 findings on 27 games | 0 |
| `R1.move-gameplay` | 6 findings on 6 games | 0 |

**Generalized.** Games the tester didn't report that it fixed: Terraria, Destiny 2, Cyberpunk 2077, ELDEN RING, Warhammer 40,000: Darktide, Street Fighter 6, THE FINALS, DayZ, Monster Hunter Wilds, ARK: Survival Ascended, FINAL FANTASY XIV Online, Skyrim Special Edition, Dota 2, Dead by Daylight, Warframe.

**Tests:**
- `internal/intel:TestTypeOf`: 21 reported cases plus 6 from unreported games (Rocket League, Tarkov, World of Tanks, Dota 2 TI, Valheim, Stardew).
- `internal/layout:TestNoGameplaySaysSo`.
- `internal/quality:TestRulesDetect`.

**Amended v0.93 (v0.92 QA, 2026-12-15: "the gate says class 1 = 0; reconcile it with the UI").**
- **The gate now reads what the player reads.** It splits the rendered Catch Up screen into its blocks and checks every story in each one (`quality.CheckCatchUp`).
  - Before, it checked only the card's rows, while trailers and promos sat in Don't Miss Out and the topic module.
  - `-state` replays a player's own `state.json`. The gate used to build a fresh profile only, so it never saw what a returning player sees.
- **Block rules:**
  - Card: gameplay.
  - Next Move: gameplay, or a meta pick (best build, tier list), never a collection guide.
  - Don't Miss Out: a time-bound opportunity with a known future end, never a trailer, guide, platform news or esports. "End date not stated" is news (F12).
  - Topic module: no trailers, videos, store or platform posts.
- **New types:**
  - guide ("Table of contents: All … buffs", how-tos);
  - platform (creator monetisation, developer tooling);
  - TV, film, books and merch are news.
- **Pro esports** (PGC, PGS, EWC, FNCS, ALGS…) is never filed as an Event. A tournament players can join still is.
- **Store needs a selling word:** a cosmetic word alone doesn't make a store post. Rust's monthly update "Skin Deep" isn't a sale.
- **Evidence (founder's cache and state, 58 games):** every R1 check is at 0. `internal/quality:TestGateSeesWhatTheTesterSaw` runs the tester's six v0.92 screens: Roblox ad revenue, PUBG PGC, PoE2 table of contents (card and Next Move), Valorant trailer, OW2 trailer.

**v0.93.4 amendment (founder, 2026-12-15, RB-1):** "While you were AFK" always shows up to three rows. Gameplay rows come first. When fewer than three are new, the block fills with the top other stories (`briefing.TopRows`): news, events and content, labelled for what they are ("News", "Event", "New content"). Trailers, videos, store posts, esports, platform posts, guides (tables of contents) and TikTok/meme/drama asides are never top rows (`briefing.TopRowOK`). The gate checks fallback rows against TopRowOK and gameplay rows against Gameplay (`quality.CheckCatchUpTop`).

**v0.93.5 amendment (QA v0.93.4 RC1, B03/B66):** a top row must be about the game: no press filler, opinion or search bait (`reFluff`: "Shatters Records", "release countdown", "Players Are Realizing"), no developer-platform notices (DevForum, API, "Sunsetting"), and a post that isn't the developer's own must name the game in its headline. When nothing else qualifies, videos that name the game (or that the developer posted) fill the block last (`TopRowLastResort`); trailers, TikToks and drama never do. Press filler is also kept out of gameplay rows (`catchOK`). Generalized: Fortnite, PoE2, Roblox, Minecraft, Diablo IV.

## R2. Meta is never silently empty

**Found:** B37, B38. Meta was empty on 18 of the top 30; OW2's Meta showed a Battle.net recap.

**Rule:**
- Each game has a meta source registry: primary (stats API or tier site), secondary (guide sites), and a fallback.
- The fallback is the biggest movers from the latest parsed patch plus ranked creator guides, labelled as such.
- Account recaps are never Meta (`intel.Classify`).

**Check:** `R2.meta-coverage` (Meta shows "No meta content").

**v0.93.2 amendment (adaptive menus):** the check finds the meta page by its route, whatever the menu calls it ("Meta Decks", "Builds & Talents"). A game whose menu has no meta page (capability N: Minecraft, GTA V, Roblox) has nothing to cover, as the adaptive-menus spec's R2 says ("Meta is never forced"). Founder cache replay: 28 games with an empty meta page (was 44 of 58 by the old "Meta" label).

**Status:** not fixed yet. 44 of 58 games have an empty Meta in the cache replay. Approved sources: deadlock-api (Deadlock) and tarkov.dev (Tarkov), founder 2026-12-15. Next release.

## R3. Patch changes are parsed rows, checked against the source

**Found:** B15, B16, B17, B18, B35, B36, B42, B45, B60, B67, B74.
- LoL "3 buffs · 3 nerfs" (the real count was 8/8).
- Hearthstone headings read as buffs ("Minion Updates: Old", "Dev Comment").
- TFT −22% under ▲.
- "First draw time increased" with no weapon named.
- PoE2 "Buff: Table of contents".

**Rule:**
- Changes are `{unit, stat, before, after, direction}`.
- Direction comes from the numbers, not the heading.
- Every change names its unit.
- Counts come from the rows and are checked against any totals the source states.
- A heading is never a change.

**Checks:** `R3.heading-as-change`, `R3.card-unit-number`.

**Status:**
- Headings: 8 findings on 2 games (Hearthstone; Stardew "Read the full announcement here"). Not fixed yet.
- Card numbers: 4 findings on 3 games.

## R4. Freshness comes from publish dates; counts come from what's shown

**Found:** B22, B30, B48, B57, B59, B66, B72, B73.
- CS2 and R6 "latest patch" wasn't the newest post.
- "N new" was shown with no rows.
- Events that had already happened were still shown as coming up.
- A hotfix was labelled as a patch.
- Tabs came and went between loads.

**Rule:**
- The publish date comes from the source, not the fetch time.
- Latest = the newest balance-typed item.
- Hotfixes are labelled as hotfixes.
- Event copy expires after its end date, or a few days after a "starts tomorrow" post.
- The header count matches the rendered rows, or the "no balance changes" line says why there are none.

**Checks:** `R4.latest-patch`, `R4.expired-event`, `R4.count-without-rows`.

**Amended v0.93: typed states and expiry everywhere (B81, B29, B84).**
- When the card has no rows, Catch Up says one typed state (`briefing.QuietState`):
  - new content, named ("New: HSR Version 4.8 … Special Program");
  - new from the developers (an official post AFKed can't type, e.g. Rust's "Skin Deep");
  - "No balance changes since you last played" only when none of that exists;
  - "Couldn't check" when the check failed.
- **A read season still shows.** With nothing new that's gameplay, the card shows the current patch or season as "Latest · date", even if read. Example: CoD on the founder's profile.
- **Expiry runs when the briefing is built** (`briefing.Expired`), so no tab shows a past event. Before, only the card checked. A gameplay post that merely mentions a past date stays.
- **Date forms and stale words:** "the 16th of November" and "until…" are read as dates. A headline over two days old drops "Today!" and "Tomorrow!".
- **Feeds that reject HTTP/2** (Minecraft.net, every fetch since v0.89) are asked again over HTTP/1.1.
- **Evidence (founder's cache and state):** expired 8 → 0; count without rows 7 → 0.

**Status:** 3, 16 and 6 findings respectively. Not fixed yet.

## R5. A briefing is about its own game and edition

**Found:** B24, B32, B54, B56, B65.
- WoW Classic showed WoW Forever and Midnight.
- Cities: Skylines showed a Cities: Skylines II free weekend.
- RE4 showed Requiem.
- Fallout 4 showed Fallout Shelter.

**Rule:**
- Each entry has a franchise, an edition, aliases and excluded siblings (`sources.GameTermsForKey`).
- The first game a headline names is its subject. A headline that names a sibling before this game is about the sibling.
- A headline that names no game is about what its body (summary start and highlights) names.
- Siblings apply to official and edition feeds too.

**Check:** `R5.wrong-game` (must stay 0).

**Amended v0.93: symmetric, from data (B01 regressed in v0.92).**
- `bnet-wow` (retail) is a default edition and had no guard at all. A base key now uses the edition named like the game.
- Each edition lists its own anchors (name, aliases, include: Forever adds Undermine and Reals). Every other edition's anchors are its siblings automatically, and the base game's own names never are.
- **Game siblings are symmetric too:** if A lists B, B gets A.
- **Matching:**
  - Phrases match across punctuation ("WoW: Forever").
  - Own names and sibling names are tagged in one longest-first pass, so "Slay the Spire 2" is StS2's own name, not StS1 plus "2".
- The app and the gate share one function (`sources.LeadsWithSibling`).
- **Fixtures:** `internal/sources:TestEditionGuardBothWays` (retail↔Forever↔Classic, Cities: Skylines↔II, StS↔StS2, both directions).

**Evidence:** v0.91.0 had 4 findings on 3 games (RE4, Fallout 4, MH World); v0.92.0 has 0.

**Generalized.** Unreported games it fixed: Fallout 4 and Monster Hunter: World as reported in this form, plus Resident Evil 4's multi-game Switch 2 trailer posts.

**Tests:**
- `internal/sources:TestClassicEdition`.
- `internal/layout:TestSlayTheSpire2IsItsOwnGame`.
- `internal/quality:TestRulesDetect`.

## R6. The card summarizes; nothing is said twice

**Found:** B46, B69.
- The card repeated tab lines word for word (LoL, Dota, TFT, DbD).
- Deadlock printed the same sentence twice.

**Rule:**
- The card is at most 3 named gameplay changes with numbers, written from parsed rows, never copied.
- No sentence appears twice on a screen.

**Checks:** `R6.card-copies-tab`, `R6.duplicate-sentence` (the second must stay 0).

**Evidence:** `R6.card-copies-tab` went from 40 findings (27 games) to 20 (17 games), as a side effect of R1. Not fixed yet.

**Amended v0.93 (RC9, B85):**
- Every shown field is HTML-decoded once when the briefing is built, the YouTube list included.
- A name repeated at the start of a change ("Chathoa Chathoa") is said once.
- **New check:** `R6.html-entity` (must stay 0). On the founder's profile it went from 7 to 0.

## R7. One failure never ends AFKed; a briefing opens fast

**Found:** B27, B51, B53, B63, B64, B76, B77.
- AFKed exited silently with an empty crash.log.
- WoW Classic took 7.4 s to open cold.

**Rule:**
- Every goroutine starts through `safe.Go`, and every window procedure recovers.
- A recovered panic is written to crash.log and afked.log with the last action.
- A run that didn't shut down gets Windows' own Application Error record (faulting module and exception code) copied into crash.log at the next start.
- A player's briefing shows its words after at most 2 s (`FeedFetcher.LoadBudget`). Slow sources and pictures fill in place.

**Check:** none in the gate yet. It needs the real-Windows self-test, so `TESTING.md` records its evidence.

**Tests:**
- `internal/safe:TestPanicIsRecovered`.
- `internal/sources:TestLoadBudget`.


## R8. Another numbered game of the series is another game (v0.93.5, QA v0.93.4 RC5)
A headline that names the game's series with a different number ("Diablo V" in Diablo III, "The Elder Scrolls VI" in Oblivion Remastered) is about another game and never reaches the briefing. Versions ("3.27", "1.6") are not numbers of a game. **Check:** `sources.OtherInstallment`, applied with the sibling guard in `briefing.Build`. Generalized: any catalog game whose name ends in a number.

## R9. Every change names what changed (v0.93.6, QA v0.93.4 B15–B18)
A ▲/▼ change shows the thing that changed (champion, agent, weapon, class) and, for an ability change, the ability: "Akshan, Q - Avengerang: Damage 8/16/24 ⇒ 12/21/30". Patch notes put those names in headings, so highlight extraction carries the heading path (thing › part, from the h1–h6 levels; ability headings like "Q - Icathian Rain" count). Never shown as a change: equal numbers ("45% → 45%"), tallies ("Over 250 items buffed", "Paladin (3 changes)" now names the first two and "N more"), links to other articles ("Related Articles: Warden buffs … coming soon"), or a line that starts with the stat ("First draw time increased"). **Check:** `R9.change-named` (zero), `briefing.ChangeLineOK`, `sources.changeLineOK`, `sources.TestChangeLinesNameThingAndPart`. Generalized: LoL, VALORANT, Apex, WoW Forever, TFT, any game whose notes use headings.

## R10. The latest update comes first (founder, 2026-12-16)
On every game, the first block under the Discover header is "Latest patch · <date>" with the update's name and its named changes (numbers first), above Coming up and "While you were AFK", even when the update is older than the last session. The update is the briefing's latest patch, else the newest post that is an update of the game (`Briefing.TopPatch`; the same day, the post naming more sized changes wins). Lines that name nothing ("Some stealth"), tallies, links ("Read the full announcement here") and comment labels never show there. **Check:** `R10.update-first` (zero), `layout.TestUpdateFirst`. Generalized: every catalog game with an update post (19 tested).

## R11. Simple menus; every page matches its name (founder, 2026-12-16)
A game's menu is Discover, at most four of its own destinations (Mods/Add-ons always kept; optimize, esports, maps, building, economy, guides, farming, strats and ranked given up first, in that order) and its Patch Notes; a game's own Side Quests may follow. Watch, Community and Toolkit aren't tabs (D28): Worth Watching and community links live on Discover, Toolkit is a header icon, and their pages stay reachable. No chip row repeats the tabs. A topic page shows only stories whose headline is about it (never the game's own name as a match word), Mods/Add-ons open with the game's mod sites (CurseForge, Modrinth), and an Events page filled by the game's season and holiday posts. **Check:** `layout.TestEveryMenuRouteOnce` (≤6 tabs), `layout.TestAddonsOpenWithCurseForge`.

## R12. The top says the update in the notes' own words; fill a tab or hide it (QA v0.93.8, founder 2026-12-16)
Shown on LoL, TFT, VALORANT, Diablo IV, Marvel Rivals, CoD, GTA V, Battlefield 6 (8 games: generalized). The top card's lines are the notes' own change lines with the subject, the ability or stat and both values ("Akshan, E - Heroic Swing: Damage 8 → 12", "Warden: Fire rate 6.5 → 7 rounds per second", "Captain America: Living Legend Shield Value 350 → 300"), one per subject first; a capitals category ("ALL PLATFORMS", "VANGUARD") is never the subject; the same change is never said twice. Of two posts for one update, the one naming more changes leads (balance post over fixes post); a living notes page is dated by its newest build. With no patch notes, the developer's newest live-content post from the last three weeks leads as "Latest update" ("Read more"); with nothing, the card says "No patch feed for <game> yet", caught up or not. After a successful check, a menu destination nothing fills (stories, the developer's posts, creator videos on the topic, mod sites) is hidden; a reset page shows only reset/vault/affix/holiday stories; Patch Notes lists no videos. An event with no stated end stays "Live" in Coming up only while the developer's posts from the last week still name it. **Check:** `briefing.TestOldNewLines`, `TestOldNewLinesVerbFirst`, `TestTopPatchPrefersTheChanges`, `TestTopPatchLiveServiceUpdate`, `TestPatchDateFromBuilds`, `TestComingUpLiveWhileStillNamed`, `layout.TestNoEmptyTabs`, `TestNoPatchFeedSaid`; quality gate R10 now also requires the card when no source has one.

## R13. Replays use the player's whole state; filters never empty the game (QA v0.93.9, founder 2026-12-16)
Shown on CoD, Fortnite, Minecraft, PoE2, Roblox, LoL, VALORANT, WoW (8 games: generalized). Every replay (quality gate, renders, proofs) applies the player's own state, including a hub's title choice; a card shown in a replay that the player's screen doesn't show is a false claim. A title choice filters news and videos only: patch notes, updates and meta stay. Topic and events pages show only what their label says: a mode page names its mode; events pages never list patch notes; viral/TikTok/drama/cover/record-count/dev-platform posts (`briefing.Junk`) are on no page. Coming up never lists referrals, FAQs, sales or streams. Video lists keep only informative, current (≤14 days; ≤6 weeks for a season guide), English, non-esports videos, each once; Watch is a fixed button on every game. **Check:** the R13 rows in `docs/REGRESSIONS.md`.

## R14. Fix the class, prove it on the real page (QA v0.94.0, founder 2026-12-16)
Shown on TFT, VALORANT, Fortnite, PUBG, Diablo IV, Roblox, WoW, PoE2 (8 games: generalized). A fix is made for the rule, not the game QA named: the "No balance changes" line never sits under any latest-update card (D4 was fixed, TFT/VAL/FN/PUBG were not). A parser change is tested on the real page's HTML (read on the founder's PC), not a guessed structure: TFT names its traits and units in a list item that holds the changes; the WoW site's card link is empty. Nothing for developers (DevForum) reaches a player's briefing. A run that ends without shutting down leaves its last action on disk, and native crashes are reported to Windows. **Check:** the R14 rows in `docs/REGRESSIONS.md`.

## R15. Shared code: compare every game; judge a change by its own words (QA v0.94.5, founder 2026-12-17)
Shown on WoW Forever, CoD, Marvel Rivals, VALORANT, Battlefield 6 (5 games: generalized).
- **Living posts:** a site that rewrites one post at the same address (Blizzard's daily hotfixes) shows only its newest copy, whatever order the copies arrive in (`briefing.LivingPostKey`).
- **Notes headings:** an all-caps heading run into a change ("VANGUARD, Captain America:", "PERKS, Hunter:", "ALL PLATFORMS, Warden:") is never its subject. A "Verb X from a to b" change names X ("Captain America: Sentinel Strike shield throw damage 45 → 50"). The Discover buffs and nerfs row shows one change a line.
- **Title choice:** with a title chosen, the top card is that title's own patch or a plain "No <title> patch notes", and the Patch Notes tab keeps every title's notes (D27).
- **Tabs:** a row that does not fit uses short tab names first ("Raids" for "Raids & Dungeons"); if it still does not fit, Patch Notes moves next to Discover. Patch Notes never scrolls out of view.
- **Patches:** an update named by its version ("GAME UPDATE 2.1.3.0") is a patch even without the source's patch tag.
- **Tab stability (founder, 2026-12-17, option c):** tabs fill from 30 days of videos, and a tab that had something stays 7 days after its content goes; its page says "Nothing new on …" with its links. A tab never flickers between two passes on data churn alone.
- **One post, one item:** copies of a post (the same post number across daily slugs and addresses, or the same headline the same day) become one item: the newest version, the richest copy's notes, and the ID the player has seen.
- **Press sentences are not changes or facts:** a change's subject never contains a reporting or relative clause ("claims", "who", "according to", "forums"). A press story's quotes and reported speech are never its facts or highlights, so they never become a catch-up line, a module line or a change; the story shows by its headline. This is filtered where facts are made (`intel.ReportedSpeech`), not where one screen shows them (the lesson of RC3).
- **Developer lines fill tabs:** a line of the developer's own non-patch post from the last 30 days, led by a tab's name, fills that tab (CS2 Premier). Press stories and passing mentions don't.
- **Replays use the screen's own input:** the app logs each game's tab line when it changes and title-choice changes, and saves what a shown briefing was built from (`shown/<game>.json`). A before/after claim names the data it was run on.
- **Process:** before a release, every cached game is rendered with the founder's state before and after and compared line by line. A release candidate ships only after the QA bot's pre-ship screenshot pass (ACCEPTANCE_RULES.md).

**Check:**
- `R9.change-named` now also fails a line led by an all-caps heading.
- `R4.latest-patch` covers the BF6 case.
- The R15 rows in `docs/REGRESSIONS.md`.

## R16. A game is never a blank page; search never hides or contradicts the game you typed (QA v0.94.7-RC1, 2026-12-18)
Shown on DARK SOULS: REMASTERED, Titanfall 2, Sekiro, Celeste, Slay the Spire, Battlefield 1 (6 games: generalized; five were unreported). A game whose sources answered shows its latest posts, dated and labelled as the archive: when nothing qualifies in three years it reaches back up to ten, to the game's own posts only (its patches, posts that name it; never a developer's next game). When every post was about other games, it says so. A date over ~10 months old shows its year (ten latest-patch cards read like this week's). When its last patch post is over a year old, the latest-update card says when it was, not "No patch feed". Search: the open game is listed when the query asks for it (Discover games dropped DARK SOULS III), and the game row is the answer with no "0 results… in <that game>" line under it. Check: `R16.blank-page` in `internal/quality`; tests `TestDormantGameShowsItsLastPosts`, `TestDormantGamePageSaysWhenItsLastPatchWas`, `TestSearchForTheOpenGameFindsIt`.

## R17. Coming up is stable across the day boundary, and its count is the header's (QA v0.94.7-RC2, 2026-12-18)
Shown on Fortnite (Doctor Doom), Roblox (Giftsplosion), Escape from Tarkov and Don't Starve Together. That's 4 games, so the rule is generalized. A Coming up item with no stated end used to disappear the morning after its start day. RC1's pass straddled midnight and showed it; RC2's didn't. Now:
- An item announced ahead of its day stays a week as "Started <date>": the date its post states, never "Live".
- An end stated by another post this week makes it "Live · ends in N days, per <source>".
- A notice that something ends is never an event.
- The header's "N events running" counts Coming up's Live rows, so the two always agree. It used to count any dated story, such as Tarkov's Christmas sale.

Release check (extended after QA v0.94.7-RC3):
- Before posting a kit, replay every snapshot from the last QA pass with the previous RC's code and the new code, both at the current clock rather than each snapshot's own. RC3's claims for Street Fighter 6, FFXIV and Deep Rock came from Dec 17 snapshots, which read "Live" on the event's start day.
- Diff every line of every tab, Watch included, and count each game's Watch videos. Every changed line goes into the release notes.
- Replay at 627 px, QA's capture width, as well as 701. RC4's check at 701 couldn't see that a badge pushed WoW Forever's The Tavern behind "›" at 627.
- Compare against the RC before and the first RC of the version.
- Replay state as QA left it. A story read in the last pass is "seen" in the next, so anything built only from new stories disappears. WoW Forever's reported Winter Veil row did.
- For anything QA saw that is gone, say why: code, time (a rule's age limit passed), or data (the feed changed). Prove it by replaying the same data at the earlier clock. Tests: `TestStartedEventsStayAWeek`, `TestEventCountMatchesComingUp`, `TestComingUpSeason41`.

## R18. A cap counts articles that will show (QA v0.94.7-RC3, 2026-12-18)
GTA VI lost its whole "While you were AFK". Dexerto's three places went to:
- two copies of one article (its game feed and its site feed);
- a GTA 5 actor story that the junk filter drops later.

The cap now counts articles, not items, and a junk headline takes no place. A per-item usefulness check was tried and rejected: alone, an item can fail where its confirmed cluster passes (Fortnite's Winterfest rewards story). Watch:
- widens to 30 days below 8 videos, with an honest line;
- shows at least 10 on the page when the game has them;
- drops videos labelled in another language (GTA V's Bangla Shinchan videos, a Spanish Apex leak, a German Diablo IV video).

These came early from the v0.94.8 Watch work, approved by the founder on 2026-12-17. Tests: `TestGeneralSiteCapCountsArticles`, `TestWatchWidensToThirtyDaysThenSaysSo`, `TestWatchPageShowsAtLeastTen`, `TestWatchSkipsVideosLabelledAnotherLanguage`, `TestDeveloperSaysLive`.

## R19. A channel is judged by what it posts now; a stock description is not evidence (QA v0.94.6 and v0.94.7-RC6, 2026-12-18)
Pestily is listed for Escape from Tarkov. Since Dec 12 he has posted Path of Exile 2 builds, each with the same "Bosses Of Tarkov … #tarkov #eft" description, and they filled Tarkov's Watch. Shown on Escape from Tarkov (Pestily), WoW (Venruki's "POE2 LA" stream), Call of Duty (creators' GTA 6 videos) and Overwatch 2 (Jay3's Marvel Rivals video): 4 games, so the rule is generalized.
- Once a channel posts a title that names another game and not this one, a description it repeats on several videos says nothing about any of them: the title decides (app and job).
- A channel that only covers its game keeps its description as a sign (TenZ's VALORANT clips "hush gamer").
- Another game counts only by a name that can't be an ordinary word: two or more words, a digit, or capitals (POE2, Path of Exile 2). "Solo vs Squad" is not Squad.
- An empty Watch page says why, by reason. A blank page is never an answer (R16 applied to Watch).
Tests: `TestChannelBoilerplateDoesNotMakeAVideoRelevant`, `TestDedicatedChannelThatMovedOn`, `TestEmptyWatchSaysWhy`. Check: the release replay counts each game's Watch videos and lists every game whose count changed.

## R20. Time-triggered losses are checked at the clocks QA will use (QA v0.94.8-RC1, 2026-12-18)
Diablo III's Latest update card ("Season 41: Eternal Conflict", posted Nov 27 CT, "begins on December 18") turned into "No patch feed" at 01:00 UTC on Dec 19, 21 days after the post: the card's three-week window counted from the post, not from the day the content went live. The same rule was in v0.94.7. My release replay ran at 00:45 UTC and compared RC6 and RC1 code at the same clock, so a clock-triggered loss showed in neither.
- A developer post that announces a start date counts its three weeks from that date.
- "No patch feed" under a developer item Coming up shows as started is a quality-gate finding (R10).
- Release check, added to R17: replay the previous RC at the clock of its own QA pass and the new code at the current clock **and** at +1 and +3 days; list every game whose Latest update card, tab row or Coming up row is lost, and say why (code, time or data).
Tests: `TestAnnouncedUpdateStaysThreeWeeksFromItsStart`, `TestNoPatchFeedUnderAStartedItem`.

## R21. Nothing the developer said leaves because something newer and smaller arrived (QA v0.94.8-RC2, 2026-12-19)
Dark Souls Remastered showed "No patch feed" and lost Patches & developer news once three new Dark Souls videos arrived: its last patch post (Nov 9, 2022) reached the page only through the backfill for empty pages, and three new stories meant the page was no longer empty. Perturbing every snapshot with three new creator videos showed the same in v0.94.7 on 22 of 129 games: Latest patch cards gone (The Last of Us Part I, God of War Ragnarök, Horizon Forbidden West, Celeste, New World), official posts gone, and Frostpunk 2's started expansion gone from Coming up. Shown on 5+ games, so generalized.
- The game's newest official patch post is always on the page; the Latest patch card shows the newest one (The Last of Us Part I showed v1.1.4 of Jan 2025 while v1.1.5 of Jul 2025 existed).
- The archive reach (past three years) also runs for a page that has stories, for the developer's own posts only.
- An older developer post whose date is ahead, or started this week, stays known to Coming up whatever else is on the page.
- Release check: every snapshot is replayed with and without three new creator videos; the latest update card and every Coming up row must survive. CI's quality gate runs the same check on live data (R21.stable).
Tests: `TestNewStoriesDoNotPushTheDevelopersWordOff`, `TestStableUnderNewVideos`.

## R22. Words the app suggests come from what the game's sources wrote, never from a video title (QA v0.94.9-RC1, 2026-12-28)
GTA V's search chips read "sheru bhai", "bangla gameplay", "chop", "franklin shinchan". They were the most repeated capitalised words in the open game's stories and Watch, and those were Hindi and Bangla roleplay video titles. Founder: never fill the chips from unverified YouTube titles. Shown on GTA V; the test covers GTA V, Fortnite, Minecraft and Rust (generalized).
- Search chips are built from article titles only; videos (YouTube links or video items) never count.
- Quality gate R22.chip-source (blocking, baseline 0): every chip that isn't from the genre list appears in an article title.
Tests: `TestSuggestionsNeverComeFromVideoTitles`.

## R23. A video's language is what its uploader declared, not what its title looks like (QA v0.94.9-RC1, 2026-12-28)
BH.10 dropped videos whose titles were in, or named, another language. GTA V's Watch then grew from 5 to 8 with "SHERU BHAI BOUGHT A NEW LUXURY MANSION IN GTA 5" and "Franklin Cartel Boss … SHINCHAN and CHOP": English words, Hindi and Bangla videos. Searching with relevanceLanguage=en only ranks; it doesn't filter.
- The video job asks videos.list for snippet as well (no extra quota) and leaves out a video whose declared audio language, or failing that metadata language, isn't English; with neither declared, a description or tags in another script or naming another language. English audio always stays.
- A title in Hindi written in English letters ("Sheru Bhai", "kya", "mein") counts as another language, in the app and the job alike, like the Portuguese, Spanish and German words before it: one Hindi video declared no language and wrote an English description.
- The job logs every video it leaves out, so a run shows what the rule removed.
Tests: `TestForeignVideoByMetadataNotTitle`, `TestHindiInLatinScriptTitle`. Check: the RC's Watch data comes from a job run with this rule, and the GTA V page is checked on the running app.

## R24. A frame drawn a faster way is checked against the same frame drawn in full, on the path the app really uses (QA v0.94.9-RC1, 2026-12-28)
The v0.94.9 side menu slid smoothly but showed a white box behind every label mid-slide. The cached slide frame returned before text backgrounds were set transparent, and WM_PAINT's fresh DC starts opaque white. The self-test's filmstrip looked clean because it reused one DC that a full paint had already set up, and nothing compared its pixels.
- Every bench paints each frame into a fresh DC, as WM_PAINT does.
- Each mid-slide frame (10/25/45/65/85/100%) is compared with the same frame drawn in full: at most 0.5% of pixels may differ, and no 10-pixel white run the full frame doesn't have ("drawer frames match").
- Timing is not proof of a visual fix: the recording or screenshots from the running app are.
Tests: `TestDrawerFrameCheckCatchesWhiteBoxes`; Windows self-test "drawer frames match".

## R25. A fix to the data must reach players who already have the old data (QA v0.94.9-RC2, 2026-12-28)
RC2's video job dropped HAMID-T GAMING's Bangla roleplay video, and a fresh install's GTA V Watch was clean, but QA's upgraded install still showed it. The app merges every fetch into news-<game>.json and keeps what a source stops listing, which is right for news (articles pile up) and wrong for the video data file, which is a snapshot. QA's GTA V cache held 70 data-file videos; the current file lists 16. Generalized: every game, every player who upgrades.
- Every read of a game's cache leaves out data-file videos ("yt:"/"yts:") the current file no longer lists; a refresh writes the cleaned list back. News and RSS videos are untouched; with no readable file (offline), nothing changes.
- A data fix is checked on an upgraded install's cache (QA's own news-*.json), not only on a fresh one: replays apply the app's cache read (PRUNE=1).
Tests: `TestDroppedVideosLeaveAnExistingCache` (GTA V, Fortnite, Rust; a cache read and a refresh).

## R26. A channel's recurring series shows once, its newest episode (QA v0.94.9-RC2, 2026-12-28)
BG Fox Gaming posts "GTA Online: Street Dealers, Gun Van & Shipwreck Locations (December 23rd 2026)" daily; two episodes sat back to back in GTA V's Watch, cut to the same title, with the same picture. Tarkov had LVNDMARK's title three times and Pestily's numbered streams four times.
- A title's series stem drops bracketed asides, dates, years, month and weekday names, ordinals, and numbers after an episode marker (Day 2, Part 3, Episode 13, LVL 0-18, #4). Other numbers belong to a name and stay: "Black Ops 6" and "Black Ops 7" are two videos. On Dec 28's data: 80 of 2,056 videos collapse. Same channel and same stem: one video, the newest, where it stood. Stems under three words say too little and never collapse.
Tests: `TestOneEpisodePerSeries` (GTA V, Tarkov, OSRS, CS2), `TestBuildShowsOneEpisodePerSeries`.
- The video job keeps searching a game until 8 of its listed videos are 14 days old or less (QA's freshness bar), not 8 in the page's widened 30-day window: GTA V listed 8 with one 17 days old, and the job stopped. Same daily budget and order. Test: `TestWatchFreshCountIsFourteenDays`.

## R27. The playable PC catalog holds only games that are out on PC (QA, v0.95.0 scope, 2026-12-28)
Searching "grand theft auto v" offered Grand Theft Auto VI, PS5 and Xbox only, as a game to open.
- A catalog entry for a game not out on PC is marked `"pc": "unreleased"`. It stays in the catalog so its news is still recognized as another game's (a GTA VI trailer never lands in GTA V's briefing), and leaves every list a player browses or opens: search, Discover, Build Lab, the site's game pages, related links, search rows and counts, the video job, the quality gate, and opening by key.
- `Catalog.PCProblems()` fails any entry that AFKed could never see launch on PC (no exe, Steam app, family, canonical entry or host client) or whose blurb names only consoles, unless it is marked. Gate rule `R27.pc`, blocking at 0. When the game comes to PC: add its exe or Steam app and drop the mark.
Generalized: the rule checks all 158 entries; today it marks one (GTA VI) and found no other.

## R28. Say what's true when there are no patch notes (QA, v0.95.0 scope, 2026-12-28)
"No patch feed for <game> yet" was shown on 16 games whose sources answered. The latest-update card now says "No <game> patch notes in AFKed's sources yet." and, when AFKed has the developer's newest post (not a video), "Its developer last posted on <date>." (with the year when it isn't this year). Otherwise: "They show here as soon as a source posts them." Never a date AFKed doesn't have.
- The developer's own named update of this game is an update (No Man's Sky: "Introducing. No Man's Sky: FORSAKEN", "… No Man's Sky COSMOS (7.0)"): official posts only, naming the game right after "Introducing" or followed by the update's name and version in brackets. Tooling posts ("(.rbx)") are platform items. One-off: seen on No Man's Sky only in QA's caches.
Tests: `TestNoPatchNotesLineIsHonest`, `TestNamedUpdate`, `TestNamedUpdateLeadsTheCard`.

## R29. AFKed never points a player at cheats (QA v0.95.1-RC1, founder 2026-12-29)
Call of Duty's Meta tab listed "[2027] Black Ops 7 Cheats | Black Ops 7 Hack | Call of Duty Cheats | Full Setup Guide" (YouTube search). Rust's Watch showed two Rust cheat videos, and Rainbow Six Siege's showed a Cronus Zen script. Founder: "a trust-and-safety failure that must not ship."
- **The check:** `intel.CheatPromo(title, channel)` runs on every item of every game, in `briefing.Build` (so no tab, card or video list shows one) and in the video job (new searches, and old entries in the published file and test kits).
- **Always blocked:** names of cheat tools and devices (aimbot, wallhack, triggerbot, ESP hack, spoofer, HWID, injector, cheat client, menu or mod, mod menu, hacked client, Cronus or Zen script, XIM, Strike Pack, recoil script or macro, "undetected", "bypass the anti-cheat").
- **"Cheat(s)" and "hack(s)":** blocked unless the headline is about fighting cheaters (anti-cheat, bans, cheaters, detection, lawsuits, takedowns) or is a cheat code, cheat sheet, life hack or hack-and-slash.
- **Never blocked:** "Cheated" and "cheating" (comedy: "I Cheated With SANTA CLAUS in Minecraft Build Battle"; news: "disqualified for cheating"). Hashtags, a "human aimbot", "pretending to cheat" and a quoted "Hack" also don't count.
- **Gate:** rule `R29.cheat`, blocking at 0.
- **Trade-off:** a "10 Minecraft hacks" building-tips video is blocked. The founder chose zero missed cheats over such videos.
- **Generalized:** on QA's caches and the video job's file it blocks 7 cheat videos on 6 games (Call of Duty, Rust, Rainbow Six Siege, ESO, EU4, Among Us), and keeps all 106 nearby titles that aren't cheats (anti-cheat news, cheater videos, Build Battle comedy).

## R30. No adult, sexual or fetish content, and a short Watch page fills from the game's own channels (QA v0.95.1-RC2, founder 2026-12-30)
Minecraft's Mods tab opened with "HungerCraft Update 3.7, Minecraft Vore Digestion Mod for 1.20.1", also on its Watch; Skyrim's video data held "SKYRIM GARUDA NSFW MODLISTS…". Founder: "I would not show that to a player, and it cannot ship." QA: a content-safety problem is fixed as a class, never one title at a time.
- **The check:** `intel.Unsafe(title, channel)` is one gate for both classes (R29 cheats, R30 adult). It runs on every item in `briefing.Build`, again in Watch's curation (`curatedWithin`, `backfillVideo`), and in the video job (new searches and old entries in the published file and kits).
- **Blocked:** NSFW, vore, fetish, porn, hentai, nude/nudity, sex/sexy/sexual, lewd, erotic, R34, LoversLab, OnlyFans, ahegao, giantess, yiff, lingerie, "18+", adult mods/modlists/content, bikini or body-slide mods.
- **Not blocked:** shared words and names: Garuda, Hunger Games, a "naked run" (no armor), Essex/Sussex, sextant.
- **Gate:** rule `R30.adult`, blocking at 0.
- **Short Watch pages:** a title tidied for display ("Best of Hens 2026 | Dead by Daylight" → "Best of Hens 2026") keeps counting as naming the game (`Item.NamedGame`); Dead by Daylight lost 12 of 16 videos to this. When a page still has fewer than 8 after widening to 30 days, it tops up from the game's own channels (official or catalog creators, never search results with vague titles). Catalog aliases "DBD", "R6" and "Siege" added.
- **Generalized:** on all 1,928 videos of RC2's file the adult check blocks exactly the 2 QA found and nothing else. Watch on RC2's data: Rainbow Six Siege 5 → 8, PUBG 6 → 8, Dead by Daylight 4 → 13.

## R31. A creator build pick is a name (QA v0.95.2-RC3)
WoW Forever showed CREATOR PICK "Choosing" (Xaryu's chapter "Choosing My Final Build"); Warframe showed "Weapon" ("Weapon & Companion Builds"). RC3's word blocklist fixed only Path of Exile 2's "How" and "tablet".
- **The rule:** a chapter becomes a pick only if what it names is a name. That is judged by the name's shape and the game's own text, for every game:
  - a model number is a name ("Kastov 762", "CSG-35");
  - a single word that the game's fetched text uses in lowercase is an ordinary word ("weapon", "choosing"), and so is an -ing verb;
  - a longer name fails only when every word in it is ordinary.
- **Chapters that list kinds:** one ordinary word in a chapter ("Weapon & Companion Builds") makes the whole chapter a list of kinds, so it gives no picks.
- **Vocabulary:** `Briefing.LowerWords` comes from every item fetched for the game, before any is set aside.
- **Gate:** rule `R31.pick-name`, blocking at 0.
- **Generalized:** in replays of QA's caches, "Weapon", "Companion" and "Choosing" are gone. Warframe's frames (Citrine, Limbo, Hildryn, Kullervo, Laika, Corecracker), CoD's Kastov 762, M4, Oden and CSG-35, and PoE2's Ravenous Swarm, Squire and Minion all stay.

## R32. An event is live from its stated time, and the Latest update card always says what AFKed knows (QA v0.95.2-RC3)
Diablo III's Darkening of Tristram (Dec 31, 4 p.m. PST) read "Live" at 11:55 PM MT on Dec 30. Fortnite's Latest update stayed empty for 7 builds while Polygon's "Fortnite Winterfest Officially Goes Live" (Dec 17) was in the cache, and the empty card claimed outlets "posted none".
- **Start times:** Coming up takes a stated start time with its zone ("4 p.m. PST", "10am PT", "18:00 UTC"). Before that time it reads "Today · starts 5:00 PM", in the player's time; from then on it reads "Live". The `R32.live-too-soon` gate blocks at 0.
- **Latest update, when no feed has patch notes**, in this order:
  1. credited editorial press about the live update, season or event (any registry outlet with role "press"; not fan sites, leaks, countdowns, codes, guides, lists or the shop);
  2. the developer's running event;
  3. the developer's own "version is live" video (30 days) or "starts now / is here" video (14 days).
- **Honest empty card:** it says only what AFKed checked: "AFKed found no article about a current update in the news it read from the last 30 days."
- **Generalized:** Fortnite (Polygon, Dec 17), Roblox (its own Dec 27 video), Minecraft (its own "Snowball Showdown Starts Now!"), Genshin Impact (Version 7.3) and GTA V (the Dec 30 weekly update) all fill. LoL, CoD and VALORANT keep their patch cards.

## R33. What's shown is whole, ordered as it says, and about this game (QA v0.95.2-RC4)
- **Newest means newest:** the Newest filter sorts strictly by date after every backfill and favourite. A filter with no rows is hidden.
- **Change lines are never cut:** a line with a value or "→" gets up to 6 lines in every renderer. A clause a source cut off is dropped, never completed. Mixed changes ("+10% but −50%") are not one number.
- **Prose ends on a sentence:** an excerpt that stops mid-sentence is trimmed to its last full sentence, or ends with "…".
- **Other editions and publisher channels:** videos about Mobile, Console Edition, Pocket Edition, Lite or BGMI are dropped unless the game is that edition. An official video from a channel not named for the game must name it. Gate `R33.other-edition`, blocking at 0.
- **Coming up names:** a generic post title gives way to its line's own subject; the same thing on the same day is listed once.
- **Chrome:** tab names stay 12 px apart (at most 8 px of spacing taken a tab); a badge that still doesn't fit becomes a corner dot; then short names; then scrolling. The loading screen can never freeze at 100%. The referral ending shows once a day, on one game.
- **Generalized:** Siege, Diablo IV, No Man's Sky, Apex, Rust, PUBG, CS2, GTA V, Warframe and WoW Forever in replays of QA's cache; gap test over 5 games × 24 widths.
- **RC5 follow-up (2027-01-01):** a fix isn't done until the data that ships has it too (the kit's top-videos.json, not only the app's page). A regression test encodes what QA asked for, never what the code does (RC5's EndCleanly test asked for "December 30 to…"). Loading ends the moment its bar is full. Latest update is the newest article about the running season or event. A channel spelling the game without spaces ("PlayOverwatch", "dota2") is the game's. A numbered game's base name ("Dota") names it when no other catalog game shares it. Checked by a before/after sweep of all 79 games in QA's cache: only the intended cards changed, and no Watch count fell.
- **RC6 follow-up (2027-01-01):** a fade is part of the screen. What the briefing fades in from must itself be acceptable to show over the briefing (an empty panel, never the loading frame). Only burst captures during the fade prove it. A settled screenshot can't.
