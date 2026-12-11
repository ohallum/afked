package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
)

// Organic sharing handoff (founder, 2026-12-11): acceptance criteria at
// the layout level.
func TestShareAFKed(t *testing.T) {
	if ShareURL != "https://afked.ai/download/" {
		t.Fatal("copies exactly https://afked.ai/download/ (no tracking, no referral code)")
	}
	// Success state: ~180 ms in, held, back to the button at three seconds.
	if ShareT(0) != 0 || ShareT(90) <= 0 || ShareT(90) >= 1 || ShareT(180) != 1 || ShareT(2999) != 1 || ShareT(3000+ShareFadeMs) != 0 || ShareT(3090) <= 0 {
		t.Fatal("timing: 180 ms in, hold to 3 s, 180 ms back")
	}
	b := briefing.Demo(catchNow)
	m := ApproxMeasurer{}
	find := func(L Layout, a Action) []Hit {
		var out []Hit
		for _, h := range L.Hits {
			if h.Action == a {
				out = append(out, h)
			}
		}
		return out
	}
	// Placement A: the side menu, directly above Settings.
	st := UIState{Expanded: map[int]bool{}, DrawerT: 1}
	L := Build(b, st, m, 760, 1600, catchNow)
	var settings Hit
	for _, h := range L.Hits {
		if h.Action == ActNav && h.Index == NavSettings {
			settings = h
		}
	}
	var side Hit
	for _, h := range find(L, ActShareAFKed) {
		if !h.InContent {
			side = h
		}
	}
	if side.W == 0 || side.Y > settings.Y || settings.Y-(side.Y+side.H) > 20 || side.Tip != ShareTip {
		t.Fatalf("side menu share must sit directly above Settings: share %+v settings %+v", side, settings)
	}
	if !strings.Contains(allText(L), ShareHeadline) || !strings.Contains(allText(L), ShareSidebarLabel) {
		t.Fatal("side menu copy")
	}
	// Placement B: the end of the briefing.
	L = Build(b, UIState{Expanded: map[int]bool{}}, m, 760, 1600, catchNow)
	end := find(L, ActShareAFKed)
	if len(end) != 1 || !end[0].InContent || end[0].Y < L.ContentH-160 {
		t.Fatalf("end-of-briefing share at the end of the content: %+v (content %v)", end, L.ContentH)
	}
	txt := allText(L)
	for _, s := range []string{ShareHeadline, ShareSupport, ShareEndLabel, "Less scrolling. More gaming."} {
		if !strings.Contains(txt, s) {
			t.Fatalf("missing %q", s)
		}
	}
	if b.State == briefing.StateFresh && !strings.Contains(txt, "You're all caught up.") {
		t.Fatal("caught up after a successful check")
	}
	// Success state: same size and place, the approved message.
	done := Build(b, UIState{Expanded: map[int]bool{}, ShareT: 1}, m, 760, 1600, catchNow)
	d := find(done, ActShareAFKed)
	if len(d) != 1 || d[0] != end[0] || done.ContentH != L.ContentH || !strings.Contains(allText(done), ShareCopiedLabel) {
		t.Fatal("copied state: same button size and place, 'Link copied. +10 friendship XP.'")
	}
	// Never claim "caught up" without a successful check.
	cached := b
	cached.State = briefing.StateCached
	if strings.Contains(allText(Build(cached, UIState{Expanded: map[int]bool{}}, m, 760, 1600, catchNow)), "You're all caught up.") {
		t.Fatal("no 'all caught up' without a successful check")
	}
}
