package layout

import (
	"sort"
	"testing"
	"time"

	"afked/internal/briefing"
)

// TestTabLabelsNeverRunTogether (QA v0.95.2-RC3/RC4: Warframe's tab row was
// cramped, "Discover Builds 1 Farming Prime Rotations…" with almost no
// space between names): a tab row tightens by at most 6 px a tab; past that
// it uses short names, then scrolls. Every visible tab's content (name and
// badge) keeps at least 12 px from the next one, on games with many tabs,
// at every common window width.
func TestTabLabelsNeverRunTogether(t *testing.T) {
	m := ApproxMeasurer{}
	for _, key := range []string{"steam-230410", "bnet-wow@forever", "bnet-wow", "steam-271590", "steam-359550"} {
		for w := 440.0; w <= 900; w += 20 {
			b := briefing.Demo(now)
			b.GameKey = key
			// Every tab the game has, as on a busy week.
			g, ok := navFor(key)
			if !ok {
				t.Fatalf("%s has no menu", key)
			}
			b.TabsSeen = map[string]time.Time{}
			for _, d := range g.Dests {
				b.TabsSeen[DestID(d)] = b.Generated
			}
			L := Build(b, UIState{}, m, w, 1000, now)
			rowY := -1.0
			for _, h := range L.Hits {
				if h.Action == ActTab && h.Index == 0 {
					rowY = h.Y // Discover: the tab row
					break
				}
			}
			var cells []Hit
			for _, h := range L.Hits {
				if h.Action == ActTab && h.Index != TabToolkit && h.Y == rowY {
					cells = append(cells, h)
				}
			}
			if len(cells) < 3 {
				continue
			}
			sort.Slice(cells, func(i, j int) bool { return cells[i].X < cells[j].X })
			y := cells[0].Y
			type ext struct{ a, b float64 }
			spans := make([]ext, len(cells))
			for i := range spans {
				spans[i] = ext{1e9, -1e9}
			}
			for _, op := range L.Header {
				if op.Y < y || op.Y > y+cells[0].H || op.H == TokChromeTabUnderline {
					continue
				}
				x0, x1 := op.X, op.X+op.W
				if op.Kind == OpText {
					x1 = op.X + m.Width(op.Text, op.Font)
				} else if op.Kind != OpRoundRect || op.W < 10 {
					continue // a badge counts; a 6 px corner dot sits on its name
				}
				for i, c := range cells {
					if x0 >= c.X-0.5 && x0 < c.X+c.W {
						if x0 < spans[i].a {
							spans[i].a = x0
						}
						if x1 > spans[i].b {
							spans[i].b = x1
						}
					}
				}
			}
			for i := 1; i < len(spans); i++ {
				if spans[i].b < 0 || spans[i-1].b < 0 {
					continue
				}
				if gap := spans[i].a - spans[i-1].b; gap < 11.5 {
					t.Errorf("%s at %.0f px: tabs %d and %d only %.1f px apart", key, w, i-1, i, gap)
				}
			}
		}
	}
}
