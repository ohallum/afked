package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

var now = time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)

func TestWrap(t *testing.T) {
	m := ApproxMeasurer{}
	f := Font{Size: 12}
	lines := Wrap(m, strings.Repeat("alpha beta gamma ", 20), f, 120, 3)
	if len(lines) != 3 || !strings.HasSuffix(lines[2], "…") {
		t.Fatalf("lines = %q", lines)
	}
	for _, l := range lines {
		if m.Width(l, f) > 120.01 {
			t.Fatalf("line too wide: %q", l)
		}
	}
	if got := Wrap(m, "short", f, 120, 2); len(got) != 1 || got[0] != "short" {
		t.Fatalf("short = %q", got)
	}
	long := Wrap(m, strings.Repeat("x", 200), f, 60, 4)
	if len(long) != 4 {
		t.Fatalf("hard-break = %q", long)
	}
	if got := Wrap(m, "", f, 100, 2); len(got) != 0 {
		t.Fatalf("empty = %q", got)
	}
}

func TestBuildFitsAndScrolls(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	L := Build(b, UIState{Full: true}, m, 400, 600, now)
	if L.H != 600 || L.MaxScroll <= 0 || L.BarH <= 0 {
		t.Fatalf("long briefing must cap at max height and scroll: H=%v maxScroll=%v", L.H, L.MaxScroll)
	}
	if L.ViewY+L.ViewH > L.H {
		t.Fatal("viewport overflows panel")
	}
	// Footer button is always visible and clickable.
	h, ok := L.HitTest(L.W-40, L.H-40, 0)
	if !ok || h.Action != ActDismiss || h.H < 44 {
		t.Fatalf("dismiss button hit (≥44 px) = %+v %v", h, ok)
	}
	if h, ok := L.HitTest(30, L.H-40, 0); !ok || h.Action != ActMute {
		t.Fatalf("per-game 'Show this when I launch' checkbox hit = %+v %v", h, ok)
	}
	// Close button top-right.
	if h, ok := L.HitTest(L.W-25, 18, 0); !ok || h.Action != ActClose {
		t.Fatalf("close hit = %+v %v", h, ok)
	}
	// First card toggles; scrolled content maps correctly.
	// The Big Picture recap sits first (not clickable); the first story card follows.
	found := false
	for dy := 5.0; dy < L.ViewH && !found; dy += 5 {
		if h, ok := L.HitTest(100, L.ViewY+dy, 0); ok && h.Action == ActToggle && h.Index == 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("first story card should be clickable below the recap")
	}
	later := false
	for dy := 5.0; dy < 80 && !later; dy += 5 {
		if h, ok := L.HitTest(100, L.ViewY+dy, L.MaxScroll); ok && h.InContent && h.Index > 0 {
			later = true
		}
	}
	if !later {
		t.Fatal("scrolled hit should land on a later card")
	}
	// Clicks in the header never hit scrolled-under content.
	if h, ok := L.HitTest(100, L.ViewY-5, 200); ok && h.InContent {
		t.Fatalf("content leaked above viewport: %+v", h)
	}
}

func TestExpandGrowsCard(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.Stories[0].Summary = strings.Repeat("Lots of detail about this change. ", 12)
	a := Build(b, UIState{Full: true}, m, 400, 5000, now)
	e := Build(b, UIState{Full: true, Expanded: map[int]bool{0: true}}, m, 400, 5000, now)
	if e.ContentH <= a.ContentH {
		t.Fatalf("expanded %v <= collapsed %v", e.ContentH, a.ContentH)
	}
}

func TestCaughtUpIsCompact(t *testing.T) {
	m := ApproxMeasurer{}
	L := Build(briefing.DemoCaughtUp(now), UIState{Full: true}, m, 400, 900, now)
	if L.H > 280 || L.MaxScroll != 0 || len(L.Content) != 0 {
		t.Fatalf("caught-up should be compact: H=%v", L.H)
	}
	svg := L.SVG(0)
	if !strings.Contains(svg, "All caught up. Time to play.") || !strings.Contains(svg, ">Time to Play<") || !strings.Contains(svg, WordmarkAfk[:30]) || !strings.Contains(svg, ">Update Complete.<") {
		t.Fatal("caught-up copy missing from render")
	}
}

