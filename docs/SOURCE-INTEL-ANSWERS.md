# Answers to the source-intel questions (Q-01 to Q-14), Dec 14, 2026

Answered from the repo (`ohallum/afked`, main at v0.89.0 + later commits) and the founder's `%LOCALAPPDATA%\AFKed`.

## Q-01. Where the registries live
| Registry | File |
|---|---|
| Game catalog (games, feeds, creators, subreddits, editions, aliases, `newsSites`, `disabledSources`) | `internal/catalog/catalog.json` |
| Per-game Meta packs ("profiles": topics, pins, sources, limits) | `internal/catalog/profiles.json` |
| Resources registry | `internal/resources/registry.json` |
| Source terms registry (what each source may supply) | `internal/sources/registry.go` + `docs/SOURCES.md` |
| Communities / Discord | `internal/catalog/communities.json`, `discord_candidates.json` |

- **The exe-embedded copies you extracted were v0.86/0.87.** Since then (v0.89.0, Dec 14) the catalog has changed:
  - FC moved to 4080220.
  - Hearthstone reads the Blizzard article list.
  - Minecraft.net RSS was added.
  - Creator handles were added.
  - CoD's title pins now include CDL.
- **Server-side data the client reads:**
  - `afked.ai/data/wow-builds.json` (weekly, Warcraft Logs, CI).
  - `afked.ai/data/wow-talents*.json` (Blizzard Game Data API, built in CI on each deploy).
  - `afked.ai/data/top-videos.json` (YouTube Data API, CI every 4 h; new today).
- `afked-api.pages.dev/v1` is the **edge cache**. It exists behind an opt-in beta toggle ("Read news through AFKed's edge"), but publishing it is waiting on the founder (backlog P1-9: legal review per source, DNS, `EDGE_PUBLISH`). It is off by default.

## Q-02. Retrieval architecture
- **Today:** each client polls its feeds directly, staggered by the per-install salt in `refresh-schedule.json`.
- **Central today, CI only (GitHub Actions, free):** anything that needs a key or has a tight quota.
  - YouTube (`cmd/videosnap`, `cmd/creatorsnap`)
  - Warcraft Logs
  - Blizzard Game Data
  - Results are published as static JSON on afked.ai.
- **Batch 1 rule I'll follow:** keyed or rate-limited APIs are fetched **in CI and published as static JSON**. This covers Liquipedia, Raider.IO, Apex (if approved), the status pages, warframestat, the OSRS prices API, tarkov.dev and HD2. Clients never call them. That keeps cost at $0 (no Workers) and inside every rate limit. Plain public RSS and HTML feeds stay client-side.

## Q-03. Caching
- **Conditional requests:** Steam News sends `If-None-Match` / `If-Modified-Since`. The afked.ai data files use `If-Modified-Since`. Feeds and pages don't yet.
- **What `same` and `hash` do:**
  - `hash` is a content hash of what a source returned.
  - `same` counts consecutive unchanged reads. Each unchanged read doubles that source's interval, up to 4× (`MaxBackoff`).
  - `deny` is a polite per-URL deny after repeated 403s.
- **Default refresh:** 180 minutes (`refreshIntervalMinutes`). Each source also has a registry TTL (feeds 30 min, data files 12–24 h).

## Q-04. How items land in tabs
1. **Section:** each item gets one from `intel.Classify(item)`, based on category, kind, role and title patterns. The sections are `changed`, `meta`, `rewards`, `getahead`, `discoveries`, `reddit`, `watching`, `culture`, `dev`, `coming`, `health`.
2. **Tabs** (`internal/layout/profile.go`):

| Tab | Sections it shows |
|---|---|
| What's New | `changed` + `health` + `dev` + `coming`, newest first |
| Meta | `meta`, plus loadout stories and `getahead` (guides) |
| Events | `rewards` |
| Watch | `watching` (videos) |
| Community | `reddit` + `discoveries` + `culture` |
| Catch Up | Its own composer (`briefing.Compose`): latest patch row, Edge, then the best stories by importance (gameplay change > content > useful), 3–5 rows, at most 60 days old |

3. **What a new source should set:**
   - `category` (`patch`/`news`/`event`/`guide`/`meta`/`video`/`maintenance`/`update`)
   - `kind` (`official`/`press`/`community`/`video`)
   - `role` (`official`/`site`/`creator`/`community`)
   - Official patch posts should be `kind=official` and `category=patch`. The "latest patch" logic then prefers them by date.

