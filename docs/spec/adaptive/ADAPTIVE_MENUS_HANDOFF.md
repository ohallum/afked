# ADAPTIVE_MENUS_HANDOFF.md — Adaptive Menus & Game Intelligence: handoff for Claude
Prepared by Grok Bot, Dec 15 2026 (America/Chicago), from Obie's directive (ADAPTIVE_MENUS_DIRECTIVE.md, D26). **Not sent yet.** It goes out with the next release handoff as the "Adaptive per-game menus" headline section, right after repeat offenders (Obie, 11:46 AM CT).

**North star.** Build *one* capability-driven engine that gives every game a menu that feels designed for it: Discover first, then 4–7 destinations in the community's own words, each answering real player questions. No per-game frontends and no one-off fixes. Every rule must also work on games it wasn't written for.

**Before you change anything:** inspect the existing implementation (catalog, per-game profiles, meta packs, topic chips, edition guard, quality gate). Reuse what works, don't rewrite, and don't add features unrelated to adaptive game intelligence (directive §20).

Files that go with this handoff: GAME_CAPABILITY_MATRIX.json · adaptive_nav_config.json · ADAPTIVE_NAVIGATION_SPEC.md · GAME_VALUE_BASELINE.json · GAME_SOURCE_REGISTRY.json (capability_sources_2026_12_15) · QUALITY_SCORING_RUBRIC.md Part 2 · MASTER_TEST_CHECKLIST.md §AM.

