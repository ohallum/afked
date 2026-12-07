# AFKed intelligence roadmap (living document)

Specs:
- `docs/spec/master-vision-intelligence-v2.md` (v2 directive)
- `docs/spec/supplemental-intelligence-expansion-v3.md` (v3 supplemental)

Status key: **Shipped** = built, tested, verified live in CI · **Built** = tested, awaiting a real-PC check · **Planned** · **Blocked** (needs the founder).

## Directive v2

| Capability | Status | Evidence / note |
|---|---|---|
| Intelligence registry (catalog source profiles, roles) | Shipped | ADR 0008/0009 |
| Multi-source collection, normalised items, cache | Shipped | flagship run: 3–5 source families per game |
| Classification into §27 sections | Shipped | `TestClassifySections` |
| Deduplication / cross-source clustering | Shipped | flagship: 3–9 duplicates merged |
| Value filter, claim labels, value ranking | Shipped | `TestClaimsAndValueFilter`, `TestJunkIsDropped` |
| Before You Play, What to Try Today, time-away modes | Shipped | `TestTimeAwayModesAndBeforeYouPlay`, flagship |
| Patch implications, sized balance changes | Shipped | LoL Riot notes: 6 buffs / 3 nerfs, sized |
| Official pages without RSS | Shipped (Riot, Blizzard) · Blocked (Epic 403 from CI) · Slow (Activision timeout) | flagship |
| Reddit posts + comment TL;DR | Built | Reddit refuses data-centre IPs (429). Needs a home-PC run, and **commercial API approval before public release** |
| YouTube creators ranked by views | Shipped | flagship: SypherPK 3.5M, LoL Esports 727k |
| Real thumbnails, no placeholders | Shipped | Windows self-test: GDI+ draws real Steam art |
| Game Health, Coming Soon, Developer Watch | Shipped | flagship (WoW) |
| Twitch clips | Blocked | Helix API needs an app credential; must use a server-side snapshot like `videosnap` |
| X / Twitter | Blocked | Paid API (founder: later) |
| Discord announcements | Blocked | Needs bots invited to servers, or partnerships |
| Video duration / transcript TL;DR | Blocked | Needs the YouTube Data API (key) and caption access rules |
| Quality benchmarks (§38) | Partial | Flagship report covers source families, non-Steam %, evidence %, duplicates, build ms. Player-rated usefulness needs in-app feedback (v3 §24) |

## Supplemental v3: Priority 1 (in progress)

| Capability | Status |
|---|---|
| Collective Intelligence (supporting / contradicting evidence, limitations, one card) | Built (v0.11), `TestEdgeOpportunitiesWarnings` |
| The AFKed Edge | Built (v0.11): shown only with strong evidence |
| Opportunity Radar | Built (v0.11) |
| Actionable cards (loadouts, builds, how to claim) | Built: loadouts extracted from source text; how-to-claim / eligibility on rewards |
| Don't Waste Your Time | Built (v0.11): nerfs, outdated guides, ended rewards, broken/patched, known issues |
| Reddit / YouTube intelligence, ranking | Built (v0.10–0.11) |

## Visual handoff v1.1

| Item | Status |
|---|---|
| Launch overlay: banner, Edge, Before You Play, 3 modules, slim footer | Built (v0.11), `TestLaunchBriefing`, previews `docs/design/overlay-launch-*.png` |
| Full view via "Open AFKed" | Built (in the overlay window) |
| Separate command-center window: search, Builds/Reddit/YouTube/Twitch/Events/Rewards/Patch Notes, saved items | Next |
| Manrope / Inter fonts | Planned (needs OFL font files added to the repo) |
| Edition / mode resolution (Retail vs Classic etc.) | Planned |

Priorities 2–4 (save for next session, creator consensus, experiments, hidden knowledge, expiration radar, preferences, economy watch, calendar, myth buster, stealth changes, performance, creations, spoilers, Ask AFKed, forecasts, session length, deals) follow in order.

## Decisions waiting on the founder

1. **Reddit:** commercial use of Reddit data requires Reddit's Data API terms (OAuth app plus approval for commercial apps). Needed before public distribution. *(legal / credential)*
2. **YouTube Data API key:** for "top videos from any creator", durations and captions (`docs/proposals/top-videos.md`). *(credential)*
3. **Public static host** for shared manifests: the daily top-videos snapshot and, later, Twitch clips. *(publishing)*
4. **Twitch app credentials** (free), used server-side only. *(credential)*
5. **X API:** paid. Decide later. *(spending)*