func TestShowOffCheckbox(t *testing.T) {
	m := ApproxMeasurer{}
	on := Build(briefing.Demo(now), UIState{Full: true}, m, 400, 820, now).SVG(0)
	off := Build(briefing.Demo(now), UIState{Full: true, ShowOff: true}, m, 400, 820, now).SVG(0)
	if strings.Count(on, "<polyline") != strings.Count(off, "<polyline")+1 {
		t.Fatal("checkbox should show a check mark only when enabled")
	}
	if !strings.Contains(on, "Show this when I launch") || !strings.Contains(on, "Starfall Arena</text>") {
		t.Fatal("checkbox label names the game")
	}
}

func TestWidthBoundsRender(t *testing.T) {
	m := ApproxMeasurer{}
	for _, w := range []float64{320, 400, 480} {
		L := Build(briefing.Demo(now), UIState{}, m, w, 820, now)
		for _, op := range append(append(L.Header, L.Footer...), L.Content...) {
			if op.Kind == OpText && op.X+m.Width(op.Text, op.Font) > w-TokOverlayInset+12.5 {
				t.Errorf("width %v: text overflows: %q", w, op.Text)
			}
		}
	}
}

func TestParseWordmarkPaths(t *testing.T) {
	for name, d := range map[string]string{"afk": WordmarkAfk, "ed": WordmarkEd, "dot": WordmarkDot} {
		segs := ParsePath(d)
		if len(segs) < 3 || segs[0].Cmd != 'M' {
			t.Fatalf("%s: parsed %d segments", name, len(segs))
		}
		closes := 0
		for _, s := range segs {
			if s.Cmd == 'Z' {
				closes++
			}
			for _, p := range s.Pts {
				if p[0] < -5 || p[0] > WordmarkWidth+5 || p[1] < WordmarkTop-5 || p[1] > WordmarkBottom+5 {
					t.Fatalf("%s: point out of bounds %v", name, p)
				}
			}
		}
		if closes == 0 {
			t.Fatalf("%s: no closed contours", name)
		}
	}
	got := ParsePath("M0 0H10V5L0 5Q5 10 10 5C1 2 3 4 5 6Z")
	if len(got) != 7 || got[1].Pts[0] != [2]float64{10, 0} || got[2].Pts[0] != [2]float64{10, 5} || got[4].Cmd != 'C' {
		t.Fatalf("parse = %+v", got)
	}
}

func TestBigPictureAndHighlights(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	if len(b.BigPicture) < 2 {
		t.Fatalf("demo should have a recap: %v", b.BigPicture)
	}
	svg := Build(b, UIState{Full: true}, m, 400, 2000, now).SVG(0)
	for _, want := range []string{"The Big Picture", "Quick recap of what matters most.", "Ranged weapon recoil reduced by 15%"} {
		if !strings.Contains(svg, want) {
			t.Fatalf("missing %q", want)
		}
	}
}

// The launch overlay (visual handoff v1.1 §05): curated, slim footer.
func TestLaunchBriefing(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	for _, w := range []float64{320, 400, 760} {
		L := Build(b, UIState{}, m, w, 900, now)
		svg := L.SVG(0)
		if strings.Contains(svg, "Open AFKed") {
			t.Fatal("no Open AFKed link: the briefing is always fully open")
		}
		for _, want := range []string{"Your Gaming Intelligence Agent", ">Time to Play<"} {
			if w >= 440 && !strings.Contains(svg, want) {
				t.Fatalf("width %v: missing %q", w, want)
			}
		}
		var dismiss, app *Hit
		for i := range L.Hits {
			switch L.Hits[i].Action {
			case ActDismiss:
				dismiss = &L.Hits[i]
			case ActApp:
				app = &L.Hits[i]
			}
		}
		if dismiss == nil || dismiss.W < 120 || dismiss.W > 140 || dismiss.H < 36 || dismiss.H > 40 {
			t.Fatalf("width %v: compact Time to Play 120-140 x 36-40, got %+v", w, dismiss)
		}
		_ = app
		if L.H-dismiss.Y > 50 || L.H-(dismiss.Y+dismiss.H) < 8 {
			t.Fatalf("width %v: slim footer (~60px)", w)
		}
	}
	svg := Build(b, UIState{}, m, 760, 2000, now).SVG(0)
	if n := strings.Count(svg, ">Before You Play<"); n != 1 {
		t.Fatalf("one Before You Play panel, got %d", n)
	}
	// Founder: everything is open on launch; no click on "Open AFKed".
	for _, want := range []string{"What to Try Today", "Community Discoveries", "Everything else for Starfall Arena", "THE AFKED EDGE"} {
		if !strings.Contains(svg, want) {
			t.Fatalf("launch overlay should already show %q", want)
		}
	}
}

