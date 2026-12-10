# PC game popularity (founder handoff, 2026-12-10) — plan, not started

Source handoff: `game-popularity-handoff.md` (converted from the founder's docx).
Queued after v0.40.0. Nothing here is built yet.

## First read (cost and source rules)

- **Steam, Most Played:** Steam's own public Web API has keyless endpoints
  for most-played games and for one game's current players. Free, official,
  no account. Fetched by the existing weekly-style CI snapshot pattern (like
  `communities.json` / `top_creators.json`), so clients read a static file,
  with no per-user calls and no server. Must be added to
  `internal/sources/registry.go` + `docs/SOURCES.md` before use.
- **SteamDB:** reference only. No integration without written permission
  (its terms restrict automated access).
- **Steam stats web page:** not scraped; the API covers it.
- **Non-Steam (Riot, Epic, Battle.net, Roblox, Minecraft, Tarkov, OSRS,
  Genshin):** most publish no official live player counts. Where one exists
  (e.g. an official publisher figure), record it with its source, metric
  type, scope and date; everywhere else the value is shown as
  "unavailable". No estimates, no unified global rank (handoff rule).
- **Metrics kept separate:** concurrent now, 24-hour peak, DAU, cross-platform.
  Concurrency is never labelled DAU.
- **Discover Games:** "Most played on Steam" (measured, timestamped) and a
  separate "Popular across PC" (editorial priority list, labelled as such).
- **Relevance first:** popularity only orders Discover Games and coverage
  priority; it never outranks the game being played.

## Open questions for the founder

None blocking. Cost: $0 (official free endpoints, CI snapshot, local cache).
