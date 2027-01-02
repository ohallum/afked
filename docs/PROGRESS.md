# Development Progress — AFKed









## 2027-01-02: v0.95.2-RC9 (QA RC8 FAIL follow-up)
- Call of Duty 15 → 12 was RC8's code: widening to 30 days skipped the fortnight's top-up (JoeWo's Dec 29 video, two Shorts). Both top-ups now keep their own budget.
- VALORANT 13 → 12 was a lost Short flag: tarik's Dec 28 Short kept as the file's plain copy, then hidden as a vague video. Copies now share the flag.
- Path of Exile 2 20 → 19 was an age-out: GhazzyTV's Dec 18 22:04 UTC video turned 14 days old during the RC8 pass. Refresh found nothing new; not loosened.
- Time-bound videos (past matches, expired offers) end after 14 days.
- Counter-Strike 2's dark logo gets a light plate (logos under 3:1 on the header; logo unaltered).
- Watch data: RC8's videos plus the Jan 1–2 refreshes. Deadlock and GTA V keep RC8's data. 79-game diff: no game below RC7 or RC8; 17 up.
## 2027-01-01: Watch data refresh for RC9 (branch watch-data-rc9; QA for the founder approved)
- Video job run once on `watch-refresh-rc8` (RC8 code, 15 searches, about 1,925 free quota units, CI run 53215534932).
- The raw snapshot would have cost 5 games videos (Overwatch 2, Deadlock, Call of Duty, GTA V, CS2): the job keeps 16 a game and rotates older ones out, and fresher videos can keep a page at 14 days. So no raw fold.
- Folded data: every RC8 video kept, the new ones added. Where a game still showed fewer (Deadlock, Call of Duty, GTA V: fresher videos keep Watch at 14 days), its RC8 entry is kept. One new League video titled "Ranking The Most Racist Champion…" left out by hand.
- Result (RC8 code, QA's cache, same clock): 0 games down; up: ARC Raiders 15→16, Warframe 12→17, Path of Exile 0→1, Marvel Rivals 9→16, steam-3932890 13→14, PUBG 8→11. 1,852 → 1,937 videos in the file. Still 32 games under 8 in the data: the job spent its searches on GTA V, PUBG and League, not the thinnest games. Thin pages are the launch-readiness item in BACKLOG.

## 2027-01-01: v0.95.2-RC8 (QA RC7 FAIL follow-up)
- League 11 to 8 and Rocket League 10 to 9 came from the data (videos aging), not the RC7 code: RC6 and RC7 code give the same pages on QA's RC7-time cache. Two filter fixes raise them: Shorts no longer keep Watch at 14 days (Rocket League 12, TFT 8, Marvel Rivals 9, CoD 12), and competitive titles count as informative (League 10).
- Delta Force Latest update: Dec 30 "New Year Update | Midnight Fireworks…" (the developer's newer named update).
- Marvel Rivals: "Dec 31, 2026 Patch Notes".
- Self-test "loading fade" (real Windows, theme switches, RC6 control) now ships in every build's self-test.
- 79-game sweep RC7 vs RC8: only Delta Force's and Marvel Rivals' cards changed; every Watch count is equal or higher.

## 2027-01-01: v0.95.2-RC7 (QA RC6 FAIL follow-up)
- Loading: the briefing fades in on an empty panel, never over the loading frame's logo, text and bar (RC6 only shortened the hold; the crossfade still started from the loading frame).
- Delta Force "#deltaforcemobile" dropped from the shipped file (edition hashtags).
- Marvel Rivals' "at 02 : 00 : 00 (UTC). ." now reads "at 02:00:00 (UTC)." (the video-timestamp rule had eaten it). Diablo IV Patch Notes: "Updated Dec 15, 2026". Warframe: "Rauta Prime" and "Vitrica Prime" are separate picks.
- Call of Duty 15 to 12 and TFT 10 to 9: RC5 and RC6 code produce identical Watch lists on QA's RC6-time cache, so the change is in the data between the passes, not the code.
- No source in QA's cache states League 27.01's date or Midwinter Blight's end, so neither is shown.

## 2027-01-01: v0.95.2-RC6 (QA RC5 FAIL follow-up)
- Loading ends the moment its bar reads 100% and the briefing fades in over 200 ms (QA: Call of Duty held "Update Complete. 100%" and faded it over the briefing).
- Latest update: the newest article about the running season or event (Fortnite: Destructoid's Dec 31 Winterfest Infinite Hours). Sales articles and tournaments excluded (GTA 6). Overwatch 2's own Dec 22 event video is back: "PlayOverwatch" had been read as another game's channel.
- Excerpts cut back past dangling words ("December 30…", "Double XP Day goes live…"); "4 p.m" keeps its stop.
- Watch: Dota 2 and Apex Legends back to 8 (the "Dota" name counts for Dota 2; "Apex" is an Apex alias). Other-edition videos leave the shipped top-videos.json (13 removed).
- Sweep: all 79 games in QA's cache, RC5 vs RC6: only Fortnite, Overwatch 2 and Diablo III cards changed (all intended); no Watch count fell.
- Not done: thin Watch pages need the video job's new searches; D4 Patch Notes "Released" date; Marvel Rivals raw version line; Warframe "Rauta Prime Vitrica Prime".

## 2026-12-31: v0.95.2-RC5 (QA RC4 FAIL follow-up)
- Watch: Newest strictly by date after backfill and favourites (RC4 fixed only the mixer); Shorts backfills its own shorts; empty filters hidden. Videos about other editions (Mobile, Console Edition, BGMI) dropped, gate R33.other-edition at 0. Publisher-channel videos must name the game (No Man's Sky).
- Diablo IV: change lines with a value are never capped at 2 lines in any renderer; a clause the source cut is dropped from Before and Now; "+x but −50%" is no longer summed into one number.
- GTA V: excerpts end on a full sentence. CS2 and Apex Coming up are named by their own line, CS2's medal once.
- Fortnite: GamesRadar+'s own Fortnite tag feed added (verified RSS, Dec 7–18). Latest update uses Epic's live-event video when it's 3+ days newer than the press article (Lord of the Rings crossover, Dec 26).
- Chrome: tab names stay 12 px apart (Warframe), badges shrink to a corner dot before a tab scrolls out; the loading screen re-arms its animation every second and a wheel glide ends on Refresh (QA: "Update Complete. 100%" stuck after a manual refresh); the share card ends a briefing once a day, on one game.
- Not done: thin Watch pages (31 games under 8 videos), Fortnite's blank area with the progression popup, GTA V footer overlap (not in RC4's captures), mail-app proof.

## 2026-12-31: v0.95.2-RC4 (QA RC3 FAIL follow-up)
- Fortnite: the press fallback read four outlets and patch words only, so Polygon's Dec 17 "Winterfest Officially Goes Live" never qualified. It now reads every editorial registry outlet for live updates, seasons and events (LEARNED_RULES R32). QA's GamesRadar+ Dec 5 article was never in AFKed's feed, so AFKed couldn't have used it. The empty card no longer claims outlets "posted none".
- Roblox and Minecraft: the developer's own "is here" / "starts now" video fills Latest update. Genshin: HoYoverse's release videos (the Dec 30 MV) count as news in "While you were AFK".
- Events: stated start times ("4 p.m. PST") decide Live (R32.live-too-soon).
- Creator picks must be names by the game's own text (R31.pick-name).
- Diablo IV: Before/Now merged to one line, never cut. Siege Newest in date order. Siege's empty Trending filter hidden. No Man's Sky follows Hello Games' own channel (@HelloGamesTube, from its Steam page), and the empty line names both the 14- and 30-day searches. Request chips name feedback@afked.ai. Builds of one local game list once under its name.

## 2026-12-30: v0.95.2-RC3 (QA RC1 FAIL follow-up)
- Fortnite: no claimed fix. Plain reason on the card: none of the press AFKed reads for patch summaries posted Fortnite patch notes in the last 30 days (QA's cache: only Palworld/refund news from those outlets), and Epic's news page still answers 403.
- Genshin Impact: Latest update shows HoYoverse's own "Version 7.3 Now Available" video, dated and linked, listing no changes. Generalized. Test TestLatestUpdateFromDevelopersVersionVideo.
- Siege Shorts: the RC2 title-tag fix didn't land because the build strips hashtags first. Items are now marked Short before tidying. Replay of QA's cache: Siege School only under Shorts. Test TestShortTagSurvivesTidying.
- Feedback and Request a game emails carry the version in the subject too; the Pulse note names feedback@afked.ai for PCs without an email app. Discover's games search gets the Request chip.

## 2026-12-30: v0.95.2-RC2 (Journey count, #shorts)
- Your Journey's overview achievement count matches the Achievements page (from v0951, missed in RC1). Test TestJourneyAchievementCountsAgree.
- A #shorts/#short title tag marks a YouTube Short in every game's Watch (Rainbow Six Siege, QA RC3). Generalized. Test TestShortByTitleTag.
- What's new no longer names Dot Esports: AFKed doesn't read it.
- Quality gate caught GTA V saying "No patch notes" under a running Rockstar event: the Latest update card now shows a running developer event when there are no patch notes. Test TestRunningEventLeadsWithoutPatchNotes.
- Builds no longer names chapter words ("How", "tablet") as creator picks (PoE2, seen in the pinned site captures). Test TestChapterNotABuild.
- Founder kept the R3 slogans in internal/brand and the main_windows.go comment for this release.

## 2026-12-30: v0.95.2-RC1 (repeat offenders, feedback link, Request a game)
- **v0.95.1 promoted** (QA GO on RC3, founder approval): main 269c4f9d, app code as QA passed (359d1573); afked.ai shows What's new 0.95.1.
- **Fixed:** credited press patch card when no feed has a game's patch (Fortnite, Genshin: PC Gamer, IGN, Eurogamer, GamesRadar+, Dot Esports, linked, never guessed); Watch fills from creators' own feeds and shows at most two per channel in Newest (Genshin); Diablo IV's [+] markers; No Man's Sky's wrong channel and its 2010 date; the flagship self-test survives a Steam timeout; tray "Open latest briefing" after a restart; Journey achievement counts.
- **Added:** "Email the founder" and "Request a game" (mailto feedback@afked.ai with the version; the weekly quest counts the email opening, never "sent"); "Today's quests"; brand lines follow R3.
- **Tests:** TestPressPatchFallback, TestWatchNotOnlyOfficialCinematics, TestTidyMarkers, TestEmptyWatchNoAncientDate, TestFlagshipAllFamiliesDown, TestShowLastAfterRestart, TestMailto, TestFeedbackMailAndRequestGame; the Genshin, Watch and tray tests fail on 359d1573.

## 2026-12-30: v0.95.1-RC3 (QA RC2 FAIL: adult video, thin Watch)
- **R30:** no adult, sexual or fetish video or story on any game (Minecraft vore mod, Skyrim NSFW modlist), one `intel.Unsafe` gate with R29's cheat rule, at build, at Watch curation and in the video job. Harmless shared words stay.
- **Watch:** tidied titles keep naming their game (`Item.NamedGame`); short pages fill from the game's own channels; aliases DBD, R6, Siege.
- **Tests:** TestAdultContent, TestNoAdultContentOnAnyTab, TestNoAdultVideoInRC2Data, TestWatchBackfillsToEight fail on 0e036b94 and pass on RC3 (`testdata/top-videos-rc2.json` is QA's RC2 data for five games).

## 2026-12-29: v0.95.0 promoted (QA GO); v0.95.1 RC1 cut
- **v0.95.0** promoted to main (760cefa9) after QA's live-UI GO and the founder's approval.
- **v0.95.1 (archive):** The Tavern, Side Quests and Build Lab are archived (code kept; `archive/tavern` branch). XP keeps everything earned. Also: tab badges match their pages (Fortnite "9+"), GTA VI left the video data, and short tab names never depend on a badge. /build/ is read-only without Build Lab.

## 2026-12-28 (night): v0.94.9 promoted; v0.95.0 RC1 cut
- **v0.95.0 (Fortnite and missing patch feeds, GTA VI PC-first):** R27 playable PC catalog (GTA VI marked unreleased; blocking); feeds past the 4 MB cap keep whole items (PC Gamer had failed 109 of 109 checks); honest no-patch-notes line on 16 games (R28); a developer's named update leads the card (No Man's Sky: FORSAKEN); moved sources fixed (@Bethesda) or removed (@DeadbyDaylight, Blizzard's WoW Classic page). No new source. Evidence: replays of QA's Dec 28 cache before/after (docs/scope/v0.95.0.md).

## 2026-12-28 (later): v0.94.9 RC2 failed QA; RC3 cut
- **RC2 FAIL (QA):** side menu and chips passed on the running app; GTA V's Watch failed on an upgraded install (a dropped video kept in news-<game>.json; a daily series twice). My replays used a clean cache, so they couldn't see it.
- **RC3:** cache reads drop data-file videos the file no longer lists (R25); one episode per series (R26, blocking); "Los Santos" isn't Spanish; the job searches until 8 are fresh and uses every catalog search name. Replays now run on QA's own cache.

## 2026-12-28: v0.94.9 RC1 failed QA; RC2 cut
- **RC1 FAIL (QA, Dec 27):** the side menu slid smoothly but showed a white box behind every label mid-slide; GTA V's Watch led with Hindi/Bangla roleplay videos whose words became search chips. Both slipped past my checks: the drawer bench reused a DC already set up by a full paint and nothing compared pixels; the language filter read titles only.
- **RC2 fixes:** text backgrounds transparent before the cached slide frame (self-test now compares every mid-slide frame with the full frame, in a fresh DC: 0 px off; 13,232 px with the bug put back); chips from article titles only (R22, blocking); the video job reads declared language, description and tags (R23), plus Hindi in Latin script; kept search videos re-judged by today's rules. Discord list test fix folded in.
- **Started:** v0.95.0 on branch `v0950` (scope `docs/scope/v0.95.0.md`); privacy policy draft for optional Discord sign-in awaiting the founder's sign-off.

## 2026-12-20: v0.94.8 promoted; v0.94.9 (polish) prepared
- **v0.94.8 RC3 passed pre-ship QA** (28/29 Watch strict, no regression) and is on main as `5f708eae`, exactly what QA tested. What's new gained the Latest update card fixes; the canvas has the 2026-12-20 captures.
- **v0.94.9, one theme (polish):** smooth side-menu slide (5 ms a frame instead of 45 on CI's Windows machine), GTA V's Watch freed from GTA 6 walkthroughs, R21.stable blocking, accent-insensitive search. RC1 after the Dec 21 2 AM CT search so the kit carries GTA V's data; proof of the slide is QA's screen recording from the running app.

## 2026-12-18: v0.94.8 RC1 (Watch), after v0.94.7 passed pre-ship QA and reached main
- **Added:** a second free YouTube key used when the first runs out; 140 searches a day (was 55), thinnest Watch pages first; the developer's own channel read like a creator's; an empty Watch page says why; hovering a Watch video shows its full title, channel, views and day.
- **Fixes:** Pestily's Path of Exile 2 builds off Tarkov's Watch (app and job; R19); creators' videos kept 30 days in the job's file; more other-language titles left out.
- **Check:** nine regression tests; a replay of QA's 136 snapshots at 627 px against v0.94.7 changed only Tarkov (Pestily) and 23 blank Watch pages that now say why; four job runs on `watch0948` (both keys ok, 37 official videos, Pestily gone, searches).
- **Correction:** MrGM's Dec 1 Trading Post video doesn't come back. WoW Forever has 8+ videos in 14 days, so it shows 14 days.
- **Not live yet:** the app reads Watch data from afked.ai, which the job on main writes. Until the job's changes reach main, the RC shows main's data.

## 2026-12-18: v0.94.7 RC6 (pre-ship QA of RC5 failed: the PUBG line didn't land)
- **Cause:** RC5 counted Shorts with videos, so PUBG's 6 + 2 = 8 and no line showed.
- **Fix:** the line names videos and Shorts and shows below 8 videos and 10 items in all.
- **Check:** PUBG rendered at 627 px top and bottom. The diff vs RC5 changes only the line, on 14 Watch pages.

## 2026-12-18: v0.94.7 RC5 (pre-ship QA of RC4 failed: WoW Forever Coming up and The Tavern; PUBG line)
- **Causes:**
  - A badge overflowed the 627 px tab row and pushed The Tavern behind "›".
  - The reported Winter Veil row was built only from unread stories.
  - The PUBG line counted listable videos, not the page.
- **Fixes:** tab spacing tightens first; reports of a named event keep their row once read; the line counts the page. The approved official-post exception is merged.
- **Check:** every QA snapshot, RC5 vs RC3 and RC1, at 627 px. No tab list changed. Every lost line is explained (cost report).

## 2026-12-18: v0.94.7 RC4 (pre-ship QA of RC3 failed: R6, GTA VI, CS2 Watch)
- **Causes:** R6 and CS2 were time-based (14-day limits passed mid-pass). GTA VI was a real bug: the Dexerto cap counted copies and junk.
- **Fixes:**
  - The cap counts articles.
  - Watch gets the approved 30-day widening, the 10-on-the-page rule and other-language filtering.
  - The developer's "is now live" makes Coming up Live.
- **Check:** the replay check now runs at the current clock (R17 extended). Outside Watch only GTA VI and Deep Rock changed, and Watch only gained videos (GTA V lost its Bangla ones).

## 2026-12-18: v0.94.7 RC3 (pre-ship QA of RC2 failed on Coming up)
- **Cause:** the D29 "start day only" rule hid Fortnite's Doctor Doom and Roblox's Giftsplosion after midnight. RC1's QA pass straddled midnight; RC2's didn't.
- **Fixes:**
  - An item announced ahead with no stated end shows "Started <date>" for a week.
  - Another post's stated end is credited ("per IGN").
  - The header's event count equals Coming up's Live rows.
- **Check:** every QA snapshot replayed with the RC2 and RC3 code at the same clock. Every changed opening line is listed in the cost report. No tab rows changed. This is now the release check (LEARNED_RULES R17).

## 2026-12-18: v0.94.7 RC2 (pre-ship QA of RC1 failed on Dark Souls)
- **Fixes:** no blank game pages: dormant games show their own last posts dated (Dark Souls Remastered, Titanfall 2, Sekiro, Celeste), all-about-other-games feeds say so (Slay the Spire, Battlefield 1); old latest-patch dates show their year (10 games); the open game is listed when searched; no "0 results" under the game you typed.
- **Check:** 136 snapshots from the founder's RC1 pass, RC1 code against RC2: 15 games changed, all as intended, no tab rows; R16 in the quality gate.

## 2026-12-17: v0.94.7 RC1 (game identity), after v0.94.6 passed pre-ship QA and reached main
- **Added:** Left 4 Dead (Steam 500) and DARK SOULS: REMASTERED (Steam 570940) as their own catalog games; search finds each original first.
- **Fixes:**
  - A longer catalog title's headline belongs to that game (Path of Exile vs PoE2, WoW Classic vs WoW: Forever, L4D vs L4D2, DSR vs DS3).
  - A search for a game AFKed doesn't have says so ("Dark Souls 2 isn't in AFKed yet. Showing DARK SOULS: REMASTERED") on the search page and Discover games.
- **Check:** four regression tests; every catalog name searched without its number; 91-game replay unchanged except GTA V Watch losing a GTA VI short. Live Steam news for the new games is checked in the RC's QA pass (Steam is unreachable from the build workspace).
- **Next:** v0.94.8 Watch once `YT_API_KEY_2` is added (Dec 18).

## 2026-12-17: v0.94.6 RC4 (pre-ship QA of RC3 failed on the GamesRadar+ quotes)
- **Fix:** press quotes and reported speech are filtered where facts are made, not on one screen.
- **Check:** all 91 snapshots from the founder's RC3 pass, every page searched; tab rows unchanged.

## 2026-12-17: v0.94.6 RC3 (pre-ship QA of RC2 failed)
- **Fixes:**
  - One post number is one post (the WoW Forever Dec 16 card).
  - Press quotes are never change subjects (GamesRadar+ slop).
  - A developer's lines fill their tab (CS2 Premier).
  - The tab log now matches the row (Add-ons).
- **Replays:** run from the founder's `shown/` snapshots. They reproduced RC2's screen exactly first.

## 2026-12-17: v0.94.6 RC2 (pre-ship QA of RC1 failed)
- **Cause, two of the losses:** CS2 Premier and BF6 Optimize were data churn (single-video tabs).
- **Cause, CoD:** a title-choice change in state.json.
- **Not reproduced:** WoW Forever Events.
- **Fixes:**
  - Tab stability, option c (30-day video fill and a 7-day tab hold).
  - Tab-line and title-choice logging.
  - `shown/<game>.json` snapshots for exact replays.

## 2026-12-17: v0.94.6 RC (regressions only; first build through the pre-ship QA gate)
- **WoW Forever:**
  - The living hotfix post shows only its newest copy, in either arrival order; the cause was reproduced.
  - Patch Notes never scrolls out of the tab row.
- **Call of Duty:** the "Patch Notes · All modes" tab is restored with BO7 chosen; the top card stays title-only.
- **Balance lines:** all-caps notes headings are stripped from every change ("VANGUARD,", "PERKS,", "ALL PLATFORMS,"). Changes name what changed, one line each on Discover. The R9 check is tightened.
- **Battlefield 6:** 2.1.3.0 counts as a patch (versioned updates).
- **Process (founder, 2026-12-17):**
  - One theme per build. Watch and Fortnite are already built and wait for the next builds.
  - `release.sh --rc` stops at a CI-green RC with its kit; `--promote` runs after the QA bot's pass.
  - CI prints the full-catalog quality report into the job log every build.
- **Checks:** 70-game before/after compare on the founder's cache. Rule R15. Cost: $0.

## 2026-12-17: v0.94.5 (QA v0.94.4: crash held; Watch counted the app's way, BF6 logo, BO7 card, no videos on Discover)
- Founder's v0.94.4 pass: 0 exits in ~100 min. Remaining items traced on his data: his app's video list was 9 h old (12 h cache); the video job's "worth watching" count differed from the app's (editions, game naming); BF6's Steam logo varies by 10 levels (old flat test allowed 6); D27 kept Warzone notes on a BO7 card.
- Fixed: 2 h list refresh; job counts with the app's code per edition and title; 99%-one-colour placeholder rule + cached copies dropped; chosen title owns the patch card; no video cards on Discover (founder, overrides D28); Oblivion without Watch; Rust excludes the programming language.
- Waiting on the founder: Fortnite source (Epic 403; status page proposed), a second YouTube key (optional). callofduty.com/patchnotes has never produced items on his PC: diagnosis open.

## 2026-12-17: v0.94.4 (B136 cause shown by a crash dump; QA v0.94.3 items)
- v0.94.3's GDI diagnosis was wrong (no stack). A CI crash hunt (page heap, full dumps, restart soaks) reproduced the exit; the dump shows user32!DispatchMessageWorker writing to the message loop's MSG in freed Go stack (the ptr() helper kept it on a stack that a window-procedure callback moved). Fixed by converting every pointer inside the Windows call. Replay test: 6/10 crashes before, 0/10 after.
- QA items: studio credit on Steam posts, no patch notes in Coming up, reported badge, WoW Weekly Reset, PoE2 card lines, CoD title buttons and filter, time-zone-safe dates, Watch search widening.
- Open: founder's 30-game pass on his PC (the evidence for his ntdll build), Watch 8+ after the next video run, Roblox score.
- Founder decision (2026-12-17, 1:23 AM CT): Worth Watching stays on Discover ("It's fine on there"). D28 stands; a patch video in Worth Watching is not a QA failure.

## 2026-12-15 (afternoon): v0.93.0 (v0.92 QA fixes)
- B01 (P0) fixed: symmetric edition guard from data; retail has no Forever items. RT-P01 fixtures.
- Gate reads what the UI shows: every Catch Up block, and a player's own state (`-state`). The tester's six AO.1 cases are now gate tests.
- Typed quiet states (B81); CoD shows its current season; expiry on every tab; HTML entities; doubled names; Minecraft.net over HTTP/1.1; B89 hotkey; B90 logo replay.
- Next: adaptive menus (D27–D29).

## 2026-12-15: v0.92.0 (quality gate + learned rules, checkpoint)
- Quality gate (`cmd/qualitygate`) on every catalog game; `docs/LEARNED_RULES.md` R1–R7; before/after reports in `docs/quality/`.
- R1 gameplay-only card and moves: 44 findings → 0 on 58 games (15+ unreported games fixed). R5 wrong-game: 4 → 0.
- R7: panic recovery everywhere, Windows fault record in crash.log, cold load no longer waits for pictures or slow feeds.
- Open: R2 Meta (44/58 empty), R3 headings, R4 freshness, R6 copies, scrolling, FM edition.

## 2026-12-14 (night): v0.91.0 (v0.90 test fixes)
- P0: the edition and sibling guard now applies to every source; Slay the Spire 2 is its own game; CoD's Catch Up is never a video caption.
- P1: strict 3-line TL;DR card; Hearthstone headings; expiring relative events; Roblox DevForum, sponsor reads, sales brags, headline moves and account recaps filtered; crash.log on fatal errors; no "Checking" above loaded stories.
- P2: football outro, hotfix label, accurate tab copy on the site.
- Open: freshness (B30/32/33/34/42), parsing (B18/36/39/43/45/46), Meta coverage (B37), cold load (B27/63). See docs/releases/v0.91.0-cost.md.

## 2026-12-14 (evening): v0.90.0 (content plan S2, source intel B1, product quality PQ)
- Watch from creators' uploads first, search as fallback (CI, YouTube key).
- B1-01 dead feeds out; B1-02 Steam patch tag; B1-06 developer RSS.
- PQ-11 identity guard; PQ-12/13/04/14/15 fixes.
- Answers to the source-intel questions: docs/SOURCE-INTEL-ANSWERS.md.
- Meta source decisions for the founder: docs/proposals/meta-sources.md.

## 2026-12-14: v0.89.0 (content-value audit, YouTube API)
- The founder connected a YouTube Data API key (Google Cloud project `AFKed`, no billing). The daily `top-videos-snapshot` job publishes `afked.ai/data/top-videos.json` (77 games on the first run), and Watch reads it.
- Content audit P0: real dates, past events and results, editions (FC 27, 60-day Catch Up), distillation rules R1–R8.
- Content audit P1: CoD title labels (the MW4 filter is undone), Watch search videos, Dexerto cap, Game Discovery out of What's New, copy fixes.
- Founder cache replay: CS2 leads with FURIA's Major win, CoD with MW4 Season 1 Reloaded, WoW with Patch 12.2 delayed.
- Open: the remaining official changelogs, Meta providers (approval), other languages (BACKLOG).

## 2026-12-14 — v0.88.0: v0.86 audit P0s and first P1s, Discover search, seasonal loading screen
- **P0:**
  - one edition guard (retail WoW vs Forever; DMZ as MW4);
  - every gear list cleaned (unique rings/trinkets, no neck enchants);
  - All Side Quests reachable;
  - unsaved Build Lab work kept per tool, with Save / Discard / Keep editing.
- **P1:**
  - Practice Arena progress survives rule changes;
  - one event, one row;
  - no player-count brags (PoE2 leads with GGG);
  - no Insider in Discover;
  - one CoD entry and PoE2 first in the Build Lab picker;
  - Esc does nothing on home.
- **Added:** Discover search; the seasonal theme on the loading screen.

## 2026-12-14 — v0.87.0: animated seasonal logos, notifications after Time to Play
- **Seasonal logos (ADR 0032):** 11 new animated themes on the header and the awake small icon. Automatic Seasonal follows the approved calendar; any theme can be picked in the Locker; Inferno stays level 100.
- **Lightweight:** a frame swaps only the logo's shapes and repaints only its box: 51 ms → 17 µs. The Inferno outline cache leak is fixed.
- **Notifications:** finds after Time to Play reach the small icon (count, pulse, sound). The icon counts unread stories; read stories lose NEW.
- **For <game>:** topics are separate blocks. The banner calls AFKed a community project.

## 2026-12-14 — v0.86.0: Steam news unblocked, briefs in a row, narrow overlay, Build Lab focus
- **Critical:** one Steam app's 403 blocked every game's Steam news for a week. A refused address now blocks only itself; old blocks are cleared.
- **Briefs in a row:** opening a game stops the last game's check (no pile-up, no false cooldown, no stale current briefing).
- **Detection:** test builds (Halo Infinite – Insider) are the main game.
- **Narrow overlay:** header buttons fit to space; "›" scrolls the tabs.
- **Intelligence:** Dota 2's new hero leads; the developer's post leads its trailer; Worth Watching favours fresh videos; Fortnite gets Epic's YouTube channel.
- **Build Lab:** CoD and WoW Forever live; popular games "Coming soon".
- **Catch Up's end:** "You're caught up on what matters", with a link to What's New.

## 2026-12-14 — v0.85.0: product excellence, week 1 (benchmark, accuracy, relevance, Path of Exile 2)
- **Directive:** saved (`docs/PRODUCT-EXCELLENCE-DIRECTIVE.md`); audit in `docs/AUDIT-2026-12-14-product-excellence.md`; single backlog in `docs/BACKLOG.md`.
- **Benchmark (P1-1):**
  - `briefing.Quality` scores each game's first screen.
  - Baseline 65.6/100, r = 0.54 against the founder's hand scores.
- **Accuracy (P0-1):** facts know their article; abilities name their class ("Hunter Arcane Shot").
- **Relevance (P1-2):** social, drama and collab-teaser stories never lead.
- **Path of Exile 2:**
  - The launch leads with its own words.
  - Older stories never lead.
  - Superseded "soon" posts go.
  - Menu text and empty topics are gone.
- **After:** benchmark 67.2.

## 2026-12-14 — v0.84.0: boss fights, multi-select topics, feedback banner
- **Raid boss fights:**
  - The boss health bar ends the encounter at 0 HP.
  - Holding Space attacks: slower movement, drains mana.
  - Mana potions; Spell power gear stat; Blink on Shift; rules v3.
- **Topic chips:** toggle, several at once; none on shows every topic.
- **CoD titles:** none on shows every title.
- **"Help make AFKed better":** a top banner with true wording.

## 2026-12-14 — v0.83.0: founder audit v0.81.1 fixes (P0, most of P1) + live reports
- **P0:**
  - CoD share codes round-trip all attachments.
  - The weapon field is pickable by click and Enter, and covers every MW4, BO7 and BO6 launch gun.
  - Raid practice can fail (3 strikes).
  - MW4 is real: released 2026-10-23, so nothing to filter.
- **P1:**
  - No ring or trinket equipped twice, and no "gear gear" names.
  - One row per stat.
  - Opening a build over unsaved changes asks first.
  - Gunsmith compare with video-only creator picks.
  - TTK body ignores accuracy.
  - Buff/Nerf chip polarity.
  - Empty brackets removed.
  - Catch Up links the unread rest at 400 px.
  - Search ignores punctuation and names the query.
  - The compact pill opens AFKed.
  - Five verified YouTube channels.
- **Founder reports:**
  - Raid tiers faster, not shorter (+15% damage per tier, shown in the HUD).
  - Hover cards stay in view.
  - Every Tavern mode is clickable.
  - Thumbnails fetched for games opened from cache.
- **Report:** `docs/releases/v0.83.0-cost.md` lists what's still open.

## 2026-12-14 — v0.82.0: The Tavern redesign (founder handoff)
- **One themed layout** for every game's Side Quests (`internal/layout/tavern.go`), in this order:
  - header art;
  - Endless Adventure next to Today's Tavern Quest;
  - illustrated game cards, each with one Play button, an anchored mode picker and Quick Play;
  - Your Progress, Recently Unlocked badges, and the Hall of Legends with real records only.
- **One global XP bar:** the second one is removed.
- **Original artwork** bundled (ADR 0031, `tools/artgen`, 128 KB).
- **Tests:** seven new (hierarchy at 480/760/1000 px, two clicks to play, adventure resume, quest states, no fictional boards, badges, same layout everywhere).
- **Pending:** real-Windows checks at 125/150% scaling.

## 2026-12-14 — v0.81.2: Loremaster timing and order (founder)
- The question on screen at 0:00 can still be answered; then the run lands.
- Question order is fully random (it went easiest first).
- Decision: no prefetch of other games (only the game you're in).

## 2026-12-14 — v0.81.1: a regression found by replaying Obie's cache
- v0.81.0's "outside game names" step hid GTA 6 from the "another game leads the headline" check, so the GTA 6 mod story was back in Minecraft. Fixed, with TestOutsideGameLeads.
- `cmd/afked-audit -dump` now includes Story View for every story: 452 stories replayed clean.

## 2026-12-14 — v0.81.0: Obie's v0.79.0 beta audit (9 news rules, P0–P2)
- **Every news fix in the shared pipeline (rule 9):**
  - One relevance step (`sources.Relevant`) used by the app and by `cmd/afked-audit`, which now dumps every tab (`-dump`) from a real cache.
  - One clean-up pass over every story list.
  - ▲/▼ balance lines that name their subject.
- **Verified on Obie's own cache (44 files from his PC, kept outside the repo):** every game's tabs replayed before and after.
  - Gone: "Buffed:/Nerfed:", timestamps, "Crpyto".
  - Gone: MW4 in BO7, RS3 in OSRS, Starfield in Roblox, GTA 6 in Minecraft, the Marvel leak in Genshin, the GTA VI Discord in GTA V.
- **Honest states:**
  - "Checking what changed…" always resolves (a check skipped because the background check was running left it forever).
  - Empty sources and empty Meta/Watch explain themselves.
  - TFT and Hearthstone gain official news pages.
- **Build Lab:**
  - The Loadout Builder's keyboard (focus, Tab, Esc).
  - Loadouts for the picked game; weapon suggestions.
  - Class weapons and enchants; no duplicate unique trinkets.
  - Every class in Gear Progression.
  - Talent right-click; class switch confirm.
  - Compare/share/import polish.
- **Arcade:** the raid clock waits for the intro; practice rounds at full health; capped-XP note.
- **Open:** P1-13 prefetch (founder rule), FC 25/27 (product call), item icons and BiS enchant data (weekly data jobs).

## 2026-12-13 — v0.80.2: Polarity Shift and The Four Marks redesigned (founder: "I don't understand how the + minus boss fight works… and the 4 horseman one")
- **Polarity Shift:**
  - Before: a hidden timer checked whether you stood on the side matching your charge.
  - Now: the half that doesn't match your charge glows red, then blows, like every other warning in the raid.
  - Big + and − side labels; your sign is on your character and in the HUD ("Your charge: + (stand on the + side)").
  - Call-outs: "Your charge flipped to −! Leave the + side".
- **The Four Marks:**
  - Before: invisible marks stacked per corner.
  - Now: four riders hold the corners, and one corner is lit SAFE while the rest of the room burns.
  - The next safe corner glows NEXT and is safe from that moment, moving clockwise to an adjacent corner, so you can always walk there.
  - A bug found on the way: at the start of the fight two safe corners were set at once and the rotation skipped one.
- **Clearer causes of death:** "On the wrong side for your charge" and "Outside the safe corner".
- New test: TestRaidReadable (following each rule takes no damage; the corner always moves clockwise).

## 2026-12-13 — v0.80.1: Loot Goblin QA pass (founder: "loot goblin not working - needs lots more QA")
- A scripted QA pass drove the game through the real layout and mouse path and found:
  - **Pass** never worked with the mouse. Its button sat inside the item's slot, so clicking it started a drag.
  - **Click-then-click** (click an item, then click a cell) did nothing. Only press-drag-release worked.
  - A drop **a little off the grid** failed silently.
  - **Rotating** (R or right-click) was only mentioned during the countdown.
- Fixed:
  - Pass works.
  - A click picks an item up and the next click places it.
  - Drops snap to the nearest spot where the item fits, within a cell.
  - A spot that doesn't fit says so.
  - The HUD always shows "drag or click to move · R / right-click turns".
- Checked at window sizes from 380×560 to 560×980: the whole board fits.
- New test: TestLootGoblinQA (drag, click-click, near-miss drop, Pass, turn, throw out, full bag, end and score).

## 2026-12-13 — v0.80.0: Endless Adventure (loot and a character screen) and a bigger Loremaster Trivia
- **Endless Adventure** (founder: loot that makes your character better in the boss fights, a character screen, loot drops):
  - Bosses drop gear (30% each, guaranteed on a tier clear) in six slots, Poor to Legendary. The loot falls in a beam of its rarity colour and goes straight to your bag.
  - All ten Legendaries from the spec, with their effects.
  - The character screen shows what you're wearing, your stats, and your bag with ▲/▼ comparisons. Equip, Favorite, Salvage (for character XP) and "Equip all upgrades".
  - Your raider levels up forever, with an upgrade choice every second level (Vitality, Blink, Cheat Death and more).
  - The raid camp between tiers: RAID CLEARED, the tier's loot, an upgrade, Continue.
  - Saved locally with a tier checkpoint; a wipe sends you back to it.
- **Loremaster Trivia** (founder: "use up more space where the game is and create animations when I get something right"):
  - Big score, streak and right-answer tiles, a large question, and full-width answers that fill the window.
  - A right answer bursts with sparks and rising points, its card glows, the tiles pop and a streak calls itself out. A wrong answer shakes. Reduced motion keeps still versions.
- **Next:** leaderboards (founder approval for the score server), sound, balance from beta notes.

## 2026-12-13 — v0.79.0: Don't Stand in the Fire becomes an Endless Raid (spec Phases 1–2)
- **The raid:** 20 encounters, Don't Stand in the Fire to Everything Is on Fire, then the next tier, forever (Raid Finder, Normal, Heroic … Endless Prestige). Each encounter has its primary mechanic and abilities that unlock at tiers 3, 5, 8 and 11; from tier 16 encounters borrow each other's mechanics.
- **Health:** 100 HP, a portrait and bar (green, yellow, red, heartbeat under 10%), potions (25 HP, greater 50 HP), a camp between tiers.
- **Modes:** Ranked Gauntlet (today's raid, the same for everyone) and the Practice Arena (any encounter you've reached).
- **Wipes:** YOU WIPED., a death line, the run's numbers, Pull Again and Practice Mechanic.
- **Achievements:** 15 raid achievements replace the old seconds ones; their rewards moved over.
- **Balance check:** a simple dodging bot clears about 6–20 encounters of tier 1 and keeps most of its health in tier 1 practice; tier 5+ is hard for it. Human tuning comes with the real-Windows pass.
- **Cleaning sweep:** three compiled Linux programs without file extensions (afked-capture since v0.45.0, afked-probe, updatesign) were tracked in the public repo. They are removed and ignored, and a new test checks what each file is.
- **Next:** Endless Adventure (levels, loot, Legendaries, save and resume).

## 2026-12-13 — v0.78.1: trivia approved and open
- **Founder, from the review sheet:** "remove repeat questions, all the rest should be good".
- **One more repeat removed:** my "plague from Zul'Gurub → Hakkar" asked the same fact as "Which raid contains Hakkar?".
- **Approved:** all 79 NPC and 537 Loremaster questions are marked verified by the founder.
- **Name That NPC merged into Loremaster Trivia** (founder): each NPC is a question with two clues, four same-kind names, and the third clue after the answer. 29 plain place questions that repeated them were removed, leaving 587 questions.
- **Rewards in the top strip:** the equipped title, frame, background and bar style show in the level strip (founder).
- **No class pins:** the catch-up shows every class, as if all were pinned (founder).

## 2026-12-13 — v0.78.0: The Tavern (founder handoff) and your trivia questions
- **Side Quests:** the Arcade is renamed. On WoW Forever it's The Tavern: a menu entry with a tankard icon, plus a tab on the briefing with the WoW games only (founder: "on wow forever main screen there needs to be a tab for the wow games only").
- **Tavern page:** the header, Today's Tavern Quest, Hall of Legends (personal bests and accuracy), nine titles, the handoff's lines and Back to Azeroth.
- **Trivia:** Loremaster Trivia is the trivia game, sized to your flight. Practice asks unseen questions first, and explanations show after an answer.
- **Questions:** the founder's 962 questions are merged with no repeats (481 unique), so the bank holds 538, all drafts awaiting review.
- **Still waiting:** Hall of Legends global rankings and Tavern Legend need the approved score server. The 1,000-question target and Forever-exclusive questions need verified sources.

## 2026-12-13 — (shipped in v0.78.0) the founder's trivia questions, no repeats
- **Founder's file:** 962 Classic-baseline questions, every one marked unverified_on_forever.
  - 389 repeated a question already asked (the same template on the same subject).
  - 92 asked the same fact backwards ("Which dungeon holds X?" and "Which boss is in Y?").
  - 481 unique questions remain, merged into Flight Path Trivia as drafts with their explanations.
- **My drafts:** one of mine repeated a fact from the file (Everlook in Winterspring) and was dropped.
- **The bank:** 538 questions, none repeating. TestNoRepeatedTrivia guards against new repeats.
- **Review sheet:** a new tab, "Your questions (no repeats)".

## 2026-12-13 — v0.77.0: Arcade trivia, multiple choice and hard
- **Founder:** "make the trivia multiple choice but make it really hard" and "the flight point trivia is trivia for you to do when you are on a flight path".
- **Name That NPC:** four names per mystery, the wrong ones of the same kind (raid bosses against raid bosses); keys 1–4.
- **Flight Path Trivia:** pick your flight (1, 2 or 3 minutes) and answer timed WoW questions until you land, with a speed bonus.
- **Questions:** a new 58-question draft bank. The review sheet now has a tab for each game.

## 2026-12-13 — v0.76.0: AFK Arcade (founder handoff) + Flight Path Trivia; item job retries
- **New tab:** Arcade in the menu, with a controller icon.
- **Landing page:** the level and XP bar, The Daily Sweat, five game cards (Daily and Practice), personal bests and recent unlocks.
- **Games:**
  - Don't Stand in the Fire: 7 hazard kinds, every one warned, difficulty stages past 90 s.
  - Skill Issue: 30 s, seeded targets, full statistics.
  - Loot Goblin: a 7×5 bag, drag, rotate, pass and throw away; 60 s.
  - Name That NPC and Flight Path Trivia: three clues, typed answers. Questions are drafts awaiting the founder's review, so these two show "being checked".
- **XP and rewards:** Arcade XP in the one XP system, 28 achievements, 14 cosmetics, results with share text and a score card picture.
- **Rules:** runs pause on focus loss or minimize; nothing starts on its own.
- **Leaderboards:** designed and costed only (docs/proposals/ARCADE-LEADERBOARDS.md); awaiting founder approval.
- **Weapons:** the weekly Blizzard item job now retries throttled calls and logs each item it can't get. 21 of 266 items had failed, including BiS weapons.

## 2026-12-13 — v0.75.1: weapons on BiS sets
- Founder: "weapons aren't showing on BIS talents / gear". The weapon row drew icons only, so a slot read as empty until its picture loaded (and stayed empty for a weapon the item file lacks). Each weapon now has its name and enchant under its icon, from the set when the item file doesn't have it yet.

## 2026-12-13 — v0.75.0: the tester's v0.73.1 scorecard (P0 first)
- P0: Build Lab fields take typing (they had no keyboard route) and Ctrl+Z / Ctrl+Y undo and redo; global game search finds any catalog game from any briefing; Elden Ring names survive (inline bold kept), no "→" without a name, verb-based direction, month-old patches never NEW.
- P1: GTA 6 out of GTA V (removed from every surface); press articles about other games off-topic (Armored Core); merch, tech help, Refer-a-Friend and player cards as asides; pulled offers aren't rewards; one count for header, body, "more in What's New" and the end line ("That's everything new" instead of "All caught up" under unread news); sanitizer on catch-up details (chapter times, "Nerfed:", "Reported by"); closed catch-up rows carry their first key line.
- P2: gear pickers by class armor (the item job now records armor type), the item list replaces the doll while open, "Wrist enchant:" in compare.

## 2026-12-13 — v0.74.0: founder's morning review
- Data files (talents, items, builds) check for a newer copy hourly with If-Modified-Since: the 245-item file had waited a day on the founder's PC, so BiS sets showed without stats or icons.
- Character panel: full item names (two lines), the enchant below in green, the tooltip says where to find the item's source; healing and spell damage merged into one line each.
- Call of Duty: Zombies removed from every CoD profile; Meta Changes first; mode chips filter creator picks; creator picks only in Best Loadouts; at most two picks per video before filling; 4 more creators (Metaphor, TheXclusiveAce, JoeWo, Westie; handles confirmed on YouTube); the Gunsmith lists guns creators name even without attachments (attachments at the video's moment); "WZ.55 Striga" keeps its WZ.
- Worth Watching shows its thumbnail: the most-watched videos' thumbnails are fetched, not only the 40 newest.
- Counter-Strike: a line under a catch-up row that an earlier row said is dropped. Arc Raiders: the latest-patch card's TL;DR line isn't repeated below.
- Header: "Help make AFKed better" in full at Standard; its sparkle at Compact (the Settings gear moves to the profile menu there). Reopening from the minimized icon is instant (the crossfade from the loading frame looked see-through).

## 2026-12-12 — v0.73.1: item data from Classic when Forever lacks it
- The v0.73.0 item job found the WoW Forever namespace's adventure journal empty (0 instances) and 215 of 266 items missing. The job now tries Classic Era's and Classic's namespaces for missing items and for the journal; such items say "Stats from Classic Era's item data; WoW Forever may differ."

## 2026-12-12 — v0.73.0: sets, enchants and compare (founder: "add BIS gear and enchants … compare … + or minus … pieces of gear … where the gear is from")
- Character panel: "Wear a set" (BiS, pre-raid BiS and dungeon gear per spec, enchants included, from the weekly Warcraft Logs job); enchants per slot (what top players use; stats read from the enchant's name); the slot picker compares each item with the one you wear (+/− per stat) and says where it's from (adventure journal: boss and instance; else its Wowhead page).
- Build stats: "Talents + gear", "Talents" or "Gear"; compare with saved builds, top players' talents or any set; Yours / Theirs / +/−; the different pieces and the different talents listed.
- Item data job (`cmd/wowtalents -items`) now also reads the adventure journal: every raid and dungeon item with its boss and instance. If the Forever namespace has no journal, items keep the Wowhead link.

## 2026-12-12 — v0.72.5: "Hunter perk" (founder: "Call of duty doesn't have hunters")
- Changes name their kind from the next line of the notes (INTEL-RULES 43).

## 2026-12-12 — v0.72.4: summary keeps the notes' order
- Found in the live capture: "Warlock Drain Life and Lunar Fire · Nerfed: Warlock (3 changes)". Moving the headline's line first broke the notes' class headings; the distiller now reads the notes in order.

## 2026-12-12 — v0.72.3: the catch-up sums up (founder review)
- `briefing.DistillStory` (INTEL-RULES 42): catch-up rows group changes by class, consumables, pets and raid ("Buffed: Mage and Priest absorbs, Warlock Drain Life · Easier: Hyjal Summit"); opened, every change with its size. Sections and cards keep the sized summary. 27 cached games: 0 audit issues.

## 2026-12-12 — v0.72.2: whole summaries in the catch-up
- Catch-up change rows are no longer cut at two lines; buffs and nerfs get lines of their own. Echoed headline changes stay on the card, not in a second catch-up row.

## 2026-12-12 — v0.72.1: one summary everywhere (founder review)
- The catch-up, the patch section and every tab's card use one summary (INTEL-RULES 41): every change with its size, ranked sizes as "up to", subjects that say what changed, headline lines first, official hotfixes keep their changes. 27 cached games audited: 0 issues.

## 2026-12-12 — v0.72.0 (released 2026-12-12): Build Lab (founder: build, compare and share)
- Build Lab, Call of Duty: the loadout builder is now a Gunsmith. The weapon across the middle with its ten attachment slots above and below, attachment pips (5, more needs Gunfighter), a Close/Mid/Long range read (the source's own word first, else the attachment names; no weapon stats bundled), "Top loadouts right now" ranked by AFKed (sources naming the weapon, patch buffs/nerfs, recency) with Use and Compare (slot by slot, range verdict). Outreach drafts for WZStats and sym.gg in docs/proposals/COD-DATA-OUTREACH.md (not sent).
- WoW Forever talents look and behave like the game's talent frame: square icons with the rank in the corner (green learnable, gold maxed, dark out of reach), bent gold arrows, and the game's hover tooltip (rank, gold text, "Next rank:", red requirements, "Click to learn").
- Build stats beside the trees: what each held rank adds, read from Blizzard's talent text, added up by stat; compare with any saved build of the same class (Yours / Theirs, the better value green).
- Every tab condenses like the catch-up (founder): story cards show AFKed's points instead of article text (INTEL-RULES 39); founder's 27 cached games: audit still 0 issues.
- Not yet: comparing with top players' builds (Warcraft Logs numbers talents differently; no matching table, so nothing is guessed), the character panel with gear, base stats per level (no permitted source yet), Call of Duty Gunsmith (data source decision with the founder).

## 2026-12-12 — v0.71.0: state repair, one identity per game, XP rule 3, intelligence, overlay chrome, close behaviour, notification gate, settings v2, static edge (built)
- `schemaVersion` 2, migration runner with backups and atomic writes (ADR 0024); every store write is tmp → fsync → rename.
- One-time repair: proven level restored from carry (founder: Lv 15), `xp.grandfathered`, one "Progress restored" notice; streak from briefing days or challenges (founder file 4/4).
- Rule changes never lower a level (`xp.HoldLevel`, property test). Fixtures: v0.67 (synthetic), v0.69 and v0.70 (founder's real file, personal data removed).
- Dry run on the founder's real state.json: Lv 15, 3,165 XP from carry (4,830 left), streak 4/4, backup written, games and unlocks unchanged.
- PR-2 (P0.2): one identity per game. Call of Duty is a hub with titles as editions (`steam-1938090@bo7`, `@bo6`, the WoW model); detection, the Steam flag and the library all resolve to it; playtests/servers/Epic IDs dropped; strict title filter on every source (50-headline fixture, 100%); My Games shows one CoD entry; migration 002 merges saved keys (founder's mastery 380) and rewrites builds.json; hub Toolkit tools serve each title. ADR 0025.
- PR-3 (P0.3): the existing `briefing.State` machine kept; the layout now draws exactly one state block (the "Everything else" grid re-drew it). Footer: "Updated 4m ago" only (a manual refresh's own result still shows). Cold start is checking until a check fails; offline with a cache shows the saved briefing plus one banner; E4 shows the Toolkit; empty What's New/Events/Community tabs hide (Watch, Meta, Toolkit always have modules); a saved briefing older than 3 h refreshes on open; catalog games are never "Not the right game?". Deferred: the 30-min stale window for "Today card" games (no such card yet); Fall Guys official news has no feed AFKed may read (link in Toolkit); Destiny 2 sources need a live check.
- PR-4 (P0.4): XP rule 3 (ADR 0026): real play only, 100 per event, weekly challenge, launch-based genre achievements, faster-start curve with a year to Lv 100; launch XP after 5 min of play, Time to Play after 10 s; signed history; Seen trimming fixed (a year of events: 49 s → 1 s). Founder's real file: Lv 15 (rule 3), streak 4/4, 5,765 still queued. Removed the v0.69 video/minimize/search/Meta/link challenges (handoff: challenges pay for real actions only).
- Intelligence: what's important (founder, 12:18: "the biggest issue right now"). Checked against the founder's real cached briefings (WoW Forever, CoD, Overwatch 2, PoE2, CS2). Catch-up now orders by importance tier before variety, shows headlines or the article's own changes (never lifted body sentences), drops asides and human-interest filler, names what a bare "update" changed, never takes a future patch as the latest, strips correction notes and section labels, and keeps numbered sibling games out. INTEL-RULES 17–22.
- Intelligence pass 2 (all 28 cached games): the same change said once across the briefing (foldRepeats; founder, 12:36); Story.Line() is the headline or the article's own changes everywhere; junk lines (glued bylines, editor notes, Steam update boilerplate) dropped; latest patch only a patch; patch rows need a player-facing change; past-dated, repeated and tag-only rows out; lead story filtered like the rest; Next Move only live, actionable things. INTEL-RULES 23–28. Destiny 2: the cache shows a final update (June) and shutdown coverage; a "this game has ended" state is a follow-up.
- Intelligence pass 3: `briefing.Audit` checks every rule on a whole page; `cmd/afked-audit` runs it on a cache folder (founder's 27 games: 34 issues → 0); CI's validation report runs it on live sources for every flagship game. Modules now follow the catch-up's rules. Destiny 2 (founder correction: live service ended, game not shut down): history is never dropped for age, the catch-up shows the latest word on quiet games, and a curated sourced status line ("Live-service updates ended with Monument of Triumph…", Bungie). INTEL-RULES 29–31.
- Briefing shape (founder answers, 13:21): optional pinned classes (WoW Forever/Classic/Retail profiles; "Pin classes" on the catch-up; pinned changes first, nothing hidden); esports placed per game from its profile; catch-up 3–5 lines, up to 7 for more gameplay changes, ordered by importance; viral video on the first tab (test). INTEL-RULES 32–35. Audit on the founder's 27 games: 0 issues.
- Intelligence pass 4, the reader (what opens when you click a story): key points and quotes follow the catch-up rules (rules 36–38): labels and lead-ins removed, ability names whole ("Power Word: Shield (+30%)"), "(was 10%)" sized, no link titles, debris, signposting, cut-off or headline quotes; a cumulative hotfix post no longer repeats the earlier days. `briefing.Audit` now checks every reader on the page; founder's 27 cached games: 0 issues.
- PR-5 (P0.5): Toolkit stars and pins belong to a game (ADR 0027). Migration 003 (schema 4) places the old global lists using where each site was opened; dry run on the founder's real file: `{"bnet-wow@forever": ["curseforge-wow"]}`, nothing left unplaced. "Pin for all WoW editions" on pinned multi-edition sites; render guard drops unmapped tools. Reverses the 2026-12-11 "favorites follow you" behaviour, as the handoff asks.
- PR-6 (P0.6): Esc is a stack (search, menus, story, expanded card, XP panel, side menu, Settings/pages, then collapse like Time to Play). Every minimize lands the icon's open button where "-" was; Discord 50 px away, 400 ms debounce, clicks ignored for 600 ms after a collapse/expand. One overlay height per session (clamp(min(pct,80%)×screen, 560, 960)), footer pinned. Toasts in a lane below the tab bar, 3.5 s (7 s with Equip now); game title on one line with ellipsis. Time to Play collapses over 0.72 s (instant with reduced motion). XP panel ≤ 320 px and ≤ 40% high below the tabs, the page moves down under it; next reward = the next level that has one. Tooltips hide on scroll, Esc and click. Scheduler: unchanged feeds back off ×2 up to 4× (304 or same content), opening from the icon follows each source's schedule (stale-while-revalidate) instead of re-reading every feed.
- PR-6b (P0.7–P0.9, ADR 0028): X follows "When I close AFKed" (tray default, small icon, Quit); Time to Play adds tray and Quit; Esc and "-" never quit; tray says "Quit AFKed"; Settings opens with a running-status row and Quit. One-time tray hint, never over a game. Notification gate: nothing over fullscreen/borderless games, Focus Assist, quiet hours (new, off by default) or past the hourly cap (new: 2 / 4 / no limit); sound at most once per 15 min. settings.json schema 2: every key written, backup first, height cap 80%, fullscreen reminder on. Visible "Show sponsored picks" toggle; About copy fixed. Dropped (founder): post-session recap. Deferred: batch delivery when the gate opens, pause durations, Settings search, Manage games.
- PR-6c (ADR 0029): the $0 static edge. `cmd/afkedge` + `edge.yml` (every 2 h, Cloudflare Pages `afked-api`, ≤ 372 deploys/month of the free 500) publish one file per game; the app reads it first only with the beta switch on, falling back to the sources. Deferred: hotfix differ, Tier A/C, manifest client, removing direct fetching; needs the founder's DNS record for api.afked.ai.
- Decisions (founder, 2026-12-12): XP curve "faster start, year to 100" (PR-4); restore Lv 15 paid from carry; streak = briefing day or challenge done; §2C as the $0 static edge (PR-6c, needs a Cloudflare account and DNS from the founder).

## 2026-12-12 — v0.70.0: full-width progression strip, Forever talent icons and rank texts
- XP moves into its own row under the toolbar (`xpStrip`); panel lists cosmetic unlocks.
- Forever talents: detail card (current/next rank, needs), icons from Blizzard's image server (≤30-day cache).
- "Finish a briefing" challenge completes on Time to Play.

## 2026-12-12 — v0.69.0: daily challenges and day streaks
- Three daily challenges (pool of 12), all-three bonus, day streaks with milestone cosmetics (`internal/xp/daily.go`); panel, Journey and XP bar show them (`internal/layout/daily.go`).
- Activity signals from the overlay (minimize, reopen, search, Build Lab, Meta) and video opens.

## 2026-12-12 — v0.68.0: XP bar redesign, WoW Forever talents + gear, slower leveling, every cosmetic working
- XP bar handoff: large header component + progression panel + fill/level-up animations (`internal/layout/xpbar.go`, `overlay/xpui.go` barAnim).
- WoW Forever talent calculator on Blizzard's Forever data (`buildlab/classic.go`, `layout/forever.go`), share links open on `afked.ai/build/`.
- WoW Forever gear progression from the Warcraft Logs job (pre-raid snapshot, raid zones, PvP link-out).
- Leveling: a year to level 100 (rule version 2, carry, migration). Notices drop down and fade. Every cosmetic renders; AFKed Inferno at level 100.
- No counts on topic tabs; specific topics don't borrow catch-all kind words.

## 2026-12-12 — v0.67.0: AFKed XP, Build Lab, WoW talent calculator, Personality Engine V2 (+ v0.66.0 Discover)
- AFKed XP (ADR-0022), Build Lab (ADR-0023) with the WoW Retail talent calculator on Blizzard's Game Data API (CI builds the file at each deploy; never committed; 30-day limit enforced in the app).
- Personality Engine V2: game-aware end-of-brief and share copy (`internal/personality/footer.json`); share XP is +50 once per local day.
- CI flagship gate tolerates shortfalls fully explained by upstream outages (`TestFlagshipOutage`).
- v0.66.0 never shipped (upstream outages on CI); its Discover work is in this release.

## 2026-12-12 — v0.66.0 (folded into v0.67.0): Discover built for every game (founder brief)

- 156 intelligence profiles (153 games + WoW editions) in `internal/catalog/profiles.json`; `briefing.tagIntel`/`IntelTopics`; `layout.intelModule` on Catch Up (topic chips, mode switch, answers first, trusted sources); guides claimed from catch-up/Next Move; spoiler masking; profile sources in Toolkit + CI link check; Discover gallery + measured coverage workflow. Six games added. ADR-0021, docs/GAME-PROFILES.md.

## 2026-12-11 — v0.65.0: headlines name every change, ended items aren't opportunities, logos everywhere, one-game auto refresh

- `briefing.ChangeSummary` + `intel.ChangeSubject`: 2+ balance changes → "Buffed: A, B and C". `sources.HighlightLimit`: change-list headlines keep 10 lines. `intel.IsOver`: removed/ended → Updates, never Events or "Join". Briefing logo from the same Steam app as My Games (`steamIDLocked`), brand logo fallback (`LogoAlt`). Idle background prefetch of other games removed. INTEL-RULES 12–13.

## 2026-12-11 — v0.64.1: plain-words game changes reach the briefing

- `intel.reLiveChange`: "…Now Live / adjustments / reductions…" from press = Updates (was Community → dropped). Verified on the founder's real cache.

## 2026-12-11 — v0.64.0: When I exit a game (keep open / minimize)

- `store.Overlay.ExitMinimize`; `app.onStop` keeps the overlay (a.last) or calls `UI.Minimize()`; ADR-0020.

## 2026-12-11 — v0.63.5: Follow pill removed from video rows (founder)

## 2026-12-11 — v0.63.4: Share copies https://afked.ai/download/

## 2026-12-11 — v0.63.3: Discord button falls back to discord:// when Windows refuses focus

## 2026-12-11 — v0.63.2: count opens what's new; Discord helper windows; no flash

- Mini count = button (Catch Up top). Discord: tool/cloaked/tiny windows ignored; topmost before minimize + game refocused; repaint-only lit state. Notification decisions logged.

## 2026-12-11 — v0.63.1: player refreshes read every source; patch notes every 30 min

- `sources.reuseCached`: launch/Refresh bypass the 15-min share window and freshness hints (conditional GET; Retry-After respected). News + patch 30 min; Wowhead news = news; AutoCheck 10 min.

## 2026-12-11 — v0.63.0: right-click text menu; arrow keys walk tabs

- `layout.TextMenu` + `winapi.ContextMenu`; `layout.NextTab`, `ArrowScroll`; a tab click takes the keyboard (not over exclusive fullscreen), Esc returns it.

## 2026-12-11 — v0.62.0: Share AFKed (organic sharing handoff)

- `layout/share.go`: side menu above Settings + end of briefing; copies https://afked.ai/; 180 ms copied state for 3 s; no network, no sound.

## 2026-12-11 — v0.61.2: cleaning sweep at every publish

- AFKed.exe gains version details + manifest (`cmd/mksyso`); predeploy step 10 (local sweep); CI: Defender + ClamAV + govulncheck on every build.

## 2026-12-11 — v0.61.1: Discord/CurseForge "up" = showing over the game

- `discordapp.OnTop` (front, or above the game in z-order); buttons minimize what the player opened themselves; log lines per press.

## 2026-12-11 — v0.61.0: saved videos, Follow, Newest first, faster wheel

- Video star → save (Watch › Saved); Follow pill → favorite creator. Watch opens with Newest; new-since-last-played first everywhere; Top picks from newest videos; wheel 96 px/notch.

## 2026-12-11 — v0.60.4: light mode toned down

- Light tokens: #D2D2DD behind, #F7F7FA cards, deeper borders and muted text (founder: "still too bright").

## 2026-12-11 — v0.60.3: full overlay steps behind Discord (no tuck)

- Founder: Discord must never minimize AFKed. `yieldToDiscord`/`zAfter`: the full overlay sits just below Discord while it's in front; topmost again otherwise.

## 2026-12-11 — v0.60.2: Discord from the full overlay tucks AFKed

- Topmost AFKed hid Discord's open/minimize behind its panel; opening Discord (or sharing) from the full overlay now minimizes AFKed to the icon, Discord button under the pointer (`tuckForDiscord`, `miniButtonCentre`).

## 2026-12-11 — v0.60.1: squarer small icon; logo click area

- `layout.MiniRadius` = 10 for the small icon; the game logo/name refresh area is exactly what's drawn (`UIState.ImageSize`).

## 2026-12-11 — v0.60.0: Start minimized

- Settings › General › When a game starts: Start minimized (`store.Overlay.StartMini`; `app.present` → `UI.ShowMinimized`; `overlay.showMini`). The launch result fills the count quietly; opening it early shows the loading screen.

## 2026-12-11 — v0.59.0: Soft Landing, text selection, shortcut always on

- Soft Landing (handoff 09E, ADR-0019): `layout.MiniLand` pose + `LandAt` choreography; `overlay.lander` state machine; event-driven (client and non-client leave tracking), one inactivity timer, one frame timer; DND-aware; reduced motion supported.
- Text boxes: `layout.TextSel` caret and selection; mouse placement and drag (OpEdit markers map the pointer to characters), double-click selects all, caret keys.
- Overlay shortcut: no Off (`hotkey.Presets`, `hotkey.Normalize`).
- Before/after recording rendered at 60 fps from the layout code.

## 2026-12-11 — v0.58.2: CurseForge (Overwolf edition) + Discord on the resting icon

- CurseForge opens via its Start menu shortcut / registered command with arguments (founder's is the Overwolf edition); toggles minimize by program or title; shows a tray-hidden window.
- The resting "powered by" chip passes clicks to the control underneath; hover opens it immediately.
- Tests: TestCurseForgeOverwolfEdition, TestCommandArgsKeepAppID, TestRestingIconClickReachesDiscord.
- Also checked on the founder's PC (read-only): YouTube channel feeds were last read at 13:45 local, so videos are refreshing; the stale "Top picks" come from how picks are chosen (views-weighted, chapters only), not the schedule.

## 2026-12-11 — v0.58.1: menu logo closes the menu (no refresh)

Details: docs/releases/v0.58.1-cost.md.

## 2026-12-11 — v0.58.0: same-size compact icon with crossfade, art for non-Steam games, Discord button lights

Details: docs/releases/v0.58.0-cost.md.

## 2026-12-11 — v0.57.0: light mode polish, CurseForge launch fix

Details: docs/releases/v0.57.0-cost.md.

## 2026-12-11 — v0.56.0: compact "powered by afked.ai" icon, polished side menu

Details: docs/releases/v0.56.0-cost.md.

## 2026-12-11 — v0.55.0: no loading flash on reopen, game name refreshes, wordmark on the icon, Pulse button when unlocked, better discovery

Details: docs/releases/v0.55.0-cost.md.

## 2026-12-11 — v0.54.1: reopen keeps your place, custom move key

Details: docs/releases/v0.54.1-cost.md.

## 2026-12-11 — v0.54.0: game art for all games, favorites-only side menu + Briefing, global Toolkit favorites, CurseForge toggle

Details: docs/releases/v0.54.0-cost.md.

## 2026-12-11 — v0.53.2: sound preview, Customize defaults to all, Exit row removed from Settings

Details: docs/releases/v0.53.2-cost.md.

## 2026-12-11 — v0.53.1: hotfix, minimize/open during loading froze it

Details: docs/releases/v0.53.1-cost.md.

## 2026-12-11 — v0.53.0: notifications while closed, wide Catch Up, Buff label fix

Details: docs/releases/v0.53.0-cost.md.

## 2026-12-11 — v0.52.0: signed automatic updates (off until setup), Exit AFKed

Details: docs/releases/v0.52.0-cost.md.

## 2026-12-11 — v0.51.0: signature notification sound, notification settings

Details: docs/releases/v0.51.0-cost.md.

## 2026-12-11 — v0.50.1: hotfix, launch froze in v0.50.0

Details: docs/releases/v0.50.1-cost.md.

## 2026-12-11 — v0.50.0: Meta ranking videos, tailored search, follow creators, teaser, smooth scroll, both-edge resize, Share to Discord, CurseForge app

Details: docs/releases/v0.50.0-cost.md.

## 2026-12-11 — v0.49.0: game art fixed, 12 suggestions, favorite games, clearer Watch filters, Ctrl+A/C/V

Details: docs/releases/v0.49.0-cost.md.

## 2026-12-11 — v0.48.0: shortcut switches to the icon, reuse open browser windows, tagline on feedback

Details: docs/releases/v0.48.0-cost.md.

## 2026-12-11 — v0.47.0: Time to Play minimizes, more site icons, middle-drag scrolling

Details: docs/releases/v0.47.0-cost.md.

## 2026-12-11 — v0.46.0: automatic refresh rules, startup loading fix, maximize button, pins under the top bar

Details: docs/releases/v0.46.0-cost.md.

## 2026-12-11 — v0.45.0: search everything, site icons, pinned tools, grouped header, Discord raise, new-while-minimized

Details: docs/releases/v0.45.0-cost.md.

## 2026-12-11 — v0.44.0: custom shortcut, quick fade, starred tools on the minimized icon, tab order, pill drag fix

Details: docs/releases/v0.44.0-cost.md.

## 2026-12-11 — v0.43.0: tier sets, Discord button, smarter minimized icon, cod25 cleanup

Details: docs/releases/v0.43.0-cost.md.

## 2026-12-10 — v0.42.0: content integrity, minimize, streamlined Settings, more videos, debug pass

Details: docs/releases/v0.42.0-cost.md. Lessons: docs/INTEL-RULES.md.

## 2026-12-10 — v0.41.0: organized Watch, guide videos in Meta, community in Toolkit, builds vs loadouts

Details: docs/releases/v0.41.0-cost.md.

## 2026-12-10 — v0.40.5: catch-up quality from the founder's WoW: Forever review

Stale maintenance dropped, grouped facts in the dropdown, caption-only shorts out of the catch-up, raid "drops" not rewards. Details: docs/releases/v0.40.5-cost.md.

## 2026-12-10 — v0.40.4: light mode background fixed on Windows 11

Details: docs/releases/v0.40.4-cost.md.

## 2026-12-10 — v0.40.3: real Trending, correct YouTube links, better short names

Details: docs/releases/v0.40.3-cost.md.

## 2026-12-10 — v0.40.2: Discord for 114 games, Ctrl+drag, logo refresh, last changes for every game, wider creators window

Details: docs/releases/v0.40.2-cost.md.

## 2026-12-10 — v0.40.1: Discover, WoW Forever toolkit, Community-only Discord, fuller Watch, honest footer

Founder feedback on v0.40.0. Details: docs/releases/v0.40.1-cost.md.

## 2026-12-10 — v0.40.0: navigation, favorites, resize, quiet games, sharpness

Seven tabs (Catch Up default, More removed), Watch with global creator favorites, Toolkit tab, About page, a single-row scrolling tab bar on narrow widths. Drag-to-resize edge plus quick sizes in the profile menu. Quiet games reach back up to 3 years with dated history. Guide detection needs teaching intent (CS2 "Bot Farm"). Discord capped at 2 in toolkits. Pixel-snapped rendering. Details and migration: docs/releases/v0.40.0-cost.md. Popularity handoff filed: docs/proposals/game-popularity-plan.md.

## 2026-12-10: v0.39.0 Resources (universal toolkit) and top-25 creators
- Founder handoff "AFKed Resources Engine": Resources page above Settings for every catalog game. It combines a curated, edition-aware registry (95 tools, 31 games, 95/95 links passed the CI check) with a universal layer from verified catalog data. All 147 games have a toolkit. Search, intents, categories, My Toolkit (local stars), Essentials. Weekly CI link check. Plan, coverage and unresolved items: docs/proposals/resources.md.
- Founder: "for creators, give me a scroll down of say the top 25". The list is now compact and scrolling, capped at 25. A CI snapshot from the YouTube Data API's free quota is built but off until the founder adds a key.

## 2026-12-10: v0.38.1 (founder feedback on v0.38.0)
- Event labels (Reward/Shop), sources only on media articles (articles open on the outlet's site), Creators tab, Game Discovery = your games (opens their briefings), spacing under "since earlier today". Report: docs/releases/v0.38.1-cost.md.

## 2026-12-10: v0.38.0 released
- Founder: "lets see version now". Ships Intelligence 2.0 Phase 1 (catch-up, Next Move, depth), light mode, the approved tagline, the feedback page (local only until the endpoint exists) and the de-duplication fixes. Report: docs/releases/v0.38.0-cost.md.
- Site: the old Edge/Before You Play card images are replaced by catch-up and Next Move captures (same file names; CI recaptures).

## 2026-12-10: Light mode (Settings › Overlay › Appearance)
- Founder: "in the settings, add a light mode option, but keep it default dark". Settings › Overlay › Appearance: Dark (default) / Light, saved on this PC (`settings.appearance`).
- How: the overlay is laid out as always, then every colour is mapped once (`layout.Lighten`). Design-token colours use designed light values from `design-tokens/tokens.json` "light" (generated into `lightPalette`; the logo becomes the brand's light lockup, action purple + midnight). Tints get their lightness inverted. Text on dark or purple fills (Time to Play, selected chips) stays white. Images are untouched. Scrollbar and window border follow.
- Covers the briefing, every page, the launch animation and Time to Play. Tests: `TestLightModeOptIn` (dark default; same layout; text contrast ≥ 4.5:1; white text on Time to Play).
- Not yet seen on a real Windows PC.

## 2026-12-10: Intelligence Engine 2.0, Phase 1 (composition)
- Founder handoff "AFKed Intelligence Engine 2.0". Audit and plan: `docs/proposals/intelligence-2.md` (most of the pipeline already existed: facts with before/after values, clustering, confidence, expiry, never-recycle).
- Problem found in today's render: the Winter Solstice event appeared four times on the Overview, the patch twice, the recoil change twice, and nothing marked the top development.
- New `briefing.Compose`: a confirmed critical alert (official or 2+ outlets only), **The 30-second catch-up** (3–5 rows, the top development first and larger, its biggest sized change shown without a tap), and **Your Next Move** (one ranked list; verified deadlines first; store deals after in-game actions; countdowns only from verified end dates). Every story appears once on the page. Rows expand in place: details, what to do, the source and "Read it in AFKed", or an honest note when only a headline was available.
- Depth switch **Quick / Full / Sweaty**, saved on this PC (`settings.briefDepth`). Quick: alert, catch-up, next move. Full (default): everything, each story once (founder 2026-12-07: everything open on launch). Sweaty: every row opened. Same cached data; switching never fetches.
- Replaced at the top: Before You Play, the Edge card, Opportunity Radar, What to Try Today (their data feeds the catch-up and Next Move).
- Tests: `briefing` TestComposeEachStoryOnce, TopDevelopmentFirst, ExpiredRewardRemoved, UnknownExpiryNoCountdown, AlertNeedsConfirmation, NoRepeatOnRelaunch, IsPure; `layout` TestOverviewEachStoryOnce (400 and 760, Quick and Full), TestOverviewDepths, TestCatchUpExpands. Also fixed a crash in the unreleased feedback page (empty note) with `TestFeedbackSentWithoutNote`.
- Not yet verified on Windows: performance baseline and 125%/150% screenshots.

## 2026-12-10: AFKed Pulse (Make AFKed Better) and the new tagline
- Founder handoff "AFKed Pulse": Phase 1 built. Header button **Make AFKed Better** (left of the lock), feedback page with four categories, a 2,000-character box (Enter for new lines, Ctrl+V pastes), unchecked-by-default technical details with an exact preview, Send Feedback, rotating confirmations that auto-close. Local outbox with limits, de-dup and back-off; nothing is sent until the endpoint is set (`pulse.Endpoint` is empty), and the catalog kill switch `"pulse"` stops it. Settings › Privacy & data › Reset feedback ID. Privacy text updated.
- Service: `services/pulse-worker` (Cloudflare Worker + D1 schema, allowlist validation, spam flags, hashed-address limits, token-protected export for the review session); manual deploy workflow. Waits on the founder's free Cloudflare account and secrets (docs/proposals/pulse.md).
- Founder "Official Brand Messaging Update" ("dont change the logo or colors, just the new slogan"): approved lines live in `internal/brand` (Slogan "You were AFK. We weren't.", Tagline "Built by sweaty no-lifers. For hardcore casuals."). App: Settings footer, loading rotation (u-21), feedback page, About/version box, installer comments. Site: hero headline now in the approved capitalization with the tagline as a small purple line above the lede; footers on every page carry the tagline instead of repeating the slogan; share-image script text. Logo and colors unchanged.
- Tests: `internal/pulse` (privacy unticked, allowlist keys, sanitising, limits, service failure, injection-as-text, confirmations), `layout` TestPulseButtonInHeader / TestFeedbackPage, `overlay` TestPulseDiagnostics, `brand` TestApprovedLines, `personality` TestTaglineInRotation, Worker `npm test` (5).

## 2026-12-10: AFKed.ai homepage redesign and sharper screenshots
- Founder: "update the site images? it looks super Claude-ie, improve the site." The old page used every template tell (mono "[ 01 ]" labels, grid backdrop, ticker, chips, identical cards, purple slab CTA), and its screenshots were rendered in DejaVu Sans because the Linux capture runner has no Segoe UI or Inter.
- New homepage (`Main.dc.html`): original generated dusk landscape as "your screen", the real briefing animating into the top-right corner (loading, then briefing), four real feature captures each on a different crop of the scene, a list of 28 real game names linking to their pages (plus all 147), Launch. Scroll. Play., latest patch notes, FAQ (same Q&A, FAQ JSON-LD unchanged), and a closing "All caught up. Time to Play." on the same scene with no overlay. Archivo (OFL, self-hosted) for headings, Inter for body.
- Screenshots: `marketing-images.yml` installs `fonts-inter`, so captures render in Inter instead of DejaVu Sans; the workflow was dispatched to recapture.
- `scripts/site-notes.py` follows the new notes markup. Cost $0 (fonts OFL, image generated locally).
- Founder: "make the headers funny about the games it is showing". Section headings now riff on the games in each screenshot: "Read this before you stand in the fire.", "Your main got nerfed. Find out before champ select." (League), "Know what's broken before you drop." (Fortnite), "Enemy UAV online. Yours, too." (Call of Duty), "The good videos. Skip the 40-minute intro." (WoW), "Works with your one-more-match rotation.", "Questions from the lobby". Brand lines unchanged (You Were AFK. We Weren't. / Launch. Scroll. Play. / All caught up. Time to Play.).
- Founder: "still want the site to show like it's in a game, similar to before, it needs to make sense" and "all the other images should be animated too". The hero is now a 16:9 game screen: the scene plus an original made-up HUD (player frame, quest log with "Catch up on the patch (done)", party chat where the healer asks what changed, action bar, a cloaked character) with AFKed loading and then the real briefing in the top-right corner, looping. A caption says the game and HUD are made up and the briefing is real. Each feature panel is a small game screen: AFKed's "checking" pill, then the real card slides into the corner, on a staggered 10 s loop; the scene drifts slowly. Reduced motion turns all of it off.
- Founder: the playing-a-game screen isn't needed on mobile. Under 900 px the scene, HUD and character are hidden; the real briefing (with its loading animation) shows on its own.
- Founder: no words on the HUD, and a different HUD per game as it launches ("for WoW how it is, for COD a radar and gun"). Seven wordless, made-up HUDs (`siteexport.hudFor`, test `TestHudFor`): fps (radar sweep with pinging enemies, crosshair, rifle, armour plates, ammo pips: Call of Duty, VALORANT, Rainbow Six Siege, CS2…), moba (minimap, champion panel with cooldowns, lane minions: League, Dota 2), souls (HP/FP/stamina bars, equipment cross, boss bar, knight: Elden Ring), horror (generators, survivor portraits, skill check, red pulse: Dead by Daylight), arpg (life and mana orbs, flasks, skill bar: Path of Exile 2, Diablo IV), sport (Rocket League) and mmo (default). Each game launch fades from black and the scene is tinted to fit the genre; the HUD changes with the game in the hero cycle (exporter script sets `data-hud`).
- Founder: "you can do it on mobile with the HUDs". Phones get the game screen again: 3:4 screen, HUDs scaled up (`zoom:1.7`), the briefing at 54% width, and phone-only positions so the crosshair, skill check, League panel and orbs aren't hidden behind the briefing. Hero copy now says "the AFKed overlay opens in the corner" (founder).
- Founder: the example panels' HUDs were all WoW-style. Each now matches its game: League (minimap, abilities with cooldowns), Fortnite (minimap with a shrinking storm, shield and health bars, rarity-coloured weapon slots), Call of Duty (radar sweep, ammo), WoW (action bar). All wordless.
- Founder: the site's overlay pictures cut off the bottom bar, so Time to Play never showed. `afked-capture` now also renders the overlay at its real window size (`window-440x750.svg`, and the WoW Videos tab at 760×720); `marketing-images.sh` and `hero-changes.sh` use those, so the content scrolls inside the window and the bottom bar with Time to Play shows. Test `TestSiteWindowShowsTimeToPlay`.
- Founder: "I don't like things to be redundant, like showing patch notes twice". In the app, the AFKed Edge and Before You Play could repeat the patch the Latest Patch card already shows (League: Latest Patch, then an Edge card for the same patch). Both now skip it (`isLatestPatch`, test `TestLatestPatchNotRepeated`, proven to fail without the fix). On the site, the first example panel changes from League's Edge (the patch again) to an events and free-rewards card from a shooter (`afked-events.png`).
- Follow-ups on redundancy: the Edge also skips older patches the Latest Patch card supersedes (League showed 26.24, then an Edge for 26.23), and Don't Miss Out merges an event with its trailer/announcement (`eventKey`, test `TestRewardsNoDuplicateEvents`). Site: the first example panel is now Apex's events card ("Free stuff expires. Don't be the last squad to know.") with an Apex-style HUD; "Also in every briefing" no longer repeats events.
- Founder: "when it closes have a little mouse clicking it closed". The hero's cursor travels to Time to Play near the end of each game's loop, clicks (ripple), and the overlay closes before the next game launches; positions are set for desktop and phones.
- Fortnite had no Edge card in today's capture, so its panel keeps the previous image (DejaVu font) until the next scheduled recapture finds one.

## 2026-12-10: site patch notes show only the latest release
- Founder: "just show the latest patch notes on the marketing website." /whats-new/ now renders only the newest changelog entry (title and description updated); the home card already showed only the latest and no longer links to the patch notes page (founder: no link). The page stays reachable from the sitemap only. `changelog.json` keeps the full history. Guard: `TestWhatsNewListsCurrentRelease` fails if more than one release is on the page. Site-only change; app stays 0.37.3. Cost $0.

## v0.37.3 (2026-12-09): sharper patch summaries, on-topic creator videos
- Founder (reviewing the partner deck's Call of Duty screenshot): summary read "Multiplayer 3x→1.4x" and a GTA 6 video sat in Worth Watching. `intel.Quantify` now skips an all-caps section label ("MULTIPLAYER: …") before finding the subject → "Minimap zoom out for Birdseye Perk 3x → 1.4x". `catalog.OffTopic` drops creator videos whose title names another catalog game and nothing of this game or its family (initialisms like GTA/COD; common-word names never count). See `docs/releases/v0.37.3-cost.md`.

## v0.37.2 (2026-12-09): more WoW Forever class builds
- Founder: "not seeing the other class builds on WoW Forever in Meta". The weekly job read 78 fights (6 pages of public reports) and only 3 specs reached 8 players. Now: up to 30 pages / 600 fights, and players pooled over 28 days (`data/wcl/*.samples.json`, newest build per player, names hashed). Specs under 8 players are published as `thin` and the Meta tab names them plus classes with no logs. See `docs/releases/v0.37.2-cost.md`.

## Unreleased (2026-12-09): sponsorship placements, inactive in public builds
- Founder directive (presenting-partner preview for a partnership pitch). `internal/sponsor` engine wired in: presenter resolution per game (`App.presenterFor`), header / loading / Time to Play placements (`internal/layout/presenter.go`), local measurement (one qualified impression per session, by game, placement and day, plus clicks and active days), overlay click + closing callbacks.
- Public builds compile in an empty, disabled config: nothing changes for players. Private previews: `scripts/preview-build.sh <config>` (config outside git). `cmd/afked-partnerdemo` renders placements across games and a 30 fps launch→Time to Play sequence.
- The gate rejects unannounced partner names in tracked files and in the public AFKed.exe. Design + measurement plan: `docs/SPONSORSHIP.md` (off-PC reporting awaits founder approval).
- Tests: `internal/sponsor` (public build empty, preview gating, scopes, dates, independent inventory), `internal/layout:TestPresenterPlacements`, `internal/app:TestPresentingPartner`.

## v0.37.1 (2026-12-09): varied, regularly updated videos
- Founder: "just showing a single youtuber" (his COD cache: 4 creators, ranking by views let JGOD fill the list) → per-channel round-robin, max 3 each. "Needs to be updating videos regularly" → the running game is re-checked every 45 min during play (in place, never reopens); background prefetch covers non-Steam games and follows the refresh setting (3 h default, was a fixed 6 h). Also: generic sponsorship engine `internal/sponsor` (not wired yet; public builds carry no sponsors). See `docs/releases/v0.37.1-cost.md`.

## v0.37.0 (2026-12-09): launch log, startup check, screen readers, 30 more video channels
- Log: every launch says shown / skipped (why) / closed, plus what Windows reports when the window appears. Startup self-check logs whether AFKed will start with Windows and warns once if Windows has it switched off. UI Automation provider for the overlay (name + summary, announcement on each new briefing), verified by the Windows self-test. 30 CI-verified channels (120/147 games). CI cache: tests 104s→63s, Windows job 144s→126s. See `docs/releases/v0.37.0-cost.md`.

## v0.36.2 (2026-12-08): clickable unmute, real version stamp
- Founder: "still isn't coming up". Fresh log showed v0.36.1 running (its new "briefings are off" line) but stamped 0.20.4, and settings.json untouched since Dec 7 with both COD keys muted. Unmuted on his PC (settings.json, with permission via the device bridge). Fixes: clicking the notice unmutes + shows; build.sh takes the version from source. See `docs/releases/v0.36.2-cost.md`.

## v0.36.1 (2026-12-08): a muted game says so
- Founder report "it doesn't seem to be coming up when I launch Call of Duty or any game". His log: the PC was still running v0.20.4 (autostarted), and both COD keys were in `mutedGames`. A muted launch now shows a tray notice once per run with how to undo it, and logs it. Regression `internal/app:TestMutedGameTellsThePlayer`. See `docs/releases/v0.36.1-cost.md`.

## CI (2026-12-08): Go build cache switched on
- `actions/setup-go` skipped caching because the repo has no go.sum (stdlib only); every workflow now sets `cache-dependency-path: go.mod`. Baseline before: unit tests 1m46s, Windows build + self-test 2m27s (run 48147535991).

## v0.36.0 (2026-12-08): 147 games, /whats-new/ patch notes page
- 44 more catalog games (strategy, survival, roguelikes, co-op, soulslikes), each with a site page automatically; public patch notes rebuilt into `site/marketing/changelog.json` and served at /whats-new/ (home card shows the current version only; gate checks it leads with the app version). See `docs/releases/v0.36.0-cost.md`.

## v0.35.0 (2026-12-08): videos for 90 of 103 games, latest patch from press notes
- 43 more CI-verified channels (official or filtered studio/publisher); press patch-notes as last-resort latest patch. See `docs/releases/v0.35.0-cost.md`.

## v0.34.0 (2026-12-08): cleaner text, weekly source health issue, diagnostics zip
- Glued dates/headings fixed at the highlight source; normalised fact de-dup; weekly `source-health` with a rolling GitHub issue; tray "Save diagnostics for support…". See `docs/releases/v0.34.0-cost.md`.

## v0.33.0 (2026-12-08): sources fixed, more videos, settings, latest-update pages
- Health check made truthful (133/208 ok on the second run); dead sources replaced (CI-verified handles) or removed; BO6/BO7 Steam News via COD HQ; official channels for 13 new games + 11 filtered publisher channels; settings for reading time / UPDATED; weekly "Latest update" block on game pages; ADR-0018; performance table. Screen-reader support deferred (needs a UIA provider). See `docs/releases/v0.33.0-cost.md`.

## 2026-12-08: site + source health (no app change)
- Site: self-hosted fonts, per-game share cards (103), Lighthouse budgets in CI (all within budget), FAQ for other stores / wrong game / local learning (SEO tracker #13 #16 #17 #21).
- Source health check: `go run ./cmd/afked-validate -health` / manual workflow `source-health` checks every distinct catalog feed and Steam News for every catalog Steam game (ok / stale > 60 days / empty / error); fails above 10% broken. Reddit never requested.

## v0.32.0 (2026-12-08): more games, other stores verified
- 27 more catalog games; real-Windows replays for EA app, Ubisoft Connect, GOG and Xbox layouts. See `docs/releases/v0.32.0-cost.md`.

## v0.31.0 (2026-12-08): Product Evolution Phase 1 backlog
- "Was this useful?" (tunes ranking locally), "N new stories · M min read" in the header, UPDATED badges for materially changed stories, "Why you're seeing this" scoring table. See `docs/releases/v0.31.0-cost.md`.

## v0.30.0 (2026-12-08): finding all games (no-key parts)
- Unknown games resolved on Steam (exact name, once, background); "Not the right game?" → "Which game is this?" with catalog + Steam results, remembered per PC; My Games lists installed games; Hearthstone logo. See `docs/releases/v0.30.0-cost.md`. Waiting on founder: Steam Web API key (weekly full index), opt-in reports.

## 2026-12-08: debug gate before every push
- Founder: "add a debug we do before we push anything". `scripts/predeploy.sh` (9 checks, blocks on failure) + `.githooks/pre-push`; `scripts/release.sh` releases only after CI passes on real Windows; `docs/REGRESSIONS.md` maps every reported bug to its test (20 so far, all enforced); the Windows self-test replays detection bugs with real processes. Rule added to CLAUDE.md.

## v0.29.6 (2026-12-07): closing sticks
- Founder report: the briefing kept reappearing in COD after closing it. Re-detections within 10 min of closing (no real break) no longer reopen it; COD HQ/BO6/BO7 are one family (no hand-back to the hub; hand-offs keep it closed). See `docs/releases/v0.29.6-cost.md`.

## v0.29.5 (2026-12-07): Black Ops 7 recognised
- Founder screenshot: "cod25" with no sources. Added Call of Duty: Black Ops 7 (Steam 3606480, `cod25.exe`) to the catalog; the exe wins inside the COD HQ folder; old "cod25" entry hidden. See `docs/releases/v0.29.5-cost.md`.

## v0.29.4 (2026-12-07): launchers are never games
- Founder's friend (WoW Forever) got "Epic Games Launcher" only: Epic's launcher folder counted as a game folder and AFKed locked onto it. Launcher program folders excluded; recognised games beat guesses; old false entries hidden. See `docs/releases/v0.29.4-cost.md`.

## v0.29.3 (2026-12-07): every launch shows the briefing again
- Founder report: quick launches sometimes showed nothing. Founder decision: always show. Smart relaunch is now opt-in ("Only if something's new"); quick relaunches show the saved briefing instantly. See `docs/releases/v0.29.3-cost.md`.

## v0.29.2 (2026-12-07): refresh works on the game being viewed
- Founder report: refresh did nothing. Cause: with COD running, background updates made the app think COD was on screen. The app now tracks the game the overlay really shows (`onScreen`). See `docs/releases/v0.29.2-cost.md`.

## v0.29.1 (2026-12-07): follows the game on screen
- Founder report: briefing stuck on COD while playing another game; My Games switch snapped back to COD. Fixed: the foreground fullscreen game wins when several run; a background game closing no longer ends the current session; background refreshes never replace the game being viewed or switched to. See `docs/releases/v0.29.1-cost.md`.

## v0.29.0 (2026-12-07): navigation order and intelligent tab indicators
- One tab order for every game: Overview → Updates → Meta → Events → Guides → Videos → Community → More (empty tabs hidden, order kept, More last). Loadouts → Meta, Rewards → Events, Discoveries → More.
- Tab indicators from the intelligence engine: Overview sparkle, Updates unread count (deduplicated), Meta green arrow (verified official shift), Events amber (stated end ≤48 h, until expiry or Got it), Guides/Videos dot, Community flame (real velocity). Read state per game in `state.json` (`viewed`), kept between sessions; per item, never per tab. Details: `docs/releases/v0.29.0-cost.md`; real-PC check: testkit L.

## v0.28.1 (2026-12-07): official game logos
- Games without Steam art now show the publisher's official logo in the header: World of Warcraft, WoW Forever, League of Legends, VALORANT, Legends of Runeterra. Pipeline: `site/marketing/brand.json` → `brand-assets.yml` (download from the publisher press site, resize only) → `afked.ai/brand/` + `index.json` (source, rights) → app (`briefing.BrandLogoFor`, exact edition). See `docs/releases/v0.28.1-cost.md`.
- Next: the other 8 non-Steam games after checking each publisher kit's terms.

## v0.28.0 (2026-12-07): Product Evolution v1, Phase 1 begins
- Governing spec `docs/spec/product-evolution-v1.md`; assessment, inventory, backlog and acceptance tests in `docs/EVOLUTION-ASSESSMENT.md`.
- **Smart relaunch (§21):** relaunching a game within 3 hours of its last briefing, with nothing new, doesn't open the overlay. The hotkey and tray still do, and news found by the background check opens it. Setting: Briefings → "When I relaunch a game soon after" (Only if something's new, the default / Always). Counted locally (`quietRelaunches`).
- **WoW Forever class builds are live:** 78 recent level-60 dungeon logs, 12 class specs (published to afked.ai/data/wow-builds.json). Each player now counts once.

## v0.27.0 (2026-12-07): class builds pipeline, champion icons
- **WoW class builds** (founder): a weekly CI job (`wcl-builds.yml`, Warcraft Logs, founder's free client) writes `afked.ai/data/wow-builds.json`. Per class/spec it has the share of top players on the most common build, the sample, the most-used gear and enchants, and a top-log link. The app reads that one file daily (`sources.DataFile`) and shows **Class builds** on the Meta tab for the exact WoW edition only, with a hard WoW-only guard. WoW Forever first (Warcraft Logs zone 3000, "Forever" expansion); its first run is in progress.
- **League of Legends:** official champion icons (Riot Data Dragon, no key) on patch movers. Patch lines keep their subject heading ("Annie: Tibbers Health +11%"). Verified on live LoL 26.23 in CI.
- Pending founder: Blizzard client (Retail import strings and talent names), Riot production key, Bungie key.

## v0.26.0 (2026-12-07): founder requests
- The Overview opens with **While you were AFK**: how long you've been away, then one line on what changed (new patch, new updates, events running, fresh meta picks), or "Nothing big changed. You're caught up." only after a successful check.
- The lock/unlock padlock is back in the header (narrow overlays keep it in the profile menu).
- New overlay position **Center** (Settings and tray). Top right stays the default.

## v0.25.1 (2026-12-07): creator picks (founder: "cant see meta's here" on COD)
- The permitted COD feeds carry no full loadouts (probe: CharlieIntel and Dexerto bodies are summaries; the newest loadout guides there are from 2025). The current meta lives in creator videos. Their own chapter lists ("1:47 WARZONE Best Mosin Nagant & M4 Hurricane META Loadout") now become credited Creator picks that open the video at that moment.
- Verified on live COD data in CI: Mosin Nagant, M4 Hurricane, KG-7 Vulcan, N-58 Nyx, Axion and .55 Striga from WhosImmortal (3 days old).
- Also new: recent "Best X loadout" guides become picks linking to the guide; verb-first patch lines become movers; a compact two-column grid; no mixing of two builds; plural titles; `cmd/afked-probe` plus the `probe.yml` research workflow.

## v0.25.0 (2026-12-07): Meta Intelligence V2, part 1 (ADR 0017)
- Shared `briefing.MetaFor` model. Overview "Top picks right now" deep-links to builds. The Meta tab has expandable build cards with Copy build, patch movers, and "By the numbers" (OpenDota for Dota 2, live-verified in CI: Visage 54.9% over 8,097 Divine & Immortal matches).
- `docs/SOURCE-VALIDATION.md` covers the handoff registry: live, next, needs founder, not permitted.
- Next: rights-aware asset records with Riot Data Dragon icons, more permitted statistics, more build sources, session snapshot comparison of picks.

## v0.24.1 (2026-12-07): the Overview opens on what changed (founder)
- When an official patch arrived since you last played, the Overview leads with a short Latest Patch card (TL;DR or buff/nerf/fix counts, "Read the full breakdown →"). The full card stays on the Updates tab.
- The site hero uses these Overview captures (`scripts/hero-changes.sh`).

## v0.24.0 (2026-12-07): top Discord servers per game (founder)
- The Community tab lists up to 10 Discord servers per game, most members first, with member counts and "Official" only where Discord marks a server verified or partnered.
- Candidates are in `internal/catalog/discord_candidates.json`. The weekly `discord-communities.yml` job checks each one with Discord's public invite lookup, keeps real on-topic servers with 1,000+ members, and commits `internal/catalog/communities.json`, which ships inside the app. Players' PCs never call Discord.

## v0.23.1 (2026-12-07): videos open YouTube directly (founder)
- Clicking a video opens the creator's video on YouTube; written stories still open in the reader.

## v0.23.0 (2026-12-07): Orbital Collapse (ADR 0016)
- Time to Play plays the founder-approved 720 ms Orbital Collapse, then hides; AFKed keeps running.
- Reduced motion and Escape dismiss immediately.
- Cost $0. Site updated.

## v0.22.2 (2026-12-07): reader polish
- No internal ranking labels in "Why it matters", no claim label on videos, and one link per source.
- Sources is an expandable button.

## v0.22.1 (2026-12-07): text rule at ingest, fuller cards, no Community on the Overview
- Excerpts are now up to 3 sentences of ≤200 characters each (was a 260-character cut).
- Cards show 5 lines, and "Read more →" opens the reader.
- The Community links module is removed from the Overview.

## v0.22.0 (2026-12-07): read everything inside AFKed (ADR 0015)
- Shared in-app reader: story clicks on every tab, in search and on the Edge now open a digest inside AFKed. It has key points, why it matters, what to do, short attributed quotes, reading time and a limitation notice.
- Back or Esc keeps your place. Original sources are secondary links.
- Founder text rule adopted; Reddit stays link-out.
- Cost $0. Site updated.

## 2026-12-07: AFKed.ai launched (marketing site)
- Game-HUD site with:
  - a hero that cycles 10 real briefings, captured live and rendered by the app's own layout engine;
  - real WoW Forever examples in the feature visuals;
  - only launchers with real-PC evidence.
- New pages: /download ("Coming soon" until code signing), /privacy (from a code audit), /terms, /contact.
- Live on GitHub Pages at afked.ai, at $0. HTTPS is pending GitHub's certificate.
- Open: mailbox verification, governing-law state, lawyer review. Also app fixes found by the capture (see BACKLOG).

## v0.21.1 (2026-12-07): header, footer and controls (ADR 0014)
- Header: ☰ and logo (Home) on the left; search, settings, avatar and × on the right.
  - Tagline removed.
  - Username and the lock moved into the profile menu.
  - Game count moved to the drawer's My Games.
- Footer: honest status plus last checked on the left; refresh icon and Time to Play on the right.
  - Progress shows only while checking; no percentage.
  - Offline is told apart from sources not answering.
- Underlined tabs; tooltips; keyboard navigation; shared `chrome` tokens; verified at 320/400/760/900.
- Cost $0.

## v0.21.0 (2026-12-07): Intelligence upgrade, Phase 1
- Audit against the upgrade handoff: docs/AUDIT-2026-12-07-upgrade.md.
- Fixes:
  - redundant "since last played" wording;
  - visual, performance, QoL and content changes are no longer counted as buffs;
  - each patch change appears once (TL;DR, balance list, list).
- Footer shows "Update Complete. / Checked X ago".
- Patches tab renamed "Updates".
- Cost $0 (docs/releases/v0.21.0-cost.md).
- Next: Phase 2, starting with Optimize.

## Milestone 2.0 — Reconciled with Master Handoff v1.0 (2026-12-06)
**Status: implemented and unit-tested; NOT validated on Windows (P0 blocker).**

Reconciliation (handoff wins where it differs):
- Shared design tokens (`design-tokens/tokens.json` → Go + CSS). Overlay rebuilt per the approved reference: fixed header (afked. wordmark, ×, "While You Were AFK — 3 days", game, freshness status), single scrolling feed, fixed footer with "Show this when I launch {game}" and Time to Play. Width 320–480 (default 400), ≤ 80 % height.
- Honest freshness: Loading / Refreshing / Cached (with age) / Unavailable / Caught up (only after a successful check) / No source. Fixed: first launch with no cache used to say "All caught up" before fetching.
- Copy: "All caught up. Time to play." (replaces "Game on.").
- No game-file inspection by default: engine-file and exe-version reads are now opt-in ("Deep detection" in Settings). Path, launcher-metadata and Windows-game-list detection unchanged.
- Esc dismisses; tray is now Open latest briefing · Pause · Settings (position, size, larger text, startup, per-game, deep detection, privacy, data folder, clear data, reset) · Preview · Check for updates · Quit.
- Source adapter registry (terms, fields, attribution, TTL, daily cap, kill switch), backoff with jitter, conditional GET, canonical-URL dedupe.
- Reproducible, commit-stamped builds (verified identical SHA-256 across clean builds); Windows test kit with self-test runner, checklist (§07) and results template.
- CLAUDE.md, COST-MODEL.md, requirements matrix (implemented / verified / blocked / deferred).
- Sign-in deferred; sponsored slot kept but off (no ads in MVP).

## Milestone 2.1 — Real-PC fixes and content breadth (2026-12-06)
- **First end-to-end on real hardware:** MCC and Call of Duty recognised; CoD briefing with 4 live official posts (evidence in `docs/testing/evidence/`).
- Fixes from real use: reused headlines (CS2) no longer collapse; first briefing covers time since last played; launcher "last played" stamp at launch no longer erases time away; Insider/test builds use the main game's news; Steam text keeps heading breaks; Steam tools never treated as games.
- Fullscreen: never fights exclusive-fullscreen games for the top; one optional notification at launch only.
- Content beyond Steam (founder decision): Reddit, YouTube official channels, 10 gaming news sites, Wowhead; META/GUIDE/VIDEO categories; provenance chips.
- Microsoft Store: MSIX package built in CI; Company account (Hallum Investment Company, LLC, publisher "AFKed") in verification.
- Next: verify every feed via self-test; publisher-website patch notes (Blizzard first); trending videos snapshot (needs YouTube API key + GitHub Pages approval).

## Publisher entity (2026-12-06)
- Publisher: **Hallum Investment Company LLC** (founder gathering certificate of formation). Microsoft Store: **Company** developer account (account type can't be changed later), publisher display name requested: "AFKed".
- Distribution plan: Microsoft Store as MSIX (Store re-signs → no SmartScreen warnings, free). Direct download later with code signing.

## Founder decisions (batched)
1. **Windows validation (P0):** run the test kit on a gaming PC and send `report.txt` + filled checklist; or add a folder via the Claude desktop app; or authorize a **private** GitHub repo for CI.
2. **Brand kit:** incoming; wordmark/icon/favicon/social assets will be built from it.
3. Release prerequisites (P3): ~~AFKed.ai ownership~~ (confirmed by founder 2026-12-06), trademark (founder searched 2026-12-06: no existing "AFKed" mark found; a professional clearance search/filing is still recommended), signing budget + publisher identity, privacy policy, contact, download host.
4. Content permissions beyond Steam News (Blizzard/Wowhead/Icy Veins/Maxroll…) and Valve's view on aggregate request volume at scale (see COST-MODEL).


## Milestone 1 — Architecture, repo, functional Windows prototype (2026-12-06)
**Status: built and unit-validated; awaiting first hands-on Windows run.**

Delivered
- Architecture + 5 ADRs, source licensing register, requirements/acceptance matrix, testing record.
- Zero-dependency Go codebase; `AFKed.exe` (Windows x64, ~6.7 MB, no installer runtime).
- Detection (Steam flag, Steam/Epic libraries, catalog), Steam News fetcher (official only), ranking with never-recycle rule, local store, overlay, tray menu, autostart, first-run notification, single-instance guard, logging.
- Brand spec integrated: copy, priority order, dismissal label, compact caught-up state, official labels, purple accent.
- Design renders in `docs/design/`.

Engineering decisions made independently (reversible)
- Go + raw Win32 instead of a web-view framework (ADR-0002).
- Official Steam announcements only; third-party press excluded (ADR-0004).
- Autostart on by default (install-and-forget), toggle in tray.

Known limitations
- Not yet run on real Windows (sandbox couldn't run Wine).
- Exclusive-fullscreen games may cover the overlay; mouse-locked games hide the cursor once gameplay starts.
- No installer yet (single exe); not code-signed (SmartScreen warning).
- Non-Steam games show "not tracking news yet".

## Milestone 1.1 — Rebrand to AFKed (2026-12-06)
**Status: done, tests green, Windows build produced.**
- GameIntel → AFKed everywhere: Go module, commands (`cmd/afked`, `cmd/afked-preview`), `AFKed.exe`, data folder `%LOCALAPPDATA%\AFKed`, single-instance mutex, autostart entry (old "GameIntel" entry auto-removed), window classes, User-Agent, docs.
- Overlay per `docs/spec/brand-afked.md`: "afked." wordmark with purple period; header "While You Were AFK — {time away}"; subtitles "Welcome back. Here's what you missed." / "Found your game. We've got you." / "All caught up. Game on."; offline "Couldn't check for updates right now."; dismiss "Time to Play"; first-run "You're set. Just play."
- Wordmark + icon concept: `docs/design/wordmark-concept.png`.
- Copy decision: the spec offers both "All caught up. Time to play." (§5) and "All caught up. Game on." (§6). The overlay uses "Game on." so it doesn't repeat the **Time to Play** button directly below it. Reversible one-line change.

## Milestone 1.2 — Any game, install once, ad slot (2026-12-06)
**Status: done, tests green under the race detector, Windows build produced.**
- Detects any game: all major launchers (Steam, Epic, GOG, EA, Ubisoft, Rockstar, Battle.net, Riot, Xbox/Game Pass), Windows' own game list, Unity/Unreal/SDK evidence, and fullscreen as a tiebreaker. Catalog grown to 71 popular games; 116 non-game apps ignored. Non-Steam copies of Steam games get Steam News by name.
- Install once: first run self-installs per-user (no admin), registers in Settings › Apps with a clean uninstall (program, startup entry, local data), and updates replace the running copy.
- Monetization room: one clearly labelled Sponsored card slot, off until a sponsor source exists (ADR-0006).
- SSO request recorded as a proposal awaiting founder decisions (`docs/proposals/sso.md`).

## Milestone 1.3 — Validation tooling + AFKed.ai page (2026-12-06)
- `AFKed.exe --selftest <folder>`: runs the real Windows renderer (PNG screenshots at 100%, 150% and system DPI), real launcher/process detection on that PC, poll CPU cost, memory with and without overlay, overlay window focus check, and a live Steam News fetch. Writes `report.txt`/`report.json`. Installs nothing.
- `.github/workflows/ci.yml`: race-detector tests on Linux, plus a Windows build and self-test on `windows-latest`, uploading the exe, screenshots and report. Starts working once GitHub is connected.
- AFKed.ai landing page built from the approved copy (Design canvas; source in `site/`). Placeholders: [DOWNLOAD LINK], [PRIVACY POLICY], [CONTACT].
- Blocked here: running the build on the founder's PC (folder access was refused in this session).

## Next milestones (proposed)
- **M2 — Windows validation & polish:** hands-on run, resource measurements, DPI/multi-monitor checks, fix findings; global hotkey (scroll/dismiss) for mouse-locked games; small settings panel for size/placement/categories.
- **M3 — Installer & updates:** per-user installer (no admin), Start-menu entry, clean uninstall; signed catalog updates from static hosting; signed binaries.
- **M3.5 — Marketing site (AFKed.ai):** single static page from the approved copy (hero, problem, how it works, trust, download). Static hosting only.
- **M4 — Content depth:** more permitted sources (publisher feeds, game-specific sites with permission), game header art if licensed, thumbnails, "what's good right now" sources.

## Founder decisions needed
1. Send the original Master Project Handoff + approved overlay reference image.
2. Code-signing certificate (cost ~$200–400/yr; removes SmartScreen warning) — when to buy.
3. Static hosting account for catalog updates and downloads (free tiers exist; needs an account/credentials).
4. Legal review of `docs/SOURCES.md` before public release.
5. Confirm AFKed.ai domain ownership and run trademark clearance for "AFKed" before public launch.
6. Optional: rename this Claude project from "gameintel" to "AFKed".
7. Connect GitHub in claude.ai settings (or share a repo) so CI can run the Windows self-test automatically.
8. Sign-in: choose what it unlocks and register Discord/Google OAuth apps (`docs/proposals/sso.md`).

## 2026-12-06 — v0.7.0 wide sectioned briefing
- What shipped:
  - the founder's WoW-concept layout (ADR 0007): tabs, The Big Picture and a section grid (Updates / Meta / Community / Media / Guides / Events / News);
  - the "relevant now" filter;
  - article skimming: player-relevant sentences taken from full article text;
  - CharlieIntel added for CoD/Warzone.
- Verified: Linux race tests, Windows vet and SVG previews pass (`docs/design/overlay-wide-*.png`).
- Not yet verified on real Windows: the wide window and the live Reddit/YouTube/news feeds. Waiting on the founder's v0.7.0 run and self-test sources report.
- Known gaps:
  - trending videos need a YouTube API key (founder);
  - dedicated Warzone meta-loadout sites (e.g. WZStats) have no feed, so a per-site reader is planned with the Blizzard patch-notes reader;
  - X/Twitter is deferred.

## 2026-12-06 — v0.8.0 intelligence engine
- Audit written: `docs/AUDIT-2026-12-06.md`.
- New `internal/intel` (ADR 0008):
  - per-game source profiles;
  - classification into the founder's sections (adds Funny & Viral and Developer Watch);
  - cross-source clustering with OFFICIAL / CONFIRMED / REPORTED / PLAYER REPORT labels;
  - buff/nerf/fix/deadline facts;
  - expired-event removal and "Ends in N days";
  - Big Picture across sections;
  - Game Discovery from catalog genre tags.
- Reddit JSON adapter (score, flair, dev responses, clips).
- Fixed: shared news sites returned nothing for every game after the first (HTTP 304 per URL).
- "Nothing new since last session" shows the current state (latest update, meta, event) instead of an empty card. Old 400 px settings migrate to the wide layout.
- Verified: race tests in all packages (new tests: sections, verification, buff/nerf semantics, events expiry, discovery, Reddit parsing, shared-site regression), Windows vet, tokens, previews `docs/design/overlay-wide-*.png`.
- Not yet verified on Windows: v0.8.0 on the founder's PC; feed coverage per game (self-test sources report).

## 2026-12-06 — v0.9.0 images, latest patch always, junk filter
- **Images.**
  - Thumbnails come from Steam posts, RSS (media:thumbnail, media:content, enclosures, article images), YouTube and Reddit previews.
  - Game art is the Steam header; Game Discovery shows art too.
  - New `internal/images`: local cache that downloads, decodes (stdlib JPEG/PNG/GIF), shrinks to 640 px, stores PNG, caps disk at 80 MB, and retries failures after a day.
  - Images download in the background after each refresh.
  - GDI+ draws them cover-fitted with rounded corners.
  - Placements: the header art, every section card, story cards, the Latest Patch card and Discovery tiles. Section cards with images are paired so no card sits half empty.
- **Latest Patch, always.**
  - Pinned card with the most recent patch notes, even if seen or older than the time away.
  - Lists every listed change as buff ▲ / nerf ▼ / fix ✓ / change, in two columns, with a NEW badge and "Full patch notes →".
  - Patch notes now keep up to 12 extracted changes.
- **Junk filter** (founder: "they don't want junk"):
  - drops shopping, reviews, business, listicles and entertainment spin-offs;
  - drops press headlines with no player angle, and low-traction questions, LFG, help and fan-art posts;
  - drops Reddit posts under 5% of the week's top score.
- Evidence: race tests in all packages, including the new image-cache, patch, junk and image-extraction tests; Windows vet; previews `docs/design/overlay-wide-images*.png`.
- Self-test adds two checks: GDI+ wide render with images, and a real image download (Steam header). It also reports images and extracted changes per feed.
- Pending: the founder's real-PC run of v0.9.0.


## 2026-12-07 — v0.10.0: founder directive v2 (intelligence, not news)
- **Built** (ADR 0009, `docs/ROADMAP.md`):
  - the §27 section hierarchy;
  - value filter, claim labels and value ranking;
  - Before You Play and What to Try Today;
  - time-away modes;
  - Reddit cards with comment TL;DR;
  - official page reader;
  - patch implications with sized changes;
  - reward details (expiry, how to claim, eligibility);
  - Media/Meta/Guides tabs;
  - local Steam profile; hidden ad slot;
  - Alt+Shift+A hotkey;
  - no placeholder images.
- **Live flagship validation in CI** (no mock content): CoD, WoW, CS2, LoL and Fortnite each have 3–5 working source families, 100% of stories carry links, and briefings build in 7–38 ms. See `docs/testing/flagship-latest.md`.
- **Fixed after the first live runs:**
  - over-filtering of current meta (30-day evergreen window);
  - value of patch news and PTR posts;
  - culture stories;
  - affiliate lines;
  - Riot "⇒" balance lines (base values, rank-by-rank direction);
  - page titles and dates;
  - HTML entities;
  - "drop in" misread as a reward;
  - broken creator handles; Dot Esports (403).
- **Limits:**
  - Reddit is blocked from data-centre IPs, so it needs a home-PC run;
  - Epic's news page returns 403 to CI;
  - the Activision patch page timed out once;
  - Call of Duty has the thinnest fresh non-Reddit coverage in the 7-day window.
- **Next:** v3 Priority 1 (AFKed Edge, Collective Intelligence, Opportunity Radar, actionable cards, Don't Waste Your Time).


## 2026-12-07 — v0.11.0: AFKed Edge + launch overlay (supplemental v3 Priority 1, visual handoff v1.1)
- **Engine (ADR 0010):**
  - Collective Intelligence: evidence trails, key-term merging, related videos and threads;
  - The AFKed Edge; Opportunity Radar; Don't Waste Your Time;
  - actionable loadouts extracted from source text.
- **Fixes found by the new tests:**
  - dedicated game sites were ranked at the lowest trust;
  - change subjects were cut at numbers;
  - "broken" (gaming slang for strong) was read as a warning;
  - patched-out items appeared as opportunities.
- **Launch overlay rebuilt to the visual handoff:** banner, Edge + Before You Play, 3 value-picked modules, slim footer with a compact Time to Play. "Open AFKed" opens the full view.
- Tagline is now "Your gaming intelligence agent" (overlay and site source).
- **Next:** separate command-center window, Priority 2 (save for next session, creator consensus, experiments, hidden knowledge, expiration radar, preferences, feedback).

## 2026-12-07 — v0.11.1: loading bar, faster checks, never-empty Meta/Guides/Media
- **Loading bar (founder request).** The footer shows "Checking sources… 12 of 31" with a bar that fills as each source finishes. It only reaches 100% / "Update Complete." when the checks succeed (`sources.Progress` through the refresh; overlay `Progress`; `TestLoadingBarFills`).
- **Faster.** A game's sources are now checked six at a time instead of one by one.
- **Never empty (founder request).** When Meta, Guides or Media have nothing recent, the tab shows the most recent available, up to a year old for Meta and Guides and six months for videos. Each item is marked "Older · date", and the tab says when the material predates the latest patch. Guides also take in the newest Discoveries (`TestGuidesNeverEmptyWhenOlderExist`).

## 2026-12-07 — v0.12.0: everything open on launch, game logo, reliable relaunch
- **Everything open (founder).** The launch overlay shows the curated top (banner, AFKed Edge, Before You Play, three modules), then "Everything else for <game>": What to Try Today, every section, the Latest Patch card and Game Discovery, all in one scroll. "Open AFKed" remains for the tabbed view.
- **Game logo (founder).** The banner shows the game's official logo (Steam `logo.png`, transparent, fitted without cropping) over its wide library art (`library_hero.jpg`, falling back to the header). The full view's header shows the logo too. Non-Steam games show the name until catalog logos are added.
- **Relaunch (founder).** The watcher now tracks the game's actual processes:
  - when they all exit, that is an exit, even if Steam's running flag lags;
  - a quick reopen with new processes is a new launch, so the overlay shows again;
  - after an exit, a stale Steam flag no longer creates a phantom start.
  - Evidence: `TestWatcherRelaunchIsANewLaunch`.
- **Fixed:** compact change sizes are used only when the source states both values.

## 2026-12-07 — v0.12.1
- Removed the "Open AFKed" footer link (founder): the full briefing is always open on launch. The footer is now Update Complete. (or the loading bar) on the left and Time to Play on the right. A module's "View all →" still opens that section's tab.

## 2026-12-07 — v0.13.0: Media never empty, game editions kept apart
- **Media never empty (founder).**
  - Every Media tab, Worth Watching module and overview card has a "▶ Trending <game> videos on YouTube →" button. It opens YouTube's own results, most viewed this week. It's a link: no scraping, no key.
  - Creator feeds no longer require the full game name in titles (creators say "WoW", not "World of Warcraft"; that filter emptied WoW's Media).
  - Six more WoW creators were added, unverified until CI resolves them.
- **Editions (founder: "WoW Forever should not show Retail WoW").**
  - Catalog `editions` per game. WoW has Retail (`_retail_`), Classic (`_classic_*`, `_anniversary_`) and Forever (any path or exe containing "forever"; the exact folder is unverified until a run on the founder's PC).
  - The watcher resolves the edition from the running exe's path, giving the key `bnet-wow@forever` and the name "WoW Forever" (own cache, history and settings).
  - Every source is scoped to the edition:
    - dedicated sources keep only items naming the edition;
    - general sites need the game and the edition;
    - other editions' items are excluded.
  - Tests: `TestWoWEditionFromInstallPath`, `TestEditionScopedFeeds`. WoW Forever added to the flagship validation.
- **Removed** the "Open AFKed" link (v0.12.1).

## 2026-12-07 — v0.13.1
- **Patch TL;DR (founder: "always").** Every patch card opens with a TL;DR: counts (buffs, nerfs, other changes, fixes), then the 2–3 biggest changes sized ("Buffed: Warden shield health 400 → 500 (+25%)"). Fix-only patches say "Mostly fixes, e.g. …". Built only from the patch's own lines (`TestPatchTLDR`).
- **Halo had nothing (founder).** Added r/halo, r/mcc and r/haloinfinite, Halo Waypoint's official news (page reader), Dexerto's Halo feed, and Halo creators. Halo MCC joins the flagship validation.
- **Never-empty Meta and Guides.** Every game's Meta and Guides tabs now start with "Best <game> builds & meta on YouTube →" and "<game> guides on YouTube →" (most viewed this month).
- **Videos:** the creator's name opens their YouTube channel.
- **Header overlap fixed (founder screenshot).** The "While You Were AFK — … (Nov 30 – Dec 6)" line wraps left of "Update Complete." (`TestHeaderNoOverlap`).
- **WoW Forever** also excludes Retail markers (Midnight, The War Within, Patch 12.x, Delves, Mythic+).
- **Next (founder request):** watch YouTube videos inside AFKed (embedded player, like the Blizzard launcher). See ADR 0011 (proposed).

## 2026-12-07 — v0.14.0: loading screen with fade-in, never-empty briefings
- **Loading screen (founder).** Every launch shows the game's logo and "Getting your briefing ready" with a bar that eases toward real progress ("Checking sources… 12 of 31"). Nothing else shows. When the briefing is ready, the bar completes and the briefing crossfades in (300 ms, GDI AlphaBlend; minimum 0.9 s so the fill is visible).
- **Every launch checks the sources.** Unchanged feeds answer "not modified", and shared sites are reused for 15 minutes. Tests updated (`TestLoadingScreen`, app relaunch test).
- **Never empty (founder: Halo showed nothing).** A thin briefing (under 8 stories) is filled with the most valuable items from the last three weeks: ones already seen or from before the time away. They're labelled "Earlier" and never counted as new. Duplicates and switched-off categories never come back.
- **Halo:** five working source families (Halo Waypoint, Dexerto, Steam, creators, press).
- **Notifications while loading** say what's known ("1 new update so far, still checking").
- **Videos:** the creator's name opens their channel.
- **Proposed:** embedded YouTube player via WebView2, on demand only (ADR 0011).

## 2026-12-07: v0.15.0, UI & Animation Handoff, Phase One (ADR 0012)
- **Signature loading animation.**
  - What shows: the centred afked. wordmark with soft purple light behind it, two thin orbital rings turning in opposite directions, glowing particles with trails, and one rotating sentence.
  - Ready sequence, driven by real readiness: the rings accelerate and collapse into the wordmark, which pulses while a ripple spreads. Then "Update Complete." appears with a thin bar that fills, a shimmer and 100%, and the briefing fades in.
  - No fake percentages, no fixed wait, and Windows' reduced-motion setting is respected.
- **Personality engine.** 128 curated lines (universal, discovery, 18 franchises).
  - Game-specific lines come first, with no repeats across consecutive launches.
  - A new game opens with "New game unlocked: <Game>." followed by discovery lines.
- **Navigation drawer.** It's hidden by default behind the menu icon and offers Home, My Games, Discover, Guides, Builds/Loadouts, Videos, Community, Events & Rewards and Settings. It closes on a destination, a click outside it, Escape or the menu icon.
  - The **My Games** page lists every game AFKed has seen; click one to open its latest briefing.
- **Compact header:** menu, wordmark, "Your Gaming Intelligence Agent", settings (opens the Settings menu) and close.
  - The banner fits its content, and "Update Complete" appears only in the footer (thin bar + 100% + compact Time to Play).
- **Contextual categories** follow the kind of game (shooter, RPG/MMO, sandbox), and empty ones are hidden.
- **Relevance:** a creator's videos about other games are dropped (no GTA in a Call of Duty briefing), and duplicate videos are removed.
- **Palette:** colours updated per §30 (Graphite, Ready Green, Warning, Error).
- **Evidence:**
  - Race tests in every package, including new tests for the loading animation, drawer, categories, phrases and video relevance.
  - Windows vet passes, and preview frames are in `docs/design/`.
  - The Windows self-test now renders the animation with GDI+ and times a frame.

## 2026-12-07: v0.16.0, Overview on every launch, tabs under the banner (ADR 0013)
- **Overview opens automatically** on every launch. It has the curated top (AFKed Edge, Before You Play, Don't Waste Your Time, Trending, Worth Watching) followed by every other section, with nothing repeated.
- **Persistent tab bar under the game banner.** Tabs: Overview, Meta, Loadouts, Reddit, Videos, Guides, Events, Rewards, Patches, More.
  - The tabs adapt to the kind of game, and empty tabs are hidden.
  - The bar stays visible while you scroll.
- **The sidebar is for app navigation only:** Home, My Games, Discover games and Settings.
- **Loading animation rebuilt to the approved HTML:** a comet ring, an inner counter-ring, 15 particles and a pulsing wordmark. On completion the rings accelerate and collapse, followed by a lock and ripple, then Update Complete with a gradient bar, a shine and 100%.
- **Relevance:** the live CI check shows Call of Duty's top videos are all Call of Duty (the creator relevance filter from v0.15). Other games' stories are dropped.
- **Evidence:** race tests in all packages, including new tests for the persistent tab bar, the Overview having no duplicates, and contextual tabs. Windows vet passes. Previews are in `docs/design/`.

## 2026-12-07: v0.16.1, loading screen fixes (founder)
- Removed the pill-shaped glow behind the wordmark, which flashed with each pulse. The wordmark now pulses by brightness only, as in the approved HTML, and the ambient pill shapes are gone too.
- The loading screen opens at the briefing's full window size from the first frame, so it never grows when the briefing fades in.

## 2026-12-07: v0.17.0, no cross-game content, Settings, hotkey, refresh, smoother transitions
- **GTA in Call of Duty: root cause fixed.**
  - The other-games list now includes franchise words and catalog keywords (GTA 6, GTA Online, Red Dead, Fortnite…), not just full catalog names.
  - Videos that name another game are excluded.
  - The check runs on every source and on cached items, so videos saved before v0.15 are gone too.
  - Regression tests use real-style titles.
- **Settings page inside AFKed** (gear or sidebar). It runs the same commands as the tray menu and has new rows: automatic briefings for this game, the reopen shortcut (choose or turn off, with a fallback if another app already owns it), and resetting personalization.
- **Hotkey:**
  - reopens exactly where you left off (tab and scroll), without replaying the animation;
  - a subtle "Alt+Shift+A reopens AFKed" sits beside Time to Play;
  - a reopen is never counted as a launch briefing.
- **Refresh button** in the header:
  - runs a real check with the orbital animation and refresh humor, then returns to the same tab;
  - new items get a NEW chip, with "N new since you last looked" or "Already caught up";
  - a failed check keeps the previous intelligence and says so;
  - only one refresh runs per game, and it never reopens a dismissed overlay.
- **Smoother transitions:**
  - the briefing fades in over 450 ms (eased), and the window keeps its size during the fade;
  - switching games in My Games plays the end of the signature animation (lock + ripple with the next game's name).
- **Coverage matrix and 12-game live validation** are in CI (`flagship.md`). Old School RuneScape was added, along with official feeds for Minecraft, Rust, OSRS and GTA.
- **Backlog:** `docs/BACKLOG.md`. Optimize (hardware + settings) is next.

## 2026-12-07: v0.18.0, zero-friction P1: instant cached briefings, search, lighter background
- **Instant:** when AFKed already has intelligence for a game, the briefing appears at once, even if nothing is new (the "where the game stands" recap). The check runs underneath, and the briefing updates in place with "1 new just came in" and NEW tags. "Update Complete" appears only after the check succeeds. The orbital animation is now only for a game's first look or a manual refresh.
- **Search** (magnifier in the header, or Ctrl+K while AFKed is focused):
  - covers everything AFKed has for the game: stories, Reddit, videos, current meta/guides, latest patch lines and loadouts;
  - synonyms, so "loadout" also finds builds, "settings" finds FPS/sensitivity and "xp" finds double XP;
  - suggested searches per kind of game;
  - no answers invented: no match shows a clear message and "Search YouTube / Reddit" links;
  - AFKed takes the keyboard only while you type, then hands focus back to the game.
- **Lighter background:** top 4 games only, and no Reddit comment threads in background refreshes (Reddit calls −55%). The cost model is updated with measured numbers.

## 2026-12-07: v0.19.0, Founder Cost Mandate adopted (permanent)
- **Mandate:** `docs/FOUNDER_COST_MANDATE.md` is the first rule in CLAUDE.md. Every release has a cost report (`docs/releases/`, first one: `v0.19.0-cost.md`), and `docs/COST-REGISTRY.md` lists every dependency with its cost at 1k–10M users.
- **Reddit:** link-out only.
  - AFKed no longer requests or shows any Reddit data.
  - The Reddit tab and an "On Reddit" Overview card offer links generated for each game: subreddits (hot, top today, top this week) and searches for meta and builds, settings, farming, tips, bugs and memes.
  - Cached Reddit items are filtered out.
- **Lighter and politer:**
  - background preparation pauses while a game runs;
  - the 4 most-played games are kept ready every 6 h (daily if not played in 3 days);
  - Retry-After and Cache-Control are honoured, and each site has its own circuit breaker with stale-cache fallback;
  - a manual refresh within 2 minutes answers from cache.
  - About 55–70 requests per user per day, down from ~120.
- **Shared "fetch once, serve many" packs:** evaluated on free infrastructure (Cloudflare Pages static: unlimited requests and bandwidth on the free plan). Not deployed; it needs a founder account and legal sign-off on redistribution.
- **Infrastructure cost at any scale for this release:** $0.

## 2026-12-07: v0.19.1, launch animation restored (founder)
- **Founder decision:** the orbital launch animation plays on **every** game launch again, including relaunches. It runs while AFKed really checks the sources, then completes ("Update Complete." + 100%) and fades into the briefing. A first launch still opens with "New game unlocked".
- **Never blocking:** if a check is slow (over 12 s), the saved briefing appears anyway, with the game's name and no "Update Complete", and the check's result updates it in place when it arrives.
- Manual refresh keeps its animation. The 3-minute "skip the animation" shortcut is removed.

## 2026-12-07: v0.19.2, less empty space (founder)
- **Overview masonry.** Cards were stretched to equal heights per row, which left blank space under the Edge, On Reddit, Worth Watching and the paired section cards. Now every card keeps its natural height in a two-column masonry: the Edge leads the wide left column, Before You Play the right, and supporting cards go into whichever column is shorter.
- **More content:** up to 4 supporting cards (was 3), so the shorter column gets content instead of a gap.
- **"Everything else":** section cards use the same masonry, in section order.

## 2026-12-07: v0.19.3, refresh always animates (founder)
- **Refresh:** the refresh button always plays the orbital animation and completion, including a press right after a check. A press within 2 minutes still answers from saved data, so no source is re-requested.
- **Minimum orbit:** the orbit is visible for at least 1.4 s before completing, so an instant answer still shows the animation.
- **CLAUDE.md:** records that the cost mandate is about hosting, services and licensing, never about how the app looks or animates.

## 2026-12-07: v0.20.0, Older Games and Discord (iteration)
See `docs/releases/v0.20.0-cost.md` for the full iteration and cost report.
- **Community tab:** Discord leads (verified official servers, or invites shared by official posts), then Reddit links.
- **Older and quiet games:** established guides, builds, mods and videos from up to 3 years back, always dated "Older", plus an Overview "Still useful" block.
- **Continuous Iteration Mandate** saved (`docs/CONTINUOUS_ITERATION_MANDATE.md`) and referenced in CLAUDE.md.

## 2026-12-07: v0.20.1, refresh animation fixed at the root, loading screen sized to the briefing (founder)
- **Fixed (root cause):** the overlay kept only the latest briefing it was sent. When a refresh or launch answered quickly (shared cache), the result replaced the "loading" frame before the window drew it, so the animation never appeared. The overlay now processes briefings in order, so the animation always plays (minimum 1.4 s orbit), completes, and reveals.
- **Less empty space:** the loading screen opens at the size the briefing will be, not 90% of the screen, with the animation centred. A first launch with nothing saved uses a compact 380 px. Nothing grows when the briefing appears.
- **Discord:** 18 official servers verified live in CI and now shown. Call of Duty, CS2, World of Warcraft and Overwatch aren't verified (not shown; a search link instead). Rust's invite resolves to a subreddit server, so it's not treated as official.
- **Validation:** older games need one working source family (they're quiet); CI is green again.

## 2026-12-07: v0.20.2, loading screen is the size of the app (founder)
- The loading screen always opens at the app window's full size (the overlay's maximum height), with the orbital animation centred vertically. v0.20.1 sized it to the briefing, which at launch fell back to a small 380 px window.

## 2026-12-07: v0.20.3, lock / unlock to move the overlay (founder)
- **Padlock in the header,** next to search, refresh and settings. The overlay is locked by default every time AFKed starts.
- **Unlocked:** the padlock turns purple, the header says "Unlocked: drag here to move", and dragging the header's empty area (or the loading screen) moves the overlay with Windows' own window move. Buttons still work.
- **Saved position:** the spot is saved and reused for every briefing, kept fully on screen. Choosing a corner in Settings › Position puts it back in a corner.

## 2026-12-07: v0.20.4, refresh moved to the footer (founder)
- **Refresh moved:** "⟳ Refresh" is now in the footer, beside "Update Complete. ▬ 100%", away from the header's window controls (lock, search, settings, close). It's the same real refresh with the full animation.
- **Fixed:** icon strokes are now positioned relative to their card or footer, so icons always move with what they belong to.

## 2026-12-15 — v0.93.1 (drop 1 of the speed plan)
Frozen-header fix (drags end on button-up; hide clears them) + smooth scrolling. QA tests within an hour of landing. Next: v0.93.2 adaptive menus (QA's all-games menu file loaded as data), v0.93.3 Discover + Coming up.
## 2026-12-15 evening — v0.94 scope (founder)
Decisions: multi-mode games (CoD, GTA, Fortnite, RDR2) get one combined menu, items labeled by mode, mode auto-detected, no picker (D27). Five free link-out sources approved (see SOURCES.md). Computer use on the founder's PC approved for proof only: after 60 s idle, stop on any input, stay inside AFKed, never Alt+Shift+A / relaunch / hide, never during QA. v0.94 = frozen-header fix + adaptive menus (D26) + Discover merge (D29) + Coming up. ETA: Thursday Dec 17 evening CT.
Done so far (local, not on main): menus from adaptive_nav_config.json for 117 catalog keys; combined multi-mode menus; topic pages with honest empty states; WoW Forever/Classic without Mythic+.

## 2026-12-15 — v0.93.2 (drop 2): adaptive menus
Menus from data (spec config + QA's all-games file) for 118 catalog keys; combined multi-mode menus; honest empty pages. Next: v0.93.3 Discover merge + Coming up (branch d29-discover).

## 2026-12-15 — v0.93.3: v0.93.1 QA fixes
Ctrl+K after reopen, foreign-show recovery, mode on menu buttons. Discover + Coming up moves to v0.93.4 (waiting on two founder decisions).
## 2026-12-16 — D29 Discover merge + Coming up (branch `d29-discover`, not on main)
- **Discover** is tab 0 for every game. Games without an adaptive profile no longer have a What's New tab: its latest-patch card, patches, health and developer posts follow the catch-up on Discover under "Patches & developer news", leaving out any story already on the screen. Old What's New routes (TabMore, updates, dev, coming, health) open Discover.
- The page opens **"Back from AFK: N days"** (days since this game was last played; "Since your last session" under a day or on a first session). The 30-second card is now **"While you were AFK"**: the same `briefing.Compose` top 3.
- **Coming up** (`briefing.ComingUp`) sits right under the header. It lists official posts that state a start date after a start word, within 14 days, with "Fri Dec 18 · in 3 days" / "tomorrow" / "Live" (and "Live · ends in N days" when the post gives an end). A row disappears when the item ends (or after its start day when no end is stated), and the story isn't repeated as a catch-up row. The date reading is `EventPassed`'s, factored into `datesIn`.
- **Sources** (terms checks in SOURCES.md): Blizzard News for Diablo III and WoW Classic added; new `bnet-diablo3` catalog entry and profile. callofduty.com patch notes were already in the catalog. PoE forum skipped (GGG terms §7 forbid bots and extraction). HoYoverse skipped (no feed or readable page; terms and robots unverified).
- Tests: `layout.TestDiscoverIsDefault` (RT-D29), `layout.TestComingUpSeason41` + `briefing.TestComingUpRules` (RT-UP); 10 older layout tests updated to the new labels. `quality` recognises the new block headings.
- Not done here: the marketing-site copy still lists "Catch Up, What's New" (Main.dc.html, "Up to seven tabs"). Update it with the v0.94 release.

## 2026-12-15 — v0.93.4: Discover + Coming up (drop 3)
D29 Discover merge, Coming up (14 days, countdown), top-3 fill (founder yes), Blizzard News D3/Classic, Diablo III entry; CoD/PoE feeds stay on (founder).

## 2026-12-16 — v0.93.5: v0.93.4 QA fixes (B101, B93, B03/B66, RC1, RC5)
Next, v0.93.6: numbers that name their subject (B15–B18, shared heading-path parser) and empty primary tabs (B37).

## 2026-12-16 — v0.93.6: named changes (R9), filled meta pages, single-player Meta hidden, Coming up from the developer's channel

## 2026-12-16 — v0.93.7: v0.93.5 QA (Coming up on every game, no videos/stale rows in AFK, Ctrl+K toggle + Esc to game, Blizzard News D4)

## 2026-12-16 — v0.93.8: latest update first (R10), simple menus (R11), Add-ons → CurseForge, Esc raises the game, picture memory budget

## 2026-12-16 — v0.93.9: the update in the notes' own words (R12), no empty tabs, retail Add-ons → CurseForge, D4 Season 16, Apex Winter Express live
- Renders now use the founder's state.json as well as his cache. See docs/releases/v0.93.9-cost.md for what's fixed and what isn't (Winter Veil: no official source).

## 2026-12-16 — v0.93.10: Blizzard's WoW site news as a source (founder-approved), Coming up reads "When:" lines (Winter Veil)

## 2026-12-16 — v0.94.0: CoD root cause (title choice) and fix, tab content matches labels, Watch button + video curation, top-30 games, Oblivion matches the others

## 2026-12-16 — v0.94.1: TFT names (B121), no contradiction line on any game (B129), silent-exit trace (B136), DevForum out (B127), tab content (B119), OW2/Warframe, press-reported holidays, Watch search

## 2026-12-16 — v0.94.2: official news for PUBG, Rocket League, Rainbow Six Siege (headlines only)

## 2026-12-16 — v0.94.3: B136 root cause (GDI font leak from the Time to Play animation) fixed; GDI counts logged; Watch search widened
