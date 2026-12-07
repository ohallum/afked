# AFKed.ai — Master UI, Overlay & Animation Handoff

**Status:** Founder-approved creative direction  
**Priority:** High  
**Objective:** Deliver a premium, seamless, entertaining and incredibly valuable gaming intelligence experience.

## 1. Executive Direction

We have established the visual and experiential direction for AFKed.

AFKed should feel like a premium gaming intelligence command center that automatically prepares gamers for their next session.

It should not feel like:

- A news aggregator.
- A Steam news feed.
- A complicated dashboard.
- A generic AI application.
- A traditional loading screen.
- Another application gamers have to manage.

It should feel like something every gamer wants installed on their computer.

Our underlying philosophy:

**We keep up. You just play.**

Our design philosophy:

**90% premium. 10% personality. 100% gamer.**

Preserve existing functional work while implementing the following improvements.

---

# PART ONE — SIGNATURE LOADING ANIMATION

## 2. Approved Animation Direction

The approved animation is the minimal AFKed orbital intelligence synchronization animation.

Do not replace it with a GIF, cartoon, mascot, robot, generic spinner or elaborate illustrated loading screen.

Build the animation natively using lightweight CSS, SVG or an equivalent performant rendering method.

### Visual composition

- Midnight background: #101018.
- Centered lowercase AFKed wordmark.
- “afk” in #A78BFA.
- “ed” in #F5F5FA.
- Period in #A78BFA.
- Subtle purple ambient lighting behind the wordmark.
- Two thin orbital rings rotating in opposite directions.
- Small illuminated particles traveling around the logo.
- Gentle, rhythmic illumination of the wordmark.
- One short rotating sentence underneath.

The wordmark should remain centered and visually stable.

No additional headings, source icons, technical status messages, cards or mascots.

The animation should feel sophisticated, fluid and satisfying.

## 3. Animation Sequence

### Phase 1 — Intelligence Gathering

The AFKed wordmark gently illuminates.

Purple orbital rings rotate around it while small particles travel along their paths.

Display a randomly selected, game-specific loading phrase underneath.

### Phase 2 — Continued Intelligence Gathering

While the briefing is being prepared, smoothly fade between additional loading phrases.

Only one phrase should be visible at a time.

Suggested text transition duration: 300–450 milliseconds.

Suggested message display duration: 2–3 seconds.

These are presentation defaults, not mandatory loading delays.

### Phase 3 — Synchronization

When the intelligence briefing is ready:

- Orbital rings accelerate.
- Particles converge toward the center.
- The rings collapse into the wordmark.
- The wordmark briefly expands and settles.
- A soft purple ripple radiates outward.

The completion effect should feel similar to unlocking an achievement.

### Phase 4 — Update Complete

Display:

**Update Complete.**

Beneath it, animate a thin purple progress bar filling to 100%.

A subtle shimmer should travel across the completed bar.

Display 100% immediately to the right of the bar.

### Phase 5 — Briefing Reveal

Smoothly transition into the game-specific intelligence overlay.

Do not require an additional click to continue.

The entire experience should feel like one continuous interaction.

## 4. Animation Technical Requirements

- Drive completion from actual briefing readiness.
- Never use a fixed artificial loading duration.
- Never delay a ready briefing to finish displaying jokes.
- Prepare and cache intelligence in the background whenever possible.
- Skip the loading sequence when appropriate.
- Support reduced-motion accessibility preferences.
- Avoid rapid flashing.
- Keep CPU and GPU usage extremely low.
- Do not interfere with game performance.
- No sound by default.
- Do not display fake completion percentages.

The 100% signature represents successful completion of the briefing preparation process, not comprehensive knowledge of every available source.

If retrieval fails or coverage is limited, communicate that accurately.

---

# PART TWO — GAMING PERSONALITY ENGINE

## 5. Remove Generic AI Loading Messages

Do not begin every loading sequence with:

“Your AI agent is catching you up.”

Instead, begin with a randomized message relevant to the game being launched.

