# AFKed: In-App Content Consumption Mandate (founder, 2026-12-07)

**North Star:** everything important, right here. Less searching, more playing.

AFKed is the destination, not a directory of links. Every written item (news, Reddit, patch notes, guides, discoveries, meta, optimization, developer announcements, industry news) gets a condensed reading experience inside AFKed whenever enough source content is accessible.

## Interaction hierarchy
1. **Default: read inside AFKed.** The card shows the actual intelligence: facts, context and takeaways.
2. **Read More** expands the digest in place, in the same window. It never opens the browser.
3. **Original Article** is a discreet, labelled external link with attribution.
4. **Watch Video** shows the subject, takeaways where accessible, the creator and timestamps; YouTube opens only on request.
5. **Time to Play** stays reachable throughout.

**Founder amendment (2026-12-07):** clicking a video goes straight to the creator's video on YouTube.

## Multi-source condensation
One digest per development: merge the articles about it, remove repeats, keep unique findings, flag disagreements.

## UI
- Clicking a card opens or expands its digest in AFKed, preserving navigation and scroll position.
- No unnecessary modals; readable text before big thumbnails; external links visually secondary.
- Estimated reading time; headlines that state the finding.
- Existing branding; one shared reader component across every tab.

## Source limits
- Disclose when the full source isn't available; never present metadata-only summaries as full analysis.
- Respect publisher rights and platform rules: condense, don't republish; always attribute.

## Architecture
- Extend the existing engine, cache and UI.
- Prepare and cache digests before launch where possible.
- Stay local-first and near-zero cost.

## Acceptance
- A gamer understands the core written intelligence without leaving AFKed.
- Every tab is audited. A written card that only sends the user elsewhere is an incomplete implementation.

## Conflicts with earlier founder rules (decided 2026-12-07)
1. **Reddit:** the Founder Cost Mandate says Reddit is link-out only (no Reddit requests or content) until an authorized agreement exists. This mandate asks for Reddit posts to be read in-app. **Decision:** Reddit stays link-out (no answer to change it).
2. **Excerpt length:** CLAUDE.md and SOURCES.md limit third-party text to a headline plus a ≤260-character excerpt. In-app digests need more: AFKed's own condensed facts and takeaways, plus a few short attributed quotes. **Adopted by the founder:** AFKed-written condensation is unlimited; verbatim source text is capped at 3 short sentences (≤200 chars each) per source, with attribution and a link.

## Update (founder, 2026-12-10): media articles go to the outlet

"On other things dont show the sources unless its an article, let them go to the article if they want to. I dont want media companies thinking we are taking their traffic off of their websites."

- Only media articles (press, guide and meta sites, trackers) name their source. Official posts, events, community threads and patch notes don't show a source line.
- Opening a media article sends the player to the outlet's own page. AFKed doesn't summarize an article's contents in its rows or reader; it shows its own one-line takeaway and the headline, with "Read on <outlet>".
- Official developer content (patch notes, announcements) still reads inside AFKed. Videos open on YouTube. Reddit stays link-out.
