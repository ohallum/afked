# Game intelligence profiles

One profile per supported game (and per WoW edition), in `internal/catalog/profiles.json` (ADR-0021). This file is the readable registry: generated from the JSON, which is the source of truth.

**Method.** Each profile was written game by game from expert knowledge of the game, its community vocabulary and the sites its players actually use, with recent facts checked on the web where they had changed (for example WoW: Forever's tier-1 raids). The player communities were not surveyed. Source links are checked weekly in CI (`cmd/resourcecheck`); a link that fails twice is hidden. Whether each category actually fills with real content is **measured** weekly in `docs/DISCOVER-COVERAGE.md`, not claimed here.

Profiles: 156 (153 games + 3 editions).

## Counter-Strike 2 (`steam-730`)

Tactical 5v5 where utility, aim and economy decide rounds; players grind Premier rating and Faceit, and follow the pro scene and skin market.

- **Primary:** Smokes & Lineups · Game Updates · Map Strategy · Skins & Cases · Pro Scene
- **Secondary:** Settings & Configs
- **Optional filters:** map
- **Community terms:** Premier, Faceit, utility, eco, force buy, retake, AWP, Major, map pool
- **Notification-worthy:** updates
- **Trusted sources:** [Counter-Strike.net updates](https://www.counter-strike.net/news/updates) (official, link); [CSNADES.gg](https://csnades.gg) (specialist, link); [HLTV](https://www.hltv.org) (specialist, feed); [Liquipedia CS](https://liquipedia.net/counterstrike/Main_Page) (wiki, link); [Steam Market (CS2)](https://steamcommunity.com/market/search?appid=730) (official, link)
- **Visual assets:** Map radar images and skin images need Valve's permission for commercial use (Valve's content guidelines allow fan use only).

## Dota 2 (`steam-570`)

Deep 5v5 MOBA where hero picks, item timings and patch changes swing games; players chase MMR and follow patches like 7.xx letter updates.

- **Primary:** Patch Changes · Best Heroes · Item Builds · Counters & Matchups · Pro Scene
- **Secondary:** Events & Rewards
- **Optional filters:** role, rank bracket
- **Community terms:** MMR, carry, pos 1, pos 5, facet, aghanim's, neutral items, Roshan
- **Notification-worthy:** patch
- **Trusted sources:** [Dota 2 patches](https://www.dota2.com/patches) (official, link); [OpenDota](https://www.opendota.com) (stats, feed); [Dotabuff](https://www.dotabuff.com) (stats, link); [Liquipedia Dota 2](https://liquipedia.net/dota2/Main_Page) (wiki, link)
- **Visual assets:** Hero portraits: rights review pending (Valve content guidelines).
- **Limits:** Hero win rates come from OpenDota (permitted). Item builds per hero come only from published guides; Dotabuff is link-out.

## PUBG: BATTLEGROUNDS (`steam-578080`)

Battle royale where loot, circles and gunfights decide; players want the strongest guns and attachments, map knowledge and patch changes.

- **Primary:** Patch Notes · Best Weapons · Maps & Drops · Ranked & Tips
- **Secondary:** Events & Rewards · Esports
- **Community terms:** circle, blue zone, vehicle, ranked, recoil, third party
- **Notification-worthy:** updates
- **Trusted sources:** [PUBG news](https://pubg.com/en/news) (official, link); [PUBG Map](https://pubgmap.io) (specialist, link); [PUBG wiki](https://pubg.fandom.com/wiki/PUBG_Wiki) (wiki, link)

## Apex Legends (`steam-1172470`)

Squad-based hero battle royale: legend picks, weapon pairings and ranked rotations change every season and split.

- **Primary:** Patch Notes · Best Legends · Weapon Combos · Ranked & Comps · Map Rotation
- **Secondary:** Events & Collections
- **Optional filters:** role
- **Community terms:** legend, third party, rotations, ring, RP, heirloom, split
- **Notification-worthy:** updates
- **Trusted sources:** [EA Apex news](https://www.ea.com/games/apex-legends/apex-legends/news) (official, feed); [Apex Legends Status](https://apexlegendsstatus.com) (stats, link); [Apex Legends wiki](https://apexlegends.fandom.com/wiki/Apex_Legends_Wiki) (wiki, link)
- **Visual assets:** Legend portraits: EA's permission needed.

## Rust (`steam-252490`)

Rust: wipe-day progression, base designs, scrap farming, raid costs and the monthly force wipe update.

- **Primary:** Base Designs · Wipe Progression · Scrap & Farming · Raiding & Costs · Monthly Update
- **Secondary:** PvP & Weapons
- **Community terms:** wipe, force wipe, honeycomb, bunker, scrap, sulfur, raid cost, monuments, TC, BPs, devblog
- **Notification-worthy:** update
- **Trusted sources:** [Rust news](https://rust.facepunch.com/news) (official, feed); [Rustlabs](https://rustlabs.com) (database, link); [Rust wiki](https://rust.fandom.com/wiki/Rust_Wiki) (wiki, link); [Rust Calculator (raid costs)](https://rustcalculator.net) (specialist, link)
- **Visual assets:** Base diagrams would come from creators (permission needed); item icons need Facepunch permission.
- **Limits:** Raid costs and loot tables are link-out (Rustlabs).

## Baldur's Gate 3 (`steam-1086940`)

Baldur's Gate 3: class builds and multiclass splits, party compositions, item combos, honour mode tips and mods.

- **Primary:** Class Builds · Party Compositions · Items & Combos · Mods · Patches & Updates
- **Secondary:** Walkthrough & Guides · Secrets & Discoveries
- **Optional filters:** class
- **Community terms:** multiclass, Honour Mode, Tactician, Script Extender, act 1
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** patches
- **Trusted sources:** [bg3.wiki](https://bg3.wiki) (wiki, link); [Nexus Mods (BG3)](https://www.nexusmods.com/baldursgate3) (community, link); [Larian news](https://larian.com/news) (official, link)

## ELDEN RING (`steam-1245620`)

ELDEN RING: builds by stat and weapon, best weapons/talismans, boss guides, hidden discoveries and DLC.

- **Primary:** Best Builds · Weapons & Locations · Boss Guides · Secrets & Discoveries · Patches & DLC
- **Secondary:** Walkthrough & Guides
- **Optional filters:** build
- **Community terms:** build, RL, bleed, talisman, Ash of War, runes, Erdtree
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** patch
- **Trusted sources:** [Fextralife Elden Ring wiki](https://eldenring.wiki.fextralife.com) (wiki, link); [Elden Ring news (Bandai Namco)](https://en.bandainamcoent.eu/elden-ring/elden-ring) (official, link)

## Grand Theft Auto V (`steam-271590`)

GTA Online: weekly bonuses (2x/3x money), best money-making methods, vehicle discounts and new DLC drops.

- **Primary:** Weekly Bonuses · Best Money Making · Vehicle Discounts & Podium · DLC & Updates · Events & Freebies
- **Secondary:** Cars & Weaponized Vehicles
- **Modes (not mixed):** GTA Online, Story Mode
- **Community terms:** weekly update, 2x, 3x, GTA$, RP, Cayo, drip-feed, Gun Van, Podium, Prize Ride
- **Notification-worthy:** weekly, updates
- **Trusted sources:** [Rockstar Newswire](https://www.rockstargames.com/newswire) (official, feed); [GTA wiki](https://gta.fandom.com/wiki/Main_Page) (wiki, link); [GTABase](https://www.gtabase.com) (specialist, link)
- **Limits:** Weekly bonuses come from Rockstar's official Newswire (feed). Money-per-hour estimates show only when an article states them.

## Call of Duty (`steam-1938090`)

Call of Duty HQ: Warzone, Multiplayer and Zombies players want the loadout to equip next, what changed in the meta and patch, and Double XP windows.

- **Primary:** Best Loadouts · Meta Changes · Patch Notes · Double XP & Rewards · Zombies Guides
- **Secondary:** Maps & Strategy · Ranked Play
- **Modes (not mixed):** Warzone, Multiplayer, Zombies
- **Optional filters:** mode
- **Community terms:** meta, loadout, attachments, TTK, camo, Ranked Play, Warzone, Zombies, Double XP, Prestige
- **Notification-worthy:** patch, xp
- **Trusted sources:** [Call of Duty patch notes](https://www.callofduty.com/patchnotes) (official, feed); [WZStats.gg](https://wzstats.gg) (stats, link); [Sym.gg (TTK data)](https://www.sym.gg) (stats, link); [Call of Duty blog](https://www.callofduty.com/blog) (official, link)
- **Visual assets:** Weapon images: Activision permission needed; until then cards show the weapon name and class.
- **Limits:** Statistical loadout rankings (WZStats) are link-out; in-app loadouts come from permitted articles that publish complete attachment lists.

## Warframe (`steam-230410`)

Warframe: frame and weapon builds, resource farming, mission rotations and reward cycles (Baro, Nightwave, Arbitrations).

- **Primary:** Frame & Weapon Builds · Resource & Frame Farming · Rotations & Rewards · Updates & Hotfixes · Progression & Quests
- **Secondary:** Events & Primes
- **Community terms:** frame, mods, arcanes, relics, Steel Path, Baro, Nightwave, MR, Helminth
- **Notification-worthy:** patch, rotations
- **Trusted sources:** [Warframe news](https://www.warframe.com/news) (official, feed); [Warframe wiki](https://wiki.warframe.com) (wiki, link); [Overframe](https://overframe.gg) (specialist, link); [Warframe.market](https://warframe.market) (stats, link)
- **Limits:** World state (Baro, sortie) needs Warframe's public world-state feed; not yet a registered source.

## Palworld (`steam-1623730`)

Palworld: best Pals and breeding combos, base production, resource farming and major updates.

- **Primary:** Best Pals · Breeding Combos · Base & Production · Resource Farming · Updates
- **Secondary:** Bosses & Raids
- **Community terms:** Pal, breeding, passives, base, work suitability, condenser, Feybreak
- **Notification-worthy:** updates
- **Trusted sources:** [Palworld news (Steam)](https://store.steampowered.com/news/app/1623730) (official, feed); [Paldb](https://paldb.cc) (database, link); [Palworld wiki](https://palworld.wiki.gg) (wiki, link)

## HELLDIVERS 2 (`steam-553850`)

HELLDIVERS 2: loadouts and stratagems per enemy faction, the current Major Order, warbonds and balance patches.

- **Primary:** Loadouts by Faction · Major Orders & War · Patches & Balance · Warbonds & Rewards · Difficulty & Tips
- **Modes (not mixed):** Terminids, Automatons, Illuminate
- **Optional filters:** faction, difficulty
- **Community terms:** stratagem, Major Order, Super Earth, bugs, bots, squids, warbond, Super Helldive, democracy
- **Notification-worthy:** orders, patch
- **Trusted sources:** [HELLDIVERS 2 news (Steam)](https://store.steampowered.com/news/app/553850) (official, feed); [Helldivers Companion](https://helldiverscompanion.com) (stats, link); [Helldivers wiki](https://helldivers.wiki.gg) (wiki, link)
- **Limits:** Live Major Orders come from Arrowhead's game API via community trackers; AFKed links out until a source is approved.

## Dead by Daylight (`steam-381210`)

Dead by Daylight: killer and survivor builds (perks), tier lists, chapters and PTB changes, events and shrine.

- **Primary:** Perk Builds · Killer & Survivor Tiers · Patches & PTB · New Chapters · Events & Shrine
- **Secondary:** Tips & Maps
- **Modes (not mixed):** Killer, Survivor
- **Optional filters:** side
- **Community terms:** perks, shrine, BP, PTB, chase, gen, hook, tunneling, camping
- **Notification-worthy:** patch, events
- **Trusted sources:** [Dead by Daylight news](https://deadbydaylight.com/news/) (official, feed); [Nightlight (stats)](https://nightlight.gg) (stats, link); [Otzdarva builds](https://otzdarva.com) (creator, link); [Dead by Daylight wiki](https://deadbydaylight.fandom.com/wiki/Dead_by_Daylight_Wiki) (wiki, link)

## Destiny 2 (`steam-1085660`)

Destiny 2: buildcrafting with exotics and mods, god-roll weapons, weekly reset rotations, raids and dungeons.

- **Primary:** Best Builds · God Rolls & Weapons · Weekly Reset · Raids & Dungeons · Patch Notes & Sandbox
- **Secondary:** Seasons & Episodes · Story & Lore
- **Optional filters:** class, subclass, activity
- **Community terms:** god roll, exotic, Xûr, Xur, Trials, GM, TWAB, pinnacle, prismatic, dungeon, raid
- **Behaviour:** spoiler protection on
- **Notification-worthy:** patch, reset
- **Trusted sources:** [Bungie news](https://www.bungie.net/7/en/News) (official, feed); [light.gg](https://www.light.gg) (database, link); [D2 Foundry](https://d2foundry.gg) (database, link); [Mobalytics Destiny 2](https://mobalytics.gg/destiny-2) (specialist, link)
- **Limits:** Weapon perk data is in Bungie's API (key needed; founder decision).

## Marvel Rivals (`steam-2767030`)

Marvel hero shooter: team-ups, hero bans and counters rule ranked; seasons add heroes and big balance swings.

- **Primary:** Best Heroes · Team Comps & Counters · Balance Changes · Seasons & Events · Ranked Tips
- **Secondary:** Esports
- **Optional filters:** role, rank
- **Community terms:** Vanguard, Duelist, Strategist, team-up, dive, bans, Celestial
- **Notification-worthy:** patch
- **Trusted sources:** [Marvel Rivals news](https://www.marvelrivals.com/news/) (official, feed); [RivalsMeta](https://rivalsmeta.com) (stats, link); [Marvel Rivals wiki](https://marvelrivals.fandom.com/wiki/Marvel_Rivals_Wiki) (wiki, link)
- **Visual assets:** Hero portraits: Marvel/NetEase permission needed.

## eFootball (`steam-1665460`)

eFootball: best players and Epic/Big Time cards, formations and tactics, events and campaign rewards.

- **Primary:** Best Players & Cards · Campaigns & Rewards · Formations & Tactics · Patches & Title Updates · Skills & Tips
- **Community terms:** Epic, Big Time, campaign, formation
- **Notification-worthy:** patch, sbc
- **Trusted sources:** [eFootball news](https://www.konami.com/efootball/en/) (official, link); [efHUB](https://efhub.com) (database, link)

## Tom Clancy's Rainbow Six Siege (`steam-359550`)

Tactical 5v5 with destructible maps: operator picks, map setups and counters decide rounds; seasons bring new operators and balance passes.

- **Primary:** Best Operators · Map Setups & Strats · Balance & Patches · Loadouts & Attachments · Esports
- **Secondary:** Events & Seasons
- **Optional filters:** side, map
- **Community terms:** ops, site, utility, hard breach, roam, anchor, designer's notes
- **Notification-worthy:** patch
- **Trusted sources:** [Rainbow Six news](https://www.ubisoft.com/en-us/game/rainbow-six/siege/news-updates) (official, feed); [R6 Tracker](https://r6.tracker.network) (stats, link); [Siege.GG](https://siege.gg) (specialist, link)
- **Visual assets:** Operator icons: Ubisoft permission needed.

## Monster Hunter Wilds (`steam-2246340`)

Monster Hunter Wilds: weapon builds, armor sets and decorations, monster weaknesses, farming materials and title updates.

- **Primary:** Weapon Builds & Sets · Monster Guides & Weaknesses · Material Farming · Title Updates & Events · Event Quests
- **Secondary:** Beginner Tips
- **Optional filters:** weapon
- **Community terms:** meta set, decos, tempered, AT, TU, event quest, hunt
- **Notification-worthy:** updates, events
- **Trusted sources:** [Monster Hunter news](https://www.monsterhunter.com/) (official, link); [Game8 Monster Hunter](https://game8.co/games/Monster-Hunter-Wilds) (specialist, link); [Kiranico](https://mhwilds.kiranico.com) (database, link); [Monster Hunter wiki](https://monsterhunter.fandom.com/wiki/Monster_Hunter_Wiki) (wiki, link)

## Monster Hunter: World (`steam-582010`)

Monster Hunter: World: weapon builds, armor sets and decorations, monster weaknesses, farming materials and title updates.

- **Primary:** Weapon Builds & Sets · Monster Guides & Weaknesses · Material Farming · Title Updates & Events · Event Quests
- **Secondary:** Beginner Tips
- **Optional filters:** weapon
- **Community terms:** meta set, decos, tempered, AT, TU, event quest, hunt
- **Notification-worthy:** updates, events
- **Trusted sources:** [Monster Hunter news](https://www.monsterhunter.com/) (official, link); [Game8 Monster Hunter](https://game8.co/games/Monster-Hunter-World) (specialist, link); [Kiranico](https://mhworld.kiranico.com) (database, link); [Monster Hunter wiki](https://monsterhunter.fandom.com/wiki/Monster_Hunter_Wiki) (wiki, link)

## VALORANT (`riot-valorant`)

Tactical hero shooter: agent picks, map-specific lineups and team comps decide ranked games; acts and patches shift the meta.

- **Primary:** Best Agents · Lineups by Map · Team Comps · Patch Notes · VCT
- **Secondary:** Events & Store
- **Modes (not mixed):** Competitive, Premier, Deathmatch
- **Optional filters:** agent, map, rank
- **Community terms:** agent, util, op, eco, act rank, Radiant, VCT, Premier
- **Notification-worthy:** patch
- **Trusted sources:** [VALORANT news](https://playvalorant.com/en-us/news/) (official, feed); [Lineups Valorant](https://lineupsvalorant.com) (specialist, link); [tracker.gg VALORANT](https://tracker.gg/valorant) (stats, link); [VLR.gg](https://www.vlr.gg) (specialist, link)
- **Visual assets:** Agent icons: Riot's Legal Jibber Jabber allows use in fan projects; confirm for a sponsored app.
- **Limits:** Agent win rates need a stats source; tracker.gg is link-out (no permitted API without approval).

## League of Legends (`riot-lol`)

5v5 MOBA: champion picks by role, builds, runes and counters change every two-week patch; ranked climbing is the loop.

- **Primary:** Patch Changes · Best Champions · Builds & Runes · Counters · LoL Esports
- **Secondary:** Events & Skins
- **Optional filters:** role, rank
- **Community terms:** patch, champ, role, runes, keystone, jungle pathing, climb, LP
- **Notification-worthy:** patch
- **Trusted sources:** [League patch notes](https://www.leagueoflegends.com/en-us/news/game-updates/) (official, feed); [U.GG](https://u.gg) (stats, link); [LoLalytics](https://lolalytics.com) (stats, link); [Mobalytics](https://mobalytics.gg/lol) (specialist, link); [LoL Esports](https://lolesports.com) (official, link)
- **Visual assets:** Champion square icons: permitted via Riot Data Dragon (already used next to patch changes).
- **Limits:** Per-role win rates and full builds need a stats source; U.GG/LoLalytics are link-out. Patch changes are populated with champion icons.

## Fortnite (`epic-fortnite`)

Battle royale with building and zero build; every season changes the map, weapons and items, with quests and XP to grind.

- **Primary:** Updates & Patches · Best Weapons & Items · Landing Spots · Quests & XP · Events & Item Shop
- **Secondary:** Competitive
- **Modes (not mixed):** Battle Royale, Zero Build, Reload, LEGO, Festival
- **Community terms:** drop, loot pool, vaulted, mythic, zero build, XP, Item Shop, FNCS
- **Notification-worthy:** updates
- **Trusted sources:** [Fortnite news](https://www.fortnite.com/news) (official, feed); [Fortnite.GG](https://fortnite.gg) (specialist, link); [Fortnite wiki](https://fortnite.fandom.com/wiki/Fortnite_Wiki) (wiki, link)
- **Visual assets:** Item and weapon icons: Epic's fan content policy (non-commercial) — needs permission for a sponsored app.

## Minecraft (`mojang-minecraft`)

Minecraft: farms and redstone, mods and modpacks, seeds, creative builds and snapshot/update news.

- **Primary:** Farms & Redstone · Mods & Modpacks · Build Ideas · Updates & Snapshots · Seeds & Discoveries
- **Secondary:** Minecon & Events · Servers & Minigames
- **Modes (not mixed):** Java, Bedrock
- **Optional filters:** edition, version
- **Community terms:** redstone, farm, snapshot, game drop, modpack, seed, SMP, Java, Bedrock
- **Notification-worthy:** updates
- **Trusted sources:** [Minecraft news](https://www.minecraft.net/en-us/articles) (official, feed); [Minecraft wiki](https://minecraft.wiki) (wiki, link); [Modrinth](https://modrinth.com) (community, link); [CurseForge (Minecraft)](https://www.curseforge.com/minecraft) (community, link)

## Diablo IV (`bnet-diablo4`)

Diablo IV: seasonal builds, endgame farming (Pit, Helltides, bosses), gear and uniques, and patch notes each season.

- **Primary:** Best Builds · Farming & Endgame · Patch Notes & Seasons · Bosses & Mythics · Events & Rewards
- **Secondary:** Leveling
- **Optional filters:** class
- **Community terms:** Pit, Helltide, Paragon, tempering, masterworking, Mythic uniques, season, Campfire Chat
- **Notification-worthy:** patch, events
- **Trusted sources:** [Diablo IV news](https://news.blizzard.com/en-us/diablo4) (official, feed); [Maxroll Diablo 4](https://maxroll.gg/d4) (specialist, link); [Mobalytics Diablo 4](https://mobalytics.gg/diablo-4) (specialist, link); [d4builds.gg](https://d4builds.gg) (specialist, link)
- **Visual assets:** Item and skill icons: Blizzard permission needed.

## Path of Exile 2 (`ggg-poe2`)

Path of Exile 2: league starters by budget, currency farming strategies, crafting, endgame (atlas/maps, pinnacle bosses) and patch notes each league.

- **Primary:** Builds by Budget · Currency Farming · Patch Notes & League · Crafting · Endgame & Bosses
- **Secondary:** League Events
- **Optional filters:** class, budget
- **Community terms:** league, league starter, SSF, trade, divines, atlas, poe.ninja, uber, juice
- **Notification-worthy:** patch
- **Trusted sources:** [Path of Exile 2 news](https://pathofexile2.com/news) (official, feed); [poe.ninja](https://poe.ninja) (stats, link); [Maxroll](https://maxroll.gg/poe2) (specialist, link); [PoE wiki](https://www.poe2wiki.net) (wiki, link)
- **Limits:** poe.ninja build and economy data is link-out (public API without explicit reuse permission).

## Overwatch 2 (`bnet-overwatch2`)

Hero shooter where role queue, hero picks and counter-swaps decide fights; every patch and season shifts tanks and supports.

- **Primary:** Patch Notes · Best Heroes by Role · Counters & Comps · Seasons & Events · OWCS
- **Secondary:** Ranked Tips
- **Modes (not mixed):** Role Queue, Open Queue, Stadium
- **Optional filters:** role, rank
- **Community terms:** tank, support, dive, brawl, poke, counter-swap, perks, Stadium
- **Notification-worthy:** patch
- **Trusted sources:** [Overwatch patch notes](https://overwatch.blizzard.com/en-us/news/patch-notes/) (official, feed); [Overbuff](https://www.overbuff.com) (stats, link); [Liquipedia Overwatch](https://liquipedia.net/overwatch/Main_Page) (wiki, link)
- **Visual assets:** Hero portraits: Blizzard permission needed.

## World of Warcraft (`bnet-wow`)

Retail WoW (Midnight): class/spec builds, Mythic+ and raids, gearing and patch tuning define the season.

- **Primary:** Class Builds · Patch Notes & Tuning · Raid Guides · Mythic+ & Delves · Gold & Professions
- **Secondary:** Events & Rewards
- **Optional filters:** class, spec, role
- **Community terms:** M+, ilvl, BiS, hero talents, Delves, Great Vault, crests, RWF
- **Notification-worthy:** patch
- **Trusted sources:** [Wowhead](https://www.wowhead.com) (specialist, feed); [Icy Veins](https://www.icy-veins.com/wow/) (specialist, link); [Warcraft Logs](https://www.warcraftlogs.com) (stats, feed); [Raider.IO](https://raider.io) (stats, link)
- **Visual assets:** Class/spec icons: Blizzard permission needed (Wowhead's icon CDN is not a licence).
- **Limits:** Spec builds come from AFKed's weekly Warcraft Logs summary (permitted, Forever/Retail per edition). Guides from Icy Veins and Wowhead are link-out unless their feed publishes them.

## World of Warcraft — classic (`bnet-wow@classic`)

WoW Classic (Era, Hardcore, Anniversary, Season of Discovery, Cataclysm/MoP Classic): builds, leveling, raids, phases and gold.

- **Primary:** Class Builds · Raids & Phases · Leveling & Hardcore · Gold & Farming · Patches & Hotfixes
- **Secondary:** Events
- **Optional filters:** class, version
- **Community terms:** Era, Hardcore, Anniversary, SoD, phase, world buffs, pre-raid BiS
- **Notification-worthy:** patch
- **Trusted sources:** [Wowhead Classic](https://www.wowhead.com/classic) (specialist, feed); [Icy Veins Classic](https://www.icy-veins.com/wow-classic/) (specialist, link); [Warcraft Logs Classic](https://classic.warcraftlogs.com) (stats, link)

## World of Warcraft — forever (`bnet-wow@forever`)

WoW: Forever reimagines the classic-era game with new raids and tuning; players want class builds, farming spots, raid guides and every hotfix.

- **Primary:** Best Builds · Farming Spots · Raid Guides · Patch Notes & Hotfixes
- **Secondary:** Leveling Guides · Gear Progression · Events & Rewards
- **Optional filters:** class, spec, activity
- **Community terms:** Forever, pre-raid BiS, attunement, world buffs, consumables, 40-man, Barrow Deeps, Hyjal Summit, Onyxia's Lair
- **Notification-worthy:** patch, raids
- **Trusted sources:** [Wowhead (WoW: Forever)](https://www.wowhead.com) (specialist, feed); [Icy Veins (WoW Forever)](https://www.icy-veins.com/wow-forever/) (specialist, link); [Warcraft Tavern (Forever)](https://www.warcrafttavern.com/forever/) (specialist, link); [Warcraft Logs](https://www.warcraftlogs.com) (stats, feed)
- **Visual assets:** Class icons: Blizzard permission needed; cards show class names until then.
- **Limits:** Builds: weekly Warcraft Logs summary for Forever (statistical). Farming spots and raid guides come only from articles the permitted feeds publish; there is no structured farming data source, so coordinates/gold per hour show only when an article states them.

## World of Warcraft — retail (`bnet-wow@retail`)

Retail WoW (Midnight): builds, Mythic+, raids, gold and patch tuning.

- **Primary:** Class Builds · Patch Notes & Tuning · Raid Guides · Mythic+ & Delves · Gold & Professions
- **Secondary:** Events & Rewards
- **Optional filters:** class, spec, role
- **Community terms:** M+, ilvl, BiS, hero talents, Delves, Great Vault, crests
- **Notification-worthy:** patch
- **Trusted sources:** [Wowhead](https://www.wowhead.com) (specialist, feed); [Icy Veins](https://www.icy-veins.com/wow/) (specialist, link); [Warcraft Logs](https://www.warcraftlogs.com) (stats, feed); [Raider.IO](https://raider.io) (stats, link)

## Hearthstone (`bnet-hearthstone`)

Hearthstone: best decks with deck codes, crafting costs, matchups and balance patches; Battlegrounds comps too.

- **Primary:** Best Decks & Codes · Balance Patches · Battlegrounds · Expansion & Card Reveals · Events & Rewards
- **Secondary:** Crafting Guide
- **Modes (not mixed):** Standard, Wild, Battlegrounds, Arena
- **Community terms:** deck code, dust, legend, ladder, BGs, mini-set, Wild
- **Notification-worthy:** patch, expansion
- **Trusted sources:** [Hearthstone news](https://hearthstone.blizzard.com/en-us/news) (official, feed); [HSReplay.net](https://hsreplay.net) (stats, link); [Hearthstone Top Decks](https://www.hearthstonetopdecks.com) (specialist, link); [Firestone (BG stats)](https://www.firestoneapp.com) (stats, link)
- **Limits:** Deck win rates are HSReplay data (link-out). Deck codes show when a permitted article publishes them.

## StarCraft II (`bnet-sc2`)

StarCraft II: build orders, matchups by race, ladder maps and balance patches, plus the pro scene.

- **Primary:** Build Orders · Matchups · Balance Patches · Pro Scene
- **Secondary:** Ladder Tips
- **Optional filters:** race
- **Community terms:** build order, macro, ladder, GM, matchup, map pool
- **Notification-worthy:** patch
- **Trusted sources:** [Spawning Tool](https://lotv.spawningtool.com) (database, link); [Liquipedia StarCraft II](https://liquipedia.net/starcraft2/Main_Page) (wiki, link); [StarCraft II news](https://news.blizzard.com/en-us/starcraft2) (official, link)

## World of Warcraft Classic (`bnet-wowclassic`)

WoW Classic: builds, raids and phases, leveling, gold.

- **Primary:** Class Builds · Raids & Phases · Leveling · Gold & Farming · Patches
- **Optional filters:** class
- **Community terms:** Era, Hardcore, Anniversary, phase, world buffs
- **Notification-worthy:** patch
- **Trusted sources:** [Wowhead Classic](https://www.wowhead.com/classic) (specialist, link); [Icy Veins Classic](https://www.icy-veins.com/wow-classic/) (specialist, link)

## Legends of Runeterra (`riot-lor`)

Legends of Runeterra: decks with codes, Path of Champions, patches and expansions.

- **Primary:** Best Decks & Codes · Path of Champions · Patch Notes · Expansions & Cards
- **Secondary:** Events
- **Community terms:** deck code, PoC, archetype, shards
- **Notification-worthy:** patch
- **Trusted sources:** [LoR news](https://playruneterra.com/en-us/news/) (official, link); [Mobalytics LoR](https://mobalytics.gg/lor) (specialist, link); [RuneterraAR](https://runeterra.ar) (stats, link)

## Roblox (`roblox`)

Roblox: the experiences players are into right now, codes, updates of the big experiences, and events.

- **Primary:** Codes & Freebies · Trending Experiences · Experience Updates · Events · Tips & Guides
- **Secondary:** Platform News
- **Community terms:** experience, Robux, codes, UGC, update log, tier list
- **Trusted sources:** [Roblox newsroom](https://corp.roblox.com/newsroom) (official, link); [Roblox Charts (RoMonitor)](https://romonitorstats.com) (stats, link)
- **Limits:** Each Roblox experience is effectively its own game; AFKed can't tell which one you're in without reading game data.

## Genshin Impact (`mihoyo-genshin`)

Genshin Impact: character builds and team comps, banners, material farming routes and version updates.

- **Primary:** Character Builds · Team Comps · Banners & Pulls · Material Farming · Version Updates
- **Secondary:** Events & Primogems
- **Optional filters:** character, element
- **Community terms:** primos, pulls, banner, Abyss, C6, artifacts, resin, Special Program, codes
- **Notification-worthy:** version, banners
- **Trusted sources:** [Genshin Impact news](https://genshin.hoyoverse.com/en/news) (official, feed); [KQM (KeqingMains)](https://keqingmains.com) (specialist, link); [Genshin Impact wiki](https://genshin-impact.fandom.com/wiki/Genshin_Impact_Wiki) (wiki, link); [Genshin interactive map](https://act.hoyolab.com/ys/app/interactive-map/index.html) (official, link)

## Honkai: Star Rail (`mihoyo-hsr`)

Honkai: Star Rail: character builds (relics, light cones), team comps, banners, endgame modes and version updates.

- **Primary:** Character Builds · Teams & Endgame · Banners & Pulls · Version Updates & Codes · Farming & Relics
- **Secondary:** Events & Jades
- **Optional filters:** character, path
- **Community terms:** jades, pulls, MoC, Pure Fiction, relics, light cone, eidolon
- **Notification-worthy:** version, banners
- **Trusted sources:** [Honkai: Star Rail news](https://hsr.hoyoverse.com/en-us/news) (official, feed); [Prydwen](https://www.prydwen.gg/star-rail/) (specialist, link); [Honkai: Star Rail wiki](https://honkai-star-rail.fandom.com/wiki/Honkai:_Star_Rail_Wiki) (wiki, link)

## Red Dead Redemption 2 (`steam-1174180`)

Red Dead Redemption 2 and Red Dead Online: hunting and money, collectibles, secrets, and mods.

- **Primary:** Money & Hunting · Secrets & Easter Eggs · Collectibles & 100% · Mods
- **Secondary:** Walkthrough & Guides · Red Dead Online
- **Community terms:** Arthur, legendary animal, gold bars, RDO, Honor
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Red Dead wiki](https://reddead.fandom.com/wiki/Red_Dead_Wiki) (wiki, link); [Nexus Mods (RDR2)](https://www.nexusmods.com/reddeadredemption2) (community, link); [Rockstar Newswire](https://www.rockstargames.com/newswire) (official, link)

## Cyberpunk 2077 (`steam-1091500`)

Cyberpunk 2077 (2.x + Phantom Liberty): builds (attributes, perks, cyberware), iconic weapons, mods and updates.

- **Primary:** Best Builds · Iconic Weapons & Gear · Mods · Updates · Secrets & Endings
- **Secondary:** Walkthrough & Guides
- **Community terms:** netrunner, Sandevistan, cyberware, iconic, Phantom Liberty, Night City
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Cyberpunk wiki](https://cyberpunk.fandom.com/wiki/Cyberpunk_Wiki) (wiki, link); [Nexus Mods (Cyberpunk)](https://www.nexusmods.com/cyberpunk2077) (community, link); [Cyberpunk news](https://www.cyberpunk.net/en/news) (official, link)

## The Witcher 3: Wild Hunt (`steam-292030`)

The Witcher 3: builds and witcher gear sets, quest guides, mods (next-gen) and secrets.

- **Primary:** Builds & Gear Sets · Walkthrough & Guides · Mods · Secrets & Endings
- **Secondary:** Updates
- **Community terms:** gear set, signs, Gwent, Blood and Wine, death march
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Witcher wiki](https://witcher.fandom.com/wiki/Witcher_Wiki) (wiki, link); [Nexus Mods (Witcher 3)](https://www.nexusmods.com/witcher3) (community, link)

## Rocket League (`steam-252950`)

Car soccer: mechanics, training packs and rank strategies; seasons bring Rocket Pass rewards and tournaments.

- **Primary:** Mechanics & Training Packs · Rank Strategy · Settings & Cars · Seasons & Rewards · RLCS
- **Secondary:** Updates
- **Community terms:** rotations, boost, flip reset, air dribble, GC, SSL, RLCS
- **Notification-worthy:** updates
- **Trusted sources:** [Rocket League news](https://www.rocketleague.com/en/news) (official, feed); [RLTracker](https://rocketleague.tracker.network) (stats, link); [Liquipedia Rocket League](https://liquipedia.net/rocketleague/Main_Page) (wiki, link)

## Battlefield 2042 (`steam-1517290`)

Specialist-based large-scale shooter: loadouts, Portal modes and the remaining seasons.

- **Primary:** Best Loadouts · Updates & Patches · Vehicles & Tips · Maps & Modes
- **Secondary:** Seasons & Events
- **Community terms:** class, squad, conquest, breakthrough, Portal, gadgets
- **Notification-worthy:** updates
- **Trusted sources:** [EA Battlefield news](https://www.ea.com/games/battlefield) (official, link); [Battlefield wiki](https://battlefield.fandom.com/wiki/Battlefield_Wiki) (wiki, link); [Battlefield Tracker](https://battlefieldtracker.com) (stats, link)

## Battlefield 6 (`steam-2807960`)

Large-scale all-out warfare: class loadouts, weapon balance and seasons with new maps.

- **Primary:** Best Loadouts · Updates & Patches · Vehicles & Tips · Maps & Modes · Meta Weapons
- **Secondary:** Seasons & Events
- **Community terms:** class, squad, conquest, breakthrough, Portal, gadgets
- **Notification-worthy:** updates
- **Trusted sources:** [EA Battlefield news](https://www.ea.com/games/battlefield) (official, link); [Battlefield wiki](https://battlefield.fandom.com/wiki/Battlefield_Wiki) (wiki, link); [Battlefield Tracker](https://battlefieldtracker.com) (stats, link)

## The Sims 4 (`steam-1222670`)

The Sims 4: mods and custom content, build inspiration, new packs and kits, and patch fixes.

- **Primary:** Mods & CC · Build Inspiration · New Packs & Kits · Patches & Fixes · Challenges & Gameplay
- **Community terms:** CC, Maxis Match, MCCC, legacy challenge, gallery, kits, expansion pack
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** patch
- **Trusted sources:** [The Sims news](https://www.ea.com/games/the-sims/the-sims-4/news) (official, link); [CurseForge (Sims 4)](https://www.curseforge.com/sims4) (community, link); [Sims wiki](https://sims.fandom.com/wiki/The_Sims_4) (wiki, link)
- **Limits:** After patches, broken-mod lists are community-maintained; AFKed links out.

## Halo Infinite (`steam-1240440`)

Arena shooter: weapon balance, ranked (Arena) and seasonal operations drive play; players chase CSR and pro tech.

- **Primary:** Updates & Patches · Weapons & Sandbox · Ranked Tips · Operations & Events · HCS
- **Secondary:** Forge & Custom Games
- **Community terms:** CSR, Onyx, BR75, Forge, operation, HCS
- **Notification-worthy:** updates
- **Trusted sources:** [Halo Waypoint news](https://www.halowaypoint.com/news) (official, feed); [Halo Data Hive](https://halodatahive.com) (stats, link); [Halopedia](https://www.halopedia.org) (wiki, link)

## NARAKA: BLADEPOINT (`steam-1203220`)

Melee battle royale: hero picks, weapon choices and combo tech; seasons bring new heroes and balance.

- **Primary:** Best Heroes · Weapons & Combos · Patch Notes · Tips & Tech · Season Events
- **Community terms:** parry, focus attack, grapple, soul jade
- **Notification-worthy:** updates
- **Trusted sources:** [NARAKA news](https://www.narakathegame.com/news/) (official, link); [NARAKA wiki](https://naraka-bladepoint.fandom.com/wiki/NARAKA:_BLADEPOINT_Wiki) (wiki, link)

## Lost Ark (`steam-1599340`)

Lost Ark: class builds and engravings, raids (legion/kazeros), honing efficiency and gold income.

- **Primary:** Class Builds & Engravings · Raid Guides · Honing & Progression · Gold Income · Updates
- **Secondary:** Events
- **Optional filters:** class
- **Community terms:** engravings, honing, roster, legion raid, gates, ark passive
- **Notification-worthy:** patch
- **Trusted sources:** [Lost Ark news](https://www.playlostark.com/en-us/news) (official, link); [Maxroll Lost Ark](https://maxroll.gg/lost-ark) (specialist, link)

## Path of Exile (`steam-238960`)

Path of Exile: league starters by budget, currency farming strategies, crafting, endgame (atlas/maps, pinnacle bosses) and patch notes each league.

- **Primary:** Builds by Budget · Currency Farming · Patch Notes & League · Crafting · Endgame & Bosses
- **Secondary:** League Events
- **Optional filters:** class, budget
- **Community terms:** league, league starter, SSF, trade, divines, atlas, poe.ninja, uber, juice
- **Notification-worthy:** patch
- **Trusted sources:** [Path of Exile news](https://www.pathofexile.com/forum/view-forum/news) (official, feed); [poe.ninja](https://poe.ninja) (stats, link); [Maxroll](https://maxroll.gg/poe) (specialist, link); [PoE wiki](https://www.poewiki.net) (wiki, link)
- **Limits:** poe.ninja build and economy data is link-out (public API without explicit reuse permission).

## Once Human (`steam-2139460`)

Once Human: builds (weapon + mods + set), deviants, territory/base building and season changes.

- **Primary:** Best Builds · Base & Territory · Farming & Resources · Patches & Scenarios · Bosses & Prime War
- **Community terms:** deviant, Starchrom, scenario, territory, Eternaland
- **Notification-worthy:** patch
- **Trusted sources:** [Once Human news](https://www.oncehuman.game/news/) (official, link); [Once Human wiki](https://oncehuman.wiki) (wiki, link)

## THE FINALS (`steam-2073850`)

Destruction-heavy 3v3v3 cashout shooter: class builds (Light/Medium/Heavy), gadgets and weekly balance shift every season.

- **Primary:** Best Builds · Patch Notes · Meta Weapons · Ranked & World Tour · Seasons & Events
- **Community terms:** Light, Medium, Heavy, cashout, World Tour, specialization
- **Notification-worthy:** patch
- **Trusted sources:** [THE FINALS news](https://www.reachthefinals.com/patchnotes) (official, link); [THE FINALS wiki](https://www.thefinals.wiki/wiki/Main_Page) (wiki, link)

## Lethal Company (`steam-1966720`)

Lethal Company: loot efficiency per moon, monster guides, quota strategy and mods.

- **Primary:** Moon Strategies · Monster Guides · Loot & Quota · Mods
- **Secondary:** Updates
- **Community terms:** quota, scrap, moon, ship, Company
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Lethal Company wiki](https://lethal-company.fandom.com/wiki/Lethal_Company_Wiki) (wiki, link); [Thunderstore (Lethal Company)](https://thunderstore.io/c/lethal-company/) (community, link)

## Hades (`steam-1145360`)

Hades: weapon aspects and boon builds, Heat challenges, and story secrets.

- **Primary:** Weapon & Boon Builds · Heat & Challenges · Boss Guides · Secrets & Story
- **Secondary:** Updates
- **Community terms:** boon, aspect, Heat, run, Duo
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Hades wiki](https://hades.fandom.com/wiki/Hades_Wiki) (wiki, link)

## Terraria (`steam-105600`)

Terraria: class progression and gear per stage, boss guides, farming and the occasional big update.

- **Primary:** Class Progression · Boss Guides · Farming & Arenas · Updates · Mods (tModLoader)
- **Secondary:** Seeds & Secrets
- **Optional filters:** class, stage
- **Community terms:** hardmode, Moon Lord, Calamity, tModLoader, Zenith, arena
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Terraria wiki](https://terraria.wiki.gg) (wiki, link); [Terraria news](https://www.terraria.org/news) (official, link); [tModLoader Workshop](https://steamcommunity.com/app/1281930/workshop/) (community, link)

## Stardew Valley (`steam-413150`)

Stardew Valley: profitable crops, farm layouts, seasonal checklists, villagers and mods.

- **Primary:** Profitable Crops · Farm Layouts · Seasonal Checklist · Mods · Updates
- **Secondary:** Villagers & Gifts
- **Community terms:** kegs, Ancient Fruit, Community Center, bundles, SMAPI, greenhouse, Ginger Island
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Stardew Valley wiki](https://stardewvalleywiki.com) (wiki, link); [Nexus Mods (Stardew)](https://www.nexusmods.com/stardewvalley) (community, link); [Stardew Planner](https://stardew.info/planner) (specialist, link)

## Valheim (`steam-892970`)

Valheim: boss progression by biome, base building, gear and food, and updates.

- **Primary:** Boss & Biome Progression · Boss Guides · Base Building · Gear & Food · Updates
- **Secondary:** Mods
- **Community terms:** biome, boss, mead, Mistlands, Ashlands, comfort
- **Notification-worthy:** updates
- **Trusted sources:** [Valheim wiki](https://valheim.fandom.com/wiki/Valheim_Wiki) (wiki, link); [Valheim news](https://www.valheimgame.com/news/) (official, link); [Thunderstore (Valheim)](https://thunderstore.io/c/valheim/) (community, link)

## Split Fiction (`steam-2001120`)

Split Fiction: co-op walkthrough, side stories, secrets and achievements.

- **Primary:** Walkthrough & Guides · Secrets & Easter Eggs · Achievements · Co-op Tips
- **Community terms:** co-op, chapter, side story
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Split Fiction wiki](https://split-fiction.fandom.com/wiki/Split_Fiction_Wiki) (wiki, link)

## Football Manager 2024 (`steam-2252570`)

Football Manager 2024: best tactics, wonderkids and bargains, editors and data updates.

- **Primary:** Best Tactics · Wonderkids & Bargains · Data Updates & Patches · Save Ideas & Challenges
- **Community terms:** tactic, wonderkid, save, FMRTE, editor, data update
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [FM-Arena (tactic testing)](https://fm-arena.com) (stats, link); [FM Scout](https://www.fmscout.com) (specialist, link); [Sortitoutsi](https://sortitoutsi.net) (community, link)

## New World: Aeternum (`steam-1063730`)

New World: Aeternum: builds and weapon combos, expeditions/raids, season changes and gold making.

- **Primary:** Weapon Builds · Season & Patch Notes · Expeditions & Raids · Gold & Crafting
- **Secondary:** Season Events
- **Optional filters:** role
- **Community terms:** gear score, mutations, artifacts, expedition, season
- **Notification-worthy:** patch
- **Trusted sources:** [New World news](https://www.newworld.com/en-us/news) (official, link); [NW-Buddy](https://www.nw-buddy.de) (database, link); [New World Database](https://nwdb.info) (database, link)

## Call of Duty: Black Ops 6 (`steam-2933620`)

Black Ops 6 Multiplayer, Zombies and its Warzone integration: loadouts, meta changes, patches and Double XP.

- **Primary:** Best Loadouts · Meta Changes · Patch Notes · Double XP & Rewards · Zombies Guides
- **Secondary:** Maps & Strategy · Ranked Play
- **Modes (not mixed):** Warzone, Multiplayer, Zombies
- **Optional filters:** mode
- **Community terms:** meta, loadout, attachments, TTK, camo, Ranked Play, Warzone, Zombies, Double XP, Prestige
- **Notification-worthy:** patch, xp
- **Trusted sources:** [Call of Duty patch notes](https://www.callofduty.com/patchnotes) (official, feed); [WZStats.gg](https://wzstats.gg) (stats, link); [Sym.gg (TTK data)](https://www.sym.gg) (stats, link); [Call of Duty blog](https://www.callofduty.com/blog) (official, link)
- **Visual assets:** Weapon images: Activision permission needed; until then cards show the weapon name and class.
- **Limits:** Statistical loadout rankings (WZStats) are link-out; in-app loadouts come from permitted articles that publish complete attachment lists.

## Call of Duty: Black Ops 7 (`steam-3606480`)

Black Ops 7: loadouts and meta for Multiplayer, Zombies and Warzone, patch notes and Double XP events.

- **Primary:** Best Loadouts · Meta Changes · Patch Notes · Double XP & Rewards · Zombies Guides
- **Secondary:** Maps & Strategy · Ranked Play
- **Modes (not mixed):** Warzone, Multiplayer, Zombies
- **Optional filters:** mode
- **Community terms:** meta, loadout, attachments, TTK, camo, Ranked Play, Warzone, Zombies, Double XP, Prestige
- **Notification-worthy:** patch, xp
- **Trusted sources:** [Call of Duty patch notes](https://www.callofduty.com/patchnotes) (official, feed); [WZStats.gg](https://wzstats.gg) (stats, link); [Sym.gg (TTK data)](https://www.sym.gg) (stats, link); [Call of Duty blog](https://www.callofduty.com/blog) (official, link)
- **Visual assets:** Weapon images: Activision permission needed; until then cards show the weapon name and class.
- **Limits:** Statistical loadout rankings (WZStats) are link-out; in-app loadouts come from permitted articles that publish complete attachment lists.

## Marvel's Spider-Man Remastered (`steam-1817070`)

Marvel's Spider-Man Remastered: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Suits & Gadgets · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Marvel's Spider-Man Remastered wiki](https://marvelsspiderman.fandom.com/wiki/Marvel%27s_Spider-Man_Wiki) (wiki, link)

## It Takes Two (`steam-1426210`)

It Takes Two: co-op walkthrough, minigames, secrets and achievements.

- **Primary:** Walkthrough & Guides · Secrets & Easter Eggs · Achievements · Co-op Tips · Minigames
- **Community terms:** co-op, chapter, side story
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [It Takes Two wiki](https://ittakestwo.fandom.com/wiki/It_Takes_Two_Wiki) (wiki, link)

## Sekiro: Shadows Die Twice (`steam-814380`)

Sekiro: boss guides, prosthetic tools and skills, secrets, and challenge runs.

- **Primary:** Boss Guides · Prosthetics & Skills · Secrets & Endings · Walkthrough & Guides
- **Secondary:** Mods & Challenge Runs
- **Community terms:** deflect, posture, Mikiri, combat art, charmless
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Fextralife Sekiro wiki](https://sekiroshadowsdietwice.wiki.fextralife.com) (wiki, link)

## Starfield (`steam-1716740`)

Starfield: builds, ship designs, mods (Creations), outposts and updates.

- **Primary:** Mods & Load Orders · Character Builds · Walkthrough & Guides · Secrets & Unique Items · Ship Builds
- **Secondary:** Updates
- **Community terms:** mods, load order, perks, build, Creation Club
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Starfield on Nexus Mods](https://www.nexusmods.com/starfield) (community, link); [Starfield wiki](https://starfieldwiki.net/wiki/Starfield:Starfield) (wiki, link)

## The Elder Scrolls V: Skyrim Special Edition (`steam-489830`)

Skyrim SE: mods and load orders, character builds, quest guides and secrets.

- **Primary:** Mods & Load Orders · Character Builds · Walkthrough & Guides · Secrets & Unique Items
- **Secondary:** Updates
- **Community terms:** mods, load order, perks, build, Creation Club
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Skyrim on Nexus Mods](https://www.nexusmods.com/skyrimspecialedition) (community, link); [Skyrim wiki](https://en.uesp.net/wiki/Skyrim:Skyrim) (wiki, link)

## Fallout 4 (`steam-377160`)

Fallout 4: builds (SPECIAL and perks), settlements, mods and secrets.

- **Primary:** Mods & Load Orders · Character Builds · Walkthrough & Guides · Secrets & Unique Items · Settlement Builds
- **Secondary:** Updates
- **Community terms:** mods, load order, perks, build, Creation Club
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Fallout 4 on Nexus Mods](https://www.nexusmods.com/fallout4) (community, link); [Fallout 4 wiki](https://fallout.fandom.com/wiki/Fallout_4) (wiki, link)

## The Elder Scrolls Online (`steam-306130`)

ESO: class builds and sets, trials and dungeons, patch notes, Golden/Luxury vendor and events.

- **Primary:** Builds & Sets · Patch Notes · Trials & Dungeons · Events & Golden Vendor · Gold Making
- **Secondary:** Story & Zones
- **Optional filters:** class, role
- **Community terms:** CP, sets, vet, HM, Golden vendor, Crown Store, PTS
- **Behaviour:** spoiler protection on
- **Notification-worthy:** patch
- **Trusted sources:** [ESO news](https://www.elderscrollsonline.com/en-us/news) (official, link); [Alcast HQ](https://alcasthq.com) (specialist, link); [UESP (ESO)](https://en.uesp.net/wiki/Online:Online) (wiki, link)

## FINAL FANTASY XIV Online (`steam-39210`)

FFXIV: job guides and rotations, savage/ultimate raids, patches with job adjustments, and gil making.

- **Primary:** Job Guides & Rotations · Savage & Ultimate · Patch Notes & Job Changes · Gil Making · Seasonal Events & Rewards
- **Secondary:** Story & MSQ
- **Optional filters:** job, role
- **Community terms:** MSQ, savage, ultimate, BiS, melds, Live Letter, gil, duty finder
- **Behaviour:** spoiler protection on
- **Notification-worthy:** patch
- **Trusted sources:** [Lodestone (official)](https://na.finalfantasyxiv.com/lodestone/news/) (official, feed); [The Balance](https://www.thebalanceffxiv.com) (specialist, link); [Consolegames wiki](https://ffxiv.consolegameswiki.com) (wiki, link); [Universalis](https://universalis.app) (stats, link)

## Tom Clancy's The Division 2 (`steam-2221490`)

The Division 2: builds (gear sets, brand sets, talents), farming targeted loot, seasons and title updates.

- **Primary:** Best Builds · Loot Farming · Seasons & Manhunts · Title Updates · Raids & Endgame
- **Optional filters:** role
- **Community terms:** gear set, brand set, TU, SHD, targeted loot, Descent, Countdown
- **Notification-worthy:** patch
- **Trusted sources:** [The Division news](https://www.ubisoft.com/en-us/game/the-division/the-division-2/news-updates) (official, link); [Division 2 wiki](https://thedivision.fandom.com/wiki/Tom_Clancy%27s_The_Division_2) (wiki, link)

## Assassin's Creed Valhalla (`steam-2208920`)

Assassin's Creed Valhalla: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Builds & Gear · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Assassin's Creed Valhalla wiki](https://assassinscreed.fandom.com/wiki/Assassin%27s_Creed_Valhalla) (wiki, link)

## Assassin's Creed Shadows (`steam-3159330`)

Assassin's Creed Shadows: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Builds & Gear · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Assassin's Creed Shadows wiki](https://assassinscreed.fandom.com/wiki/Assassin%27s_Creed_Shadows) (wiki, link)

## Resident Evil 4 (`steam-2050650`)

Resident Evil 4: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Weapons & Upgrades · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Resident Evil 4 wiki](https://residentevil.fandom.com/wiki/Resident_Evil_4_(2023)) (wiki, link)

## Horizon Forbidden West (`steam-2420110`)

Horizon Forbidden West: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Weapons & Outfits · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Horizon Forbidden West wiki](https://horizon.fandom.com/wiki/Horizon_Forbidden_West) (wiki, link)

## Marvel's Spider-Man: Miles Morales (`steam-1817190`)

Marvel's Spider-Man: Miles Morales: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Suits & Gadgets · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Marvel's Spider-Man: Miles Morales wiki](https://marvelsspiderman.fandom.com/wiki/Marvel%27s_Spider-Man:_Miles_Morales) (wiki, link)

## EA SPORTS FC 25 (`steam-2669320`)

FC 25 Ultimate Team: meta cards, SBCs and evolutions, formations and tactics, promos and patches.

- **Primary:** Best Players & Cards · SBCs & Evolutions · Formations & Tactics · Patches & Title Updates · Skills & Tips
- **Secondary:** Market & Trading
- **Community terms:** meta, SBC, evo, Weekend League, promo, TOTY, coins
- **Notification-worthy:** patch, sbc
- **Trusted sources:** [EA FC news](https://www.ea.com/games/ea-sports-fc/fc-25/news) (official, link); [FUTBIN](https://www.futbin.com) (stats, link); [FUT.GG](https://www.fut.gg) (stats, link)

## Halo: The Master Chief Collection (`steam-976730`)

Classic Halo collection: custom games, mods and ranked playlists keep it alive; players want playlist updates and modding news.

- **Primary:** Updates & Playlists · Mods & Custom Content · Ranked & Tips · Season Challenges
- **Secondary:** Secrets & Easter Eggs
- **Community terms:** MCC, playlist, CSR, mod tools, Workshop
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Halo Waypoint news](https://www.halowaypoint.com/news) (official, feed); [Steam Workshop (MCC)](https://steamcommunity.com/app/976730/workshop/) (community, link); [Halopedia](https://www.halopedia.org) (wiki, link)

## The Elder Scrolls IV: Oblivion Remastered (`steam-2623190`)

Oblivion Remastered: builds and leveling, mods, quest guides and secrets.

- **Primary:** Mods & Load Orders · Character Builds · Walkthrough & Guides · Secrets & Unique Items
- **Secondary:** Updates
- **Community terms:** mods, load order, perks, build, Creation Club
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Elder Scrolls IV: Oblivion Remastered on Nexus Mods](https://www.nexusmods.com/oblivionremastered) (community, link); [UESP](https://en.uesp.net/wiki/Oblivion:Oblivion) (wiki, link)

## Fall Guys (`epic-fallguys`)

Fall Guys: season shows and rounds, crown tips, Creative levels and item shop.

- **Primary:** Rounds & Tips · Seasons & Shows · Creative Levels · Item Shop & Collabs
- **Secondary:** Updates
- **Community terms:** crown, Knockout, Creative, shortcut, show
- **Notification-worthy:** updates
- **Trusted sources:** [Fall Guys news](https://www.fallguys.com/en-US/news) (official, link); [Fall Guys wiki](https://fallguysultimateknockout.fandom.com/wiki/Fall_Guys_Wiki) (wiki, link)

## Old School RuneScape (`jagex-osrs`)

Old School RuneScape: GP/hr money making, efficient training, boss guides, quests and weekly game updates.

- **Primary:** Money Making · Training Methods · Boss Guides · Game Updates · Quests & Unlocks
- **Secondary:** Events & Leagues · Gear Progression
- **Modes (not mixed):** Main, Ironman, Leagues, Deadman
- **Community terms:** GP/hr, xp/hr, GE, iron, Slayer, poll, CoX, ToB, ToA, BiS
- **Notification-worthy:** updates
- **Trusted sources:** [OSRS news](https://secure.runescape.com/m=news/archive?oldschool=1) (official, feed); [OSRS Wiki](https://oldschool.runescape.wiki) (wiki, link); [OSRS Wiki prices](https://prices.runescape.wiki/osrs/) (stats, link)
- **Limits:** Money-making GP/hr figures live on the OSRS Wiki (CC BY-NC-SA); AFKed links out instead of copying.

## Team Fortress 2 (`steam-440`)

Team Fortress 2: class loadouts, community servers and Valve's occasional updates and cosmetic events.

- **Primary:** Class Loadouts · Updates · Events & Cosmetics · Community Servers & Maps
- **Secondary:** Tips
- **Community terms:** unusual, hats, class, casual, comp
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Team Fortress 2 blog](https://www.teamfortress.com) (official, link); [Official TF2 Wiki](https://wiki.teamfortress.com/wiki/Main_Page) (wiki, link); [backpack.tf](https://backpack.tf) (stats, link)

## Deadlock (`steam-1422450`)

Valve's hero shooter-MOBA: hero builds, item shop paths and big balance patches every few weeks.

- **Primary:** Patch Notes · Hero Builds · Best Heroes · Laning & Macro
- **Secondary:** Community Discoveries
- **Community terms:** souls, urn, spirit, flex slots, laning, Patron
- **Notification-worthy:** patch
- **Trusted sources:** [Deadlock forums (patch notes)](https://forums.playdeadlock.com/forums/changelog.10/) (official, link); [Deadlocked.gg (in-game builds)](https://deadlocked.gg) (stats, link); [Deadlock wiki](https://deadlock.wiki) (wiki, link)
- **Limits:** Deadlock is in invite-only testing; Steam News may be quiet. Builds are link-out.

## War Thunder (`steam-236390`)

Vehicle combat sim: nation trees, best vehicles per BR, grinding SL/RP and big updates with new vehicles.

- **Primary:** Best Vehicles by BR · Grinding SL & RP · Major Updates & Patches · Events & Battle Pass
- **Secondary:** Tips & Tactics
- **Modes (not mixed):** Ground RB, Air RB, Naval
- **Community terms:** BR, SL, RP, tech tree, premium, dev server, uptier, downtier
- **Notification-worthy:** updates
- **Trusted sources:** [War Thunder news](https://warthunder.com/en/news/) (official, feed); [War Thunder wiki](https://wiki.warthunder.com) (wiki, link); [Thunderskill](https://thunderskill.com/en) (stats, link)

## Delta Force (`steam-2507950`)

Delta Force: extraction ops and large-scale warfare; players want gun builds (with codes), loot routes and season changes.

- **Primary:** Gun Builds & Codes · Season & Patch Notes · Operations Loot Routes · Warfare Tips
- **Secondary:** Events
- **Modes (not mixed):** Operations, Warfare
- **Community terms:** Operations, Warfare, gunsmith code, red items, keycard
- **Notification-worthy:** updates
- **Trusted sources:** [Delta Force news](https://www.playdeltaforce.com/en/news/) (official, link); [Delta Force wiki](https://deltaforce.fandom.com/wiki/Delta_Force_Wiki) (wiki, link)

## Battlefield: Bad Company 2 (`steam-24960`)

Classic destruction shooter kept alive by community servers.

- **Primary:** Best Loadouts · Updates & Patches · Vehicles & Tips · Maps & Modes
- **Secondary:** Community Servers
- **Community terms:** class, squad, conquest, breakthrough, Portal, gadgets
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [EA Battlefield news](https://www.ea.com/games/battlefield) (official, link); [Battlefield wiki](https://battlefield.fandom.com/wiki/Battlefield_Wiki) (wiki, link); [Battlefield Tracker](https://battlefieldtracker.com) (stats, link)

## STAR WARS Battlefront II (`steam-1237950`)

Star Wars large-scale battles with heroes and villains: hero picks, star cards and Galactic Assault tips.

- **Primary:** Heroes & Villains · Star Cards & Builds · Modes & Maps · Tips & Guides
- **Secondary:** Updates
- **Community terms:** star cards, Galactic Assault, Supremacy, HvV
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Star Wars Battlefront wiki](https://starwarsbattlefront.fandom.com/wiki/Star_Wars_Battlefront_Wiki) (wiki, link)

## Sea of Thieves (`steam-1172620`)

Sea of Thieves: gold and reputation routes, world events, Tall Tales, seasons and limited-time rewards.

- **Primary:** Gold & Reputation · World Events & Seasons · Limited-Time Rewards · Updates & Patches · Sailing & PvP Tips
- **Secondary:** Tall Tales
- **Community terms:** emissary, rep, Fort, Fleet, Athena, Reaper's, Tall Tale, sloop
- **Behaviour:** spoiler protection on
- **Notification-worthy:** updates, rewards
- **Trusted sources:** [Sea of Thieves news](https://www.seaofthieves.com/news) (official, feed); [Sea of Thieves wiki](https://seaofthieves.wiki.gg) (wiki, link); [Rare Thief (maps)](https://rarethief.com) (specialist, link)

## No Man's Sky (`steam-275850`)

No Man's Sky: expeditions and rewards, money making, base building, best ships/multitools, and big free updates.

- **Primary:** Big Updates & Expeditions · Money Making · Ships & Multitools · Base Building
- **Secondary:** Discoveries & Seeds
- **Community terms:** expedition, S-class, nanites, quicksilver, freighter, portal glyphs
- **Notification-worthy:** updates
- **Trusted sources:** [No Man's Sky news](https://www.nomanssky.com/news/) (official, feed); [No Man's Sky wiki](https://nomanssky.fandom.com/wiki/No_Man%27s_Sky_Wiki) (wiki, link)

## ARK: Survival Ascended (`steam-2399830`)

ARK: Survival Ascended: taming, breeding, resource locations, boss progression and server/mod news.

- **Primary:** Taming Guides · Breeding & Mutations · Resource Locations · Bosses & Progression · Updates & Maps
- **Secondary:** Mods
- **Community terms:** tame, kibble, imprint, mutations, Tek, boss
- **Notification-worthy:** updates
- **Trusted sources:** [ARK wiki](https://ark.wiki.gg) (wiki, link); [Dododex](https://www.dododex.com) (database, link); [ARK news](https://survivetheark.com/index.php?/articles/) (official, link)

## 7 Days to Die (`steam-251570`)

7 Days to Die: horde night base designs, progression and perks, looting and version updates.

- **Primary:** Horde Base Designs · Perks & Progression · Looting & Farming · Version Updates
- **Secondary:** Mods
- **Community terms:** blood moon, horde base, perks, magazines, trader
- **Notification-worthy:** updates
- **Trusted sources:** [7 Days to Die wiki](https://7daystodie.fandom.com/wiki/7_Days_to_Die_Wiki) (wiki, link); [7 Days to Die news](https://7daystodie.com/news/) (official, link)

## Euro Truck Simulator 2 (`steam-227300`)

Euro Truck Simulator 2: map DLCs and updates, mods, truck tuning and World of Trucks events.

- **Primary:** Updates & Map DLCs · Mods · Trucks & Tuning · World of Trucks Events
- **Community terms:** ProMods, TruckersMP, WoT, convoy, map DLC
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [SCS blog](https://blog.scssoft.com) (official, feed); [ProMods](https://promods.net) (community, link); [TruckersMP](https://truckersmp.com) (community, link)

## Hogwarts Legacy (`steam-990080`)

Hogwarts Legacy: builds and talents, gear and spells, collectibles and secrets, mods.

- **Primary:** Builds, Spells & Talents · Collectibles & Secrets · Walkthrough & Guides · Mods
- **Secondary:** Updates
- **Community terms:** talents, spell loadout, Room of Requirement, Merlin Trials
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Harry Potter wiki (Hogwarts Legacy)](https://harrypotter.fandom.com/wiki/Hogwarts_Legacy) (wiki, link); [Nexus Mods (Hogwarts Legacy)](https://www.nexusmods.com/hogwartslegacy) (community, link)

## Black Myth: Wukong (`steam-2358720`)

Black Myth: Wukong: builds (spells, transformations, gear), boss guides, secret areas and updates.

- **Primary:** Builds & Spells · Boss Guides · Secret Areas · Walkthrough & Guides
- **Secondary:** Updates
- **Community terms:** Destined One, stance, transformation, Spirit, chapter
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Fextralife Wukong wiki](https://blackmythwukong.wiki.fextralife.com) (wiki, link)

## Satisfactory (`steam-526870`)

Satisfactory: factory designs, alternate recipes, production ratios and efficiency, plus update news.

- **Primary:** Factory Designs · Alternate Recipes · Production & Ratios · Updates · Milestones & Tips
- **Community terms:** alt recipes, ratios, overclocking, Somersloop, blueprint, phase, FICSMAS
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Satisfactory Tools (calculator)](https://www.satisfactorytools.com) (specialist, link); [Satisfactory wiki](https://satisfactory.wiki.gg) (wiki, link); [Satisfactory news](https://www.satisfactorygame.com/news) (official, link)

## Phasmophobia (`steam-739630`)

Phasmophobia: ghost identification by evidence, equipment loadouts, weekly challenges and updates.

- **Primary:** Ghost Identification · Equipment & Loadouts · Weekly Challenges · Updates · Maps & Cursed Items
- **Secondary:** Events
- **Community terms:** evidence, hunt, sanity, cursed possession, tier III, ghost orb, DOTS
- **Notification-worthy:** updates, weekly
- **Trusted sources:** [Phasmophobia news (Steam)](https://store.steampowered.com/news/app/739630) (official, feed); [Phasmophobia wiki](https://phasmophobia.fandom.com/wiki/Main_Page) (wiki, link); [Zero Network (ghost cheat sheet)](https://tybayn.github.io/phasmo-cheat-sheet/) (community, link)

## Battlefield 1 (`steam-1238840`)

WW1 large-scale battles: class loadouts, Operations mode and community servers.

- **Primary:** Best Loadouts · Updates & Patches · Vehicles & Tips · Maps & Modes
- **Secondary:** Community Servers
- **Community terms:** class, squad, conquest, breakthrough, Portal, gadgets
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [EA Battlefield news](https://www.ea.com/games/battlefield) (official, link); [Battlefield wiki](https://battlefield.fandom.com/wiki/Battlefield_Wiki) (wiki, link); [Battlefield Tracker](https://battlefieldtracker.com) (stats, link)

## Battlefield V (`steam-1238810`)

WW2 large-scale battles: class loadouts and maps on community and remaining official servers.

- **Primary:** Best Loadouts · Updates & Patches · Vehicles & Tips · Maps & Modes
- **Secondary:** Community Servers
- **Community terms:** class, squad, conquest, breakthrough, Portal, gadgets
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [EA Battlefield news](https://www.ea.com/games/battlefield) (official, link); [Battlefield wiki](https://battlefield.fandom.com/wiki/Battlefield_Wiki) (wiki, link); [Battlefield Tracker](https://battlefieldtracker.com) (stats, link)

## Brawlhalla (`steam-291550`)

Free platform fighter: legend and weapon picks, combos, ranked and seasonal events.

- **Primary:** Best Legends · Combos & Strings · Balance Patches · Events & Battle Pass
- **Secondary:** Tournaments
- **Community terms:** legend, weapon, sig, dodge, ranked
- **Notification-worthy:** updates
- **Trusted sources:** [Brawlhalla news](https://www.brawlhalla.com/news/) (official, link); [Brawlhalla wiki](https://brawlhalla.wiki.gg) (wiki, link)

## Forza Horizon 5 (`steam-1551360`)

Forza Horizon 5: best cars per class with tunes and share codes, Festival Playlist rewards, money and XP farms.

- **Primary:** Best Cars by Class · Tunes & Share Codes · Festival Playlist · Money & XP Farms · Updates
- **Secondary:** New Cars
- **Community terms:** share code, tune, S1, S2, Festival Playlist, wheelspin, Eliminator
- **Notification-worthy:** playlist, updates
- **Trusted sources:** [Forza support news](https://forza.net/news) (official, feed); [ForzaTune](https://forzatune.com) (specialist, link); [Forza wiki](https://forza.fandom.com/wiki/Forza_Horizon_5) (wiki, link)

## Sons Of The Forest (`steam-1326470`)

Sons Of The Forest: base building, key items and story progression, co-op tips.

- **Primary:** Key Items & Weapons · Base Building · Story & Caves · Survival & Co-op Tips
- **Secondary:** Updates
- **Community terms:** Kelvin, Virginia, keycard, cave, bunker
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Sons of the Forest wiki](https://sonsoftheforest.fandom.com/wiki/Sons_Of_The_Forest_Wiki) (wiki, link)

## Enshrouded (`steam-1203620`)

Enshrouded: class builds, base building and NPC crafters, progression through the Shroud, and updates.

- **Primary:** Class Builds · Base Building · Progression & Crafters · Updates
- **Secondary:** Bosses
- **Community terms:** Shroud, Flame Altar, craftsman, skill tree
- **Notification-worthy:** updates
- **Trusted sources:** [Enshrouded wiki](https://enshrouded.wiki.gg) (wiki, link); [Enshrouded news](https://enshrouded.com/news) (official, link)

## Kingdom Come: Deliverance II (`steam-1771300`)

Kingdom Come: Deliverance II: builds and skills, money making, quest guides, combat tips and mods.

- **Primary:** Skills & Perks · Money Making · Walkthrough & Guides · Mods
- **Secondary:** Secrets · Updates & DLC
- **Community terms:** Henry, groschen, Saviour schnapps, master strike, perks
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [KCD2 wiki](https://kingdomcomedeliverance.fandom.com/wiki/Kingdom_Come:_Deliverance_II) (wiki, link); [Nexus Mods (KCD2)](https://www.nexusmods.com/kingdomcomedeliverance2) (community, link)

## Stellaris (`steam-281990`)

Stellaris: empire builds, crisis prep, mods and dev diaries for each patch.

- **Primary:** Strategy & Builds · Mods · Patches & DLC · Tips & Mechanics
- **Secondary:** Achievements & Challenges
- **Community terms:** dev diary, meta, Workshop, DLC, Ironman
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Stellaris wiki](https://stellaris.paradoxwikis.com) (wiki, link); [Paradox forums (dev diaries)](https://forum.paradoxplaza.com/forum/forums/stellaris.900/) (official, link); [Steam Workshop (Stellaris)](https://steamcommunity.com/app/281990/workshop/) (community, link)

## Sid Meier's Civilization VI (`steam-289070`)

Civ VI: civ tier lists, strategies for each victory, mods, and multiplayer tips.

- **Primary:** Strategy & Builds · Mods · Patches & DLC · Tips & Mechanics · Best Civs
- **Secondary:** Achievements & Challenges
- **Community terms:** dev diary, meta, Workshop, DLC, Ironman
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Civilization wiki](https://civilization.fandom.com/wiki/Civilization_VI) (wiki, link); [Steam Workshop (Civ VI)](https://steamcommunity.com/app/289070/workshop/) (community, link)

## Hunt: Showdown 1896 (`steam-594650`)

Extraction bounty hunt: loadout value, traits and map knowledge decide survival; events rotate weapons and rewards.

- **Primary:** Best Loadouts · Updates · Maps & Compounds · Events & Rewards · Tips & Sound
- **Community terms:** bounty, traits, special ammo, compounds, Hunter, MMR stars
- **Notification-worthy:** updates
- **Trusted sources:** [Hunt: Showdown news](https://www.huntshowdown.com/news) (official, link); [Hunt: Showdown wiki](https://huntshowdown.wiki.gg) (wiki, link)

## Ready or Not (`steam-1144200`)

Tactical SWAT co-op: loadouts, ROE and level guides decide S-ranks; updates and mods add content.

- **Primary:** Loadouts · Level Guides · Mods · Updates · Commander & Tips
- **Community terms:** ROE, S-rank, commander mode, less-lethal, evidence
- **Notification-worthy:** updates
- **Trusted sources:** [Ready or Not wiki](https://readyornot.fandom.com/wiki/Ready_or_Not_Wiki) (wiki, link); [Nexus Mods (Ready or Not)](https://www.nexusmods.com/readyornot) (community, link)

## ELDEN RING NIGHTREIGN (`steam-2622380`)

ELDEN RING NIGHTREIGN: Nightfarer picks and relic builds, Nightlord guides, expedition routing and patches.

- **Primary:** Nightfarer Builds & Relics · Nightlord Guides · Expedition Routes · Patches & Balance
- **Secondary:** Events & DLC
- **Optional filters:** Nightfarer
- **Community terms:** Nightfarer, relics, Nightlord, Everdark, Limveld, Shifting Earth
- **Notification-worthy:** patch
- **Trusted sources:** [Fextralife Nightreign wiki](https://eldenringnightreign.wiki.fextralife.com) (wiki, link); [Bandai Namco news](https://en.bandainamcoent.eu/elden-ring/elden-ring-nightreign) (official, link)

## Factorio (`steam-427520`)

Factorio: blueprints, ratios and builds, megabase optimisation, Space Age planets, and mods.

- **Primary:** Blueprints & Builds · Ratios & Optimisation · Mods · Updates & FFF · Planets & Progression
- **Community terms:** blueprint, main bus, ratios, SPM, UPS, Space Age, quality, FFF
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Factorio wiki](https://wiki.factorio.com) (wiki, link); [Factorio blog (FFF)](https://factorio.com/blog/) (official, feed); [Factorio mod portal](https://mods.factorio.com) (community, link); [Factorio Prints](https://factorioprints.com) (community, link)

## RimWorld (`steam-294100`)

RimWorld: colony strategy, mods, storytellers and DLC/updates.

- **Primary:** Mods · Colony Strategy & Bases · Tips & Guides · DLC & Updates
- **Community terms:** colony, killbox, storyteller, Workshop, DLC
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [RimWorld wiki](https://rimworldwiki.com) (wiki, link); [Steam Workshop (RimWorld)](https://steamcommunity.com/app/294100/workshop/) (community, link)

## Cities: Skylines (`steam-255710`)

Cities: Skylines: traffic layouts, mods and assets, and DLC news.

- **Primary:** City Layouts & Traffic · Mods & Assets · Tips & Economy · Updates & DLC
- **Secondary:** City Showcases
- **Community terms:** traffic, zoning, Workshop, assets, DLC
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Steam Workshop (C:S)](https://steamcommunity.com/app/255710/workshop/) (community, link); [Skylines wiki](https://skylines.paradoxwikis.com) (wiki, link)

## Cities: Skylines II (`steam-949230`)

Cities: Skylines II: traffic layouts, Paradox Mods, performance and economy patches.

- **Primary:** City Layouts & Traffic · Mods & Assets · Tips & Economy · Updates & DLC
- **Secondary:** City Showcases
- **Community terms:** traffic, zoning, Workshop, assets, DLC
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Paradox Mods (CS2)](https://mods.paradoxplaza.com/games/cities_skylines_2) (community, link); [Cities: Skylines II wiki](https://cs2.paradoxwikis.com) (wiki, link)

## Hearts of Iron IV (`steam-394360`)

HOI4: division templates, national focus paths, mods (Kaiserreich, Road to 56) and DLC.

- **Primary:** Strategy & Builds · Mods · Patches & DLC · Tips & Mechanics · Division Templates
- **Secondary:** Achievements & Challenges
- **Community terms:** dev diary, meta, Workshop, DLC, Ironman
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [HOI4 wiki](https://hoi4.paradoxwikis.com) (wiki, link); [Steam Workshop (HOI4)](https://steamcommunity.com/app/394360/workshop/) (community, link)

## Europa Universalis IV (`steam-236850`)

EU4: opening strategies, idea groups, mods and patches.

- **Primary:** Strategy & Builds · Mods · Patches & DLC · Tips & Mechanics
- **Secondary:** Achievements & Challenges
- **Community terms:** dev diary, meta, Workshop, DLC, Ironman
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [EU4 wiki](https://eu4.paradoxwikis.com) (wiki, link); [Steam Workshop (EU4)](https://steamcommunity.com/app/236850/workshop/) (community, link)

## Crusader Kings III (`steam-1158310`)

CK3: dynasty strategies, builds (lifestyles, traits), mods and DLC.

- **Primary:** Strategy & Builds · Mods · Patches & DLC · Tips & Mechanics
- **Secondary:** Achievements & Challenges
- **Community terms:** dev diary, meta, Workshop, DLC, Ironman
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [CK3 wiki](https://ck3.paradoxwikis.com) (wiki, link); [Steam Workshop (CK3)](https://steamcommunity.com/app/1158310/workshop/) (community, link)

## Total War: WARHAMMER III (`steam-1142710`)

TW:WH3: faction tier lists, army compositions, legendary lord builds, mods and patches.

- **Primary:** Strategy & Builds · Mods · Patches & DLC · Tips & Mechanics · Best Factions & Armies
- **Secondary:** Achievements & Challenges
- **Community terms:** dev diary, meta, Workshop, DLC, Ironman
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Total War wiki](https://totalwarwarhammer.fandom.com/wiki/Total_War:_Warhammer_Wiki) (wiki, link); [Steam Workshop (WH3)](https://steamcommunity.com/app/1142710/workshop/) (community, link)

## Age of Empires II: Definitive Edition (`steam-813780`)

Age of Empires II: build orders, civ picks and matchups, ranked Elo, DLCs and balance updates.

- **Primary:** Build Orders · Best Civs & Matchups · Balance Patches · Ranked Tips
- **Secondary:** Tournaments
- **Community terms:** build order, eco, boom, rush, Elo, civ, matchup
- **Notification-worthy:** patch
- **Trusted sources:** [AoE2 Insights](https://www.aoe2insights.com) (stats, link); [Age of Empires news](https://www.ageofempires.com/news/) (official, link); [AoE2 Companion build orders](https://buildorderguide.com) (specialist, link)

## Age of Empires IV (`steam-1466860`)

Age of Empires IV: build orders, civ variants, season patches and ranked tips.

- **Primary:** Build Orders · Best Civs & Matchups · Balance Patches · Ranked Tips
- **Secondary:** Tournaments
- **Community terms:** build order, eco, boom, rush, Elo, civ, matchup
- **Notification-worthy:** patch
- **Trusted sources:** [AoE4 World](https://aoe4world.com) (stats, link); [Age of Empires news](https://www.ageofempires.com/news/) (official, link); [AoE4 Guides](https://aoe4guides.com) (specialist, link)

## Don't Starve Together (`steam-322330`)

Don't Starve Together: character picks, base and farm setups, boss guides and seasonal events.

- **Primary:** Characters · Boss Guides · Base & Farming · Events & Updates
- **Secondary:** Season Survival
- **Community terms:** season, sanity, boss, character refresh, rework
- **Trusted sources:** [Don't Starve wiki](https://dontstarve.wiki.gg) (wiki, link); [Klei forums](https://forums.kleientertainment.com/forums/forum/73-dont-starve-together/) (official, link)

## Project Zomboid (`steam-108600`)

Project Zomboid: survival tips, base locations, skills and builds, mods, and Build 42 updates.

- **Primary:** Survival Tips · Base Locations · Mods · Build Updates · Skills & Leveling
- **Community terms:** B42, traits, occupation, safehouse, Knox Country
- **Notification-worthy:** updates
- **Trusted sources:** [Project Zomboid wiki](https://pzwiki.net/wiki/Main_Page) (wiki, link); [PZ map](https://map.projectzomboid.com) (specialist, link); [Steam Workshop (PZ)](https://steamcommunity.com/app/108600/workshop/) (community, link)

## DayZ (`steam-221100`)

DayZ: loot routes and spawns, medical and survival mechanics, base building, servers and updates.

- **Primary:** Loot Routes & Spawns · Survival & Medical · Base Building · Updates · Maps
- **Secondary:** Servers & Mods
- **Community terms:** Chernarus, NWAF, Tisy, codelock, experimental, fresh spawn
- **Notification-worthy:** updates
- **Trusted sources:** [iZurvive (DayZ map)](https://dayz.xam.nu) (specialist, link); [DayZ wiki](https://dayz.fandom.com/wiki/DayZ_Wiki) (wiki, link); [DayZ news](https://dayz.com/news) (official, link)

## Arma 3 (`steam-107410`)

Milsim sandbox: mods, units and scenarios (Antistasi, KOTH, DayZ-likes) keep it going.

- **Primary:** Mods & Modpacks · Scenarios & Servers · Tips & Controls · Updates
- **Community terms:** milsim, ACE, RHS, Zeus, unit, modpack
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Steam Workshop (Arma 3)](https://steamcommunity.com/app/107410/workshop/) (community, link); [Bohemia Interactive wiki](https://community.bistudio.com/wiki/Main_Page) (official, link)

## Garry's Mod (`steam-4000`)

Garry's Mod: addons, gamemodes and servers (TTT, DarkRP, Prop Hunt), and workshop finds.

- **Primary:** Addons & Workshop · Gamemodes & Servers · Creations & Maps · Updates
- **Community terms:** TTT, DarkRP, Workshop, addons, gamemode
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Steam Workshop (Garry's Mod)](https://steamcommunity.com/app/4000/workshop/) (community, link); [Garry's Mod wiki](https://wiki.facepunch.com/gmod/) (official, link)

## Left 4 Dead 2 (`steam-550`)

Left 4 Dead 2: campaigns on Expert, mutations, workshop campaigns and mods.

- **Primary:** Workshop Mods & Campaigns · Expert & Realism Tips · Versus & Infected · Updates
- **Community terms:** Expert, Realism, Versus, mutation, Workshop
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Steam Workshop (L4D2)](https://steamcommunity.com/app/550/workshop/) (community, link); [L4D wiki](https://left4dead.fandom.com/wiki/Left_4_Dead_Wiki) (wiki, link)

## Portal 2 (`steam-620`)

Portal 2: puzzle solutions, co-op, workshop chambers and speedruns.

- **Primary:** Walkthrough & Guides · Secrets & Easter Eggs · Achievements · Co-op Tips · Workshop Chambers & Mods
- **Community terms:** co-op, chapter, side story
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Portal 2 wiki](https://theportalwiki.com/wiki/Main_Page) (wiki, link)

## Hollow Knight (`steam-367520`)

Hollow Knight (and Silksong news): charm builds, boss guides, secrets, speedruns and mods.

- **Primary:** Charm Builds · Boss Guides · Secrets & 112% · Silksong & Team Cherry News · Mods & Speedruns
- **Community terms:** charms, Pantheon, Radiant, 112%, Silksong
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Hollow Knight wiki](https://hollowknight.wiki) (wiki, link)

## Celeste (`steam-504230`)

Celeste: tech and strats, B/C-sides and Farewell, speedruns and mods.

- **Primary:** Tech & Strats · B-Sides, C-Sides & Farewell · Speedruns · Mods
- **Community terms:** wavedash, golden berry, Farewell, Everest, any%
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Celeste wiki](https://celeste.ink/wiki/Main_Page) (wiki, link); [GameBanana (Celeste)](https://gamebanana.com/games/6460) (community, link)

## DARK SOULS III (`steam-374320`)

DARK SOULS III: builds, weapons, boss guides, secrets and PvP.

- **Primary:** Best Builds · Weapons & Locations · Boss Guides · Secrets & Discoveries
- **Secondary:** PvP & Invasions · Walkthrough & Guides
- **Community terms:** SL, meta, invasion, covenant, NG+
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Fextralife DS3 wiki](https://darksouls3.wiki.fextralife.com) (wiki, link)

## Dying Light 2 Stay Human (`steam-534380`)

Dying Light 2: builds and skills, best weapons and mods, co-op, events and updates.

- **Primary:** Builds & Gear · Best Weapons & Mods · Events & Updates · Walkthrough & Guides
- **Secondary:** Secrets
- **Community terms:** parkour, legend levels, blueprints, night runs
- **Behaviour:** spoiler protection on
- **Trusted sources:** [Dying Light wiki](https://dyinglight.fandom.com/wiki/Dying_Light_2_Stay_Human) (wiki, link); [Dying Light news](https://dyinglightgame.com/news/) (official, link)

## Deep Rock Galactic (`steam-548430`)

Deep Rock Galactic: class builds (weapons, overclocks), deep dives each week, seasons and mods.

- **Primary:** Class Builds & Overclocks · Weekly Deep Dives · Seasons & Events · Mods · Updates
- **Secondary:** Haz 5 Tips
- **Optional filters:** class
- **Community terms:** overclock, Haz 5, Deep Dive, Rock and Stone, promotion
- **Notification-worthy:** updates
- **Trusted sources:** [Deep Rock Galactic news](https://www.deeprockgalactic.com/news) (official, link); [DRG wiki](https://deeprockgalactic.wiki.gg) (wiki, link); [mod.io (DRG)](https://mod.io/g/drg) (community, link)

## Risk of Rain 2 (`steam-632360`)

Risk of Rain 2: survivor builds, item synergies, unlocks and expansions.

- **Primary:** Survivor Builds · Item Synergies · Unlocks & Secrets · Updates & DLC · Mods
- **Optional filters:** survivor
- **Community terms:** loop, proc, Eclipse, lunar, void, stack
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Risk of Rain 2 wiki](https://riskofrain2.wiki.gg) (wiki, link); [Thunderstore (RoR2)](https://thunderstore.io/c/riskofrain2/) (community, link)

## Vampire Survivors (`steam-1794680`)

Vampire Survivors: evolutions and unions, best characters, secrets and DLC.

- **Primary:** Evolutions & Unions · Best Characters · Secrets & Unlocks · DLC & Updates
- **Secondary:** Updates
- **Community terms:** evolution, Arcana, relic, stage
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Vampire Survivors wiki](https://vampire.survivors.wiki) (wiki, link)

## Balatro (`steam-2379780`)

Balatro: jokers and synergies, deck and stake strategies, seeds and challenges.

- **Primary:** Jokers & Synergies · Decks & Stakes · Strategy & Hands · Seeds & Challenges
- **Secondary:** Updates
- **Community terms:** joker, stake, ante, Gold Stake, seed
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Balatro wiki](https://balatrowiki.org) (wiki, link)

## Slay the Spire (`steam-646570`)

Slay the Spire: character archetypes, card tier lists, Ascension 20 tips, mods and Slay the Spire 2 news.

- **Primary:** Deck Archetypes · Cards & Relics · Ascension 20 Tips · Mods · Slay the Spire 2
- **Secondary:** Updates
- **Community terms:** A20, archetype, relic, heart, run
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Slay the Spire wiki](https://slay-the-spire.fandom.com/wiki/Slay_the_Spire_Wiki) (wiki, link); [Steam Workshop (StS)](https://steamcommunity.com/app/646570/workshop/) (community, link)

## Overcooked! 2 (`steam-728880`)

Overcooked! 2: three-star strategies, co-op roles, and DLC kitchens.

- **Primary:** Three-Star Strategies · Co-op Roles & Tips · DLC Kitchens · Updates
- **Community terms:** 3 stars, tips, kitchen
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Overcooked wiki](https://overcooked.fandom.com/wiki/Overcooked!_2) (wiki, link)

## Among Us (`steam-945360`)

Among Us: roles and settings, tips for impostor and crewmate, updates and collabs.

- **Primary:** Impostor & Crew Tips · Roles & Settings · Updates & Collabs · Mods
- **Community terms:** impostor, sus, vent, roles, cosmicube
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Among Us wiki](https://among-us.fandom.com/wiki/Among_Us_Wiki) (wiki, link); [Innersloth news](https://www.innersloth.com/category/news/) (official, link)

## Warhammer 40,000: Darktide (`steam-1361210`)

Darktide: class builds (talents, weapons, curios), Havoc and Auric difficulty, crafting and patch notes.

- **Primary:** Class Builds · Patch Notes · Havoc & Auric · Crafting & Blessings · Events & Rewards
- **Optional filters:** class
- **Community terms:** Havoc, Auric, blessings, curios, Melk, Hadron
- **Notification-worthy:** patch
- **Trusted sources:** [Darktide news](https://www.playdarktide.com/news) (official, link); [Games Lantern (Darktide)](https://darktide.gameslantern.com) (specialist, link)

## Ghost of Tsushima DIRECTOR'S CUT (`steam-2215430`)

Ghost of Tsushima: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Armor, Charms & Stances · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Ghost of Tsushima wiki](https://ghostoftsushima.fandom.com/wiki/Ghost_of_Tsushima) (wiki, link)

## God of War (`steam-1593500`)

God of War: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Builds & Armor · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [God of War wiki](https://godofwar.fandom.com/wiki/God_of_War_(2018)) (wiki, link)

## God of War Ragnarök (`steam-2322010`)

God of War Ragnarök: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Builds & Armor · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [God of War Ragnarök wiki](https://godofwar.fandom.com/wiki/God_of_War_Ragnar%C3%B6k) (wiki, link)

## The Last of Us Part I (`steam-1888930`)

The Last of Us Part I: walkthroughs and collectibles, builds and gear, secrets, mods and patches.

- **Primary:** Walkthrough & Guides · Collectibles · Upgrades & Supplements · Secrets & Easter Eggs
- **Secondary:** Mods · Patches
- **Community terms:** collectibles, NG+, trophy, difficulty
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [The Last of Us Part I wiki](https://thelastofus.fandom.com/wiki/The_Last_of_Us_Part_I) (wiki, link)

## Hades II (`steam-1145350`)

Hades II: weapon aspects and boon builds, Fear, bosses and update notes.

- **Primary:** Weapon & Boon Builds · Boss Guides · Fear & Challenges · Secrets & Story
- **Secondary:** Updates
- **Community terms:** boon, aspect, Fear, Arcana, run
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Hades II wiki](https://hades.fandom.com/wiki/Hades_II) (wiki, link)

## Manor Lords (`steam-1363080`)

Manor Lords: village layouts, economy and food chains, army and patch updates during early access.

- **Primary:** Village Layouts · Economy & Food · Army & Battles · Updates
- **Community terms:** burgage, regional wealth, approval, retinue
- **Notification-worthy:** updates
- **Trusted sources:** [Manor Lords wiki](https://manorlords.wiki.gg) (wiki, link)

## Frostpunk 2 (`steam-1601580`)

Frostpunk 2: district layouts, faction politics, resource management and updates.

- **Primary:** City Strategy · Factions & Council · Resources & Heat · Updates
- **Community terms:** districts, council, heatstamps, Frostland
- **Behaviour:** spoiler protection on
- **Notification-worthy:** updates
- **Trusted sources:** [Frostpunk wiki](https://frostpunk.fandom.com/wiki/Frostpunk_Wiki) (wiki, link)

## Last Epoch (`steam-899770`)

Last Epoch: cycle builds, loot filters, crafting/LP, monolith and dungeon farming.

- **Primary:** Best Builds · Monolith & Farming · Crafting & LP · Cycle & Patch Notes
- **Secondary:** Pinnacle Bosses
- **Optional filters:** class
- **Community terms:** cycle, LP, monolith, corruption, CoF, MG, loot filter
- **Notification-worthy:** patch
- **Trusted sources:** [Last Epoch news](https://forum.lastepoch.com/c/announcements) (official, link); [Maxroll Last Epoch](https://maxroll.gg/last-epoch) (specialist, link); [Last Epoch Tools](https://www.lastepochtools.com) (database, link)

## Grim Dawn (`steam-219990`)

Grim Dawn: two-class builds, gear sets, farming, Shattered Realm/Crucible and the expansion roadmap.

- **Primary:** Best Builds · Farming · Updates & Expansion · Leveling & Tips
- **Optional filters:** class
- **Community terms:** masteries, devotion, SR, Crucible, nemesis
- **Behaviour:** evergreen (established guides lead when nothing is new)
- **Notification-worthy:** updates
- **Trusted sources:** [Grim Dawn forums](https://forums.crateentertainment.com/c/grim-dawn/) (official, link); [Grim Tools](https://www.grimtools.com) (database, link)

## Titanfall 2 (`steam-1237970`)

Story campaign plus a cult multiplayer: movement tech, pilot loadouts, Northstar mods and community servers.

- **Primary:** Pilot & Titan Loadouts · Movement Tech · Mods (Northstar) · Campaign
- **Community terms:** wallrun, slide hop, Northstar, Attrition, Frontier Defense
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Trusted sources:** [Northstar](https://northstar.tf) (community, link); [Titanfall wiki](https://titanfall.fandom.com/wiki/Titanfall_Wiki) (wiki, link)

## Squad (`steam-393380`)

Large-scale teamwork shooter: squad lead play, FOBs, roles and map control.

- **Primary:** Updates · Roles & Kits · Maps & Tactics · Teamwork & Tips
- **Secondary:** Mods & Servers
- **Community terms:** squad lead, FOB, garrison, rally, comms
- **Notification-worthy:** updates
- **Trusted sources:** [Squad wiki](https://squad.fandom.com/wiki/Squad_Wiki) (wiki, link); [Squad Maps](https://squadmaps.com) (specialist, link)

## Hell Let Loose (`steam-686810`)

WW2 50v50 with garrisons and roles: commander play, roles, maps and updates.

- **Primary:** Updates · Roles & Kits · Maps & Tactics · Teamwork & Tips
- **Secondary:** Mods & Servers
- **Community terms:** squad lead, FOB, garrison, rally, comms
- **Notification-worthy:** updates
- **Trusted sources:** [Hell Let Loose wiki](https://hellletloose.fandom.com/wiki/Hell_Let_Loose_Wiki) (wiki, link)

## Insurgency: Sandstorm (`steam-581320`)

Hardcore tactical shooter: loadout points, maps, co-op and mods.

- **Primary:** Updates · Roles & Kits · Maps & Tactics · Teamwork & Tips
- **Secondary:** Mods & Servers
- **Community terms:** squad lead, FOB, garrison, rally, comms
- **Notification-worthy:** updates
- **Trusted sources:** [Insurgency: Sandstorm wiki](https://insurgencysandstorm.fandom.com/wiki/Insurgency:_Sandstorm_Wiki) (wiki, link); [mod.io (Sandstorm)](https://mod.io/g/insurgencysandstorm) (community, link)

## Lies of P (`steam-1627720`)

Lies of P: builds (weapon assembly, P-Organ), boss guides, secrets and DLC.

- **Primary:** Builds & Weapon Assembly · Boss Guides · Secrets & Endings · Walkthrough & Guides
- **Secondary:** DLC & Updates
- **Community terms:** P-Organ, Legion Arm, Ergo, weapon assembly
- **Behaviour:** spoiler protection on; evergreen (established guides lead when nothing is new)
- **Notification-worthy:** dlc
- **Trusted sources:** [Fextralife Lies of P wiki](https://liesofp.wiki.fextralife.com) (wiki, link)

## Warhammer 40,000: Space Marine 2 (`steam-2183900`)

Space Marine 2: class builds and perks, Operations on Lethal/Absolute, weapon tiers, and season updates.

- **Primary:** Class Builds & Perks · Weapon Tiers · Operations & Difficulty · Patches & Seasons
- **Secondary:** Events
- **Optional filters:** class
- **Community terms:** Lethal, Absolute, perks, prestige, Siege mode
- **Notification-worthy:** patch
- **Trusted sources:** [Space Marine 2 news](https://www.focus-entmt.com/en/games/warhammer-40000-space-marine-2) (official, link); [Space Marine 2 wiki](https://spacemarine2.wiki.gg) (wiki, link)

## Escape from Tarkov (`steam-3932890`)

Hardcore extraction shooter: ammo penetration, gear tiers, loot routes, quests (tasks) and wipes define every raid.

- **Primary:** Ammo & Gear · Loot Routes & Money · Quest Guides · Patches & Wipes · Survival Tips
- **Secondary:** Hideout & Crafts
- **Modes (not mixed):** PvP, PvE
- **Community terms:** PMC, Scav, flea, wipe, Kappa, pen, extract, hideout, tasks
- **Notification-worthy:** patch
- **Trusted sources:** [Escape from Tarkov news](https://www.escapefromtarkov.com/news) (official, link); [Tarkov.dev](https://tarkov.dev) (database, link); [Escape from Tarkov wiki](https://escapefromtarkov.fandom.com/wiki/Escape_from_Tarkov_Wiki) (wiki, link); [Tarkov Market](https://tarkov-market.com) (stats, link)
- **Visual assets:** Item icons: Battlestate permission needed.
- **Limits:** Ammo tables and flea prices are link-out (tarkov.dev has a public API; use would need approval).

## ARC Raiders (`steam-1808500`)

Co-op extraction shooter against machines and other raiders: gear, profitable loot, resource spots, progression and updates.

- **Primary:** Profitable Loot & Farming · Best Weapons & Gear · Progression & Quests · Updates & Patches · Maps & Locations
- **Secondary:** Events
- **Community terms:** raider, ARC, Speranza, expedition, workshop, loot value, extract
- **Notification-worthy:** updates
- **Trusted sources:** [ARC Raiders news](https://arcraiders.com/news) (official, link); [ARC Raiders wiki](https://arcraiders.wiki) (wiki, link); [MetaForge (ARC Raiders)](https://metaforge.app/arc-raiders) (database, link)

## Teamfight Tactics (`riot-tft`)

Riot's auto battler: comps, items and augments rotate every set and patch; players chase LP with reroll or fast-8 plans.

- **Primary:** Best Comps · Patch Changes · Items & Augments · New Set · Ranked Tips
- **Secondary:** TFT Esports
- **Community terms:** comp, augment, reroll, fast 8, econ, rolldown, LP, set
- **Notification-worthy:** patch
- **Trusted sources:** [TFT news](https://teamfighttactics.leagueoflegends.com/en-us/news/) (official, link); [tactics.tools](https://tactics.tools) (stats, link); [MetaTFT](https://www.metatft.com) (stats, link); [Mobalytics TFT](https://mobalytics.gg/tft) (specialist, link)
- **Visual assets:** Champion and item icons via Riot Data Dragon (TFT assets).
- **Limits:** Detection: TFT runs inside the League client; AFKed can't tell them apart without reading game files, so open TFT from My Games. Comp statistics are link-out.

## TEKKEN 8 (`steam-1778820`)

3D fighting game: character matchups, punishers, frame data and balance patches decide ranked climbs.

- **Primary:** Best Characters · Combos & Punishers · Matchups & Frame Data · Balance Patches · Tournaments
- **Optional filters:** character
- **Community terms:** frame data, punisher, heat, wall carry, rage art, Tekken King, TWT
- **Notification-worthy:** patch
- **Trusted sources:** [TEKKEN 8 news](https://tekken.com/news) (official, link); [Wavu Wank (stats)](https://wank.wavu.wiki) (stats, link); [Wavu wiki (frame data)](https://wavu.wiki) (wiki, link); [Liquipedia Fighting Games](https://liquipedia.net/fighters/Main_Page) (wiki, link)

## Street Fighter 6 (`steam-1364780`)

2D fighter with Modern and Classic controls: character picks, combos, Drive system tech and balance updates drive ranked.

- **Primary:** Best Characters · Combos & Tech · Matchups & Frame Data · Balance Updates · Tournaments
- **Secondary:** Modern vs Classic
- **Optional filters:** character, controls
- **Community terms:** Drive Rush, Drive Impact, Modern, Classic, oki, frame data, Master rank, CPT
- **Notification-worthy:** patch
- **Trusted sources:** [Street Fighter 6 news](https://www.streetfighter.com/6/news) (official, link); [SuperCombo wiki](https://wiki.supercombo.gg/w/Street_Fighter_6) (wiki, link); [Liquipedia Fighting Games](https://liquipedia.net/fighters/Main_Page) (wiki, link)

## iRacing (`steam-266410`)

Subscription motorsport sim: weekly race schedules, car setups, track guides and iRating/Safety Rating progress.

- **Primary:** Race Schedule · Car Setups · Track Guides · Builds & Updates · iRating & Safety
- **Secondary:** Wheels & Rigs
- **Community terms:** iRating, Safety Rating, license, split, setup, baseline, special event
- **Notification-worthy:** updates, schedule
- **Trusted sources:** [iRacing news](https://www.iracing.com/news/) (official, link); [iRacing season schedule](https://www.iracing.com/season-schedules/) (official, link); [iRacing forums](https://forums.iracing.com) (community, link)
- **Limits:** Car setups are member-shared; AFKed links out.
