# Content Source Register

Every source AFKed fetches must be listed here with its terms **before** it ships. "Commercially permitted" means the source's published terms allow a free, ad-supported (future) desktop app to retrieve and display the content to end users. This register is engineering due diligence, **not legal advice**; a lawyer should review it before public launch.

| Source | Status | Endpoint | What we display | Terms basis | Limits we apply |
|---|---|---|---|---|---|
| Steam News (official announcements) | ✅ Prototype | `api.steampowered.com/ISteamNews/GetNewsForApp/v2` (no key needed) | Title, ≤260-char cleaned excerpt, date, "Steam News · Official", link to original | Steam Web API Terms of Use (steamcommunity.com/dev/apiterms) allow implementing the API in an application and distributing Steam Data to end users for their personal use; must not degrade Steam, must not be used for unsolicited marketing; 100k calls/day applies per API key. | Official feed only; cache-first; ≤12 games per install; staggered with jitter; descriptive User-Agent. |
| Steam press feeds aggregated in the same API | ❌ Excluded | — | — | Third-party editorial content; publisher licences not established. | Filtered out (`feed_type != 1`). |
| Reddit | ❌ Excluded | — | — | API commercial use requires a paid agreement. | — |
| YouTube Data API (top videos, any creator) | ✅ Approved 2026-12-14 | `googleapis.com/youtube/v3` search + videos, called **only in CI** (`cmd/videosnap`), published as `afked.ai/data/top-videos.json` | Video title, channel, view count, date and thumbnail, unaltered, linked to YouTube | YouTube API Services Terms (free key, no billing; refresh at least every 30 days) | ≤95 searches/day (half the catalog per run); no key on players' PCs; app drops anything over 30 days old |
| Minecraft.net RSS (Mojang, official) | ✅ 2026-12-14 | `minecraft.net/en-us/feeds/community-content/rss` | Title, date, short excerpt, link | Publisher's own public feed (public-feeds approval, 2026-12-06) | Official feed only; same caps as other feeds |
| Hearthstone article list (Blizzard, official) | ✅ 2026-12-14 | `hearthstone.blizzard.com/en-us/api/blog/articleList` | Title, real publish time, summary, AFKed's condensed changes, link to news.blizzard.com | The same public posts as news.blizzard.com, from Blizzard's own site; replaces the undated news page | 12 newest, TTL as other feeds |
| Official patch/news RSS (source intel B1-06, 2026-12-14) | ✅ 2026-12-14 | Deadlock changelog (forums.playdeadlock.com), Rust (rust.facepunch.com/rss/news), Bungie (bungie.net Rss/NewsByCategory), Roblox DevForum announcements, SCS blog (ETS2/ATS), Lodestone topics (FFXIV) | Title, date, short excerpt, condensed changes, link | Developers' own public feeds (public-feeds approval, 2026-12-06) | Same caps as other feeds |
| Steam "patchnotes" tag (B1-02) | ✅ 2026-12-14 | GetNewsForApp `tags=patchnotes` for 21 apps whose tag is reliable | Same as Steam News | Steam Web API terms | One extra call per app per refresh |
| Twitch | ⏸ Not yet | — | — | Requires API keys; needs founder decision on credentials. | — |
| Wowhead, Icy Veins, Maxroll, game-specific sites | ⏸ Investigate | — | — | Brand spec §7 asks for these where permitted. Need written permission or published syndication terms per site. | — |
| Publisher RSS/official blogs (Riot, Blizzard, Epic, Mojang) | ⏸ Investigate | — | — | Per-publisher terms; many permit linking with headline, few explicitly permit commercial syndication. | — |
| Steam store header images (game branding) | ⏸ Investigate | Steam CDN | Game header art in overlay header | Store assets are publisher-owned; check Steamworks/store terms before use. | — |

