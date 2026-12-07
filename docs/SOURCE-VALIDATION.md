# Meta Intelligence V2: source validation report

Spec: `docs/spec/meta-intelligence-v2.html` §07. The handoff's registry lists **candidate** domains from earlier research, not verified integrations. This file records, per candidate, whether AFKed may use it, how, and why. A source goes live only when it is in `internal/sources/registry.go` and `docs/SOURCES.md`.

**Rules for every source:** permitted retrieval only (public API, RSS/Atom or official static data). No scraping of pages, no getting around rate limits or paywalls, no paid tiers. Attribution and a link on everything shown. A per-source kill switch is set in the catalog (`disabledSources`).

**Status key**
- ✅ **live:** in the registry and shipping.
- 🟡 **candidate-ok:** a permitted channel exists. Next: build the adapter.
- 🔐 **needs founder:** needs a developer key or account (credentials) or a commercial agreement.
- ⛔ **not permitted:** no public API or feed; the site's content is proprietary, so it would mean scraping. Link-out only, at most.
- 🔎 **unverified:** terms not yet checked.

## Live
| Source | Games | Channel | Evidence type | Cost / limits | Status |
|---|---|---|---|---|---|
| Steam News | all Steam games | Steam Web API (news) | official patch facts | $0; TTL 20 min | ✅ (since v0.1) |
| Wowhead, Dexerto, Dot Esports, HLTV, PC Gamer… | per catalog | public RSS/Atom | expert / press | $0; TTL 30 min | ✅ |
| **OpenDota** `/api/heroStats` | Dota 2 | free public API, no key | statistical (Divine & Immortal public matches, min 2,000 matches per hero) | $0; free tier about 2,000 calls/day and 60/min per caller; AFKed makes 1 call per 12 h per PC, cached, launch never waits | ✅ v0.25.0. **Re-review the terms before any paid sponsorship goes live:** third-party summaries mention paid plans "for commercial use". |

## Next adapters (permitted channels exist)
| Source | Games | Channel | Notes | Status |
|---|---|---|---|---|
| Riot Data Dragon (`ddragon.leagueoflegends.com`) | League of Legends | official static JSON + images, no key | Official champion, item and rune names and icons, for entity normalisation and asset records. Riot's developer policy applies to use of its assets. | 🟡 next: assets |
| aoe2world / aoe4world | Age of Empires II / IV | public JSON API | civ win rates by rating bracket | 🟡 (games not yet in the catalog) |
| tarkov.dev | Escape from Tarkov | open GraphQL API | items, prices, ammo | 🟡 (game not yet in the catalog) |
| warframe.market | Warframe | public API | market prices (economy) | 🟡 |
| poe.ninja | Path of Exile 1/2 | public JSON used by community tools | build and economy statistics; check terms and rate etiquette first | 🔎 |
| wiki.gg / Fandom wikis (Terraria, Valheim, Palworld, Helldivers…) | evergreen | MediaWiki API (CC BY-SA content) | Reference facts with attribution. Never copy full pages (text rule). | 🟡 |
| OSRS Wiki (`prices.runescape.wiki`) | OSRS | official real-time prices API (asks for a descriptive User-Agent) | GE prices | 🟡 |

## Need founder approval (credentials or agreements)
| Source | Why |
|---|---|
| Riot API (match data: LoL/Valorant stats) | Needs a Riot developer key and a registered product (account and credentials). |
| Blizzard Battle.net API (WoW, Overwatch, Diablo) | OAuth client credentials. |
| Bungie API (Destiny 2; light.gg-style data) | API key and app registration. |
| Raider.IO API | Third-party summaries (2026-12-07): free for non-commercial personal use; **commercial use needs Raider.IO's prior authorization**, and AFKed plans sponsorship. Talent data is per character profile (many calls per spec). Needs an agreement: founder. |
| Warcraft Logs API | Free account and OAuth client (founder). Best source for statistical talent builds per spec and boss (Retail and Classic). |
| tracker.gg (TRN) | API key and an application with terms. |
| HSReplay, 17lands, Untapped | Data products with their own terms or premium tiers. |

