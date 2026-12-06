# ADR 0007 — Wide, sectioned briefing (founder decision)

Date: 2026-12-06 · Status: Accepted (founder override of master handoff §04 width)

## Context
The handoff specified a 320–480 px single-column overlay. Testing on real games
(CoD, MCC), the founder asked for the layout of the approved WoW concept
("needs to be this big"). He also wanted real changes, not PR snippets, and
only information that matters now.

## Decision
- Default overlay width is 760 px (Settings › Size: Compact 400 single column,
  Standard 760, Large 900). The width is capped at about 62% of the work area,
  and the max height is 90%.
- The wide layout (`internal/layout/grid.go`) has these parts:
  - a header with the game name, update count and "While You Were AFK — N days
    (date range)", plus "Update Complete." only after a successful check;
  - tabs for Overview and each non-empty section;
  - The Big Picture;
  - a 2-column grid of sections: Game Updates, Meta Watch, Community Buzz,
    Today's Top Media, Discoveries & Guides, Events & Rewards and In the News.
    Each section card opens its tab.
- Relevance: stories are filtered by `relevantNow` (old maintenance, events and
  community posts drop out; at most 3 older patch/meta items stay). Recency
  decays over about 10 days.
- Skimming: highlights come from the full article body (RSS `content:encoded`,
  Atom content, Steam full text). Prose is split into sentences and scored for
  player relevance: concrete changes, numbers, weapons/loadouts/meta,
  rewards/deadlines. Filler such as intros and "follow us" lines is penalised.
  This is deterministic and local, with no AI API (handoff cost rule).

## Consequences
Compact mode keeps the handoff's single column. Both layouts share the footer,
the honest-freshness states and the sponsor slot rules.
