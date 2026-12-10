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
			if n := countIn(L, "winter solstice"); n != 1 {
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
	for _, want := range []string{"the 30-second catch-up", "your next move"} {
		if countIn(q, want) != 1 {
			t.Fatalf("Important is missing %q", want)
		}
	}
	if countIn(q, "top picks right now") != 0 || countIn(f, "top picks right now") != 1 {
		t.Fatal("Top picks belong to All, not Important")
	}
	if countIn(q, "everything else") != 0 || countIn(f, "everything else") != 1 {
		t.Fatal("All keeps everything open on launch (founder 2026-12-07); Important trims it")
	}
	if !(q.ContentH < f.ContentH && n.ContentH <= f.ContentH) || sw.ContentH != f.ContentH {
		t.Fatalf("depths: important %v all %v new %v sweaty %v", q.ContentH, f.ContentH, n.ContentH, sw.ContentH)
	}
	// The filters are there, keyboard-reachable.
	k := 0
	for _, h := range q.Hits {
		if h.Action == ActTabFilter && h.Key {
			k++
		}
	}
	if k != 3 {
		t.Fatalf("Catch Up has %d filter chips", k)
	}
}

// TestCatchUpExpands: a row shows its details and a reader link only when
// opened (progressive disclosure).
func TestCatchUpExpands(t *testing.T) {
	b := briefing.Demo(catchNow)
	p := briefing.Compose(b, catchNow)
	closed := Build(b, UIState{Depth: DepthQuick}, ApproxMeasurer{}, 760, 1e5, catchNow)
	open := Build(b, UIState{Depth: DepthQuick, Expanded: map[int]bool{p.CatchUp[0].Index: true}}, ApproxMeasurer{}, 760, 1e5, catchNow)
	if countIn(closed, "full patch notes") != 0 || countIn(open, "full patch notes") != 1 {
		t.Fatal("the patch row should open to its details and the full notes link")
	}
	if countIn(open, "nerfed: grenade cooldown") != 1 {
		t.Fatal("expanded patch row should list its other big changes")
	}
}

// TestAwayLabelClearOfDepthControl: founder, 2026-12-10: "since earlier
// today text is a little close to the buttons". At least 8px between them.
func TestAwayLabelClearOfDepthControl(t *testing.T) {
	b := briefing.Demo(catchNow)
	b.AwayFrom = catchNow.Add(-3 * time.Hour)
	for _, w := range []float64{400, 760, 900} {
		L := Build(b, UIState{}, ApproxMeasurer{}, w, 2000, catchNow)
		var labelBottom, ctlTop float64 = -1, -1
		for _, op := range L.Content {
			if op.Kind == OpText && (op.Text == "since earlier today" || strings.HasPrefix(op.Text, "for ")) {
				labelBottom = op.Y + lineH(op.Font)
			}
		}
		for _, h := range L.Hits {
			if h.Action == ActTabFilter && (ctlTop < 0 || h.Y < ctlTop) {
				ctlTop = h.Y
			}
		}
		if labelBottom < 0 || ctlTop < 0 {
			continue
		}
		if ctlTop-labelBottom < 8 {
			t.Fatalf("width %v: label ends %v, switch starts %v", w, labelBottom, ctlTop)
		}
	}
}
