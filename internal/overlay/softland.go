package overlay

import (
	"time"

	"afked/internal/layout"
)

// Soft Landing timing contract (approved 09E, founder 2026-12-11).
const (
	LandDelay  = 6000 * time.Millisecond // inactivity before the landing starts
	LandDur    = 1625 * time.Millisecond // the landing itself
	WakeDur    = 250 * time.Millisecond  // waking, from wherever it is
	NotifyHold = 10 * time.Second        // awake after an eligible notification
)

type landPhase int

const (
	landExpanded landPhase = iota
	landCollapsing
	landStandby
	landWaking
)

// lander is the small icon's one state machine: expanded → collapsing →
// standby → waking → expanded. It holds no timers itself; the window asks
// it when the next landing is due (one inactivity timer) and for frames
// while it moves (one animation timer), so stale callbacks can't act: every
// answer comes from the current state.
type lander struct {
	phase       landPhase
	hovered     bool      // pointer on the icon (or dragging it): never lands
	lastAct     time.Time // last interaction, or when the pointer left
	notifyUntil time.Time // awake until at least here (latest eligible notification + 10 s)
	start       time.Time // current animation began
	from        layout.MiniLand
	reduce      bool      // reduced motion: change state at once
	restWoke    time.Time // the pointer woke it from the "powered by afked.ai" lockup
}

// RestClickWindow: a click this soon after the pointer woke the resting
// lockup was aimed at the lockup, so it opens AFKed, whatever icon the
// wake slid under the pointer (audit 2026-12-14 v0.81.1: clicking the
// pill opened a website in the browser).
const RestClickWindow = 900 * time.Millisecond

// restClick: whether a click now belongs to the lockup the pointer woke.
func (l *lander) restClick(now time.Time) bool {
	return !l.restWoke.IsZero() && now.Sub(l.restWoke) < RestClickWindow
}

func newLander(now time.Time, reduce bool) lander {
	return lander{lastAct: now, reduce: reduce}
}

// due: when it may start landing, max(last interaction + 6 s, latest
// eligible notification + 10 s). Zero while hovered.
func (l *lander) due() time.Time {
	if l.hovered {
		return time.Time{}
	}
	d := l.lastAct.Add(LandDelay)
	if l.notifyUntil.After(d) {
		d = l.notifyUntil
	}
	return d
}

// enter: the pointer arrived (or a drag began). Wakes at once.
func (l *lander) enter(now time.Time) {
	l.hovered = true
	l.lastAct = now
	if l.phase == landStandby || l.phase == landCollapsing {
		l.restWoke = now
	}
	l.wake(now)
}

// leave: the pointer left; the 6 s count starts now.
func (l *lander) leave(now time.Time) {
	l.hovered = false
	l.lastAct = now
}

// interact: a click or key on the icon.
func (l *lander) interact(now time.Time) {
	l.lastAct = now
	l.wake(now)
}

// notify: an eligible notification (the player's filters and Do Not
// Disturb already passed). Wakes at once and holds 10 s from the latest
// one; repeats only move the deadline.
func (l *lander) notify(now time.Time) {
	if u := now.Add(NotifyHold); u.After(l.notifyUntil) {
		l.notifyUntil = u
	}
	l.wake(now)
}

func (l *lander) wake(now time.Time) {
	switch l.phase {
	case landCollapsing, landStandby:
		if l.reduce {
			l.phase = landExpanded
			return
		}
		l.from = l.at(now) // reverse from the current pose, never a reset frame
		l.phase, l.start = landWaking, now
	}
}

// at: the pose now.
func (l *lander) at(now time.Time) layout.MiniLand {
	switch l.phase {
	case landCollapsing:
		return layout.LandAt(float64(now.Sub(l.start)) / float64(time.Millisecond))
	case landStandby:
		return layout.LandAt(layout.LandTotalMs)
	case landWaking:
		return l.from.Lerp(layout.MiniLand{}, layout.WakeEase(float64(now.Sub(l.start))/float64(WakeDur)))
	}
	return layout.MiniLand{}
}

// step advances the state to now: starts the landing when it's due, ends
// finished animations. It returns the pose and whether frames are needed.
func (l *lander) step(now time.Time) (layout.MiniLand, bool) {
	switch l.phase {
	case landExpanded:
		if d := l.due(); !d.IsZero() && !now.Before(d) {
			if l.reduce {
				l.phase = landStandby
				return l.at(now), false
			}
			l.phase, l.start = landCollapsing, now
		}
	case landCollapsing:
		if now.Sub(l.start) >= LandDur {
			l.phase = landStandby
		}
	case landWaking:
		if now.Sub(l.start) >= WakeDur {
			l.phase = landExpanded
		}
	}
	return l.at(now), l.phase == landCollapsing || l.phase == landWaking
}

// restRedirect: the small icon's hits a click on the waking lockup must
// not reach (a site, Discord, refresh); the new-items count and the
// restore itself stay as they are.
func restRedirect(h layout.Hit) bool {
	switch h.Action {
	case layout.ActResOpen, layout.ActOpenDiscord, layout.ActRefresh, layout.ActOpen:
		return true
	}
	return false
}