The user should immediately feel that AFKed understands their game and its community.

Retain “Your Gaming Intelligence Agent” as the application descriptor beside the AFKed logo.

## 6. Brand Voice

AFKed should sound like a knowledgeable gamer with a subtle sense of humor.

A recurring brand expression should be:

**So you don't have to.**

This communicates that AFKed does the research, allowing gamers to spend more time playing.

Humor should reference recognizable gaming culture, terminology, mechanics, memes and community experiences.

Do not make the humor forced, excessively edgy or repetitive.

## 7. Universal Loading Phrase Library

- Reading patch notes so you don't have to.
- Sweating so you don't have to.
- Doing the side quests so you don't have to.
- Grinding Reddit instead of XP.
- Farming intel. Legendary drop pending.
- Speedrunning your gaming research.
- Carrying you through the internet.
- Finding the meta before it gets nerfed.
- Gathering intel. Zero deaths so far.
- Putting skill points into research.
- Reading the comments. Mistakes were made.
- Looting the internet for the good stuff.
- Checking if it's broken or just a skill issue.
- You went AFK. The internet didn't.
- Filtering out the NPC takes.
- Grinding so you can play.
- Checking what got nerfed while you were gone.
- Finding what's actually worth watching.
- Gathering intel. No respawn required.
- Doing the homework so you can play.

## 8. Game-Specific Loading Phrase Libraries

### World of Warcraft

- Standing in Reddit. Not standing in fire.
- Grinding patch notes so you don't have to.
- Doing your information dailies.
- Checking what Blizzard nerfed this time.
- More dots. Less reading.
- Farming intel. No group required.
- Blaming the healer later.
- Gathering intel faster than a dungeon queue.
- Looking for legendary information.
- No rested XP required.

### Call of Duty

- Camping Reddit so you don't have to.
- Sweating on your behalf.
- Checking corners and patch notes.
- Gathering intel. No UAV required.
- Investigating suspiciously good loadouts.
- Reading the comments. Lobby muted.
- Finding the meta before the next nerf.
- Checking what everyone's calling broken.
- Researching instead of rage quitting.

### Halo

- T-bagging the information overload.
- Finishing the fight against clickbait.
- Reading patch notes. Shields up.
- Gathering intel. No respawn required.
- Finding the good stuff. Wort wort wort.
- Searching for legendary intel.

### Fortnite

- Sweating so you don't have to.
- Dropping into Reddit.
- Finding out what Epic vaulted this time.
- Looting the internet for the good stuff.
- Reading patch notes before the storm closes.
- Building a briefing. Not a skyscraper.
- Searching for mythic information.

### Minecraft

- Digging for intel. Not straight down.
- Mining Reddit so you don't have to.
- Looking for diamonds in the patch notes.
- Gathering intel. Creeper-free.
- Crafting something worth your time.
- Smelting information into knowledge.

### League of Legends

- Reading patch notes. Blaming jungle later.
- Farming intel instead of minions.
- Muting all. Reading everything.
- Carrying you through Reddit.
- Checking the meta. FF at 15 denied.
- Checking the buffs. Ignoring the pings.

### Counter-Strike

- Rushing Reddit. Not B.
- Checking corners and patch notes.
- Full buying information.
- Gathering intel. No flashbang required.
- Reading the meta. Saving next round.
- Checking Reddit. No friendly fire.

### Rust

- Raiding Reddit so you don't have to.
- Farming intel instead of scrap.
- Trusting sources. Not naked players.
- Gathering intel before someone takes our base.
- Keeping up while you're AFK. Unlike your base.

### Grand Theft Auto

- Stealing back your gaming time.
- Gathering intel. Wanted level: zero.
- Doing the research. Lester not required.
- Making a getaway from clickbait.
- Reading patch notes. Respecting traffic laws.

### Elden Ring

- Gathering intel. You have not died.
- Rolling through Reddit so you don't have to.
- Searching for information. No summons required.
- Finding the meta. Maidenless or otherwise.
- Gathering knowledge worthy of a Tarnished.

