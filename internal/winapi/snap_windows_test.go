package winapi

import "testing"

// TestSnap: shapes land on whole device pixels (sharpness, founder
// 2026-12-10). A 1px divider at y=10.4 is one pixel, never two half ones.
func TestSnap(t *testing.T) {
	for _, c := range []struct{ in, want [4]float64 }{
		{[4]float64{12.5 * 1.5, 30.25 * 1.5, 200.3, 40.6}, [4]float64{19, 45, 200, 41}},
		{[4]float64{0, 10.4, 300, 1}, [4]float64{0, 10, 300, 1}},
		{[4]float64{5.2, 5.2, 0.3, 0.3}, [4]float64{5, 5, 1, 1}},
	} {
		x, y, w, h := Snap(c.in[0], c.in[1], c.in[2], c.in[3])
		if got := [4]float64{x, y, w, h}; got != c.want {
			t.Errorf("Snap%v = %v, want %v", c.in, got, c.want)
		}
	}
}