## Founder decision — 2026-12-06 {#public-feeds}
The founder decided AFKed will use publicly available sources ("it's public info"), including Reddit, YouTube and gaming sites, contrary to the handoff's default of commercial permission first. Engineering advised that public availability is not a licence; the founder accepted the risk (rate limiting, blocks or takedown requests). Guardrails kept:
- **In-app reading (founder, 2026-12-07; supersedes the ≤260-char excerpt rule):**
  - AFKed condenses each source into its own facts and takeaways (no length limit).
  - Verbatim source text: at most 3 short sentences (≤200 chars each) per source, attributed.
  - Always the source's name, date and a link to the original. No full articles, no images copied.
- Publicly offered RSS/Atom feeds only; no scraping around blocks, logins or paywalls.
- Per-source kill switch (catalog `disabledSources`: `reddit`, `youtube`, each site ID) to honour any takedown request for all installs at once.
- Provenance chip on every card: OFFICIAL / COMMUNITY / PRESS / CREATOR.
- X/Twitter: deferred (requires a paid API). Discord: not feasible (bot access per server).

| Source | Status | What | Notes |
|---|---|---|---|
| Steam News | ✅ | Official announcements & patch notes | Valve API terms |
| Wowhead news RSS | ✅ (founder decision) | WoW news, PTR, hotfix and guide coverage | RSS 2.0 with teasers (verified 2026-12-06) |
| Reddit (per-game subreddit, top of week, public RSS) | ✅ (founder decision) | Community discussions, discoveries, clips | Reddit's terms restrict commercial use without agreement: highest takedown risk |
| YouTube official channel feeds | ✅ (founder decision) | Latest official videos | Public channel RSS; usernames to be verified by self-test |
| PC Gamer, GameSpot, Polygon, Eurogamer, Rock Paper Shotgun, VG247, GamesRadar+, Dexerto, Dot Esports, IGN | ✅ (founder decision) | Press coverage, tier lists, guides, filtered per game | Public RSS; URLs to be verified by self-test |
| YouTube trending per game | ⏸ needs founder credential | Most-watched videos this week | Daily shared static snapshot via GitHub Action + free YouTube API key |
| Publisher websites (Blizzard patch notes etc.) | ⏳ next | Official patch notes not on Steam | HTML pages, needs per-publisher reader |
| X/Twitter | ⏸ later (paid API) | | |

## Machine-readable registry
Every row marked ✅ has an entry in `internal/sources/registry.go` (terms URL, date checked, allowed fields, attribution, TTL, daily cap). Any source can be switched off for all installs by listing its ID in the catalog's `disabledSources` (kill switch).

## Rules for adding a source
1. Record terms URL, date read, and the specific permission relied on.
2. Display only headline + short excerpt + attribution + link unless the licence allows more.
3. Respect rate limits; requests must come from the user's PC, cache-first, with jitter.
4. Label content type clearly: Official, Community, Rumor, Sponsored (brand spec §7).


## v0.8.0 source profiles (2026-12-06)

**Verified to return items** on 2026-12-06:
- Path of Exile news RSS
- Bungie news RSS
- FFXIV Lodestone Atom
- Wowhead news RSS
- Steam News

**Added but unverified until the self-test runs on a real PC:**
- Dot Esports and Dexerto per-game category feeds (21 and 14 games)
- CharlieIntel
- Warframe update-notes forum feed
- General sites: Game Rant, TheGamer, PCGamesN, Kotaku, Shacknews, Destructoid and PC Invasion

**Reddit** now uses the public listing JSON (`/top.json?t=week`), with RSS as the fallback.
- Fields used: title, link, score, comment count, flair, author flair (for developer responses), and a media flag.
- NSFW posts are dropped.
- Terms note: Reddit's Data API terms expect registered OAuth clients for commercial use. The founder decided public community info is in scope (2026-12-06). Before public launch, register an app (free) and switch to OAuth. Founder approval is needed for that credential.

**Not readable without new access** (see `docs/AUDIT-2026-12-06.md`):
- Discord servers
- X
- Blizzard, Riot and Epic news pages (HTML)
- Warcraft Logs (OAuth key)
- YouTube trending (API key)