### Old School RuneScape

- Grinding Reddit. Zero XP waste.
- Farming intel. 99 Research incoming.
- Reading patch notes. Buying GF later.
- Doing the grind so you don't have to.
- Leveling your gaming knowledge.

### Rocket League

- Carrying your research. What a save!
- Rotating through Reddit so you don't have to.
- Boosting your gaming knowledge.
- Reading patch notes. Calculated.

### Helldivers 2

- Delivering managed intelligence.
- Spreading democracy across Reddit.
- Gathering intel for Super Earth.
- Reading patch notes. For liberty!

### Overwatch

- Gathering intel. Someone has to play support.
- Reading patch notes. Group up.
- Carrying your research instead of the team.
- Checking who got reworked this time.

### Apex Legends

- Looting Reddit. Dibs on the good stuff.
- Gathering intel. Third-party free.
- Finding legendary information.
- Checking the meta before the ring closes.

### Valorant

- Instalocking knowledge.
- Gathering intel. Spike secured.
- Checking corners and patch notes.
- Reading Reddit so you don't have to.

### Destiny 2

- Grinding intel. Praying to RNGesus.
- Searching for exotic information.
- Checking what Bungie nerfed this time.
- Farming knowledge instead of engrams.

### Diablo and Path of Exile

- Farming legendary intel.
- Grinding through Reddit instead of dungeons.
- Checking builds. Still not enough stash space.
- Looting the internet. No inventory management required.

## 9. Personality Engine Architecture

Create an extensible loading-message registry.

Each message should support:

- Unique message ID.
- Game ID or universal category.
- Game version or franchise applicability.
- Message text.
- Humor category.
- First-launch eligibility.
- Optional seasonal applicability.
- Recently displayed history.

Maintain recently displayed messages locally.

Avoid repeating messages across consecutive launches.

Use a combination of game-specific and universal phrases.

Allow newly supported games to receive their own phrase libraries.

Long-term target: thousands of curated phrases across hundreds of games.

Do not require a paid AI API call every time a loading message is displayed.

---

# PART THREE — NEW GAME DISCOVERY

## 10. Automatic Game Recognition

When AFKed recognizes a game the user has not previously launched:

1. Identify the game at the operating system level.
2. Automatically add it to My Games.
3. Create a local game intelligence profile.
4. Discover relevant permitted information sources.
5. Prepare the first available intelligence briefing.
6. Continue expanding coverage in the background.

No mandatory registration, manual configuration or source selection.

AFKed must never inject into, modify or directly interact with the game.

## 11. First-Time Discovery Animation

Use the same approved orbital animation.

Introduce a special first-launch message:

**New game unlocked: [Game Name].**

Then rotate through discovery-specific phrases.

Examples:

- New obsession detected.
- There goes your weekend.
- Another game? We respect it.
- Your backlog has entered the chat.
- So much for going to bed early.
- New skill tree unlocked.
- Accepting a new quest.
- Learning the meta so you don't have to.
- Finding your new favorite communities.
- You play. We'll do the homework.

When available, incorporate game-specific humor into the discovery sequence.

Finish with the standard Update Complete animation when the first briefing is successfully prepared.

## 12. Unrecognized and Newly Released Games

Do not limit AFKed exclusively to manually configured games.

Build a universal game discovery capability using reliable game identification and permitted external information sources.

For unfamiliar games:

- Verify the game's identity.
- Identify official websites and developer resources.
- Discover relevant communities and creators.
- Find available guides, videos and updates.
- Build a game-specific terminology profile.
- Use universal gaming humor until specific messages are available.
- Cache the resulting intelligence profile locally.

If game identity or information coverage is uncertain, communicate that gracefully.

Do not fabricate content or pretend that full support exists.

Never hold up the gamer while attempting to discover an unfamiliar game's ecosystem.

---

# PART FOUR — APPROVED OVERLAY REDESIGN

## 13. Master Visual Reference

Use the founder-approved Call of Duty dashboard image attached to this handoff as the primary visual reference.

The approved direction includes:

