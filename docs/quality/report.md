# AFKed quality gate

Checked 58 games. Rules: docs/LEARNED_RULES.md.

**PASSED** (no rule worse than the baseline).

| Rule | What it checks | Findings | Games | Baseline |
|---|---|---|---|---|
| R1.card-gameplay | 30-second card rows are gameplay (balance or content), never trailers, store, events, esports, videos or news | 0 | 0 | 0 |
| R1.move-gameplay | every Next Move comes from a gameplay item | 0 | 0 | 0 |
| R1.move-verb | every Next Move starts with an action verb | 0 | 0 | 0 |
| R1.catchup-block | every story on the Catch Up screen, in every block, is the kind that block allows (as rendered) | 0 | 0 | 0 |
| R2.meta-coverage | the game has a Meta tab, or says why not | 28 | 28 | 113 |
| R3.card-unit-number | every card row about a change names it with a number | 3 | 2 | 18 |
| R3.heading-as-change | no section heading (Old/New, Dev Comment, Table of contents) is shown as a change | 8 | 2 | 9 |
| R4.count-without-rows | a header that says "N new" has Catch Up rows | 0 | 0 | 2 |
| R4.expired-event | no event that has already happened is shown as upcoming | 0 | 0 | 39 |
| R4.latest-patch | the latest patch is the newest patch-typed story | 3 | 3 | 10 |
| R5.wrong-game | no story is about a sibling game or another edition | 0 | 0 | 0 |
| R6.card-copies-tab | the card never repeats a line from another tab word for word | 19 | 17 | 96 |
| R6.duplicate-sentence | no sentence appears twice on one screen | 0 | 0 | 0 |
| R6.html-entity | no HTML entity (&#39;, &amp;) on any screen | 0 | 0 | 0 |

## By game

### WoW Forever (top-30 #1): 1 findings

Tabs: Discover, Builds & Talents, Raids & Dungeons, Farming, Events & Resets, Patch Notes, Addons, Watch, Community, Toolkit, The Tavern. Card: "▲ Mage and Priest absorbs, Druid Lacerate · ▼ Shaman Stormstrike and Rage of the Storm" / "Easier: Hyjal Summit, Barrow Deeps" / "▲ Warlock Drain Life · Easier: Hyjal Summit".

- `R3.card-unit-number` "Easier: Hyjal Summit, Barrow Deeps"

### Counter-Strike 2 (top-30 #2): 0 findings

Tabs: Discover, Updates, Smokes & Lineups, Strategies, Premier, Esports, Optimize, Watch, Community, Toolkit. Card: "Removed Boulder, Fachwerk, and Shelter from official matchmaking pool".


### League of Legends (top-30 #3): 0 findings

Tabs: Discover, Champion Meta, Builds & Runes, Counters, Patch Notes, Ranked, Esports, Watch, Community, Toolkit. Card: "Patch 26.24 is live. ▲ Akshan: Damage 8 → 12 (+50%) · ▼ Kai'Sa: Damage 40 → 35 (−12%)".


### Dota 2 (top-30 #4): 1 findings

Tabs: Discover, Hero Meta, Item Builds, Counters, Patch Notes, Esports, Watch, Community, Toolkit. Card: "New Hero: Bex & Bogg".

- `R2.meta-coverage` Meta is empty (6 stories)

### Fortnite (top-30 #5): 0 findings

Tabs: Discover, Weapon Meta · Battle Royale, Quests & Events · Battle Royale, Patch Notes · All modes, Ranked · Battle Royale, Optimize · All modes, Creative Islands · Creative, Events & Rewards · LEGO & Festival, Watch, Community, Toolkit. Card: (hidden).


### Grand Theft Auto V (top-30 #6): 0 findings

Tabs: Discover, Weekly Bonuses · Online, Money Making · Online, Vehicles · Online, Businesses & Guides · Online, Updates · All modes, Mods · Story, Secrets & Guides · Story, Watch, Community, Toolkit. Card: (hidden).


### VALORANT (top-30 #7): 0 findings

Tabs: Discover, Agent Meta, Maps & Lineups, Team Comps, Patch Notes, Ranked, Esports, Watch, Community, Toolkit. Card: "Warden: Fire rate increased from 6.5 to 7 rounds per second".


### Minecraft (top-30 #10): 0 findings

Tabs: Discover, Mods, Builds, Farms & Redstone, Seeds & Discoveries, Updates, Watch, Community, Toolkit. Card: (hidden).


### PUBG: BATTLEGROUNDS (top-30 #11): 3 findings

Tabs: Discover, Weapons, Maps, Strategies, Ranked, Patch Notes, Optimize, Watch, Community, Toolkit. Card: "Patch Notes - Update 44.2".

- `R2.meta-coverage` Meta is empty (10 stories)
- `R3.heading-as-change` Patch Notes: "Read the full announcement here."
- `R6.card-copies-tab` "Patch Notes - Update 44.2" ≈ "Patch Notes - Update 44.2"

### Roblox (top-30 #12): 0 findings

Tabs: Discover, Trending Experiences, Events & Codes, Platform Updates, Watch, Community, Toolkit. Card: "Introducing Cloud Play: Smoother, More Stable Gameplay on Lower-End Devices".


### World of Warcraft (top-30 #13): 2 findings

Tabs: Discover, Builds & Talents, Raids & Mythic+, Weekly Reset, Farming, Patch Notes, Addons, Watch, Community, Toolkit. Card: "More Talebound Nerfs on Normal Difficulty - Patch 12.1.7 Hotfixes for December 11th: 2 nerfs, 4 fixes." / "The Shadow Priest Tier Set is in a Great Spot for Patch 12.2" / "Omnium Folio Ninja-Pulling Fixed - Midnight Hotfixes for December 4th".

- `R4.latest-patch` latest is "More Talebound Nerfs on Normal Difficulty - Patch 12.1.7 Hotfixes for December 11th" (Dec 11) but "The Shadow Priest Tier Set is in a Great Spot for Patch 12.2" (Dec 15) is newer
- `R6.card-copies-tab` "The Shadow Priest Tier Set is in a Great Spot for Patch 12.2" ≈ "The Shadow Priest Tier Set is in a Great Spot for Patch"

### Call of Duty (top-30 #14): 2 findings

Tabs: Discover, Meta & Loadouts · Warzone, Patch Notes · All modes, Ranked · Warzone & Multiplayer, Events · All modes, Optimize · All modes, Weapon Builds · Multiplayer, Zombies Guides · Zombies, Watch, Community, Toolkit. Card: "Call of Duty: Modern Warfare 4 and Warzone - Season 1 Reloaded" / "▲ Extreme Resurgence 11 → 25 (+127%), Impact Warhead 25m → 45m (+80%), MW4 Weapons · ▼ Hunter perk 30m → 22m (−27%)" / "Modern Warfare 4: Campaign Early Access Now Live".

- `R6.card-copies-tab` "Call of Duty: Modern Warfare 4 and Warzone - Season 1 Reloaded" ≈ "Call of Duty: Modern Warfare 4 Season 1 Reloaded Patch Notes · Checked just…"
- `R6.card-copies-tab` "Modern Warfare 4: Campaign Early Access Now Live" ≈ "Modern Warfare 4: Campaign Early Access Now Live"

### Dead by Daylight (top-30 #15): 0 findings

Tabs: Discover, Survivor Builds, Killer Builds, Perk Meta, Events & Chapters, Patch Notes, Watch, Community, Toolkit. Card: "▲ Drone deployment cooldown 7s → 6s (−14%) · ▼ Zealous duration 60s → 30s (−50%), Divine Light cooldown 6s → 8s (+33%), Drone initialization time 0.3s → 0.1s (−67%) and 1 more".


### Marvel Rivals (top-30 #16): 2 findings

Tabs: Discover, Hero Meta, Team Comps, Counters, Ranked, Patch Notes, Watch, Community, Toolkit. Card: "Marvel Rivals Version 20261211 Patch Notes - Season 11.5 Begins!" / "▲ Sentinel Strike shield throw damage 45 → 50 (+11%), Deadpool (Vanguard), Groot and 2 more · ▼ Living Legend Shield Value 350 → 300 (−14%), Peni Parker 350 → 300 (−14%)" / "Season 11.5: Dracula Joins the Roster // Dev Vision Vol. 24".

- `R2.meta-coverage` Meta is empty (22 stories)
- `R6.card-copies-tab` "Season 11.5: Dracula Joins the Roster // Dev Vision Vol. 24" ≈ "Season 11.5: Dracula Joins the Roster // Dev Vision Vol."

### Deadlock (top-30 #17): 1 findings

Tabs: Discover, Hero Builds, Items, Matchups, Patch Notes, Ranked, Watch, Community, Toolkit. Card: "Ranked - Beta Season 2".

- `R2.meta-coverage` Meta is empty (9 stories)

### Apex Legends (top-30 #18): 1 findings

Tabs: Discover, Legend Meta, Weapon Meta, Map Rotations, Ranked, Patch Notes, Optimize, Watch, Community, Toolkit. Card: "We reevaluated our fog density and distances, tuned our color grades and struck a balance for improved visibility while still emphasizing…".

- `R2.meta-coverage` Meta is empty (10 stories)

### Teamfight Tactics (top-30 #19): 0 findings

Tabs: Discover, Meta Comps, Augments & Items, Economy, Patch Notes, Ranked, Watch, Community, Toolkit. Card: "▲ Final Strike Damage · ▼ 3-Star Level Mana Reduction, Synthwave Shield Duration, Damage Reduction, 3rd Strike Damage, Damage Mitigated Requirement and 2 more".


### EA SPORTS FC 27 (top-30 #20): 2 findings

Tabs: Discover, Meta, Watch, Events, Toolkit. Card: "EA SPORTS FC 27 version 1.3.1: 2 fixes." / "EA SPORTS FC™ 27 Season 3: Premier League Barclaysmen" / "EA SPORTS FC™ 27 | Title Update v1.3.0 Pitch Notes".

- `R2.meta-coverage` Meta is empty (14 stories)
- `R6.card-copies-tab` "EA SPORTS FC™ 27 Season 3: Premier League Barclaysmen" ≈ "EA SPORTS FC™ 27 Season 3: Premier League"

### Rust (top-30 #21): 0 findings

Tabs: Discover, Wipes, Updates, Base Designs, Raiding, Farming, Watch, Community, Toolkit. Card: (hidden).


### Tom Clancy's Rainbow Six Siege (top-30 #22): 2 findings

Tabs: Discover, Operator Meta, Maps & Setups, Strategies, Ranked, Patch Notes, Esports, Watch, Community, Toolkit. Card: "▲ Expansion and Slowdown · ▼ Y11S3.2 Balancing Patch and Precision mode charges" / "▲ melee hits 9 → 10 (+11%), battery life and M1014".

- `R2.meta-coverage` Meta is empty (8 stories)
- `R6.card-copies-tab` "▲ melee hits 9 → 10 (+11%), battery life and M1014" ≈ "▲ melee hits 9 → 10 (+11%), battery life and M1014"

### Hearthstone (top-30 #23): 8 findings

Tabs: Discover, Meta Decks, Deck Guides, Counters, Card Changes, Ranked & Battlegrounds, Watch, Community, Toolkit. Card: "Patch 37.2.2 is live: 2 buffs, 4 nerfs, 1 fix.".

- `R2.meta-coverage` Meta is empty (8 stories)
- `R3.heading-as-change` Card Changes: "Dev Comment: Due to a bug, Frontline Ironborn remained"
- `R3.heading-as-change` Card Changes: "Removed: Dev Comment: We're also removing a number of cards"
- `R3.heading-as-change` Card Changes: "Dev Comment, Removed: Dev Comment, Fogsail Freebooter"
- `R3.heading-as-change` Card Changes: "(Removed, Hench-Clan Thug (Removed, Minion Updates: Old"
- `R3.heading-as-change` Card Changes: "Battlegrounds Updates: Dev Comment: We hope you've been"
- `R3.heading-as-change` Card Changes: "Minion Updates: Old: Mission: End your turn with this at 7"
- `R3.heading-as-change` Card Changes: "Minion Updates: New: Mission: End your turn with this at 6"

### Delta Force (top-30 #24): 2 findings

Tabs: Discover, Meta & Loadouts, Maps & Extraction, Ranked, Events & Season, Patch Notes, Optimize, Watch, Community, Toolkit. Card: "▲ The vehicle's Secondary Weapon (Stun Grenade) damage 10 → 18 (+80%) · ▼ Deep Space Chrome Barrel 34 → 33 (−2.9%)".

- `R2.meta-coverage` Meta is empty (9 stories)
- `R4.latest-patch` latest is "November 12 Update | Balance Adjustments and Bug Fixes" (Nov 12) but "Cozy Winter Is Coming & Mid-Season Balance Adjustments" (Dec 10) is newer

### Warframe (top-30 #25): 1 findings

Tabs: Discover, Builds, Farming, Prime Rotations & Events, Trading, Patch Notes, Watch, Community, Toolkit. Card: "Warframe: Tau - Free Update Available Now".

- `R6.card-copies-tab` "Warframe: Tau - Free Update Available Now" ≈ "Warframe: Tau - Free Update Available Now"

### Slay the Spire 2 (top-30 #26): 1 findings

Tabs: Discover, Deck Strategies, Character Guides, Ascension & Unlocks, Patch Notes, Watch, Community, Toolkit. Card: "▲ Necrobinder: Cost 1 → 0 (−100%), Necrobinder: Buffed Blight Strike card 8 → 9 (+12%), Necrobinder 8 → 12 (+50%) and 3 more · ▼ Necrobinder 8 → 4 (−50%), Necrobinder: Cost 1 → 2 (+100%), Fool 14 → 10 (−29%)" / "▲ Fool 2 → 3 (+50%), Fool 13 → 14 (+7.7%), Fool: Buffed Explosive Arrows card 6 → 8 (+33%) · ▼ Fool, Fool 20 → 16 (−20%)" / "▲ Thermae Nonupeipe: Gold cost 50 → 25 (−50%), Enemies: Buffed Tunneler 23 → 24 (+4.3%), Silent 2 → 3 (+50%) · ▼ Colorless Cards: Nerfed Salvo card 12 → 10 (−17%), Silent: Nerfed Phantom Blades card 9 → 8 (−11%)".

- `R2.meta-coverage` Meta is empty (6 stories)

### ARC Raiders (top-30 #28): 3 findings

Tabs: Discover, Gear & Weapons, Loot & Farming, Maps & Conditions, Quests & Progression, Patch Notes, Watch, Community, Toolkit. Card: "Store Update 2.10.0: 3 fixes." / "Improved loot rewards for the Stacking Yard puzzle and increased loot value in Riven Tides’ harbor and hotel areas" / "We have removed the Beachcombing Minor Map Condition from Riven Tides, and expanded the mechanic to all maps".

- `R2.meta-coverage` Meta is empty (15 stories)
- `R3.card-unit-number` "Improved loot rewards for the Stacking Yard puzzle and increased loot value in Riven Tide…"
- `R3.card-unit-number` "We have removed the Beachcombing Minor Map Condition from Riven Tides, and expanded the m…"

### Genshin Impact (top-30 #29): 1 findings

Tabs: Discover, Character Builds, Tier List & Teams, Events & Banners, Progression, Version Updates, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (8 stories)

### StarCraft II: 0 findings

Tabs: Discover, Build Orders, Ladder, Esports, Balance Updates, Watch, Community, Toolkit. Card: (hidden).


### WoW Classic: 1 findings

Tabs: Discover, Builds & Talents, Raids & Dungeons, Gold Farming, Events & Resets, Addons, Patch Notes, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (2 stories)

### Fall Guys: 0 findings

Tabs: Discover, Events & Shows, Rounds & Tips, Updates, Watch, Community, Toolkit. Card: (hidden).


### Honkai: Star Rail: 1 findings

Tabs: Discover, Character Builds, Tier List & Teams, Events & Banners, Endgame Resets, Version Updates, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (4 stories)

### Terraria: 1 findings

Tabs: Discover, Progression & Bosses, Equipment, Building, Mods, Updates, Watch, Community, Toolkit. Card: "Terraria 1.4.5.7 - Out Now for PC! (Console/Mobile Soon)".

- `R6.card-copies-tab` "Terraria 1.4.5.7 - Out Now for PC! (Console/Mobile Soon)" ≈ "Terraria 1.4.5.7 - Out Now for PC! (Console/Mobile Soon)"

### Destiny 2: 0 findings

Tabs: Discover, Builds, Weapons, Weekly Reset, Raids & Dungeons, Farming, Watch, Community, Toolkit. Card: (hidden).


### Baldur's Gate 3: 1 findings

Tabs: Discover, Builds, Party Compositions, Quests & Secrets, Mods, Patch Notes, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (8 stories)

### Cyberpunk 2077: 2 findings

Tabs: Discover, Character Builds, Mods, Secrets, Equipment, Optimize, Watch, Community, Toolkit. Card: "Patch 2.51 is live: 1 buff, 2 fixes.".

- `R2.meta-coverage` Meta is empty (7 stories)
- `R4.latest-patch` latest is "Patch 2.51 hits Cyberpunk 2077!" (Dec 8) but "Cyberpunk 2077 patch 2.51 writes 18 modders into the game's credits" (Dec 12) is newer

### Halo Infinite: 1 findings

Tabs: Discover, Meta, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (8 stories)

### ELDEN RING: 3 findings

Tabs: Discover, Builds, Bosses, Secrets & Progression, Mods, Patch Notes, Watch, Community, Toolkit. Card: "Tarnished Pack DLC is available now" / "Reduced the stamina consumption of weapon-throwing attacks".

- `R2.meta-coverage` Meta is empty (8 stories)
- `R6.card-copies-tab` "Tarnished Pack DLC is available now" ≈ "Tarnished Pack DLC is available now"
- `R6.card-copies-tab` "Reduced the stamina consumption of weapon-throwing attacks" ≈ "Reduced the stamina consumption of weapon-throwing attacks"

### Warhammer 40,000: Darktide: 2 findings

Tabs: Discover, Builds, Events & Missions, Progression, Patch Notes, Watch, Community, Toolkit. Card: "Hotfix 1.14.2 patch notes: 5 fixes." / "Fire, Faith and Fury: The Sisters Novitiate Are Out Now".

- `R2.meta-coverage` Meta is empty (9 stories)
- `R6.card-copies-tab` "Fire, Faith and Fury: The Sisters Novitiate Are Out Now" ≈ "Fire, Faith and Fury: The Sisters Novitiate Are Out Now"

### Street Fighter 6: 2 findings

Tabs: Discover, Character Meta, Matchups, Combos & Frame Data, Balance Updates, Esports, Watch, Community, Toolkit. Card: "The third Year 4 character, Tifa, arrives on January 26, 2027!".

- `R2.meta-coverage` Meta is empty (7 stories)
- `R6.card-copies-tab` "The third Year 4 character, Tifa, arrives on January 26, 2027!" ≈ "The third Year 4 character, Tifa, arrives on January 26,"

### Resident Evil 4: 0 findings

Tabs: Discover, Walkthrough & Secrets, Weapons, Mods, Watch, Community, Toolkit. Card: (hidden).


### THE FINALS: 1 findings

Tabs: Discover, Meta & Loadouts, Ranked, Season & Events, Patch Notes, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (5 stories)

### DayZ: 0 findings

Tabs: Discover, Survival Guides, Maps & Loot, Crafting, Updates, Mods & Servers, Watch, Community, Toolkit. Card: (hidden).


### Monster Hunter Wilds: 2 findings

Tabs: Discover, Weapon Builds, Armor Sets, Monsters, Farming, Events, Watch, Community, Toolkit. Card: "Update Summary (Ver.1.042.00.03)".

- `R2.meta-coverage` Meta is empty (5 stories)
- `R6.card-copies-tab` "Update Summary (Ver.1.042.00.03)" ≈ "Update Summary (Ver.1.042.00.03)"

### Path of Exile: 0 findings

Tabs: Discover, Builds, Economy, Farming, Leagues, Endgame, Crafting, Watch, Community, Toolkit. Card: (hidden).


### ARK: Survival Ascended: 1 findings

Tabs: Discover, Taming & Breeding, Base Building, Farming, Bosses, Mods, Updates, Watch, Community, Toolkit. Card: "ARK: Dragontopia and ARK Galaxy Wars available now!".

- `R6.card-copies-tab` "ARK: Dragontopia and ARK Galaxy Wars available now!" ≈ "ARK: Dragontopia and ARK Galaxy Wars available now!"

### Rocket League: 1 findings

Tabs: Discover, Mechanics, Ranked, Updates, Events & Rewards, Settings, Watch, Community, Toolkit. Card: "Rocket League S24 Patch Notes v2.76".

- `R6.card-copies-tab` "Rocket League S24 Patch Notes v2.76" ≈ "Rocket League S24 Patch Notes v2.76"

### Cities: Skylines: 0 findings

Tabs: Discover, Mods & Assets, City Designs, Building Guides, Optimize, Watch, Community, Toolkit. Card: "Estates & Escapes is out now!".


### The Elder Scrolls IV: Oblivion Remastered: 1 findings

Tabs: Discover, Meta, Watch, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (5 stories)

### Fallout 4: 1 findings

Tabs: Discover, Mods, Builds, Settlements, Discoveries & Guides, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (5 stories)

### FINAL FANTASY XIV Online: 0 findings

Tabs: Discover, Job Guides, Raids, Crafting & Gathering, Events, Patch Notes, Watch, Community, Toolkit. Card: "Patch 7.58 Notes".


### Escape from Tarkov: 1 findings

Tabs: Discover, Gear & Ammo, Quests, Economy, Maps, Wipes & Events, Patch Notes, Watch, Community, Toolkit. Card: "Balance changes: Significantly increased the leveling speed of all skills in Seasonal mode;".

- `R2.meta-coverage` Meta is empty (5 stories)

### Stardew Valley: 0 findings

Tabs: Discover, Farming & Crops, Money Making, Mods, Guides & Secrets, Updates, Watch, Community, Toolkit. Card: (hidden).


### Team Fortress 2: 2 findings

Tabs: Discover, Loadouts, Events, Community Maps & Mods, Trading, Updates, Watch, Community, Toolkit. Card: "Added +1 minute to the round timer".

- `R2.meta-coverage` Meta is empty (15 stories)
- `R6.card-copies-tab` "Added +1 minute to the round timer" ≈ "Added +1 minute to the round timer"

### The Elder Scrolls V: Skyrim Special Edition: 1 findings

Tabs: Discover, Mods, Character Builds, Quests & Secrets, Optimize, Watch, Community, Toolkit. Card: (hidden).

- `R2.meta-coverage` Meta is empty (4 stories)

### Left 4 Dead 2: 1 findings

Tabs: Discover, Mods & Maps, Strategies, Updates, Watch, Community, Toolkit. Card: "Left 4 Dead 2 - Update".

- `R6.card-copies-tab` "Left 4 Dead 2 - Update" ≈ "Left 4 Dead 2 - Update"

### HELLDIVERS 2: 2 findings

Tabs: Discover, Loadouts, Major Orders, Weapon Changes, Enemy Guides, Watch, Community, Toolkit. Card: "Helldivers 2 Releases Helldrivers: an all-new Essential Warbond".

- `R2.meta-coverage` Meta is empty (6 stories)
- `R6.card-copies-tab` "Helldivers 2 Releases Helldrivers: an all-new Essential Warbond" ≈ "Helldivers 2 Releases Helldrivers: an all-new Essential"

### Monster Hunter: World: 0 findings

Tabs: Discover, Weapon Builds, Armor Sets, Monsters, Farming, Mods, Watch, Community, Toolkit. Card: (hidden).


### Slay the Spire: 0 findings

Tabs: Discover, Deck Strategies, Characters & Relics, Mods, Watch, Community, Toolkit. Card: (hidden).


### Halo: The Master Chief Collection: 0 findings

Tabs: Discover, Meta, Watch, Toolkit. Card: (hidden).