## 1. Catalog-wide capability matrix (summary)
114 games profiled: **37 full** (independent research Dec 14–15, GAME_INTELLIGENCE_PROFILES.json) + **77 light** (the rest of the 100-game v0.87 scorecard, 8 section-5 games in the catalog — Path of Exile, Last Epoch, ESO, Hades, Sea of Thieves, No Man's Sky, TEKKEN 8, iRacing — and trending ROB RUN, Hollow Knight: Silksong). Light profiles rest on Steam tags/categories, Google autocomplete demand and curl-checked sources; anything without evidence is Unverified. 7 families, 56 subcapabilities, evidence on every cell (GAME_CAPABILITY_MATRIX.json).

| Family | Essential | Relevant | Optional | Not applicable | Unverified |
|---|---|---|---|---|---|
| competitive | 28 | 33 | 1 | 39 | 13 |
| build | 56 | 38 | 4 | 2 | 14 |
| progression | 20 | 45 | 14 | 0 | 35 |
| economy | 18 | 56 | 5 | 0 | 35 |
| time_sensitive | 29 | 31 | 2 | 0 | 52 |
| creative | 42 | 54 | 11 | 0 | 7 |
| technical | 3 | 84 | 14 | 0 | 13 |

Notable: competitive is **Not applicable for 39 games** (Steam categories show single-player only or no PvP, or the profile says N). Every one of them that was captured still shows a Meta tab. Time-sensitive is Unverified for about half the light catalog (no dated event feed found yet), so it must not create destinations until it is verified.

## 2. Current vs recommended navigation
**What every capture shows (v0.87 → v0.92):** every game gets the same generic tabs (Catch Up, What's New, Meta, Watch, plus Events/Community/Toolkit/Tavern on some). No game has a game-specific primary destination. The community-native labels already exist, but only as a "For <game>" topic-chip row inside Catch Up (41 of 105 captured entries), plus mode/edition chips on Fortnite and Minecraft. **The fastest win is to promote those chips into capability-driven destinations.**

Examples (full list for all 119 entries in ADAPTIVE_NAVIGATION_SPEC.md):
| Game | Today (build) | Recommended | Why |
|---|---|---|---|
| Minecraft | Catch Up, What's New, Meta, Watch, Community, Toolkit (v0.92 (nav_actual.json)) | Discover → Mods → Builds → Farms & Redstone → Seeds & Discoveries → Updates | Players search mods, seeds, shaders, enchantments, farms (autocomplete). There's no competitive meta, and the Meta tab is irrelevant. The labels already exist as Catch Up chips. |
| Call of Duty — Warzone | Catch Up, Meta, Watch, Toolkit (v0.92 (nav_actual.json)) | Discover → Meta & Loadouts → Patch Notes → Ranked → Events → Optimize | v0.92 shows "No meta content for Call of Duty yet" and has no What's New tab. Search demand is "warzone best loadouts / guns / settings". MW4 is live, but the app still frames BO6/BO7. |
| GTA Online | Catch Up, Meta, Watch, Events, Toolkit (v0.92 (nav_actual.json)) | Discover → Weekly Bonuses → Money Making → Vehicles → Businesses & Guides → Updates | Weekly bonuses and money making drive Online (Rockstar Newswire weekly). v0.92 shows an empty Meta tab. Story mode needs Mods/Secrets instead, so the modes are split. |
| Stardew Valley | Catch Up, What's New, Meta, Watch, Toolkit (v0.91) | Discover → Farming & Crops → Money Making → Mods → Guides & Secrets → Updates | Search demand: best crops per season, mods, 1.7 update. No meta, so Meta should be hidden. |
| World of Warcraft (retail: Midnight) | Catch Up, What's New, Meta, Watch, Events, Community, Toolkit (v0.92 (nav_actual.json)) | Discover → Builds & Talents → Raids & Mythic+ → Weekly Reset → Farming → Patch Notes → Addons | Retail players live in talents, M+ and the raid, the weekly reset, gold and addons. v0.92 shows a WoW Forever post on Retail (wrong edition). |
| Hearthstone | Catch Up, What's New, Meta, Watch, Toolkit (v0.92 (nav_actual.json)) | Discover → Meta Decks → Deck Guides → Counters → Card Changes → Ranked & Battlegrounds | The community word is "Meta Decks", backed by deck codes and tier lists. |
| Roblox | Catch Up, What's New, Meta, Watch, Events, Toolkit (v0.92 (nav_actual.json)) | Discover → Trending Experiences → Events & Codes → Guides → Platform Updates | Meta is N/A, and v0.92 shows "No meta content". Value comes from trending experiences and codes. |
| Rust | Catch Up, What's New, Meta, Watch, Toolkit (v0.92 (nav_actual.json)) | Discover → Wipes → Updates → Base Designs → Raiding → Farming | The wipe schedule is the #1 time-sensitive need (forced wipe, first Thursday). There's no wipe destination today. |

## 3. Missing and unnecessary categories
- **Missing destinations:** 312 across 107 captured entries (avg 2.9 each). By family: competitive 92, progression 91, creative 72, economy 36, time_sensitive 33, technical 20, build 13, core 12.
- **Irrelevant Meta tab (capability N/A):** 24 entries: GTA6, OSRS, GTA_SM, RBX, MC, FN_OTHER, DAYZ, RDR2_SM, SDV, PZ, ETS2, DST, ASA, GMOD, ITT, 7DTD, SIMS4, SAT, FG, HK, FAC, SPF, CSK2, CSK.
- **Empty Meta shown in v0.92:** COD_WZ, COD_MP, COD_ZM, GTA_ON, GTA_SM, RBX (CoD: "No meta content for Call of Duty yet"; Roblox: "No meta content"; GTA: empty).
- **Watch/Community as primary tabs:** all captured entries. v0.92 found the same items in Meta and Watch (WoW Forever: 19 duplicate lines; PoE2: 3 shared videos). Keep the access, but drop them as primaries.
- **Tavern in game nav** (WoW Forever): move it to global/social.
- **Content-dependent tabs:** CoD (no What's New, v0.91 and v0.92), GTA V (v0.91 'All caught up', tab gone), WoW Classic (v0.87).
- **Generic 'Meta' needs a community label on 76 entries:** most common 'Builds' ×11, 'Character Builds' ×4, 'Meta & Loadouts' ×4, 'Hero Meta' ×3, 'Weapon Builds' ×3, 'Builds & Talents' ×3, 'Loadouts' ×3, 'Builds & Gear' ×3.
- **Per-game missing/unnecessary lists:** ADAPTIVE_NAVIGATION_SPEC.md, plus adaptive_nav_config.json for the recommended nav.

## 4. Source coverage recommendations (by capability)
Sources should follow capabilities (§14). Per-game URLs (checked with curl Dec 15) are in GAME_SOURCE_REGISTRY.json → capability_sources_2026_12_15. The top 37 keep their per_game.best_sources_by_role.
| Capability | Needs | Priority adds (free/documented only; terms to confirm) |
|---|---|---|
| Competitive | official notes + a stats/tier source + Liquipedia for esports | deadlock-api and tarkov.dev (approved D20); supercombo / tekkendocs (fighting games); aoe2insights; sym.gg (BF6) |
| Build | a build database per game | Maxroll/Mobalytics/Icy Veins (existing); pobb.in; lastepochtools; light.gg + d2foundry (fetch got no response; recheck); karl.gg; darktide.gameslantern; mhwilds.kiranico |
| Economy | a price source wherever trading exists | poe.ninja (PoE1/PoE2), tarkov.dev, OSRS Wiki prices, warframe.market, universalis.app (FFXIV), Tamriel Trade Centre (ESO), backpack.tf (TF2), FUTBIN/FUT.GG |
| Creative / mods | the repository the community actually uses | Modrinth + CurseForge (Minecraft Java), Nexus (Skyrim, FO4, CP2077, BG3 legacy, SDV), SMAPI compatibility (SDV), mods.factorio.com, ficsit.app (Satisfactory), Thunderstore (Valheim, Lethal Company), mod.io (BG3, Ready or Not), Paradox Mods (CS2 — fetch got 406; recheck), Steam Workshop for Workshop games |
| Time-sensitive | feeds with explicit start/end dates | Rockstar Newswire weekly bonuses (GTA/RDO), helldivers.io war status, todayindestiny (D2 reset), fortnite-api shop/news, World of Trucks events, Expedition pages (NMS) |
| Technical | per-game performance notes | PCGamingWiki, official known-issues pages, prosettings (shooters) |
| Progression | a current wiki | wiki.gg / fandom / fextralife / UESP / paradoxwikis (existing link resources) |
20 destinations have no source on file yet (listed in the registry). Their coverage is **Unverified** and they must not be filled with generic news.

## 5. Generalized architecture proposal
**5.1 Capability registry (data, not code).** Extend the existing per-game profile (catalog ids already carry editions, e.g. bnet-wow@retail/@classic/@forever) with:
```
capabilities: { <family>.<subcapability>: { class: E|R|O|N|U, evidence: [..], verified_at } }
labels:       { <destination_key>: "Meta Decks" }          # community terms
modes:        [ {id: "cod@warzone", detect: "...", selectable: true} ]
sources:      { <capability>: [source_ids] }               # capability-based selection
```
Ship it as static JSON in the build (no runtime fetch). adaptive_nav_config.json is a ready-made first draft for review.

**5.2 Navigation engine (one resolver for all games).**
```
nav(game, mode, prefs) =
  [Discover] + top_k( destinations where any mapped capability ∈ {E,R} , order = profile priority ) , 4 ≤ k ≤ 7 (min 2 for narrow games)
  label   = profile.labels[key] ?? library.default
  subcats = profile.subcategories[key]   (reuse today's "For <game>" topic chips)
  hidden  = destinations whose capabilities are all N   -> never rendered
```
The output depends only on (capabilities, mode, user prefs), **never on item counts or source health** (§13).

**5.3 Destination states (one enum, rendered the same everywhere).** not_applicable (hidden) · temporarily_unavailable (source failed: keep the tab, show the last verified items labelled "as of <time>", say why) · no_new_info (sources were checked within the freshness window; nothing new since <date>) · stale (last verified > freshness window; show the age) · loading · unverified (capability is plausible but not verified; hidden by default, listed in debug). "Nothing changed" may only be shown for no_new_info.

**5.4 Relevance ranking (Discover and each destination).**
```
score = 0.20*player_impact + 0.15*actionability + 0.15*time_sensitivity + 0.12*capability_relevance
      + 0.10*freshness + 0.10*source_credibility(S/A/B/C) + 0.08*novelty + 0.05*community_significance + 0.05*time_saved
time_sensitivity = 1.0 if ends ≤ 24h, 0.8 ≤ 72h, 0.5 ≤ 7d, else 0   (needs a verified ends_at)
hard excludes: wrong edition/mode · expired · promo/sponsor/sales brag/trailer · no source link
```
These weights are a starting proposal. Tune them on the fixtures in §9, not on production output. Popularity alone never decides usefulness.

**5.5 Time-sensitive opportunity classification (generic, §18).** Types: daily/weekly reset · XP/money multiplier · limited event · season/league start/end · server wipe · reward/shop rotation · expiring reward/drop/code · free access (free weekend/item) · community goal (Major Order). Required fields: type, mode/edition, starts_at, ends_at|reset_at, action ("run X"), reward ("2× GTA$"), source. No ends_at → it's not an opportunity (treat it as news). If ends_at is past, exclude it. This same classifier serves GTA weekly bonuses, HD2 Major Orders, WoW weekly reset, PoE leagues, Rust wipes and FN quests. **No per-game special cases.**

**5.6 Modes/editions (§11).** Use the detected edition where it's reliable (WoW editions, Minecraft Java javaw.exe vs Bedrock). Where the process can't tell (CoD WZ/MP/ZM, GTA Online/Story, RDR2 Story/Online), ask once at the first briefing, remember the answer locally, and show a small switcher in the header. Never mix modes. Fix CoD's title identity too: MW4 has been live since early November, but the catalog still has BO6/BO7 entries.

## 6. Existing components to reuse (based on what we can see; verify in code)
| Component | Evidence | Reuse for |
|---|---|---|
| internal/quality + cmd/qualitygate (12 rules, live on all 156 catalog games, baseline locked v0.92) | your v0.92 release message | add rules R8–R12 (§7); block on regressions |
| docs/LEARNED_RULES.md (R1–R7, one per root-cause class) | v0.92 release message | amend R1/R2, add R8–R12 |
| Sibling/edition guard (v0.91 P0 fix: Classic reads Wowhead Classic, MH World drops Wilds…) | v0.91 release message | mode/edition scoping of destinations and sources |
| Catalog per-game profiles (156 `profs` ids) and meta packs (`gm` map: 34 ids, e.g. bnet-wow@forever → wowhead-forever, icyveins-forever…) | Dec 12 extract /workspace/afked-ranked/catalog_summary.json | capability registry + capability-based source selection |
| "For <game>" topic chips in Catch Up | v0.87/v0.91 OCR (41 entries) | destination labels and subcategories |
| Fortnite mode chips, Minecraft All/Java/Bedrock chips | v0.87/v0.91 OCR | mode selector pattern |
| Events tab, Toolkit, local state.json/settings.json | Dec 12 extract | Events & Resets destination; local mode/pin memory (no accounts) |
| Feed scheduler with ETag/staggering (refresh-schedule.json) | Dec 12 extract | source caching for new capability sources |
| GAME_SOURCE_REGISTRY.json (QA) | box | source picks per capability |
There's no copy of LEARNED_RULES.md, the Go source or the v0.92 kit on our side (the kit was downloaded to Obie's PC for install only). **Inspect the code first** and treat package names other than internal/quality and cmd/qualitygate as unknown.

## 7. Proposed learned-rule amendments
**R1 (amended): the card, Discover lead and Next Move carry gameplay intelligence.** An item qualifies if it is (a) a gameplay change (balance, mechanics, content, mode, map, economy) **or (b) a time-bound gameplay opportunity**: an activity with a verifiable start/end or reset that names what to do and what you get (double/bonus rewards, weekly bonuses, Major Orders, league/season start, weekly-reset priorities, expiring free rewards or drops with a stated end). These stay excluded: trailers/teasers, store and cosmetic sales, sponsorships, sales or record brags, creator-monetisation and developer-platform news, esports results outside the Esports destination, and any "opportunity" with no end date or no action. *Gate:* every card/Next Move item is classed gameplay_change or gameplay_opportunity; every opportunity has a future ends_at/reset_at plus an action and a reward; 0 expired items.

**R2 (amended): Meta is capability-driven and never mandatory.** A meta-type destination exists only if the profile marks competitive_meta, or a build capability (character builds, weapon loadouts, deck builds, team comps, building designs), as Essential or Relevant. Its label is the community term from the profile (Meta & Loadouts, Meta Decks, Meta Comps, Builds, Builds & Talents, Blueprints, Farming Strategies, Mods & Assets…). If the capability is **Not applicable**, show no tab and no fallback content. If it's **applicable but has no verified data**, keep the tab with an honest state (temporarily unavailable / no new info / stale with date / unverified). Never fabricate or pad. Coverage is measured only over applicable games. *Gate:* 0 meta-type tabs on N/A games; 0 empty applicable tabs without a state; label = profile label.

**New rules, one per §17 check family** (numbered after your R1–R7; renumber if needed):
- **R8 Capability accuracy.** Every destination maps to an E/R capability with an evidence pointer. A genre tag alone is never evidence. Essential capabilities must have a destination. *Checks:* unsupported capability · missing verified capability · capability inferred only from genre.
- **R9 Adaptive navigation.** Discover first, then 4–7 primaries (min 2 for narrow games). Labels come from the profile. No destination for an N/A capability. No two destinations with the same purpose (e.g. two guide areas, Meta + Watch showing the same videos). *Checks:* irrelevant tab · missing important category · wrong terminology · duplicate navigation · excessive primaries.
- **R10 Player intelligence.** The top item of each destination answers one of its questions. Next Move fits the game and mode. Every recommendation cites a source, so none is fabricated. A high-impact item (a patch that changes play, or an opportunity ending ≤72h) appears in Discover's top 3. *Checks:* low-value primary content · missed high-impact intelligence · irrelevant Next Move · fabricated recommendation.
- **R11 Source quality.** Each E/R capability has ≥1 source of the right type. No source feeds a capability the game lacks. A source's edition scope matches the entry (extends the edition guard). Coverage without a source is labelled unverified. *Checks:* missing applicable source · irrelevant source · unverified coverage · wrong edition.
- **R12 Navigation stability.** Nav is a pure function of capabilities, mode and prefs. Any nav change between builds needs a changelog line. Stale content shows its age. "No updates" appears only after a successful check within the freshness window. *Checks:* source-dependent navigation · unexplained menu changes · unlabelled stale content · false no-updates message.

## 8. Quality-gate requirements
**Objectively testable (put these in internal/quality + cmd/qualitygate, on every catalog game):**
1. No meta-type tab on games whose meta/build capabilities are all N (R2). 2. The label equals the profile label (R9). 3. Primary count is within limits (R9). 4. No duplicate destination keys, and no item or video hash in two destinations (R9). 5. The resolved nav is identical across 3 loads **and** with each source forced to fail (R12). 6. Every empty destination carries one of the 6 states (R12). 7. "Nothing changed" only appears with a successful fetch inside the freshness window (R12). 8. Every opportunity has a future ends_at/reset_at, an action and a reward (R1). 9. No card/Next Move item in an excluded class (R1). 10. Each item's edition/mode scope equals the entry's (R11). 11. Each E/R capability has ≥1 mapped source (R11). 12. Each destination has a capability with evidence (R8).
**Subjective (independent fixtures, the rubric and beta testing, never the production classifier alone):** whether content is truly actionable (§8 questions), Discover ranking quality, how natural the terminology feels, and repeat-use value. These are scored by QA with QUALITY_SCORING_RUBRIC.md Part 2 and MASTER_TEST_CHECKLIST §AM. Fixture labels come from independent sources (official notes, wikis, price sites), not from AFKed's own output.

## 9. Independent regression fixtures
| ID | Fixture (inputs are recorded snapshots, labelled from independent sources) | Expected |
|---|---|---|
| F1 | Stardew Valley profile (competitive N) | No Meta tab; Discover → Farming & Crops, Money Making, Mods, Guides & Secrets, Updates |
| F2 | Minecraft, edition = Bedrock vs Java | Mods destination uses Marketplace/add-on sources on Bedrock, Modrinth/CurseForge on Java; no cross-edition items |
| F3 | Call of Duty, mode = Warzone, MW4 season post + BO7 post + Zombies Easter-egg post | Meta & Loadouts shows MW4 weapons; BO7 and Zombies items excluded; Patch Notes tab present even with 0 new items (state no_new_info) |
| F4 | GTA Online weekly bonus (ends in 2 days) vs a minor news item published today | Bonus is Discover #1 with its end date. Same bonus with ends_at in the past is excluded |
| F5 | HELLDIVERS 2 Major Order ending in 20 h vs a 5% weapon tweak | Major Order ranks first; weapon tweak goes under Weapon Changes |
| F6 | PoE2 with poe.ninja forced to time out | Economy tab stays, last verified prices shown with "as of", state temporarily_unavailable; nav identical |
| F7 | Hollow Knight, quiet month, source fetch succeeded | no_new_info state with the date of the last change; never "nothing changed" when the fetch failed |
| F8 | Wowhead WoW Forever post fed to WoW Retail | Excluded (extends RT-P01) |
| F9 | Profile with farming capability Unverified | No Farming destination; capability listed as unverified in debug |
| F10 | Rust on forced-wipe week | Wipes is primary #1 and Discover leads with the wipe time |
| F11 | Sponsored creator video / store sale / sales record post | Never a card row, Discover lead or Next Move |
| F12 | Expired event with "end date not stated" (v0.92 PoE2: TGA Twitch Drops) | Excluded from Don't Miss Out and the card |
| F13 | Same video in Meta and Watch (v0.92 WoW Forever) | Shown once, in one destination |

**Holdout games** (not used to write the rules; test after implementation, QA labels expected behaviour from independent research before scoring): Balatro, Lethal Company, Manor Lords, Risk of Rain 2, Vampire Survivors, Lost Ark, Halo Infinite, Brawlhalla, Frostpunk 2, DARK SOULS III. All are in AFKed's catalog (Dec 12 extract) and not profiled in GAME_CAPABILITY_MATRIX.json. Also test: a quiet period, a major patch, a new season, an expired event, a wrong edition and an incomplete profile (§18).

## 10. Prioritized implementation tickets
| # | Phase | Pri | Ticket | Done when |
|---|---|---|---|---|
| T1 | 1 Audit | P0 | Inspect existing catalog, profiles (156), meta packs, topic chips, mode/edition chips, edition guard and quality gate. Write a 1-page map of what becomes the capability registry/nav engine | Map in docs/quality; no code change |
| T2 | 1 Audit | P0 | Import GAME_CAPABILITY_MATRIX.json + adaptive_nav_config.json as a reviewed fixture; diff against existing profiles; list conflicts and Unverified cells | Conflict list returned to QA |
| T3 | 2 Foundation | P0 | Capability registry: extend the per-game profile with capability classes + evidence, community labels, subcategories, modes, capability→sources | Registry loads for all catalog games; static JSON |
| T4 | 2 Foundation | P0 | **R2 amendment**: capability-driven meta destination; hidden on N/A; honest states on applicable-but-empty | 0 meta tabs on N/A games (MC, RBX, SDV, GTA Story…); CoD shows no "No meta content" |
| T5 | 2 Foundation | P1 | Navigation engine: Discover + 4–7 primaries from capabilities, community labels, topic chips → subcategories | adaptive acceptance rows in §11 pass |
| T6 | 2 Foundation | P1 | Destination states (6) and nav independent of item counts/source health | CoD/GTA keep Patch Notes when empty; F6/F7 pass |
| T7 | 2 Foundation | P1 | Mode/edition entries: CoD WZ/MP/ZM (MW4 current), GTA Online/Story, RDR2 Story/Online; one-time picker remembered locally; keep FN/MC chips | F2/F3 pass; 0 cross-mode items |
| T8 | 3 Intelligence | P1 | **R1 amendment** + generic time-sensitive opportunity classifier (ends_at, action, reward) | F4/F5/F10/F12 pass on ≥3 games each |
| T9 | 3 Intelligence | P1 | Relevance ranking for Discover and destinations (§5.4) | Discover top item = fixture expectation on F4/F5/F10 |
| T10 | 3 Intelligence | P1 | Capability-based source selection + add free/documented mod, economy and competitive sources (§4) | Each E/R capability on top 37 has ≥1 source; 20 gaps resolved or labelled unverified |
| T11 | 4 Validation | P1 | Gate rules R8–R12 + the 12 objective checks (§8) in internal/quality + cmd/qualitygate | Gate report shows counts; release blocks on regressions |
| T12 | 4 Validation | P1 | Fixtures F1–F13 + holdout games in testdata (labels from independent sources) | All pass; holdouts reported separately |
| T13 | 2 Foundation | P2 | Watch/Community → per-destination video slots + Discover "Worth watching"; dedupe (D18) | F13 passes; no Meta/Watch duplicates |
| T14 | 3 Intelligence | P2 | Destination content templates answering the §8 questions (named unit + number + date + link) | QA §AM-5 pass rate ≥80% on the cohort |
| T15 | 4 Validation | P2 | Catalog-wide before/after Game Value (QA runs §AM) | Report vs GAME_VALUE_BASELINE.json |
| — | 5 Personalization | deferred | Optional interests, pinned categories, local-only personalization | Only after the default experience is consistently valuable |

## 11. Before / after acceptance criteria
| Game / entry | Before (evidence) | After (pass test) |
|---|---|---|
| Minecraft | Catch Up, What's New, Meta, Watch, Community, Toolkit (v0.91); Meta irrelevant | Discover → Mods, Builds, Farms & Redstone, Seeds & Discoveries, Updates; **no Meta**; Java/Bedrock respected |
| Stardew Valley | Generic tabs incl. Meta (v0.91) | No Meta; Farming & Crops, Money Making, Mods (SMAPI compatibility), Guides & Secrets, Updates |
| Call of Duty | Catch Up, Meta ("No meta content"), Watch, Toolkit (v0.92); no MW4 | Mode picker once; Warzone → Meta & Loadouts (MW4 guns + attachments), Patch Notes, Ranked, Events, Optimize; Patch Notes visible even when quiet |
| GTA Online / GTA V Story | Empty Meta (v0.92); What's New missing (v0.91) | Online → Weekly Bonuses first, Discover #1 = current weekly bonus with end date; Story → Mods, Secrets & Guides; no empty Meta |
| WoW Retail / Classic / Forever | Generic tabs; Forever post on Retail (v0.92 P0) | Retail → Builds & Talents, Raids & Mythic+, Weekly Reset, Farming, Patch Notes, Addons; Classic and Forever each edition-scoped; 0 cross-edition items |
| Hearthstone / TFT | "Meta" label | "Meta Decks" (deck codes) / "Meta Comps" |
| Roblox | Meta shown with "No meta content" (v0.92) | No Meta; Trending Experiences, Events & Codes, Guides, Platform Updates |
| HELLDIVERS 2 | Meta tab; Major Orders only a chip (v0.87) | Major Orders destination; Discover leads with the active Major Order and its end time |
| Rust | No wipe destination (v0.91) | Wipes primary #1 with the next forced wipe date |
| Any game, source outage | Tabs can disappear (CoD, GTA) | Nav identical with sources forced off; stale label with time; no false "nothing changed" |
| Holdouts (10) | Not profiled | Same R2/R9/R12 pass rates as the cohort |
| Scores | Game Value baseline avg 52.2 (provisional, 34 games), 0 games ≥ 85 | Proposed: no top-37 game below 60; median ≥ 75; flagships (WoW Forever, WoW, CoD, PoE2) ≥ 75 after phases 2–3 |

## 12. Performance and infrastructure
- The capability registry and nav config ship as static JSON with the build. Nav resolution happens locally at launch with **no extra network calls**. Cached load stays < 1 s (current target).
- New capability sources reuse the existing scheduler (ETag/If-Modified-Since, staggered polling). Prefer documented free APIs and RSS (Modrinth, poe.ninja, tarkov.dev, OSRS Wiki prices, warframe.market, universalis, helldivers.io), and respect robots, rate limits and attribution. Link to originals rather than republishing.
- **No paid APIs, accounts or new servers without Obie's approval.** Reddit API use still waits on ToS approval. Personalization and mode memory stay local (settings/state files), with no tracking.
- Images in new destinations: reserve sizes and lazy-load (the open P1 smooth-scroll issue).

## 13. Baseline Game Value (provisional, top 37)
Formula and evidence: QUALITY_SCORING_RUBRIC.md Part 2 §2.4; per-component evidence in GAME_VALUE_BASELINE.json. **Average 52.2 over 34 games (PROVISIONAL).**

| Game | Game Value | Band | QA total (basis) | G1 nav | G2 act | G3 src | G4 disc | G5 acc | G6 term | G7 stab | G8 simp | G9 rep |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| World of Warcraft: Forever | **74** | needs substantial improvement (60-74) | 86 (v0.91) | 7 | 18 | 13 | 14 | 9 | 1 | 5 | 3 | 4 |
| Dead by Daylight | **71** | needs substantial improvement (60-74) | 73 (v0.91) | 12 | 13 | 13 | 11 | 7 | 1 | 5 | 5 | 4 |
| Warframe | **67** | needs substantial improvement (60-74) | 74 (v0.91) | 12 | 12 | 13 | 10 | 7 | 1 | 5 | 3 | 4 |
| Dota 2 | **67** | needs substantial improvement (60-74) | 73 (v0.91) | 8 | 13 | 13 | 10 | 8 | 1 | 5 | 5 | 4 |
| Apex Legends | **66** | needs substantial improvement (60-74) | 69 (v0.91) | 10 | 12 | 13 | 11 | 7 | 1 | 5 | 4 | 3 |
| World of Warcraft (retail: Midnight) | **63** | needs substantial improvement (60-74) | 75 (v0.91) | 10 | 13 | 13 | 8 | 8 | 0 | 5 | 2 | 4 |
| Slay the Spire 2 | **62** | needs substantial improvement (60-74) | 60 (v0.91) | 10 | 10 | 10 | 10 | 8 | 1 | 5 | 5 | 3 |
| EA SPORTS FC 27 | **62** | needs substantial improvement (60-74) | 68 (v0.91) | 12 | 8 | 12 | 9 | 8 | 1 | 5 | 4 | 3 |
| Marvel Rivals | **62** | needs substantial improvement (60-74) | 68 (v0.91) | 8 | 11 | 13 | 10 | 7 | 1 | 5 | 4 | 3 |
| ARC Raiders | **61** | needs substantial improvement (60-74) | 64 (v0.91) | 8 | 10 | 13 | 9 | 7 | 1 | 5 | 5 | 3 |
| Path of Exile 2 | **61** | needs substantial improvement (60-74) | 74 (v0.91) | 10 | 12 | 12 | 7 | 8 | 1 | 5 | 2 | 4 |
| Overwatch (2) | **60** | needs substantial improvement (60-74) | 70 (v0.91) | 7 | 10 | 12 | 10 | 8 | 1 | 5 | 3 | 4 |
| League of Legends | **60** | needs substantial improvement (60-74) | 65 (v0.91) | 7 | 10 | 13 | 9 | 7 | 1 | 5 | 5 | 3 |
| Diablo IV | **56** | unacceptable (<60) | 58 (v0.91) | 12 | 8 | 12 | 6 | 5 | 1 | 5 | 4 | 3 |
| VALORANT | **56** | unacceptable (<60) | 62 (v0.91) | 7 | 9 | 13 | 8 | 6 | 1 | 5 | 4 | 3 |
| Teamfight Tactics | **54** | unacceptable (<60) | 58 (v0.91) | 8 | 7 | 13 | 7 | 6 | 1 | 5 | 4 | 3 |
| Fortnite | **53** | unacceptable (<60) | 61 (v0.91) | 10 | 8 | 10 | 5 | 7 | 2 | 5 | 3 | 3 |
| Escape from Tarkov | **52** | unacceptable (<60) | 56 (v0.87) | 7 | 6 | 10 | 8 | 8 | 1 | 5 | 4 | 3 |
| Deadlock | **51** | unacceptable (<60) | 55 (v0.91) | 8 | 7 | 11 | 6 | 6 | 1 | 5 | 4 | 3 |
| Rocket League | **50** | unacceptable (<60) | 54 (v0.87) | 8 | 6 | 11 | 6 | 6 | 1 | 5 | 4 | 3 |
| Rainbow Six Siege (X) | **50** | unacceptable (<60) | 55 (v0.91) | 7 | 7 | 12 | 6 | 5 | 1 | 5 | 4 | 3 |
| Delta Force | **48** | unacceptable (<60) | 48 (v0.91) | 10 | 6 | 11 | 5 | 4 | 1 | 5 | 4 | 2 |
| Rust | **48** | unacceptable (<60) | 56 (v0.91) | 4 | 6 | 11 | 7 | 6 | 1 | 5 | 5 | 3 |
| PUBG: BATTLEGROUNDS | **48** | unacceptable (<60) | 55 (v0.91) | 7 | 4 | 11 | 6 | 7 | 1 | 5 | 4 | 3 |
| Old School RuneScape | **45** | unacceptable (<60) | 58 (v0.91) | 0 | 8 | 12 | 5 | 6 | 1 | 5 | 5 | 3 |
| Honkai: Star Rail | **44** | unacceptable (<60) | 49 (v0.91) | 8 | 3 | 9 | 5 | 6 | 1 | 5 | 5 | 2 |
| Hearthstone | **42** | unacceptable (<60) | 45 (v0.91) | 8 | 4 | 11 | 2 | 4 | 1 | 5 | 5 | 2 |
| Roblox | **41** | unacceptable (<60) | 54 (v0.91) | 4 | 3 | 9 | 6 | 7 | 1 | 4 | 4 | 3 |
| Counter-Strike 2 | **41** | unacceptable (<60) | 52 (v0.91) | 3 | 5 | 11 | 3 | 6 | 1 | 5 | 4 | 3 |
| Genshin Impact | **40** | unacceptable (<60) | 40 (v0.91) | 8 | 2 | 7 | 4 | 6 | 1 | 5 | 5 | 2 |
| Grand Theft Auto V / GTA Online | **33** | unacceptable (<60) | 45 (v0.91) | 2 | 2 | 9 | 4 | 6 | 1 | 2 | 5 | 2 |
| Minecraft | **32** | unacceptable (<60) | 41 (v0.91) | 1 | 2 | 7 | 4 | 5 | 2 | 5 | 4 | 2 |
| WoW Classic (all Classic flavors) | **30** | unacceptable (<60) | 26 (v0.91) | 7 | 2 | 6 | 3 | 3 | 1 | 3 | 4 | 1 |
| Call of Duty (Modern Warfare 4 / Warzone / DMZ) | **26** | unacceptable (<60) | 35 (v0.91) | 1 | 2 | 7 | 2 | 4 | 1 | 2 | 5 | 2 |
| AION 2 | — | not scorable: no AFKed capture on the box (not in Dec 12 catalog extract or never captured) |  |  |  |  |  |  |  |  |  |  |
| World of Tanks | — | not scorable: no AFKed capture on the box (not in Dec 12 catalog extract or never captured) |  |  |  |  |  |  |  |  |  |  |
| Grand Theft Auto VI | — | N/A: not on PC |  |  |  |  |  |  |  |  |  |  |
