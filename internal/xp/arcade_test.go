package xp

import (
	"testing"
	"time"
)

// TestArcadeXP (Arcade handoff §10): the proposed values, the 300 a day
// cap on repeatable play, the Sweat once a day, the 7-day bonus carried
// past MaxEventXP, no XP for starting and quitting, no double pay, and
// the Arcade achievements and cosmetics.
func TestArcadeXP(t *testing.T) {
	now := time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC)
	s := New(now)
	r := s.ApplyArcade(ArcadeAward{ID: "r1", Game: "Skill Issue", Seconds: 30, FirstToday: true, Day: "2026-12-13",
		Counters: map[string]int{"arcade_aim_tier": 4}, Adds: map[string]int{"arcade_runs_aim": 1}}, now)
	if r.XP != Arcade.Run+Arcade.FirstOfDay {
		t.Fatalf("first run paid %d", r.XP)
	}
	// Side Quests are archived (v0.95.1): their achievements never unlock.
	if _, ok := s.Unlocked["ach:arcade-built-different"]; ok {
		t.Fatal("an archived Side Quests achievement unlocked")
	}
	if r := s.ApplyArcade(ArcadeAward{ID: "r1", Seconds: 30}, now); r.Reason != "duplicate" {
		t.Fatal("a run pays once")
	}
	if r := s.ApplyArcade(ArcadeAward{ID: "quit", Seconds: 3}, now); r.XP != 0 {
		t.Fatal("starting and quitting paid XP")
	}
	paid := 0
	for i := 0; i < 100; i++ {
		paid += s.ApplyArcade(ArcadeAward{ID: "x" + string(rune('A'+i)), Seconds: 30, NewBest: true}, now).XP
	}
	if s.DayCount["arcade"] != Arcade.Cap {
		t.Fatalf("Arcade paid %d today, cap %d", s.DayCount["arcade"], Arcade.Cap)
	}
	r = s.ApplyArcade(ArcadeAward{ID: "sw", Seconds: 30, SweatDone: true, Streak7: true, Day: "2026-12-13"}, now)
	if r.XP != Arcade.Sweat+MaxEventXP || r.Carried != Arcade.Streak7-MaxEventXP {
		t.Fatalf("Sweat and streak: %+v", r)
	}
	if r := s.ApplyArcade(ArcadeAward{ID: "sw2", Seconds: 30, SweatDone: true, Day: "2026-12-13"}, now); r.XP != 0 {
		t.Fatal("the Sweat paid twice in a day")
	}
	for _, g := range s.History {
		if g.XP > MaxEventXP {
			t.Fatalf("history entry %d over MaxEventXP", g.XP)
		}
	}
	// The next day the cap resets.
	next := now.Add(24 * time.Hour)
	if r := s.ApplyArcade(ArcadeAward{ID: "n1", Seconds: 30}, next); r.XP != Arcade.Run {
		t.Fatalf("next day paid %d", r.XP)
	}
	if len(ArcadeAchievements()) < 25 {
		t.Fatal("Arcade achievements missing")
	}
}

// TestTavernXP: each daily pays once a day (the Sweat and the Tavern
// Quest separately); right answers pay a little, under the cap; the
// Tavern's titles unlock from trivia counters.
func TestTavernXP(t *testing.T) {
	now := time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC)
	s := New(now)
	r := s.ApplyArcade(ArcadeAward{ID: "t1", Seconds: 60, Correct: 30, Quests: []string{"", "tavern"}, Day: "2026-12-13",
		Adds: map[string]int{"arcade_trivia_correct": 30, "arcade_trivia_runs": 1}}, now)
	if r.XP != Arcade.Run+20+2*Arcade.Sweat {
		t.Fatalf("paid %d", r.XP)
	}
	if r := s.ApplyArcade(ArcadeAward{ID: "t2", Seconds: 60, Quests: []string{"tavern"}, Day: "2026-12-13"}, now); r.XP != Arcade.Run {
		t.Fatalf("the Tavern Quest paid twice: %d", r.XP)
	}
	if _, ok := s.Unlocked["title:barrens-survivor"]; ok {
		t.Fatal("an archived Tavern title unlocked")
	}
}
