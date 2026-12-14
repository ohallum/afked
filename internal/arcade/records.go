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
	// Quests: each theme's own daily (Today's Tavern Quest), by theme ID.
	Quests map[string]*SweatState `json:"quests,omitempty"`
	// Asked: trivia questions shown lately, so practice runs ask new ones
	// first (The Tavern handoff: no repeats within a session).
	Asked  map[GameID][]string `json:"asked,omitempty"`
	Played map[string][]GameID `json:"played,omitempty"` // UTC day -> games finished that day (last 8 days)
	Named  map[GameID][]string `json:"named,omitempty"`  // trivia: question IDs answered right, ever
	Recent []Unlock            `json:"recent,omitempty"` // newest first
	Mute   bool                `json:"mute,omitempty"`
	Mouse  bool                `json:"mouse,omitempty"` // Don't Stand in the Fire: steer with the mouse
	// Practice: the Endless Raid's Practice Arena records, "encounter:tier"
	// -> most clears in a row.
	Practice map[string]int `json:"practice,omitempty"`
	// Hero: the Endless Adventure character (level, gear, checkpoint).
	Hero *Hero `json:"hero,omitempty"`
	// LastMode: each game's last chosen mode command ("practice:flight:120"),
	// for Quick Play (The Tavern redesign §9).
	LastMode map[GameID]string `json:"last_mode,omitempty"`
}

// Adventurer: the Adventure character, made on first use.
func (r *Records) Adventurer(now time.Time) *Hero {
	if r.Hero == nil {
		r.Hero = NewHero(uint64(now.UnixNano()))
	}
	r.Hero.norm()
	return r.Hero
}

// RaidReached: the furthest tier and encounter (1..20) a raid has reached
// (what the Practice Arena unlocks).
func (r *Records) RaidReached() (tier, enc int) {
	b := r.Rec(Fire)
	if p := max(b.Best, b.Reached); p > 0 {
		tier, enc = RaidScore(p)
	} else {
		tier, enc = 1, 1
	}
	if b.BestTier > tier { // lifetime stat, kept through every rules change
		tier, enc = b.BestTier, 1
	}
	return tier, enc
}

// RaidUnlocked: whether an encounter (1..20) at a tier can be practised.
func (r *Records) RaidUnlocked(enc, tier int) bool {
	t, e := r.RaidReached()
	return tier < t || tier == t && enc <= e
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
	// Reached: the furthest raid point (a tier-and-encounter score) under
	// any rules since they became tiers (v2): a rules change resets the
	// best, never how far you got (audit v0.86: Practice Arena reset to
	// tier 1 after the boss-fight update).
	Reached int `json:"reached,omitempty"`
	// PrevBest: the best under the rules before the current ones, shown
	// in Hall of Legends as such until a new best (never compared).
	PrevBest int `json:"prevBest,omitempty"`
	Correct    int     `json:"correct,omitempty"`
	Answered   int     `json:"answered,omitempty"` // trivia: questions answered (accuracy)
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
	if r.Quests == nil {
		r.Quests = map[string]*SweatState{}
	}
	if r.Asked == nil {
		r.Asked = map[GameID][]string{}
	}
}

// Rec: a game's record.
func (r *Records) Rec(g GameID) *GameRecord {
	r.norm()
	if r.Games[g] == nil {
		r.Games[g] = &GameRecord{Rules: RulesFor(g)}
	}
	if gr := r.Games[g]; gr.Rules != RulesFor(g) && (gr.Best > 0 || gr.Runs > 0) {
		// Old rules: the best is set aside (like with like). Since v2 the
		// Fire score is tier and encounter, so how far you got carries.
		if g == Fire && gr.Rules >= 2 && gr.Best > 0 {
			gr.Reached = max(gr.Reached, gr.Best)
			gr.PrevBest = gr.Best
		}
		gr.Best, gr.BestAt, gr.DailyBest, gr.Rules = 0, "", nil, RulesFor(g)
	}
	return r.Games[g]
}

