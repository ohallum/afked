package layout

import (
	"reflect"
	"testing"

	"afked/internal/briefing"
)

// A slide frame layers the drawer over the page built once with the drawer
// closed; it must draw exactly what a full build draws at that point.
func TestWithDrawerMatchesAFullBuild(t *testing.T) {
	b := briefing.Demo(catchNow)
	st0 := UIState{Expanded: map[int]bool{}}
	base := Build(b, st0, ApproxMeasurer{}, 627, 900, catchNow)
	for _, d := range []float64{0.1, 0.5, 0.9, 1} {
		st := st0
		st.DrawerT = d
		full := Build(b, st, ApproxMeasurer{}, 627, 900, catchNow)
		fast := WithDrawer(base, b, st, ApproxMeasurer{})
		if !reflect.DeepEqual(full.Top, fast.Top) || !reflect.DeepEqual(full.Hits, fast.Hits) || !reflect.DeepEqual(full.Content, fast.Content) {
			t.Errorf("DrawerT %.1f: slide frame differs from a full build (top %d/%d ops, hits %d/%d)", d, len(fast.Top), len(full.Top), len(fast.Hits), len(full.Hits))
		}
	}
	if len(base.Top) != len(WithDrawer(base, b, st0, ApproxMeasurer{}).Top) {
		t.Error("closed drawer added ops")
	}
	// base is not changed by a frame
	n := len(base.Hits)
	st := st0
	st.DrawerT = 0.5
	WithDrawer(base, b, st, ApproxMeasurer{})
	if len(base.Hits) != n {
		t.Error("WithDrawer changed its base")
	}
}