// UI & Animation Handoff §2–§4: the orbital animation shows only the
// wordmark, rings, particles and one phrase; completion is driven by real
// readiness and only then shows Update Complete + 100%.
func TestLoadingScreen(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.State, b.Complete = briefing.StateRefreshing, false
	b.LoadingPhrases = []string{"Standing in Reddit. Not standing in fire.", "Doing your information dailies."}
	texts := func(st UIState) string {
		L := Build(b, st, m, 560, 900, now)
		var out []string
		for _, op := range L.Header {
			if op.Kind == OpText && op.Color != Mix(TokMuted, TokCanvas, 0) {
				out = append(out, op.Text)
			}
		}
		return strings.Join(out, "|")
	}
	t0 := texts(UIState{AnimT: 0.5})
	if !strings.Contains(t0, "Standing in Reddit") || strings.Contains(t0, "Doing your") {
		t.Fatalf("one phrase at a time: %q", t0)
	}
	if t1 := texts(UIState{AnimT: PhraseEvery + 1}); !strings.Contains(t1, "Doing your information dailies.") || strings.Contains(t1, "Standing") {
		t.Fatalf("phrases rotate: %q", t1)
	}
	for _, st := range []UIState{{AnimT: 0.5}, {AnimT: 30}} {
		svg := Build(b, st, m, 560, 900, now).SVG(0)
		for _, banned := range []string{"Update Complete.", "100%", "%", "Checking sources", "Before You Play", "THE AFKED EDGE"} {
			if strings.Contains(svg, banned) {
				t.Fatalf("while loading, never %q (no fake progress, nothing else)", banned)
			}
		}
	}
	// Rings and particles move between frames; reduced motion holds still.
	a, c := Build(b, UIState{AnimT: 0.5}, m, 560, 900, now).SVG(0), Build(b, UIState{AnimT: 1.0}, m, 560, 900, now).SVG(0)
	if a == c {
		t.Fatal("the orbits animate")
	}
	ra, rc := Build(b, UIState{AnimT: 0.5, ReduceMotion: true}, m, 560, 900, now), Build(b, UIState{AnimT: 0.9, ReduceMotion: true}, m, 560, 900, now)
	if ra.SVG(0) != rc.SVG(0) {
		t.Fatal("reduced motion: no movement")
	}
	// Ready: the completion plays, then hands over; no artificial wait.
	done := Build(b, UIState{AnimT: 0.3, Ready: true, ReadyT: 1.2}, m, 560, 900, now).SVG(0)
	if !strings.Contains(done, "Update Complete.") || !strings.Contains(done, "100%") {
		t.Fatal("completion shows Update Complete. and 100%")
	}
	if LoadingDone(UIState{Ready: true, ReadyT: 0.5}) || !LoadingDone(UIState{Ready: true, ReadyT: CompleteDur}) || LoadingDone(UIState{AnimT: 99}) {
		t.Fatal("completion is driven by readiness only")
	}
	if !LoadingDone(UIState{Ready: true, ReadyT: CompleteCalm, ReduceMotion: true}) {
		t.Fatal("reduced motion completes quickly")
	}
	// A new game opens with the discovery line.
	nb := b
	nb.LoadingIntro = "New game unlocked: Starfall Arena."
	if !strings.Contains(Build(nb, UIState{AnimT: 0.2}, m, 560, 900, now).SVG(0), "New game unlocked: Starfall Arena.") {
		t.Fatal("new game unlocked")
	}
}

