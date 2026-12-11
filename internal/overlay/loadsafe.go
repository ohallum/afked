package overlay

import "afked/internal/layout"

// Opening AFKed from its small icon while the first briefing is still
// loading (founder, 2026-12-11: minimize / maximize / minimize quickly
// before it loads froze it): the window comes back as it is, with no quick
// fade and no second refresh, because the loading screen is already
// checking, and a fade that ends must never stop the loading animation.

// restorePlan: what opening from the icon does. The quick loading-screen
// fade only when something new arrived while minimized (founder,
// 2026-12-11: "I don't like that I see the loading screen for a split
// second… only if there's a new update"); the quiet in-place check always.
func restorePlan(loading, hasNew bool) (fade, refresh bool) {
	if loading {
		return false, false
	}
	return hasNew, true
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

// tuckForDiscord: opening Discord from the full overlay tucks AFKed into
// its small icon (founder, 2026-12-11: "discord isn't working on minimize /
// maximize in main overlay, but it's working in the minimized overlay").
// AFKed stays on top of everything so it can sit over the game, which
// means Discord opened or minimized behind the big panel and nothing
// seemed to happen. The small icon covers almost nothing, and its own
// Discord button then minimizes Discord again. Not when the click will
// minimize Discord (already in front), nor while loading or already small.
func tuckForDiscord(minimized, loading bool, gameKey string, discordInFront bool) bool {
	return !minimized && !loading && gameKey != "" && !discordInFront
}

// miniButtonCentre: where a small-icon button's centre sits, from the
// icon's right edge (px): the maximize button is last, Discord just before
// it. Used to land the button the player will want next under the pointer.
func miniButtonCentre(right int32, scale float64, discord bool) int32 {
	k := 0.5
	if discord {
		k = 1.5
	}
	return right - int32(layout.MiniRefreshW*scale*k)
}
