package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
)

func view(b *briefing.Briefing, ids ...string) {
	if b.Viewed == nil {
		b.Viewed = map[string]bool{}
	}
	for _, id := range ids {
		b.Viewed[id] = true
	}
}

func TestTabSignalsFromIntelligence(t *testing.T) {
	b := briefing.Demo(now)
	sig := TabSignals(b, now)
	// Navigation handoff: badges land on the seven tabs (Guides folds into
	// Meta, Videos into Watch; What's New counts patches, dev posts and
	// health together).
	upd, meta, comm := tabOf("updates"), tabOf("meta"), tabOf("reddit")
	if sig[0].Kind != SigSparkle || sig[upd].Kind != SigCount || sig[meta].Kind != SigTrend || sig[TabWatch].Kind != SigCount || sig[TabWatch].Count == 0 {
		t.Fatalf("demo signals: %+v", sig)
	}
	if !strings.HasSuffix(sig[upd].Tip, " important updates since you last played.") || sig[upd].Count < 2 {
		t.Fatalf("updates tip: %q", sig[upd].Tip)
	}
	if _, ok := sig[TabToolkit]; ok {
		t.Fatal("Toolkit is never badged")
	}
	if _, ok := sig[comm]; ok {
		t.Fatal("no flame without real engagement velocity")
	}
	if _, ok := sig[TabMore]; ok {
		t.Fatal("More never has an indicator")
	}
	if _, ok := sig[TabEvents]; ok {
		t.Fatal("no urgency without a stated end date inside the window")
	}
}

// Viewing one update clears that one, not the category.
func TestUpdatesCountClearsPerItem(t *testing.T) {
	b := briefing.Demo(now)
	upd := tabOf("updates")
	before := TabSignals(b, now)[upd].Count
	view(&b, briefing.ViewIDs(*b.LatestPatch)...)
	if s := TabSignals(b, now)[upd]; s.Count != before-1 {
		t.Fatalf("after viewing the patch: %+v (was %d)", s, before)
	}
	for _, i := range tabStories(b, GroupStories(b), upd) {
		view(&b, briefing.ViewIDs(b.Stories[i])...)
	}
	if _, ok := TabSignals(b, now)[upd]; ok {
		t.Fatal("all updates viewed: no counter")
	}
	if TabSignals(b, now)[TabWatch].Kind != SigCount {
		t.Fatal("viewing updates must not clear other tabs")
	}
}

func TestUpdatesDeduplicated(t *testing.T) {
	b := briefing.Demo(now)
	upd := tabOf("updates")
	before := TabSignals(b, now)[upd].Count
	i := tabStories(b, GroupStories(b), upd)[0]
	dup := b.Stories[i]
	dup.ID, dup.MemberIDs = "dup-feed-copy", nil
	b.Stories = append(b.Stories, dup)
	if got := TabSignals(b, now)[upd].Count; got != before {
		t.Fatalf("a duplicate headline counted twice: %d -> %d", before, got)
	}
}

// Recycled or filler content never lights a tab; a quiet briefing is clean.
func TestQuietWhenNothingNew(t *testing.T) {
	b := briefing.Demo(now)
	for i := range b.Stories {
		b.Stories[i].Earlier = true
	}
	b.LatestPatchNew = false
	b.AwayFrom = time.Time{}
	if s := TabSignals(b, now); len(s) != 0 {
		t.Fatalf("nothing new, yet indicators: %+v", s)
	}
}

