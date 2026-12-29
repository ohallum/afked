package xp

import (
	"strings"
	"testing"
	"time"
)

// v0.95.1 (roadmap step 3; founder 2026-12-28): The Tavern and Side Quests
// are archived, and Build Lab with them. Their challenges, quests,
// achievements and rewards leave the Journey, they never unlock again, and
// no player loses a level, an earned achievement or an equipped title.
func TestArchivedFeaturesLeaveLevelingUntouched(t *testing.T) {
	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	s := New(now)
	// A player from before v0.95.1: Level 12, a Tavern title equipped,
	// a Build Lab achievement and a Side Quests one earned.
	s.Lifetime, s.Level, s.Cycle = 9000, 12, 120
	s.Unlocked["title:loremaster"] = now.Add(-48 * time.Hour).Unix()
	s.Unlocked["ach:arcade-loremaster"] = now.Add(-48 * time.Hour).Unix()
	s.Unlocked["ach:arcade-first-wipe"] = now.Add(-72 * time.Hour).Unix()
	s.Unlocked["ach:built-different"] = now.Add(-72 * time.Hour).Unix()
	s.Equipped["title"] = "title:loremaster"
	life, level := s.Lifetime, s.Level

	vis := map[string]bool{}
	for _, a := range VisibleAchievements(s) {
		vis[a.ID] = true
		if a.Archived {
			if _, got := s.Unlocked[a.ID]; !got {
				t.Errorf("Journey lists %s (archived, not earned)", a.ID)
			}
		}
	}
	for _, id := range []string{"ach:arcade-loremaster", "ach:arcade-first-wipe", "ach:built-different"} {
		if !vis[id] {
			t.Errorf("earned %s left the Journey", id)
		}
	}
	for _, id := range []string{"ach:arcade-raid-god", "ach:arcade-innkeepers-favorite", "ach:master-of-the-lab"} {
		if vis[id] {
			t.Errorf("Journey lists unearned archived %s", id)
		}
	}
	rew := map[string]bool{}
	for _, r := range VisibleRewards(s) {
		rew[r.ID] = true
	}
	if !rew["title:loremaster"] || rew["title:champion-of-azeroth"] || rew["frame:legendary-loot"] {
		t.Errorf("Locker: owned Tavern title must stay, unowned archived rewards must go (loremaster %v, champion %v, legendary-loot %v)", rew["title:loremaster"], rew["title:champion-of-azeroth"], rew["frame:legendary-loot"])
	}
	if s.EquippedIn("title") != "title:loremaster" {
		t.Error("the equipped Tavern title was taken off")
	}
	if _, ok := RewardByID("title:loremaster"); !ok {
		t.Error("an owned archived title can no longer be drawn")
	}

	// No challenge asks for an archived feature, today's pick included.
	for _, c := range Challenges {
		if strings.Contains(c.Title, "Build Lab") || strings.Contains(c.Title, "build") || c.Kind == BuildValid || c.Kind == BuildImport {
			t.Errorf("daily challenge %q needs Build Lab", c.Title)
		}
	}
	s.Daily = Daily{Day: now.Format("2006-01-02"), IDs: []string{"ttp2", "build1", "import1"}, Prog: map[string]int{"ttp2": 1}}
	today := s.TodayChallenges(now)
	if len(today) != 3 {
		t.Fatalf("today's challenges = %d, want 3 after Build Lab's left", len(today))
	}
	if today[0].ID != "ttp2" || today[0].Have != 1 {
		t.Errorf("kept challenge lost its progress: %+v", today[0])
	}
	for _, c := range today {
		if c.ID == "build1" || c.ID == "import1" {
			t.Errorf("today still asks for %s", c.ID)
		}
	}

	// Archived counters can't unlock anything, and normal play still levels.
	s.Counters["arcade_runs"] = 500
	s.Counters["builds_valid"] = 100
	r := s.Apply(Event{ID: "ttp-1", Kind: TimeToPlay, Game: "steam-730"}, now)
	if r.XP <= 0 {
		t.Fatalf("Time to Play paid %d XP", r.XP)
	}
	for _, id := range r.Achievements {
		for _, a := range AllAchievements() {
			if a.ID == id && a.Archived {
				t.Errorf("archived %s unlocked", id)
			}
		}
	}
	if s.Lifetime <= life || s.Level < level {
		t.Errorf("leveling changed: lifetime %d→%d, level %d→%d", life, s.Lifetime, level, s.Level)
	}
}
