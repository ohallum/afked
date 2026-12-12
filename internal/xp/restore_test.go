package xp

import (
	"math/rand"
	"testing"
	"time"
)

// TestRuleChangeNeverLowersLevel (v0.71 P0.1): over random players and the
// v1 → v2 rule change, the level after is never below the level before,
// cycle and carry never go negative, and unlocks are kept.
func TestRuleChangeNeverLowersLevel(t *testing.T) {
	r := rand.New(rand.NewSource(71))
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.Local)
	defer func(c func() time.Time) { clock = c }(clock)
	clock = func() time.Time { return now }
	for i := 0; i < 2000; i++ {
		s := New(now)
		s.RuleVersion = 1
		s.Level = 1 + r.Intn(MaxLevel)
		s.Lifetime = TotalTo(s.Level) + r.Intn(Need(s.Level))
		s.Cycle = s.Lifetime - TotalTo(s.Level)
		s.Carry = r.Intn(20000)
		s.ActiveDays = r.Intn(60)
		s.Unlocked["ach:level-5"] = 1
		before := s.Level
		s.norm() // runs the rule migration
		if s.Level < before {
			t.Fatalf("case %d: level %d → %d", i, before, s.Level)
		}
		if s.Cycle < 0 || s.Carry < 0 || s.Lifetime < 0 {
			t.Fatalf("case %d: negative %+v", i, s)
		}
		if _, ok := s.Unlocked["ach:level-5"]; !ok {
			t.Fatalf("case %d: unlock lost", i)
		}
		// Any later hold to a random proven level never lowers either.
		lv := s.Level
		s.HoldLevel(r.Intn(MaxLevel+5), now)
		if s.Level < lv {
			t.Fatalf("case %d: HoldLevel lowered %d → %d", i, lv, s.Level)
		}
	}
}

func TestRebuildStreakFromActiveDays(t *testing.T) {
	now := time.Date(2026, 12, 12, 20, 0, 0, 0, time.Local)
	s := New(now)
	s.Streak = Streak{Count: 1, Best: 1, Last: "2026-12-12"}
	s.RebuildStreak([]string{"2026-12-01", "2026-12-02", "2026-12-09", "2026-12-10", "2026-12-11", "2026-12-12"}, now)
	if s.Streak.Count != 4 || s.Streak.Best != 4 {
		t.Errorf("%+v, want 4/4", s.Streak)
	}
	if _, ok := s.Unlocked["title:warming-up"]; !ok {
		t.Error("3-day streak reward not unlocked")
	}
	// Yesterday still counts; a gap resets the current run but not best.
	s2 := New(now)
	s2.RebuildStreak([]string{"2026-12-05", "2026-12-06", "2026-12-07", "2026-12-08", "2026-12-10", "2026-12-11"}, now)
	if s2.Streak.Count != 2 || s2.Streak.Best != 4 || s2.Streak.Last != "2026-12-11" {
		t.Errorf("%+v", s2.Streak)
	}
}

// TestBriefingDayKeepsStreak: a briefing day counts like a challenge day.
func TestBriefingDayKeepsStreak(t *testing.T) {
	d1 := time.Date(2026, 12, 12, 10, 0, 0, 0, time.Local)
	s := New(d1)
	s.MarkActiveDay(d1)
	s.MarkActiveDay(d1.Add(2 * time.Hour)) // same day: once
	s.MarkActiveDay(d1.AddDate(0, 0, 1))
	if s.Streak.Count != 2 {
		t.Errorf("streak %+v, want 2", s.Streak)
	}
}
