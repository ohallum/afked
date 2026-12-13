package arcade

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// Records: personal bests, statistics and the Daily Sweat, kept on this PC
// (handoff §8: "store personal records locally"). Stored as arcade.json by
// the app; nothing here is sent anywhere.
type Records struct {
	Version int                    `json:"version"`
	Games   map[GameID]*GameRecord `json:"games"`
	Sweat   SweatState             `json:"sweat"`
	Played  map[string][]GameID    `json:"played,omitempty"` // UTC day -> games finished that day (last 8 days)
	Named   map[GameID][]string    `json:"named,omitempty"`  // trivia: question IDs answered right, ever
	Recent  []Unlock               `json:"recent,omitempty"` // newest first
	Mute    bool                   `json:"mute,omitempty"`
	Mouse   bool                   `json:"mouse,omitempty"` // Don't Stand in the Fire: steer with the mouse
}

// Unlock is an achievement the landing page lists.
type Unlock struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	At   int64  `json:"at"`
}

// GameRecord is one game's personal record.
type GameRecord struct {
	Best      int            `json:"best"`
	BestAt    string         `json:"bestAt,omitempty"` // UTC day
	Rules     int            `json:"rules"`            // RulesVersion of Best
	Runs      int            `json:"runs"`
	DailyBest map[string]int `json:"dailyBest,omitempty"` // UTC day -> best daily score (last 8 days)
	// Lifetime statistics.
	Seconds    float64 `json:"seconds"`
	Hits       int     `json:"hits,omitempty"`
	Clicks     int     `json:"clicks,omitempty"`
	BestStreak int     `json:"bestStreak,omitempty"`
	BestReact  int     `json:"bestReact,omitempty"` // ms
	BestAcc    float64 `json:"bestAcc,omitempty"`
	BestTier   int     `json:"bestTier,omitempty"`
	Correct    int     `json:"correct,omitempty"`
	// Trivia: consecutive UTC days with the daily run finished.
	DailyRun  int    `json:"dailyRun,omitempty"`
	DailyLast string `json:"dailyLast,omitempty"`
}

// SweatState: The Daily Sweat's progress.
type SweatState struct {
	DoneDay string `json:"doneDay,omitempty"` // UTC day last completed
	Streak  int    `json:"streak"`
	Best    int    `json:"best"`
}

// Copy: a deep copy (the overlay and the app each hold one).
func (r *Records) Copy() *Records {
	b, _ := json.Marshal(r)
	c := NewRecords()
	_ = json.Unmarshal(b, c)
	c.norm()
	return c
}

// NewRecords: empty records.
func NewRecords() *Records { r := &Records{}; r.norm(); return r }

func (r *Records) norm() {
	if r.Version == 0 {
		r.Version = 1
	}
	if r.Games == nil {
		r.Games = map[GameID]*GameRecord{}
	}
	for _, g := range Games {
		if r.Games[g.ID] == nil {
			r.Games[g.ID] = &GameRecord{}
		}
	}
	if r.Played == nil {
		r.Played = map[string][]GameID{}
	}
	if r.Named == nil {
		r.Named = map[GameID][]string{}
	}
}

// Rec: a game's record.
func (r *Records) Rec(g GameID) *GameRecord { r.norm(); return r.Games[g] }

// Outcome is what a finished run changed (results screen, XP).
type Outcome struct {
	NewBest     bool
	PrevBest    int
	FirstToday  bool // first finished run of this game today (UTC)
	AllFour     bool // this run completed four different games today
	SweatDone   bool // it completed The Daily Sweat
	SweatStreak int
	Streak7     bool           // the Sweat streak reached a multiple of 7
	Counters    map[string]int // achievement counters (raised to at least)
	Adds        map[string]int // achievement counters (added)
}