- Premium dark gaming aesthetic.
- Purple AFKed branding.
- Game-specific artwork.
- Modular intelligence dashboard.
- Visually distinct content categories.
- Actual weapon and loadout imagery.
- YouTube video thumbnails.
- Reddit community discussions.
- Events and rewards.
- Compact Time to Play button.

The reference is a design concept, not a verified source of live Call of Duty data.

Do not copy its example statistics, events, builds or headlines into production as factual content.

## 14. Important Modification — Collapsible Sidebar

The permanently visible sidebar in the reference image must be changed.

The sidebar should be hidden by default.

Use a small menu icon near the AFKed logo.

When clicked, a navigation drawer smoothly slides out from the left.

Include:

- Home.
- My Games.
- Discover.
- Guides.
- Builds.
- Videos.
- Community.
- Rewards.
- Events.
- Settings.

The drawer should close when:

- The user selects a destination.
- The user clicks outside it.
- The user presses Escape.
- The user clicks the menu icon again.

Use the available screen space for intelligence, not permanent navigation.

## 15. Header

Keep the header clean and compact.

Include:

- Menu icon.
- AFKed wordmark.
- Your Gaming Intelligence Agent.
- Search, where appropriate.
- Settings.
- Standard window controls.

Remove unnecessary notification indicators unless they serve a real purpose.

Do not introduce additional marketing copy into the application header.

## 16. Game Identity Banner

Display:

- Game title.
- Recognizable game artwork.
- Current season, expansion or version when verified.
- Time since the user last played.
- Relevant game mode or edition when known.

The banner should establish context without consuming excessive vertical space.

Avoid repeating Update Complete in multiple places.

The signature completion indicator belongs in the footer.

## 17. Intelligence Navigation

Use contextual categories based on the game.

For Call of Duty:

- Overview.
- Meta.
- Loadouts.
- Maps.
- Events.
- Rewards.

For World of Warcraft:

- Overview.
- Meta.
- Classes.
- Builds.
- Guides.
- Events.
- Rewards.

For Minecraft:

- Overview.
- Updates.
- Discoveries.
- Builds.
- Guides.
- Community.

Do not force identical categories onto every game.

Hide categories that are irrelevant or lack useful information.

---

# PART FIVE — INTELLIGENCE DASHBOARD

## 18. Dashboard Philosophy

The overlay should not feel like an endless news feed.

It should feel like all the valuable information the gamer needs has been organized for them.

The user should immediately understand:

- What changed.
- What matters.
- What's currently good.
- What they should try.
- What they might miss.
- What the community is discussing.

The experience should deliver meaningful value within the first few seconds.

## 19. The AFKed Edge

The most valuable discovery or development for the player's next session.

This should be the primary intelligence card.

Include:

- Clear headline.
- Short explanation.
- Why it matters.
- Relevant visual.
- Direct action to explore the information.
- Source attribution.

Examples include significant meta changes, powerful builds, valuable discoveries, limited-time opportunities and major updates.

Do not manufacture an Edge card if nothing meaningful is available.

## 20. Quick Intel

A compact collection of the most important developments.

Potential categories:

- Meta shifts.
- Major patch changes.
- Live events.
- Expiring rewards.
- Important discoveries.
- Known game issues.
- Upcoming content.

Each item should communicate the actual takeaway, not merely link to an article.

## 21. Top Builds and Loadouts

Where applicable, show actual actionable builds.

For Call of Duty:

- Weapon image.
- Weapon name.
- Relevant game mode.
- Attachments.
- Build explanation.
- Supporting source.

For World of Warcraft:

- Class and specialization.
- Talent build.
- Gear recommendations.
- Relevant activity.
- Rotation or strategy guidance.
- Supporting source.

The gamer should receive useful information directly inside AFKed.

Do not force them to open five websites to understand a build.

Do not display unsupported rankings, statistics or fabricated recommendations.

## 22. Worth Watching

Include relevant gaming videos from authorized sources.

Display:

