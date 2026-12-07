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
		for _, want := range []string{"Your gaming intelligence agent", ">Time to Play<"} {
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

func TestLoadingBarFills(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	b.State, b.Complete = briefing.StateRefreshing, false
	width := func(st UIState) float64 {
		L := Build(b, st, m, 760, 900, now)
		w := 0.0
		for _, op := range L.Footer {
			if op.Kind == OpRoundRect && op.Fill == TokBrandAfkPurple && op.H == 4 {
				w = op.W
			}
		}
		return w
	}
	a, c := width(UIState{ProgDone: 3, ProgTotal: 30}), width(UIState{ProgDone: 24, ProgTotal: 30})
	if !(a > 0 && c > a) {
		t.Fatalf("bar should fill as sources finish: %v -> %v", a, c)
	}
	if svg := Build(b, UIState{ProgDone: 30, ProgTotal: 30}, m, 760, 900, now).SVG(0); strings.Contains(svg, ">100%<") || strings.Contains(svg, ">Update Complete.<") {
		t.Fatal("never 100% / Update Complete before the briefing is actually complete")
	}
	if svg := Build(b, UIState{ProgDone: 12, ProgTotal: 31}, m, 760, 900, now).SVG(0); !strings.Contains(svg, "Checking sources… 12 of 31") {
		t.Fatal("progress label")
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
