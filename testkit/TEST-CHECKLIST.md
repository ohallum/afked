# AFKed v0.4.0 — Windows validation checklist

Master handoff §07. Record **actual** results only. Untested = leave blank, never PASS.
Fill in `RESULTS-TEMPLATE.md` as you go. Screenshots: AFKed's own window only, never gameplay.

## A. Automated self-test (installs nothing)
1. Unzip this kit anywhere (e.g. `C:\afked-test`).
2. Double-click `RUN-SELFTEST.cmd` (or run `AFKed.exe --selftest C:\afked-test\selftest-results` in a terminal in this folder).
3. Confirm: nothing was installed (no AFKed under Settings › Apps, no tray icon, no `%LOCALAPPDATA%\Programs\AFKed`).
4. Open `selftest-results\report.txt` and the PNGs. **Before sharing, check the report for anything private** (it lists installed game names, not file paths).

## B. Install, first run, uninstall
| # | Step | Expected |
|---|---|---|
| B1 | Double-click `AFKed.exe` | SmartScreen warning (unsigned). After "Run anyway": tray icon, toast "You're set. Just play." |
| B2 | Settings › Apps | "AFKed" listed, publisher AFKed |
| B3 | Task Manager › Startup apps | AFKed enabled |
| B4 | Tray › Preview a sample briefing | Overlay top-right, game keeps focus, wheel scrolls, × and Time to Play close it |
| B5 | Settings › Apps › AFKed › Uninstall | Removed from Apps and startup, `%LOCALAPPDATA%\Programs\AFKed` and `%LOCALAPPDATA%\AFKed` deleted, "uninstalled" message |
| B6 | No admin prompt at any step | No UAC dialog |

## C. Launch lifecycle per launcher (one game each, as available)
For each: launch → overlay appears within ~4 s of the game process starting, top-right, **game keeps focus**; scroll; open one source (browser opens); Time to Play closes it; alt-tab back and forth (overlay must not reappear); quit game → nothing left on screen; relaunch same game → "All caught up. Time to play." unless new stories exist.

| Launcher | Game tested | Detected? | Correct name? | News shown / state | Closed on exit? | Notes |
|---|---|---|---|---|---|---|
| Steam (e.g. Counter-Strike 2) | | | | | | |
| Battle.net (e.g. Overwatch 2 / WoW) | | | | | | |
| Riot (League of Legends / VALORANT) | | | | | | |
| EA app | | | | | | |
| Ubisoft Connect | | | | | | |
| Epic | | | | | | |
| GOG / Xbox / other | | | | | | |
| Launcher open, no game running | | must NOT trigger | | | | |
| Unsupported / non-game fullscreen app (YouTube in browser) | | must NOT trigger | | | | |

## D. Display and input
| # | Case | Expected |
|---|---|---|
| D1 | Borderless fullscreen game | Overlay visible above game |
| D2 | Windowed game | Overlay visible, game usable |
| D3 | Exclusive fullscreen game | Record what happens (known limitation: may be hidden) |
| D4 | Second monitor, game on monitor 2 | Overlay follows the game's monitor |
| D5 | 100% / 125% / 150% / 200% scaling | Crisp text, nothing clipped |
| D6 | 720p, 1080p, 1440p, 4K | Max 80% of screen height, scrolls |
| D7 | Click inside overlay, press Esc | Closes |
| D8 | Tray › Settings › Position / Size / Larger text | Applies on next briefing |
| D9 | Untick "Show this when I launch …", relaunch | No briefing; Tray › Settings › Show briefings for all games again restores |

## E. Content states
| # | Case | Expected |
|---|---|---|
| E1 | First launch of a Steam game, online | "Checking for updates…" then stories, status "N new updates" |
| E2 | First launch, network off | "Couldn't check for updates right now." (never "All caught up") |
| E3 | Launch with old cache, network off | Cached stories + "Saved Xh ago · Couldn't check…" |
| E4 | Non-Steam game with no source (e.g. VALORANT) | "No briefing sources for this game yet. Game on." |
| E5 | Footer after a check finds nothing new | "● You're caught up / Checked Xm ago"; no bar, no 100% |
| E6 | Footer while checking (no animation) | "Checking for news…" + "N of M sources" bar; refresh icon dimmed and inert; Time to Play works |
| E7 | Refresh with Wi-Fi off | "You're offline · Showing saved briefing"; with Wi-Fi on but sources down: "Couldn't refresh" |

## G. Header, footer & controls (v0.21.1)
| # | Case | Expected |
|---|---|---|
| G1 | Header at Compact, Standard, Large, and Larger text | Left: ☰ + afked. · Right: search, settings, avatar, × · nothing overlaps, no tagline |
| G2 | Hover each header icon and the footer refresh | Tooltip appears under (header) or above (footer) |
| G3 | Click the afked. logo from Settings / My Games | Returns to the game's Overview |
| G4 | Click the avatar | Menu: name, "Unlock to move overlay", My Games, Settings; click elsewhere or Esc closes |
| G5 | Unlock from the menu, drag the header, click "Drag to move" | Overlay moves; the chip locks it again; locked again on next AFKed start |
| G6 | Open search (click 🔍), press Tab repeatedly, then Enter | Focus ring moves header → tabs → refresh → Time to Play; Enter activates |
| G7 | Drawer › My Games | Shows the tracked-game count |
| G8 | Tabs | Active tab is underlined in purple; only Time to Play is filled purple |

## F. Performance (record hardware and method)
| Metric | Target | How | Result |
|---|---|---|---|
| Idle CPU | < 1% | self-test `idle cpu`; Task Manager over 5 min | |
| RAM idle | ≤ 100 MB | Task Manager › Details › AFKed › Memory (private) | |
| RAM with overlay | ≤ 100 MB | same, overlay open | |
| Cached briefing latency | ≤ 2 s | launch → overlay visible (stopwatch/video) | |
| Gameplay impact | none measurable | in-game FPS counter with/without AFKed | |
| Download size | ≤ 20 MB | AFKed.exe size | ~7 MB |

## H. In-app reader (v0.22.0)
| # | Case | Expected |
|---|---|---|
| H1 | Click any story on Overview and each tab | It opens inside AFKed: key points, why it matters, reading time; no browser |
| H2 | Scroll down a tab, open a story, press Back (or Esc) | Back on the same tab at the same scroll position |
| H3 | In the reader, click "Original article · … ↗" | The browser opens the source |
| H4 | Open a video | Creator and views; "Watch on YouTube ↗" opens YouTube only when clicked |
| H5 | A story from a short feed item | Notice: "Only the headline and a short excerpt were available…" |
| H6 | Time to Play while reading | Dismisses as usual |

## I. Orbital Collapse (v0.23.0)
| # | Case | Expected |
|---|---|---|
| I1 | Click Time to Play | The dashboard shrinks and fades; the rings counter-rotate; the particles spiral in; the wordmark contracts into a point; the overlay is gone in about 0.7 s |
| I2 | Click Time to Play rapidly 3 times | One animation; no flicker |
| I3 | After it finishes, click where the overlay was | The game or desktop receives the click (no invisible window) |
| I4 | Alt+Shift+A | Reopens immediately on the same tab with no loading animation; Time to Play collapses again |
| I5 | Windows Settings › Accessibility › Animation effects: Off, then Time to Play | Dismisses immediately |
| I6 | Press Esc while it plays | Dismisses immediately |
| I7 | Task Manager after dismissal | AFKed still running, idle CPU |

## J. Meta Intelligence V2 (v0.25.0)
1. Launch **Dota 2**. The first launch may show no statistics: OpenDota is fetched in the background. Relaunch, or wait about 20 s and press refresh. The Overview shows **Top picks right now** (3 cards labelled BY THE NUMBERS with win rate, matches and bracket). Record: shown Y/N, after how many seconds.
2. Click a pick: the **Meta** tab opens. "By the numbers" lists the top 10 with source, bracket and fetch time. "OpenDota ↗" opens the browser.
3. Launch a game with a published build (or run `--demo`). Meta → click a build card: the slot tiles expand. Click **Copy build**, paste into Notepad: name, slots and source. The button reads "Copied ✓".
4. League of Legends (or any game with numeric patch notes): Meta shows **Patch movers** (▲ Buffed / ▼ Nerfed) with the sub-line "Official balance changes, not performance rankings".
5. Check that `%APPDATA%\AFKed\state.json` metrics show `metaOpens`, `buildExpands`, `buildCopies` and `pickDeepLinks`, counted locally.
6. Offline (Wi-Fi off) with a Dota 2 snapshot already cached: the statistics still show, with their fetch time. No error, and the launch isn't delayed.