// Record files a finished run (only completed runs count).
func (r *Records) Record(res Result, now time.Time) Outcome {
	r.norm()
	out := Outcome{Counters: map[string]int{}, Adds: map[string]int{}}
	if !res.Completed {
		return out
	}
	day := Day(now)
	res.Day = day
	g := r.Games[res.Game]
	out.PrevBest = g.Best
	if g.Rules != RulesVersion { // like with like (handoff §7)
		g.Best, g.Rules = 0, RulesVersion
	}
	if res.Score > g.Best {
		out.NewBest = g.Runs > 0 && res.Score > 0
		g.Best, g.BestAt = res.Score, day
	}
	g.Runs++
	g.Seconds += res.Seconds
	if res.Daily {
		if g.DailyBest == nil {
			g.DailyBest = map[string]int{}
		}
		if res.Score > g.DailyBest[day] {
			g.DailyBest[day] = res.Score
		}
		trimDays(g.DailyBest, 8)
	}
	// Played today (first of the day; all four).
	played := r.Played[day]
	seen := false
	for _, p := range played {
		if p == res.Game {
			seen = true
		}
	}
	if !seen {
		out.FirstToday = true
		played = append(played, res.Game)
		r.Played[day] = played
		if len(played) == 4 {
			out.AllFour = true
		}
	}
	for d := range r.Played {
		if d < Day(now.AddDate(0, 0, -8)) {
			delete(r.Played, d)
		}
	}
	// Game statistics and achievement counters.
	c, add := out.Counters, out.Adds
	add["arcade_runs_"+string(res.Game)] = 1
	switch res.Game {
	case Fire:
		c["arcade_fire_s"] = res.Score / 1000
	case Aim:
		g.Hits += res.Hits
		g.Clicks += res.Clicks
		g.BestStreak = max(g.BestStreak, res.Streak)
		if res.ReactBest > 0 && (g.BestReact == 0 || res.ReactBest < g.BestReact) {
			g.BestReact = res.ReactBest
		}
		if res.Hits >= 20 && res.Accuracy > g.BestAcc {
			g.BestAcc = res.Accuracy
		}
		g.BestTier = max(g.BestTier, res.Tier)
		if res.Accuracy >= 90 && res.Hits >= 20 {
			c["arcade_aim_locked"] = 1
		}
		if res.Accuracy >= 100 && res.Hits >= 30 {
			c["arcade_aim_laser"] = 1
		}
		c["arcade_aim_tier"] = res.Tier
		c["arcade_aim_streak"] = res.Streak
	case Loot:
		g.BestTier = max(g.BestTier, res.Tier)
		c["arcade_loot_tier"] = res.Tier
		c["arcade_loot_epic"] = res.Rarities["Epic"]
		c["arcade_loot_legendary"] = res.Rarities["Legendary"]
		if res.ItemsHeld >= 5 && res.Rarities["Common"] == res.ItemsHeld {
			c["arcade_loot_trash"] = 1
		}
	case NPC, Flight:
		g.Correct += res.Correct
		named := map[string]bool{}
		for _, id := range r.Named[res.Game] {
			named[id] = true
		}
		for _, id := range res.Identified {
			if !named[id] {
				named[id] = true
				r.Named[res.Game] = append(r.Named[res.Game], id)
			}
		}
		sort.Strings(r.Named[res.Game])
		c["arcade_"+string(res.Game)+"_named"] = len(r.Named[res.Game])
		c["arcade_"+string(res.Game)+"_correct"] = g.Correct
		if res.Daily {
			switch g.DailyLast {
			case day:
			case Day(now.AddDate(0, 0, -1)):
				g.DailyRun++
			default:
				g.DailyRun = 1
			}
			g.DailyLast = day
			c["arcade_"+string(res.Game)+"_dailyrun"] = g.DailyRun
		}
	}
	// The Daily Sweat.
	if sw := SweatFor(day); res.Daily && sw.Game == res.Game && r.Sweat.DoneDay != day && sw.Met(res) {
		switch r.Sweat.DoneDay {
		case Day(now.AddDate(0, 0, -1)):
			r.Sweat.Streak++
		default:
			r.Sweat.Streak = 1
		}
		r.Sweat.DoneDay = day
		r.Sweat.Best = max(r.Sweat.Best, r.Sweat.Streak)
		out.SweatDone, out.SweatStreak = true, r.Sweat.Streak
		out.Streak7 = r.Sweat.Streak%7 == 0
		add["arcade_sweats"] = 1
	}
	return out
}