// §14: the drawer is hidden by default, slides out from the menu icon, and
// a click outside it closes it.
func TestNavigationDrawer(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.MyGames = []briefing.GameRef{{Key: "g", Name: "Starfall Arena", Current: true}}
	L := Build(b, UIState{}, m, 760, 900, now)
	if len(L.Top) != 0 {
		t.Fatal("hidden by default")
	}
	menu := false
	for _, h := range L.Hits {
		if h.Action == ActMenu && h.X < 60 && h.Y < 40 {
			menu = true
		}
	}
	if !menu {
		t.Fatal("menu icon beside the wordmark")
	}
	L = Build(b, UIState{DrawerT: 1}, m, 760, 900, now)
	svg := L.SVG(0)
	for _, want := range []string{"Home", "My Games", "Guides", "Videos", "Settings"} {
		if !strings.Contains(svg, ">"+want+"<") {
			t.Fatalf("drawer item %q missing", want)
		}
	}
	if h, ok := L.HitTest(700, 500, 0); !ok || h.Action != ActMenu {
		t.Fatalf("click outside closes the drawer: %+v", h)
	}
	if h, ok := L.HitTest(60, 76, 0); !ok || h.Action != ActNav || h.Index != NavHome {
		t.Fatalf("first item is Home: %+v", h)
	}
	g := Build(b, UIState{Full: true, Page: PageGames}, m, 760, 900, now).SVG(0)
	if !strings.Contains(g, "Starfall Arena") || !strings.Contains(g, "Playing now") {
		t.Fatal("My Games page")
	}
}

// §17: categories follow the kind of game; empty ones are hidden.
func TestContextualCategories(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	tabsOf := func(tags []string) []string {
		bb := b
		bb.Tags = tags
		L := Build(bb, UIState{Full: true}, m, 900, 1200, now)
		var out []string
		for _, h := range L.Hits {
			if h.Action == ActTab && !h.InContent {
				for _, op := range L.Header {
					if op.Kind == OpText && op.X > h.X && op.X < h.X+h.W && op.Y > h.Y && op.Y < h.Y+h.H {
						out = append(out, op.Text)
					}
				}
			}
		}
		return out
	}
	shooter := strings.Join(tabsOf([]string{"shooter"}), "|")
	sandbox := strings.Join(tabsOf([]string{"sandbox", "crafting"}), "|")
	if !strings.HasPrefix(shooter, "Overview|Starfall Arena Meta") {
		t.Fatalf("shooters lead with the meta: %s", shooter)
	}
	if !strings.HasPrefix(sandbox, "Overview|Patches") || !strings.Contains(sandbox, "Videos") {
		t.Fatalf("sandbox games lead with updates: %s", sandbox)
	}
}

// Founder screenshot: the "While You Were AFK — 6 days (Nov 30 – Dec 6)"
// line overlapped "Update Complete." in the header.
func TestHeaderNoOverlap(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.GameName = "Halo: The Master Chief Collection"
	for _, w := range []float64{600, 760, 900} {
		L := Build(b, UIState{Full: true}, m, w, 1200, now)
		var texts []Op
		for _, op := range L.Header {
			if op.Kind == OpText {
				texts = append(texts, op)
			}
		}
		for i := range texts {
			for j := i + 1; j < len(texts); j++ {
				a, c := texts[i], texts[j]
				aw, cw := m.Width(a.Text, a.Font), m.Width(c.Text, c.Font)
				ah, ch := lineH(a.Font), lineH(c.Font)
				if a.X < c.X+cw && c.X < a.X+aw && a.Y < c.Y+ch-2 && c.Y < a.Y+ah-2 {
					t.Fatalf("width %v: header texts overlap: %q and %q", w, a.Text, c.Text)
				}
			}
		}
	}
}
