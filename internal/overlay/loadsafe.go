package overlay

import "afked/internal/layout"

// Opening AFKed from its small icon while the first briefing is still
// loading (founder, 2026-12-11: minimize / maximize / minimize quickly
// before it loads froze it): the window comes back as it is, with no quick
// fade and no second refresh, because the loading screen is already
// checking, and a fade that ends must never stop the loading animation.

// restorePlan: what opening from the icon does.
func restorePlan(loading bool) (fade, refresh bool) {
	if loading {
		return false, false
	}
	return true, true
}

// fadeEndKeepsTimer: the animation timer keeps running after a fade when
// the loading screen still needs it.
func fadeEndKeepsTimer(loading bool) bool { return loading }

// reopenState: opening from the small icon returns exactly where the
// player was (founder, 2026-12-11: "shouldn't reset the scroll to the
// top"): same page, tab and reader, the scroll saved at minimize; new items
// arrive as the Catch Up strip and tab counts.
func reopenState(st layout.UIState, savedScroll float64, fresh []int) layout.UIState {
	st.Minimized, st.Teaser = false, 0
	st.Scroll = savedScroll
	st.Fresh = fresh
	return st
}