## K. Smart relaunch and class builds (v0.28.0)
1. (v0.29.3) Launch a game and let the briefing show, then close the game. Relaunch it within 3 hours: the briefing opens at once (no loading animation).
2. Settings → Briefings → "Only if something's new", then relaunch within 3 hours with nothing new: no overlay; Alt+Shift+A opens it.
3. Launch **WoW Forever** → Meta: **Class builds** lists specs with "Top build: X% of N players". Expand one: most-used gear, enchants and "See the talents in a top log ↗". Retail WoW and other games must **not** show this section.

## L. Tab order, indicators and official logos (v0.28.1–v0.29.0)
1. Launch any game: tabs read **Overview, Updates, Meta, Events, Guides, Videos, Community, More** (missing ones hidden, never reordered). Same order in a second game of another genre.
2. After a few days away: **Updates** shows a purple number. Hover it: "N important updates since you last played." Open one update: the number drops by one (not to zero).
3. With a new official patch: **Meta** shows a green rising arrow. Open Meta: the arrow is gone after you switch tabs. Close and relaunch: it stays gone.
4. Switch to Guides, press refresh; if new stories arrive, **Overview** shows a purple sparkle until you return to it.
5. A game with an event ending within 48 h (stated end date): **Events** shows an amber dot and the tab opens with "ENDING SOON". Reading the event keeps the dot; **Got it** clears it.
6. Relaunch the next day with nothing new: no indicators at all.
7. Keyboard: Tab onto a tab with an indicator. The tooltip appears (focus as well as hover).
8. League of Legends / VALORANT / WoW: the official logo shows in the header instead of the name text.
9. (v0.29.1–v0.29.2) Leave **Call of Duty** running, start another game fullscreen: within a few seconds the briefing is for the new game. Close COD in the background: the new game's briefing stays. In the drawer → My Games, pick another game: its briefing opens and stays (doesn't snap back). Press the refresh button there: the animation plays and the briefing updates. Drawer → My Games: every tile has art, an official logo or initials, and reads "Played 3h ago" style times.
10. (v0.29.4) With the Epic Games Launcher open, play WoW Forever (windowed or fullscreen): the briefing is for WoW Forever, and My Games never lists a launcher.
11. (v0.29.5) Launch Call of Duty: Black Ops 7 (Battle.net or Steam): the header says "Call of Duty: Black Ops 7" (not "cod25") with COD news; My Games has no "cod25".
12. (v0.29.6) In COD, close the briefing (Time to Play or ×) and keep playing 10+ minutes, including switching modes: it does not reappear. Alt+Shift+A opens it. Quit COD, wait 2 minutes, relaunch: it shows.
13. (v0.30.0) Launch a game AFKed doesn't know (e.g. one from the EA app or Xbox). If its exact name is on Steam, within a few seconds the briefing fills with its Steam news.
14. (v0.30.0) On a game showing "Not the right game?", click it, type the name, press Enter, click **This one**. The briefing switches to that game. Relaunch it later: it's still that game.
15. (v0.30.0) Drawer → My Games: installed games appear under "INSTALLED · NOT PLAYED YET"; opening one loads its briefing.
16. (v0.31.0) Open a story (Read): at the end, "Why you're seeing this" expands into the ranking table; "Was this useful?" Yes highlights and says thanks. Header shows "N new stories · M min read".
17. (v0.33.0) Settings › Briefings: turn off "Show what's new and the reading time": the header line disappears. After a self-test run, open feeds-cloud-blocked.txt and send it to Claude (which cloud-blocked sources your PC reaches).
18. (v0.34.0) Tray › Settings › "Save diagnostics for support…": a zip appears on the Desktop, selected in Explorer, with afked.log, settings.json and summary.txt.

## M. v0.71.0 (handoff P0.1–P0.9)
Before installing, copy `%LOCALAPPDATA%\AFKed` somewhere safe (AFKed makes its own backups too).
1. **P0.1:** first launch on your v0.70 data: Lv 15 or higher, never lower; one "Progress restored" notice; streak 4 or more. `state.json.bak-v…` and `settings.json.bak-v…` exist next to the files.
2. **P0.2:** Black Ops 7 (Steam or Battle.net): one "Call of Duty" entry in My Games; no Modern Warfare 4 story in BO7's briefing.
3. **P0.5:** WoW Forever › Toolkit: CurseForge is starred and pinned. Open CoD or CS2: CurseForge is nowhere. On a pinned WoW site, "Pin for all WoW editions" pins it on Retail and Classic too.
4. **P0.6 Esc:** open Settings, press Esc: Settings closes, the overlay stays. Esc again: the small icon. Same with the XP panel, the side menu and an expanded card. Click inside a card, press Esc: it still works.
5. **P0.6 small icon:** collapse with "-", then with Time to Play, then with the hotkey. The icon lands in the same place each time. Click twice quickly where "-" was: AFKed opens, Discord never toggles.
6. **P0.6 height:** switch through all tabs. Time to Play doesn't move. Time to Play collapses smoothly (about 0.7 s).
7. **P0.6 XP panel:** click the XP bar. The panel sits under the tabs and the page moves down. "Next reward" is the next level's reward.
8. **P0.7 close:** click X. AFKed disappears and a tray tip says it's still running (once ever). Settings › "When I close AFKed (X)": try Keep the small icon and Quit AFKed. The tray menu's last item reads "Quit AFKed".
9. **P0.8:** play a fullscreen or borderless game with AFKed minimized and a refresh bringing news. No pulse or sound over the game; the count updates. Settings › Notifications: Quiet hours and "Max alerts per hour" are there.
10. **P0.9:** open `settings.json`. It has `"schemaVersion": 2`, `"onClose": "tray"` and `"maxHeightPct": 80`, with every setting written out. Settings › Privacy & data has "Show sponsored picks".
11. **Intelligence:** WoW Forever Catch Up has 3–7 lines, no change said twice. Open the Dec 11 hotfix: "Power Word: Shield (+30%)", with no Dec 8 changes repeated.

## N. v0.72.0 (condensed tabs, Build Lab: WoW Forever and Call of Duty)
1. **Condensed tabs:** open any game. Every story card on every tab shows 3 short key points (up to 8 expanded). No "At 1:23 in …", no timestamps, no "Blizzard News" labels, no bare headings. Launch shows "N more in What's New" instead of a grid.
2. **No "All caught up" beside new stories:** a game with new news shows the news count, never "All caught up" in the same header.
3. **What's New:** newest first; Game Discovery is at the end.
4. **Patch lines:** a patch with an "Adjustments:" list or bold weapon names: each line names its hero or weapon ("Tracer: … ▲").
5. **CoD titles:** Call of Duty › Catch Up › the titles control: choose only Black Ops 7. Modern Warfare 4 stories disappear; choose "all" and they return.
6. **WoW Forever talents:** Build Lab › WoW Forever Talent Calculator: hover a talent: the game-style tooltip (Rank, Next rank, Requires…, Click to learn). Spend points: the Build stats panel on the right fills in. Save a second build of the same class, then pick it under "Compare with": both columns show.
7. **WoW Forever character panel:** click "Character". 17 slots (left, right, weapons below). Click Head: a list of items with icons; click one: it equips with its quality colour, hover shows the item tooltip, Build stats adds its stats. Ctrl+Z undoes.
8. **Gunsmith:** Call of Duty › Build Lab › Loadout Builder. The weapon sits in the middle with ten slots. "Top loadouts right now" lists ranked loadouts (if your sources have any). Use #1: it fills the bench. Compare #2: both side by side with a range verdict. Save and share as before.

## O. v0.72.1 (one summary everywhere)
1. **WoW Forever Catch Up:** the Dec 9 hotfix row names Ice Barrier, Mana Shield, Fire and Frost Ward, Power Word: Shield and Drain Life, each with "up to +N%".
2. **The Dec 11 hotfix row** says Lacerate 10% → 20%, "Health from bandages, food, and healing potions (+25%)", "Mana from drinks (+25%)" and Stormstrike 150% → 100%, not the headline alone.
3. **What's New:** the same hotfix cards show that same line; open a card to see each change on its own line. The "25% Melee Damage" raid-nerf card starts with the Barrow Deeps melee line.
4. **(v0.72.2)** No catch-up change row ends in "…": the whole list shows, ▼ nerfs on their own line. The Barrow Deeps melee change appears in one catch-up row only.
5. **(v0.72.3)** WoW Forever Catch Up: the Dec 9 row reads "Buffed: Mage and Priest absorbs, Warlock Drain Life · Easier: Hyjal Summit". Open it: each change on its own line with ▲/▼ and its size. Raid nerfs read "Easier: Barrow Deeps…" under a "Raid tuning" label. What's New cards still show the sized summary.

