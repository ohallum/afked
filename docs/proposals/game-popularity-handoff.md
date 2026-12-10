CLAUDE HANDOFF / 10 DECEMBER 2026

# Objective

Use current PC gaming activity to prioritize game-specific intelligence,
resources, creator coverage and Discover Games. Support all detectable
games, not just the largest titles.

# Steam reference snapshot

Illustrative figures carried forward from the prior discussion (reported
as December 10, 2026); re-fetch and validate before use. These are
concurrent players, not unique daily active users.

| Game             | Online    | Daily peak |
|------------------|-----------|------------|
| Counter-Strike 2 | 1,034,250 | 1,140,053  |
| Dota 2           | 858,295   | 882,344    |
| ROB RUN          | 372,645   | 398,429    |
| PUBG             | 342,669   | 872,265    |
| Bongo Cat        | 204,202   | 213,063    |
| Team Fortress 2  | 115,671   | 120,099    |
| Warframe         | 107,517   | 163,823    |
| Rust             | 107,165   | 107,165    |
| Apex Legends     | 87,273    | 220,937    |
| AION 2           | 77,370    | 91,257     |
| GTA V Legacy     | 68,943    | 71,878     |
| GTA V Enhanced   | 66,621    | 102,432    |
| War Thunder      | 65,596    | 75,130     |
| Limbus Company   | 65,084    | 117,823    |
| Call of Duty     | 64,670    | 77,649     |

Reference: https://store.steampowered.com/stats/stats/ \|
https://steamdb.info/charts/

Implementation direction

# Cover the entire PC ecosystem

Do not equate Steam with the PC market. Include Riot (League of Legends,
Valorant), Epic (Fortnite, Rocket League), Battle.net (World of
Warcraft, Diablo IV, Overwatch), Roblox, Minecraft, Escape from Tarkov,
Old School RuneScape and Genshin Impact. Add other launchers and games
as discovered.

# Popularity and ranking rules

- Keep live concurrent players, 24-hour peak, unique DAU and
  cross-platform estimates as separate metrics. Never label concurrency
  as DAU.

- Use official publisher or platform data first. SteamDB is a reference;
  verify permitted access before integrating. Do not invent non-Steam
  player counts or a unified global rank.

- Store game ID, launcher, metric type, value, platform scope, source
  URL, observation time and confidence. Show unavailable values as
  unavailable.

- Group editions and launcher aliases for discovery without
  double-counting audiences. Filter idle utilities and non-game
  applications from editorial recommendations.

# AFKed priority coverage

First wave: League of Legends, Fortnite, CS2, Valorant, World of
Warcraft, Call of Duty, Minecraft, PUBG, Dota 2, Roblox, GTA/FiveM, Apex
Legends, Rust, Marvel Rivals and Rainbow Six Siege. This is an editorial
priority list, not a measured DAU ranking.

# Build requirements

- In Discover Games, show Most Played on Steam and a separate Popular
  Across PC section with clear metric labels and timestamps.

- Use permitted public sources, local caching and bounded refreshes; no
  paid APIs, new server database or per-user infrastructure costs. Do
  not bypass access restrictions.

- Keep existing game detection, briefs, resources and creator favorites
  intact. Popularity must not override relevance to the currently
  launched game.

- Test missing data, stale cache, duplicate editions, offline operation
  and non-Steam games. Return changed files, source inventory, test
  results and any unresolved coverage gaps.
