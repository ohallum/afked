package layout

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"

	"afked/internal/briefing"
)

// Tab indicators (founder, 2026-12-07): the tab bar is a small
// intelligence dashboard. Each indicator comes from the intelligence engine
// (ranked, merged stories; official patch facts; stated end dates), never
// from raw content counts, and stays quiet when nothing meaningful changed.
// What the player has looked at is kept per game on this PC
// (store.GameState.Viewed → Briefing.Viewed); viewing a tab never clears a
// whole category, only the intelligence actually viewed.

// SignalKind is the kind of tab indicator.
type SignalKind int

const (
	SigNone    SignalKind = iota
	SigSparkle            // Overview: a meaningful new briefing (purple)
	SigCount              // Updates: unread meaningful developments (purple number)
	SigTrend              // Meta: verified meta shift (green)
	SigUrgent             // Events: an opportunity ends soon (amber)
	SigDot                // Guides / Videos: new relevant content (purple dot)
	SigFlame              // Community: a significant discussion is trending
)

// TabSignal is one tab's indicator.
type TabSignal struct {
	Kind  SignalKind
	Count int
	Tip   string // tooltip and accessible label
	Story int    // SigUrgent: the story index the indicator is about
}

const (
	urgentWindow   = 48 * time.Hour // "approaching expiration"
	trendVelocity  = 300            // engagement per hour for a trending discussion
	trendMaxAge    = 48 * time.Hour
	minMetaMovers  = 2 // official buffs/nerfs needed for a verified shift
	flameColorMix  = 0.45
	indicatorAlpha = 0.9
)

// isNewIntel: genuinely new intelligence (not recycled, not shown again
// only to fill a section, not paid).
func isNewIntel(s briefing.Story) bool {
	return !s.Sponsored && (s.Changed || (!s.Earlier && !s.Older))
}

// storyKey de-duplicates stories that survived merging with the same
// headline (e.g. one announcement from two feeds).
func storyKey(s briefing.Story) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s.Title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
		if b.Len() >= 60 {
			break
		}
	}
	if b.Len() == 0 {
		return s.ID
	}
	return b.String()
}

// MetaMark is the Viewed ID of the current meta shift (the patch behind it).
func MetaMark(b briefing.Briefing) string {
	if b.LatestPatch == nil {
		return ""
	}
	return "meta:" + b.LatestPatch.ID
}

// DismissMark is the Viewed ID that dismisses an urgency indicator.
func DismissMark(s briefing.Story) string { return "dismiss:" + s.ID }

// OverviewMark identifies the current briefing's new intelligence; the
// Overview sparkle shows until the Overview has been seen with it.
// Empty when there is nothing new.
func OverviewMark(b briefing.Briefing) string {
	var ids []string
	for _, s := range b.Stories {
		if isNewIntel(s) && s.ID != "" {
			ids = append(ids, s.ID)
		}
	}
	if b.LatestPatch != nil && b.LatestPatchNew {
		ids = append(ids, b.LatestPatch.ID)
	}
	if len(ids) == 0 {
		return ""
	}
	sort.Strings(ids)
	h := fnv.New64a()
	h.Write([]byte(strings.Join(ids, "\n")))
	return fmt.Sprintf("overview:%x", h.Sum64())
}