func TestUrgencyPersistsUntilDismissedOrExpired(t *testing.T) {
	b := briefing.Demo(now)
	ev := tabStories(b, GroupStories(b), TabEvents)[0]
	b.Stories[ev].Ends = now.Add(10 * time.Hour)
	s := TabSignals(b, now)[TabEvents]
	if s.Kind != SigUrgent || !strings.Contains(s.Tip, "ends in 10 hours") {
		t.Fatalf("urgent: %+v", s)
	}
	view(&b, briefing.ViewIDs(b.Stories[ev])...)
	if TabSignals(b, now)[TabEvents].Kind != SigUrgent {
		t.Fatal("reading the event must not clear its urgency")
	}
	if TabSignals(b, now.Add(11*time.Hour))[TabEvents].Kind == SigUrgent {
		t.Fatal("expired: no urgency")
	}
	view(&b, DismissMark(b.Stories[ev]))
	if TabSignals(b, now)[TabEvents].Kind == SigUrgent {
		t.Fatal("dismissed: no urgency")
	}
	// The Events tab leads with the reminder and its Got it button.
	b2 := briefing.Demo(now)
	b2.Stories[ev].Ends = now.Add(10 * time.Hour)
	L := Build(b2, UIState{Tab: TabEvents, Full: true}, ApproxMeasurer{}, 760, 1400, now)
	found := false
	for _, h := range L.Hits {
		found = found || (h.Action == ActUrgentOK && h.Index == ev)
	}
	if !found || !strings.Contains(L.SVG(0), "ENDING SOON") {
		t.Fatal("Events tab: ending-soon banner with Got it")
	}
}

func TestMetaTrendNeedsVerifiedShift(t *testing.T) {
	b := briefing.Demo(now)
	meta := tabOf("meta")
	view(&b, MetaMark(b))
	if TabSignals(b, now)[meta].Kind == SigTrend {
		t.Fatal("seen shift: no trend")
	}
	b = briefing.Demo(now)
	b.LatestPatchNew = false
	if TabSignals(b, now)[meta].Kind == SigTrend {
		t.Fatal("no new official patch: no trend")
	}
}

func TestCommunityFlameNeedsRealVelocity(t *testing.T) {
	b := briefing.Demo(now)
	s := b.Stories[11]
	s.ID, s.Title, s.Section, s.Category = "hot", "Dev responds to the ranked rework thread", intel.Community, ""
	s.Published, s.Velocity = now.Add(-3*time.Hour), 120
	b.Stories = append(b.Stories, s)
	if _, ok := TabSignals(b, now)[tabOf("reddit")]; ok {
		t.Fatal("ordinary engagement is not trending")
	}
	b.Stories[len(b.Stories)-1].Velocity = 900
	if TabSignals(b, now)[tabOf("reddit")].Kind != SigFlame {
		t.Fatal("high recent velocity: flame")
	}
}

func TestOverviewSparkleAndTabBar(t *testing.T) {
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	sparkles := func(L Layout) int {
		n := 0
		for _, op := range L.Header {
			if op.Kind == OpPath && strings.HasPrefix(op.Text, "M5 0 Q") {
				n++
			}
		}
		return n
	}
	if sparkles(Build(b, UIState{Full: true}, m, 900, 1200, now)) != 0 {
		t.Fatal("Overview open: no sparkle on it")
	}
	L := Build(b, UIState{Full: true, Tab: TabWatch}, m, 900, 1200, now)
	if sparkles(L) != 1 {
		t.Fatal("new briefing while on another tab: sparkle on Overview")
	}
	// D29 (2026-12-15): this game's What's New is on Discover, so no tab
	// for it; the count stays ready for a profiled game's Patch Notes.
	for _, h := range L.Hits {
		if h.Action == ActTab && h.Index == tabOf("updates") {
			t.Fatal("a What's New tab on a game without a profile")
		}
	}
	if sig := TabSignals(b, now)[tabOf("updates")]; !strings.HasSuffix(sig.Tip, " important updates since you last played.") {
		t.Fatal("Updates tooltip / accessible label")
	}
	view(&b, OverviewMark(b))
	if sparkles(Build(b, UIState{Full: true, Tab: TabWatch}, m, 900, 1200, now)) != 0 {
		t.Fatal("seen Overview: no sparkle")
	}
}
