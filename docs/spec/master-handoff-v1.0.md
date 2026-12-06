MASTER PROJECT HANDOFF / v1.0 / 06 DEC 2026

# You Were AFK. We Weren't.

Consolidated product, brand, design, engineering, validation and release
specification for Claude. This is the governing source of truth;
preserve the existing implementation and reconcile it against these
requirements.

## Founder mandate

Free, local-first Windows desktop software. One game launch. One
briefing. Zero interruptions afterward. We keep up. You just play.
Target near-zero marginal infrastructure cost at 100,000 users, with a
path to one million.

## Start here: current development status

-   Reported built: AFKed.exe v0.3.1 with self-test, automated Windows
    CI setup, and responsive landing page. These are reported by Claude,
    not independently verified.

-   Critical blocker: application has not been validated on a real
    Windows gaming PC. Folder access was blocked; GitHub is not
    connected.

-   Existing design system and original overlay reference are included
    in this master. Do not start over or invent a replacement design
    system.

-   Defer Discord/Google sign-in: no mandatory account and no OAuth
    registrations needed for MVP. Revisit only for an approved feature
    with clear customer value.

-   Before public release: confirm domain ownership, trademark
    clearance, signing plan, privacy policy, contact, download URL and
    content permissions.

## Immediate next action

Inspect repository and PROGRESS.md, map implemented versus missing
requirements, preserve working code, and produce a reproducible Windows
build and test package. Do not mark a test PASS without evidence.

# 02 / Product experience

AFKed eliminates research before play: patch notes, Reddit, forums,
videos, metas, events and community discoveries. It is a briefing, not a
dashboard, chatbot, game assistant or media destination.

-   Install once; learn supported games locally from permitted
    OS/launcher metadata and launches. No launcher credentials or
    unrelated file scanning.

-   Recognize game start, show one top-right non-focus-stealing
    briefing, scroll, dismiss via X or Time to Play. Escape when
    focused. No gameplay inputs.

-   Session state: detected → shown → dismissed → ended. Deduplicate
    launcher/helper processes; do not reset on focus change, refresh or
    monitor switch. Manual reopen allowed; close on exit.

-   Fresh information first; if none, show All caught up. Time to play.
    Offline or failed sources must show honest cached age or unavailable
    state.

-   Global/per-game disable, pause, quit, position and size controls. No
    mid-game notifications, automatic reopen or forced click. Fullscreen
    fallback at launch only, if supported and enabled.

-   No injection, hooks, memory reads, screen capture of gameplay, game
    modification, game file inspection or automation. Separate OS window
    only.

## Approved visual reference

Original concept on next page; use as visual direction, not a literal
requirement for tabs or sample headlines. Final feed is a single
scrolling column. All sample news is illustrative.

# 03 / Original overlay reference

![](media/image1.png){width="6.8in" height="3.82703302712161in"}

Adapt to AFKed wordmark and approved copy. Default top-right; keep the
game visible. No tabs required. Persistent Time to Play button and close
X.

# 04 / Design system

Use existing framework and shared semantic tokens, not a rewrite.
Centralize tokens in packages/design-tokens or equivalent and share
between desktop and web.

  -----------------------------------------------------------------------
  Touchpoint                          Approved language
  ----------------------------------- -----------------------------------
  Brand                               AFKed / AFKed.ai

  Slogan                              You Were AFK. We Weren't.

  Promise                             We keep up. You just play.

  Briefing                            While You Were AFK...

  Primary dismissal                   Time to Play

  Website CTA                         Download Free

  Installation                        Install once. Just play.
  -----------------------------------------------------------------------

  -----------------------------------------------------------------------
  Token                               Value and usage
  ----------------------------------- -----------------------------------
  canvas / panel                      #101018 / #171722 --- window and
                                      feed

  surface / raised                    #20202D / #292938 --- cards and
                                      hover

  border                              #343444 --- subtle separators

  text / muted                        #F5F5FA / #B9B9CC --- primary and
                                      secondary

  accent / action                     #A78BFA / #6944CC --- links, focus
                                      / filled CTA

  success / warning                   #6EE7B7 / #FCD34D --- status, not
                                      decoration

  danger                              #FCA5A5 --- errors and destructive
                                      actions
  -----------------------------------------------------------------------