## 2026-12-07: Phase 2 source additions (verified live in CI)
| Source | Status | Notes |
|---|---|---|
| Old School RuneScape news RSS (Jagex, official) | ✅ 10 items | `secure.runescape.com/m=news/latest_news.rss?oldschool=true` |
| Dexerto GTA category feed | ✅ | press, filtered by the cross-game gate |
| GamesRadar+ Fortnite tag feed (2026-12-31) | ✅ valid RSS 2.0, "Latest from GamesRadar+ in Fortnite", items Dec 7–18 | `gamesradar.com/feeds/tag/fortnite/`: the publisher's own per-tag feed of an already-approved press source (QA v0.95.2-RC4, founder 2026-12-31: "Fortnite sources: yes… only officially published feeds"). Press, filtered by the cross-game gate; attribution and link as for every press item. Dot Esports' 403 is not worked around. |
| Minecraft.net community-content RSS | ⏸ blocked | returns an HTML page to automated clients: needs a supported endpoint or permission |
| Facepunch Rust blog RSS | ⏸ blocked | `rust.facepunch.com/rss/blog` returned no items; Rust's official updates still arrive through Steam News |
| Reddit from CI | ⚠️ HTTP 429 from data-centre IPs | works from home PCs (founder's self-test). Commercial use still needs Reddit API approval before public release (ROADMAP) |

## 2026-12-07: Founder Cost Mandate (permanent)
| Source | Status | Notes |
|---|---|---|
| Reddit (all data: listings, RSS, comments, scores) | ❌ Off: link-out only | Mandate §9. Game-specific Reddit links are generated on the PC and open in the browser. `RedditDataAuthorized=false`; cached Reddit items are filtered. |
| All sources | Polite layer | Retry-After, Cache-Control/Expires, per-site circuit breaker, stale-cache fallback (`internal/sources/polite.go`). |
| Registry | `docs/COST-REGISTRY.md` | Every dependency with cost at 1k–10M users, billing exposure and approval status. |

## OpenDota (Meta V2, 2026-12-07)
- **What:** `/api/heroStats` for Dota 2. AFKed shows aggregate win rates and match counts for Divine and Immortal public matches, top 10 heroes, minimum 2,000 matches each.
- **How:** free public API, no key. One call per 12 hours per PC, cached on disk and refreshed in the background, so the launch never waits. Kill switch ID `opendota`.
- **Attribution:** "OpenDota", linked on the Meta tab.
- **Terms:** see `docs/SOURCE-VALIDATION.md`. Re-review before paid sponsorship.

## Steam store search (game identity, 2026-12-08)
- **What:** `store.steampowered.com/api/storesearch` returns the Steam app ID and store name for a game AFKed detected but doesn't recognise (bought on EA, Xbox, GOG…), and the results for "Which game is this?".
- **How:** called from the player's PC, never from our servers. One lookup per unknown game, exact-name matches only, kept in local state (`steamChecked`); unmatched names are retried after 30 days. The player's own searches on "Which game is this?" are on demand. Kill switch ID `steamsearch`.
- **Used for:** identity only. The game's news then comes from Steam News (already permitted) and its art from Steam's store CDN (already used).
- **Limits:** delisted games (e.g. Battlefield: Bad Company 2) return nothing; the player can still pick from AFKed's catalog.

## Site icons (Toolkit, 2026-12-11)

Toolkit rows and tools pinned to the minimized icon show each site's own icon. AFKed asks **only that site** (its home page's `<link rel="icon">`/apple-touch-icon, then `/apple-touch-icon.png`, `/favicon.ico`), never a third-party icon service. Icons are cached on disk (max 128 px) and retried at most daily on failure. Reddit hosts are excluded (link-out only). **Fallback (2026-12-11):** when the site itself refuses (bot protection, e.g. CurseForge), AFKed asks DuckDuckGo's public icon service (`icons.duckduckgo.com/ip3/<host>.ico`): free, no key, only the host name is sent. Remove `images.IconFallback` to drop it. Cost: $0; requests per user: about one per Toolkit site, once.

## Automatic refresh rules (founder, 2026-12-11)

