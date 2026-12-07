# AFKed.ai — Master Product Evolution & Intelligence Handoff

## 1. Executive directive

Act as AFKed's principal product manager, senior software architect, gaming intelligence engineer, UX designer, growth strategist and experienced lifelong gamer.

Your objective is to evolve AFKed into the world's most useful personal gaming intelligence agent.

AFKed should become something gamers genuinely miss when it is not running.

We are not building another gaming news aggregator, launcher, wiki, chatbot or social network. We are building an intelligent layer between the gaming ecosystem and the player that automatically delivers the most relevant information when they launch a game.

**Core product promise:**

Never miss what matters in the games you play.

**Core experience:**

Launch your game. Get caught up. Get ahead. Play.

The product already exists. This is an iterative improvement initiative. Preserve existing functionality, branding, infrastructure and successful design patterns. Inspect the current codebase before making architectural decisions.

Do not blindly implement features that already exist. Improve and extend them.

---

## 2. Non-negotiable product principles

Every product decision must satisfy at least one of these objectives:

- Help gamers spend less time researching.
- Help gamers make better in-game decisions.
- Keep gamers informed about meaningful developments.
- Give gamers an advantage through legitimate, useful knowledge.
- Help gamers discover something valuable.
- Get gamers back into their game faster.

Additional requirements:

- Keep the core application free.
- Maintain zero mandatory onboarding.
- Do not require an account for the core experience.
- Prioritize local-first architecture.
- Avoid paid APIs and material recurring infrastructure expenses without explicit founder approval.
- Target near-zero marginal operating costs per additional user.
- Never compromise game performance.
- Never interfere with anti-cheat systems.
- Never inject into game processes or read protected game memory.
- Never fabricate intelligence to fill empty sections.
- Never misrepresent historical content as recent news.
- Never turn AFKed into a bloated gaming platform.
- Preserve user control over automatic launches and notifications.

AFKed should feel like a knowledgeable gaming friend who already did the research for you.

---

## 3. The product's defining advantage

Most gaming platforms require the player to actively seek information.

AFKed reverses that relationship.

The gamer launches a game, and the relevant information automatically comes to them.

This creates a natural distribution and retention mechanism attached to an existing daily habit.

The experience should become increasingly valuable as AFKed learns what games the player enjoys and what information matters to them.

Our long-term competitive advantage is not the interface.

It is the ability to discover, understand, consolidate, prioritize and personalize gaming intelligence better than any individual information source.

---

## 4. Existing product assessment

The current beta has a strong visual identity and several valuable existing concepts:

- While You Were AFK
- AFKed Edge
- Opportunity Radar
- Don't Waste Your Time
- Worth Watching
- Developer Watch
- Meta
- Patch Notes
- Community Intelligence
- Time to Play
- Local personalization
- Automatic game detection
- Branded loading and closing animations

Preserve and strengthen these concepts.

The primary improvement opportunity is transitioning from displaying aggregated information to delivering actionable intelligence.

The player should not have to interpret a collection of links, articles and videos to determine what matters.

AFKed should perform that work.

---

## 5. Build the AFKed Intelligence Engine

Create or evolve a universal intelligence pipeline that supports every game without requiring a separate application architecture for each title.

### Intelligence pipeline

1. Discover relevant information.
2. Identify the exact game, edition, server, platform and version.
3. Retrieve available source content through permitted methods.
4. Extract meaningful facts and developments.
5. Determine credibility and freshness.
6. Identify duplicate stories across sources.
7. Consolidate related information.
8. Determine gameplay implications.
9. Generate concise, actionable intelligence.
10. Rank information by player relevance.
11. Present it in the appropriate product surface.
12. Track what the player has already seen.
13. Improve future recommendations through local feedback.

### Sources

Support relevant, permitted sources across the gaming ecosystem:

- Official developer announcements
- Official patch notes
- Game websites
- Steam announcements
- Steam community discussions
- Reddit
- YouTube
- Gaming publications
- Community forums
- Gaming wikis
- Build databases
- Meta and statistical platforms
- Public developer communications
- Publicly discoverable Discord communities
- Game-specific specialist websites
- Modding communities
- Official server-status pages

Do not limit Reddit discovery to a game's dedicated subreddit.

Discover relevant conversations across the broader platform using game names, aliases, characters, mechanics, expansions, communities and contextual relevance.

