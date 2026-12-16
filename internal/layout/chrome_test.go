package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
)

// Layout refinement 2026-12-07: one header and footer for every page and
// overlay size (compact 400, larger text ≈ 320 logical, standard 760,
// large 900).
func TestChromeAllSizes(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	pages := []UIState{{}, {Tab: 1}, {Page: PageSettings}, {Page: PageSearch, Query: "x"}, {Page: PageGames}}
	for _, w := range []float64{320, 400, 760, 900} {
		for _, st := range pages {
			L := Build(b, st, m, w, 800, now)
			var hdr []Hit
			for _, h := range L.Hits {
				if h.Y < TokChromeHeaderHeight && !h.InContent {
					hdr = append(hdr, h)
				}
			}
			want := map[Action]bool{ActMenu: false, ActSearch: false, ActProfile: false, ActClose: false}
			if w >= 400 { // Compact and up: the Pulse sparkle is on the bar
				want[ActPulse] = false
			}
			if w >= 440 { // compact: Settings is in the profile menu; the Pulse sparkle has the room (2026-12-13)
				want[ActSettings] = false
			}
			for _, h := range hdr {
				if _, ok := want[h.Action]; ok {
					want[h.Action] = true
					if h.W < 36 || h.H < 36 {
						t.Fatalf("w=%v %v: hit area %vx%v < 36", w, h.Action, h.W, h.H)
					}
					if h.Tip == "" {
						t.Fatalf("w=%v %v: icon-only control needs a tooltip", w, h.Action)
					}
				}
				if h.X < 0 || h.X+h.W > w {
					t.Fatalf("w=%v %v outside the panel", w, h.Action)
				}
			}
			for a, ok := range want {
				if !ok {
					t.Fatalf("w=%v page %q: header control %v missing", w, st.Page, a)
				}
			}
			for i := range hdr {
				for j := i + 1; j < len(hdr); j++ {
					a, c := hdr[i], hdr[j]
					if a.X < c.X+c.W && c.X < a.X+a.W && a.Y < c.Y+c.H && c.Y < a.Y+a.H {
						t.Fatalf("w=%v: header controls overlap: %v and %v", w, a.Action, c.Action)
					}
				}
			}
			if L.ViewY < TokChromeHeaderHeight {
				t.Fatalf("w=%v: content starts under the header", w)
			}
		}
		// Footer: refresh left of Time to Play, neither overlapping.
		L := Build(b, UIState{}, m, w, 800, now)
		var r, d Hit
		for _, h := range L.Hits {
			switch h.Action {
			case ActRefresh:
				r = h
			case ActDismiss:
				d = h
			}
		}
		if r.W < 36 || d.W == 0 || r.X+r.W > d.X || d.X+d.W > w {
			t.Fatalf("w=%v: footer refresh %+v / Time to Play %+v", w, r, d)
		}
		if d.H < 36 || d.H > 40 || L.H-(L.ViewY+L.ViewH) < 56 {
			t.Fatalf("w=%v: footer ≈60 px with a 36–40 px primary button", w)
		}
	}
}

func TestChromeHeaderContents(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	svg := Build(b, UIState{}, m, 760, 800, now).SVG(0)
	for _, bad := range []string{"Your Gaming Intelligence Agent", "games tracked", ">" + b.Profile.Name + "<", "100%", "Update Complete"} {
		if b.Profile.Name == "" && strings.Contains(bad, "><") {
			continue
		}
		if strings.Contains(svg, bad) {
			t.Fatalf("header/footer should not show %q", bad)
		}
	}
	// The logo returns Home (Catch Up) and refreshes (founder, 2026-12-10).
	home := false
	for _, h := range Build(b, UIState{}, m, 760, 800, now).Hits {
		home = home || (((h.Action == ActNav && h.Index == NavHome) || (h.Action == ActRefresh && h.Index == 1)) && h.Y < TokChromeHeaderHeight)
	}
	if !home {
		t.Fatal("logo returns to the home experience")
	}
	// Tooltip on hover; focus ring + tooltip on keyboard focus.
	if !strings.Contains(Build(b, UIState{Hover: HoverKey{Action: ActSearch}}, m, 760, 800, now).SVG(0), "Search (Ctrl+K)") {
		t.Fatal("search tooltip")
	}
	// v0.71 P0.6: tooltips hide on scroll, Esc and click until the pointer moves.
	if strings.Contains(Build(b, UIState{Hover: HoverKey{Action: ActSearch}, NoTip: true}, m, 760, 800, now).SVG(0), "Search (Ctrl+K)") {
		t.Fatal("tooltip stuck after scroll / Esc")
	}
	F := Build(b, UIState{FocusOn: true, Focus: HoverKey{Action: ActRefresh}}, m, 760, 800, now)
	if !strings.Contains(F.SVG(0), "Refresh briefing") {
		t.Fatal("focused control shows its tooltip")
	}
	order := F.FocusOrder()
	if len(order) < 8 || order[0].Action != ActMenu || order[len(order)-1].Action != ActDismiss {
		t.Fatalf("keyboard order runs header → tabs → footer: %v", order)
	}
}

