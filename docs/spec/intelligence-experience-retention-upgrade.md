# AFKed — Product Intelligence, Experience & Retention Upgrade

## Master implementation directive

Evolve the existing AFKed application from a game-specific information dashboard into a personalized, actionable gaming intelligence agent.

Our north star:

**Make every gaming session better because AFKed exists.**

Our product promise:

**Never fall behind in the games you love.**

This is an iteration of the existing AFKed application. It is not a rebuild.

## 1. Mandatory preflight

Before implementing anything:

- Read the existing master project documentation.
- Read all previous handoffs and architecture decisions.
- Inspect the current codebase.
- Identify the current version, existing services, components, data models and source adapters.
- Determine which requirements in this handoff already exist.
- Reuse and improve existing functionality.
- Document gaps, conflicts and dependencies.
- Preserve all completed work unless a specific change is justified.
- Maintain a single authoritative product roadmap.

Do not create parallel systems that duplicate existing functionality.

Do not assume the proposed concepts in this handoff describe existing implementation details.

## 2. Non-negotiable constraints

AFKed remains free.

The product must remain virtually zero-cost to operate as the user base scales.

Do not introduce:

- Paid APIs.
- Cloud AI inference.
- Per-user processing charges.
- New recurring infrastructure expenses.
- Mandatory accounts.
- Invasive telemetry.
- Game memory reading.
- DLL injection.
- Automated game configuration changes.
- Anti-cheat bypasses.
- Unauthorized scraping.
- Circumvention of third-party access restrictions.

Use local processing, local storage, existing infrastructure, permitted feeds, direct links, deterministic logic and conservative caching.

Do not assume that free third-party endpoints support unlimited traffic.

Any material recurring expense requires explicit owner approval.

## 3. Preserve the existing product

Preserve:

- Branding and dark visual identity.
- Automatic game detection.
- Launch-triggered briefings.
- Existing supported game coverage.
- Current source integrations.
- Existing content and caching infrastructure.
- Local personalization.
- Keyboard shortcuts.
- Overlay position and sizing.
- Windows startup preferences.
- Per-game controls.
- Privacy controls.
- Existing game-specific content.
- Time to Play action.

Maintain backwards compatibility with existing local user data and preferences.

## 4. Establish one shared intelligence engine

All tabs should consume a common normalized content model.

Extend existing models where possible rather than replacing them.

Relevant fields may include:

- Canonical content ID.
- Canonical game ID.
- Franchise ID.
- Edition and version.
- Game mode.
- Content category.
- Content title.
- Source URL.
- Source name.
- Publication date.
- Last checked date.
- Relevant patch or season.
- Compatibility status.
- Source reliability.
- Relevance confidence.
- Content importance.
- Evergreen status.
- Event expiration date, when applicable.
- Previously displayed status.
- User feedback.
- Saved status.
- Provenance for extracted claims.

Distinguish retrieved content, cached content, official announcements, community recommendations and generated discovery links.

Generated links must never be represented as retrieved or verified intelligence.

## 5. Game identification and relevance

Improve exact-game identification using existing game detection.

Distinguish:

- Individual game.
- Franchise.
- Edition.
- Remaster.
- Expansion.
- Season.
- Game mode.
- Official and community-operated versions.

For example, do not treat all World of Warcraft versions as interchangeable.

Do not assume Call of Duty multiplayer and Warzone share identical strategies or balance changes.

When game identity is ambiguous, prioritize safe franchise-level resources and offer optional correction.

Never invent the detected game version.

## 6. Overview experience

Transform Overview into a concise pre-game intelligence briefing.

Primary objectives:

- Tell the user what matters.
- Explain why it matters when supported.
- Provide a direct action.
- Minimize time spent reading.
- Make it easy to dismiss and play.

Show up to three to five meaningful items, depending on briefing preferences.

Do not fill the briefing with low-value items to meet a quota.

Suggested content priority:

1. Important game changes.
2. Relevant gameplay and balance changes.
3. Verified limited-time opportunities.
4. Useful new strategies.
5. Important technical issues or improvements.
6. Personalized discoveries.

Keep evergreen resources available below the briefing or through secondary navigation.

Eliminate unnecessary empty space.