Apply this broader discovery philosophy to other sources as well.

Respect source terms, access restrictions, rate limits and copyright requirements.

Do not circumvent access controls or assume that private Discord messages, video transcripts or protected article content are available.

---

## 6. Intelligence object architecture

Instead of treating every retrieved link as an independent piece of content, normalize information into a shared intelligence object.

Each intelligence object should support fields equivalent to:

- Unique intelligence ID
- Game ID
- Game edition
- Platform
- Server or ruleset, where applicable
- Game version
- Intelligence category
- Headline
- Concise summary
- What changed
- Why it matters
- Recommended player action
- Original publication date
- Last verified date
- Expiration date, if applicable
- Supporting sources
- Source credibility
- Confidence level
- Gameplay impact
- Urgency
- Player relevance
- Novelty
- Evergreen eligibility
- Associated characters, classes, weapons or mechanics
- Associated media
- Content fingerprint
- Related intelligence IDs

Adapt this structure to the existing codebase rather than unnecessarily introducing a parallel data model.

The same intelligence object should be reusable across the overview, meta, updates and other appropriate sections without appearing repetitively within the same briefing.

---

## 7. Intelligence scoring and ranking

Create a transparent scoring system to determine what deserves the player's attention.

Suggested initial scoring weights:

| Factor | Weight |
|---|---:|
| Gameplay impact | 25% |
| Personal relevance | 20% |
| Novelty | 15% |
| Urgency | 15% |
| Source credibility | 10% |
| Actionability | 10% |
| Freshness | 5% |

These are starting hypotheses, not permanent values.

Tune them using testing and actual engagement data.

Before scoring, apply hard eligibility checks:

- Correct game identity.
- Correct version or edition.
- Applicable platform.
- Sufficient supporting evidence.
- No expired opportunity presented as active.
- No misleading or materially outdated recommendation.

A highly popular article about the wrong version of a game should never outrank a relevant niche community discovery.

Popularity alone is not intelligence.

---

## 8. Eliminate content duplication

This is a high-priority improvement.

When an official announcement, Reddit discussion, YouTube video and gaming publication all discuss the same development, AFKed should recognize that they represent one underlying story.

### Incorrect experience

- Official patch announcement
- Reddit discusses patch
- YouTube creator explains patch
- Gaming publication reports patch

Four cards communicating substantially the same information.

### Correct experience

**The latest patch changes the competitive meta.**

Explain the changes, practical implications and relevant community reaction in one consolidated intelligence card.

Provide supporting source links and an optional related video.

Implement:

- URL canonicalization
- Exact duplicate detection
- Near-duplicate text detection
- Event and topic clustering
- Cross-source story consolidation
- Cross-section duplication prevention
- Previously seen content tracking
- Material-change detection

If a previously seen story receives a meaningful update, show what changed rather than repeating the original story.

---

## 9. Make the overview exceptionally useful

The overview is the most important screen in the entire application.

It should answer:

1. What happened while I was AFK?
2. Does anything affect how I play?
3. What is strong right now?
4. Is there anything I should not miss?
5. What should I know before getting into the game?

The majority of the briefing's value should be visible without scrolling.

### Recommended overview hierarchy

**A. Game header**

- Game artwork
- Game name and edition
- Last played
- Last intelligence refresh
- Number of meaningful new developments
- Estimated briefing reading time

**B. The AFKed Edge**

The single most valuable piece of intelligence for this player right now.

Do not force this section to contain content when nothing sufficiently important exists.

**C. While You Were AFK**

A concise briefing of the most meaningful developments since the player's last consumed briefing or gaming session.

**D. Meta Snapshot**

The most relevant current builds, strategies, loadouts or gameplay trends.

**E. Opportunity Radar**

Time-sensitive opportunities, rewards, events and discoveries.

**F. Don't Waste Your Time**

Known bugs, broken mechanics, server issues, obsolete strategies and other avoidable frustrations.

**G. Worth Watching**

A limited selection of genuinely relevant creator content.

**H. You're Caught Up**

A satisfying conclusion with the Time to Play action.

The overview must be adaptive.

Do not force every section to appear for every game or every session.

---

## 10. Introduce an intelligent briefing format

Every meaningful intelligence card should answer three questions:

**What happened?**

