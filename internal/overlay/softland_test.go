package overlay

import (
	"os"
	"strings"
	"testing"
	"time"

	"afked/internal/layout"
)

// Soft Landing acceptance tests 1, 2, 3, 5 and 8 (reduced motion) against
// the icon's state machine, on a simulated 60 fps clock.

const frame = time.Second / 60

func run(l *lander, from, to time.Time) (layout.MiniLand, time.Time) {
	var pose layout.MiniLand
	t := from
	for !t.After(to) {
		pose, _ = l.step(t)
		t = t.Add(frame)
	}
	return pose, t
}

// 1. Pointer leaves: expanded through 5999 ms; starts at 6000; settled by
// 7625 (one frame of scheduling tolerance).
func TestSoftLandingStartsAtSixSeconds(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	l := newLander(t0, false)
	l.enter(t0)
	l.leave(t0)
	if p, _ := l.step(t0.Add(5999 * time.Millisecond)); !p.Zero() || l.phase != landExpanded {
		t.Fatal("must stay expanded through 5999 ms")
	}
	if l.due() != t0.Add(LandDelay) {
		t.Fatalf("due %v", l.due().Sub(t0))
	}
	l.step(t0.Add(6000 * time.Millisecond))
	if l.phase != landCollapsing {
		t.Fatal("collapse starts at 6000 ms")
	}
	if p, _ := l.step(t0.Add(7624 * time.Millisecond)); p.Standby() {
		t.Fatal("not settled before 7625 ms")
	}
	p, anim := l.step(t0.Add(7625*time.Millisecond + frame))
	if !p.Standby() || anim || l.phase != landStandby {
		t.Fatal("settled at 7625 ms")
	}
}

// 2. Hover in any phase of the landing: no jump (the first wake frame is
// the current pose), awake within 250 ms, and no landing while hovered.
func TestSoftLandingHoverWakesFromCurrentPose(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	for ms := 0; ms <= 1700; ms += 100 {
		l := newLander(t0, false)
		l.leave(t0)
		start := t0.Add(LandDelay)
		l.step(start)
		at := start.Add(time.Duration(ms) * time.Millisecond)
		before, _ := l.step(at)
		l.enter(at)
		first, _ := l.step(at)
		if first != before {
			t.Fatalf("%d ms: wake jumped %+v → %+v", ms, before, first)
		}
		if p, anim := l.step(at.Add(WakeDur)); !p.Zero() || anim {
			t.Fatalf("%d ms: not awake after 250 ms", ms)
		}
		if p, _ := run(&l, at.Add(WakeDur), at.Add(30*time.Second)); !p.Zero() {
			t.Fatalf("%d ms: landed while hovered", ms)
		}
	}
}

// 3. An eligible notification wakes at once and holds 10 s from the
// latest arrival, then lands with no extra six seconds; a repeat extends
// it without stacking.
func TestSoftLandingNotificationHold(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	l := newLander(t0, false)
	l.leave(t0)
	run(&l, t0, t0.Add(9*time.Second)) // standby
	if l.phase != landStandby {
		t.Fatal("setup: standby")
	}
	n1 := t0.Add(9 * time.Second)
	l.notify(n1)
	if l.phase != landWaking {
		t.Fatal("notification wakes at once")
	}
	n2 := n1.Add(4 * time.Second)
	run(&l, n1, n2)
	l.notify(n2) // a second one, while awake
	if l.due() != n2.Add(NotifyHold) {
		t.Fatalf("hold must run 10 s from the latest arrival, due %v", l.due().Sub(n2))
	}
	run(&l, n2, n2.Add(NotifyHold-time.Millisecond))
	if l.phase != landExpanded {
		t.Fatal("held for 10 s")
	}
	l.step(n2.Add(NotifyHold))
	if l.phase != landCollapsing {
		t.Fatal("lands right at the end of the hold (no extra six seconds)")
	}
	// Interaction guard: the pointer on it at the end of the hold.
	l2 := newLander(t0, false)
	l2.notify(t0)
	l2.enter(t0.Add(9 * time.Second))
	if p, _ := run(&l2, t0, t0.Add(20*time.Second)); !p.Zero() {
		t.Fatal("never lands while hovered")
	}
	l2.leave(t0.Add(20 * time.Second))
	if l2.due() != t0.Add(26*time.Second) {
		t.Fatal("after the hold, interaction re-arms six seconds")
	}
}

