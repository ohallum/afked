# Marketing site (AFKed.ai)

- **Source:** `site/marketing/project/` (Design canvas format: `canvas.json` + `Main.dc.html`).
- **Canvas (private until shared):** https://claude.ai/artifact/Jy9UbonRc4mSZhHug3TWza
- **Audience:** PC gamers. The tone is confident and a little playful, and copy uses gamer language (buffs and nerfs, meta, queue, Time to Play).
- **Look (redesign 2026-12-10, founder: "it looks super Claude-ie"):** the page plays out like a session. The hero is an original dusk landscape (`img/afked-scene.png`, generated, no game art) with the real AFKed briefing in the top-right corner where it sits over a game; every feature screenshot sits on a crop of that scene; the page ends on the same scene with the overlay gone ("All caught up. Time to Play."). App colours from `design-tokens/tokens.json` (#101018, #A78BFA, #6944CC action). Headings in Archivo (wide, self-hosted, OFL), body in Inter like the app. Avoid: mono labels, numbered eyebrows, grid backdrops, tickers, tag chips, identical card grids, arrows on links.

## Rule: every app release updates the site (founder, 2026-12-07)
For each release, before marking it done:
1. Patch notes: `scripts/site-notes.py X.Y.Z "new:…" "fix:…"` writes the release to `site/marketing/changelog.json` (the /whats-new/ page, latest release only) and bumps the version stamps on the home and download pages. Since R3 (2026-12-30) the home page lists no release notes; its footer links to What's new.
2. Update the version in `data-site-version` and the download line ("Version X.Y.Z ·" in the closing section) on the home page, and on `/download` (`Download.dc.html`).
3. Update feature copy, the overlay mockup, the FAQ and system requirements when the release changes any of them. The download size is the size of `dist/AFKed.exe`.
4. Republish the canvas, and the live site once it's hosted.
5. Screenshots: `.github/workflows/marketing-images.yml` recaptures them from the current app on every version or UI change and commits `site/public/img`, which redeploys the live site. Locally: `go run ./cmd/afked-capture -game <key> -out capture`, then `scripts/marketing-images.sh capture`. Re-upload them to the canvas when the UI changes.
6. Add a "Marketing site:" line to `docs/releases/vX.Y.Z-cost.md`.

`internal/sitecheck` fails CI if steps 1, 2 or 5 are missing.

## Honesty rules
- Never claim a feature the app doesn't ship, a user count, a rating or a testimonial we don't have.
- **Showcase game:** World of Warcraft (WoW Forever), chosen by the founder, appears in the hero picture only. All other copy covers every game. Text only: no Blizzard logos or art. The example is labelled "changes shown are illustrative", and the footer carries the trademark notice. Swap in real lines from an actual AFKed WoW Forever briefing when available.
- **Messaging (R3, 2026-12-30):** "We are not selling gaming news, patch notes or builds. We are giving gamers their game time back." Order: outcome (game time back) → pain (no homework) → solution (caught up on launch) → features → free download. Locked home H1: "Game time is for gaming. Not catching up." (white, then #A78BFA). Tagline above it: "Built by sweaty no-lifers. For hardcore casuals." Support line: "Life nerfed your game time. We buffed it." Body CTA "Download AFKed — Free" → /download/ with "Coming soon for Windows." under it until a signed installer exists (`siteexport.PreLaunch`). No size figure ("Lightweight Windows app"), never "Free forever", "AFKed" not "AFKed.ai" as the brand name. Holds B (hero description), C (CTA) and D (size) wait on the founder. `internal/sitecheck/r3_test.go` keeps retired features and lines off every page.
- **Positioning (founder):** an overlay that pops up when you launch a game. No anti-cheat or FPS talk, no "do I need an account", and the FAQ covers only what the app does. Free means "it's free", with no explanation.
- **In a game (founder, 2026-12-10):** the hero is a game screen with an original, made-up HUD (no game's UI or art) so it reads as "AFKed over your game"; the caption must keep saying the game is made up and the briefing is real. Feature panels are small game screens where AFKed's card slides into the corner on a loop (founder asked for every image to be animated). Respect reduced motion.
- Placeholders still open: [DOWNLOAD LINK], [PRIVACY POLICY], [TERMS], [CONTACT], [PRESS KIT].

## Pages
| Canvas artboard | Public path |
|---|---|
| Main.dc.html | / |
| Download.dc.html | /download/ ("Coming soon" until a signed installer exists; never an unsigned build) |
| Privacy.dc.html | /privacy/ (written from a code audit, 2026-12-07) |
| Terms.dc.html | /terms/ |
| Contact.dc.html | /contact/ |

Uploaded images map to `site/public/img` through `site/marketing/assets.json`.

## Real content only (launch handoff, 2026-12-07)
- **Hero:** cycles 10 real briefings rendered by the app's own layout engine, from live approved sources. The capture tool is `cmd/afked-capture` (workflow `capture`); records with every link's HTTP status are in `docs/marketing/capture-2026-12-07/`.
  - Games: WoW Forever, Call of Duty, League of Legends, Grand Theft Auto V, Fortnite, Counter-Strike 2, Minecraft, Elden Ring, Rust, Old School RuneScape.
  - Every story link returned 200, except three Destructoid links that refuse automated requests (403) and the DuckDuckGo Discord search (202).
- **Feature visuals:** real WoW Forever items (Wowhead, Blizzard, Polygon), labelled "Real example".
- **Launchers shown:** only those with real-PC evidence in docs/TESTING.md: Steam (game launch), Epic Games and EA app (library detection). Battle.net, Riot, Ubisoft, GOG and Rockstar stay off the site until tested on hardware.
- **Logos:** official launcher logos are not used. The brand pages were unreachable from the build environment (Steam's needed approval; Epic's refused the request), so names are plain text, as the handoff allows.

## Hosting (live, founder approved 2026-12-07)
- **Host:** GitHub Pages from the `gh-pages` branch of the public repo (free). `.github/workflows/pages.yml` republishes it on every site change.
- **Domain:** `afked.ai`, verified on the founder's GitHub account. DNS at GoDaddy:
  - `@` A records: 185.199.108–111.153
  - `www` CNAME: ohallum.github.io
  - TXT verification record
- **HTTPS:** provisioned by GitHub. The founder ticks "Enforce HTTPS" in Settings > Pages once the certificate is issued (the proxy blocks the Pages settings API from agent sessions).

## Open before treating the legal pages as final
1. The mailboxes support@, partners@ and privacy@afked.ai are not verified to exist (no MX record check was possible here).
2. Terms § Governing law names the state where Hallum Investment Company, LLC is organized, without naming it. Confirm the state (and county) and add a postal address.
3. Lawyer review of the Privacy Policy and Terms.