Replace the completed progress indicator with an unobtrusive last-checked status.

Fix redundant session-related language.

Time to Play must remain immediately accessible.

## 7. Smart briefing modes

Introduce optional briefing preferences:

- Smart: show when meaningful information exists.
- Every launch: show the current briefing.
- Returning player: show after an extended break.
- Manual: only show when opened by the user.

Preserve existing preferences during migration.

Do not silently change the behavior of existing users.

Avoid showing identical automatic briefings repeatedly.

Always allow the keyboard shortcut to open AFKed manually.

Implement launch deduplication and configurable cooldown behavior.

Smart mode must distinguish genuinely new developments from previously displayed content.

## 8. Session-aware intelligence

Use existing local session history to adjust the experience.

Suggested starting thresholds:

- Same day: suppress repetitive automatic briefings.
- 1–3 days: concise recent developments.
- 4–14 days: relevant changes and discoveries.
- 15–30 days: expanded catch-up.
- 30+ days: returning-player resources.
- 180+ days: major changes and reintroduction resources.
- First detected session: beginner-friendly resources.

Treat these as configurable rules.

First detected session does not necessarily mean first-ever gameplay.

Do not claim the user is a beginner unless known.

Never fabricate personal progress, character details, equipment or completed quests.

## 9. Meta experience

Prioritize exact-game and exact-mode content.

Evaluate patch compatibility.

Group content into:

- Verified current recommendations.
- Recently published recommendations.
- Potentially outdated recommendations.
- Evergreen strategies.

Publishing after a patch does not automatically prove compatibility.

Avoid presenting creator opinions as verified facts.

If no reliable current meta information exists, communicate that clearly and provide relevant discovery links.

Promote actionable meta videos above outdated articles where appropriate.

## 10. Optimize tab

Introduce a dedicated Optimize experience using existing components.

Initial categories:

- Higher FPS.
- Better graphics.
- Competitive visibility.
- Controller settings.
- Mouse and keyboard settings.
- Known issues and fixes.
- Accessibility.
- Compatibility for older games.

Categories must adapt to the game.

Implement in stages:

Stage A: game-specific discovery links and verified resources.

Stage B: local hardware detection using supported operating-system interfaces.

Stage C: optional hardware-aware search queries.

Stage D: locally saved preferences and resources.

Hardware information must remain local by default.

Before sending hardware details through an external search, clearly indicate the information being shared.

Never automatically modify game files, graphics settings, registry settings or drivers.

Do not promise specific FPS improvements without appropriate evidence.

## 11. Genre-aware content

Create or extend the existing game classification system.

Support genre-specific categories.

FPS:

- Loadouts.
- Competitive settings.
- Balance.
- Strategies.

MMO:

- Progression.
- Class builds.
- Events.
- Farming.
- Economy.
- Addons.
- Communities.

RPG:

- Builds.
- Mechanics.
- Quests.
- Exploration.
- Spoiler-safe resources.

Survival:

- Crafting.
- Base building.
- Progression.
- Resources.

Racing:

- Car setups.
- Track strategies.
- Controls.
- Performance.

Strategy:

- Build orders.
- Faction guides.
- Tactics.

Older games:

- Compatibility.
- Established strategies.
- Mods.
- Technical fixes.
- Active communities.

Support hybrid genres and unknown classifications.

Use a useful generic fallback when genre confidence is low.

## 12. Community experience

Preserve the zero-cost direct-link strategy.

Organize discovery around user intent.

Categories should include, when relevant:

- What's trending.
- Tips and discoveries.
- Find players.
- Strategies.
- Known issues.
- Community highlights.
- Mods and customization.

Generate relevant Reddit discovery links across the broader platform, not exclusively dedicated game subreddits.

Distinguish exact-game and franchise-level searches.

Use verified Discord community links from permitted sources.

Display actual community names when known.

Do not invent server names, member counts or activity.

Do not describe a community as official unless verified.

When direct community links are unavailable, provide clearly labeled discovery options.

## 13. Videos experience

Preserve the existing thumbnail-driven visual presentation.

Improve ranking and classification.

Organize by:

- Get better.
- Optimize.
- Catch up.
- Discover.
- Entertainment and commentary.