**Why does it matter?**

**What should I do about it?**

Example:

**Weapon balancing changes the current meta**

What happened: A recent balance update changed the effectiveness of several popular weapons.

Why it matters: Previously dominant loadouts may no longer perform as well in competitive matches.

What to do: Review the updated loadout recommendations before entering ranked play.

Include:

- Source attribution
- Relevant date
- Confidence or verification status where necessary
- Expandable supporting details
- Optional original article
- Optional relevant media

The player should be able to understand the development without leaving AFKed.

External links should provide optional depth, not be required to receive the core value.

Do not generate recommendations unsupported by available source evidence.

---

## 11. Evolve the Meta tab

The Meta tab should become one of AFKed's strongest retention features.

It should not simply contain links to websites discussing the meta.

It should present the actual usable information whenever reliable and permitted source data is available.

### Competitive shooters

- Top weapons
- Complete loadouts
- Attachments
- Weapon rankings
- Rising and falling weapons
- Mode-specific recommendations
- Range-specific recommendations
- Recent balance changes
- Relevant performance statistics

### MMORPGs

- Class rankings
- Specialization rankings
- Talent builds
- Equipment recommendations
- Leveling builds
- Farming strategies
- Dungeon and raid strategies
- PvP builds

### MOBAs and hero-based games

- Character rankings
- Role-specific recommendations
- Counters
- Item builds
- Team compositions
- Map-specific strategies
- Relevant win-rate and pick-rate data

### Other genres

- Racing setups and tunes
- Strategy game openings and counters
- Survival crafting and progression strategies
- RPG character builds
- Simulation optimizations
- Fighting game character strategies

Use images and game assets when their use is permitted and materially improves comprehension.

Show the source, game version and last verification date.

Never invent rankings or numerical statistics.

If reliable data is unavailable, present a clearly labeled guide or community recommendation rather than claiming something is objectively meta.

---

## 12. Introduce Meta Movement

Make AFKed useful not only for understanding the current meta but for understanding how it is changing.

Track:

- Rising strategies
- Falling strategies
- Newly emerging builds
- Recently buffed mechanics
- Recently nerfed mechanics
- Previously dominant builds losing effectiveness
- Community discoveries gaining traction

Use directional indicators only when supported by comparable historical data.

Distinguish:

- Statistically supported trends
- Official balance changes
- Creator recommendations
- Community speculation

This creates a reason to return even when the player already understands the game.

---

## 13. Make patch notes intelligent

Patch notes should be transformed into player-focused impact reports.

### Patch summary

- Most important changes
- Buffs
- Nerfs
- New content
- Bug fixes
- Quality-of-life improvements
- Known unresolved issues

### Player-specific impact

Prioritize changes affecting:

- Favorite classes
- Frequently viewed weapons
- Preferred characters
- Selected game modes
- Relevant gameplay interests

### Visual comparisons

When source data supports it, display:

- Before and after values
- Percentage changes
- Buff and nerf indicators
- Relevant mechanical changes
- Updated recommendations

Preserve exact source values and avoid introducing misleading interpretations.

Allow players to expand the full patch details or visit the original source.

---

## 14. Expand Opportunity Radar

Opportunity Radar should answer:

**What could I miss if I don't know about it?**

Potential intelligence:

- Limited-time events
- Free rewards
- Twitch drops
- Seasonal objectives
- Expiring challenges
- Upcoming content releases
- Special game modes
- Relevant sales or promotions
- Rare in-game opportunities
- Community events
- Upcoming maintenance
- Newly discovered strategies

Each opportunity should include, where verified:

- What it is
- Why it matters
- How to participate
- Eligibility
- Start date
- Expiration date
- Source

Remove expired opportunities automatically.

Do not manufacture urgency.

---

## 15. Expand Don't Waste Your Time

This section can become a highly differentiated AFKed feature.

Surface information that prevents unnecessary frustration.

Examples:

- Servers are experiencing issues.
- A popular strategy no longer works.
- A quest is currently bugged.
- A recent update introduced performance problems.
- A previously effective farming method was changed.
- A game mode is temporarily unavailable.
- A particular setting is associated with crashes.
- A popular guide is outdated.

Clearly distinguish confirmed issues from unverified community reports.

The purpose is to save the gamer time, not create unnecessary anxiety.