## P. v0.73.0 (sets, enchants, compare)
1. Build Lab › WoW Forever › pick a class › Character. "Wear a set": click BiS (or Dungeon gear). Every slot fills, enchants show in green under the item names.
2. Click a slot: each item row shows + / − against the item you wear and "where it's from" (a boss and instance, or a Wowhead link). The Enchant chips below change the slot's enchant.
3. Build stats: switch Talents + gear / Talents / Gear. Pick a set or a saved build under "Compare with": Yours, Theirs and +/− columns, then "Different gear" and (for saved builds) "Different talents".
4. Ctrl+Z undoes wearing a set.

## Q. v0.74.0 (founder's morning review)
1. Within an hour of opening AFKed, WoW Forever › Build Lab › Character › Wear a set "BiS · Holy": every slot has its icon and full name, and Build stats adds them up.
2. Call of Duty › Catch Up: For Call of Duty opens on Meta Changes; modes are All / Warzone / Multiplayer (no Zombies); Warzone shows the Warzone picks, Multiplayer hides them; Best Loadouts lists guns from more than one creator when they've posted.
3. Build Lab › Loadout Builder: "Top loadouts right now" lists the guns, each with "Attachments in the video".
4. Worth Watching shows the video's thumbnail.
5. Counter-Strike: no line repeats between catch-up rows. ARC Raiders › What's New: the patch card's line appears once.
6. Standard size: the header shows "Help make AFKed better" in full. Compact: its sparkle is on the bar; Settings is in the profile menu.
7. Minimize, wait for a new item, click the count on the icon: the overlay opens at once, never see-through.

