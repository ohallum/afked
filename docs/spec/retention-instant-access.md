# AFKed — Retention, Instant Access & Continuous Intelligence

## Product Objective

Make AFKed an indispensable part of every gamer's experience.

Retention must come from exceptional utility, convenience, personalization and accumulated value, not intrusive notifications, forced engagement or artificial friction.

AFKed should always be available but never in the way.

## P0 — Global Overlay Hotkey

Implement a configurable system-wide keyboard shortcut.

Proposed default: Alt + Shift + A.

Requirements:

- Reopen the AFKed overlay for the currently active recognized game.
- Press the same shortcut again to dismiss.
- Escape dismisses the overlay when AFKed is focused.
- Restore the last viewed category during the same game session.
- Open cached intelligence immediately when available.
- Do not unnecessarily replay the loading animation.
- Display the shortcut subtly near Time to Play.
- Allow users to customize or disable the shortcut in Settings.
- Detect shortcut registration conflicts and provide an alternative.
- Do not intercept unrelated keyboard input.
- Do not inject into game processes.
- Preserve and restore game focus appropriately during user-initiated interactions.

Manual reopening must not count as a second automatic launch briefing.

Use standard Windows APIs and validate compatibility across supported display modes. Do not bypass anti-cheat restrictions.

If an overlay cannot appear above a particular fullscreen game, provide a safe desktop or windowed fallback.

## P0 — Manual Intelligence Refresh

Add a refresh icon to the upper-right overlay header near Settings.

When activated:

1. Begin an actual intelligence refresh.
2. Display the approved AFKed orbital animation.
3. Use randomized game-specific refresh humor.
4. Retrieve updated information from authorized sources.
5. Apply relevance, freshness, deduplication and quality gates.
6. Complete the approved animation when the intelligence is ready.
7. Return to the previously selected category.
8. Highlight meaningful new intelligence.

Do not introduce artificial loading delays.

If the refresh is instantaneous, use the shortest appropriate transition.

If no new intelligence exists, communicate that the gamer is already caught up.

If the refresh fails, retain the previous valid intelligence and explain the failure unobtrusively.

Prevent overlapping refresh requests and respect source rate limits.

Allow the gamer to dismiss the overlay at any point.

Never automatically reopen the overlay after a manually initiated background refresh.

## P1 — Continuous Intelligence

Prepare relevant intelligence in the background using efficient, adaptive refresh intervals.

Prioritize frequently played games and saved games.

Maintain:

- Last successful refresh.
- Source freshness.
- Last viewed intelligence.
- Newly discovered intelligence.
- Expiring opportunities.
- Significant changes.

Distinguish new information from previously viewed information.

Do not display fabricated activity or fake progress.

## P1 — Quick Intel Search

Implement a universal game-specific intelligence search accessible from the overlay.

Suggested shortcut: Ctrl + K while AFKed is focused.

Search across:

- Builds.
- Loadouts.
- Settings.
- Optimization guides.
- Strategies.
- Patch notes.
- Community discoveries.
- Reddit discussions.
- Videos.
- Events.
- Rewards.
- Saved intelligence.

Provide game-specific suggested searches.

Prioritize concise, actionable results with supporting sources.

Use existing indexed intelligence and efficient local search before introducing additional infrastructure.

Do not fabricate answers when reliable information is unavailable.

## P1 — Personal Gaming Library

Allow gamers to save and organize:

- Favorite builds.
- Loadouts.
- Settings profiles.
- Strategies.
- Guides.
- Videos.
- Community discoveries.
- Rewards.
- Games they want to play.

Make saved intelligence accessible both globally and within each game.

Flag saved information that may have become outdated following game updates.

Where possible, recommend verified replacements.

The gamer's personal library should become increasingly useful over time.

## P2 — Personalization & Retention

Learn locally from:

- Games played.
- Game launch frequency.
- Intelligence categories viewed.
- Searches.
- Saved content.
- Preferred genres.
- Optimization preferences.
- Discovery interactions.

Use these signals to improve intelligence ranking and game recommendations.

Provide transparent controls to disable or reset personalization.

Do not monitor gameplay or collect unnecessary personal information.

## P2 — Optional Gaming Brief

Introduce an optional weekly intelligence summary across the gamer's favorite games.

Include meaningful updates, upcoming releases, saved game developments and relevant opportunities.

Keep this inside AFKed by default.

Do not introduce mandatory emails, desktop notifications or promotional messages.

## Retention Principles

- Always available.
- Never intrusive.
- Immediately useful.
- Increasingly personalized.
- Fast enough to replace manual research.
- Respectful of the gamer's attention.
- Easy to dismiss.
- Easy to reopen.

Do not optimize for time spent inside AFKed.

Optimize for how much value AFKed delivers per second of attention.

## Success Metrics

With appropriate consent, evaluate:

- Day 1, 7, 30 and 90 retention.
- Automatic briefings remaining enabled.
- Voluntary hotkey usage.
- Manual refresh usage.
- Repeat Quick Intel searches.
- Saved intelligence usage.
- Discover Games return visits.
- Useful intelligence feedback.
- Resource consumption.
- Dismissal friction.

## Execution

Complete the existing update and repair Settings before implementing additional controls.

Audit the current architecture and reuse existing functionality.

Implement the hotkey and refresh functionality first.

Test actual game sessions, keyboard conflicts, fullscreen compatibility, focus restoration, refresh failures, caching and application restarts.

Preserve the approved animation, branding, free-to-use model and local-first architecture.

Do not introduce material recurring operating costs without approval.

Report actual implementation evidence, test results and known limitations.

AFKed should feel like part of the gamer's setup, not another application competing for their attention.

**We keep up. You just play.**