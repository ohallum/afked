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
	// Rule 3 (v0.71 P0.4): real actions only; video, minimize, search,
	// Meta-tab and link challenges (v0.69) pay nothing any more and left.
	{"ttp2", "Hit Time to Play twice", TimeToPlay, 2, 40},
	// Founder, 2026-12-12: a briefing is finished by hitting Time to Play.
	{"brief1", "Finish a briefing (Time to Play)", TimeToPlay, 1, 30},
	{"launch2", "Play 2 different games (5+ minutes each)", GameLaunch, 2, 40},
	{"save", "Save something for later", Save, 1, 30},
	// v0.95.2 quests for the core actions (founder, 2026-12-26): visit a
	// game, read the news, open a video, minimize instead of exit. They
	// pay through the quest only; the actions stay XP signals.
	{"visit1", "Play a game for 5+ minutes", GameLaunch, 1, 30},
	{"read1", "Read a story in AFKed", ContentView, 1, 20},
	{"video1", "Open a video on Watch", VideoWatch, 1, 15},
	{"minimize1", "Minimize AFKed instead of closing it", Minimize, 1, 15},
	// Build Lab's two ("build1", "import1") left with it (v0.95.1, archived).
	{"share", "Share AFKed with a friend", Share, 1, 50},
}

// WeeklyChallenges (rule 3): one a week, 100 XP (founder handoff v0.71
// P0.4). Real play only.
var WeeklyChallenges = []Challenge{
	{"brief5w", "Finish 5 briefings this week (Time to Play)", TimeToPlay, 5, 100},
	{"games3w", "Play 3 different games this week", GameLaunch, 3, 100},
	{"days4w", "Check in on 4 different days this week", AppLaunch, 4, 100},
	// v0.95.2: opening the feedback email counts ("opened", never "sent").
	{"feedback1w", "Open the feedback email (Help make AFKed better)", FeedbackOpen, 1, 50},
}

// Weekly is this ISO week's challenge.
type Weekly struct {
	Week string `json:"week,omitempty"`
	ID   string `json:"id,omitempty"`
	Prog int    `json:"prog,omitempty"`
	Done bool   `json:"done,omitempty"`
}

// WeeklyNow: this week's challenge and progress.
func (s *State) WeeklyNow(now time.Time) (Challenge, Weekly) {
	s.ensureWeekly(now)
	for _, c := range WeeklyChallenges {
		if c.ID == s.Weekly.ID {
			return c, s.Weekly
		}
	}
	return Challenge{}, s.Weekly
}

func (s *State) ensureWeekly(now time.Time) {
	y, w := now.ISOWeek()
	week := fmt.Sprintf("%d-W%02d", y, w)
	if s.Weekly.Week == week {
		return
	}
	h := 0
	for _, r := range week {
		h = h*31 + int(r)
	}
	s.Weekly = Weekly{Week: week, ID: WeeklyChallenges[(h%len(WeeklyChallenges)+len(WeeklyChallenges))%len(WeeklyChallenges)].ID}
}

// progressWeekly: a real-play event moves the week's challenge; finishing
// it pays its own reward (not part of the event's own cap).
func (s *State) progressWeekly(e Event, now time.Time, res *Result) {
	c, w := s.WeeklyNow(now)
	if w.Done || c.Kind != e.Kind {
		return
	}
	if e.Kind == GameLaunch { // different games
		k := "wg:" + w.Week + ":" + e.Game
		if _, seen := s.Seen[k]; seen || e.Game == "" {
			return
		}
		s.Seen[k] = now.Unix()
	}
	s.Weekly.Prog++
	if s.Weekly.Prog < c.Need {
		return
	}
	s.Weekly.Done = true
	saved := s.eventLeft
	s.eventLeft = nil
	paid := s.grant(c.XP, "", false, now, res)
	s.eventLeft = saved
	s.remember(Gain{Kind: "weekly", XP: paid, At: now.Unix(), Note: c.Title})
	s.Pending = append(s.Pending, Celebration{Kind: "challenge", Title: "Weekly challenge complete", Detail: c.Title, At: now.Unix()})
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
		// Today's pick was made before a challenge left the pool (v0.95.1:
		// Build Lab's): swap it for one still in it, so three stay
		// doable. Progress on the others is kept.
		keep := map[string]bool{}
		for _, id := range s.Daily.IDs {
			if _, ok := ChallengeByID(id); ok {
				keep[id] = true
			}
		}
		if len(keep) < len(s.Daily.IDs) {
			var ids []string
			for _, id := range s.Daily.IDs {
				if keep[id] {
					ids = append(ids, id)
				}
			}
			for _, id := range pickDaily(day, s.Started+"|refill") {
				if len(ids) >= 3 {
					break
				}
				if !keep[id] {
					keep[id] = true
					ids = append(ids, id)
				}
			}
			for _, c := range Challenges { // the pool's order, if still short
				if len(ids) >= 3 {
					break
				}
				if !keep[c.ID] {
					keep[c.ID] = true
					ids = append(ids, c.ID)
				}
			}
			s.Daily.IDs = ids
		}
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
	// Challenge and streak rewards are their own rewards (each ≤
	// MaxEventXP), not part of the triggering event's cap.
	saved := s.eventLeft
	s.eventLeft = nil
	defer func() { s.eventLeft = saved }()
	s.progressWeekly(e, now, res)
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