// Footer progress only while a check runs; refresh can't be started twice;
// Time to Play stays available.
func TestFooterRefreshing(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.State, b.Complete = briefing.StateRefreshing, false
	L := Build(b, UIState{ProgDone: 12, ProgTotal: 31}, m, 760, 800, now)
	svg := L.SVG(0)
	if !strings.Contains(svg, "12 of 31 sources") || strings.Contains(svg, ">100%<") {
		t.Fatal("real progress (sources answered), no percentage")
	}
	dismiss := false
	for _, h := range L.Hits {
		if h.Action == ActRefresh {
			t.Fatal("no second refresh while one runs (footer button or logo)")
		}
		dismiss = dismiss || h.Action == ActDismiss
	}
	if !dismiss {
		t.Fatal("Time to Play stays available during refresh")
	}
	done := Build(briefing.Demo(now), UIState{}, m, 760, 800, now).SVG(0)
	if strings.Contains(done, "of 31 sources") {
		t.Fatal("no progress bar once the check is done")
	}
}

// TestSiteWindowShowsTimeToPlay: the marketing site's overlay pictures are
// rendered at the real window size (440×750) so the bottom bar and Time to
// Play are in them (founder, 2026-12-10: the site's pictures cut it off).
func TestSiteWindowShowsTimeToPlay(t *testing.T) {
	L := Build(briefing.Demo(now), UIState{}, ApproxMeasurer{}, 440, 750, now)
	var d Hit
	for _, h := range L.Hits {
		if h.Action == ActDismiss {
			d = h
		}
	}
	if d.W == 0 || d.Y+d.H > 750 || d.Y < 650 {
		t.Fatalf("Time to Play not in the 440×750 window's bottom bar: %+v", d)
	}
	if svg := L.SVG(0); !strings.Contains(svg, "Time to Play") {
		t.Fatal("440×750 render has no Time to Play label")
	}
}

// TestTabArrowScrolls (founder, 2026-12-14: "the more tabs button when
// compressed doesnt work"): on a narrow bar, › shows the next tabs even
// while Catch Up (the first) is open; ‹ comes back.
func TestTabArrowScrolls(t *testing.T) {
	b := briefing.Demo(catchNow)
	// WoW's full menu overflows 400 px (the demo game's tabs fit since D29
	// folded What's New into Discover).
	b.GameKey, b.GameName = "bnet-wow", "World of Warcraft"
	tabsShown := func(st UIState) (first int, next *Hit) {
		L := Build(b, st, ApproxMeasurer{}, 400, 1000, catchNow)
		first = -1
		for i, h := range L.Hits {
			if h.Action == ActTab && first < 0 && h.Index != TabToolkit { // the header's Toolkit icon isn't a tab
				first = h.Index
			}
			if h.Action == ActTabScroll && h.Tip == "More tabs" && h.X > 200 {
				next = &L.Hits[i]
			}
		}
		return first, next
	}
	f0, next := tabsShown(UIState{})
	if next == nil {
		t.Skip("all tabs fit at 400 px")
	}
	f1, _ := tabsShown(UIState{TabFirst: next.Index, TabFirstSet: true, TabFirstFor: 0})
	if f1 == f0 {
		t.Fatalf("› didn't move the bar: first tab still %d", f1)
	}
	if f2, _ := tabsShown(UIState{Tab: 0, TabFirst: next.Index, TabFirstSet: true, TabFirstFor: 3}); f2 != f0 {
		t.Fatalf("a tab opened after scrolling isn't brought into view: %d", f2)
	}
}
