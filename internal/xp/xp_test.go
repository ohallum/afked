package xp

import (
	"fmt"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 12, 10, 0, 0, 0, time.Local)

func ev(k Kind, id, game, content string, at time.Time) Event {
	return Event{ID: id, Kind: k, At: at, Game: game, Content: content}
}

// Rule 3's curve (v0.71 P0.4; founder: faster start, a year to 100).
func TestCurve(t *testing.T) {
	for l, want := range map[int]int{1: 100, 2: 115, 10: 240, 50: 1045, 99: 2440} {
		if got := Need(l); got != want {
			t.Errorf("Need(%d)=%d want %d", l, got, want)
		}
	}
	for l, want := range map[int]int{10: 1450, 20: 4615, 100: 111075} {
		if got := TotalTo(l); got != want {
			t.Errorf("TotalTo(%d)=%d want %d", l, got, want)
		}
	}
}

// Caps (rule 3): per kind, the shared "useful" group, the everyday
// ceiling, uniqueness, duplicate IDs, once per game per day.
func TestCapsAndDedupe(t *testing.T) {
	s := New(t0)
	if r := s.Apply(ev(AppLaunch, "a1", "", "", t0), t0); r.XP != 25 {
		t.Fatalf("check-in %+v", r)
	}
	if r := s.Apply(ev(AppLaunch, "a2", "", "", t0), t0); r.XP != 0 {
		t.Fatal("second check-in the same day paid")
	}
	if r := s.Apply(ev(AppLaunch, "a1", "", "", t0.Add(48*time.Hour)), t0.Add(48*time.Hour)); r.Reason != "duplicate" {
		t.Fatal("duplicate event ID paid")
	}
	// Game launches: once per game per day, max 3.
	paid := 0
	for i, g := range []string{"g1", "g1", "g2", "g3", "g4"} {
		paid += s.Apply(ev(GameLaunch, fmt.Sprint("gl", i), g, "", t0), t0).XP
	}
	if paid != 60 {
		t.Fatalf("game launches paid %d, want 60", paid)
	}
	// Useful actions share 5 a day.
	paid = 0
	for i := 0; i < 4; i++ {
		for _, k := range []Kind{Save, BuildValid, BuildImport} {
			paid += s.Apply(ev(k, fmt.Sprint(k, i), "g1", fmt.Sprint(k, i), t0), t0).XP
		}
	}
	if paid != 50 {
		t.Fatalf("useful actions paid %d, want 50", paid)
	}
	// Reading, links and first tool opens pay nothing.
	for i, k := range []Kind{ContentView, LinkClick, BuildTool, DiscoverGame, FirstLaunch, FavCreator, BriefDone} {
		if r := s.Apply(ev(k, fmt.Sprint("z", i), fmt.Sprint("zg", i), fmt.Sprint("z", i), t0), t0); r.XP != 0 {
			t.Errorf("%s paid %d", k, r.XP)
		}
	}
	// Everything at its limit is exactly the everyday ceiling.
	s2 := New(t0)
	for i := 0; i < 20; i++ {
		for _, k := range []Kind{AppLaunch, GameLaunch, TimeToPlay, Save, BuildValid, Share} {
			s2.Apply(ev(k, fmt.Sprint(k, i), fmt.Sprint("g", i), fmt.Sprint(k, i), t0), t0)
		}
	}
	if s2.DayXP != DailyCap {
		t.Fatalf("everyday XP %d, want the ceiling %d", s2.DayXP, DailyCap)
	}
}

// Clock rollback doesn't reopen today's caps; moving forward does.
func TestClockRollback(t *testing.T) {
	s := New(t0)
	s.Apply(ev(AppLaunch, "x1", "", "", t0), t0)
	back := t0.Add(-48 * time.Hour)
	if r := s.Apply(ev(AppLaunch, "x2", "", "", back), back); r.XP != 0 {
		t.Fatal("turning the clock back reopened the day")
	}
	fwd := t0.Add(24 * time.Hour)
	if r := s.Apply(ev(AppLaunch, "x3", "", "", fwd), fwd); r.XP != 25 {
		t.Fatal("a new day didn't pay")
	}
}

