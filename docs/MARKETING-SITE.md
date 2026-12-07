# Marketing site (AFKed.ai)

- **Source:** `site/marketing/project/` (Design canvas format: `canvas.json` + `Main.dc.html`).
- **Canvas (private until shared):** https://claude.ai/artifact/Jy9UbonRc4mSZhHug3TWza
- **Audience:** PC gamers. The tone is confident and a little playful, and copy uses gamer language (buffs and nerfs, meta, queue, Time to Play).
- **Look:** midnight background (#0C0C12), AFKed purple (#A78BFA, #6944CC action), Space Grotesk headings and Inter body text, matching `design-tokens/tokens.json`.

## Rule: every app release updates the site (founder, 2026-12-07)
For each release, before marking it done:
1. Add a **What's new** entry for the new version and mark it `LATEST`. Remove `LATEST` from the previous entry, and keep at most the 3 most recent entries.
2. Update the version in `data-site-version`, the announcement bar if relevant, and the download line, on both the home page and `/download` (`Download.dc.html`).
3. Update feature copy, the overlay mockup, the FAQ and system requirements when the release changes any of them. The download size is the size of `dist/AFKed.exe`.
4. Republish the canvas, and the live site once it's hosted.
5. Screenshots: `.github/workflows/marketing-images.yml` recaptures them from the current app on every version or UI change and commits `site/public/img`, which redeploys the live site. Locally: `go run ./cmd/afked-capture -game <key> -out capture`, then `scripts/marketing-images.sh capture`. Re-upload them to the canvas when the UI changes.
6. Add a "Marketing site:" line to `docs/releases/vX.Y.Z-cost.md`.

`internal/sitecheck` fails CI if steps 1, 2 or 5 are missing.

## Honesty rules
- Never claim a feature the app doesn't ship, a user count, a rating or a testimonial we don't have.
- **Showcase game:** World of Warcraft (WoW Forever), chosen by the founder, appears in the hero picture only. All other copy covers every game. Text only: no Blizzard logos or art. The example is labelled "changes shown are illustrative", and the footer carries the trademark notice. Swap in real lines from an actual AFKed WoW Forever briefing when available.
- **Positioning (founder):** an overlay that pops up when you launch a game. No anti-cheat or FPS talk, no "do I need an account", and the FAQ covers only what the app does. Free means "it's free", with no explanation.
- **Look:** game-HUD style (mono labels, grid backdrop, ticker, animated hero that plays the real launch sequence), not a generic SaaS page.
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