// TabSignals computes the indicator for each tab (keyed by tab id). Tabs
// without one are absent; More never has one.
func tabSignalsRaw(b briefing.Briefing, now time.Time) map[int]TabSignal {
	out := map[int]TabSignal{}
	if b.State == briefing.StateLoading {
		return out
	}
	groups := GroupStories(b)
	unread := func(id int, keep func(briefing.Story) bool) []int {
		var r []int
		for _, i := range pageStories(b, groups, id, "") {
			if i < 0 || i >= len(b.Stories) {
				continue
			}
			s := b.Stories[i]
			if isNewIntel(s) && !b.IsViewed(s) && (keep == nil || keep(s)) {
				r = append(r, i)
			}
		}
		return r
	}

	// Overview: a meaningful new briefing not yet seen.
	if m := OverviewMark(b); m != "" && !b.Viewed[m] {
		out[0] = TabSignal{Kind: SigSparkle, Tip: "New intelligence since you last looked at the Overview."}
	}

	// Updates: unique unread developments (latest patch included).
	upd := secIndex("updates") + 1
	seen := map[string]bool{}
	n := 0
	if p := b.LatestPatch; p != nil && b.LatestPatchNew && !b.IsViewed(*p) {
		seen[storyKey(*p)] = true
		n++
	}
	for _, i := range unread(upd, nil) {
		if k := storyKey(b.Stories[i]); !seen[k] {
			seen[k] = true
			n++
		}
	}
	if n > 0 {
		tip := fmt.Sprintf("%d important updates since you last played.", n)
		if n == 1 {
			tip = "1 important update since you last played."
		}
		out[upd] = TabSignal{Kind: SigCount, Count: n, Tip: tip}
	}

	// Meta: a verified shift (a new official patch with real buffs/nerfs).
	if b.LatestPatch != nil && b.LatestPatchNew && !b.Viewed[MetaMark(b)] {
		mb := briefing.MetaFor(b)
		if len(mb.Rising)+len(mb.Falling) >= minMetaMovers {
			out[secIndex("meta")+1] = TabSignal{Kind: SigTrend, Tip: "The meta has shifted since your last session."}
		}
	}

	// Events: a stated end date inside the window; stays until it ends or
	// the player dismisses it (viewing alone doesn't clear urgency).
	best := -1
	for _, i := range tabStories(b, groups, TabEvents) {
		s := b.Stories[i]
		if s.Sponsored || s.Ends.IsZero() || !s.Ends.After(now) || s.Ends.Sub(now) > urgentWindow || b.Viewed[DismissMark(s)] {
			continue
		}
		if best < 0 || s.Ends.Before(b.Stories[best].Ends) {
			best = i
		}
	}
	if best >= 0 {
		out[TabEvents] = TabSignal{Kind: SigUrgent, Story: best,
			Tip: "A limited-time opportunity is ending soon: " + endsIn(b.Stories[best].Ends, now) + "."}
	}

	// Guides: a new relevant guide not yet viewed.
	// Founder (2026-12-11): a number, not just a dot; inside the tab the
	// new items carry the dot.
	if g := secIndex("guides") + 1; len(unread(g, nil)) > 0 {
		n := len(unread(g, nil))
		out[g] = TabSignal{Kind: SigCount, Count: n, Tip: count(n, "new guide", "new guides") + " relevant to your game."}
	}

	// Videos: new creator content since the player was last here.
	med := secIndex("media") + 1
	nv := len(unread(med, nil))
	for _, v := range b.TopVideos {
		if NewVideo(b, v) {
			nv++
		}
	}
	if nv > 0 {
		out[med] = TabSignal{Kind: SigCount, Count: nv, Tip: count(nv, "new video", "new videos") + " from relevant creators."}
	}

	// Community: a discussion with real, recent engagement velocity.
	if c := secIndex("reddit") + 1; len(unread(c, func(s briefing.Story) bool {
		return s.Velocity >= trendVelocity && now.Sub(s.Published) <= trendMaxAge
	})) > 0 {
		out[c] = TabSignal{Kind: SigFlame, Tip: "A significant discussion is trending."}
	}
	return out
}

func endsIn(t, now time.Time) string {
	d := t.Sub(now)
	switch {
	case d < time.Hour:
		return "ends in under an hour"
	case d < 24*time.Hour:
		h := int(d.Hours())
		if h == 1 {
			return "ends in 1 hour"
		}
		return fmt.Sprintf("ends in %d hours", h)
	}
	days := int((d + 12*time.Hour) / (24 * time.Hour))
	if days == 1 {
		return "ends tomorrow"
	}
	return fmt.Sprintf("ends in %d days", days)
}

// indicatorOps draws a tab indicator with its left edge at x, centred on
// cy; returns the ops and the width used. Static: no animation.
func indicatorOps(sig TabSignal, x, cy float64, m Measurer) ([]Op, float64) {
	T := Theme
	switch sig.Kind {
	case SigSparkle:
		// four-point star, 10 px
		return []Op{{Kind: OpPath, X: x, Y: cy - 5, W: 1, Fill: TokBrandAfkPurple,
			Text: "M5 0 Q5.7 4.3 10 5 Q5.7 5.7 5 10 Q4.3 5.7 0 5 Q4.3 4.3 5 0 Z"}}, 10
	case SigCount:
		f := FontBadge
		f.Weight = 700
		lbl := fmt.Sprint(sig.Count)
		if sig.Count > 9 {
			lbl = "9+"
		}
		w := m.Width(lbl, f) + 10
		if w < 16 {
			w = 16
		}
		return []Op{
			{Kind: OpRoundRect, X: x, Y: cy - 8, W: w, H: 16, Radius: 8, Fill: TokBrandAfkPurple},
			{Kind: OpText, X: x + (w-m.Width(lbl, f))/2, Y: cy - lineH(f)/2, Text: lbl, Font: f, Color: TokBrandCloudWhite},
		}, w
	case SigTrend:
		// rising line with an arrowhead, 11 px
		return []Op{
			{Kind: OpStroke, X: x, Y: cy - 5, W: 1.6, Color: T.Success, Pts: []float64{0, 9, 3.5, 5, 6, 7, 10.5, 1.5}},
			{Kind: OpStroke, X: x, Y: cy - 5, W: 1.6, Color: T.Success, Pts: []float64{6.5, 1.5, 10.5, 1.5, 10.5, 5.5}},
		}, 11
	case SigUrgent:
		return []Op{{Kind: OpRoundRect, X: x, Y: cy - 4, W: 8, H: 8, Radius: 4, Fill: T.Warning}}, 8
	case SigDot:
		return []Op{{Kind: OpRoundRect, X: x, Y: cy - 3, W: 6, H: 6, Radius: 3, Fill: TokBrandAfkPurple, Alpha: indicatorAlpha}}, 6
	case SigFlame:
		return []Op{{Kind: OpPath, X: x, Y: cy - 6, W: 1, Fill: Mix(T.Danger, T.Warning, flameColorMix),
			Text: "M5 0 C6 3 9 4.5 9 8 C9 10.5 7.2 12 5 12 C2.8 12 1 10.5 1 8 C1 6 2.2 4.8 3.2 4 C3.2 5.6 4 6.4 4.8 6.6 C4.4 4.4 4.6 2 5 0 Z"}}, 10
	}
	return nil, 0
}