Rank actionable relevance above raw popularity for the overview.

Use popularity metrics only when reliably available.

Do not claim most watched or trending without sufficient evidence.

Avoid overrepresentation of individual creators when suitable alternatives are available.

Do not penalize relevant creators merely to force diversity.

Respect game version, patch compatibility and spoiler preferences.

## 14. Updates and patch intelligence

Evolve Patches into Updates.

Classify changes accurately:

- Gameplay buffs.
- Gameplay nerfs.
- Balance adjustments.
- Performance.
- Visual improvements.
- Bug fixes.
- Quality of life.
- New content.
- Competitive changes.

Do not classify visual improvements as gameplay buffs.

Deduplicate extracted changes.

Validate numerical comparisons.

Show source attribution and publication dates.

Avoid repeating the same change in the summary, highlights and detailed list unless the user explicitly expands it.

Do not claim complete patch coverage when only partial source data was processed.

## 15. Evergreen and older-game experience

Every supported game should have useful navigation even when recent content is unavailable.

Fallback hierarchy:

1. Relevant current intelligence.
2. Recent compatible resources.
3. Verified evergreen resources.
4. Game-specific technical resources.
5. Established guides and communities.
6. Dynamically generated discovery links.

Clearly label historical information.

Do not fabricate recent developments.

Do not show an empty dashboard solely because no recent news exists.

If verified resources are unavailable, show honest discovery options.

For unknown games, allow optional user correction and generate safe title-based searches.

## 16. Personalization

Extend existing local personalization.

Use:

- Session frequency.
- Content categories opened.
- Explicit Useful feedback.
- Not interested feedback.
- Saved resources.
- Previously displayed items.
- Optional user preferences.

Treat clicks as weak preference signals.

Treat explicit feedback as stronger signals.

Avoid permanently suppressing important official updates because of historical behavior.

Allow users to reset learned preferences.

Do not send personalization data to external services.

## 17. Saved resources

Introduce lightweight local bookmarking where appropriate.

Users should be able to save:

- Guides.
- Videos.
- Builds.
- Optimization resources.
- Community links.
- Other useful discoveries.

Organize saved resources by game.

Avoid downloading or reproducing entire third-party content.

Maintain original source links.

Do not create a cloud synchronization requirement.

## 18. My Games

Improve the existing tracked-game experience.

Show:

- Game identity.
- Last played.
- Relevant unread developments.
- Saved resources.
- Returning-player availability.
- Briefing preferences.

Only show update indicators when supported by retrieved or cached evidence.

Do not create artificial unread counts.

Do not build a replacement game launcher.

## 19. Local ranking model

Implement or extend deterministic ranking.

Proposed initial weighting:

- Exact-game relevance: 25%.
- Actionable usefulness: 20%.
- Importance: 15%.
- Freshness: 10%.
- Source reliability: 10%.
- Patch compatibility: 10%.
- Personal interests: 10%.

Use category-specific ranking adjustments.

Apply hard exclusions before ranking:

- Wrong game.
- Incompatible version.
- Expired opportunity.
- Duplicate.
- Blocked source.
- Known irrelevant content.
- Spoilers when restricted.

Do not confuse missing metadata with verified compatibility.

Document scoring rules and make them testable.

## 20. Source access and scalability

Audit all existing source adapters.

For each source document:

- Access method.
- Permission and usage restrictions.
- Rate limits.
- Refresh policy.
- Cache policy.
- Failure behavior.
- Expected request volume.
- Scaling risks.
- Alternative discovery links.

Use conditional requests when supported.

Implement bounded concurrency, backoff, refresh deduplication and negative caching.

Avoid synchronized requests across all installations.

Do not repeatedly fetch sources that are unavailable.

Respect provider restrictions and stop automated access when required.

Direct links must remain available when automated retrieval is unavailable.

Do not introduce a centralized proxy solely to evade source restrictions.

## 21. Performance and overlay behavior

The application should feel immediate.

Proposed performance objectives:

- Cached briefing visible within two seconds on representative supported hardware.
- No blocking of game launch.
- No game-process injection.
- No focus stealing during active gameplay.
- No unnecessary refresh on repeated launches.
- Background refresh only within approved resource budgets.
- Minimal idle CPU and memory usage.

