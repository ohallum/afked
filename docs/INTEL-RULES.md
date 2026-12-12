# Intelligence rules (lessons from founder reviews)

These rules are enforced by tests. Read them before changing extraction, clustering, ranking or how a story is shown. Each rule names the review it came from and its regression test.

## Content integrity

1. **One article is one story.** Two different articles from the same publisher (different URLs) are never merged, however similar their titles. An outlet doesn't publish the same news twice. Only the same news from different outlets merges. *(2026-12-10: Wowhead "Tier Token Grouping" and "Tier Set Bonuses Updated" became one card; `intel:TestDifferentArticlesNeverMerge`)*
2. **The game's name is not evidence.** Words in most of a game's headlines ("wow", "forever") are ignored when comparing titles. *(same review)*
3. **What's under a headline comes from that headline's own article.** Highlights, grouped facts and summaries belong to the story's lead item. Never borrow lines from another item to fill a card.
4. **Tables keep their labels.** A row whose label cell spans rows (rowspan) inherits the label above. "5 Set: …" under "Feral" reads "Feral: 5 Set: …". *(2026-12-10; `sources:TestTierBonusTable`)*
5. **Text from adjacent HTML elements gets a space.** "sec.Barkskin" becomes "sec. Barkskin". Stray punctuation from removed boilerplate ("servers. .") is dropped. *(same test)*

## Relevance and time

6. **Passed maintenance is not news.** Maintenance and downtime notices expire: at their end time, 18 h after a "tonight/today" notice, 30 h otherwise. They stay only when they describe an ongoing gameplay problem. *(`intel:TestStaleNotice`)*
7. **Never present old as new.** History fills a quiet screen dated "Older" and never counts as new. A months-old patch is never badged NEW. *(`briefing:TestQuietGameReachesBack`, `layout:TestQuietGameArchiveOnScreen`)*
8. **Words mean what players mean.** Raid loot that "drops" is not a Twitch Drops reward. A video is a guide only when its title says it teaches. Shooters say loadouts; RPGs and MMOs say builds. *(`intel:TestRaidDropsAreNotRewards`, `intel:TestGuideTitles`, `layout:TestBuildsNotLoadoutsForRPGs`)*

11. **A change in plain words is still a change.** "Adjustments to WoW: Forever Consumables Now Live - Duration Increases and Reductions to Herb Costs" is What Actually Changed, even without "patch" or "hotfix" in it. Never let a press headline fall through to Community, where single-source press is dropped. *(2026-12-11; `intel:TestPlainWordsGameChangeIsAnUpdate`, `briefing:TestLiveChangeArticleReachesTheBriefing`)*
12. **An article that changes several things is about all of them.** When a story has balance changes to two or more different things, its headline names them in the article's own words ("Buffed: Mage Ice Barrier shield, Fire Ward and Frost Ward shields, Mana Shield and 2 more"), and each change stays in the details. Never pick one change and drop the rest. Any headline that announces a list of changes (hotfixes, buffs, nerfs, balance, adjustments, tuning, rework) keeps up to 10 lines from the article, like patch notes, so no change is cut off. *(2026-12-11; `briefing:TestMultiChangeHeadlineNamesEverything`, `sources:TestChangeListsKeepAllChanges`)*
13. **What's over is a change, never an opportunity.** A headline saying something was removed, ended, expired, is over or is no longer available goes to What Actually Changed, never Don't Miss Out or Your Next Move's "Join". "Removed" as an adjective ("Removed and Hidden Talents Can Be Activated") doesn't count; "ends today" is still running. *(2026-12-11; `briefing:TestOverIsNeverAnOpportunity`)*
14. **Every game has its own categories.** A story belongs to a topic in the game's profile, in the game's words (Best Loadouts, Farming Spots, Raid Guides). A guide in a primary topic is shown with its answer in the game's module, not repeated in the catch-up or Next Move. A change stays in "what changed", and new patch notes lead the module. *(2026-12-12; `layout:TestDiscoverIsBuiltForTheGame`, `catalog:TestProfilesSortRealHeadlines`)*
15. **Farming, money and setup guides are useful, not junk.** "Best gold farming spots", "raid costs", "share codes" and "base designs" carry a player angle (the press filter dropped them before). *(2026-12-12; `layout:TestDiscoverIsBuiltForTheGame`)*
16. **No spoilers by default in story games.** A possible spoiler shows as a neutral line everywhere; opening it is the choice to read it. *(2026-12-12; `layout:TestSpoilersHiddenByDefault`)*