Background refreshes only. **A game launch and the Refresh button read every source again** (founder, 2026-12-11), using conditional requests (an unchanged feed answers 304), and always respecting a site that asked AFKed to wait (Retry-After, 401/403/451); only a feed read in the same moment (within 30 s) is reused. AFKed looks for due sources every 10 minutes, only for the game being played; with no game running, automatic refreshes stop. Intervals (`sources.AutoEvery`, kept on disk in `refresh-schedule.json`, so restarts don't reset them; a per-install offset of up to 10% staggers PCs):

| Source | Interval |
|---|---|
| Official news, press, dedicated game sites, Steam News | 30 min (was 60; founder 2026-12-11) |
| Patch-note / hotfix feeds, and meta sites' news feeds (e.g. Wowhead news) | 30 min (was 2 h; founder 2026-12-11) |
| YouTube (official channels and creators), Reddit (off: link-out only), Twitch (no source) | 2 h |
| Event / reward feeds | 4 h |
| Wowhead guides, Icy Veins, meta and loadout sites, OpenDota | 6 h |
| Guide sites | 24 h |
| Settings pages | 48 h |
| Toolkit and Discord links | 7 days (verified in CI, shipped with the app; site icons fetched once) |

Only the game you're in refreshes automatically, never other games (founder, 2026-12-11). With no game running nothing refreshes; launching a game, opening one, or pressing refresh reads that game alone (`app:TestAutoRefreshOnlyTheGameYouAreIn`).

Retry-After is honoured (up to 24 h). A 401/403/451 answer pauses that site for 24 h and its automatic refreshes for 7 days. For background refreshes, Cache-Control freshness and each source's daily cap still apply and win when stricter; a player's refresh revalidates instead (conditional request). AFKed's own `afked-data` stays at 24 h (rebuilt weekly in CI).

## 2026-12-12: Blizzard Game Data API (WoW Retail talent trees)
| Source | Status | Notes |
|---|---|---|
| Blizzard Game Data API, `talent-tree` endpoints (`static-us` namespace) | ✅ 40 specs, 2,895 nodes (build 12.1.7) | CI only (`cmd/wowtalents`, run by `pages.yml` at each deploy and at least weekly). Players' PCs read `afked.ai/data/wow-talents.json`, never Blizzard. Founder's free Battle.net developer client; secrets `BLIZZARD_CLIENT_ID` / `BLIZZARD_CLIENT_SECRET` in GitHub Actions only. |

Blizzard Developer API Terms (read 2026-12-12) and how AFKed meets them:
- **Refresh within 30 days, keep no longer than 30 days (§2.18).** The file is built at each deploy (weekly at least) and never committed to git. The app refuses a copy older than 30 days and deletes it (`buildlab.RetailMaxAge`, `RetailStale`).
- **Credit Blizzard as the source, without implying endorsement (§2.13).** Every talent screen says "Talent data: Blizzard Entertainment (World of Warcraft Game Data API). Not affiliated with or endorsed by Blizzard."
- **Personal use through the app (§2.2(3)).** The data powers the in-app calculator only. The marketing site doesn't render it.
- **No advertising or promotion with the data (§2.8).** No sponsor placement on Build Lab screens that show Blizzard data, and no talent-calculator pictures on the marketing site. **Founder: re-check before any sponsorship near Build Lab.**
- **No premium versions or paywalls (§2.2(2)).** AFKed is free.
- **Rate limits (36,000/hour, §2.17).** About 55 calls per build, 60 ms apart.
- **Not covered:** game art and icons (§9 reserves everything not granted). The calculator draws its own node faces (initials) and uses no Blizzard images.
- **Classic-era and Forever:** the API has no talent-tree endpoints for them. The text-only Talent Calculator (save, compare and share talent strings) stays until there is a permitted source.

## 2026-12-12: WoW Forever talents and gear
- **Blizzard Game Data API, `static-forever-us`:** WoW Forever talent trees (9 classes, 27 trees, 467 talents). Same client, terms and handling as Retail: built in CI at each deploy, never committed, credited, and never older than 30 days in the app.
- **Warcraft Logs (existing source):** the weekly job also reads Forever raid zones (discovered from expansion 3001) for raid BiS. It keeps a frozen pre-raid snapshot from dungeon logs dated before 2026-12-09. Gear lists are published once a spec has at least 3 players, and the count is shown.
- **Wowhead (link-out only):** item links `https://www.wowhead.com/forever/item=ID`, plus a PvP gear search link. Nothing from Wowhead is fetched or copied.

### Bundled reference: Call of Duty launch weapon names (2026-12-14)
Weapon names only (facts, no text or art), bundled in `internal/buildlab/gunsmith.go` (`CoDLaunchWeapons`) so the Loadout weapon field can suggest every current gun. Nothing is fetched at runtime. Lists from Activision's launch posts:
- Modern Warfare 4 (current title, released 2026-10-23): https://www.callofduty.com/blog/2026/10/call-of-duty-modern-warfare-4-launch-multiplayer-operators-weapons-equipment-create-a-class
- Black Ops 7: https://www.callofduty.com/blog/2025/11/call-of-duty-black-ops-7-ready-for-launch-weapons-equipment
- Black Ops 6 / Warzone: https://www.callofduty.com/blog/2024/10/call-of-duty-black-ops-6-launch-comms-weapons-attachments-intel

## Approved 2026-12-15 by the founder: terms checks and outcome (2026-12-16, D29 "Coming up")
Free, link-out, each site's terms and rate limits respected, no paid APIs, verbatim text within the 3-short-sentence rule. All go through the existing `game-feeds` registry entry (catalog feeds, `sources.FeedFetcher`, page reader in `sources/page.go`, per-feed kill switch); no new fetch code. robots.txt and terms were read with WebFetch on 2026-12-15/16 (the dev container cannot reach these hosts directly).

| Source | robots.txt | Terms | Outcome |
|---|---|---|---|
| callofduty.com patch notes (`/patchnotes`) | `User-agent: *` / `Allow: /`, no crawl-delay | Activision Terms of Use §3 C.iii: no unauthorized third-party software that "mines" or collects information from the Product (the site is in the Product definition); §3 A: personal, non-commercial licence. Nothing names crawlers or robots.txt. | **Already in the catalog** as `cod-patchnotes` (added before this check). Nothing new added. **Founder decision 2026-12-15: keep on.** Kill switch `cod-patchnotes` stays available. |
| Path of Exile forum patch-note and hotfix threads | `/forum/view-forum/` and `/forum/view-thread/` not disallowed (only view-post, post-reply, new-thread, api, search…); no crawl-delay for `*` | GGG Terms of Use §7(3): no "automated software or 'bots' in relation to your access or use of the Website"; §7(6): no "data gathering and extraction tools or software to extract information from the Website". | **Skipped: the terms forbid it.** The forum has no feed, so reading it would be exactly the extraction §7 bans. PoE and PoE 2 keep the official news RSS (`poe-news`, public-feeds decision 2026-12-06). ⚠️ Founder: the same §7 wording arguably covers the RSS too; it stays as it was. |
| HoYoverse official news (Genshin Impact, Honkai: Star Rail) | Could not be read (genshin/hsr/www.hoyoverse.com robots.txt returned a client error to the checker) | Website terms not found; the only document reached (HoYoverse privacy policy, via Steam) has no rule on automated access. | **Skipped.** The news pages are a JavaScript app with no article links in the HTML and no RSS, so the existing page reader can't read them; the only route is HoYoverse's undocumented content API, which is a new adapter around the site, not a public feed. Robots.txt and terms unverified. Genshin keeps Dexerto; HSR has no feed yet. |
| Blizzard News: Diablo III (`news.blizzard.com/en-us/diablo3`) and WoW Classic (`/en-us/world-of-warcraft-classic`) | news.blizzard.com robots.txt could not be read (client error); blizzard.com robots.txt disallows only login/logout, navbar and placeholder URLs | Blizzard Website Terms of Use: no rule names crawlers, robots or scraping; the licence excludes downloading parts of the Site "other than page caching" and reproducing Materials beyond what's specified. AFKed shows its own condensed facts, ≤3 short attributed sentences and a link, like the WoW and Hearthstone Blizzard feeds already live. | **Added**: `blizzard-d3-news` (new Diablo III entry) and `blizzard-wowclassic-news` (WoW Classic entry and WoW's Classic edition), same page reader and link pattern as `blizzard-wow-news`, max 8, TTL and caps of `game-feeds`. Unverified until the self-test runs on a real PC (the news page may fill its list with JavaScript). **v0.95.0: `blizzard-wowclassic-news` removed.** The page answers HTTP 404 (9 of 9 in QA's Dec 28 log); Blizzard now posts Classic news on the World of Warcraft news page. WoW Classic keeps Wowhead (Classic). |
| Diablo III catalog entry | n/a | n/a | **Added** `bnet-diablo3` (Battle.net; `Diablo III64.exe`, `Diablo III.exe`), with an intelligence profile and a site page from `cmd/siteexport`. |


**Founder decision (2026-12-15, 22:34 CT):** the existing CoD patch-notes feed (`cod-patchnotes`) and the Path of Exile news RSS stay on. Each keeps its kill switch.

## Epic's Fortnite news (founder approval 2026-12-16)
- **Terms:** fortnite.com/robots.txt has one group for all crawlers. It disallows only /id/, /login/, /search/, /competitive/search* and tag/creator-code queries, so /news is allowed, with no crawl-delay. Epic's website Terms of Service (legal.epicgames.com/epicgames/tos) have no clause on crawlers or scraping; §4's "bot software" is about gameplay. The terms grant no reuse right either, so AFKed keeps to its rule: title, date and ≤3 short sentences, attributed, linked.
- **Status:** the feed `epic-fortnite-news` (https://www.fortnite.com/news) was already in the catalog. On the founder's PC it has answered **HTTP 403 on every fetch since Dec 14** (afked.log). AFKed doesn't work around a refusal, so nothing new is fetched from it.
- **What carries Epic's word instead:** Fortnite's own YouTube channel, already an approved source (role official). Coming up now reads the developer's own channel ("December 17 🚨 Doctor Doom lands in Fortnite Reload" shows as "Doctor Doom · Thu Dec 17 · tomorrow").
- **Not inferred:** Winterfest has no official date in any approved source in the cache, so it isn't shown.

| Blizzard News: Diablo IV (`news.blizzard.com/en-us/diablo4`) | as Diablo III above | as Diablo III above | **Added 2026-12-16** (`blizzard-d4-news`, founder-approved Blizzard News): fills Diablo IV's Season & Events with Blizzard's own season posts (QA v0.93.5 B117: "D4 Season & Events shows Season 16"). Same reader and link pattern as `blizzard-d3-news`, max 8. |
| Blizzard's World of Warcraft site news (`worldofwarcraft.blizzard.com/en-us/news`) | robots.txt blocks only the regional `/login` paths; news is allowed | Blizzard Website Terms of Use, as for Blizzard News above. AFKed shows its own condensed facts, ≤3 short attributed sentences and a link. | **Added 2026-12-16** (`blizzard-wow-site`, founder-approved 12:24 PM: "Add the wow calendar as a source too"). Carries posts news.blizzard.com's WoW page doesn't, such as "The Festive Feast of Winter Veil Fun Has Begun!" (When: December 15 – January 2), which fills Retail WoW's Coming up and Weekly Reset. Same page reader, link pattern `^/(en-xx/)?news/[0-9]+`, max 8. WoW Forever stories still route by the edition's include words, so Retail's holiday dates are never shown as Forever's. Blizzard's own event calendar is in-game only (no public web page): AFKed can't read it (no game-file inspection, no sign-in). |
| Blizzard News: Overwatch 2 (`news.blizzard.com/en-us/overwatch`) | as Diablo III above | as Diablo III above | **Added 2026-12-16** (`blizzard-ow2-news`, founder-approved Blizzard News) for the top-30 coverage push (QA v0.93.9 §2): Overwatch 2's own patch notes and events. Same reader and link pattern as `blizzard-d4-news`, max 8. |
| Grand Theft Auto VI (`rockstar-gta6`, console only) | Dexerto's GTA feed (already approved for GTA V), Rockstar's YouTube channel | as for GTA V | **Added 2026-12-16** (QA v0.93.9 §2, #1 on Twitch). Not on PC, so it opens from search only; no patch feed yet, said so on top. |
| Oblivion Remastered: Bethesda's YouTube channel (`@BethesdaSoftworks`) | YouTube Data API (approved) | YouTube terms, as for every channel | **Added 2026-12-16**: Watch had no channel for Oblivion (QA §4: empty list). **v0.95.0:** the handle answered HTTP 404 (20 in QA's Dec 28 log) and the YouTube Data API never resolved it (`data/yt-channels.json`); now `@Bethesda`, which the API resolves to Bethesda Softworks (UCvZHe-SP3xC7DdOk4Ri8QBw). |
| PUBG: BATTLEGROUNDS official news (`pubg.com/en/news`, KRAFTON) | robots.txt: `Allow: /` | KRAFTON's website terms (checked 2026-12-16): no clause on automated reading of public pages; AFKed shows condensed facts, ≤3 short attributed sentences and a link. | **Added 2026-12-16** (`krafton-pubg-news`, founder-approved 5:02 PM: "Try those please - we don't want to violate api but need to get them"). The list is in the page's own data (Nuxt: postId, title, createdAt); articles at `/en/news/<postId>`, opened for patch notes. No API is used. |
| Rocket League official news (`rocketleague.com/en/news`, Psyonix/Epic) | robots.txt disallows only `/api/`, sign-in, profile, match history and search; `/news` is allowed | Epic's website terms (checked 2026-12-16): no clause on automated reading of public pages. Same text rule. | **Added 2026-12-16** (`psyonix-rl-news`). Plain article links `/news/<slug>`; dates from the list ("Dec 14, 2026") and the article's `publicationDate`. The `/api/` path is never used. |
| Rainbow Six Siege official news (`ubisoft.com/en-us/game/rainbow-six/siege/news-updates`) | robots.txt allows it | Ubisoft's Terms of Use (checked 2026-12-16): no scraping "at scale" (§7.3.6), no reproducing content without permission (§9), no use as AI input (§1.3). | **Added 2026-12-16, headlines only** (`ubisoft-r6-news`, `titlesOnly`): AFKed reads the list's headline, date and link and never opens or reproduces the articles, so Siege shows its real latest patch (Y11S4.1, Dec 15) and links to Ubisoft for the notes. Opening the articles for named changes needs Ubisoft's permission (founder decision). |

## v0.95.0 changes (2026-12-28, no new source)
| Source | Change | Why |
|---|---|---|
| Every RSS/Atom feed (`internal/sources/feed.go`) | A feed past the 4 MB read cap keeps its whole items before the cap instead of failing | PC Gamer's full-text RSS passed 4 MB: 109 of 109 checks in QA's Dec 28 log failed with "request body too large", so no game got PC Gamer news. Same cap, same requests, no extra traffic. |
| Dead by Daylight: YouTube `@DeadbyDaylight` | Removed from the official channel list | HTTP 404 (23 in QA's log); the YouTube Data API never resolved it. Watch's search still covers the game. Re-add once the official channel's handle or ID is confirmed. |
| Oblivion Remastered: `@BethesdaSoftworks` → `@Bethesda` | Moved handle | See the row above. |
| WoW Classic: `blizzard-wowclassic-news` | Removed | See the Blizzard row above. |
| Fortnite (Epic) `fortnite.com/news` | Unchanged; still HTTP 403 (33 in QA's log), behind the guard's backoff | Fortnite reads approved press (Dexerto, PC Gamer and the general news sites). Epic's status page, Mojang's launcher notes and Hello Games' release log stay unused (decision 2026-12-28). |