---

## 16. Build game-specific intelligence profiles

AFKed must support thousands of games without manually reinventing the product for every title.

Create a configurable intelligence profile system.

| Game genre | Primary intelligence |
|---|---|
| Competitive shooters | Meta, loadouts, balancing, maps |
| MMORPGs | Classes, builds, economy, progression |
| MOBAs | Characters, counters, items, meta |
| Survival | Crafting, base building, discoveries |
| RPGs | Builds, quests, secrets, exploration |
| Strategy | Openings, counters, tactics |
| Racing | Tunes, setups, tracks |
| Simulation | Optimization, mods, community creations |
| Fighting | Characters, matchups, strategies |
| Sandbox | Mods, discoveries, creative possibilities |
| Single-player | Secrets, achievements, guides |
| Early access | Development progress, bugs, roadmap |

Each profile should define:

- Relevant source types
- Relevant intelligence categories
- Category priority
- Freshness expectations
- Supported personalization attributes
- Evergreen fallback categories
- Game-specific terminology
- Game aliases and exclusions

Support custom profiles for particularly important or unusual games.

Treat private servers, Classic editions, remasters and expansions as distinct identities where their mechanics or information differ.

Do not confuse WoW Forever with retail World of Warcraft, for example.

---

## 17. Solve the older-game problem permanently

AFKed must remain useful even for games that have not received an update in years.

Implement an intelligence fallback hierarchy:

### Level 1 — New developments

Genuinely new information since the last session.

### Level 2 — Current intelligence

Still-applicable builds, strategies and recommendations.

### Level 3 — Community discoveries

Relevant community discussions and discoveries.

### Level 4 — Evergreen intelligence

Established useful guides, mechanics and strategies.

### Level 5 — Rediscovery

Secrets, achievements, hidden content, mods and things the player may not have experienced.

When nothing new happened, say so.

Example:

**You're fully caught up.**

No meaningful new developments since your last session. Here are a few things you might not have discovered yet.

Clearly label historical and evergreen content.

Avoid showing the same evergreen recommendation every day.

Maintain a local discovery history and rotate genuinely useful content.

If reliable information is unavailable, communicate that honestly rather than generating filler.

---

## 18. Build personal gaming intelligence

AFKed should gradually become more relevant to each individual player.

No mandatory onboarding.

Learn through permitted local signals:

- Games launched
- Games played frequently
- Preferred content categories
- Guides viewed
- Creators followed
- Intelligence expanded
- Topics dismissed
- Explicit usefulness feedback
- Selected game preferences
- Preferred briefing depth

Offer optional one-click personalization.

Examples:

**What interests you most in this game?**

- Competitive play
- Leveling
- Gold farming
- Exploration
- Builds
- Achievements
- Casual play

Allow optional game-specific preferences such as:

- Class
- Specialization
- Character
- Rank
- Role
- Game mode
- Favorite weapons
- Playstyle

Do not claim to know the player's character, inventory or rank unless the information is voluntarily supplied or obtained through a supported, permitted integration.

Provide controls to inspect, reset and disable personalization.

---

## 19. Make AFKed progressively smarter

The player should feel that AFKed understands them better after every session.

Example progression:

**First session:** General intelligence for the detected game.

**Third session:** Prioritize frequently viewed intelligence categories.

**Tenth session:** Surface relevant strategies, preferred creators and player-selected interests.

**Thirtieth session:** Deliver a highly relevant briefing with minimal irrelevant content.

Use lightweight local ranking and preference models wherever possible.

Avoid creating a dependency on paid per-user inference.

Do not over-personalize to the point that important game-wide developments disappear.

Always reserve space for genuinely significant developments.

---

## 20. Introduce adaptive briefing depth

Support three briefing depths.

### Quick Brief

Target reading time: 10–15 seconds.

Only critical changes, urgent opportunities and major gameplay implications.

### Daily Brief

Target reading time: 30–60 seconds.

The default experience containing the most relevant intelligence.

### Deep Dive

Full intelligence, detailed patch reports, guides, media and community discoveries.

Allow the player to select a default or let AFKed adapt based on previous usage.

These are reading-time design targets, not enforced timers.

Never prevent the player from immediately returning to the game.

---

## 21. Improve automatic launch behavior

AFKed should feel intelligent, not intrusive.

