# ADR 0015: In-app reader (shared digest view)

Status: accepted (2026-12-07). Source: `docs/IN_APP_CONTENT_MANDATE.md`.

## Decision
- **Opening a story stays inside AFKed.** Clicking a story anywhere (Overview, every tab, search, the AFKed Edge's "Read more", the latest patch's "Read the full breakdown") opens the shared reader. It no longer opens the browser.
- **One component.** `internal/layout/reader.go` draws the reader from a `briefing.Digest` (`internal/briefing/digest.go`). The game banner, tabs and footer (Time to Play) stay visible. Back or Esc returns to the same tab and scroll position.
- **What the digest holds:** it is AFKed's own condensation.
  - Key points: counts, sized balance changes, every listed change, deadlines and the sources that reported it.
  - Why it matters and what to do (from the Edge and value reasons).
  - Disagreements between sources.
  - Up to 3 short verbatim quotes per source (≤200 chars each), attributed, never repeating a key point.
  - Estimated reading time.
- **External links are secondary.** "Original article · Source ↗", every other source, or "Watch on YouTube" for videos, each with an "Opens in your browser" tooltip.
- **Honesty.** When AFKed only had a headline and a short excerpt, the reader says so. For videos it says AFKed can't watch them, and shows what the creator says the video covers.
- **Cost.** Local and instant: built from items already fetched and cached (article skimming already runs during refresh). No new requests. $0.

## Amendment (founder, v0.23.1)
Videos open the creator's video on YouTube directly when clicked. They don't go through the reader.

## Not changed
- Reddit stays link-out (founder decision).
- Community links (Discord, subreddits) and "Trending on YouTube" stay external, because they are places to take part.

## Known gaps
- Multi-source digests merge attribution and key points, but quotes come only from the lead report: merged members' highlight sentences aren't kept on the story yet.
- Video timestamps and takeaways need transcripts, which aren't available from the approved sources.
