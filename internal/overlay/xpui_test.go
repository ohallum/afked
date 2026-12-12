package overlay

import (
	"testing"
	"time"

	"afked/internal/xp"
)

// Celebrations queue and show one at a time; batched plain level-ups
// coalesce; reduced motion skips the entrance.
func TestXPCelebrationQueue(t *testing.T) {
	now := time.Now()
	u := xpUI{}
	u.push([]xp.Celebration{{Kind: "level", Level: 2}, {Kind: "level", Level: 3}, {Kind: "achievement", Title: "Press Start"}})
	if len(u.queue) != 2 || u.queue[0].Level != 3 {
		t.Fatalf("queue %+v", u.queue)
	}
	if !u.next(now) || u.showing.Level != 3 || u.next(now) {
		t.Fatal("one at a time")
	}
	if u.celebrateT(now) != 0 || u.celebrateT(now.Add(time.Second)) != 1 {
		t.Fatal("entrance")
	}
	u.close()
	if !u.next(now) || u.showing.Title != "Press Start" {
		t.Fatal("next")
	}
	r := xpUI{reduce: true}
	r.push([]xp.Celebration{{Kind: "level"}})
	r.next(now)
	if r.celebrateT(now) != 1 {
		t.Fatal("reduced motion animates")
	}
	if gainT(now, now.Add(3*time.Second)) != 0 || gainT(now, now) != 1 {
		t.Fatal("gain float")
	}
}

// Level-up notices fade on their own (founder, 2026-12-12): 3.5 s (v0.71
// P0.6), 7 s with "Equip now", then a 300 ms fade, then the next one.
func TestXPNoticeFades(t *testing.T) {
	var u xpUI
	t0 := time.Unix(1000, 0)
	u.push([]xp.Celebration{{Kind: "achievement", Title: "A"}, {Kind: "milestone", Title: "B", Reward: []string{"theme:cyber"}}})
	u.next(t0)
	if u.outT(t0.Add(3400*time.Millisecond)) != 0 || u.expire(t0.Add(3600*time.Millisecond)) {
		t.Fatal("too early")
	}
	if !u.expire(t0.Add(3800*time.Millisecond)) || u.showing == nil || u.showing.Title != "B" {
		t.Fatal("first notice fades, the next shows")
	}
	t1 := t0.Add(3800 * time.Millisecond)
	if u.expire(t1.Add(6900 * time.Millisecond)) {
		t.Fatal("a notice with Equip now stays 7 s")
	}
	if !u.expire(t1.Add(7300*time.Millisecond)) || u.showing != nil {
		t.Fatal("then fades")
	}
}

// XP bar animation (handoff 2026-12-12): slides to the new value; a
// level-up fills to the end, then carries the overflow, with a glow;
// reduced motion jumps.
func TestXPBarAnimation(t *testing.T) {
	var b barAnim
	t0 := time.Unix(2000, 0)
	b.observe(5, 0.2, t0)
	if l, f, _, _, act := b.frame(t0); l != 5 || f != 0.2 || act {
		t.Fatal("resting")
	}
	b.observe(5, 0.6, t0)
	if _, f, _, _, act := b.frame(t0.Add(100 * time.Millisecond)); !act || f <= 0.2 || f >= 0.6 {
		t.Fatalf("slides: %v", f)
	}
	if _, f, _, _, _ := b.frame(t0.Add(2 * time.Second)); f != 0.6 {
		t.Fatal("lands")
	}
	t1 := t0.Add(3 * time.Second)
	b.observe(6, 0.25, t1)
	l, f, g, _, _ := b.frame(t1.Add(120 * time.Millisecond))
	if l != 5 || f <= 0.6 || g <= 0 {
		t.Fatalf("level-up fills the old level first: L%d %.2f glow %.2f", l, f, g)
	}
	l, f, _, _, _ = b.frame(t1.Add(450 * time.Millisecond))
	if l != 6 || f > 0.25 {
		t.Fatalf("then the overflow in the new level: L%d %.2f", l, f)
	}
	if l, f, g, _, act := b.frame(t1.Add(2 * time.Second)); l != 6 || f != 0.25 || g != 0 || act {
		t.Fatal("rests at the new value")
	}
	r := barAnim{reduce: true}
	r.observe(5, 0.2, t0)
	r.observe(6, 0.1, t0)
	if _, _, _, _, act := r.frame(t0); act {
		t.Fatal("reduced motion: no animation")
	}
}
