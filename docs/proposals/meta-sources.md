# Meta sources (content plan S1): decision list for Obie

Status: **needs founder approval** (2026-12-14). Under our rules, Meta can only use sources whose terms allow reuse in AFKed ("commercially permitted sources only"; no scraping around limits). I checked each provider the 70+ plan names.

## One question first: is AFKed "commercial"?
- AFKed is free, with no ads, but the sponsored slot exists.
- Several free APIs allow non-commercial use and ask for approval for commercial use: Warcraft Logs (RPGLogs), Raider.IO, Liquipedia's LPDB.
- **Recommendation:** treat AFKed as commercial and ask each provider for written permission. It's free to ask, and it protects the brand.
- Note that Warcraft Logs, which feeds WoW Forever's Meta today, says commercial use needs their approval. **I recommend emailing them now.**

## A. Open and free: ready to use once you approve
| Source | Games | What Meta would show | Terms |
|---|---|---|---|
| deadlock-api.com | Deadlock | Hero win/pick rates by rank, patch-stamped | Every endpoint free; free API keys; no paywall. Credit "Data: Deadlock API (not endorsed by Valve)" |
| tarkov.dev API | Escape from Tarkov | Ammo/armor tiers, flea movers | Free, open source, community GraphQL API built for creators. Needs a health check (it was down during the source-intel test) |
| OpenDota | Dota 2 | Hero win rates (in use) | Already approved |
| Blizzard Game Data API | WoW | Talents (in use) | Already approved |
| Riot Data Dragon | LoL/TFT | Champion data (in use) | Already approved |

## B. Possible with permission or a free registration (you send one email or sign up)
| Source | Games | Ask |
|---|---|---|
| Warcraft Logs (RPGLogs API) | WoW, WoW Forever, Classic, FFXIV | Commercial-use approval by email. **Already in use: ask now** |
| Raider.IO API | WoW retail (M+ affixes, B1-08; spec popularity) | Free for non-commercial use; commercial needs authorization |
| Liquipedia API / LPDB | Esports results (B1-09) | API terms: custom User-Agent, 1 request/2 s, CC-BY-SA attribution; LPDB access on request |
| Riot API (production key) | LoL, TFT, VALORANT stats | Free key, but the app needs Riot's approval; a free tier for players is required |
| poe.ninja | PoE2 builds | The API exists to run their site and only the economy endpoints are supported, so builds need their OK |
| Apex Legends Status API | Apex (B1-10) | Free key per project |

## C. No public API: would need scraping, so not allowed
U.GG, METAsrc, op.gg, Mobalytics, Tracker.gg, Blitz, HSReplay, HSGuru, FUTBIN, FUT.GG, wzstats, Game8, Prydwen, Overbuff, MetaTFT, tactics.tools, Maxroll, Icy Veins, Fextralife, dlockpedia, deadby.me, RustLabs.
- These stay **link-outs** ("See the tier list on …").
- The only alternative is a partnership. Some (Mobalytics, Blitz, Maxroll) run partner programs: a business decision for you.

## D. Meanwhile, without new sources
- Meta shows **patch movers with subjects** from the official notes, the same thing that already lifts Hunt, TW:WH3, Squad and Factorio.
- Where there are none, Meta shows one honest "No meta source yet" line plus the link-outs. It never shows an off-topic article (the relevance filter is next).

## Decisions needed
1. Approve section A (deadlock-api, tarkov.dev).
2. Should I draft the permission emails for Warcraft Logs, Raider.IO, poe.ninja and Liquipedia (LPDB)? You'd send them.
3. Register the Riot production key and the Apex key (credentials, yours to create)?
