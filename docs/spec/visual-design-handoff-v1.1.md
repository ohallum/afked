**afked.**

Visual design & product experience

Founder handoff for Claude \| Design implementation directive \| v1.1

# 01 / Product direction

Preserve the existing application and intelligence roadmap. Replace the
news-feed aesthetic with a premium, game-specific intelligence command
center. Everything worth knowing should be organized, actionable and
easy to find. The player should never need to learn a complicated
interface.

# Two experiences, one intelligence engine

-   Launch overlay: a curated 30--60 second briefing, automatically
    presented once per recognized game launch. Show only the most useful
    discoveries, opportunities, builds, community highlights and videos.
    Dismiss and play.

-   Main application: a complete, searchable intelligence hub for every
    supported game, with full builds, videos, Reddit discussions,
    guides, rewards, events and saved items. Open voluntarily from the
    tray or overlay.

-   Both surfaces share the same game identity, source registry, local
    cache, evidence, saved items and personalization. Do not build two
    independent intelligence engines.

# Visual principles

Clean, cinematic, gaming-native and straightforward. Use game artwork
for personality, a restrained purple accent for AFKed identity, generous
whitespace and a clear hierarchy. Avoid excessive glow, repeated badges,
crowded grids, generic gradients and oversized patch-note blocks.

# 02 / Primary reference --- World of Warcraft overlay

![](media/media/image1.png){width="7.0in" height="4.666666666666667in"}

Founder-approved visual direction. Illustrative content and statistics;
not verified game intelligence.

Keep the game banner, prominent AFKed Edge, concise Before You Play
panel and three supporting modules. Replace the pictured oversized Time
to Play bar with the compact footer specified in section 05. For WoW,
prioritize class/spec builds, gold farming, gearing, resets, rewards,
discoveries and useful creator videos. Resolve Retail, Classic and other
editions before selecting content.

# 03 / Secondary reference --- Call of Duty overlay

![](media/media/image2.png){width="7.0in" height="4.666666666666667in"}

Cross-game layout reference. All example claims, engagement figures and
loadouts are illustrative.

Preserve the actionable loadout concept, including verified weapon and
attachment details. Adapt the WoW layout to Call of Duty with
mode-specific meta, rewards, ranked strategies and community highlights.
Reduce duplicate content, glow and status tiles. Replace the pictured
full-width button with the compact footer in section 05.

# 04 / Main application --- command center

![](media/media/image3.png){width="7.0in" height="4.3810728346456695in"}

Earlier command-center concept. Preserve its organization and useful
loadout details, but reduce visual density.

Use a persistent game selector, search, saved items and clear navigation
for Overview, Reddit, YouTube, Twitch, Builds, Events, Rewards and Patch
Notes. The overview should summarize the best content, not reproduce
every category in full. Each destination should offer searchable,
filterable results with meaningful source metadata.

# 05 / Overlay implementation

-   Header: wordmark, game identity, settings and close. Game banner:
    authentic artwork, edition/version, last launch and truthful update
    status.

-   Primary area: one AFKed Edge feature and up to three concise Before
    You Play takeaways. Each takeaway explains what matters and what the
    player can do.

-   Supporting area: up to three compact modules, selected by value:
    builds/meta, Reddit/community, videos, rewards or discoveries.
    Expand or open the main app for depth.

-   Footer (v1.1, overrides both overlay images): slim, approximately
    60px high. Left: Update Complete. with a short purple progress bar
    and 100% only when checks succeed. Right: compact Time to Play
    button, 120--140px wide and 36--40px high, flat action purple
    #6944CC. No full-width bar or glow. Optional Open AFKed link; Escape
    and top-right X dismiss. Keep the footer accessible and reclaim
    space for intelligence.

-   Use a standalone OS-level window; no injection, game memory, file
    modification or gameplay monitoring. Do not steal focus or interrupt
    gameplay. Use a desktop notification fallback when fullscreen
    compatibility prevents display.

-   Show once per recognized launch; no automatic reopening after
    dismissal. Suppress repeats, show an honest caught-up or
    partial-coverage state, and close with the game if still open.

# 06 / Main app implementation

-   Search across game-specific builds, guides, Reddit posts, videos,
    events, rewards and patch implications. Include source, date, game
    edition and mode filters.

-   Overview: top discoveries, actionable build, community highlights
    and useful videos. Use dedicated pages for depth, not a wall of
    cards.

-   Builds: actual verified equipment, talents or attachments, relevant
    mode, patch, source and optional copy/save. Never automate
    application in-game.

-   Media: real permitted thumbnails, creator, duration, publication age
    and original link. Summarize only when authorized evidence supports
    the summary.

-   Reddit: topic-based discovery across relevant communities, not just
    the official game subreddit. Show actual post, subreddit, engagement
    and discussion takeaway where permitted.

# 07 / Shared design system

Use the approved lowercase afked. wordmark: afk and period #A78BFA; ed
#F5F5FA. Midnight #101018, surface #191922, elevated #232330, action
purple #6944CC, secondary text #B9B9CC. Use green, amber and red only
for meaningful status. Manrope headlines and Inter interface are
proposed defaults.

Use 12px card radii, 12--16px internal spacing, clear typography and
restrained borders. The wide overlay examples are desktop reference
compositions; use responsive layouts rather than hardcoded dimensions.
Test compact, wide and high-DPI displays. Keep text readable and footer
accessible.

Use the approved Update Complete. signature with filled purple progress
bar and 100% only when configured checks have completed successfully.
Never imply exhaustive coverage.

# 08 / Intelligence and source rules

Follow the game across the internet, not just predefined feeds. Search
authorized Reddit communities, YouTube creators, Twitch and other
relevant sources by game, franchise, edition, aliases, modes and
terminology. Separate exact-game relevance from broader franchise
discussion. Rank practical value, freshness, evidence, entertainment and
personal relevance above source popularity alone. Combine related
evidence into actionable cards.

Use real permitted media and verified facts. No invented metrics,
builds, rewards, summaries or posts. Respect commercial access,
licensing and rate limits. Preserve local-first processing, no mandatory
accounts and no paid dependencies without approval.

# 09 / Execution and acceptance

Audit current components; implement shared tokens and responsive
layouts; build the overlay first against the WoW reference; adapt it to
Call of Duty; then simplify the main command center. Connect real
intelligence and test on Windows at multiple scaling settings. Verify
launch detection, dismissal, keyboard access, source links, empty
states, duplicate suppression, CPU/memory and fullscreen fallback.
Maintain a progress document and distinguish mockups from verified
features. Continue autonomously on reversible decisions; escalate
spending, credentials, licensing and major architecture changes.

Acceptance: a gamer can understand the essential briefing quickly, find
everything else in the main app, and return to play without
interruption. The intelligence changes. The experience stays familiar.
