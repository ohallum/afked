package layout

import (
	"testing"

	"afked/internal/briefing"
)

// QA v0.95.2-RC6: burst captures every ~220 ms after a normal refresh showed
// the briefing with the loading logo, "Update Complete." and the 100% bar
// faded over it. What the briefing fades in from holds none of the
// loading screen: no text, no bar, no logo, only the empty panel.
func TestBriefingFadesInOnAnEmptyPanel(t *testing.T) {
	b := briefing.Demo(now)
	b.State = briefing.StateLoading
	for _, w := range []float64{420, 560, 700} {
		L := Build(b, UIState{Ready: true, ReadyT: CompleteDur, AnimT: 3}, ApproxMeasurer{}, w, 900, now)
		if len(L.Header)+len(L.Content)+len(L.Footer)+len(L.Top)+len(L.Panel) == 0 {
			t.Fatal("the loading screen drew nothing")
		}
		E := EmptyPanel(L)
		if len(E.Header)+len(E.Content)+len(E.Footer)+len(E.Top) != 0 {
			t.Fatalf("width %.0f: the fade's first frame keeps loading-screen drawing", w)
		}
		for _, op := range E.Panel {
			if op.Kind == OpText || op.Kind == OpImage || op.W < w-2 {
				t.Fatalf("width %.0f: the fade's first frame keeps %v", w, op)
			}
		}
		if E.W != L.W || E.H != L.H {
			t.Fatal("the fade must keep the window's size so nothing jumps")
		}
	}
}
