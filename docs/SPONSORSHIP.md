# Sponsorship engine and measurement

Founder directive 2026-12-09. Status: **engine and placements built; no sponsor is live in public builds.** Partner names under negotiation never appear in this public repository. Their configs stay outside git, and the gate rejects listed names in tracked files and in the public AFKed.exe.

## Engine (`internal/sponsor`)
- **Config:** a local JSON file bundled into the build. No server, no API, $0.
  - Fields: `enabled` (global kill switch), then per sponsor: id, name, website, label, closing, logo, type, scope (`global` / `category` / `game`), games, categories, placements, start/end dates, priority, `preview_only`, enabled.
- **Inventory types:** `presenting_partner`, `game_sponsor`, `hardware_sponsor`, `launch_sponsor`, `creator_sponsor`, `publisher_sponsor`.
  - The presenting partner never consumes the other inventory: only `presenting_partner` can take the presenting slot.
  - The other types are modelled but have no active placement yet. The existing labelled sponsored card (`SponsorProvider`) stays nil.
- **Resolution:** the most specific scope wins (game > category > global), then priority. Expired, not-yet-started and disabled sponsors are skipped. `preview_only` sponsors need preview mode.
- **Public builds:** compile in `{"enabled": false, "sponsors": []}` (`TestPublicBuildHasNoSponsors`).
- **Private preview builds:**
  - Built with `scripts/preview-build.sh <config>`, which uses `-tags sponsorpreview` and a config copied in for the build, then removed.
  - Output goes to `dist/preview/` and is never released.

## Placements (`internal/layout/presenter.go`)
| placement | where | rules |
|---|---|---|
| `brief_header` | persistent header, after the AFKed wordmark: hairline · "Presented by" · partner mark | Same header height. Dropped (not squeezed) on narrow overlays and while "Drag to move" shows. Hover brightens the mark and adds a purple underline plus a tooltip. Click opens the partner site (http/https only). Keyboard reachable. |
| `loading` | bottom of the loading screen | Fades in over the animation's first second; leaves with the collapse. Adds no time. |
| `partners_tab` | a **Partners** tab after More | The partner's logo, an About paragraph (from config) and link rows. Each link opens the browser and counts a click. |
| `closing` | Orbital Collapse: "AFKed × Partner" / "Time to play." under the wordmark | Uses the wordmark's opacity track, so it vanishes with it. Adds no time. |

Partner mark: the partner's official monochrome logo when supplied, otherwise an uppercase text wordmark. Sizes: header 24 px (20 px on tighter overlays), loading 30 px, Time to Play 26 px ("AFKed × <logo>"), Partners tab 44 px. Logos are referenced as `embedded:<file>` and compiled only into private preview builds, then stored in the local image cache at start. AFKed never draws an imitation logo.

Every briefing build path (launch, refresh, My Games, hotkey) attaches the presenter in `App.buildLocked` (`TestRefreshKeepsPartner`).

## Measurement (local only)
Kept in `state.json` on the player's PC (`State.Sponsorship`, `State.ActiveDays`). Nothing is sent anywhere.
- **Qualified impression:** one per briefing session (`session.sponsorCounted`), however many placements it appeared in. Refreshes, in-place updates and hotkey reopens add none.
- **By game:** `ByGame[gameKey]`.
- **By placement:** `ByPlace[loading | brief_header | closing]`. These are exposures; several per qualified impression.
- **By day:** `ByDay[YYYY-MM-DD]`.
- **Clicks:** partner link clicks.
- **Active days:** dates AFKed showed a briefing, last 400 days. This is the local basis for DAU/MAU and D7/D30 retention.

### What needs founder approval (not built)
DAU, MAU, D7/D30, activated installs, creator referral attribution and cross-player impression totals all need data to leave players' PCs. Proposal for approval:
1. **Opt-in, anonymous, daily aggregate ping.** A random install ID (not tied to any account), the app version, and counts only: active today yes/no, qualified impressions by partner/placement/game, and clicks. No game history, no IPs stored.
2. **Collector.** Must be free-tier and capped (for example Cloudflare Workers + D1 free plan), with hard limits so it cannot bill. It must also pass the Cost Mandate §17 questions before any account is created.
3. **Creator referral attribution.** A `?ref=<creator>` on the download link, stored locally at install and included in the opt-in ping.
4. **Disclosure.** Privacy policy update, and a settings toggle (off by default until approved wording exists).

Until then, partner reporting uses the projections on the private dashboard, clearly labelled as projections, not measured results.
