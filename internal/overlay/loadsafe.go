package overlay

import (
	"time"

	"afked/internal/layout"
)

// Opening AFKed from its small icon while the first briefing is still
// loading (founder, 2026-12-11: minimize / maximize / minimize quickly
// before it loads froze it): the window comes back as it is, with no quick
// fade and no second refresh, because the loading screen is already
// checking, and a fade that ends must never stop the loading animation.

// restorePlan: what opening from the icon does: the overlay at once, and
// the quiet in-place check. No fade, even with something new (founder,
// 2026-12-13: "when I click notifications icon on minimized overlay, it is
// transparent for a second": the crossfade from the loading frame read as
// see-through); new items are marked at the top of Catch Up instead.
func restorePlan(loading, hasNew bool) (fade, refresh bool) {
	if loading {
		return false, false
	}
	return false, true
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

// yieldToDiscord: while Discord is the window in front, the full overlay
// steps behind it (founder, 2026-12-11: "discord isn't working on minimize
// / maximize in main overlay", and "discord should never minimize to the
// minimized overlay"). AFKed stays on top of everything so it can sit over
// the game, which hid Discord opening and minimizing behind its panel.
// Back in the game (or Discord minimized), AFKed is on top again. The
// small icon stays on top: it covers almost nothing and its Discord button
// must stay reachable.
func yieldToDiscord(minimized, visible, discordInFront bool) bool {
	return visible && !minimized && discordInFront
}

// miniButtonCentre: where a small-icon button's centre sits, from the
// icon's right edge (px): the maximize button is last, Discord just before
// it. Used to land the button the player will want next under the pointer.
func miniButtonCentre(right int32, scale float64, discord bool) int32 {
	if discord {
		return right - int32((layout.MiniRefreshW*1.5+layout.MiniDiscordGap)*scale)
	}
	return right - int32(layout.MiniRefreshW*scale*0.5)
}

// miniShift (v0.71 P0.6: "-" and Time to Play / the hotkey landed the icon
// 56 px apart): every way of minimizing puts the icon's open button exactly
// where the full overlay's "-" was, whatever the pointer did. iconRight:
// the icon's right edge before any shift.
func miniShift(minusCX, iconRight int32, scale float64) int32 {
	return minusCX - miniButtonCentre(iconRight, scale, false)
}

// clickGuard (P0.6): Discord fired twice in 2 s, and a click right after a
// collapse landed on the new control under the pointer. Discord toggles at
// most once per 400 ms, and no click counts within 600 ms of a collapse or
// expand.
type clickGuard struct{ lastDiscord, lastFlip time.Time }

const (
	discordDebounce = 400 * time.Millisecond
	flipQuiet       = 600 * time.Millisecond
)

func (g *clickGuard) flipped(now time.Time) { g.lastFlip = now }

// clickOK: a click on a control that changes something outside AFKed.
func (g *clickGuard) clickOK(now time.Time) bool {
	return g.lastFlip.IsZero() || now.Sub(g.lastFlip) >= flipQuiet
}

// discordOK: the leading click of a burst toggles Discord; the rest don't.
func (g *clickGuard) discordOK(now time.Time) bool {
	if !g.clickOK(now) || (!g.lastDiscord.IsZero() && now.Sub(g.lastDiscord) < discordDebounce) {
		return false
	}
	g.lastDiscord = now
	return true
}

// Loading never stays on screen once it reaches 100% (QA v0.95.2-RC4: after
// a manual refresh, Counter-Strike 2, Call of Duty, Apex and Dota 2 kept
// "Update Complete. 100%" through four captures). Two guards:
//
//   - loadWatchdog: the 1-second tick re-arms the animation timer while the
//     loading screen or its fade is up, so a lost or stopped timer can never
//     freeze the completion frame.
//   - glideStops: a wheel glide whose target the loading screen can't reach
//     (it has nothing to scroll) ends at once, so "a scroll is under way"
//     never outlives the page it started on.
func loadWatchdog(visible, loading, fading bool) bool {
	return visible && (loading || fading)
}

// glideStops: the glide ends when it is close to its target, or when the
// page can no longer reach it.
func glideStops(scroll, target, maxScroll float64) bool {
	if target > maxScroll {
		target = maxScroll
	}
	if target < 0 {
		target = 0
	}
	d := target - scroll
	return d < 0.5 && d > -0.5
}