- Actual thumbnail.
- Video title.
- Creator.
- Duration.
- Publication date.
- Available engagement information.
- Why it is worth watching.

Prioritize videos that deliver meaningful value or entertainment.

Never display unrelated videos simply because they were uploaded by a creator who sometimes covers the game.

For example, a GTA video should not appear in a Call of Duty briefing unless it has genuine relevance to the topic.

Remove duplicate video recommendations.

## 23. Community Buzz

Reddit should be a major intelligence category.

Do not restrict discovery exclusively to the game's official subreddit.

Discover relevant discussions across permitted Reddit sources and communities.

Use:

- Game name.
- Franchise name.
- Common abbreviations.
- Characters.
- Maps.
- Weapons.
- Classes.
- Expansions.
- Relevant terminology.

Display:

- Discussion headline.
- Community name.
- Publication time.
- Available engagement.
- Concise takeaway.
- Direct source link.

Apply the same broad topic-based discovery philosophy to other supported platforms.

Distinguish relevant game-specific discussions from unrelated franchise content.

## 24. Active Events and Rewards

Show meaningful opportunities the gamer may otherwise miss.

Examples:

- Double XP events.
- Limited-time rewards.
- Seasonal events.
- Twitch drops.
- Free items.
- Community events.
- Upcoming deadlines.

Clearly communicate eligibility, timing and expiration when verified.

Use visual reward imagery when available and permitted.

Never display an event as active without reliable supporting information.

## 25. Additional Intelligence

Support contextual categories such as:

- Community discoveries.
- Hidden knowledge.
- Funny clips and memes.
- Useful guides.
- Developer updates.
- Upcoming content.
- Economy changes.
- Opportunities.
- Things no longer worth doing.
- Community experiments.
- Performance issues.
- Game recommendations.

Not every category needs to appear during every launch.

Prioritize quality and relevance over quantity.

---

# PART SIX — OVERLAY VS. MAIN APPLICATION

## 26. Launch Overlay

The automatic launch overlay should provide the highest-value intelligence immediately.

Characteristics:

- Appears once per recognized game launch.
- Clean, compact and easy to scan.
- No permanent sidebar.
- Limited to the most useful information.
- Supports deeper exploration when requested.
- No unnecessary interactions.
- Easy to dismiss.
- Never automatically reappears after dismissal during the same session.

The overlay should adapt to the user's screen size and available space.

Use a responsive modular dashboard layout.

On wider windows, use two-column intelligence cards.

On narrower windows, use a clean single-column layout.

The overlay should never interfere with actual gameplay.

## 27. Main Application

The main application is the comprehensive gaming intelligence command center.

It can include:

- Complete game libraries.
- Search.
- Full builds and loadouts.
- Expanded Reddit intelligence.
- Video discovery.
- Saved content.
- Guides.
- Historical intelligence.
- Game discovery.
- Settings.

Maintain the same visual design system across both surfaces.

The main application can provide more depth, but the automatic launch overlay must prioritize speed and simplicity.

---

# PART SEVEN — FOOTER AND DISMISSAL

## 28. Signature Footer

Use a slim, sticky footer.

Left side:

**Update Complete.**

A thin purple progress bar with 100% immediately to its right when the briefing has successfully completed.

Right side:

**Time to Play**

The Time to Play button must remain compact.

Suggested dimensions:

- Height: 36–40 logical pixels.
- Width: approximately 120–140 logical pixels.
- Subtle purple background.
- Minimal visual effects.
- No oversized full-width CTA.

The footer should occupy approximately 60 logical pixels.

## 29. Dismissal Behavior

Allow dismissal through:

- Time to Play.
- Window close button.
- Escape key.

Dismiss immediately.

Do not require confirmation.

Do not ask for feedback.

Do not display another marketing screen.

Do not automatically reopen during the same game session.

---

# PART EIGHT — VISUAL DESIGN SYSTEM

## 30. Colors

Primary AFK Purple: #A78BFA

Midnight Background: #101018

Cloud White: #F5F5FA

Action Purple: #6944CC

