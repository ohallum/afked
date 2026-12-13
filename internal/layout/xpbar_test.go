package layout

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"afked/internal/briefing"
	"afked/internal/xp"
)

// Progression strip (founder handoffs 2026-12-12: "XP Bar & Leveling UI
// Redesign", then "Full-Width XP & Progression Strip"): its own full-width
// row under the toolbar; emblem | level & prestige | a bar taking most of
// the width | counter over percentage; one click opens the panel; the
// toolbar has no XP component; no overlaps or clipping at any width.
func TestXPBarRedesign(t *testing.T) {
	now := catchNow
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	s := xp.Sample(15, 1, now)
	s.History = []xp.Gain{{Kind: xp.BriefDone, XP: 50, At: now.Unix() - 60}, {Kind: xp.Share, XP: 50, At: now.Unix() - 3600}}
	plain := Build(b, UIState{Expanded: map[int]bool{}}, m, 1000, 700, now)
	L := Build(b, UIState{Expanded: map[int]bool{}, XP: &s}, m, 1000, 700, now)
	var strip *Hit
	for i := range L.Hits {
		if L.Hits[i].Action == ActXPPanel && L.Hits[i].Index == 0 {
			strip = &L.Hits[i]
		}
	}
	if strip == nil || strip.Y < TokChromeHeaderHeight || strip.W < 1000-2*ChromeFor(1000).PadX-1 || strip.H != XPStripH {
		t.Fatalf("its own full-width row under the toolbar: %+v", strip)
	}
	if L.ViewY-plain.ViewY != XPStripSpace() {
		t.Fatalf("the page moves down by the strip: %v vs %v", L.ViewY, plain.ViewY)
	}
	// The toolbar row holds no XP component.
	for _, h := range L.Hits {
		if h.Action == ActXPPanel && h.Y < TokChromeHeaderHeight {
			t.Fatal("old XP component still in the toolbar")
		}
	}
	tx := opsText(L.Header)
	have, need := s.Progress()
	for _, want := range []string{"Lv 15", "Prestige I", comma(have) + " / " + comma(need) + " XP", fmt.Sprintf("%d%%", int(float64(have)/float64(need)*100))} {
		if !strings.Contains(tx, want) {
			t.Fatalf("strip missing %q", want)
		}
	}
	// The track takes most of the width.
	widest := 0.0
	for _, o := range L.Header {
		if o.Kind == OpRoundRect && o.Y > strip.Y && o.Y+o.H < strip.Y+strip.H && o.H >= 10 && o.H <= 16 && o.W > widest {
			widest = o.W
		}
	}
	if widest < strip.W*0.55 {
		t.Fatalf("track %.0f of %.0f px", widest, strip.W)
	}
	// Every width: the strip shows emblem, level and bar; toolbar controls
	// never overlap; nothing clips past the strip.
	for w := 420.0; w <= 1400; w += 40 {
		H := Build(b, UIState{Expanded: map[int]bool{}, XP: &s}, m, w, 700, now)
		var hs []Hit
		shown := false
		for _, h := range H.Hits {
			if h.Y < TokChromeHeaderHeight && h.H < TokChromeHeaderHeight {
				hs = append(hs, h)
			}
			shown = shown || (h.Action == ActXPPanel && h.Index == 0)
		}
		for i := range hs {
			for j := i + 1; j < len(hs); j++ {
				a, c := hs[i], hs[j]
				if a.X < c.X+c.W-0.5 && c.X < a.X+a.W-0.5 {
					t.Fatalf("width %v: %v overlaps %v", w, a.Tip, c.Tip)
				}
			}
		}
		if !shown || !strings.Contains(opsText(H.Header), "Lv 15") {
			t.Fatalf("width %v: strip incomplete", w)
		}
		for _, o := range H.Header {
			if o.Kind == OpText && o.Y > TokChromeHeaderHeight && o.X+m.Width(o.Text, o.Font) > w-ChromeFor(w).PadX+0.5 {
				t.Fatalf("width %v: %q clips", w, o.Text)
			}
		}
	}
	// v0.71 P0.6: the panel is ≤ 320 px wide and ≤ 40% of the overlay,
	// below the tab bar; the page moves down under it, so it never covers
	// the tabs or the first card. Cosmetics and XP history: Your Journey.
	for _, H := range []float64{560, 700, 900, 1100} {
		P := Build(b, UIState{Expanded: map[int]bool{}, XP: &s, XPPanel: true}, m, 1000, H, now)
		pt := opsText(P.Top)
		for _, want := range []string{"Your progression", "Level 15", "XP until level 16", "Next reward · level 18", "View all rewards"} {
			if H < 700 && strings.HasPrefix(want, "Next reward") {
				continue // the smallest overlay keeps the 40% rule; rewards: Your Journey
			}
			if !strings.Contains(pt, want) {
				t.Fatalf("height %v: panel missing %q", H, want)
			}
		}
		if P.Hits[0].Action != ActXPPanel || P.Hits[0].Index != 2 {
			t.Fatal("panel: button on top")
		}
		var card *Op
		for i := range P.Top {
			if P.Top[i].Kind == OpRoundRect && P.Top[i].W > 250 {
				card = &P.Top[i]
				break
			}
		}
		if card == nil || card.W > 322 || card.H > 0.4*P.H+2 || card.Y < P.ViewY {
			t.Fatalf("height %v: panel %+v (view from %v, overlay %v)", H, card, P.ViewY, P.H)
		}
		// The first card starts below the panel.
		first := 1e9
		for _, o := range P.Content {
			first = math.Min(first, o.Y)
		}
		if P.ViewY+first-P.ViewY < card.Y+card.H-P.ViewY-1 && first+P.ViewY < card.Y+card.H {
			t.Fatalf("height %v: the first card (y %v) is under the panel (to %v)", H, first+P.ViewY, card.Y+card.H)
		}
	}
	// Mid-animation the strip draws the shown level and fill.
	A := Build(b, UIState{Expanded: map[int]bool{}, XP: &s, XPAnim: true, XPShownLevel: 14, XPShownFrac: 0.9, XPGlow: 1}, m, 1000, 700, now)
	if !strings.Contains(opsText(A.Header), "Lv 14") || !strings.Contains(opsText(A.Header), "90%") {
		t.Fatal("animation frames")
	}
	// XP off: no strip, the page starts right under the toolbar.
	off := s
	off.Enabled = false
	if O := Build(b, UIState{Expanded: map[int]bool{}, XP: &off}, m, 1000, 700, now); O.ViewY != plain.ViewY {
		t.Fatal("XP off: no strip")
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
	for _, want := range []string{"Daily challenges · 0 of 3", cs[0].Title, "5-day streak · best 9", "Day 7: +100 XP and Hot Streak"} {
		if !strings.Contains(J, want) {
			t.Fatalf("Journey missing %q", want)
		}
	}
	// The popover (≤ 40%): the count, the next challenge and the streak.
	for _, want := range []string{"Daily challenges · 0 of 3", cs[0].Title, "5-day streak · best 9"} {
		if !strings.Contains(P, want) {
			t.Fatalf("panel missing %q", want)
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

// TestXPStripShowsCosmetics (founder, 2026-12-13: "make sure you can see
// your title and backgrounds, type of XP bar, etc, all that stuff from the
// rewards at the top of AFKed"): the equipped title, frame, background and
// bar each change the strip at the top.
func TestXPStripShowsCosmetics(t *testing.T) {
	now := catchNow
	b := briefing.Demo(now)
	base := xp.Sample(100, 0, now)
	strip := func(s xp.State) (string, string) {
		L := Build(b, UIState{XP: &s}, ApproxMeasurer{}, 560, 300, now)
		var all, txt strings.Builder
		for _, o := range L.Header {
			if o.Y >= L.XPPill[1]-4 && o.Y <= L.XPPill[1]+L.XPPill[3]+4 {
				fmt.Fprintf(&all, "%v;", o)
				if o.Kind == OpText {
					txt.WriteString(o.Text + "|")
				}
			}
		}
		return all.String(), txt.String()
	}
	ref, _ := strip(base)
	for _, id := range []string{"title:legend", "frame:legend", "background:exotic", "bar:ascendant"} {
		s := base
		s.Equipped = map[string]string{}
		for k, v := range base.Equipped {
			s.Equipped[k] = v
		}
		s.Unlocked = map[string]int64{id: 1}
		for k, v := range base.Unlocked {
			s.Unlocked[k] = v
		}
		if err := s.Equip(id); err != nil {
			t.Fatal(err)
		}
		got, txt := strip(s)
		if got == ref {
			t.Errorf("%s doesn't show in the top strip", id)
		}
		if id == "title:legend" && !strings.Contains(txt, "Legend") {
			t.Errorf("title missing: %s", txt)
		}
	}
}
