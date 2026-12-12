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

// Level-up notices fade on their own (founder, 2026-12-12): 5 s, 7 s with
// "Equip now", then a 300 ms fade, then the next one.
func TestXPNoticeFades(t *testing.T) {
	var u xpUI
	t0 := time.Unix(1000, 0)
	u.push([]xp.Celebration{{Kind: "achievement", Title: "A"}, {Kind: "milestone", Title: "B", Reward: []string{"theme:cyber"}}})
	u.next(t0)
	if u.outT(t0.Add(4900*time.Millisecond)) != 0 || u.expire(t0.Add(5100*time.Millisecond)) {
		t.Fatal("too early")
	}
	if !u.expire(t0.Add(5300*time.Millisecond)) || u.showing == nil || u.showing.Title != "B" {
		t.Fatal("first notice fades, the next shows")
	}
	t1 := t0.Add(5300 * time.Millisecond)
	if u.expire(t1.Add(6900 * time.Millisecond)) {
		t.Fatal("a notice with Equip now stays 7 s")
	}
	if !u.expire(t1.Add(7300*time.Millisecond)) || u.showing != nil {
		t.Fatal("then fades")
	}
}