## Q-05. Dot Esports
- It was deliberately disabled: `"disabledSources": ["dotesports"]` in catalog.json, the per-source kill switch, set after its 403s.
- **Agreed:** I'm removing the entries (B1-01).

## Q-06. Discover
- **Your games:** from the detected installs and played history (`state.json`). Test builds are dropped.
- **Suggestions:** `intel.Recommend`, purely local. It scores catalog games by shared genre tags, weighting the current game 3× and other owned games 0.5×. There is no tracking and no server.
- **Search (v0.88):** finds any catalog game by name or alias.

## Q-07. JS-rendered official pages
- There is no approved way, and no headless scraping. The pipeline only reads RSS/Atom, server-rendered HTML link lists, and official JSON that the page itself loads (e.g. Hearthstone's articleList).
- fortnite.com/news is configured but yields nothing (logged as an error since v0.86).
- **Rockstar and HoYoverse:** nothing until an official feed is approved (B1-11 is that question for Genshin).

## Q-08. Edition registry
- Editions live in `catalog.json` under each game's `editions`: an id, a name, path/process hints, and include/exclude terms. The key is `game@edition` (`bnet-wow@forever`, `steam-1938090@bo7`).
- A game's plain key is guarded as its "retail" edition (`sources.BaseInScope`).
- CoD titles are **pins** (`profiles.json`), with labels and chips: MW4 / BO7 / WZ / BO6 / CDL, no filter by default (v0.89).
- FC 25 → 27 is done: the id is now `steam-4080220`, with exes fc27/fc26/fc25.
- WoW Classic is the separate catalog game `bnet-wowclassic`. Its Wowhead Classic feed is the B1-01 work.

## Q-09. HoYoverse
- getAnnList is not used.
- No HSR equivalent has been verified.
- Genshin and HSR use Dexerto plus official YouTube today. B1-11 waits on Obie.

## Q-10. Reddit and HLTV
- **Reddit:** no request is made. The fetch code exists behind `RedditDataAuthorized = false` (Cost Mandate §9: link-out only). Your `refresh-schedule.json` has no reddit key. What you saw are link-outs (r/… search links).
- **HLTV:** the RSS is polled client-side today (`hltv-news`). Since v0.89 its results reach Catch Up (FURIA's Major win).
- If Obie rules HLTV out, the Liquipedia results in B1-09 replace it.

## Q-11. YouTube
- **Server-side (CI) since today:** creators' uploads every 4 h (about 1 unit per call), plus search fallback once a day.
- **The client RSS stays** as the zero-quota fallback. Agreed with your recommendation.

## Q-12. CharlieIntel
- None is configured in the catalog. Your cache items labelled CharlieIntel come through the Call of Duty pages (Dot Esports/Dexerto) or press, not a CharlieIntel feed. No change needed.

## Q-13. Steam
- No Steam key. Calls are per client, with ETag and the backoff above.
- The 2669320 back-off was FC 25, now replaced.
- 1240410 is Halo Infinite's *Insider* build (a test build, dropped from Discover in v0.88). Its 403 is expected.

## Q-14. Already shipped (v0.86–v0.89 + today)
| Item | Status |
|---|---|
| P0-1 real dates | ✅ Undated is never news; `[Updated]` prefix; JSON-LD/Blizzard publish time; Hearthstone article list |
| P0-2 past events | ✅ Results replace previews (CS2 shows FURIA's win) |
| P0-3 latest patch by date | ✅ Already newest-wins across sources (the gaps are missing sources) |
| P0-4 editions | ✅ FC 27, retail-WoW guard, CoD titles. ⏭ Classic sources (B1-01) |
| P0-5 changelogs | Partly: Hearthstone and Minecraft.net RSS. ⏭ the rest are your B1-03/B1-06 |
| R1/R2/R3 | ✅ Lines without a subject or number dropped from Catch Up; direction by meaning; per-rank values |
| R5 | Partly (outages, series skeletons). ⏭ "(N clips)" |
| R6/R7/R8 | ✅ Hard demotions, 60-day Catch Up, hashtags and dangling names stripped |
| S2 | ✅ (today) |
| S6 | ✅ Dexerto cap and never Meta; carousel out of What's New; minutes-away copy |
| S9 | CoD chips ✅. ⏭ Roblox per-experience, quiet mode |
| S1 | ⏸ Third-party terms need Obie's approval |