// SweatStreak: the current streak (0 when a day was missed).
func (r *Records) SweatStreak(now time.Time) int {
	switch r.Sweat.DoneDay {
	case Day(now), Day(now.AddDate(0, 0, -1)):
		return r.Sweat.Streak
	}
	return 0
}

// SweatDoneToday.
func (r *Records) SweatDoneToday(now time.Time) bool { return r.Sweat.DoneDay == Day(now) }

// Note adds an unlock to the landing page's recent list.
func (r *Records) Note(id, name string, now time.Time) {
	r.Recent = append([]Unlock{{id, name, now.Unix()}}, r.Recent...)
	if len(r.Recent) > 6 {
		r.Recent = r.Recent[:6]
	}
}

func trimDays(m map[string]int, keep int) {
	if len(m) <= keep {
		return
	}
	var ds []string
	for d := range m {
		ds = append(ds, d)
	}
	sort.Strings(ds)
	for _, d := range ds[:len(ds)-keep] {
		delete(m, d)
	}
}

// Sweat is one day's Daily Sweat (handoff §11): one game, one goal, the
// day's seeded run.
type Sweat struct {
	Day  string
	Game GameID
	Goal string
	Need int    // what Met checks
	kind string // which check
}

type sweatGoal struct {
	kind string
	need int
	text string
}

var sweatGoals = map[GameID][]sweatGoal{
	Fire:   {{"survive", 30, "Survive 30 seconds"}, {"survive", 45, "Survive 45 seconds"}, {"survive", 60, "Survive 60 seconds"}},
	Aim:    {{"acc", 90, "Finish with 90% accuracy (20+ hits)"}, {"score", 5000, "Score 5,000 points"}, {"streak", 15, "Hit 15 targets in a row"}},
	Loot:   {{"legendary", 1, "Bag a Legendary item"}, {"score", 1500, "Finish with 1,500 gold in the bag"}, {"epic", 3, "Bag three Epic items"}},
	NPC:    {{"correct", 4, "Name 4 of the 5 NPCs"}, {"first", 2, "Name 2 NPCs on their first clue"}},
	Flight: {{"correct", 4, "Name 4 of the 5 flight points"}, {"first", 2, "Name 2 flight points on their first clue"}},
}

// SweatFor: the day's Daily Sweat. Rotates through the games that can be
// played (trivia only once its bank has enough verified questions).
func SweatFor(day string) Sweat {
	var pool []GameID
	for _, g := range Games {
		if g.ID == NPC || g.ID == Flight {
			if !Playable(g.ID) {
				continue
			}
		}
		pool = append(pool, g.ID)
	}
	t, _ := time.Parse("2006-01-02", day)
	n := int(t.Unix() / 86400)
	g := pool[n%len(pool)]
	goals := sweatGoals[g]
	r := NewRNG(Seed(g, "sweat|"+day))
	sg := goals[r.Intn(len(goals))]
	return Sweat{Day: day, Game: g, Goal: sg.text, Need: sg.need, kind: sg.kind}
}

// Met: whether a run meets the goal.
func (s Sweat) Met(r Result) bool {
	switch s.kind {
	case "survive":
		return r.Score >= s.Need*1000
	case "acc":
		return r.Hits >= 20 && r.Accuracy >= float64(s.Need)
	case "score":
		return r.Score >= s.Need
	case "streak":
		return r.Streak >= s.Need
	case "legendary":
		return r.Rarities["Legendary"] >= s.Need
	case "epic":
		return r.Rarities["Epic"] >= s.Need
	case "correct":
		return r.Correct >= s.Need
	case "first":
		return r.FirstClue >= s.Need
	}
	return false
}

// LeftText: "7h 12m left".
func LeftText(now time.Time) string {
	d := DayLeft(now)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm left", h, m)
	}
	return fmt.Sprintf("%dm left", max(m, 1))
}
