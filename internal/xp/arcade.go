package xp

import "time"

// AFK Arcade in AFKed XP (founder handoff "AFK Arcade" §10, 2026-12-13):
// one leveling system, not a second one. The handoff's proposed values,
// all configurable here:
//
//	finish a game (10+ s of play)     10
//	first finish of a game today      25
//	beat your personal record         25
//	all four games in one day         50
//	   these four share ArcadeCap (300 a day)
//	complete The Daily Sweat         100 (once a day, outside the cap)
//	every 7 days of Sweat streak     250 (100 now, the rest carried like
//	                                     other big one-time rewards)
//
// Rules kept from earlier founder decisions: no single history entry over
// MaxEventXP (v0.71 P0.4), and carried XP is paid on the next days, never
// lost and never faster. A run shorter than ArcadeMinSeconds pays nothing,
// so starting and quitting can't farm XP.
var Arcade = struct {
	Run, FirstOfDay, Best, AllFour, Sweat, Streak7 int
	Cap                                            int
	MinSeconds                                     float64
}{10, 25, 25, 50, 100, 250, 300, 10}

// ArcadeKind labels Arcade awards in the history.
const ArcadeKind Kind = "arcade"

// ArcadeAward is one finished Arcade run's rewards (from arcade.Record).
type ArcadeAward struct {
	ID         string // run ID (deduplicated)
	Game       string // the game's name (history note)
	Seconds    float64
	FirstToday bool
	NewBest    bool
	AllFour    bool
	SweatDone  bool
	Quests     []string // dailies completed, by theme ("" = The Daily Sweat); SweatDone alone means [""]
	Correct    int      // trivia: right answers (2 XP each, up to 20, under the cap)
	Streak7    bool
	Day        string         // UTC day (Sweat and streak keys)
	Counters   map[string]int // achievement counters raised to at least
	Adds       map[string]int // achievement counters added to
}

// ApplyArcade pays a run's XP and checks the Arcade achievements.
func (s *State) ApplyArcade(a ArcadeAward, now time.Time) Result {
	s.norm()
	if !s.Enabled {
		return Result{Reason: "XP off"}
	}
	if a.ID != "" {
		for _, id := range s.Recent {
			if id == a.ID {
				return Result{Reason: "duplicate"}
			}
		}
		s.Recent = append(s.Recent, a.ID)
		if len(s.Recent) > recentMax {
			s.Recent = s.Recent[len(s.Recent)-recentMax:]
		}
	}
	s.roll(now)
	res := Result{}
	for k, v := range a.Counters {
		if v > s.Counters[k] {
			s.Counters[k] = v
		}
	}
	for k, v := range a.Adds {
		s.Counters[k] += v
	}
	s.Counters["arcade_runs"]++
	if a.AllFour {
		s.Counters["arcade_allfour"]++
	}
	pay := func(xp int, note string) {
		if xp <= 0 {
			return
		}
		s.give(xp, "", now, &res)
		res.XP += xp
		s.remember(Gain{Kind: ArcadeKind, XP: xp, At: now.Unix(), Note: note})
	}
	// Repeatable gameplay rewards, under the Arcade's daily cap.
	if a.Seconds >= Arcade.MinSeconds || a.NewBest {
		parts := []struct {
			on   bool
			xp   int
			note string
		}{
			{a.Seconds >= Arcade.MinSeconds, Arcade.Run, a.Game},
			{a.FirstToday && a.Seconds >= Arcade.MinSeconds, Arcade.FirstOfDay, "First " + a.Game + " today"},
			{a.Seconds >= Arcade.MinSeconds && a.Correct > 0, min(2*a.Correct, 20), "Right answers"},
			{a.NewBest, Arcade.Best, "New personal best"},
			{a.AllFour, Arcade.AllFour, "Four Arcade games today"},
		}
		for _, p := range parts {
			if !p.on {
				continue
			}
			left := Arcade.Cap - s.DayCount["arcade"]
			x := min(p.xp, left)
			if x <= 0 {
				res.Reason = "Arcade daily cap"
				break
			}
			s.DayCount["arcade"] += x
			pay(x, p.note)
		}
	} else {
		res.Reason = "too short to count"
	}
	// The Daily Sweat: once a UTC day.
	quests := a.Quests
	if a.SweatDone && len(quests) == 0 {
		quests = []string{""}
	}
	for _, th := range quests {
		k := "arcade-sweat:" + a.Day
		note := "The Daily Sweat"
		if th != "" {
			k = "arcade-quest:" + th + ":" + a.Day
			note = "Daily quest"
		}
		if s.Seen[k] == 0 {
			s.Seen[k] = now.Unix()
			pay(min(Arcade.Sweat, MaxEventXP), note)
		}
	}
	if a.Streak7 {
		if k := "arcade-streak:" + a.Day; s.Seen[k] == 0 {
			s.Seen[k] = now.Unix()
			now100 := min(Arcade.Streak7, MaxEventXP)
			pay(now100, "Seven-day Sweat streak")
			s.Carry += Arcade.Streak7 - now100
			res.Carried += Arcade.Streak7 - now100
		}
	}
	s.checkAchievements(&res, now)
	s.payCarry(now, &res)
	return res
}

