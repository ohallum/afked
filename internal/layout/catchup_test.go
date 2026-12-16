package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

var catchNow = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func countIn(L Layout, sub string) int {
	n := 0
	for _, op := range L.Content {
		if op.Kind == OpText && strings.Contains(strings.ToLower(op.Text), sub) {
			n++
		}
	}
	return n
}

// TestOverviewEachStoryOnce: Intelligence 2.0 acceptance (no repeated
// stories). The demo's Winter Solstice event was on the Overview four
// times; at Quick and Full it's on the page once.
func TestOverviewEachStoryOnce(t *testing.T) {
	b := briefing.Demo(catchNow)
	for _, d := range []string{DepthQuick, DepthFull} {
		for _, w := range []float64{400, 760} {
			L := Build(b, UIState{Depth: d}, ApproxMeasurer{}, w, 1e5, catchNow)
			// At most once; an event now lives in Events, not the card (R1).
			if n := countIn(L, "winter solstice"); n > 1 {
				t.Fatalf("%s at %v: Winter Solstice shown %d times", d, w, n)
			}
			if n := countIn(L, "scheduled maintenance"); n != 1 {
				t.Fatalf("%s at %v: maintenance shown %d times", d, w, n)
			}
		}
	}
}

// TestOverviewDepths: Catch Up's filters (navigation handoff): Important
// is the catch-up and next move only; All adds everything; Since Last
// Played leaves out older material. Same data, no fetch. Sweaty (retired)
// opens as All.
func TestOverviewDepths(t *testing.T) {
	b := briefing.Demo(catchNow)
	q := Build(b, UIState{Depth: DepthQuick}, ApproxMeasurer{}, 760, 1e5, catchNow)
	f := Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, catchNow)
	n := Build(b, UIState{Depth: DepthNew}, ApproxMeasurer{}, 760, 1e5, catchNow)
	sw := Build(b, UIState{Depth: DepthSweaty}, ApproxMeasurer{}, 760, 1e5, catchNow)
	for _, want := range []string{"while you were afk", "your next move"} {
		if countIn(q, want) != 1 {
			t.Fatalf("Important is missing %q", want)
		}
	}
	if countIn(q, "top picks right now") != 0 || countIn(f, "top picks right now") != 1 {
		t.Fatal("Top picks belong to All, not Important")
	}
	// D29 (2026-12-15): a game without a What's New tab gets its patches
	// and developer posts on Discover under All; Important trims them.
	if countIn(q, "patches & developer news") != 0 || countIn(f, "patches & developer news") != 1 || countIn(f, "more in what's new") != 0 || countIn(f, "everything else") != 0 {
		t.Fatal("All folds What's New into Discover; Important trims it")
	}
	if !(q.ContentH < f.ContentH && n.ContentH <= f.ContentH) || sw.ContentH != f.ContentH {
		t.Fatalf("depths: important %v all %v new %v sweaty %v", q.ContentH, f.ContentH, n.ContentH, sw.ContentH)
	}
	// No filter chips on Catch Up (founder, 2026-12-10: "I dont think we
	// need these"); depth is a setting.
	for _, h := range q.Hits {
		if h.Action == ActTabFilter {
			t.Fatal("Catch Up has filter chips")
		}
	}
}

// TestCatchUpExpands: a row shows its details and a reader link only when
// opened (progressive disclosure).
func TestCatchUpExpands(t *testing.T) {
	// Since 2026-12-16 the latest patch is Discover's first block (founder:
	// "the update changes … should always be the top thing"), with its
	// named, sized changes; it isn't a catch-up row too.
	b := briefing.Demo(catchNow)
	closed := Build(b, UIState{Depth: DepthQuick}, ApproxMeasurer{}, 760, 1e5, catchNow)
	if countIn(closed, "latest patch ·") != 1 || countIn(closed, "→") == 0 {
		t.Fatal("the latest patch isn't the first block with its sized changes")
	}
}

// TestNarrowCatchUpLinksTheRest (audit 2026-12-14 v0.81.1): at the
// default 400 px width, Discover never ends "That's everything new" over
// unread stories it didn't show. Since D29 (2026-12-15) a game without a
// What's New tab shows that content on Discover itself, so there is no
// link to a tab that no longer exists.
func TestNarrowCatchUpLinksTheRest(t *testing.T) {
	b := briefing.Demo(catchNow)
	L := Build(b, UIState{}, ApproxMeasurer{}, 400, 1e5, catchNow)
	if countIn(L, "patches & developer news") != 1 || countIn(L, "more in what's new") != 0 {
		t.Fatal("narrow Discover shows What's New's content, with no link to a missing tab")
	}
	if countIn(L, "that's everything new") != 0 {
		t.Fatal("\"That's everything new\" over stories not shown")
	}
	for _, h := range L.Hits {
		if h.Action == ActTab && strings.Contains(h.Tip, "What's New") {
			t.Fatal("a link to a What's New tab the game doesn't have")
		}
	}
}
