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
	L := Build(b, UIState{}, m, 400, 600, now)
	if L.H != 600 || L.MaxScroll <= 0 || L.BarH <= 0 {
		t.Fatalf("long briefing must cap at max height and scroll: H=%v maxScroll=%v", L.H, L.MaxScroll)
	}
	if L.ViewY+L.ViewH > L.H {
		t.Fatal("viewport overflows panel")
	}
	// Footer button is always visible and clickable.
	h, ok := L.HitTest(200, L.H-40, 0)
	if !ok || h.Action != ActDismiss {
		t.Fatalf("dismiss button hit = %+v %v", h, ok)
	}
	// Close button top-right.
	if h, ok := L.HitTest(L.W-25, 18, 0); !ok || h.Action != ActClose {
		t.Fatalf("close hit = %+v %v", h, ok)
	}
	// First card toggles; scrolled content maps correctly.
	if h, ok := L.HitTest(100, L.ViewY+30, 0); !ok || h.Action != ActToggle || h.Index != 0 {
		t.Fatalf("card hit = %+v %v", h, ok)
	}
	if h, ok := L.HitTest(100, L.ViewY+30, L.MaxScroll); !ok || h.Index == 0 {
		t.Fatalf("scrolled hit should land on a later card: %+v", h)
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
	a := Build(b, UIState{}, m, 400, 5000, now)
	e := Build(b, UIState{Expanded: map[int]bool{0: true}}, m, 400, 5000, now)
	if e.ContentH <= a.ContentH {
		t.Fatalf("expanded %v <= collapsed %v", e.ContentH, a.ContentH)
	}
}

func TestCaughtUpIsCompact(t *testing.T) {
	m := ApproxMeasurer{}
	L := Build(briefing.DemoCaughtUp(now), UIState{}, m, 400, 900, now)
	if L.H > 260 || L.MaxScroll != 0 || len(L.Content) != 0 {
		t.Fatalf("caught-up should be compact: H=%v", L.H)
	}
	svg := L.SVG(0)
	if !strings.Contains(svg, "All caught up. Game on.") || !strings.Contains(svg, ">Time to Play<") || !strings.Contains(svg, ">afked<") {
		t.Fatal("caught-up copy missing from render")
	}
}