// urgentBanner leads the Events tab while an opportunity is ending soon:
// what it is, when it ends, and "Got it" to dismiss the amber indicator.
func urgentBanner(m Measurer, s briefing.Story, idx int, st UIState, w float64, now time.Time) ([]Op, float64, []Hit) {
	T := Theme
	btn := "Got it"
	bw := m.Width(btn, FontSmallB) + 24
	tx := 26.0
	lines := Wrap(m, s.Title, FontHeadline, w-tx-bw-24, 2)
	h := 14 + lineH(FontSmallB) + 4 + float64(len(lines))*lineH(FontHeadline) + 14
	ops := []Op{
		{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: h, Radius: 8, Fill: Mix(T.Warning, T.CardBg, 0.12), Border: T.Warning, HasBorder: true},
		{Kind: OpRoundRect, X: 12, Y: 14 + lineH(FontSmallB)/2 - 4, W: 8, H: 8, Radius: 4, Fill: T.Warning},
		{Kind: OpText, X: tx, Y: 14, Text: "ENDING SOON · " + strings.ToUpper(endsIn(s.Ends, now)), Font: FontSmallB, Color: T.Warning},
	}
	for k, ln := range lines {
		ops = append(ops, Op{Kind: OpText, X: tx, Y: 14 + lineH(FontSmallB) + 4 + float64(k)*lineH(FontHeadline), Text: ln, Font: FontHeadline, Color: T.Text})
	}
	bx, by := w-bw-12, (h-28)/2
	fill := T.CardBg
	if st.Hover.Action == ActUrgentOK {
		fill = T.CardHover
	}
	ops = append(ops,
		Op{Kind: OpRoundRect, X: bx, Y: by, W: bw, H: 28, Radius: 6, Fill: fill, Border: T.Divider, HasBorder: true},
		Op{Kind: OpText, X: bx + 12, Y: by + (28-lineH(FontSmallB))/2, Text: btn, Font: FontSmallB, Color: T.Text})
	hits := []Hit{
		{X: 0, Y: 0, W: bx - 4, H: h, Action: ActOpen, Index: idx},
		{X: bx, Y: by, W: bw, H: 28, Action: ActUrgentOK, Index: idx, Tip: "Hide the ending-soon reminder", Key: true},
	}
	return ops, h, hits
}

// unreadSummary: genuinely new, unread stories (deduplicated like the
// Updates count) and their estimated reading time.
func unreadSummary(b briefing.Briefing) (int, int) {
	seen := map[string]bool{}
	var list []briefing.Story
	add := func(s briefing.Story) {
		if !isNewIntel(s) || b.IsViewed(s) {
			return
		}
		if k := storyKey(s); !seen[k] {
			seen[k] = true
			list = append(list, s)
		}
	}
	if b.LatestPatch != nil && b.LatestPatchNew {
		add(*b.LatestPatch)
	}
	for _, s := range b.Stories {
		add(s)
	}
	return len(list), briefing.ReadMinutes(list)
}

// sigRank: when two old tabs now share one tab, the stronger signal wins.
var sigRank = map[SignalKind]int{SigNone: 0, SigDot: 1, SigFlame: 2, SigSparkle: 3, SigCount: 4, SigTrend: 5, SigUrgent: 6}

// TabSignals: the badge for each current tab (legacy tabs folded into
// their new home; Toolkit is never badged). Counts add up.
func TabSignals(b briefing.Briefing, now time.Time) map[int]TabSignal {
	out := map[int]TabSignal{}
	for id, sig := range tabSignalsRaw(b, now) {
		c := canonTab(id)
		if c == TabToolkit {
			continue
		}
		cur, ok := out[c]
		switch {
		case !ok:
			out[c] = sig
		case sig.Kind == SigCount && cur.Kind == SigCount:
			cur.Count += sig.Count
			out[c] = cur
		case sigRank[sig.Kind] > sigRank[cur.Kind]:
			out[c] = sig
		}
	}
	return out
}

// NewVideo: a creator video published since the player was last here and
// not yet opened (the dot on its row in Watch).
func NewVideo(b briefing.Briefing, v briefing.Story) bool {
	return isNewIntel(v) && !b.AwayFrom.IsZero() && v.Published.After(b.AwayFrom) && !b.IsViewed(v)
}

// UnreadCount: unread stories, as the header's "N new stories" and the
// minimized icon's badge count them.
func UnreadCount(b briefing.Briefing) int {
	n, _ := unreadSummary(b)
	return n
}
