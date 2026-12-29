package xp

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// v0.95.2 (founder, 2026-12-26): quests for the core actions. Each pays
// once within its limit, the feedback quest counts the email being opened
// (never "sent"), and the pace to level 100 doesn't change.
func TestCoreActionQuests(t *testing.T) {
	d0 := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	for _, c := range append(append([]Challenge{}, Challenges...), WeeklyChallenges...) {
		if strings.Contains(strings.ToLower(c.Title), "sent") || strings.Contains(strings.ToLower(c.Title), "send") {
			t.Errorf("quest %q claims an email is sent: AFKed can't know that", c.Title)
		}
	}
	for _, id := range []string{"visit1", "read1", "video1", "minimize1"} {
		c, ok := ChallengeByID(id)
		if !ok {
			t.Fatalf("quest %s missing", id)
		}
		s := New(d0)
		s.Daily = Daily{Day: d0.Format("2006-01-02"), IDs: []string{"brief1", id, "save"}, Prog: map[string]int{}}
		e := func(n int) Event {
			return Event{ID: fmt.Sprintf("%s-%d", id, n), Kind: c.Kind, Game: fmt.Sprintf("g%d", n), Content: fmt.Sprintf("c%d", n), Name: "Game"}
		}
		s.Apply(e(1), d0)
		if !s.dailyDone(id) {
			t.Fatalf("%s: one %s didn't complete it", id, c.Kind)
		}
		before := s.Lifetime
		s.Apply(e(2), d0)
		s.Apply(e(1), d0) // a duplicate
		if got := s.Lifetime - before; got > Rules[c.Kind].XP {
			t.Errorf("%s paid again: +%d after it was done", id, got)
		}
	}
	// The weekly feedback quest: opening the email completes it, once.
	s := New(d0)
	for i := 0; i < 8 && s.Weekly.ID != "feedback1w"; i++ {
		s.Weekly = Weekly{}
		s.ensureWeekly(d0.AddDate(0, 0, 7*i))
		d0 = d0.AddDate(0, 0, 7*i)
	}
	if s.Weekly.ID != "feedback1w" {
		t.Fatal("setup: the feedback quest is never this week's quest")
	}
	life := s.Lifetime
	s.Apply(Event{ID: "fb1", Kind: FeedbackOpen}, d0)
	if !s.Weekly.Done || s.Lifetime-life <= 0 {
		t.Fatalf("opening the feedback email didn't complete the weekly quest: %+v (+%d XP)", s.Weekly, s.Lifetime-life)
	}
	life = s.Lifetime
	s.Apply(Event{ID: "fb2", Kind: FeedbackOpen}, d0)
	if s.Lifetime != life {
		t.Error("the feedback quest paid twice in a week")
	}
}

// The pace: doing every quest and the everyday actions every day for a
// year never passes the daily ceilings, and stays at or under level 100.
func TestQuestPaceUnchanged(t *testing.T) {
	d := time.Date(2027, 1, 1, 18, 0, 0, 0, time.UTC)
	s := New(d)
	kinds := []Kind{AppLaunch, GameLaunch, GameLaunch, TimeToPlay, TimeToPlay, ContentView, VideoWatch, Minimize, Save, Share, FeedbackOpen}
	for day := 0; day < 365; day++ {
		now := d.AddDate(0, 0, day)
		start := s.Lifetime
		for i, k := range kinds {
			s.Apply(Event{ID: fmt.Sprintf("%d-%d", day, i), Kind: k, Game: fmt.Sprintf("g%d", i%3), Content: fmt.Sprintf("%d-%d", day, i), Name: "Game"}, now)
		}
		if got := s.Lifetime - start; got > DailyCap+ExtraCap {
			t.Fatalf("day %d paid %d, over %d", day, got, DailyCap+ExtraCap)
		}
	}
	if s.Level > MaxLevel || s.Prestige > 0 {
		t.Errorf("a year of every quest reached level %d (prestige %d)", s.Level, s.Prestige)
	}
	t.Logf("a year of every quest: level %d, %d XP", s.Level, s.Lifetime)
}