// Level overflow carries across levels; level 100 banks XP; prestige keeps
// everything earned and applies the bank once.
func TestLevelsAndPrestige(t *testing.T) {
	s := New(t0)
	res := Result{}
	s.give(TotalTo(10)+30, "", t0, &res)
	if s.Level != 10 || s.Cycle != 30 {
		t.Fatalf("level %d cycle %d", s.Level, s.Cycle)
	}
	if _, ok := s.Unlocked["frame:operator"]; !ok {
		t.Fatal("level 10 reward not unlocked")
	}
	s.give(TotalTo(100)+5000, "", t0, &res)
	if s.Level != 100 || s.Banked < 5000 {
		t.Fatalf("at 100: level %d banked %d", s.Level, s.Banked)
	}
	life := s.Lifetime
	if !s.CanPrestige() {
		t.Fatal("can't prestige at 100")
	}
	if _, err := s.DoPrestige(t0); err != nil {
		t.Fatal(err)
	}
	if s.Prestige != 1 || s.Level <= 1 && s.Cycle == 0 {
		t.Fatalf("after prestige: P%d L%d cycle %d", s.Prestige, s.Level, s.Cycle)
	}
	if s.Lifetime < life {
		t.Fatal("prestige lost lifetime XP")
	}
	if _, ok := s.Unlocked["frame:operator"]; !ok {
		t.Fatal("prestige took a reward away")
	}
	if _, ok := s.Unlocked["title:prestige-1"]; !ok {
		t.Fatal("prestige reward missing")
	}
	// Prestige IX, then Prestige Master with uncapped levels.
	for s.Prestige < PrestigeMax {
		s.give(TotalTo(100), "", t0, &res)
		if _, err := s.DoPrestige(t0); err != nil {
			t.Fatal(err)
		}
	}
	s.give(TotalTo(100)+12000, "", t0, &res)
	if !s.EnterMaster(t0) || s.MasterLevel < 2 {
		t.Fatalf("Prestige Master: %d", s.MasterLevel)
	}
	if _, err := s.DoPrestige(t0); err == nil {
		t.Fatal("prestige beyond IX")
	}
}

// Mastery: game XP tiers, one award per tier, no extra universal XP.
func TestMastery(t *testing.T) {
	s := New(t0)
	day := t0
	for i := 0; i < 60; i++ {
		day = day.Add(24 * time.Hour)
		s.Apply(ev(GameLaunch, fmt.Sprint("m", i), "wow", "", day), day)
		s.Apply(ev(BriefDone, fmt.Sprint("b", i), "wow", fmt.Sprint("brief", i), day), day)
	}
	if MasteryTier(s.Mastery["wow"]) < 2 {
		t.Fatalf("mastery %d", s.Mastery["wow"])
	}
	if _, ok := s.Unlocked["mastery:wow:2"]; !ok {
		t.Fatal("silver badge missing")
	}
	if err := s.Equip("mastery:wow:2"); err != nil {
		t.Fatal(err)
	}
	if len(s.Badges()) != 1 {
		t.Fatal("badge not equipped")
	}
}

// Achievements unlock once, their XP doesn't recurse, hidden ones exist,
// and there are 100+ with unique IDs.
func TestAchievements(t *testing.T) {
	if n := len(AllAchievements()); n < 100 {
		t.Fatalf("%d achievements, want 100+", n)
	}
	seen := map[string]bool{}
	for _, a := range AllAchievements() {
		if seen[a.ID] || seen[a.Name] {
			t.Fatalf("duplicate %s / %s", a.ID, a.Name)
		}
		seen[a.ID], seen[a.Name] = true, true
		if a.XP < 100 || a.XP > 5000 {
			t.Errorf("%s XP %d outside 100–5,000", a.ID, a.XP)
		}
		if a.Reward != "" {
			if _, ok := RewardByID(a.Reward); !ok {
				t.Errorf("%s reward %s unknown", a.ID, a.Reward)
			}
		}
	}
	s := New(t0)
	r := s.Apply(ev(AppLaunch, "p1", "", "", t0), t0)
	if len(r.Achievements) == 0 || r.Achievements[0] != "ach:press-start" {
		t.Fatalf("Press Start: %+v", r)
	}
	r2 := s.Apply(ev(AppLaunch, "p2", "", "", t0.Add(24*time.Hour)), t0.Add(24*time.Hour))
	for _, a := range r2.Achievements {
		if a == "ach:press-start" {
			t.Fatal("achievement unlocked twice")
		}
	}
	// Touch Grass: once.
	s.Apply(Event{ID: "r1", Kind: Return, Days: 9, Content: "ret1"}, t0)
	if _, ok := s.Unlocked["ach:touch-grass"]; !ok {
		t.Fatal("Touch Grass")
	}
}

