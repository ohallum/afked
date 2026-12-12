package xp

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
)

// v0.71 P0.4 acceptance (rule 3).

func chicago(t *testing.T) *time.Location {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Skip("no tz data")
	}
	return loc
}

// TestBrowsingTilesZeroXP: 50 Discover / My Games tile clicks pay nothing,
// directly or through achievements (Lv 2 → 15 in 17 minutes, v0.69).
func TestBrowsingTilesZeroXP(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s := New(now)
	s.Apply(Event{ID: "app", Kind: AppLaunch}, now) // the day's check-in
	before := s.Lifetime + s.Carry
	for i := 0; i < 50; i++ {
		g := fmt.Sprint("steam-", i)
		s.ExploreGenres(g, []string{"shooter", "rpg", fmt.Sprint("genre", i%12)})
		for _, k := range []Kind{DiscoverGame, ContentView, LinkClick} {
			s.Apply(Event{ID: fmt.Sprint(k, i), Kind: k, Game: g, Content: fmt.Sprint(k, i), Genre: []string{"shooter"}}, now)
		}
	}
	if got := s.Lifetime + s.Carry; got != before {
		t.Fatalf("browsing tiles earned %d XP", got-before)
	}
	for _, id := range []string{"ach:tourist", "ach:variety-streamer", "ach:arsenal"} {
		if _, ok := s.Unlocked[id]; ok {
			t.Errorf("%s from tile views", id)
		}
	}
}

// TestLaunchGenresUnlockTourist: Tourist is three genres of games really
// played (each launch reaching XP, i.e. 5+ minutes).
func TestLaunchGenresUnlockTourist(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s := New(now)
	for i, g := range []string{"shooter", "rpg", "racing"} {
		s.Apply(Event{ID: fmt.Sprint("l", i), Kind: GameLaunch, Game: fmt.Sprint("g", i), Genre: []string{g}}, now)
	}
	if _, ok := s.Unlocked["ach:tourist"]; !ok {
		t.Fatalf("tourist after 3 genres played: %v", s.Counters)
	}
}

// TestSingleEventCap: no event, achievement or reward pays more than
// MaxEventXP, and no history entry shows more.
func TestSingleEventCap(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s := New(now)
	kinds := make([]Kind, 0, len(Rules))
	for k := range Rules {
		kinds = append(kinds, k)
	}
	for i := 0; i < 5000; i++ {
		now = now.Add(time.Duration(r.Intn(3600)) * time.Second)
		k := kinds[r.Intn(len(kinds))]
		res := s.Apply(Event{ID: fmt.Sprint(i), Kind: k, Game: fmt.Sprint("g", r.Intn(30)), Content: fmt.Sprint(r.Intn(500)), Genre: []string{fmt.Sprint("genre", r.Intn(15))}}, now)
		if res.XP+res.Bonus > MaxEventXP {
			t.Fatalf("event %d (%s) paid %d + %d", i, k, res.XP, res.Bonus)
		}
	}
	for _, g := range s.History {
		if g.XP > MaxEventXP {
			t.Fatalf("history entry %+v", g)
		}
	}
}

// TestDailyCapsResetAtLocalMidnight (America/Chicago): the limits hold all
// day and open again just after local midnight, not at UTC midnight.
func TestDailyCapsResetAtLocalMidnight(t *testing.T) {
	loc := chicago(t)
	day := time.Date(2026, 12, 12, 18, 30, 0, 0, loc) // 00:30 UTC on the 13th
	s := New(day)
	launches := func(at time.Time, tag string) int {
		n := 0
		for i := 0; i < 5; i++ {
			n += s.Apply(Event{ID: fmt.Sprint(tag, i), Kind: GameLaunch, Game: fmt.Sprint("g", i)}, at).XP
		}
		return n
	}
	if got := launches(day, "a"); got != 60 {
		t.Fatalf("first day %d, want 60", got)
	}
	if got := launches(day.Add(5*time.Hour), "b"); got != 0 { // 23:30 local, still the 12th
		t.Fatalf("same local day paid %d", got)
	}
	if got := launches(time.Date(2026, 12, 13, 0, 1, 0, 0, loc), "c"); got != 60 {
		t.Fatalf("after local midnight %d, want 60", got)
	}
}

// TestCurveLv10Days: a normal day (one check-in, two launches, two
// finished briefings, two useful actions, and whatever challenges those
// complete) reaches Lv 10 in 7–14 days.
func TestCurveLv10Days(t *testing.T) {
	d := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s := New(d)
	n := 0
	for day := 1; day <= 30; day++ {
		e := func(k Kind, g string) {
			n++
			s.Apply(Event{ID: fmt.Sprint("e", n), Kind: k, Game: g, Content: fmt.Sprint("c", n)}, d)
		}
		e(AppLaunch, "")
		e(GameLaunch, "g1")
		e(GameLaunch, "g2")
		e(TimeToPlay, "g1")
		e(TimeToPlay, "g2")
		e(Save, "g1")
		e(BuildValid, "g1")
		if s.Level >= 10 {
			t.Logf("Lv 10 on day %d", day)
			if day < 7 || day > 14 {
				t.Fatalf("Lv 10 on day %d, want 7–14", day)
			}
			return
		}
		d = d.AddDate(0, 0, 1)
	}
	t.Fatalf("Lv %d after 30 days", s.Level)
}

// TestHistorySigned: entries carry an HMAC with the install salt; an
// edited entry no longer verifies.
func TestHistorySigned(t *testing.T) {
	defer SetInstallSalt(nil)
	SetInstallSalt([]byte("0123456789abcdef0123456789abcdef"))
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s := New(now)
	s.Apply(Event{ID: "a", Kind: AppLaunch}, now)
	s.Apply(Event{ID: "b", Kind: GameLaunch, Game: "g"}, now.Add(2*time.Minute))
	if len(s.History) == 0 || s.UnsignedHistory() != 0 {
		t.Fatalf("history %+v", s.History)
	}
	s.History[0].XP = 1600
	if s.UnsignedHistory() != 1 {
		t.Fatal("an edited entry still verifies")
	}
}

// TestRuleV3KeepsLevelUp: moving from rule 2 never lowers a level and can
// raise it (the faster start), with its rewards and one notice.
func TestRuleV3KeepsLevelUp(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	defer func(c func() time.Time) { clock = c }(clock)
	clock = func() time.Time { return now }
	for _, tc := range []struct{ level, life int }{{15, 3750}, {5, 585}, {40, 1000}} {
		s := New(now)
		s.RuleVersion, s.Level, s.Lifetime, s.Cycle = 2, tc.level, tc.life, 0
		s.norm()
		if s.Level < tc.level || s.RuleVersion != 3 || s.Cycle < 0 {
			t.Errorf("Lv %d (%d XP) → Lv %d cycle %d rule %d", tc.level, tc.life, s.Level, s.Cycle, s.RuleVersion)
		}
	}
	s := New(now)
	s.RuleVersion, s.Level, s.Lifetime = 2, 15, 3750
	s.norm()
	if s.Level != 17 || s.Lifetime != 3750 || len(s.Pending) != 1 {
		t.Errorf("Lv 15 at 3,750 XP → Lv %d, pending %d (want Lv 17 on the new curve, one notice)", s.Level, len(s.Pending))
	}
}