Graphite: #20202D

Muted Silver: #B9B9CC

Electric Violet: #8B5CF6

Ready Green: #34D399

Warning: #FBBF24

Error: #F87171

Use purple selectively to communicate branding, navigation and interaction.

Use green for verified positive statuses.

Avoid excessive neon outlines, glows and gradients throughout the dashboard.

The loading animation is the primary place where expressive purple lighting should shine.

## 31. Typography and Layout

Use clean, modern typography.

Recommended:

- Manrope for prominent headings and brand presentation.
- Inter for interface text.

Preserve readable text sizes and clear visual hierarchy.

Use:

- Consistent spacing.
- Subtle card borders.
- Moderate corner radii.
- Recognizable imagery.
- Clear section headings.
- Generous breathing room.

Avoid:

- Excessive borders.
- Tiny text.
- Unnecessary badges.
- Duplicate information.
- Giant hero banners.
- Empty cards.
- Generic gradient image placeholders.
- Oversized buttons.

---

# PART NINE — PERFORMANCE AND TRUST

## 32. Non-Negotiable Requirements

AFKed must remain lightweight, local-first and independent of the game.

Do not introduce:

- Game memory reading.
- Game process injection.
- Gameplay automation.
- Game file modifications.
- Mandatory game-specific addons.
- Mandatory accounts.
- Mandatory paid AI dependencies.
- Unapproved recurring infrastructure expenses.

Use authorized information sources and respect platform access, licensing and rate limits.

Prepare intelligence in the background when possible.

Cache relevant information locally.

Do not misrepresent source availability or freshness.

The gamer should never sacrifice game performance to use AFKed.

---

# PART TEN — IMPLEMENTATION PRIORITIES

## 33. Phase One

Implement immediately:

1. Approved orbital loading animation.
2. Game-specific rotating loading phrases.
3. Universal loading phrase fallback.
4. First-time game discovery animation.
5. Hidden slide-out navigation drawer.
6. Compact header.
7. Compact Time to Play footer.
8. Approved intelligence dashboard layout.
9. Responsive overlay sizing.
10. Removal of duplicate and irrelevant content.

## 34. Phase Two

Expand:

1. Game-specific intelligence categories.
2. Actual builds and loadouts.
3. Reddit topic-based discovery.
4. Relevant video intelligence.
5. Events and rewards.
6. Cross-source intelligence synthesis.
7. Universal game discovery.
8. Additional game-specific humor libraries.

## 35. Acceptance Criteria

The implementation is successful when:

- The loading animation matches the approved orbital design.
- The animation feels satisfying without delaying the gamer.
- Loading messages are genuinely game-specific.
- Only one loading sentence is visible at a time.
- Newly recognized games receive a discovery experience.
- The sidebar is hidden by default.
- The dashboard visually resembles the approved reference.
- The intelligence is useful, relevant and sourced.
- Videos and Reddit discussions are not duplicated or unrelated.
- Builds and loadouts contain actionable information.
- The Time to Play button is compact.
- The user can dismiss the overlay instantly.
- The main application and launch overlay serve distinct purposes.
- AFKed does not interfere with gameplay.
- Performance remains lightweight.
- No fictional information is presented as live intelligence.

Test using actual supported games, including World of Warcraft, Call of Duty, Fortnite, Minecraft and Counter-Strike.

Test first-time launches, repeat launches, cached briefings, unavailable sources, unknown games, different screen resolutions and Windows display scaling.

## 36. Execution Instructions

Audit the existing AFKed codebase before implementing these changes.

Preserve working functionality.

Do not unnecessarily rebuild the entire application.

Treat the attached dashboard image and approved orbital animation specification as the primary creative references.

Make reasonable, reversible implementation decisions autonomously.

Only request founder input for material costs, irreversible decisions, missing credentials or significant changes to the approved product direction.

Document completed changes, remaining blockers and test results.

The final experience should make gamers feel that AFKed understands their games, respects their time and delivers information they would otherwise have to spend hours finding themselves.

**We keep up. You just play.**