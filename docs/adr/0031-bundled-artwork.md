# ADR 0031: bundled original artwork (The Tavern redesign)

**Date:** 2026-12-14
**Status:** Accepted

## Context

The founder's Tavern UI/UX Redesign handoff asks for:
- atmospheric header artwork;
- a cinematic Endless Adventure card;
- illustrated game cards instead of emoji icons.

It also sets three rules: the art must be original or properly licensed, bundled locally, and with no runtime generation, paid APIs or server requests. The handoff's mockups are visual references only, not approved assets. They also contain Blizzard's logos and faction emblems, which we may not copy.

## Decision

- **Origin.** The artwork is AFKed's own. It is painted procedurally with cairo and Pillow by `tools/artgen` (Python, development only: `python3 tools/artgen/make.py` rebuilds `internal/art` at the shipped sizes). The app ships only the JPEGs. The banners carry an invented tankard emblem; there are no game logos or faction emblems.
- **Files.** Eight JPEGs, 128 KB in total, live in `internal/art` and are compiled in with `go:embed`. JPEG is used because Go's standard library can't decode WebP or AVIF, and AFKed uses the standard library only.
- **Loading.**
  - Images are referenced as `art:<name>` keys in `OpImage`.
  - `images.Cache.Get` decodes a key once, when a screen first shows it, and keeps it in memory.
  - The SVG previews and the site captures go through the same cache.
- **Memory.** About 7.8 MB of decoded RGBA while the Tavern is on screen. Images are sized for the overlay at 150% scaling, not larger.
- **Badges.** Achievement badges are vector glyphs (`OpPath`): no files.

## Consequences

- The exe grows by about 130 KB.
- New themes add artwork with a new JPEG and a `Theme.HeaderArt` or `GameArts` entry. The layout stays the same.
- Changing the art means editing `tools/artgen`, re-running it and committing the new JPEGs. Scenes: tavern interior, dusk fortress with dragon and hero, glowing book, fire lord, archery targets, treasure chest, campfire under stars.
- Cost: $0. No licences, no services.
