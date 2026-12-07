# ADR 0009 — Intelligence engine v2 (founder directive v2)

Date: 2026-12-07 · Status: Accepted · Spec: `docs/spec/master-vision-intelligence-v2.md`

## Decisions

- **Sections follow §27.** Before You Play, What's Dominating Right Now, Don't Miss Out, Community Discoveries, Get Ahead, Trending on Reddit, Worth Watching, Gaming Culture, What Actually Changed, Developer Watch, Coming Soon and Game Health. Empty sections are hidden.
- **Every shown story carries a value reason (§26).** Stories without one are dropped. The reasons are "helps you improve", "saves time", "something to discover", "something to claim", "don't miss this", "worth a laugh" and "you'd have searched for this".
- **Claim labels (§8, §34).** Each story is labelled FACT (official, or two or more independent publishers), REPORTED, COMMUNITY OPINION, RECOMMENDATION, SPECULATION or DISPUTED. Speculation is never upgraded.
- **Ranking is by value, not date (§25).** Events and discoveries can outrank patch posts. Trending velocity, corroboration, engagement and local clicks all count, and speculation is demoted.
- **Time-away modes (§24):**
  - *Short* (under 12 hours): only what's new, plus open opportunities.
  - *Days*: the standard briefing.
  - *Returning* (over 3 weeks): every patch since the player left, plus the current state of the game.
  - Meta, guides and discoveries look back 30 days in every mode.
- **Reddit (§7–8):**
  - Listing JSON gives upvotes, comments, flair, media and developer flair.
  - The top three discussions per subreddit get a TL;DR quoted verbatim from top comments, with the upvotes behind it. Nothing is paraphrased or invented.
- **Official news pages without RSS.** A link reader handles Riot, Epic, Blizzard and Activision patch-note pages. The newest two articles are opened for their changes, image and date. Undated items keep their "first seen" date, so old news never looks new.
- **Patch intelligence (§18).** The patch card shows balance at a glance, the biggest changes sized as before → after (%), who the patch affects, whether the meta is likely to shift, and what's worth trying. Fixes are secondary. PTR and beta changes go to Coming Soon and are never shown as the latest patch.
- **No placeholder images (§28).** Only real media is drawn. Otherwise a text card is shown.
- **Live flagship validation (§37–38).** `internal/validate` runs on every CI push, in the Windows self-test, and via `cmd/afked-validate`. It reports source families, sections, the share of non-Steam stories, evidence links, duplicates merged, build time, and every dropped item with its reason.
- **Alt+Shift+A** brings the briefing back. It's a system-wide hotkey registered by AFKed's own window and never touches the game.
