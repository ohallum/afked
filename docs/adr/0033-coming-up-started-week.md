# ADR 0033: Coming up keeps an announced event for a week

Date: 2026-12-18 · Status: accepted (founder via QA, 2026-12-18 4:58 AM CT; replaces the "start day only" rule of D29)

## Context
D29 (2026-12-15) let a Coming up item with no stated end stay only through its start day. In the v0.94.7-RC2 pass that removed Fortnite's Doctor Doom and Roblox's Giftsplosion the morning after they began, Dec 17, while both were still running. Separately, the header's "N events running" counted any story with an end date (Tarkov's Steam sale), so it could disagree with the Coming up block.

## Decision
- An item the developer announced ahead of its day, with no stated end, stays in Coming up for 7 days. It reads "Started Thu Dec 17", the date its own post states. It reads "Live" only on its start day, or when a later official post still names it.
- An end date stated by another post this week is used and credited: "Live · ends in 13 days, per IGN".
- A notice that something ends (end of support, a shutdown) is never an event.
- The header's "N events running" is the number of Live rows in Coming up, on every game.

## Condition (founder)
It must verify on the live UI in the RC3 pass, with the event count equal to the Live rows in Coming up on every game.

## Code
`briefing.ComingUp`, `startedDays`, `statedEnd`, `reEndNotice`, `Upcoming.When`, and the header count in `layout/brief.go`. Tests: `TestStartedEventsStayAWeek`, `TestEventCountMatchesComingUp`, `TestComingUpSeason41`.