## What's important (founder, 2026-12-12: "in the summaries we are just trying to find what is important")

17. **Importance before variety.** The 30-second catch-up orders by what a player needs first: gameplay changes (balance, hotfixes, patch notes) and server problems, then new content (modes, raids, maps, seasons, things now live), then what's coming, then guides and finds. At most two stories from one section; a third raid nerf can't push out a new mode, but variety never beats a real change. *(`briefing:TestCatchUpLeadsWithWhatMatters`)*
18. **Asides never lead.** Recaps, apologies, backlash, lawsuits, podcasts, anniversaries and human-interest stories with nothing to act on (CS2 pet chicken names, a foot mouse) only fill an otherwise empty catch-up. *(`briefing:TestAsidesNeverLead`, `briefing:TestHumanInterestAndBareUpdates`)*
19. **A row says its headline, or the article's own changes.** Never a sentence lifted from the body ("Significant Reduction to Consumable Cost" showed a quoted Retail line about Undermine). Changes name a story only when its headline says it's about changes, and never for changes not live yet. *(`briefing:TestCatchUpLeadsWithWhatMatters`)*
20. **"An update" names what changed.** "Counter-Strike 2 Update" shows its most important player-facing change; fix-only and technical lines (CPU instructions, shaders, APIs) never stand for an update; a newer fixes-only patch doesn't hide an older one that changed the map pool. *(`briefing:TestHumanInterestAndBareUpdates`)*
21. **A patch that isn't live is not the latest patch.** "Coming", "future", "next week", "planned", "preview" never become the Latest Patch card. *(`briefing:TestFuturePatchIsNeverTheLatest`)*
22. **Editor's notes and section labels aren't changes.** "This article originally mentioned…" is not a subject; "Hotfixes:" glued to a line names where it was, not what changed. A numbered sibling game ("Path of Exile 1" in Path of Exile 2) isn't this game. *(`intel:TestNotASubjectAndSectionLabels`, `briefing:TestOtherGameInSeriesStaysOut`)*

23. **The same change is said once, across the whole briefing.** Stories are compared by what they changed, not by headline. Another outlet's telling of changes already covered (≥ 80%) joins the lead as a source; the lead is the official post when there is one. A story that also adds something keeps only what it adds. (Founder, 2026-12-12: "for the mage shields… make sure it doesnt say things multiple times… across all the platform".) *(`briefing:TestSameChangeSaidOnce`)*
24. **Every row everywhere follows rule 19.** `Story.Line()` is the headline or the article's own changes, in the catch-up, the game's modules, the cards and Your Next Move. Bylines glued to text ("Kris ZierhutIt's…"), editor's notes and update boilerplate ("An update to … has been released") are never information. *(`briefing:TestPatchRowSaysSomething`)*
25. **Only a patch is the latest patch.** A site's article is patch notes only when it says so ("patch notes", "hotfixes") or its headline is the version ("Patch 1.2…"); trinket lists, dungeon journals and anti-cheat reports never are. A patch row needs a player-facing change or new content; a season that begins says so in its own words. *(`briefing:TestNotTheLatestPatch`, `briefing:TestPatchRowSaysSomething`)*
26. **Past dates, repeats and tags stay out.** A cup, test, event or "available from" window whose date has passed; a post repeated with only its number changed and nothing of its own (daily esports posts; a dated hotfix post with its own changes is not a repeat, rule 23 covers its changes); a headline that is a category or tag list; a hidden spoiler. *(`briefing:TestNoDatedLeftoversOrRepeats`)*
27. **A move is something you can do now.** Your Next Move never suggests what isn't live, an aside, or a stat with no subject ("Fire rate +7.7%": which gun?). *(`briefing:TestNoMovesFromAsidesOrWhatsComing`)*
28. **The lead story passes the same filters as every other row.** *(`briefing:TestNoDatedLeftoversOrRepeats`)*

