package overlay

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
