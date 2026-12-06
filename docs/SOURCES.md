# Content Source Register

Every source AFKed fetches must be listed here with its terms **before** it ships. "Commercially permitted" means the source's published terms allow a free, ad-supported (future) desktop app to retrieve and display the content to end users. This register is engineering due diligence, **not legal advice**; a lawyer should review it before public launch.

| Source | Status | Endpoint | What we display | Terms basis | Limits we apply |
|---|---|---|---|---|---|
| Steam News (official announcements) | ✅ Prototype | `api.steampowered.com/ISteamNews/GetNewsForApp/v2` (no key needed) | Title, ≤260-char cleaned excerpt, date, "Steam News · Official", link to original | Steam Web API Terms of Use (steamcommunity.com/dev/apiterms) allow implementing the API in an application and distributing Steam Data to end users for their personal use; must not degrade Steam, must not be used for unsolicited marketing; 100k calls/day applies per API key. | Official feed only; cache-first; ≤12 games per install; staggered with jitter; descriptive User-Agent. |
| Steam press feeds aggregated in the same API | ❌ Excluded | — | — | Third-party editorial content; publisher licences not established. | Filtered out (`feed_type != 1`). |
| Reddit | ❌ Excluded | — | — | API commercial use requires a paid agreement. | — |
| YouTube / Twitch | ⏸ Not yet | — | — | Requires API keys and per-developer quota; needs founder decision on credentials. | — |
| Wowhead, Icy Veins, Maxroll, game-specific sites | ⏸ Investigate | — | — | Brand spec §7 asks for these where permitted. Need written permission or published syndication terms per site. | — |
| Publisher RSS/official blogs (Riot, Blizzard, Epic, Mojang) | ⏸ Investigate | — | — | Per-publisher terms; many permit linking with headline, few explicitly permit commercial syndication. | — |
| Steam store header images (game branding) | ⏸ Investigate | Steam CDN | Game header art in overlay header | Store assets are publisher-owned; check Steamworks/store terms before use. | — |

## Machine-readable registry
Every row marked ✅ has an entry in `internal/sources/registry.go` (terms URL, date checked, allowed fields, attribution, TTL, daily cap). Any source can be switched off for all installs by listing its ID in the catalog's `disabledSources` (kill switch).

## Rules for adding a source
1. Record terms URL, date read, and the specific permission relied on.
2. Display only headline + short excerpt + attribution + link unless the licence allows more.
3. Respect rate limits; requests must come from the user's PC, cache-first, with jitter.
4. Label content type clearly: Official, Community, Rumor, Sponsored (brand spec §7).