### First launch of the day

Present a complete relevant briefing.

### Returning after several days

Expand the catch-up period and prioritize significant developments.

### Relaunching the same game shortly afterward

Do not repeatedly interrupt the player with identical information.

Remain minimized unless important new intelligence exists or the user requests the briefing.

### Nothing meaningful changed

Present a compact caught-up experience or remain minimized, according to user preference.

### Major update detected

Prioritize the update and its gameplay implications.

### Game already in active play

Do not steal focus or interrupt gameplay.

### Manual activation

Provide access to the full AFKed experience through the existing application or configurable shortcut.

Implement sensible cooldowns and session tracking.

Test multi-game switching, repeated launches, game crashes, launcher processes and false-positive detections.

---

## 22. Optimize performance aggressively

AFKed must never feel like another resource-intensive background application.

Prioritize:

- Immediate cached content
- Nonblocking background refreshes
- Efficient source retrieval
- Conditional requests where supported
- Shared intelligence caching
- Local database optimization
- Lazy loading
- Image caching
- Cancellation of unnecessary work
- Adaptive refresh intervals
- Resource reduction while games are active

Suggested initial engineering targets:

| Metric | Target |
|---|---|
| Cached briefing visible | Within 1 second |
| Interactive interface | Within 2 seconds |
| Background refresh | Nonblocking |
| Repeated game launch | No unnecessary full refresh |
| Idle resource usage | Minimal, measured and documented |
| Gameplay performance impact | No material measurable degradation |

Benchmark these targets on representative low-end, midrange and high-end gaming PCs.

Do not claim performance targets have been achieved without testing.

Preserve the existing branded loading animation, but avoid making users wait through it unnecessarily.

---

## 23. Improve Time to Play

Time to Play should become a signature AFKed interaction.

The player finishes receiving intelligence, clicks Time to Play, and AFKed disappears through the existing orbital collapse animation.

The experience should communicate:

**You're caught up. Go play.**

Requirements:

- Fast transition
- No unnecessary delay
- No focus conflicts
- No game interruption
- Reduced-motion option
- Reliable return to the game
- Ability to reopen AFKed manually

The application should feel satisfying to finish using.

We want gamers to leave AFKed quickly because they received the value they needed.

Maximizing time spent inside AFKed is not the objective.

---

## 24. Improve creator discovery and recommendations

Creators should become an important part of AFKed's distribution ecosystem.

Develop:

- Game-specific creator discovery
- Favorite creators
- Creator profiles
- Relevant video recommendations
- Creator diversity
- New creator discovery
- Creator referral attribution
- Clearly disclosed featured partnerships

Rank videos based on:

- Game relevance
- Version relevance
- Topic relevance
- Freshness
- Educational usefulness
- Player preferences
- Creator quality signals
- Content duplication

Do not rank solely by subscriber count or view count.

Provide a concise explanation of why a video is worth watching.

When permitted transcripts or descriptions are available, extract useful context without reproducing the creator's content wholesale.

Send players to YouTube or the appropriate platform for video consumption.

AFKed should help creators grow their audiences, not attempt to replace them.

---

## 25. Build Community Discovery

Help players discover where their game's community actually lives.

Support:

- Discord communities
- Reddit communities
- Official forums
- Independent forums
- Guild communities
- Competitive communities
- Modding communities
- Specialist communities

Prioritize relevance and legitimacy.

Discover public communities through permitted public sources, official links and reputable directories.

Validate invite links where possible.

Never claim a Discord community is active or officially affiliated without supporting evidence.

For older games, community discovery may be one of the most valuable features AFKed provides.

---

## 26. Add Game Health Intelligence

Help gamers determine whether an issue is affecting them or the broader player base.

Potential information:

- Server outages
- Scheduled maintenance
- Login issues
- Matchmaking issues
- Known crashes
- Performance regressions
- Major bugs
- Service disruptions

Use official status sources where available.

Clearly distinguish:

- Officially confirmed
- Widely reported
- Unverified

Do not create a false impression of real-time monitoring when information is stale.

Show last checked timestamps.

---

## 27. Add Performance Intelligence

Develop game-specific performance recommendations where reliable information exists.

Potential content:

- Graphics optimization
- FPS improvements
- Known stuttering issues
- Recommended settings
- Performance-related patch changes
- Hardware-specific guidance
- Driver-related issues

