# Top videos from any creator

**Status (2026-12-14):** approved and in progress. The founder is creating the key, and the code is ready.
- **Key:** Google Cloud project `AFKed` (afked-517722), restricted to YouTube Data API v3, with no billing. It is stored as the GitHub secret `YT_API_KEY`, and the variable `TOP_VIDEOS_ENABLED=true` turns the job on.
- **Host:** afked.ai itself (`site/public/data/top-videos.json`). The daily job commits the file, and pages.yml republishes the site after it runs. There is no new service and no new cost.
- **Quota:** YouTube allows 100 search calls a day. Each run therefore covers half the catalog and stops at 95 searches, so every game is at most two days old. videos.list costs 1 unit per call.
- **App:** `sources.TopVideos` reads the file every 12 hours and Watch ranks those videos alongside the rest. Videos over 30 days old are dropped, as YouTube's terms require.

---

# Proposal — "Top videos from any creator" (needs founder approval)

**Today (no key):**
- The Media tab ranks recent videos from the creators who cover each game, by real view counts taken from YouTube's public channel feeds (catalog `creators`).
- Example: for Call of Duty, JGOD, WhosImmortal, TrueGameData, XclusiveAce and IceManIsaac.

**Any creator:** this needs YouTube search, which needs a YouTube Data API key.
- The key must not ship inside the app: 10,000 free units/day shared by every user would run out immediately.
- Instead, `cmd/videosnap` runs once a day in CI (`.github/workflows/videos.yml`). It asks YouTube for the most-viewed videos per game in the last 7 days and writes one small JSON file per game.
- The app reads those files: no key, no API calls, near-zero cost.

**Decisions for the founder:**
1. Create a free Google Cloud project, enable the YouTube Data API v3, and create an API key. Store it as the `YT_API_KEY` repository secret. *(credential)*
2. Choose a public host for the daily JSON. Options:
   - a public GitHub repo, e.g. `ohallum/afked-data`, served by GitHub Pages or raw URLs (free);
   - a folder on AFKed.ai.
   This is publishing.
3. Then set the repository variable `TOP_VIDEOS_ENABLED=true`. I'll point the catalog at the host and switch the app to read it.

**Cost:**
- About 7,500 of 10,000 free API units per day for 74 games.
- Hosting static files is free.
- YouTube API terms apply: attribution, no altering of metadata, and refreshing data at least every 30 days. The daily refresh satisfies this.
