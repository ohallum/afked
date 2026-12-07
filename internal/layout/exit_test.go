package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
)

// Orbital Collapse (founder-approved, 2026-12-07): 720 ms, nothing
// clickable while it plays, dashboard gone by ~216 ms, rings + wordmark
// contract, a final point appears and is gone at the end.
func TestOrbitalCollapse(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	frame := func(sec float64) Layout {
		return Build(b, UIState{Exiting: true, ExitT: sec}, m, 760, 900, now)
	}
	if ExitDur < 0.7 || ExitDur > 0.74 {
		t.Fatalf("duration %v, want ~720 ms", ExitDur)
	}
	for _, sec := range []float64{0, 0.1, 0.3, 0.5, 0.65} {
		if n := len(frame(sec).Hits); n != 0 {
			t.Fatalf("t=%v: %d hits: nothing may be clickable mid-dismissal", sec, n)
		}
	}
	// By 216 ms the dashboard is fully covered (opaque fade layer).
	f := frame(0.22)
	opaque := false
	for _, op := range f.Top {
		if op.Kind == OpRoundRect && op.X == 0 && op.Y == 0 && op.W == f.W && op.Alpha == 0 && op.Fill == Color(TokCanvas) {
			opaque = true
		}
	}
	if !opaque {
		t.Fatal("dashboard faded out by ~216 ms")
	}
	// Mid-way: rings and wordmark visible; dashboard scaled to 95%.
	mid := frame(0.3).SVG(0)
	if !strings.Contains(mid, "<path") || !strings.Contains(mid, "<polyline") {
		t.Fatal("wordmark and rings visible mid-animation")
	}
	// The final point exists around 84% and nothing is left at 720 ms.
	core := false
	for _, op := range frame(0.84 * ExitDur).Top {
		if op.Fill == highlight && op.W > 0 && op.W <= 9 {
			core = true
		}
	}
	if !core {
		t.Fatal("final purple-white point around 84%")
	}
	// Frame 0 still shows the dashboard (no opaque cover yet).
	for _, op := range frame(0).Top {
		if op.Kind == OpRoundRect && op.X == 0 && op.Y == 0 && op.Fill == Color(TokCanvas) {
			t.Fatal("t=0 must not cover the dashboard")
		}
	}
	end := frame(ExitDur)
	for _, op := range end.Top {
		if op.Kind == OpPath || (op.Fill == highlight && op.W > 0.5) {
			t.Fatalf("at 720 ms everything has converged and vanished: %+v", op)
		}
	}
	if !ExitDone(UIState{ExitT: ExitDur}) || ExitDone(UIState{ExitT: 0.5}) {
		t.Fatal("ExitDone at 720 ms")
	}
}
