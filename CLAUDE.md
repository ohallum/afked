# CLAUDE.md — working agreement for this repo

**Product:** AFKed (AFKed.ai) — "Game time is for gaming. Not catching up." (locked headline, R3 messaging live 2026-12-30), "Life nerfed your game time. We buffed it." (support line), "You were AFK. We weren't." (supporting phrase). Tagline: "Built by sweaty no-lifers. For hardcore casuals." (constants in `internal/brand`; the app's copy follows in v0.95.2). Positioning: we sell game time back, not news or patch notes (`docs/MARKETING-SITE.md`). Free, local-first Windows app: launch a game, get one top-right briefing, Time to Play.

**Governing specs (in order):** `docs/spec/master-handoff-v1.0.md` → `docs/spec/brand-afked.md` → earlier specs (history only). Approved visual: `docs/design/approved-overlay-reference.png` (direction, not literal: single column, no tabs).

## Hard rules
- **`docs/PRODUCT-EXCELLENCE-DIRECTIVE.md` (founder, 2026-12-14, permanent): refine, optimize, perfect.**
  - **No new major features, tabs, nav items, systems or categories without explicit approval.** Don't remove features or rebuild working systems.
  - **Priorities:** intelligence 40%, UI/UX 20%, performance/reliability 20%, personalization/retention 15%, refinements 5%. Critical bugs come first.
  - **Before any improvement:** state the problem, why, change, benefit, files, regressions and verification, then stay in scope.
  - **One backlog:** `docs/BACKLOG.md` (P0–P3). P3 needs approval. Ideas go to P3, not into the code.
  - **Each session:** read the directive, review the backlog, pick the highest-impact item, scope it, test it, document it, update the backlog. End by reporting improved / why / tested / before-after / remaining / next / deferred ideas.
  - **Push back:** on ideas that distract from the core product.
- **`docs/FOUNDER_COST_MANDATE.md` comes first and overrides any conflicting instruction.** Before any feature, integration, dependency or architecture change, answer the §17 cost questions. Never incur expenses, activate billing, use free trials that convert, or enter commercial agreements without explicit founder approval. Every release ships a cost report (`docs/releases/vX.Y.Z-cost.md`, template in `docs/releases/TEMPLATE-cost.md`) and keeps `docs/COST-REGISTRY.md` current.
- **`docs/CONTINUOUS_ITERATION_MANDATE.md`:** every request is an increment on the current app. Inspect first, reuse and extend existing systems, never duplicate or redesign unrelated parts. Each release reports improved / added / fixed / reused / regressions / cost change / unresolved.
- **Scope of the cost mandate (founder, 2026-12-07):** it governs hosting, infrastructure, paid services, APIs and source licensing. It never limits how the app looks or animates (launch/refresh animations, visuals and UI polish are always welcome).
- **Marketing site stays in sync (founder, 2026-12-07):** every app release also updates the marketing site in `site/marketing/project/Main.dc.html`. That means:
  - the What's new entry and version stamp;
  - feature copy and the overlay mockup when the UI or features change;
  - FAQ and requirements when they change.
  Screenshots are recaptured automatically from the current app (`.github/workflows/marketing-images.yml` → `site/public/img`); refresh the canvas copies when the UI changes. Then republish the AFKed.ai canvas (and the live site once it is hosted), and add a "Marketing site:" line to the release report. `internal/sitecheck` fails CI if the site lags the app version. The site may only claim what the app really does. See `docs/MARKETING-SITE.md`.
- **Marketing site after every big push (founder, 2026-12-10, standing rule):** after any push to main that changes what the app does or looks like (not only tagged releases), the same session updates the site before it reports done:
  - What's new and the version stamp.
  - Feature copy and FAQ for every new or changed feature (claims only what the app really does).
  - **Every image refreshed from the current app**: wait for `marketing-images.yml` to commit new captures, upload each changed picture to the canvas (`upload_asset`), update `site/marketing/assets.json` and the blob references, then republish.
  - When a tab or screen is renamed, update `cmd/afked-capture` too. The Videos → Watch rename left the site's video picture stale for four releases.
- **Learned rules + quality gate (founder, 2026-12-15):** every beta finding becomes a general rule in `docs/LEARNED_RULES.md` with a check in `internal/quality`; `cmd/qualitygate -live` runs it on every catalog game in CI and releases wait for it. Each fix is scored generalized (shown on 3+ unreported games) or one-off.
- **Intelligence rules:** `docs/INTEL-RULES.md` (one article is one story; a headline's details come from its own article; and more). Read it before touching extraction, clustering or ranking.
- **SEO is permanent (founder, 2026-12-07):** `docs/SEO.md` is the roadmap and tracker (mirrored to the project as `claude/SEO-TRACKER.md`). Every site deploy must pass `internal/sitecheck` (SEO regression tests gate `pages.yml`). Pages come from repo data via `cmd/siteexport`; every catalog game gets a page automatically. No paid SEO tools without approval. Keep beta functionality off the public site.
- **`docs/IN_APP_CONTENT_MANDATE.md` (founder, 2026-12-07):** read inside AFKed by default; Read More expands in place; external links are secondary. Reddit stays link-out (unchanged).
- Reddit: link-out only (no Reddit requests, content, metrics or summaries) until an authorized, approved agreement exists.
- No injection, hooks, memory reads, gameplay screen capture, game modification, **game-file inspection** (deep detection is opt-in only) or automation. Separate OS window only.
- No mandatory account, paid AI/API or cloud DB. No ads in MVP (sponsored slot exists, provider is nil). **Sign-in (founder, 2026-12-27; required since 2026-12-30):** Discord sign-in is **required** for everyone ("We require single sign on with discord"): Discord OAuth with the `identify` scope only (no email, no `connections`), a local profile (no user database, no email stored), no email sign-in, and the privacy policy and site claims updated before it ships. Build it after v0.95.2 is cut and before the Microsoft Store submission; until it ships, "No account required" stays true on the site.
- Never invent freshness: "All caught up" only after a successful check (`briefing.State`).
- Only sources in `internal/sources/registry.go` + `docs/SOURCES.md`. No scraping around limits. **Text rule (founder, 2026-12-07):** AFKed's own condensed facts and takeaways are unlimited. Verbatim source text is capped at 3 short sentences (≤200 chars each) per source, always attributed with a link to the original. Never republish whole articles.
- Design values come from `design-tokens/tokens.json` → `go run ./cmd/tokengen`. Never hand-edit `internal/layout/tokens_gen.go` or `site/tokens.css`.
- **Debug gate before every push (founder, 2026-12-08):** nothing is pushed unless `./scripts/predeploy.sh` passes. It runs gofmt, vet (Linux + Windows), tokens, siteexport freshness, all tests with `-race`, every regression in `docs/REGRESSIONS.md`, version/site/report sync, the Windows build and a secrets scan. The `.githooks/pre-push` hook runs it (`git config core.hooksPath .githooks` once per clone). Releases go through `./scripts/release.sh`: gate → push to `rc/vX.Y.Z` → wait for CI's real-Windows build and self-test (with the scenario replays) → only then main and the test kit. **Every reported bug gets a regression test** (and a real-Windows scenario in `cmd/afked/selftest_scenarios_windows.go` if it's detection), added to `docs/REGRESSIONS.md`, before the fix ships. Never `--no-verify` without founder approval.
- **Cleaning sweep at every publish (founder, 2026-12-11):** "firewall said it detected virus somewhere, just do a cleaning sweep… I also want you to do that at every publish". `predeploy.sh` step 10 checks:
  - no unexpected executables or scripts are tracked;
  - the code uses the standard library only;
  - AFKed.exe has its version details and manifest (`cmd/mksyso`; regenerate it after every version bump).

  CI scans every build with Microsoft Defender (the build and the test-kit files) and ClamAV (the build and every tracked file), and runs govulncheck. Releases wait for CI, so a finding blocks the release. A detection on a player's PC: get the product, detection name and file, then check it against the CI scans before calling it a false positive.
- **No PASS without evidence.** Real-Windows results go in `docs/TESTING.md` with hardware, method and numbers.
- Don't restart working code without a documented reason (ADR).
- Founder approval needed for: spending, credentials/accounts (GitHub, OAuth, signing, hosting), publishing, collecting personal data, irreversible actions.

## Layout
```
cmd/afked/            Windows entry: tray, install/uninstall, self-test, system adapters
cmd/afked-preview/    renders overlay SVGs on any OS
cmd/tokengen/         design tokens -> Go + CSS
design-tokens/        tokens.json (single source of truth)
internal/detect       launcher libraries, Windows game list, process matching
internal/catalog      embedded game catalog + kill switches
internal/sources      Steam News adapter, registry, guard (TTL/backoff/caps)
internal/briefing     ranking, never-recycle, honest freshness states
internal/store        local JSON storage (settings, state, cache, metrics)
internal/layout       platform-neutral overlay layout (+ SVG renderer)
internal/overlay      Win32/GDI+ overlay window
internal/tray         notification-area icon + menu
internal/winapi       Win32 via syscall (struct sizes asserted at compile time)
site/                 AFKed.ai landing page (Design canvas source) + tokens.css
testkit/              Windows validation checklist, results template, self-test runner
docs/                 ARCHITECTURE, adr/, REQUIREMENTS, SOURCES, TESTING, PROGRESS, COST-MODEL, spec/
```

## Commands
```bash
go test -race ./...                 # all platform-neutral tests
go run ./cmd/tokengen -check        # tokens generated & current
./scripts/build.sh                  # reproducible dist/AFKed.exe (+ SHA-256)
go run ./cmd/afked-preview -out docs/design
```
On Windows: `AFKed.exe --selftest C:\afked-test` (installs nothing).

## Keep current every session
`docs/PROGRESS.md`, `docs/REQUIREMENTS.md` (implemented / verified / blocked / deferred + evidence), `docs/adr/`, `docs/SOURCES.md`, `docs/TESTING.md`, `docs/COST-MODEL.md`. Report exact files changed, test outcomes, limitations, next action.