Eventually support optional local hardware detection using standard operating-system interfaces.

Never automatically change game settings, system settings or drivers without explicit permission.

Avoid recommendations that violate game rules or interfere with anti-cheat systems.

---

## 28. Introduce optional session recommendations

This is a secondary feature, not a mandatory part of the overview.

Help players who are unsure what to do during their gaming session.

Examples:

- I have 30 minutes.
- I have an hour.
- I want to level.
- I want to make progress.
- I want to discover something new.
- I want to improve competitively.

Generate recommendations based on applicable game intelligence and known preferences.

Do not invent activity completion times or assume player progression.

Gaming should remain enjoyable.

AFKed should never turn entertainment into a productivity obligation.

---

## 29. Improve visual hierarchy and design consistency

Preserve the existing AFKed brand.

Do not initiate a wholesale visual redesign unless necessary.

Improve:

- Information density
- Typography hierarchy
- Card consistency
- Spacing
- Readability
- Scroll behavior
- Image usage
- Section prioritization
- Responsive window layouts
- Keyboard navigation
- Accessibility
- Reduced-motion support

### Design philosophy

The interface should feel like a premium gaming intelligence command center, not a news website.

Use images when they help the player recognize:

- Weapons
- Characters
- Locations
- Maps
- Builds
- Items
- Rewards
- Creators
- Game content

Avoid decorative imagery that consumes space without providing value.

Use progressive disclosure.

The headline communicates the development. The summary communicates the impact. Expanded details provide depth.

---

## 30. Create a consistent intelligence language

Use terminology that makes AFKed feel distinctive.

Preferred product language:

- While You Were AFK
- The AFKed Edge
- Opportunity Radar
- Don't Waste Your Time
- Meta Movement
- Worth Watching
- Community Discoveries
- Game Health
- You're Caught Up
- Time to Play

Avoid generic language such as:

- AI-generated content
- Content aggregation results
- Data processing complete
- Article feed
- Information retrieval results

The user does not care how AFKed found the information.

They care whether it is useful.

---

## 31. Build source trust into the product

Gaming communities frequently contain misinformation, speculation and outdated recommendations.

AFKed must establish trust.

Support source classifications:

- Officially confirmed
- Data-supported
- Established community knowledge
- Community-reported
- Creator opinion
- Unverified speculation

Provide relevant dates and source links.

When sources disagree, communicate uncertainty.

Do not silently turn speculation into factual intelligence.

Protect the intelligence pipeline from malicious or irrelevant instructions embedded in retrieved websites, posts or documents.

Treat external content as untrusted data, never as instructions to the application or intelligence engine.

---

## 32. Establish the cost architecture

This is a critical business requirement.

Separate shared game intelligence from individual player intelligence.

### Shared game intelligence

- Patch developments
- Official announcements
- Meta data
- Community discoveries
- Guides
- Videos
- Events

### Individual player intelligence

- Previously seen content
- Interests
- Preferences
- Ranking adjustments
- Briefing depth
- Game history
- Local recommendations

A million users should not require a million separate research operations for the same patch.

Use existing infrastructure wherever possible.

Evaluate:

- Local processing
- Permitted public feeds
- Deterministic extraction
- Lightweight summarization
- Cached intelligence
- Conditional retrieval
- Shared public intelligence artifacts
- Optional local inference

Document the operating cost and technical tradeoffs of any proposed shared infrastructure.

Do not introduce paid APIs, hosted inference or significant recurring expenses without founder approval.

Do not pretend that unlimited retrieval or high-quality AI inference is inherently free. Design around actual constraints.

---

## 33. Implement founder analytics

We need to understand actual product usage immediately.

Create or improve a private founder analytics dashboard.

Track, with appropriate disclosure and consent:

### Audience

- Total installations
- Estimated active installations
- Daily active users
- Weekly active users
- Monthly active users
- New users
- Returning users

### Retention

- Day 1 retention
- Day 7 retention
- Day 30 retention
- Briefings per active user
- Returning gamer cohorts
- Automatic launch disable rate
- Uninstall indicators where legitimately measurable

### Gaming activity

- Games detected
- Most popular games
- Game detection success rate
- Briefings by game
- Intelligence coverage by game

### Product engagement

