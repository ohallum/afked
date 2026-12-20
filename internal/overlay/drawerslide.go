package overlay

import "time"

// drawerSlideSecs: the navigation drawer's slide.
const drawerSlideSecs = 0.18

// drawerSlide: the drawer's position for now, and whether it has arrived.
func drawerSlide(from, to float64, since time.Duration) (float64, bool) {
	p := since.Seconds() / drawerSlideSecs
	if p >= 1 || from == to {
		return to, true
	}
	if p < 0 {
		p = 0
	}
	return from + (to-from)*p, false
}