29. **Every rule applies everywhere.** The catch-up, every game module (including established rows) and Your Next Move use the same checks (`catchOK`, sibling games, superseded patches, numbered repeats). A fix found on one story is a rule for every story and every game. *(`briefing:TestModulesFollowTheRules`)*
30. **A quiet game shows its latest word.** When nothing was posted in two weeks, the catch-up shows the newest history, the developer's own posts first, dated "Latest · Oct 29", never counted as new. History is never dropped for its age, only when it's over (an ended event, a past server issue); news dropped for age still feeds it. *(Destiny 2, founder 2026-12-12; `briefing:TestQuietGameLatestWord`)*
31. **Where the game stands, when that's what matters.** A curated status line (catalog `status`: live service ended, servers closing) in AFKed's words, from the developer's own post, credited. Only what the developer's posts say. *(`briefing:TestQuietGameLatestWord`)*

32. **Pins put a player's choices first, never instead.** A game can offer values to pin (WoW: classes, in its profile's `pins`). Pinned changes lead the catch-up, inside a line ("Buffed: Mage Ice Barrier…" first) and across lines ("Buff · Mage"); every other change still shows, and the number of lines doesn't change. (Founder, 2026-12-12.) *(`briefing:TestPinnedClassesComeFirst`, `layout:TestPinControl`)*
33. **Esports where the game lives on it.** Tournament and pro-play news is never an aside; it sits with new content where esports is a primary category of the game (its profile: CS2, League, Dota 2, Valorant, R6, Overwatch 2…) and lower elsewhere (WoW's world-first races). *(`briefing:TestEsportsByGame`)*
34. **3–5 lines, up to 7 for changes.** The catch-up stretches past five only to fit more gameplay changes; it reads in order of importance whichever pass picked a line. *(`briefing:TestCatchUpStretchesForChanges`)*
35. **A viral video for the game is on the first tab** (Worth Watching, by views). Official trailers may be catch-up lines. *(`layout:TestViralVideoOnFirstTab`)*
36. **The reader follows the catch-up's rules.** Opening a story shows AFKed's key points with labels and lead-ins removed ("ADJUSTMENTS:", "With hotfixes that are now live:"), ability names kept whole ("Power Word: Shield", not "Power Word"), rank lists trimmed ("Ice Barrier (+20%)"), and Blizzard's "to 20% (was 10%)" sized. Links to other posts ("VALORANT Patch Notes 13.11"), extraction debris and signposting ("First, let's find out…") are not key points. Counts ("5 buffs") only on patch notes. *(`briefing:TestReaderLines`)*
37. **Quotes are whole sentences, never the headline again.** No cut-off quote, no timestamp, no "Vol." or "1. 0" split; still at most 3 per source, ≤200 chars, attributed. *(`briefing:TestReaderLines`)*
38. **The reader says each change once across the briefing.** A cumulative hotfix post doesn't repeat the earlier days' changes that have their own story; the earlier story keeps them. A story with nothing new keeps its facts. The audit checks every reader on the page. *(`briefing:TestReaderSaysEachChangeOnce`)*
39. **Every tab condenses like the catch-up.** A story card on What's New, Meta, Watch, Events or Community shows AFKed's points (the reader's key points: sized, labels and dates removed, each change once), never the article's pasted text. When a story states no change, one takeaway line in AFKed's choice, or the headline alone. Dropped: storytelling openers ("According to", "Here are"), promo ("Listen to", "Read the full"), questions, pull-quotes, flavour exclamations, headings and cut-off sentences. *(`layout:TestTabsCondenseLikeCatchUp`)*

## Checking every briefing

`briefing.Audit` checks a finished page against rules 18–30 at once. Run it on any AFKed cache folder with `go run ./cmd/afked-audit -cache <folder>` (the founder's 27 cached games: 0 issues, 2026-12-12). CI runs it on every flagship game's live sources in the validation report ("Intelligence rules"). A new rule gets a check in `Audit` as well as its test.

## Salience

9. **If the useful part is small, say it in the overlay.** When an article's value is a short set of grouped facts (tokens and their classes), AFKed lists them in its own words, with the outlet credited and linked. Big articles keep a summary and a link. *(`briefing:TestFounderCatchUpReview`)*
10. **A caption that says nothing doesn't take a catch-up slot.** The video stays in Watch. *(`intel:TestLowContextTitle`)*

## How to check a change

- Build the test from the real headlines in the screenshot or report, not invented ones.
- Run the briefing end to end (`briefing.Build` → `Compose` → `layout.Build`), not only the unit.
- Add the regression to `docs/REGRESSIONS.md` before the fix ships.
