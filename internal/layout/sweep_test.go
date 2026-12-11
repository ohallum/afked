package layout

import (
	"fmt"
	"testing"
	"time"

	"afked/internal/briefing"
)

// TestNoOverflowAnywhere (debug pass, 2026-12-10): every tab and page at
// 400, 760 and 900px, dark and light: no text past the panel edge, no
// click target outside it, no two click targets on top of each other
// (overlays like the drawer and profile menu sit on top by design).
func TestNoOverflowAnywhere(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	m := ApproxMeasurer{}
	states := map[string]UIState{}
	for _, tb := range gameTabs(b) {
		states[fmt.Sprintf("tab-%s", tb.label)] = UIState{Tab: tb.id}
	}
	for _, p := range []string{PageSettings, PageGames, PageDiscover, PageAbout, PageFeedback, PageSearch} {
		states["page-"+p] = UIState{Page: p}
	}
	states["profile"] = UIState{ProfileOpen: true}
	states["discord-catchup"] = UIState{HasDiscord: true}
	states["discord-watch"] = UIState{HasDiscord: true, Tab: TabWatch}
	states["drawer"] = UIState{DrawerT: 1}
	for name, st := range states {
		for _, w := range []float64{400, 760, 900} {
			for _, light := range []bool{false, true} {
				st.Light = light
				L := Build(b, st, m, w, 4000, now)
				for _, layer := range [][]Op{L.Header, L.Content, L.Top} {
					for _, op := range layer {
						if op.Kind == OpText && op.Text != "" {
							if r := op.X + m.Width(op.Text, op.Font); r > w+2 {
								t.Errorf("%s w=%v: text overflows (%.0f > %.0f): %q", name, w, r, w, op.Text)
							}
						}
					}
				}
				for _, h := range L.Hits {
					if h.X < -1 || h.X+h.W > w+1 {
						t.Errorf("%s w=%v: hit outside panel: %v x=%.0f w=%.0f", name, w, h.Action, h.X, h.W)
					}
				}
				for i := range L.Hits {
					if name == "drawer" || name == "profile" {
						break // overlays sit on top by design
					}
					for j := i + 1; j < len(L.Hits); j++ {
						a, c := L.Hits[i], L.Hits[j]
						if a.InContent != c.InContent || a.Action == ActToggle || c.Action == ActToggle {
							continue
						}
						ox := minf(a.X+a.W, c.X+c.W) - maxf(a.X, c.X)
						oy := minf(a.Y+a.H, c.Y+c.H) - maxf(a.Y, c.Y)
						if ox > 4 && oy > 4 && !(a.Action == c.Action && a.Index == c.Index) {
							t.Errorf("%s w=%v light=%v: hits overlap %v[%d] and %v[%d] at y=%.0f", name, w, light, a.Action, a.Index, c.Action, c.Index, a.Y)
						}
					}
				}
			}
		}
	}
}