// Outcome is what a finished run changed (results screen, XP).
type Outcome struct {
	NewBest  bool
	PrevBest int
	// Quests: the dailies this run completed, by theme ID ("" = The
	// Daily Sweat), for XP once a day each.
	Quests      []string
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
	g := r.Rec(res.Game)
	out.PrevBest = g.Best
	if g.Rules != RulesFor(res.Game) { // like with like (handoff §7)
		g.Best, g.Rules = 0, RulesFor(res.Game)
	}
	if res.Practice {
		// Practice Arena: a personal practice record per encounter and tier,
		// and nothing else (no best, no daily, no achievements).
		if r.Practice == nil {
			r.Practice = map[string]int{}
		}
		k := fmt.Sprintf("%d:%d", res.Raid.Enc, res.Raid.Tier)
		r.Practice[k] = max(r.Practice[k], res.Hits)
		return out
	}
	adventure := res.Raid != nil && res.Raid.Adventure
	if !adventure && res.Score > g.Best {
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
		if f := res.Raid; f != nil {
			c["arcade_raid_clears"] = f.Cleared
			c["arcade_raid_tier"] = f.Tier
			c["arcade_raid_potions"] = f.Potions
			if f.Adventure {
				c["arcade_raid_legendaries"] = f.Legendary
				c["arcade_raid_level"] = f.Level
			}
			c["arcade_raid_flawless"] = f.Flawless
			if f.Cleared == 0 && res.Completed {
				c["arcade_raid_floor"] = 1
			}
			for k, ok := range map[string]bool{"arcade_raid_noheal": f.NoHeal, "arcade_raid_nodmg": f.NoDamage, "arcade_raid_dance": f.Dance, "arcade_raid_whelps": f.Whelps} {
				if ok {
					c[k] = 1
				}
			}
			g.BestTier = max(g.BestTier, f.Tier)
		}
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
		g.Answered += res.Hits
		add["arcade_trivia_correct"] = res.Correct
		add["arcade_trivia_runs"] = 1
		if res.Daily && res.Hits > 0 && res.Correct == res.Hits && (res.Game == Flight && res.Hits >= 10 || res.Game == NPC && res.Hits == TriviaPerRun) {
			c["arcade_trivia_perfect"] = 1
		}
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
		c["arcade_trivia_unique"] = len(r.Named[NPC]) + len(r.Named[Flight])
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
	// The Daily Sweat, and the theme's own daily (Today's Tavern Quest).
	themes := []Theme{Universal}
	if res.Theme != "" {
		themes = append(themes, ThemeByID(res.Theme))
	}
	for _, th := range themes {
		st := &r.Sweat
		if th.ID != "" {
			if r.Quests[th.ID] == nil {
				r.Quests[th.ID] = &SweatState{}
			}
			st = r.Quests[th.ID]
		}
		sw := SweatForTheme(th, day)
		if !res.Daily || sw.Game != res.Game || st.DoneDay == day || !sw.Met(res) {
			continue
		}
		if st.DoneDay == Day(now.AddDate(0, 0, -1)) {
			st.Streak++
		} else {
			st.Streak = 1
		}
		st.DoneDay = day
		st.Best = max(st.Best, st.Streak)
		out.SweatDone, out.SweatStreak = true, max(out.SweatStreak, st.Streak)
		out.Streak7 = out.Streak7 || st.Streak%7 == 0
		out.Quests = append(out.Quests, th.ID)
		if th.ID == "" {
			add["arcade_sweats"] = 1
		} else {
			add["arcade_"+th.ID+"_quests"] = 1
			c["arcade_"+th.ID+"_streak"] = st.Streak
		}
	}
	return out
}

// quest: a theme's daily state ("" = The Daily Sweat).
func (r *Records) quest(theme string) SweatState {
	r.norm()
	if theme == "" {
		return r.Sweat
	}
	if q := r.Quests[theme]; q != nil {
		return *q
	}
	return SweatState{}
}

// SweatStreak: The Daily Sweat's current streak (0 when a day was missed).
func (r *Records) SweatStreak(now time.Time) int { return r.QuestStreak("", now) }

// SweatDoneToday: The Daily Sweat is done today.
func (r *Records) SweatDoneToday(now time.Time) bool { return r.QuestDoneToday("", now) }

// QuestStreak: a theme's daily streak.
func (r *Records) QuestStreak(theme string, now time.Time) int {
	q := r.quest(theme)
	switch q.DoneDay {
	case Day(now), Day(now.AddDate(0, 0, -1)):
		return q.Streak
	}
	return 0
}

// QuestDoneToday: a theme's daily is done today.
func (r *Records) QuestDoneToday(theme string, now time.Time) bool {
	return r.quest(theme).DoneDay == Day(now)
}

// NoteAsked remembers trivia questions shown (newest last, 400 kept).
func (r *Records) NoteAsked(g GameID, ids []string) {
	r.norm()
	a := append(r.Asked[g], ids...)
	if len(a) > 400 {
		a = a[len(a)-400:]
	}
	r.Asked[g] = a
}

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
	Fire:   {{"clears", 3, "Clear 3 encounters"}, {"clears", 5, "Clear 5 encounters"}, {"clears", 8, "Clear 8 encounters"}},
	Aim:    {{"acc", 90, "Finish with 90% accuracy (20+ hits)"}, {"score", 5000, "Score 5,000 points"}, {"streak", 15, "Hit 15 targets in a row"}},
	Loot:   {{"legendary", 1, "Bag a Legendary item"}, {"score", 1500, "Finish with 1,500 gold in the bag"}, {"epic", 3, "Bag three Epic items"}},
	NPC:    {{"correct", 4, "Name 4 of the 5 NPCs"}, {"first", 2, "Name 2 NPCs on their first clue"}},
	Flight: {{"correct", 8, "Get 8 right on today's flight"}, {"streak", 5, "Answer 5 in a row on today's flight"}},
}

// SweatFor: the day's Daily Sweat.
func SweatFor(day string) Sweat { return SweatForTheme(Universal, day) }

// SweatForTheme: a theme's daily (The Daily Sweat, Today's Tavern Quest).
// It rotates through the theme's games that can be played (trivia only
// once its bank has enough verified questions).
func SweatForTheme(th Theme, day string) Sweat {
	var pool []GameID
	for _, g := range th.Games {
		if (g == NPC || g == Flight) && !Playable(g) {
			continue
		}
		pool = append(pool, g)
	}
	t, _ := time.Parse("2006-01-02", day)
	n := int(t.Unix() / 86400)
	if len(pool) == 0 {
		return Sweat{Day: day}
	}
	g := pool[(n+len(th.ID))%len(pool)]
	goals := sweatGoals[g]
	r := NewRNG(Seed(g, "sweat|"+th.ID+"|"+day))
	sg := goals[r.Intn(len(goals))]
	return Sweat{Day: day, Game: g, Goal: sg.text, Need: sg.need, kind: sg.kind}
}

// Met: whether a run meets the goal.
func (s Sweat) Met(r Result) bool {
	switch s.kind {
	case "clears":
		return r.Game == Fire && r.Hits >= s.Need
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
