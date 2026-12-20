package overlay

import (
	"testing"
	"time"
)

// Founder, 2026-12-19: "the sidebar slider is still choppy when it slides
// out". The slide follows the clock: a late frame lands where the clock
// says (it doesn't slow the slide down), it arrives at 180 ms whatever the
// frame rate, and closing mid-slide goes back from where it is.
func TestDrawerSlideFollowsTheClock(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	if v, done := drawerSlide(0, 1, ms(90)); done || v < 0.49 || v > 0.51 {
		t.Errorf("half way at 90 ms: %.2f %v", v, done)
	}
	// Ticks at 16 ms and one late tick (70 ms gap): same place as the clock.
	a, _ := drawerSlide(0, 1, ms(16*3+70))
	b, _ := drawerSlide(0, 1, ms(118))
	if a != b {
		t.Errorf("a late tick lands at %.3f, the clock says %.3f", a, b)
	}
	if v, done := drawerSlide(0, 1, ms(180)); !done || v != 1 {
		t.Errorf("not open at 180 ms: %.2f %v", v, done)
	}
	if v, done := drawerSlide(0.6, 0, ms(90)); done || v < 0.29 || v > 0.31 {
		t.Errorf("closing from 0.6, half way: %.2f", v)
	}
	if v, done := drawerSlide(0, 1, -ms(5)); done || v != 0 {
		t.Errorf("before the start: %.2f", v)
	}
}