// Every reward is reachable and every rank level has its reward.
func TestRewardCatalog(t *testing.T) {
	ids := map[string]bool{}
	for _, r := range AllRewards() {
		if ids[r.ID] {
			t.Fatalf("reward %s twice", r.ID)
		}
		ids[r.ID] = true
	}
	for _, rk := range Ranks {
		if len(RewardsAtLevel(rk.Level, 0)) == 0 && rk.Level != 1 {
			t.Errorf("rank %s at %d has no reward", rk.Name, rk.Level)
		}
	}
	s := New(t0)
	if err := s.Equip("frame:legend"); err == nil {
		t.Fatal("equipped a locked reward")
	}
}

// Simulation (handoff §02): casual, regular and heavy players. Targets:
// early levels in days, level 100 takes well over a year for regular use,
// and no one earns more than the daily cap from repeatable actions.
func TestSimulation(t *testing.T) {
	type profile struct {
		name                          string
		daysPerWeek, games, reads, tp int
	}
	for _, p := range []profile{{"casual", 2, 1, 2, 1}, {"regular", 5, 2, 5, 2}, {"heavy", 7, 3, 10, 3}} {
		s := New(t0)
		day := t0
		lvl10, lvl30, lvl100 := 0, 0, 0
		for d := 1; d <= 365; d++ {
			day = day.Add(24 * time.Hour)
			if d%7 >= p.daysPerWeek {
				continue
			}
			s.Apply(ev(AppLaunch, fmt.Sprint("a", d), "", "", day), day)
			for g := 0; g < p.games; g++ {
				game := fmt.Sprint("game", (d+g)%6)
				s.Apply(ev(GameLaunch, fmt.Sprint("l", d, g), game, "", day), day)
				s.Apply(ev(BriefDone, fmt.Sprint("b", d, g), game, fmt.Sprint("brief", d, g), day), day)
			}
			for r := 0; r < p.reads; r++ {
				s.Apply(ev(ContentView, fmt.Sprint("v", d, r), "game1", fmt.Sprint("s", d, r), day), day)
			}
			for k := 0; k < p.tp; k++ {
				s.Apply(ev(TimeToPlay, fmt.Sprint("t", d, k), "game1", fmt.Sprint("tp", d, k), day), day)
			}
			if s.DayXP > DailyCap {
				t.Fatalf("%s: %d repeatable XP in a day", p.name, s.DayXP)
			}
			if lvl10 == 0 && s.Level >= 10 {
				lvl10 = d
			}
			if lvl30 == 0 && s.Level >= 30 {
				lvl30 = d
			}
			if lvl100 == 0 && s.Level >= MaxLevel {
				lvl100 = d
			}
		}
		t.Logf("%s: level %d after a year (lifetime %d XP); level 10 on day %d, level 30 on day %d", p.name, s.Level, s.Lifetime, lvl10, lvl30)
		if lvl100 > 0 && lvl100 < 365 {
			t.Errorf("%s reached level 100 on day %d, before a year", p.name, lvl100)
		}
		if lvl10 == 0 || lvl10 > 60 {
			t.Errorf("%s: level 10 took %d days", p.name, lvl10)
		}
	}
}

// Sharing XP (Personality Engine V2): +50 on the first successful copy per
// local day; repeats, restarts (same ID) and the same day give nothing;
// the next day pays again.
func TestShareXPDaily(t *testing.T) {
	d1 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s := New(d1)
	ev := func(day time.Time) Event {
		k := "share:" + day.Format("2006-01-02")
		return Event{ID: k, Kind: Share, Content: k}
	}
	if !s.ShareEligible(d1) {
		t.Fatal("eligible before the first copy")
	}
	if r := s.Apply(ev(d1), d1); r.XP != ShareXP {
		t.Fatalf("first copy: %+v", r)
	}
	if s.ShareEligible(d1) {
		t.Fatal("not eligible after today's award")
	}
	if r := s.Apply(ev(d1), d1.Add(time.Minute)); r.XP != 0 {
		t.Fatal("repeat / restart: nothing")
	}
	d2 := d1.Add(24 * time.Hour)
	if !s.ShareEligible(d2) {
		t.Fatal("next local day: eligible again")
	}
	if r := s.Apply(ev(d2), d2); r.XP != ShareXP {
		t.Fatal("next day pays again")
	}
}

