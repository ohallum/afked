package xp

import (
	"fmt"
	"hash/fnv"
	"sort"
	"time"
)

// Daily challenges and day streaks (founder, 2026-12-12: "the awards
// system needs to drive engagement like hit Time to Play, or click this
// many YouTube videos, or minimize with overlay up daily… concurrent days
// in a row"). Three challenges a local day from Challenges; each pays XP,
// all three pay a bonus. A streak day is a day with at least one challenge
// done (AFKed starts with Windows, so just opening it never counts).
// Streak milestones unlock XP and cosmetics. All challenge and streak XP
// passes the daily extra ceiling (ExtraCap; the rest carries), so level 100
// still takes a year.

// Challenge is one daily challenge.
type Challenge struct {
	ID    string
	Title string
	Kind  Kind
	Need  int
	XP    int
}

// Challenges: the pool (three a day are picked).
var Challenges = []Challenge{
	{"ttp2", "Hit Time to Play twice", TimeToPlay, 2, 40},
	{"video2", "Watch 2 videos about your games", VideoWatch, 2, 40},
	{"minimize", "Minimize AFKed, then reopen it", Restore, 1, 30},
	{"read3", "Read 3 stories", ContentView, 3, 40},
	// Founder, 2026-12-12: a briefing is finished by hitting Time to Play.
	{"brief1", "Finish a briefing with Time to Play", TimeToPlay, 1, 30},
	{"launch2", "Launch 2 different games", GameLaunch, 2, 40},
	{"links2", "Open 2 sources or creator links", LinkClick, 2, 30},
	{"buildlab", "Open Build Lab", BuildLabUse, 1, 30},
	{"share", "Share AFKed with a friend", Share, 1, 50},
	{"search", "Search for a game or story", SearchUsed, 1, 25},
	{"save", "Save something for later", Save, 1, 30},
	{"meta", "Check a game's Meta tab", MetaView, 1, 25},
}

// AllDailyBonus: XP for finishing all three.
const AllDailyBonus = 50

// StreakRewards: XP and a cosmetic at streak milestones (days).
var StreakRewards = []struct {
	Days   int
	XP     int
	Reward string
}{
	{3, 50, "title:warming-up"},
	{7, 100, "bar:streak"},
	{14, 150, "frame:streak"},
	{30, 250, "title:daily-driver"},
	{60, 300, "effect:streak"},
	{100, 400, "card:streak"},
	{365, 500, "title:365-club"},
}

// Daily is today's challenge state.
type Daily struct {
	Day   string         `json:"day"`
	IDs   []string       `json:"ids"`
	Prog  map[string]int `json:"prog,omitempty"`
	Done  []string       `json:"done,omitempty"`
	Bonus bool           `json:"bonus,omitempty"`
}

// Streak: consecutive days with a challenge done.
type Streak struct {
	Count int    `json:"count"`
	Best  int    `json:"best"`
	Last  string `json:"last"` // local date of the last streak day
}

// ChallengeByID.
func ChallengeByID(id string) (Challenge, bool) {
	for _, c := range Challenges {
		if c.ID == id {
			return c, true
		}
	}
	return Challenge{}, false
}

// pickDaily: three distinct challenges for a day, varied per player
// (seeded by the day and when they started); one of them always a quick
// briefing-or-Time-to-Play.
func pickDaily(day, seed string) []string {
	h := fnv.New64a()
	h.Write([]byte(day + "|" + seed))
	x := h.Sum64()
	ids := make([]string, len(Challenges))
	for i, c := range Challenges {
		ids[i] = c.ID
	}
	sort.Strings(ids)
	// Fisher-Yates with the day's seed.
	for i := len(ids) - 1; i > 0; i-- {
		x = x*6364136223846793005 + 1442695040888963407
		j := int((x >> 33) % uint64(i+1))
		ids[i], ids[j] = ids[j], ids[i]
	}
	out := []string{}
	easy := map[string]bool{"ttp2": true, "brief1": true}
	for _, id := range ids {
		if easy[id] {
			out = append(out, id)
			break
		}
	}
	for _, id := range ids {
		if len(out) == 3 {
			break
		}
		if !easy[id] { // one quick challenge a day; both count Time to Play
			out = append(out, id)
		}
	}
	return out
}

// ensureDaily rolls today's challenges.
func (s *State) ensureDaily(now time.Time) {
	day := now.Format("2006-01-02")
	if s.Daily.Day == day {
		return
	}
	s.Daily = Daily{Day: day, IDs: pickDaily(day, s.Started), Prog: map[string]int{}}
}