## Not permitted (link-out only, or not at all)
u.gg, op.gg, mobalytics.gg, lolalytics, maxroll.gg, icy-veins, metabot.gg, game8, gamewith, codmunity.gg, warzoneloadout.games, wzhub.gg, blitz.gg, vlr.gg, overbuff, rivalsmeta, sym.gg, siege.gg, fortnite.gg, fortnitetracker, d4builds, mobafire, dotabuff, dota2protracker, metatft, tactics.tools, futbin, fut.gg, prydwen.gg and the other guide and tier-list sites in §07.

None of these offers a public API or feed for its rankings. Their builds and tier lists are their own editorial or statistical product (§09: "do not reproduce proprietary guides without permission"). AFKed can still surface their **public RSS posts** where they have them (already the case for some sites in the catalog), condensed and attributed, and link to them. Using their data directly would need a partnership, which is a founder decision.

## Assets (§04)
| Asset source | Status |
|---|---|
| Steam store art (header, hero, logo) | ✅ (existing; publisher marketing assets via Steam) |
| Riot Data Dragon icons | 🟡 next. Official CDN; record the rights per Riot policy. |
| Valve Dota 2 hero portraits (Steam CDN) | 🔎 rights review pending. Not shown until reviewed. |
| Weapon and attachment renders (COD, Battlefield…) | ⛔ no permitted source found. Names only, no generated stand-ins. |

## WoW talent builds (founder question, 2026-12-07)
- **Probe** (`probe/wow`): the Wowhead and Dexerto news feeds and 11 WoW creators' recent video descriptions contain **0** talent import strings. AFKed now extracts them anyway (`sources.ExtractTalents`), so any permitted source that publishes them gets a build card with Copy build.
- **Real talent builds need:** Warcraft Logs (free account, founder), the Blizzard API for trees and icons (free developer account, founder), or a Raider.IO agreement.
- **WoW Forever:** these sources cover Retail and Classic only. Forever needs its own server-specific source; no Retail fallback (§05).

## Warcraft Logs: live probe (2026-12-07, founder created the client; secrets WCL_CLIENT_ID / WCL_CLIENT_SECRET live only in GitHub Actions)
- **Access:** client-credentials token OK. 1,000 points per hour; a full probe used about 27.
- **Hosts:** www (Retail: Midnight M+ Season 2 and raids), classic (MoP), fresh (TBC), vanilla, sod: all answer. **forever.warcraftlogs.com has a website but its `/api/v2/client` returns 404**, so there's no public API for WoW Forever yet. Ask Warcraft Logs, or wait. No Retail fallback.
- **Talent data:** `characterRankings` has no talents. `reportData.report.playerDetails(includeCombatantInfo:true)` returns each player's `talentTree` (talent entry ID, rank, node ID) plus gear. `gameData.ability(id)` gives spell names and icons.
- **Missing for "Copy build":** turning a `talentTree` into the in-game import string, and naming each talent, needs the spec's official talent-tree layout from the **Blizzard Game Data API** (the Battle.net client the founder hasn't created yet; it needs the Battle.net Authenticator).
- **Terms:** RPGLogs API terms say commercial use (advertising, subscriptions) needs their approval by email. AFKed is free with no ads today. **Email RPGLogs before any sponsorship goes live** (COST-REGISTRY note).
- **Plan:** a weekly CI job takes the top ~50 rankings per spec in the current M+ season and raid, reads each fight's talentTree, groups identical builds, and keeps the most common (with share and sample size: "By the numbers"). With the Blizzard tree data it encodes the import string and names the key talents. The output is a static JSON on afked.ai; players' PCs never call Warcraft Logs.

## Validation log
- 2026-12-07: OpenDota added. Parser tests cover the bracket maths, the minimum sample, a format change (error, not empty data) and the kill switch. A live check runs in CI through `validate.BuildFor` (the capture workflow).
