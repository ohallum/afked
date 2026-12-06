package tray

import "math"

// IconPixels draws the GameIntel mark as RGBA: an electric-purple rounded
// square with a white "radar" ring and dot. Pure math, antialiased, no
// image assets to ship.
func IconPixels(n int) []byte {
	out := make([]byte, n*n*4)
	fn := float64(n)
	half := fn / 2
	rad := fn * 0.22
	ringR, ringW, dotR := fn*0.26, fn*0.085, fn*0.09
	cov := func(d float64) float64 { return math.Max(0, math.Min(1, 0.5-d)) } // signed distance -> coverage
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			// rounded square SDF
			qx := math.Abs(px-half) - (half - 0.5 - rad)
			qy := math.Abs(py-half) - (half - 0.5 - rad)
			outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - rad
			a := cov(outside)
			r, g, b := 139.0, 92.0, 246.0 // #8B5CF6
			d := math.Hypot(px-half, py-half)
			white := math.Max(cov(math.Abs(d-ringR)-ringW/2), cov(d-dotR))
			r, g, b = r+(255-r)*white, g+(255-g)*white, b+(255-b)*white
			i := (y*n + x) * 4
			out[i], out[i+1], out[i+2], out[i+3] = byte(r), byte(g), byte(b), byte(a*255)
		}
	}
	return out
}
