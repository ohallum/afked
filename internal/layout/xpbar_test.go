package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
	"afked/internal/xp"
)

// XP bar redesign (founder handoff, 2026-12-12): a large horizontal
// component (emblem, level, counter, big bar with percentage), clickable
// for a floating progression panel; responsive without overlapping
// controls; the same XP state underneath.
func TestXPBarRedesign(t *testing.T) {
	now := catchNow
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	s := xp.Sample(15, 0, now)
	s.History = []xp.Gain{{Kind: xp.BriefDone, XP: 50, At: now.Unix() - 60}, {Kind: xp.Share, XP: 50, At: now.Unix() - 3600}}
	L := Build(b, UIState{Expanded: map[int]bool{}, XP: &s}, m, 1000, 700, now)
	var bar *Hit
	for i := range L.Hits {
		if L.Hits[i].Action == ActXPPanel && L.Hits[i].Index == 0 {
			bar = &L.Hits[i]
		}
	}
	if bar == nil || bar.W < 340 || bar.H != XPBarH {
		t.Fatalf("large component: %+v", bar)
	}
	tx := opsText(L.Header)
	have, need := s.Progress()
	for _, want := range []string{"Lv 15", comma(have) + " / " + comma(need) + " XP", "%"} {
		if !strings.Contains(tx, want) {
			t.Fatalf("header missing %q", want)
		}
	}
	// Order: logo → search → XP bar → controls → avatar → window controls.
	var searchX, settingsX, profileX, closeX float64
	for _, h := range L.Hits {
		if h.Y > TokChromeHeaderHeight {
			continue
		}
		switch h.Action {
		case ActSearch:
			searchX = h.X
		case ActSettings:
			settingsX = h.X
		case ActProfile:
			profileX = h.X
		case ActClose:
			closeX = h.X
		}
	}
	if !(searchX < bar.X && bar.X+bar.W <= settingsX && settingsX < profileX && profileX < closeX) {
		t.Fatalf("order: search %v bar %v-%v settings %v profile %v close %v", searchX, bar.X, bar.X+bar.W, settingsX, profileX, closeX)
	}
	// No overlapping header controls at any width; the bar shows down to 520.
	for w := 440.0; w <= 1400; w += 40 {
		H := Build(b, UIState{Expanded: map[int]bool{}, XP: &s}, m, w, 700, now)
		var hs []Hit
		shown := false
		for _, h := range H.Hits {
			if h.Y < TokChromeHeaderHeight && h.H < TokChromeHeaderHeight {
				hs = append(hs, h)
				shown = shown || h.Action == ActXPPanel
			}
		}
		for i := range hs {
			for j := i + 1; j < len(hs); j++ {
				a, c := hs[i], hs[j]
				if a.X < c.X+c.W-0.5 && c.X < a.X+a.W-0.5 {
					t.Fatalf("width %v: %v overlaps %v", w, a.Tip, c.Tip)
				}
			}
		}
		if w >= 520 && !shown {
			t.Fatalf("width %v: no XP bar", w)
		}
	}
	// The panel: progress, XP to next level, recent XP, view all rewards.
	P := Build(b, UIState{Expanded: map[int]bool{}, XP: &s, XPPanel: true}, m, 1000, 900, now)
	pt := opsText(P.Top)
	for _, want := range []string{"Your progression", "Level 15", "XP until level 16", "Recent XP earned", "Finished a briefing", "+50 XP", "View all rewards"} {
		if !strings.Contains(pt, want) {
			t.Fatalf("panel missing %q", want)
		}
	}
	if P.Hits[0].Action != ActXPPanel || P.Hits[0].Index != 2 {
		t.Fatal("the panel's button sits on top")
	}
	outside := false
	for _, h := range P.Hits {
		outside = outside || (h.Action == ActXPPanel && h.Index == 1 && h.W >= 1000)
	}
	if !outside || P.ContentH != L.ContentH {
		t.Fatal("click outside closes; the panel overlays without resizing")
	}
	// Mid-animation the bar draws the shown value, not the resting one.
	A := Build(b, UIState{Expanded: map[int]bool{}, XP: &s, XPAnim: true, XPShownLevel: 14, XPShownFrac: 0.9, XPGlow: 1}, m, 1000, 700, now)
	if !strings.Contains(opsText(A.Header), "Lv 14") || !strings.Contains(opsText(A.Header), "90%") {
		t.Fatal("animation frames draw the shown level and fill")
	}
}

// Daily challenges and the streak show in the panel, Your Journey and the
// bar (founder, 2026-12-12).
func TestDailyChallengesShow(t *testing.T) {
	now := catchNow
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	s := xp.Sample(12, 0, now)
	cs := s.TodayChallenges(now)
	s.Streak = xp.Streak{Count: 5, Best: 9, Last: now.Format("2006-01-02")}
	P := opsText(Build(b, UIState{Expanded: map[int]bool{}, XP: &s, XPPanel: true}, m, 1000, 1100, now).Top)
	J := opsText(Build(b, UIState{XP: &s, Page: PageJourney}, m, 1000, 1600, now).Content)
	for _, tx := range []string{P, J} {
		for _, want := range []string{"Daily challenges · 0 of 3", cs[0].Title, "5-day streak · best 9", "Day 7: +100 XP and Hot Streak"} {
			if !strings.Contains(tx, want) {
				t.Fatalf("missing %q", want)
			}
		}
	}
	if !strings.Contains(opsText(Build(b, UIState{Expanded: map[int]bool{}, XP: &s}, m, 1000, 700, now).Header), "5") {
		t.Fatal("streak count in the XP bar")
	}
	c := xp.Celebration{Kind: "challenge", Title: "Hit Time to Play twice", Detail: "+40 XP"}
	if !strings.Contains(texts(Build(b, UIState{Expanded: map[int]bool{}, XP: &s, Celebration: &c, CelebrateT: 1}, m, 1000, 700, now)), "Challenge complete") {
		t.Fatal("challenge notice")
	}
}