## Layout and typography

Inter locally bundled with license verified, or Segoe UI. Overlay title
20/26, card title 15/21, body 14/20, metadata 12/16 CSS px. 4px spacing
base; 8px cards/buttons, 12px panel. Default 400 CSS px width, 16px
inset, maximum 80% work area; adjustable 320--480px. Respect DPI and
monitor bounds. Avoid costly blur.

# 05 / Components and brand assets

-   Fixed header: afked. wordmark, game, elapsed time, While You Were
    AFK... and X. Fixed footer: Time to Play. Single vertical scrolling
    feed.

-   Story card: 12px padding, 8px radius, category, headline, 1--3 line
    summary, source, age, optional licensed 64px thumbnail. Expand
    inline; original source opens in browser.

-   States: cached, loading, fresh, empty, unavailable, long text,
    missing image, spoiler, sponsored (future, labeled). Never invent
    freshness.

-   Accessible keyboard focus, labels, contrast target WCAG AA, reduced
    motion, no autoplay. 44px primary action, 120--180ms transitions.

-   Tray: Open latest briefing, Pause, Settings, Check for updates,
    Quit. Settings include privacy, reset, accessibility, per-game
    control.

-   Create SVG wordmark, monochrome variants, ICO, favicon, social
    avatar, 16:9 screenshot template. Test icon at 16/24/32/256px.
    Verify rights to fonts and imagery.

## Marketing website

Preserve existing responsive landing page. Hero: You Were AFK. We
Weren't. Subhead: Everything that happened in your games while you were
away. Automatically delivered when you launch. CTA: Download Free.
Caption: Install once. Just play.

Sequence: You came here to play. Not catch up. → Everything you missed.
More time to play. → What changed / what's good / what everyone's
talking about / what not to miss → Launch. Scroll. Play. → Life happens.
Games change. → Your games. Your time. Your control. → All Caught Up.
Time to Play.

Use real overlay as hero, clearly label fixtures, list supported games
and Windows requirements. Static optimized assets, mobile layout, 1120px
max width. Replace \[DOWNLOAD LINK\], \[PRIVACY POLICY\], \[CONTACT\]
before release. No unsupported performance or coverage claims.

# 06 / Content and local architecture

-   Prioritize changes since last session, official patches/hotfixes,
    meta/builds, discoveries, community/memes, events/rewards, upcoming
    content, game-specific economy and guides. Distinguish official
    facts, opinions and rumors.

-   Start with permitted official feeds and Steam news; evaluate
    Wowhead, Blizzard, Icy Veins, Maxroll and other game-specific
    sources. Reddit, X, Discord, YouTube and Twitch only with
    appropriate access and commercial permissions. No scraping around
    restrictions or shared secrets.

-   Adapter registry: game/edition, terms, allowed fields, attribution,
    TTL, limits, kill switch. Link to original; do not copy full
    articles. Rank by recency, importance, trust, relevance and novelty;
    deduplicate by canonical URL/headline.

-   Local SQLite or equivalent: games, sessions, preferences, cached
    stories, seen IDs, fetch schedules. Track published/updated/fetched
    timestamps separately. Clear data and uninstall controls.

-   Use existing stack; original suggested Tauri/Rust, React/TypeScript,
    WebView2. Deterministic extraction/ranking default; no required
    model download or paid AI. Optional local inference only after
    performance validation, idle-only.

-   Async bounded fetches, conditional GET, jitter, backoff,
    cancellation, cache expiry. No heavy work during play. Signed
    manifests/updates, HTTPS, safe links, sanitized content, strict CSP
    and least-privilege IPC.