// 5. Repeated hover/leave and notifications: one deadline, no stuck pose.
func TestSoftLandingRepeatedEvents(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	l := newLander(t0, false)
	now := t0
	for i := 0; i < 50; i++ {
		l.enter(now)
		now = now.Add(37 * time.Millisecond)
		l.step(now)
		l.leave(now)
		now = now.Add(time.Duration(500+i*97) * time.Millisecond)
		l.step(now)
		if i%7 == 0 {
			l.notify(now)
		}
	}
	last := now
	p, _ := run(&l, now, now.Add(NotifyHold+LandDelay+LandDur+time.Second))
	if !p.Standby() || l.phase != landStandby {
		t.Fatalf("must settle in standby, got phase %d pose %+v", l.phase, p)
	}
	_ = last
	l.enter(now)
	if p, _ := run(&l, now, now.Add(WakeDur+frame)); !p.Zero() {
		t.Fatal("must wake fully")
	}
}

// 8. Reduced motion: state changes at once, no frames.
func TestSoftLandingReducedMotion(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	l := newLander(t0, true)
	l.leave(t0)
	p, anim := l.step(t0.Add(LandDelay))
	if !p.Standby() || anim {
		t.Fatal("reduced motion: lands at once")
	}
	l.enter(t0.Add(LandDelay + time.Second))
	p, anim = l.step(t0.Add(LandDelay + time.Second))
	if !p.Zero() || anim {
		t.Fatal("reduced motion: wakes at once")
	}
}

// Founder (2026-12-11): "discord isn't working on minimize / maximize in
// main overlay"; "discord should never minimize to the minimized overlay".
// The full overlay steps behind Discord while Discord is in front (it
// stays open); the small icon stays on top; otherwise AFKed is on top.
func TestFullOverlayStepsBehindDiscord(t *testing.T) {
	if !yieldToDiscord(false, true, true) {
		t.Fatal("full overlay must step behind Discord while it's in front")
	}
	if yieldToDiscord(true, true, true) {
		t.Fatal("the small icon stays on top (its Discord button must stay reachable)")
	}
	if yieldToDiscord(false, true, false) || yieldToDiscord(false, false, true) {
		t.Fatal("otherwise AFKed stays on top")
	}
	if d, m := miniButtonCentre(1000, 1, true), miniButtonCentre(1000, 1, false); m-d != int32(layout.MiniRefreshW+layout.MiniDiscordGap) {
		t.Fatalf("Discord centre %d, maximize %d", d, m)
	}
}

// Founder (2026-12-11): "share in discord button doesn't work either". It
// reused the Discord button's toggle, which minimizes Discord when it's
// up. Share must only ever bring Discord forward (CB.ShowDiscord).
func TestShareBringsDiscordForward(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(src), "\r\n", "\n") // Windows checkouts use CRLF
	i := strings.Index(s, "case layout.ActShareDiscord:")
	j := strings.Index(s[i+1:], "\n\tcase ")
	if i < 0 || j < 0 {
		t.Fatal("share handler not found")
	}
	block := s[i : i+1+j]
	if !strings.Contains(block, "CB.ShowDiscord()") || strings.Contains(block, "CB.OpenDiscord()") {
		t.Fatalf("share must call ShowDiscord, never the toggle:\n%s", block)
	}
}

// TestRestClickOpensAFKed (audit 2026-12-14 v0.81.1, acceptance 11): a
// click right after the pointer wakes the resting lockup opens AFKed,
// not the site icon the wake slid under the pointer; later clicks reach
// the icons, and an icon that never rested isn't redirected.
func TestRestClickOpensAFKed(t *testing.T) {
	t0 := time.Unix(1000, 0)
	l := newLander(t0, false)
	l.step(t0.Add(LandDelay))
	l.step(t0.Add(LandDelay + LandDur))
	if l.phase != landStandby {
		t.Fatalf("phase %v", l.phase)
	}
	woke := t0.Add(LandDelay + LandDur + time.Second)
	l.enter(woke)
	if !l.restClick(woke.Add(300 * time.Millisecond)) {
		t.Fatal("a click while it wakes belongs to the lockup")
	}
	if l.restClick(woke.Add(2 * time.Second)) {
		t.Fatal("later clicks reach the icons")
	}
	if !restRedirect(layout.Hit{Action: layout.ActResOpen}) || restRedirect(layout.Hit{Action: layout.ActMinimize, Index: 2}) {
		t.Fatal("sites redirect; the new-items count doesn't")
	}
	fresh := newLander(t0, false)
	fresh.enter(t0.Add(time.Second))
	if fresh.restClick(t0.Add(time.Second + 100*time.Millisecond)) {
		t.Fatal("an awake icon's clicks are never redirected")
	}
}