## R. v0.75.0 (the v0.73.1 scorecard)
1. Build Lab › Call of Duty › Loadout Builder: click Weapon, type "XM4": it appears. Click Build name, type a name. WoW Forever › Character › wear a set, press Ctrl+Z: the set comes off; Ctrl+Y puts it back.
2. From any game, Ctrl+K, type "league of legends": a Games section shows League of Legends; click it: its briefing opens. Try "dota", "minecraft", "elden".
3. Elden Ring: no "Buffed: →", no "released for .", the Aug 27 patch isn't NEW, no Armored Core, no keycaps or figures leading.
4. GTA V: no GTA 6 rows anywhere (Catch Up, What's New, Worth Watching); the counts match the rows.
5. Any game: the header's "N new stories" and the body's "N new updates" are the same number; the end of the list says "That's everything new" when there was news, "All caught up" only when there wasn't.
6. Catch-up rows that aren't a buff/nerf summary show a key line under the headline.
7. WoW Forever Character as a Mage: open Head: no plate or mail (after the next weekly item job records armor types); the list replaces the doll, "← Back to your character" returns.

## S. v0.75.1
1. WoW Forever › Build Lab › Character: click "BiS · <spec>". Under the doll, Main Hand, Off Hand and Ranged show their item names (and the main-hand enchant in green).

## T. v0.76.0: AFK Arcade
1. Menu (☰) › Arcade (controller icon). You see "AFK Arcade", your level and XP bar, The Daily Sweat, and four games: Don't Stand in the Fire, Skill Issue, Loot Goblin and Loremaster Trivia. (Name That NPC and Flight Path Trivia became Loremaster Trivia in v0.80.)
2. Don't Stand in the Fire › Practice: "Ready… Go!", then WASD or the arrows move the purple dot. Every orange shape warns before it turns red. Esc pauses and resumes. Click into your game: the run pauses. Die: the results show your time, XP and Copy result / Save score card.
3. Skill Issue › Daily: click the targets for 30 s. The results show hits, missed targets, missed clicks, accuracy, reaction times and streak.
4. Loot Goblin › Practice: drag drops into the bag, R or right-click rotates, Pass replaces a drop, and dragging a bag item onto the strip throws it away. The bag's gold is the score.
5. Arcade settings: "Steer with the mouse instead", then hold the left button in the fire arena to steer.
6. Minimize to the small icon mid-run and restore: the run is paused, not lost. Time to Play leaves immediately.
7. Your Journey › Achievements lists the AFK Arcade achievements; unlocked titles and frames are in the Locker.
8. Build Lab › WoW Forever › Character › BiS: weapons show by name (icons once the weekly item job has run).

## U. v0.77.0: Arcade trivia
1. The trivia games still say their questions are being checked until you approve them in the review sheet.
2. Flight Path Trivia's card offers Daily and 1, 2 and 3 min flights.
3. (Once questions are approved) Flight Path Trivia: answer with a click or keys 1–4. Each question has its own bar; it ends when "Landing in" reaches 0:00.
4. Name That NPC: four names; "Next clue" lowers the points.

## V. v0.78.0: The Tavern
1. Open WoW Forever's briefing: a **The Tavern** tab sits at the end of the tab bar. It shows THE TAVERN in gold and only the WoW games: Loremaster Trivia, Name That NPC and Don't Stand in the Fire.
2. Menu (☰): on WoW Forever the entry reads "The Tavern" with a tankard; on any other game it reads "Side Quests" with a controller.
3. Tavern page: the header shows Streak, Quest available, XP to earn today, then Today's Tavern Quest ("A new quest awaits, adventurer."), Hall of Legends (your bests), "All Side Quests ›", and "Back to Azeroth" (returns to the briefing).
4. Play Don't Stand in the Fire from the tab: the run plays full-page, and "Back to The Tavern" returns to the tab.

## W. v0.78.1: trivia open
1. The Tavern: Loremaster Trivia shows Ranked and 1/2/3 min buttons, not "being checked".
2. Loremaster Trivia: answer with keys 1–4; the explanation shows after each answer, and you land when the clock reaches 0:00.
3. (removed)
4. Name That NPC no longer has its own card: its mysteries come up inside Loremaster Trivia ("Name That NPC: …").
5. Your Journey › Locker: equip a title, frame, background and XP bar. All four show in the level strip at the top of AFKed.
6. WoW Forever › Catch Up: no "Pin classes" control; every class's changes show.

## X. v0.79.0: Don't Stand in the Fire, the Endless Raid
1. Side Quests › Don't Stand in the Fire › Ranked Gauntlet: the raid warning shows "RAID TIER 01 · ENCOUNTER 01/20", the encounter name and "DON'T STAND IN THE FIRE!", then a 3-2-1 count.
2. Move with WASD, the arrow keys or (Mouse setting) the held left button. The game never sends keys to your game.
3. The health bar starts at 100 / 100 HP and goes yellow at 50 and red at 25. Under 10 the portrait and arena pulse. Getting hit flashes red; a potion glows green.
4. Potions (red +) heal 25; gold-ringed ones heal 50. They blink before they vanish.
5. Play through a few encounters: Safety Dance lanes, Deep Breath bands, Living Bomb (reach the SAFE ring), Flame Buffet (hide behind a pillar), Blood Siphon (pick up the green vial). Note any that feel unfair.
6. Wipe: "YOU WIPED.", a death line, tier, encounters, cause, time, damage, healing, potions, flawless. Pull Again starts over; Practice Mechanic opens that encounter.
7. Practice: the Practice Arena lists all 20; only those you've reached have a Practice button. Practice repeats one encounter and doesn't change your best.
8. Alt-tab or minimize mid-raid: it pauses. Esc pauses and resumes.
9. Please note how far you got and how it felt (too hard / too easy) on tier 1.

## Y. v0.80.0: Endless Adventure and Loremaster Trivia
1. Side Quests (or The Tavern) › Endless Adventure › Start adventure. The HUD reads "Adventure · Level 1 · Tier 1 …".
2. Play a few encounters. Sometimes a beam of colour drops a bag on the floor with "Loot: …" at the bottom of the arena.
3. Clear tier 1 (about 4 minutes): RAID CLEARED, the tier's loot, maybe "Choose an upgrade", then Continue / Character / Save and return.
4. Character: equipped slots, stats, your bag with green ▲ / red ▼ comparisons. Try Equip, ★ (favourite), Salvage and Equip all upgrades. Max health should go up with health gear.
5. If you choose Blink, Space teleports you in the direction you're moving (with a cooldown chip in the HUD).
6. Wipe: YOU WIPED. shows your raider level and loot. "Back to Tier N" restarts from your checkpoint with the same character and gear.
7. Close AFKed mid-adventure and reopen it: your character, gear and checkpoint are still there.
8. Loremaster Trivia: the question and the four answers fill the window. A right answer bursts with sparks, shows +points and pops the score and streak tiles; three in a row says "streak!". A wrong answer shakes.
9. With Windows animations turned off (reduced motion), it still shows +points without moving sparks.

## Z. v0.80.1: Loot Goblin
1. Side Quests › Loot Goblin › Practice. After "Go!", drag an item from the three at the bottom into the bag.
2. Click an item once (don't drag). It follows your mouse; click a bag cell to place it.
3. Drop an item slightly off the grid lines: it snaps into the nearest spot where it fits.
4. Click "Pass" under an item: a new drop replaces it.
5. Hover a bag item and press R (or right-click): it turns. While holding an item, R turns it too.
6. Drag a bag item to the strip at the bottom to throw it away.
7. Try to drop a big item where it can't fit: the line above the bag says it doesn't fit.
8. At 60 seconds the run ends and scores the gold in the bag.
9. Please tell us anything else that feels off.

## AA. v0.80.2: Polarity Shift and The Four Marks
1. Practice Arena › Polarity Shift (once reached, or in a raid). Your character shows + or −. The left half is the + side and the right half the − side. The side that doesn't match your charge glows red, then blows. Stand on your own sign's side. A message says when your charge flips.
2. Practice Arena › The Four Marks: one corner says SAFE (green), the rest burns purple. The next corner (clockwise) glows NEXT in yellow: walk to it. It's already safe.
3. Did both make sense without reading anything else? Tell us.

## AB. v0.81.0: Obie's v0.79.0 audit fixes
1. Call of Duty › Build Lab › Loadout Builder: click the Weapon field, type "XM", click a suggestion. Click a blank area: the caret leaves. Tab moves Weapon → Optic → Muzzle…; Esc first leaves the field, then closes what's open, then leaves Build Lab. "Top loadouts right now" lists loadouts even if Build Lab was opened over another game.
2. Call of Duty Catch Up: the chips read Black Ops 7 / Black Ops 6 / MW4 / Warzone; no MW4-only or Battle.net stories while BO7 and Warzone are lit.
3. Any game with patch notes: balance lines start with ▲ or ▼ and name what changed; no "Buffed:", no video timestamps like "6:52", no "Crpyto".
4. Open Elden Ring and Baldur's Gate 3 from search: the header never stays on "Checking what changed…"; the loading bar moves while it checks.
5. Teamfight Tactics and Hearthstone: Catch Up shows news from their official pages, or says their sources had nothing from the last 30 days.
6. Counter-Strike 2 › Meta: no hardware story; with no meta content it says so beside the YouTube link. Dead by Daylight › Watch: the reason comes first, then the YouTube/Twitch links.
7. Ctrl+K: "wow forever" opens WoW Forever; "wow" and "warcraft" find World of Warcraft. With Honkai: Star Rail open, "escape from tarkov" shows Tarkov and no "0 results for Honkai: Star Rail".
8. WoW Forever › Build Lab: right-click a talent takes a rank back; switching class with talents spent asks first. Gear Progression lists Rogue; specs without a list say "(no list yet)". BiS · Fury never wears the same trinket twice. A Mage's enchant chips have no Agility or Haste.
9. My Builds: compare two WoW Forever talent builds: "Different talents" lists them. Share: the card shows Class and Points. Import a build whose name exists: it becomes "… (imported)".
10. Arcade › Don't Stand in the Fire: the clock stays at 0:00 during the "ENCOUNTER 01/20" count. Practice Mechanic › Living Bomb: each round starts at 100 HP.

## AC. v0.81.1
1. Minecraft: no "GTA 6 mod lets players browse the internet…" story on any tab.

## AD. v0.81.2
1. Loremaster Trivia, 1-minute run: let the clock reach 0:00 during a question. The HUD says "Last question"; answer it: it counts, then the results show.
2. Start three practice runs: the first questions differ, and easy and hard ones are mixed.

## AE. v0.82.0: The Tavern redesign
1. WoW Forever › The Tavern (tab and menu page): tavern artwork with the title; Endless Adventure next to Today's Tavern Quest (stacked when the window is narrow); then Tavern Games, Your Progress, Recently Unlocked and Hall of Legends. Only one XP bar on screen (the top one).
2. Click Play Trivia: a small menu offers Ranked, 1, 2 and 3 Minutes. Pick 2 Minutes: the game starts (two clicks). Back in The Tavern the card shows Quick Play; one click starts 2 Minutes again.
3. Open a mode menu and press Esc, or click elsewhere: it closes and the page doesn't jump.
4. With a saved raider: Continue Adventure starts at your checkpoint in one click; My Character opens your gear. The card shows your real level and furthest tier.
5. Today's Tavern Quest: Play Challenge; after a run without finishing it says Continue Challenge with your best; once complete, "Quest complete" and the next reset time, no button.
6. Recently Unlocked shows badges; hover one for its description and date. View all opens Your Journey at Achievements.
7. Windows display scaling 100%, 125% and 150%: nothing clipped or overlapping, no sideways scrolling. Tab moves through the buttons; Enter activates.
8. With a game running, CPU stays low while The Tavern is open (nothing animates on its own).


## AF. v0.83.0: audit v0.81.1 fixes
1. Call of Duty › Build Lab › Loadout: fill six attachments (including Rear Grip), Share › Copy code, then Import it: all six come back, and the share card shows all six.
2. In the Weapon field type "xm": XM4 is suggested first. Click it; or type "m", press Down, then Enter: the highlighted gun is set.
3. Side Quests › Don't Stand in the Fire › Practice › Living Bomb: stand still. Each detonation costs HP and a strike; the third ends with "PRACTICE FAILED."
4. Raid (Ranked) at tier 5+: the HUD shows "Damage ×…"; the Living Bomb countdown is as long as at tier 1, but mechanics come faster.
5. WoW Forever › Build Lab › Gear Progression › Rogue › Combat: the two trinket slots never hold the same item; the build is named "Combat Rogue Dungeon gear".
6. Talent calculator: hover a bottom-row talent with the page scrolled so it's at the bottom: the card is shown whole.
7. The Tavern at full width: open Loremaster's modes on the bottom row; 2 Minutes and 3 Minutes can be clicked.
8. While playing WoW Forever, search "elden ring" and open it: Watch shows thumbnails without a manual refresh.
9. Search "honkai star rail" (no colon): Honkai: Star Rail is found. In a game, search something with no results: the count names your query.
10. Minimize to the pill and wait until it reads "powered by afked.ai"; click it: AFKed opens (no browser).

## AG. v0.84.0: boss fights
1. Side Quests › Don't Stand in the Fire (Ranked, Practice or Endless Adventure): a red boss bar sits at the top. Not pressing anything, the encounter never ends on its own.
2. Hold Space: the boss bar drops, you move slower, the blue mana bar under your health drains. Let go: mana slowly refills. At 0 mana the chip says "Out of mana: grab a blue potion".
3. Walk over a blue flask: mana refills. The red cross still heals.
4. The boss at 0 HP ends the encounter and the next one starts.
5. Endless Adventure: Shift blinks (with the Blink upgrade or the Shadowstep Ring); Space only attacks.
6. WoW Forever › Catch Up › For WoW Forever: click Best Builds and Farming Spots: both show, each under its name. Click Best Builds again: only Farming Spots. Click it off: every topic shows.
7. Call of Duty › Catch Up: switch every title chip off one by one: when the last goes, all titles are lit and all news shows.
8. Menu › Help make AFKed better: the banner at the top reads "Players' ideas shape every AFKed update. Add yours."

## AP. v0.93.0: v0.92 QA fixes
1. RT-P01: World of Warcraft (retail): every tab, 0 WoW Forever or Classic items ("Undermine Supply Crates" gone). WoW Forever still shows Forever news. Cities: Skylines: 0 Skylines II posts.
2. Call of Duty: Catch Up shows the current MW4 season ("Latest · …Season 1 Reloaded…"), never "No balance changes" alone.
3. Roblox, PUBG, PoE2, Valorant, OW2, Fortnite: no ad-revenue post, PGC, "Table of contents", trailer or esports in the card, Next Move, Don't Miss Out or the "For <game>" block.
4. Minecraft, Rust, Genshin, HSR, R6: if no balance change is new, Catch Up names what is new ("New: …" or "New from the developers: …").
5. CS2, Hearthstone, Cities: Skylines: no "Playoffs", "Starts Tomorrow" or "free until the 16th of November" on any tab.
6. ARC Raiders, Fallout 4, Marvel Rivals, OW2: no "&#39;" or "&amp;". WoW: no "Chathoa Chathoa".
7. Press Alt+Shift+A with the briefing open: it hides, a tray message says how to get it back, and no Time to Play XP is awarded.
8. Hide and show the overlay 5 times (hotkey and tray): the logo animation plays every time.
9. Close the briefing, open AFKed from its small icon and press Refresh: the loading screen ends (with the news, or after ~12 s with "Couldn't refresh right now").
10. Press Time to Play: the closing animation shows the seasonal (Christmas) logo, not the plain one.

## AO. v0.92.0: gameplay-only catch-up, own-game news, recovery
1. Any 5 games: every line of "The 30-second catch-up" is a balance change or new content (mode, map, season, class). No trailer, store post, giveaway, codes, event, esports or headline. Same for Your Next Move.
2. A game with only events or store news (GTA, Roblox, Fortnite between seasons): no catch-up card; Catch Up says "No balance changes since you last played."
3. WoW Classic: no WoW Forever, Midnight or retail item anywhere. Cities: Skylines: no Skylines II free weekend. RE4, Fallout 4, MH World: no sibling posts.
4. Cold-open WoW Classic, Slay the Spire and StS2 (clear `%LOCALAPPDATA%\AFKed\cache\news-*.json` for them first): words in under 2.5 s; pictures may fill in after. Note the times.
5. If AFKed ever closes on its own: start it again, then send `crash.log`. It should now hold a "previous run … ended without shutting down" block with Windows' error record (module and exception code).
6. Normal use: afked.log never says "previous run … ended without shutting down" after a normal quit or restart.

## AN. v0.91.0: v0.90 test fixes
1. WoW Classic: no WoW Forever video or Midnight/War Within items; Wowhead Classic news shows. MH World: no Wilds/Stories. Cities: Skylines: no CS2. Resident Evil 4: no Veronica/Requiem.
2. Slay the Spire 2 launches its own briefing; Slay the Spire 1 has no StS2 or Neowsletter posts.
3. Call of Duty with everything read: Catch Up shows the season as "Latest · date", never "Fast hands, heavy fire."
4. Any game: the 30-second card has three lines at most and no trailer.
5. Hearthstone: no "Minion Updates: Old" or "Dev Comment" as a buff; no "2v2 Tavern Brawl Starts Tomorrow!" days later. CS2: no "Playoffs at the PGL Singapore Major" after the final.
6. Roblox: no "Open Cloud", "Badges Updates" or "Materials" rows. Diablo IV: no "Download Invokers here" summary. Fortnite/Apex: no headline or trailer as Your Next Move. OW2/WoW Meta: no Battle.net recap.
7. GTA V / Hearthstone: never "Checking what changed…" above loaded stories.
8. EA SPORTS FC: no "Engines on. Go race." outro.
9. If AFKed ever exits on its own: send %LOCALAPPDATA%\AFKed\crash.log (also in the diagnostics bundle).

## AM. v0.90.0: identity guard, empty Catch Up, Watch creators, official feeds
1. Slay the Spire: no "Slay the Spire 2" items. Monster Hunter: World: no Stories 3 or Wilds. Fallout 4: no TV show or Shelter. Cities: Skylines Watch: no CS2 tutorials.
2. Team Fortress 2, Left 4 Dead 2, Resident Evil 4: if the header counts an update, Catch Up shows a row.
3. Stardew Valley: an old patch reads "Dec 20, 2025"-style dates with the year.
4. Fortnite: Your Next Move has no "Join Fortnite Shatters Records…". Roblox: no "Claim … codes" moves.
5. Watch on Dead by Daylight, TFT, Minecraft: several creators; search-found videos say "From YouTube search"; no Shorts.
6. Deadlock, Rust, Destiny 2: What's New shows the developer's own posts (changelog, Facepunch, Bungie). WoW Classic shows Wowhead Classic news.
7. A briefing: press Esc three times: the window stays open (only closes overlays).

## AL. v0.89.0: content-value audit, YouTube top videos
1. Hearthstone › Catch Up: no "36.6.3 … Released 8h ago". If 37.2.2 shows, it's dated Dec 10 with its changes.
2. Counter-Strike 2 › Catch Up: "FURIA crowned PGL Major Singapore champions…" and the map-pool change. No "Grand Finals on Sunday", no "Playoffs at the PGL Singapore Major".
3. Call of Duty › Catch Up: the MW4 Season 1 Reloaded row is labelled "MW4". The title chips read MW4 · BO7 · WZ · BO6 · CDL, all lit until you pick; your install's title is first. Pick BO7 only: MW4 rows go.
4. Fortnite › Catch Up: no "leak" row. Street Fighter 6: no "Sells 8 Million", no "New Outfit". Genshin: no #hashtags in any title.
5. Watch on Dead by Daylight, Hearthstone or Deadlock: videos from several creators, some saying "From YouTube search". No "nothing in 30 days" message.
6. League of Legends › Catch Up patch row: no trailing ", Akshan, W - Brushmaker".
7. What's New on any game: no "Game Discovery / Your games" carousel at the end.
8. EA SPORTS FC: the game is called "EA SPORTS FC 27".
9. GTA V with one story: no "You're 1 minute away from being caught up".

## AK. v0.88.0: v0.86 audit fixes, Discover search, seasonal loading screen
1. World of Warcraft (retail) › Catch Up: no WoW Forever items (no Hyjal Summit, Barrow Deeps or Forever hotfixes). Call of Duty: no MW4 or DMZ (the "MW4 and Warzone Season 1 Reloaded" post may stay: it's Warzone's season too).
2. Build Lab › WoW Forever › Gear Progression: Combat Rogue Dungeon gear and every other list: no trinket or ring twice, no neck enchant, enchants read "Agility +9".
3. The Tavern tab › All Side Quests ›: the full list opens; Loot Goblin and Don't Stand in the Fire start.
4. Gear Progression with "Unsaved changes" › My Builds › open another build: Save and open / Discard and open / Keep editing. Open it with Discard? Your gear changes are gone. Open via any other way, then Gear Progression: your changes are back.
5. Don't Stand in the Fire › Practice Arena: tiers 1–2 fully open (your best tier was 3); Living Bomb at tier 1 or 2 practises; standing still fails it.
6. Escape from Tarkov: one outage row with "+ N more sources". Warframe: one Tau row. WoW Forever What's New: the podcast once, no "Ditto…" caption.
7. Path of Exile 2: first row GGG's "1.0 Full Release is Here!"; no 958,000 or "Million Players" anywhere.
8. Discover: no Halo Infinite - Insider; a search box at the top: type "path", Path of Exile 2 appears; click it, its briefing opens.
9. Build Lab › game picker: one Call of Duty entry; Path of Exile 2 is the first "Coming soon" game.
10. A briefing: Esc closes what's open, goes back to Catch Up from another tab, and then does nothing (no collapse).
11. Open a game: the loading screen's big logo has the Christmas lights and snow.

## AJ. v0.87.0: seasonal logos, notifications
1. Open any game: the header logo shows Christmas (lights flickering one by one, snow falling, a glow on the letters) and keeps moving while AFKed is open. Note CPU in Task Manager with AFKed open: it should stay low (a fraction of a percent).
2. Locker › Logo effect: Automatic Seasonal is equipped; pick Cosmic, then Haunted, then Classic: the header changes at once, no restart. AFKed Inferno shows locked below level 100.
3. Press Time to Play (minimized): the small icon shows the same moving theme. After 6 s it lands to "powered by afked.ai" exactly as before, with no theme; hover to wake it and the theme moves again.
4. With the small icon up during play, wait for a background check that finds something new: the icon glows, the teaser slides out and the sound plays (check Settings › Notifications if it doesn't). The count equals the header's "N new stories".
5. Open a story marked NEW, go back: its NEW chip is gone.
6. Windows Settings › Accessibility › Visual effects › Animation effects off: the logo shows a still frame.

## AI. v0.86.0: Steam news, briefs in a row, narrow overlay
1. Open ARK: Survival Ascended, Dota 2 and Apex from My Games: each shows Steam news (no "Couldn't check"). afked.log has no "source cooling down" for api.steampowered.com.
2. Open ten games from My Games in a row, quickly: the last one loads as fast as the first; the shortcut reopens the last game, not an earlier one.
3. My Games: no "Halo Infinite - Insider"; launching the Insider build briefs Halo Infinite.
4. Build Lab: the game picker lists Call of Duty and WoW Forever first, then popular games marked "Coming soon" (Path of Exile 2 among them). No Bad Company 2. Picking a "Coming soon" game says so, with no tools.
5. At the default compact size: minimize and settings are on the header bar; wider overlays add lock and Discord. "›" on the tab bar shows the next tabs; "‹" comes back.
6. Dota 2 › Catch Up: "New Hero: Bex & Bogg" first, above "Dota 2 Update - 12/7/2026".
7. The end of Catch Up: "You're caught up on what matters" and "See the rest in What's New ›" opens What's New.
8. WoW Forever › Worth Watching: a video from the last day or two, not last week's.

## AH. v0.85.0: briefing quality
1. Path of Exile 2 › Catch Up: the first row is "1.0 Full Release is Here!" with GGG's own line about the new classes and Ascendancies. No "958,000 Concurrent Players!", no Nov 29 interview at the top, no "91GB" line under GGG's post.
2. Path of Exile 2 › What's New: "Fully Releases Soon - What You Need to Know" is gone. Meta: the Knight Sword guide has no "Free PC games : Freebie fest" line.
3. Path of Exile 2 › For Path of Exile 2: no topic heading with nothing under it.
4. WoW Forever / World of Warcraft › Catch Up: "Hunter Arcane Shot" (never "Druid Arcane Shot"); "Druid Lacerate".
5. WoW Forever › For WoW Forever › Best Builds: no raid boss or Tier 0.5 gear guides (they're under Raid Guides).
6. Minecraft › Catch Up: no TikTok story at the top.
7. The menu (☰) has no Tavern or Side Quests entry; WoW Forever's own tab opens The Tavern.

## AQ. v0.93.1: frozen header + smooth scrolling
1. Open any game. Click into the search box (Ctrl+K or the search icon), drag-select some text, release outside the box. Then click Settings, the Menu button and the search icon: each responds.
2. Drag the scrollbar thumb and release it far to the left of the overlay. Settings and Menu still respond.
3. On WoW Forever Catch Up (the longest page), scroll with the wheel: it glides, no visible stutter.
4. Hide with the close button, reopen from the tray: every header control responds.

## AR. v0.93.2: adaptive menus (RB-2)
1. Minecraft: Discover · Mods · Builds · Farms & Redstone · Seeds & Discoveries · Updates (+ Watch, Community, Toolkit). No Meta.
2. Roblox and GTA V: no Meta. GTA V: Weekly Bonuses first; Mods and Secrets & Guides present; open Mods: the page says "Story" at the top.
3. Call of Duty: Meta & Loadouts, Patch Notes, Ranked, Events, Optimize, Weapon Builds, Zombies Guides; Weapon Builds says "Multiplayer" at the top.
4. Hearthstone: Meta Decks. WoW: Raids & Mythic+. WoW Forever: Raids & Dungeons, no Mythic+ anywhere in the menu.
5. Same tabs on two consecutive opens, and with the PC offline (sources failing): empty pages say "Couldn't check…", tabs don't disappear.

## AS. v0.93.3: v0.93.1 QA fixes
1. Open a briefing, close it with X, right-click the tray icon › Open latest briefing, press Ctrl+K at once (no click): search opens.
2. Same with the notification's click, and with Alt+Shift+A from the desktop (no game in front).
3. Over a running game, Alt+Shift+A reopens without taking the game's keyboard; click a tab, then Ctrl+K opens search.
4. Hide AFKed, then show its window from outside (any tool that calls ShowWindow on it): the briefing reopens and every header control (X included) responds.
5. Call of Duty buttons read "Meta & Loadouts · Warzone", "Weapon Builds · Multiplayer", "Zombies Guides · Zombies"; GTA V "Weekly Bonuses · Online", "Mods · Story".

## AT. v0.93.4: Discover + Coming up (RB-1)
1. WoW, CoD, PoE2, Minecraft, GTA V: Discover is the first tab and opens by default; it reads "Back from AFK: N days" (or "Since your last session"), then "While you were AFK" with up to 3 rows. No "Catch Up" or "What's New" tab on any game.
2. "While you were AFK" never shows a trailer, a store post, esports, a guide/table of contents or a TikTok/meme story.
3. Diablo III (launch it, or search "Diablo III"): Discover shows "Coming up · Season 41: Eternal Conflict · Fri Dec 18 · in N days" from Blizzard News; on Dec 18 it reads "Live".
4. A game without its own menu (e.g. Oblivion Remastered): Discover also lists "Patches & developer news" below, each story once.

## AU. v0.93.5: v0.93.4 QA fixes
1. B101: tray reopen → Ctrl+K → close (icon) → Ctrl+K → close (Ctrl+K) → Ctrl+K: search opens every time.
2. B93: Diablo III Discover shows "Coming up · Season 41: Eternal Conflict · Fri Dec 18 · in N days" (after one refresh so the article's description is read).
3. B03/B66: CoD, Minecraft and Diablo IV Discover each show "While you were AFK" with at least one row.
4. RC1: no press filler, opinion, DevForum/API notice or other-platform news in "While you were AFK" on Fortnite, PoE2, Roblox.
5. RC5: no "Diablo V" story on Diablo III, no "Elder Scrolls VI" story on Oblivion Remastered.

## AV. v0.93.6: named changes, filled meta, Coming up from the developer's channel
1. LoL, VALORANT, Apex, WoW Forever, TFT (after a refresh): every ▲/▼ change names the champion/agent/weapon/class and, for abilities, the ability; no "45% → 45%", no "Over 250 items buffed", no "Paladin (3 changes)", no "Related Articles" lines.
2. Marvel Rivals Hero Meta and Apex Legend Meta show "Latest balance changes" when there are no tier lists.
3. Oblivion Remastered has no Meta tab.
4. Fortnite Discover: "Coming up · Doctor Doom · Thu Dec 17 · tomorrow" (until Dec 17), from Fortnite's own channel.

## AW. v0.93.7: v0.93.5 QA fixes
1. Tray reopen → Ctrl+K opens → Ctrl+K closes → Ctrl+K opens → Esc: search closes and the game window is in front. 3 cycles.
2. Coming up (after one refresh so posts are re-read): Roblox "Giftsplosion · Thu Dec 17", GTA holiday event from Dec 17, Apex Winter Express "Live · ends …" if its post states the end, Diablo III Season 41, Fortnite "Doctor Doom · Thu Dec 17" (its own channel). Games with nothing official show no Coming up.
3. CoD, D4, FN, MC, VAL: no video, trailer, guide or esports row in "While you were AFK"; with nothing qualifying, one line "Nothing to catch up on since you last played."
4. GTA, CS2, Oblivion: no row older than the last session in "While you were AFK" (a quiet game's archive reads "From the archive").
5. Diablo IV Season & Events shows Blizzard's season post.

## AX. v0.93.8: update first, simple menus
1. Each of the 19 games after one refresh: the first block under the header is "Latest patch · <date>" with at least one named change (numbers when the source gives them), above Coming up and "While you were AFK". Games whose sources have no update post start with Coming up.
2. WoW Forever: Discover · Builds & Talents · Raids & Dungeons · Events & Resets · Patch Notes · Addons (+ The Tavern); no chip row; Addons opens with CurseForge; Watch/Community aren't tabs; the toolbox icon in the header opens Toolkit.
3. Every game: at most 6 tabs (plus WoW Forever's Tavern); each tab shows only what its name says.
4. Esc with search open puts the running game in front, 3/3.
5. Diablo IV Season & Events shows Blizzard's season post.
6. Memory after a 19-game cycle: target ≤ 200 MB WS (measure a few seconds after hiding).

## AY. v0.93.9: the update in the notes' words, no empty tabs
1. Every one of the 19 games, after one refresh: the first block is "Latest patch · <date>", "Latest update · <date>" or "No patch feed for <game> yet". LoL/TFT lines show old → new numbers; VALORANT "Warden: Fire rate 6.5 → 7…"; Marvel Rivals leads with the Balance Post; GTA V with GTA Online's weekly post; Fortnite/Minecraft/Roblox say "No patch feed"; Diablo III (caught up) still shows its card.
2. No tab opens to "Nothing new on…" or "Nothing here in the last 30 days".
3. Retail WoW: Addons opens with CurseForge; Weekly Reset shows only reset/vault/affix/holiday items.
4. Diablo IV: Season & Events shows "Season 16 Now Live"; the top card is dated Dec 15.
5. Apex: Coming up shows "Winter Express Event · Live".
6. Memory after a 19-game cycle ≤ 200 MB.

## AZ. v0.93.10: Blizzard's WoW site as a source
1. Retail WoW after one refresh: Coming up shows "The Festive Feast of Winter Veil · Live · ends …" (Blizzard's dates, Dec 15 – Jan 2). afked.log shows `blizzard-wow-site` fetched with no error.
2. Retail WoW Weekly Reset lists the Winter Veil post.
3. WoW Forever: no Retail dates shown as Forever's.

## BA. v0.94.0: CoD, tabs match labels, Watch, top-30
1. Call of Duty (with "Black Ops 7" still chosen): top card is the Warzone Season 1 Reloaded notes with Hunter 30 → 22 and Impact Warhead 25 → 45; tabs include Meta & Loadouts and Patch Notes.
2. Diablo IV: no "No balance changes since you last played." under the card.
3. PoE2 Coming up: no "Refer a Friend" or "FAQ". Roblox: "No patch feed for Roblox yet".
4. No tab opens to content that doesn't match its name (FN Quests, MC Seeds, CoD Zombies, CoD Events, PoE2 Patch Notes); none opens empty.
5. Every game: "▶ Watch" at the right end of the tab bar, same place; one click opens the list, one click plays. No Watch/Toolkit tabs (Oblivion included).
6. Search "dota", "pubg", "ow2", "dbd", "tarkov", "eft", "r6", "siege", "rl", "gta 6" each open the game.
7. GTA Online card starts "This week (Dec 10–Dec 16): …".

## BB. v0.94.1
1. TFT (after one refresh): every top-card line names its trait or unit ("Classical: 6-Piece Damage Amp …"); no "No balance changes" line.
2. TFT, VALORANT, Fortnite, PUBG, Diablo IV: no "No balance changes" under the top card.
3. Roblox: no DevForum post anywhere (Discover, While you were AFK, tabs).
4. TFT: no "While you were AFK" row opens a video.
5. WoW Weekly Reset: no Omnium Folio story. PoE2 Patch Notes: no Refer a Friend.
6. Overwatch 2: no Hero Meta tab unless it has content. Warframe: top card is the Tau update.
7. Coming up: Fortnite "Winterfest · reported by Destructoid · no official date yet"; WoW Forever "Winter Veil · reported by Game Rant · no official date yet".
8. If AFKed ends unexpectedly: crash.log has "last action: …" and, for a native crash, Windows' Application Error record.

## BC. v0.94.2: PUBG, Rocket League, Siege official news
1. PUBG after one refresh: "Patch Notes - Update 44.2" from PUBG: BATTLEGROUNDS (KRAFTON); afked.log has no error for krafton-pubg-news.
2. Rocket League: "Rocket League S25 Patch Notes v2.80" from Rocket League (Psyonix), dated Dec 14.
3. Rainbow Six Siege: top card "Y11S4.1 PATCH NOTES", Dec 15, from Ubisoft, "Read more" opens Ubisoft's page.

## BD. v0.94.3: no exits across a pass
1. Open all 30 games in one session, closing each briefing with Time to Play. AFKed never exits; crash.log has no "ended without shutting down".
2. afked.log "briefing shown" lines: the "gdi N" count stays roughly flat (under 1,000) across the pass.

## BE. v0.94.4: the crash's real cause (dump-proven), QA v0.94.3 items
1. Open all 30 games in one session, closing each with Time to Play, then reopen 10 with Alt+Shift+A. AFKed never exits; crash.log has no "ended without shutting down"; Windows' Application log has no AFKed.exe Application Error.
2. Rocket League: the top card reads "Psyonix on Steam" (or "Rocket League (Psyonix)"); Coming up lists no patch notes.
3. Fortnite Coming up: "Winterfest · reported by Destructoid" with "Destructoid" under it, never "Destructoid · Official".
4. Retail WoW: no empty tab; Weekly Reset (if shown) lists The Festive Feast of Winter Veil; its card has no "▲ New This Year" line.
5. Path of Exile 2: the 1.0 card has no "92 hours grinding" line.
6. Call of Duty with "Black Ops 7" chosen: BO7 / WZ / MW4 / BO6 / CDL buttons under "Back from AFK" and on the Watch page; no Modern Warfare 4 article on Discover; Patch Notes still lists every title.
7. Rainbow Six Siege: Y11S4.1 Patch Notes dated Dec 15.
8. Watch (after the 09:17 UTC video job): count the list on each of the 30 games.

## BF. v0.94.5: Watch counted the app's way, BF6 logo, BO7 patch card, no videos on Discover
1. Battlefield 6: the header reads "Battlefield 6" (no gray box).
2. Call of Duty with "Black Ops 7" chosen: the Latest patch card is a Black Ops 7 item, or says there are no Black Ops 7 patch notes since your last session. No Warzone card under "Showing Black Ops 7". Patch Notes still lists every title.
3. Every game's Discover: no Worth Watching card, video column or video row. The Watch button opens the videos.
4. Oblivion Remastered: no Watch button.
5. Watch on each of the 30 games (after the 09:17 and 21:17 UTC video runs): count; Rust lists no programming videos.
6. One 30-game session with zero exits.

## BG. v0.94.6 RC4: regressions only + tab stability (pre-ship QA of RC3 failed on one item)
Pre-ship pass (ACCEPTANCE_RULES.md). Before the pass: Call of Duty on Black Ops 7; copy state.json + cache\.
1. WoW Forever: no "Blizzard claims…", "they exclaim", "who was supposed to" or "one sums the situation up" text anywhere: Discover (catch-up and Patch Notes & Hotfixes), Raids, Patch Notes. The GamesRadar+ story, where shown, appears by its headline ("Blizzard's WoW Forever raid nerfs have accidentally left one boss with a major buff, fans say").
2. WoW Forever top card is the newest hotfix post (Dec 16 or later) with its changes; Events, Addons in the row.
3. CS2 Premier with Valve's Season Five line; BF6 Optimize + Maps & Modes; CoD on Black Ops 7; Marvel Rivals/VALORANT/CoD named lines; BF6 2.1.3.0; Rust's card; zero exits.
4. Note: on the RC3 data, WoW Forever's "While you were AFK" says "Nothing to catch up on since you last played." when the hotfix card above already holds everything new (the GamesRadar+ row was the only other one).

## BH. v0.94.7 RC6: game identity (Left 4 Dead, Dark Souls Remastered, honest search line)
Pre-ship pass (ACCEPTANCE_RULES.md). Screenshots from the running UI, search page and Discover games:
1. "left 4 dead" opens **Left 4 Dead** (first hit, "The original co-op zombie shooter"). Its page carries only its own Steam news: no Left 4 Dead 2 headline.
2. "left 4 dead 2" opens **Left 4 Dead 2**, as before, with no Left 4 Dead line.
3. "dark souls" opens **DARK SOULS: REMASTERED** (first hit). Its page carries only its own news: no Dark Souls III headline.
4. "dark souls 3" / "dark souls iii" open **DARK SOULS III**, as before.
5. Honest line, above the game results:
   - "dark souls 2" → "Dark Souls 2 isn't in AFKed yet. Showing DARK SOULS: REMASTERED"
   - "diablo ii" → "Diablo II isn't in AFKed yet. Showing Diablo III"
   - "portal" → "Portal isn't in AFKed yet. Showing Portal 2"

   No line for "left 4 dead", "dark souls", "battlefield", "fallout" or "gta".
6. Path of Exile: no "Path of Exile 2" headline. WoW Classic: no "WoW: Forever" headline. Call of Duty: Black Ops 7 stories still show.
7. Everything from BG still holds (WoW Forever newest hotfix, no GamesRadar+ quote lines, CS2 Premier, BF6 Optimize, CoD on Black Ops 7). Zero exits.
8. RC2 (RC1 failed):
   - "dark souls" → DARK SOULS: REMASTERED shows "Online features for the PC version have been reactivated." (Older · Nov 9, 2022) under "All caught up. Nothing new lately, so here's the latest from the archive." Its latest-update card reads "No DARK SOULS: REMASTERED update in the last year. Its last patch post, from Nov 9, 2022, is below."
   - Titanfall 2, Sekiro and Celeste show dated posts, not a bare "All caught up." Celeste: "Latest patch · Mar 29, 2021". No "ELDEN RING" on Dark Souls Remastered.
   - Slay the Spire and Battlefield 1: "The latest posts in … news sources are about other games, so AFKed shows them on those games' pages."
   - Latest-patch cards older than ~10 months show the year (New World "Nov 4, 2025", Horizon Forbidden West "May 2, 2024").
   - With DARK SOULS III open, Discover games for "dark souls iii" lists DARK SOULS III first ("Open now"). The search page shows DARK SOULS III with no "0 results" or "Nothing in AFKed's intelligence" under it.
9. RC3 (RC2 failed on Coming up). Fortnite's Coming up shows "Doctor Doom · Started Thu Dec 17" (until Dec 24). Roblox's Coming up shows "Giftsplosion · Live · ends in … days, per IGN" under a header with "1 event running". Tarkov's header has no "event running". In every Top-30 header, "N events running" equals the number of Live rows in Coming up.
10. RC4 (RC3 failed):
   - GTA VI's Discover has "While you were AFK" with Dexerto's "GTA 6 players uncover more cut locations…".
   - CS2's Watch page lists at least 10 videos.
   - Every game below 8 videos says "Only N current videos about … in the last 30 days" above the YouTube and Twitch links.
   - No Bangla, Hindi or Spanish videos on GTA V, Apex or Split Fiction.
   - Deep Rock Galactic's Coming up reads "Yuletide 2026 - Preview · Live" with "1 event running".
   - Rainbow Six Siege's Dec 4 dev blog stays off: it passed 14 days at 6:00 AM CT on Dec 18.
11. RC5 (RC4 failed):
   - WoW Forever's tab row shows Discover, Builds, Raids, Events, Patch Notes (with its badge), Addons and The Tavern, in that order, with no "›", including at 627 px.
   - WoW Forever's Discover has "Coming up · Winter Veil · reported by Game Rant · no official date yet" even after Game Rant's story has been read.
   - PUBG's Watch shows "Only N current videos…" whenever its page has fewer than 8, with N equal to what the page shows.
12. RC6 (RC5 failed on PUBG's line). PUBG Watch at 627 px, scrolled to the bottom, reads "Only 6 current videos and 2 Shorts about PUBG: BATTLEGROUNDS in the last 30 days.", with the numbers matching the page. CS2 reads "Only 7 current videos and 2 Shorts" if its page shows 7 and 2. Fortnite, Roblox, Overwatch 2 and Marvel Rivals have no line.

## BI. v0.94.8 RC1: Watch (second key, Tarkov, empty-page line, hover, official channels)
Pre-ship pass (ACCEPTANCE_RULES.md). Screenshots from the running UI at 627 px.
From RC2: run **USE-KIT-WATCH-DATA.cmd** first, then quit AFKed from its tray icon and start it again. Watch then reads the kit's `top-videos.json` (the candidate's data; its date is in BUILD-INFO.txt), not afked.ai; afked.ai and other players are unchanged. `afked.log` says "top-videos: using the local file …". **STOP-KIT-WATCH-DATA.cmd** goes back to afked.ai after the pass.
1. **Escape from Tarkov › Watch:** no Pestily video, no "Sorc Varashta", "HCSSF" or "POE2" anywhere on the page or behind "See all". LVNDMARK, Glorious_E and search results stay.
2. **Split Fiction › Watch:** either current English videos, or the line "None of the N videos AFKed found about Split Fiction can go on this page: …" with its reasons, above the three YouTube and Twitch links. Never a blank page under the chips.
3. **Hover:** on any Watch video row or card, a tooltip shows the full title, "<channel> · <views> · posted <Mon D>", and "Click to watch on YouTube". It disappears when the pointer leaves. No other content (Discover, Updates) gained tooltips.
4. **Official channel:** on a game with a developer channel (Dota 2, Apex Legends, Marvel Rivals), Watch's Official chip lists the developer's video. At most one official video in the main list.
5. **Thin games:** record Watch's count for the 8 QA flagged in v0.94.7-RC6 and for PUBG, CS2, WoW Forever. Each page either lists 8+ or shows "Only N current videos…" with the links.
6. **WoW Forever › Watch:** lists 8+ videos from the last 14 days. MrGM's Dec 1 Trading Post video does **not** come back: a game with 8+ good videos in 14 days shows 14 days (founder rule, 2026-12-17); the 30-day reach is only for thinner games. Record what MrGM videos show.
7. **VALORANT, Call of Duty, Fortnite › Watch:** TenZ, tarik, Metaphor, Ali-A, SypherPK still listed as before (the boilerplate rule must not drop dedicated creators).
8. Everything from BH still holds (Left 4 Dead, Dark Souls Remastered, honest search line, Coming up "Started", PUBG line at 627 px). Zero exits.
9. **RC2, Diablo III › Discover:** "Latest update · Sat Nov 28 / Season 41: Eternal Conflict / Diablo III Season 41 begins on December 18…" as the first block, at any time through Jan 8. No "No patch feed" line on any game that had a Latest update card on RC6.
10. **RC3, Dark Souls Remastered › Discover:** "Latest update / No DARK SOULS: REMASTERED update in the last year. Its last patch post, from Nov 9, 2022, is below." then "Patches & developer news" with the Nov 9, 2022 post, also now that new Dark Souls videos are in. The May 25, 2018 "has arrived" post is no longer listed: the page keeps the newest developer post, not every one, once it has new stories.
11. **RC3, cards that changed for the better** (newer patch, or a card where RC1/RC2 said "No patch feed"): The Last of Us Part I v1.1.5 (Jul 3, 2025; was v1.1.4), God of War Ragnarök "Patch 9.1 Released" (Aug 20, 2025), God of War "Patch v01.0.13", DARK SOULS III "Patch 1.15.2", Halo: The Master Chief Collection "February 2025 Update", Overcooked! 2 dated archive line. Record any game whose card or Coming up row differs from RC2 in any other way.
12. **RC3, Frostpunk 2 › Discover:** Coming up keeps "The Surge: Third Expansion · Started Mon Dec 14" through Dec 21.
13. **RC3, Watch:** PUBG, League of Legends, GTA V, Dead by Daylight, Deadlock and Warframe were searched first (kit data date in BUILD-INFO.txt). Record each page's count.

## BJ. v0.94.9 RC1: polish (side menu, GTA V Watch, R21, accent search)
Pre-ship pass (ACCEPTANCE_RULES.md). Run USE-KIT-WATCH-DATA.cmd first (the kit's Watch data); STOP-KIT-WATCH-DATA.cmd after.
1. **Side menu slide-out, screen recording from the running app** (required before the Store): open the menu (☰) and close it, 5 times each, on a text-heavy page (WoW Forever Catch Up, all stories open) at 627 px and at full width. Record at 60 fps or more. Pass: no visible stutter or jump; the menu takes about 180 ms; the page under it doesn't flash or redraw; labels move with the menu (mid-slide, the menu is partly outside the window by design). Also with Windows "Animation effects" off: the menu opens at once.
2. **GTA V › Watch:** 8+ current videos, none of them GTA 6 walkthroughs ("GTA 6 Mission #…"); or "Only N current videos…" with the links. Record the count.
3. **Search:** "god of war ragnarok" lists God of War Ragnarök first; "god of war" lists both.
4. **R21:** the RC's quality report shows R21.stable 0 with baseline 0 (blocking).
5. Everything from BI and BH still holds; Top-30 tabs, Latest update cards and Coming up rows match v0.94.8. Zero exits.

## BK. v0.94.9 RC2: RC1's two live-UI failures fixed (side menu labels, GTA V language and chips)
Pre-ship pass (ACCEPTANCE_RULES.md). Run USE-KIT-WATCH-DATA.cmd first (the kit's Watch data, refreshed Dec 28); STOP-KIT-WATCH-DATA.cmd after.
1. **Side menu, 60 fps recording from the running app:** open and close ☰ 5 times at 627 px on WoW Forever Discover; extract frames at 10/25/45/65/85%. Pass: no white or opaque box behind any label, number, icon or badge on any mid-slide frame; the slide stays smooth (~150–180 ms). Also at full width.
2. **GTA V › Watch:** 8+ videos, all English GTA V / GTA Online; no Bangla or Hindi roleplay ("Sheru Bhai", "Shinchan"), no GTA 6 walkthroughs. Record the count.
3. **Search chips:** open GTA V, then search "god of war" and "god of war ragnarok": no chip from a video title ("sheru bhai", "bangla gameplay", "chop", "franklin shinchan"). Repeat on three other games (Fortnite, Minecraft, League of Legends): every chip is a genre search or a name from the game's articles.
4. **Quality report:** R21.stable 0 and R22.chip-source 0, both blocking.
5. Everything from BJ items 3–5 still holds (accent search, NARAKA headline, Top-30 tabs, Latest update cards, Coming up rows). Zero exits.

## BL. v0.94.9 RC3: RC2's two Watch failures fixed (an upgraded cache, repeated series)
Pre-ship pass. **Do not wipe the cache**: install over RC2 as a player upgrades. Run USE-KIT-WATCH-DATA.cmd first; STOP-KIT-WATCH-DATA.cmd after.
1. **GTA V › Watch on the existing cache:** 8+ videos, all English GTA V / GTA Online, all 14 days old or less; 0 HAMID-T GAMING, 0 Shinchan/Sheru Bhai, 0 GTA 6 walkthroughs. Record the count.
2. **Repeated series:** at most one BG Fox Gaming "Street Dealers, Gun Van & Shipwreck Locations" card on GTA V; on Escape from Tarkov at most one LVNDMARK "SEASON 2 IS HERE" and one Pestily "SEASON 2 START LIVE AND GAMING!" card. Different videos from one channel (Black Ops 6 and Black Ops 7 gameplay) both stay.
3. **The upgrade path on 3+ games:** open three games whose Watch you opened on RC2 (e.g. Fortnite, Rust, Tarkov): none shows a video that isn't in the kit's top-videos.json.
4. **Quality report:** R21.stable, R22.chip-source and R26.series all 0 (blocking).
5. Everything from BK still holds: side-menu mid-slide frames clean (0 white boxes), chips from articles only, accent search, Top-30 tabs and cards. Zero exits.