## Cost guardrails

Target \$0 mandatory AI/API/database fees and under \$100/month
recurring owner infrastructure at 100k active installs, excluding labor,
domain, signing and legal. Not a guarantee. 100k users × five sources ×
two refreshes = 1M upstream requests/day; do not evade quotas. Prefer
permitted static shared snapshots where necessary. 20 MB × 100k
downloads = 2 TB transfer. Document host limits and costs before
release; model 1M users separately.

# 07 / Windows validation and CI

Highest priority: run actual Windows validation before adding features.
Obtain the existing build through a user-approved folder or private
repository artifact. Do not claim remote access or execution until
confirmed.

## Manual self-test

AFKed.exe \--selftest C:\\afked-test

Run from a terminal in the executable directory. Expected output per
Claude: report.txt and overlay screenshots at 100%, 150% and current
scaling; launcher discovery, focus behavior, CPU/memory and live CS2
Steam news checks. Confirm the actual command, output and no-install
behavior. Review report for sensitive paths before sharing.

## Automated tests

-   Connect GitHub only with founder authorization. Prefer private repo;
    check included Windows runner minutes and artifact limits. Do not
    publish source merely to obtain free CI.

-   Run build and self-test on Windows runner; retain executable,
    report, screenshots and commit SHA. Fail CI on meaningful
    regressions. CI is not a substitute for physical gaming-PC
    validation.

-   Test actual Steam/Battle.net/Riot/EA/Ubisoft launch and exit;
    launcher helpers, repeat launches, focus switches, multiple games,
    unsupported titles.

-   Test borderless/windowed/exclusive fullscreen, multiple monitors,
    720p--4K, 100--200% DPI, keyboard, focus,
    offline/empty/rate-limited/malformed feeds.

-   Benchmark idle CPU (\<1% target), RAM (≤100 MB target), installer
    (≤20 MB excluding prerequisites), cached display latency (≤2s
    target), gameplay impact. Record hardware, method, actual
    measurements.

-   Self-test screenshots must capture AFKed's own window only; no
    gameplay capture. Verify no hidden telemetry, no admin runtime, safe
    uninstall and update rollback.

# 08 / Release plan and Claude instructions

## Priority sequence

-   P0: inventory repository, reconcile master requirements, obtain
    Windows build, execute self-test and physical PC validation; fix
    failures.

-   P1: prove one-launch lifecycle, local cache and permitted live
    sources for a small game catalog. Apply shared design tokens to
    existing site and overlay.

-   P2: expand coverage to 10--20 games only after core experience
    works; run private beta, validate retention, relevance and time
    saved.

-   P3: confirm domain, trademark, privacy policy, contact, source
    rights, signing and distribution. Signed installer, checksums,
    staged updates, clean uninstall. No public launch without approval.

-   P4: scale based on evidence. Optional labeled sponsorships/affiliate
    links later; no ads or sign-in required in MVP.

## Founder decisions and blockers

Required: access to a Windows test machine or user-run report; GitHub
authorization if CI is desired; domain ownership and trademark
verification; signing budget and publisher identity; privacy/contact
details; commercial content permissions. OAuth deferred by default. Do
not purchase, publish, collect personal data or make irreversible
changes without approval.

## Operating instructions

Act as founding CTO, product engineer and designer. Keep CLAUDE.md,
PROGRESS.md, architecture decisions, source policy registry, test
evidence and cost model current. For each requirement record implemented
/ verified / blocked / deferred, with evidence. Make reversible
decisions independently; batch founder questions. Never restart working
code without a documented reason. Report exact files changed, test
outcomes, limitations and next action. No invented PASS results.

Final acceptance: install once, launch a supported game, see useful
sourced information, dismiss instantly, play without interruptions,
relaunch and receive a relevant new briefing. All caught up. Time to
play.
