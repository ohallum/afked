# ADR 0021: Game intelligence profiles drive Discover

- **Status:** accepted, 2026-12-12 (v0.66.0)
- **Brief:** founder, "Master Player Intelligence & Discover Screen Refinement" (2026-12-12)

## Context
The founder asked for every supported game to feel built for that game: its own most important categories, in its own words, with answers rather than headlines. The constraints: no rebuild, no paid APIs, no new servers, no fabricated content. AFKed already had:
- an intelligence engine (classify, facts, ranking);
- Meta V2 picks and class builds;
- a Toolkit registry with link checks;
- a CI capture of genuine briefings.

## Decision
- **One data file, no per-game code.** `internal/catalog/profiles.json` holds a profile per catalog game (and per WoW edition). Each profile has:
  - why people play;
  - 4–6 primary and some secondary topics, each with a label in the game's words, a presentation kind and extra match words;
  - modes that must not mix;
  - optional filters;
  - community terms;
  - spoiler and evergreen flags;
  - notification-worthy topics;
  - trusted sources, with their access level;
  - an asset-rights note and known limits.
- **Shared kinds** (`catalog.Kinds`): patch, loadout, build, farm, boss, meta, economy, event, map, mods, base, deck, setup, progression, discovery, creations, esports, story. Each kind has default match words, and a game adds its own.
- **Tagging is deterministic and local** (`briefing.tagIntel`):
  - Each story gets a topic from its headline. A change is a change first: an Updates story, or a headline matching the patch topic, goes to the patch topic.
  - Each story gets the game modes it names.
  - In story-driven games, a possible spoiler gets a neutral line everywhere. Opening it shows the original.
- **Catch Up hierarchy:**
  1. What changed (the catch-up keeps patches, events and meta shifts).
  2. The game's module: "For <game>", topic chips with counts, a mode switch, and up to 4 answers per topic. Changes lead with the change; guides lead with what they answer plus their key facts. Published builds and statistics appear too, with "More on" links to the trusted sources.
  3. Your Next Move.
  4. Videos.
  5. Everything else.

  Guides in a primary topic belong to the module, not the catch-up or Next Move, so each story shows once. New patch notes move their topic to the front. Empty topics don't appear.
- **Ranking inside a topic:** the brief's starting weights are practical value 35%, relevance 25%, time sensitivity 15%, source reliability 15% and novelty 10%. Topics the player opens most (counted locally) get a small boost.
- **Player choices** (`store.IntelPrefs`: mode, topic, opens, reveal) are saved locally per game. Nothing about the player's character, rank or gear is inferred.
- **Trusted sources** join the game's Toolkit and are link-checked weekly in CI. A link that fails twice is hidden.
- **Coverage is measured:** `.github/workflows/discover-gallery.yml` captures every game's screen from live sources and writes `docs/DISCOVER-COVERAGE.md`, which records per game how many primary categories hold real content.

## Consequences
- Adding or refining a game is a data change, checked by `catalog.TestEveryGameHasAProfile` and `TestProfilesSortRealHeadlines`.
- Categories fill only from permitted sources. Proprietary statistics (WZStats, u.gg, poe.ninja, HSReplay, tarkov.dev…) stay link-out until the founder approves a source. Recognizable game art (weapons, class icons) needs the rights-holder's permission; the exception is Riot Data Dragon, which is already used.
- Six games from the brief were added to the catalog: Escape from Tarkov, ARC Raiders, Teamfight Tactics, TEKKEN 8, Street Fighter 6 and iRacing. TFT can't be told apart from League without reading game files, so players open it from My Games.