// TodayChallenges: today's three with progress (for the UI).
func (s *State) TodayChallenges(now time.Time) []ChallengeProgress {
	s.norm()
	s.ensureDaily(now)
	var out []ChallengeProgress
	for _, id := range s.Daily.IDs {
		c, ok := ChallengeByID(id)
		if !ok {
			continue
		}
		p := ChallengeProgress{Challenge: c, Have: min(s.Daily.Prog[id], c.Need)}
		for _, d := range s.Daily.Done {
			p.Done = p.Done || d == id
		}
		out = append(out, p)
	}
	return out
}

// ChallengeProgress is a challenge and how far along it is today.
type ChallengeProgress struct {
	Challenge
	Have int
	Done bool
}

// StreakNow: the streak as it stands (0 when a day was missed).
func (s State) StreakNow(now time.Time) int {
	if s.Streak.Last == "" {
		return 0
	}
	today := now.Format("2006-01-02")
	yest := now.AddDate(0, 0, -1).Format("2006-01-02")
	if s.Streak.Last == today || s.Streak.Last == yest {
		return s.Streak.Count
	}
	return 0
}

// NextStreakReward: the next milestone after n days.
func NextStreakReward(n int) (days, xp int, reward string) {
	for _, r := range StreakRewards {
		if r.Days > n {
			return r.Days, r.XP, r.Reward
		}
	}
	return 0, 0, ""
}

// progressDaily counts an event toward today's challenges (called for
// events that count: not duplicates, not repeats of the same content).
func (s *State) progressDaily(e Event, now time.Time, res *Result) {
	s.ensureDaily(now)
	if s.Daily.Prog == nil {
		s.Daily.Prog = map[string]int{}
	}
	for _, id := range s.Daily.IDs {
		c, ok := ChallengeByID(id)
		if !ok || c.Kind != e.Kind || s.dailyDone(id) {
			continue
		}
		s.Daily.Prog[id]++
		if s.Daily.Prog[id] < c.Need {
			continue
		}
		s.Daily.Done = append(s.Daily.Done, id)
		s.Counters["challenges"]++
		paid := s.grant(c.XP, "", false, now, res)
		s.remember(Gain{Kind: "challenge", XP: paid, At: now.Unix(), Note: c.Title})
		s.Pending = append(s.Pending, Celebration{Kind: "challenge", Title: c.Title, Detail: fmt.Sprintf("+%d XP", c.XP), At: now.Unix()})
		s.streakDay(now, res)
		if len(s.Daily.Done) == len(s.Daily.IDs) && !s.Daily.Bonus {
			s.Daily.Bonus = true
			s.Counters["daily_sweeps"]++
			paid := s.grant(AllDailyBonus, "", false, now, res)
			s.remember(Gain{Kind: "challenge", XP: paid, At: now.Unix(), Note: "All daily challenges"})
			s.Pending = append(s.Pending, Celebration{Kind: "challenge", Title: "All daily challenges done", Detail: fmt.Sprintf("+%d XP bonus", AllDailyBonus), At: now.Unix()})
		}
	}
}

func (s *State) dailyDone(id string) bool {
	for _, d := range s.Daily.Done {
		if d == id {
			return true
		}
	}
	return false
}

// streakDay: today counts toward the streak (once a day).
func (s *State) streakDay(now time.Time, res *Result) {
	today := now.Format("2006-01-02")
	if s.Streak.Last == today {
		return
	}
	if s.Streak.Last == now.AddDate(0, 0, -1).Format("2006-01-02") {
		s.Streak.Count++
	} else {
		s.Streak.Count = 1
	}
	s.Streak.Last = today
	if s.Streak.Count > s.Streak.Best {
		s.Streak.Best = s.Streak.Count
	}
	for _, r := range StreakRewards {
		if r.Days != s.Streak.Count {
			continue
		}
		key := fmt.Sprintf("streak:%d", r.Days)
		if _, got := s.Seen[key]; got {
			continue // each milestone pays once, ever
		}
		s.Seen[key] = now.Unix()
		paid := s.grant(r.XP, "", false, now, res)
		s.remember(Gain{Kind: "streak", XP: paid, At: now.Unix(), Note: fmt.Sprintf("%d-day streak", r.Days)})
		c := Celebration{Kind: "streak", Title: fmt.Sprintf("%d-day streak", r.Days), Detail: fmt.Sprintf("+%d XP", r.XP), At: now.Unix()}
		if r.Reward != "" {
			s.Unlocked[r.Reward] = now.Unix()
			res.Unlocked = append(res.Unlocked, r.Reward)
			c.Reward = []string{r.Reward}
		}
		s.Pending = append(s.Pending, c)
	}
}