// Founder, 2026-12-12: level 100 takes 365 days. A player who maxes every
// everyday action every day, discovers every game on day one, launches
// games for the first time and unlocks achievements, can't beat a year;
// one-time XP over the ceiling is carried, not lost.
func TestYearToLevel100(t *testing.T) {
	if (DailyCap+ExtraCap)*364 >= TotalTo(MaxLevel) || (DailyCap+ExtraCap)*365 < TotalTo(MaxLevel) {
		t.Fatalf("ceilings %d+%d don't make level 100 a 365-day climb (%d XP)", DailyCap, ExtraCap, TotalTo(MaxLevel))
	}
	s := New(t0)
	day := t0
	reached := 0
	for d := 1; d <= 400 && reached == 0; d++ {
		day = day.Add(24 * time.Hour)
		if d == 1 {
			for g := 0; g < 153; g++ { // a burst of one-time awards
				s.Apply(ev(DiscoverGame, fmt.Sprint("dg", g), fmt.Sprint("g", g), "", day), day)
				s.Apply(ev(FirstLaunch, fmt.Sprint("fl", g), fmt.Sprint("g", g), "", day), day)
			}
		}
		s.Apply(ev(AppLaunch, fmt.Sprint("a", d), "", "", day), day)
		for i := 0; i < 40; i++ {
			for _, k := range []Kind{GameLaunch, BriefDone, TimeToPlay, ContentView, LinkClick, Save, FavCreator, BuildValid, Share} {
				s.Apply(ev(k, fmt.Sprint(k, d, i), fmt.Sprint("g", i%5), fmt.Sprint(k, d, i), day), day)
			}
		}
		if s.DayXP > DailyCap || s.DayExtra > ExtraCap {
			t.Fatalf("day %d: %d + %d XP", d, s.DayXP, s.DayExtra)
		}
		if d == 1 && s.Level > 5 {
			t.Fatalf("day one reached level %d", s.Level)
		}
		if s.Level >= MaxLevel {
			reached = d
		}
	}
	t.Logf("level 100 on day %d (carry left %d)", reached, s.Carry)
	if reached < 365 || reached > 380 {
		t.Fatalf("level 100 on day %d, want about a year", reached)
	}
}

// Rule version 2 migration: progress earned faster under version 1 is
// limited to what the new pace allows for the active days; the rest is
// carried, nothing is lost.
func TestMigrateSlowerPace(t *testing.T) {
	s := New(t0)
	s.ActiveDays = 1
	s.give(TotalTo(30), "", t0, &Result{})
	life := s.Lifetime
	s.RuleVersion = 1
	s.norm()
	// v0.71 P0.1: the pace changes, the level never drops. The XP the
	// slower pace queued pays the held level back; none is gained or lost.
	if s.Level < 30 || s.Lifetime+s.Carry != life || s.RuleVersion != RuleVersion {
		t.Fatalf("migrated: level %d, lifetime %d + carry %d (was %d)", s.Level, s.Lifetime, s.Carry, life)
	}
}