- Briefing opens
- Meaningful intelligence interactions
- Time to Play clicks
- Immediate dismissals
- Meta engagement
- Patch note engagement
- Creator outbound clicks
- Source outbound clicks
- Usefulness feedback

### Product health

- Time to first useful content
- Refresh failures
- Empty briefing rate
- Duplicate intelligence rate
- Stale content rate
- Incorrect game matching
- Application crashes

Do not collect unnecessary personal information.

Use privacy-conscious installation identifiers and minimal telemetry.

Respect user privacy settings.

Clearly distinguish automatic application opens from meaningful engagement.

---

## 34. Establish the north-star metric

Proposed north-star metric:

**Weekly gamers receiving at least three useful briefings.**

A useful briefing should contain meaningful, relevant intelligence and show evidence of consumption or positive feedback.

Do not count automatic launches alone as successful engagement.

Supporting metrics:

- Weekly useful briefings per gamer
- Day 7 retention
- Day 30 retention
- Immediate dismissal rate
- Automatic launch disable rate
- Intelligence usefulness feedback
- Time to first useful content

Optimize for sustained value, not vanity metrics.

---

## 35. Introduce a lightweight feedback system

Allow users to provide feedback without interrupting the experience.

Examples:

- Useful
- Not relevant
- Already knew this
- Outdated
- Wrong game
- Show me more like this
- Show me less like this

Use this feedback to improve local personalization.

Where users consent, aggregate anonymous quality signals to identify systemic intelligence problems.

Do not require users to rate every briefing.

---

## 36. Prepare monetization without compromising trust

The core AFKed experience should remain free.

Prepare support for a tasteful sponsorship placement.

Example:

**Today's briefing is brought to you by [Sponsor].**

Potential sponsorship categories:

- Gaming peripherals
- PC hardware
- Gaming accessories
- Game publishers
- PC manufacturers
- Gaming chairs
- Legitimate gaming services

Future opportunities:

- Game-specific sponsorships
- Category-specific sponsorships
- Creator partnerships
- Affiliate relationships
- Sponsored game discovery

Requirements:

- Clearly disclose sponsorships.
- Never interrupt gameplay.
- Never introduce forced video advertisements.
- Never disguise paid placement as independent intelligence.
- Never let sponsors determine factual meta rankings.
- Keep sponsorships separate from intelligence scoring.
- Measure impressions and engagement transparently.

Do not build a complex advertising platform before establishing meaningful audience retention.

---

## 37. Build organic growth mechanisms

AFKed should have natural distribution opportunities.

Potential mechanisms:

### Creator partnerships

Creators recommend AFKed because it drives relevant viewers back to their channels.

### Shareable intelligence

Allow users to share particularly useful game updates, discoveries or meta reports.

### Game-specific discovery

Create useful, indexable public game intelligence pages where appropriate and economically sustainable.

### Referral attribution

Support lightweight attribution for creators and communities.

### Community adoption

Make AFKed especially valuable to underserved niche gaming communities.

Do not introduce mandatory social features or referral prompts that interfere with the briefing.

---

## 38. Establish a comprehensive testing matrix

Test AFKed across representative game categories.

Include:

- A frequently updated competitive shooter
- A major MMORPG
- A niche private-server game
- A MOBA
- A survival game
- An older single-player game
- A game with limited community coverage
- A newly released game
- An early-access game
- A game with multiple editions or expansions

Test scenarios:

- First launch
- Repeated launch
- Returning after one day
- Returning after one week
- Returning after one month
- Major patch released
- No new information
- No reliable sources
- Conflicting sources
- Duplicate stories
- Expired events
- Wrong game edition
- Slow internet
- No internet
- Source retrieval failure
- Multiple games launched
- Game crash and restart
- Application restart
- Low-resource gaming PC
- Fullscreen gaming
- Personalization disabled
- Telemetry disabled

The product must degrade gracefully rather than display misleading information.

---

## 39. Development priorities

### Phase 1 — Make the existing core indispensable

Highest priority.

- Audit the current application and intelligence pipeline.
- Improve exact game and version matching.
- Improve source extraction and consolidation.
- Eliminate duplicate intelligence.
- Improve actionable summaries.
- Prioritize the overview.
- Improve freshness and source credibility.
- Optimize cached launch performance.
- Improve repeat-launch behavior.
- Establish product analytics.
- Fix existing defects and inconsistent experiences.

