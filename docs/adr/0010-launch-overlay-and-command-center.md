# ADR 0010 — Curated launch overlay + full view (visual handoff v1.1)

Date: 2026-12-07 · Status: Accepted (founder visual handoff v1.1; supplemental handoff v3, Priority 1)

## Decision

- **Two experiences, one engine.**
  - The **launch overlay** is a curated 30–60 second briefing (`internal/layout/brief.go`). It has:
    - a game banner (real art fading into the panel, version, days since last played, truthful status);
    - **The AFKed Edge** beside **Before You Play** (up to 3 takeaways, never repeating the Edge);
    - up to **three modules** chosen by value: Featured Loadout, Don't Waste Your Time, Trending in the Community, Worth Watching, Don't Miss Out, Opportunity Radar;
    - a **slim footer**: "Update Complete." with a short bar and 100% only when checks succeed, "Open AFKed", and a compact 132 × 38 Time to Play button in action purple #6944CC (no full-width bar, no glow).
  - **"Open AFKed"** switches the same window to the **full view**: the tabbed, sectioned briefing (ADR 0007/0009). "View all →" on a module opens its tab. Esc and × dismiss.
  - The separate, searchable command-center window (handoff §04/§06) is the next milestone. It will share the same engine, cache and saved items.
- **Priority 1 engine (`internal/intel/evidence.go`, `internal/briefing/edge.go`):**
  - **Collective Intelligence.** Each story carries its evidence trail: official, report, Reddit thread, video, limitation (from top comments) and counterpoint. Stories about the same subject (key terms such as "Feng 82" or "Kar98k") merge into one card led by the actionable source. Related videos and threads are linked on.
  - **The AFKed Edge** is chosen only when the evidence is strong. It says what was found, why it matters, what to do, confidence, version and timing, with real numbers only. It is never forced.
  - **Opportunity Radar:** claim / try / farm / explore, ranked by benefit, deadline and reliability. Items reported as patched out are excluded.
  - **Don't Waste Your Time:** recent nerfs, guides that predate the patch that changed their subject, rewards that ended in the last week, things reported as no longer working, and known issues.
  - **Actionable loadouts:** builds are extracted only when the source writes them out slot by slot.
- **Tokens (§07):** surface #191922, elevated #232330, 12 px card radii. The tagline is now "Your gaming intelligence agent" (founder, 2026-12-07).
- **Fonts:** Manrope and Inter are the handoff's *proposed* defaults. The overlay still uses Segoe UI, because bundling fonts needs the font files (OFL) to be added to the repo. That is planned.
