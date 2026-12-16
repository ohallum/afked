package layout

import (
	"strings"
	"time"

	"afked/internal/briefing"
)

// Discover (founder D29, 2026-12-15): one page for what changed. It opens
// with how long the player was away ("Back from AFK: 7 days"), then what's
// coming up (announced, dated), then "While you were AFK" (the top three,
// ranked by briefing.Compose as before). A game without a profile has no
// What's New tab any more: its patches, latest-patch card and developer
// posts follow on Discover (discoverFold), each story once per screen.

// CatchUpTitle: the catch-up card's heading.
const CatchUpTitle = "While you were AFK"

// ComingUpTitle: the Coming up block's heading.
const ComingUpTitle = "Coming up"

// awayTitle: "Back from AFK: N days" (days since the player last played
// this game), or "Since your last session" under a day or on a first
// session.
func awayTitle(b briefing.Briefing, now time.Time) string {
	if b.AwayFrom.IsZero() {
		return "Since your last session"
	}
	days := int(now.Sub(b.AwayFrom).Hours() / 24)
	if days < 1 {
		return "Since your last session"
	}
	return "Back from AFK: " + count(days, "day", "days")
}

// ComingUpLine: one Coming up row, "Season 41: Eternal Conflict · Fri Dec
// 18 · in 3 days" (or "… · Live").
func ComingUpLine(u briefing.Upcoming, now time.Time) string {
	return u.Name + " · " + u.When(now)
}

// comingUpCard: the announced items of the next two weeks, each with its
// date and countdown, credited to who announced it; a tap opens the post.
func comingUpCard(m Measurer, ups []briefing.Upcoming, w float64, now time.Time) ([]Op, float64, []Hit) {
	if len(ups) == 0 {
		return nil, 0, nil
	}
	T := Theme
	ip := 16.0
	y := ip
	ops := []Op{{Kind: OpText, X: ip, Y: y, Text: ComingUpTitle, Font: FontTitle, Color: T.Text}}
	y += lineH(FontTitle) + 8
	var hits []Hit
	for k, u := range ups {
		if k > 0 {
			ops = append(ops, Op{Kind: OpLine, X: ip, Y: y, W: w - 2*ip, H: 1, Fill: T.Divider})
			y += 8
		}
		rowY := y
		col := T.AccentSoft
		if strings.HasPrefix(u.When(now), "Live") {
			col = T.Success
		}
		ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y + 7, W: 6, H: 6, Radius: 3, Fill: col})
		for _, ln := range Wrap(m, ComingUpLine(u, now), FontBodyB(), w-2*ip-14, 2) {
			ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y, Text: ln, Font: FontBodyB(), Color: T.Text})
			y += lineH(FontBodyB())
		}
		if u.Source != "" {
			ops = append(ops, Op{Kind: OpText, X: ip + 14, Y: y + 2, Text: line1(m, u.Source+" · Official", FontSmall, w-2*ip-14), Font: FontSmall, Color: T.Text3})
			y += lineH(FontSmall) + 4
		}
		if u.Index >= 0 {
			hits = append(hits, Hit{X: 0, Y: rowY - 4, W: w, H: y - rowY + 6, Action: ActOpen, Index: u.Index, Key: true, Tip: "Read the announcement"})
		} else if u.URL != "" {
			hits = append(hits, Hit{X: 0, Y: rowY - 4, W: w, H: y - rowY + 6, Action: ActOpen, Index: -3, URL: u.URL, Key: true, Tip: "Read the announcement"})
		}
		y += 4
	}
	y += ip - 6
	return append([]Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: y, Radius: 12, Fill: T.CardBg, Border: T.Divider, HasBorder: true}}, ops...), y, hits
}

// hasUpdatesTab: the game still has a tab of its own for What's New
// content (a profiled game's Patch Notes / Updates destination).
func hasUpdatesTab(b briefing.Briefing) bool {
	id := tabID("updates")
	for _, t := range gameTabs(b) {
		if t.id == id {
			return true
		}
	}
	return false
}

// discoverFold: What's New on Discover, for games without a tab for it:
// the latest-patch card, then patches, game health, developer posts and
// roadmaps (What's New's own list, in its order), leaving out every story
// already on this screen. Sentences already said stay unsaid (st.said).
func discoverFold(m Measurer, b briefing.Briefing, st UIState, shown map[int]bool, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 0.0
	put := func(o []Op, h float64, hs []Hit) {
		for _, op := range o {
			op.Y += y
			ops = append(ops, op)
		}
		for _, x := range hs {
			x.Y += y
			hits = append(hits, x)
		}
		y += h + 10
	}
	head := func() {
		if y > 0 {
			return
		}
		put([]Op{{Kind: OpText, X: 0, Y: 4, Text: "Patches & developer news", Font: Font{Size: 18, Line: 24, Weight: 700}, Color: T.Text},
			{Kind: OpLine, X: 0, Y: 36, W: w, H: 1, Fill: T.Divider}}, 38, nil)
	}
	if b.LatestPatch != nil && !shown[briefing.PatchIndex] {
		head()
		put(latestPatchCard(m, b, st, w, now))
	}
	groups := GroupStories(b)
	seen := map[string]bool{}
	for i := range shown {
		if i >= 0 && i < len(b.Stories) {
			seen[storyKey(b.Stories[i])] = true
		}
	}
	for _, idx := range tabStories(b, groups, tabID("updates")) {
		if idx < 0 || idx >= len(b.Stories) || shown[idx] || st.Exclude[idx] {
			continue
		}
		s := b.Stories[idx]
		if k := storyKey(s); seen[k] {
			continue
		} else {
			seen[k] = true
		}
		head()
		put(card(m, s, idx, st, w, now))
	}
	if y == 0 {
		return nil, 0, nil
	}
	return ops, y, hits
}