// Daily challenges and streaks (founder, 2026-12-12).
func TestDailyChallengesAndStreaks(t *testing.T) {
	d0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s := New(d0)
	cs := s.TodayChallenges(d0)
	if len(cs) != 3 || cs[0].ID == cs[1].ID || cs[1].ID == cs[2].ID || cs[0].ID == cs[2].ID {
		t.Fatalf("three distinct challenges: %+v", cs)
	}
	easy := false
	for _, c := range cs {
		easy = easy || c.ID == "ttp2" || c.ID == "brief1"
	}
	if !easy {
		t.Fatal("one quick challenge every day")
	}
	// The day's set is stable, and another day differs (over a week).
	if s.TodayChallenges(d0.Add(time.Hour))[1].ID != cs[1].ID {
		t.Fatal("stable within the day")
	}
	same := 0
	for i := 1; i <= 7; i++ {
		if s2 := New(d0); s2.TodayChallenges(d0.AddDate(0, 0, i))[1].ID == cs[1].ID {
			same++
		}
	}
	if same == 7 {
		t.Fatal("challenges never rotate")
	}
	// Do every challenge of the day by its own kind.
	n := 0
	do := func(day time.Time) {
		for _, c := range s.TodayChallenges(day) {
			for i := 0; i < c.Need+1; i++ {
				n++
				s.Apply(Event{ID: fmt.Sprint("e", n), Kind: c.Kind, Game: fmt.Sprint("g", i), Content: fmt.Sprint("c", n)}, day)
			}
		}
	}
	do(d0)
	for _, c := range s.TodayChallenges(d0) {
		if !c.Done || c.Have != c.Need {
			t.Fatalf("%s not done: %+v", c.ID, c)
		}
	}
	if !s.Daily.Bonus || s.StreakNow(d0) != 1 {
		t.Fatalf("all-three bonus and day 1 of the streak: %+v %+v", s.Daily, s.Streak)
	}
	if s.DayExtra > ExtraCap {
		t.Fatal("challenge XP passes the daily extra ceiling")
	}
	// Three days in a row: the 3-day milestone, once.
	do(d0.AddDate(0, 0, 1))
	do(d0.AddDate(0, 0, 2))
	if s.StreakNow(d0.AddDate(0, 0, 2)) != 3 {
		t.Fatalf("streak %d", s.Streak.Count)
	}
	if _, ok := s.Unlocked["title:warming-up"]; !ok {
		t.Fatal("3-day streak reward")
	}
	// A missed day breaks it; the next challenge starts over at 1.
	if s.StreakNow(d0.AddDate(0, 0, 4)) != 0 {
		t.Fatal("a missed day shows 0")
	}
	do(d0.AddDate(0, 0, 4))
	if s.Streak.Count != 1 || s.Streak.Best != 3 {
		t.Fatalf("restart: %+v", s.Streak)
	}
	// Rule 3 kept: browsing signals pay nothing by themselves. v0.95.2
	// (founder, 2026-12-26): quests for the core actions (read, a video,
	// minimize instead of exit) may ask for them; only the quest pays, once.
	// A v0.69 day's old challenge ID is replaced by a current one.
	allowed := map[Kind]bool{ContentView: true, VideoWatch: true, Minimize: true, FeedbackOpen: true}
	for _, c := range append(append([]Challenge{}, Challenges...), WeeklyChallenges...) {
		if Rules[c.Kind].XP == 0 && !allowed[c.Kind] {
			t.Errorf("challenge %s asks for %s, which isn't real play", c.ID, c.Kind)
		}
		if c.XP > MaxEventXP {
			t.Errorf("challenge %s pays %d, over MaxEventXP", c.ID, c.XP)
		}
	}
	s3 := New(d0)
	s3.Daily = Daily{Day: d0.Format("2006-01-02"), IDs: []string{"video2", "save", "ttp2"}, Prog: map[string]int{}}
	if r := s3.Apply(Event{ID: "v1", Kind: VideoWatch}, d0); r.XP > 15 {
		t.Fatalf("a video paid %d", r.XP)
	}
	if n := len(s3.TodayChallenges(d0)); n != 3 {
		t.Fatalf("today's quests after an old ID: %d, want 3", n)
	}
	s3.Apply(Event{ID: "s1", Kind: Save, Content: "x"}, d0)
	s3.Apply(Event{ID: "s1", Kind: Save, Content: "x"}, d0)
	if s3.Daily.Prog["save"] != 1 || !s3.dailyDone("save") {
		t.Fatal("save challenge: counted once and done")
	}
}

// "Finish a briefing" is completed by hitting Time to Play (founder,
// 2026-12-12), and never shares a day with "Hit Time to Play twice".
func TestFinishBriefingIsTimeToPlay(t *testing.T) {
	c, _ := ChallengeByID("brief1")
	if c.Kind != TimeToPlay {
		t.Fatal("brief1 counts Time to Play")
	}
	d0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	for i := 0; i < 200; i++ {
		ids := pickDaily(d0.AddDate(0, 0, i).Format("2006-01-02"), "seed")
		n := 0
		for _, id := range ids {
			if id == "ttp2" || id == "brief1" {
				n++
			}
		}
		if n != 1 || len(ids) != 3 {
			t.Fatalf("day %d: %v", i, ids)
		}
	}
	s := New(d0)
	s.Daily = Daily{Day: d0.Format("2006-01-02"), IDs: []string{"brief1", "save", "share"}, Prog: map[string]int{}}
	s.Apply(Event{ID: "t1", Kind: TimeToPlay, Content: "tp1"}, d0)
	if !s.dailyDone("brief1") {
		t.Fatal("Time to Play finishes the briefing challenge")
	}
}