func init() {
	KindLabels[ArcadeKind] = "AFK Arcade"
	// Side Quests and The Tavern are archived (v0.95.1): everything
	// registered here is marked so (rewards below; achievements by their
	// "Side Quests" category).
	r0 := len(rewardList)
	defer func() {
		for i := r0; i < len(rewardList); i++ {
			rewardList[i].Archived = true
		}
	}()
	// Arcade cosmetics: earned by skill and play, never bought (handoff §12).
	rew("title:raid-carry", "title", "Raid Carry", "inferno", "Epic", "Arcade: Full Clear (clear raid tier 1 in Don't Stand in the Fire)", palInferno)
	rew("frame:standing-in-fire", "frame", "Standing in Fire", "inferno", "Rare", "Arcade: Mythic Raider (reach raid tier 4)", palInferno)
	rew("title:final-boss", "title", "Final Boss", "inferno", "Legendary", "Arcade: Certified Raid Sweat (reach raid tier 7)", palInferno)
	rew("badge:crosshair", "badge", "Crosshair", "velocity", "Epic", "Arcade: 100% accuracy with 30+ hits in Skill Issue", palVelocity)
	rew("title:built-different", "title", "Built Different", "velocity", "Legendary", "Arcade: reach Built Different in Skill Issue", palVelocity)
	rew("frame:arcade-purple", "frame", "Aim Assist (Not)", "cyber", "Epic", "Arcade: a 25-target streak in Skill Issue", [3]uint32{0xA855F7, 0x1A0B2E, 0xE879F9})
	rew("frame:legendary-loot", "frame", "Legendary Loot", "prestige", "Legendary", "Arcade: Certified Loot Goblin tier in Loot Goblin", palPrestige)
	// The Tavern's collectible titles (The Tavern handoff §8).
	for _, t := range tavernTitles {
		rew("title:"+t.id, "title", t.name, "mythic", t.rarity, "The Tavern: "+t.desc, palMythic)
	}
	rew("title:queue-warrior", "title", "Queue Warrior", "original", "Rare", "Arcade: complete The Daily Sweat 7 times", palOriginal)
	rew("title:loading-screen-legend", "title", "Loading Screen Legend", "ascendant", "Legendary", "Arcade: complete The Daily Sweat 30 times", palAscendant)
	rew("title:professionally-afk", "title", "Professionally AFK", "original", "Rare", "Arcade: play four different games in one day", palOriginal)
	rew("card:insert-coin", "card", "Insert Coin", "original", "Epic", "Arcade: finish 100 games", palOriginal)

	const c = "Side Quests"
	a := func(id, name, desc, counter string, need int, reward ...string) {
		ach("arcade-"+id, name, desc, c, counter, need, 100, reward...)
	}
	// Don't Stand in the Fire: the Endless Raid (spec §23). Its v0.76–0.78
	// seconds achievements retired with the old game; their rewards moved
	// here (Standing in Fire frame, Raid Carry and Final Boss titles).
	a("first-wipe", "First Wipe", "Finish your first Don't Stand in the Fire raid.", "arcade_runs_fire", 1)
	a("floor-tank", "Floor Tank", "Wipe during the very first encounter.", "arcade_raid_floor", 1)
	a("first-kill", "First Kill", "Complete your first encounter.", "arcade_raid_clears", 1)
	a("dancing-queen", "Dancing Queen", "Complete The Safety Dance without taking damage.", "arcade_raid_dance", 1)
	a("whelp-wrangler", "Whelp Wrangler", "Survive Deep Breath at raid tier 3 or higher (whelps and all).", "arcade_raid_whelps", 1)
	a("potion-goblin", "Potion Goblin", "Collect 10 potions in one raid.", "arcade_raid_potions", 10)
	a("full-clear", "Full Clear", "Clear the first raid tier.", "arcade_raid_tier", 2, "title:raid-carry")
	a("heroic-raider", "Heroic Raider", "Reach raid tier 3 (Heroic).", "arcade_raid_tier", 3)
	a("mythic-raider", "Mythic Raider", "Reach raid tier 4 (Mythic).", "arcade_raid_tier", 4, "frame:standing-in-fire")
	a("healer-optional", "Healer Optional", "Clear a raid tier without healing.", "arcade_raid_noheal", 1)
	a("immortal-raider", "Immortal", "Clear a raid tier without taking damage.", "arcade_raid_nodmg", 1)
	a("certified-raid-sweat", "Certified Raid Sweat", "Reach raid tier 7 (Certified Sweat).", "arcade_raid_tier", 7, "title:final-boss")
	a("go-touch-grass", "Go Touch Grass", "Reach raid tier 10.", "arcade_raid_tier", 10)
	a("raid-god", "Raid God", "Reach raid tier 15.", "arcade_raid_tier", 15)
	a("ascended", "Ascended", "Reach raid tier 25.", "arcade_raid_tier", 25)
	a("no-life", "No-Life Achievement", "Reach raid tier 50.", "arcade_raid_tier", 50)
	a("legendary-loot", "Legendary", "Find your first Legendary item in Endless Adventure.", "arcade_raid_legendaries", 1)
	a("collector", "Collector", "Find all ten Legendary items.", "arcade_raid_legendaries", 10)
	a("geared-up", "Geared Up", "Reach character level 10 in Endless Adventure.", "arcade_raid_level", 10)
	// Skill Issue.
	a("not-terrible", "Not Terrible", "Finish your first Skill Issue run.", "arcade_runs_aim", 1)
	a("locked-in", "Locked In", "90% accuracy with at least 20 hits in Skill Issue.", "arcade_aim_locked", 1)
	a("laser-beam", "Laser Beam", "100% accuracy with at least 30 hits in Skill Issue.", "arcade_aim_laser", 1, "badge:crosshair")
	a("built-different", "Actually Built Different", "Reach the Built Different tier in Skill Issue.", "arcade_aim_tier", 4, "title:built-different")
	a("not-aim-assist", "Definitely Not Aim Assist", "Hit 25 targets in a row in Skill Issue.", "arcade_aim_streak", 25, "frame:arcade-purple")
	// Loot Goblin.
	a("bag-enjoyer", "Bag Enjoyer", "Finish your first Loot Goblin inventory.", "arcade_runs_loot", 1)
	a("vendor-trash", "Vendor Trash", "Finish a Loot Goblin run holding only Common items (5+).", "arcade_loot_trash", 1)
	a("purple-addiction", "Purple Addiction", "Finish a Loot Goblin run with three Epic items.", "arcade_loot_epic", 3)
	a("legendary-problem", "Legendary Problem", "Finish a Loot Goblin run with two Legendary items.", "arcade_loot_legendary", 2)
	a("certified-loot-goblin", "Certified Loot Goblin", "Reach the top tier in Loot Goblin.", "arcade_loot_tier", 4, "frame:legendary-loot")
	// The Tavern (WoW Forever's Side Quests): its titles.
	for _, t := range tavernTitles {
		a(t.id, t.name, t.desc+".", t.counter, t.need, "title:"+t.id)
	}
	// The Daily Sweat and the Arcade as a whole.
	a("queue-warrior", "Queue Warrior", "Complete The Daily Sweat 7 times.", "arcade_sweats", 7, "title:queue-warrior")
	a("loading-screen-legend", "Loading Screen Legend", "Complete The Daily Sweat 30 times.", "arcade_sweats", 30, "title:loading-screen-legend")
	a("professionally-afk", "Professionally AFK", "Play four different Arcade games in one day.", "arcade_allfour", 1, "title:professionally-afk")
	a("hardcore-casual", "Hardcore Casual", "Finish 100 Arcade games.", "arcade_runs", 100, "card:insert-coin")
}

