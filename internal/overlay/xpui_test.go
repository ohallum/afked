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