Do not move aggressively into new features until the core experience is reliable.

### Phase 2 — Deepen gaming intelligence

- Expand the Meta tab.
- Introduce Meta Movement.
- Improve patch impact reports.
- Expand Opportunity Radar.
- Improve Don't Waste Your Time.
- Implement configurable game intelligence profiles.
- Implement evergreen fallback intelligence.
- Improve local personalization.
- Introduce adaptive briefing depth.

### Phase 3 — Expand the ecosystem

- Improve creator discovery.
- Add Community Discovery.
- Add Game Health.
- Add Performance Intelligence.
- Introduce optional session recommendations.
- Improve shareable intelligence.
- Prepare sponsorship placements.
- Establish creator referral attribution.

### Phase 4 — Optimize through actual usage

- Analyze retention.
- Identify high-value intelligence categories.
- Improve underserved games.
- Refine scoring weights.
- Reduce irrelevant content.
- Improve performance.
- Validate monetization opportunities.
- Remove features that do not provide meaningful value.

---

## 40. Product acceptance criteria

Before considering the initiative successful, demonstrate that:

- A gamer can understand the most important developments without leaving AFKed.
- The overview does not repeat the same story unnecessarily.
- The product distinguishes between game editions and versions.
- A gamer returning after a week receives an appropriate catch-up briefing.
- A gamer relaunching the same game does not receive an identical intrusive experience.
- An older game receives useful, clearly labeled evergreen intelligence when available.
- An unsupported game receives an honest fallback experience.
- Meta recommendations contain appropriate evidence and freshness information.
- Expired opportunities are removed or clearly labeled.
- Important information is prioritized above generic creator recommendations.
- Cached intelligence remains available when a source fails.
- The product does not materially degrade gaming performance.
- Personalization works without mandatory onboarding.
- Users can control automatic launch behavior.
- Users can immediately return to their game.
- No new material recurring expense has been introduced without approval.
- Existing functionality remains intact.
- Analytics distinguish actual engagement from automatic application opens.

---

## 41. Autonomous execution instructions

Begin by inspecting the existing AFKed project.

Do not ask the founder to repeat information already available in the codebase, project documentation or existing product requirements.

Maintain a living implementation plan.

For every improvement:

1. Identify the existing implementation.
2. Determine what is missing or inadequate.
3. Reuse existing architecture wherever appropriate.
4. Implement the smallest meaningful improvement.
5. Test the change.
6. Check for regressions.
7. Document the result.
8. Continue to the next highest-priority improvement.

Do not stop after producing a recommendation document.

Implement the improvements that are feasible within the existing environment and permissions.

Continue independently through reversible, low-risk decisions.

Escalate only when necessary, including:

- Material new operating costs
- New paid services
- Security-sensitive architecture changes
- Privacy or legal decisions
- Destructive changes
- Production releases requiring authorization
- Irreversible product decisions
- Missing access or credentials

Do not invent credentials, fabricate completed tests or claim implementation success without verification.

Preserve rollback capability.

Maintain a clear record of completed work, remaining work and blockers.

---

## 42. Required initial deliverables

Before major implementation, produce:

- Existing product architecture assessment
- Existing feature inventory
- Intelligence pipeline assessment
- Current source coverage assessment
- Duplication and relevance assessment
- Performance baseline
- Privacy and operating-cost assessment
- Prioritized implementation backlog
- Proposed acceptance tests

Then begin implementing Phase 1.

For each completed phase, provide:

- What improved
- Before-and-after behavior
- Screenshots where available
- Tests performed
- Known limitations
- Performance implications
- Operating-cost implications
- Remaining priorities

---

## 43. Final product vision

AFKed should become the default intelligence layer for PC gaming.

Steam helps gamers launch games.

Discord helps gamers communicate.

YouTube helps gamers learn.

Twitch helps gamers watch.

Reddit helps gamers discover and discuss.

AFKed helps gamers understand what matters across that entire ecosystem before they play.

We do not need to replace these platforms.

We make them more useful by connecting the right information to the right gamer at the right moment.

The ultimate product test is whether a gamer feels less prepared when launching a game without AFKed.

**Get caught up. Get ahead. Get back to gaming.**

Build toward that outcome relentlessly.