// tavernTitles: The Tavern handoff §8. "Tavern Legend" (first on a
// weekly leaderboard) waits for Hall of Legends rankings, which need the
// founder-approved score server.
var tavernTitles = []struct {
	id, name, desc, counter, rarity string
	need                            int
}{
	{"tavern-regular", "Tavern Regular", "Complete seven Tavern Quests in a row", "arcade_tavern_streak", "Rare", 7},
	{"barrens-survivor", "Barrens Survivor", "Answer 25 trivia questions correctly", "arcade_trivia_correct", "Uncommon", 25},
	{"dungeon-delver", "Dungeon Delver", "Complete 10 trivia sessions", "arcade_trivia_runs", "Uncommon", 10},
	{"raid-veteran", "Raid Veteran", "Answer 100 questions correctly", "arcade_trivia_correct", "Rare", 100},
	{"lorekeeper", "Lorekeeper", "Answer 250 questions correctly", "arcade_trivia_correct", "Epic", 250},
	{"loremaster", "Loremaster", "Answer 500 different questions correctly", "arcade_trivia_unique", "Legendary", 500},
	{"champion-of-azeroth", "Champion of Azeroth", "Answer 1,000 different questions correctly", "arcade_trivia_unique", "Mythic", 1000},
	{"certified-no-lifer", "Certified No-Lifer", "Get a perfect score on a daily trivia challenge", "arcade_trivia_perfect", "Legendary", 1},
	{"innkeepers-favorite", "Innkeeper's Favorite", "Complete 30 Tavern Quests", "arcade_tavern_quests", "Epic", 30},
}

// ArcadeSummary: XP the Arcade paid today and the cap, for the landing page.
func (s State) ArcadeSummary(now time.Time) (paid, cap int) {
	if s.Day != now.Format("2006-01-02") {
		return 0, Arcade.Cap
	}
	return s.DayCount["arcade"], Arcade.Cap
}

// ArcadeAchievements: the Arcade's achievements in order.
func ArcadeAchievements() []Achievement {
	var out []Achievement
	for _, a := range achievementList {
		if a.Category == "Side Quests" {
			out = append(out, a)
		}
	}
	return out
}