Establish current performance baselines before defining final resource budgets.

Use cached content while refreshing when appropriate.

Clearly distinguish stale, refreshing and unavailable states.

Never show a fake completion percentage.

## 22. Privacy and safety

Preserve existing privacy commitments.

Do not expand filesystem access unnecessarily.

Do not inspect unrelated files.

Do not collect credentials.

Do not transmit game history or personal preferences without consent.

Avoid external search queries containing personal identifiers.

Validate external URLs.

Prevent unsafe URL schemes.

Do not automatically download mods, executables or configuration files.

Maintain user control over all actions.

## 23. Settings improvements

Preserve the existing settings design.

Add only high-value controls:

- Briefing frequency.
- Briefing length.
- Optional interests.
- Spoiler protection.
- Hardware-aware discovery preference.
- Local personalization reset.

Keep onboarding optional.

Use progressive disclosure for advanced settings.

Avoid presenting users with a complicated questionnaire.

## 24. Acceptance criteria

The upgraded product must satisfy the following:

- Existing game detection continues working.
- Existing user settings migrate correctly.
- Existing keyboard shortcuts continue working.
- Existing overlay positioning and sizing continue working.
- Time to Play remains accessible.
- Automatic briefings do not repeat identical information unnecessarily.
- Wrong-game content is excluded in known test cases.
- Patch changes are not duplicated.
- Visual improvements are not incorrectly classified as gameplay buffs.
- Expired events are excluded.
- Outdated meta is clearly labeled.
- Generated links are not represented as retrieved intelligence.
- Older games provide useful discovery options.
- Unknown games degrade gracefully.
- Source outages do not break the application.
- Offline mode remains useful with cached data.
- Spoiler preferences are respected.
- Hardware detection does not modify game settings.
- Personalization remains local.
- No new material recurring expenses are introduced.

## 25. Regression testing

Create representative test fixtures for:

- Frequently updated FPS.
- MMO with multiple versions.
- Single-player RPG.
- Older unsupported game.
- Racing simulator.
- Survival game.
- Unknown executable.
- Ambiguous franchise.
- Newly released game.
- No recent content.
- Stale meta content.
- Duplicate articles.
- Expired event.
- Unavailable Discord link.
- Missing popularity metrics.
- Source rate limiting.
- Offline mode.
- Repeated launches.
- Fullscreen game.
- Existing local-data migration.

Test compact, standard and large overlay sizes.

Test larger text and keyboard navigation.

Test all existing features before release.

## 26. Implementation sequence

Phase 1:

- Audit existing code and documentation.
- Fix relevance, classification, duplication and freshness problems.
- Improve overview.
- Improve loading and completion states.

Phase 2:

- Add Optimize.
- Improve genre-aware categories.
- Improve community and video discovery.
- Implement returning-player and smart briefing modes.

Phase 3:

- Extend local personalization.
- Introduce saved resources.
- Improve My Games.
- Add hardware-aware discovery.
- Add verified opportunities when reliable sources exist.

Do not attempt all phases simultaneously.

Implement coherent increments with regression testing.

## 27. Working instructions

Proceed autonomously on reversible implementation decisions within existing architecture and approved scope.

Do not repeatedly ask the owner about minor design decisions.

When encountering ambiguity:

- Inspect existing documentation.
- Inspect existing implementation.
- Choose the simplest compatible solution.
- Record the decision and reasoning.

Stop for approval when a decision would:

- Introduce recurring costs.
- Change privacy commitments.
- Require unauthorized source access.
- Introduce security or anti-cheat risks.
- Require destructive migration.
- Fundamentally change the product architecture.

Maintain a clear implementation log.

For every completed increment report:

- What changed.
- What was reused.
- What was tested.
- What remains.
- Known limitations.
- Cost implications.
- Any deviations from this handoff.

Do not claim implementation success without verification.

## Final product standard

AFKed must not become another application gamers feel obligated to manage.

It should quietly understand their games, recognize when information matters and deliver useful intelligence at the right moment.

The best AFKed experience may last only 15 seconds.

Those 15 seconds should make the next gaming session better.

Begin by auditing the existing project against this handoff, then implement the highest-priority compatible improvements.