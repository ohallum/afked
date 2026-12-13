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
	if a.SweatDone {
		if k := "arcade-sweat:" + a.Day; s.Seen[k] == 0 {
			s.Seen[k] = now.Unix()
			pay(min(Arcade.Sweat, MaxEventXP), "The Daily Sweat")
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
	// Arcade cosmetics: earned by skill and play, never bought (handoff §12).
	rew("title:raid-carry", "title", "Raid Carry", "inferno", "Epic", "Arcade: survive 90 s in Don't Stand in the Fire", palInferno)
	rew("frame:standing-in-fire", "frame", "Standing in Fire", "inferno", "Rare", "Arcade: survive 60 s in Don't Stand in the Fire", palInferno)
	rew("title:final-boss", "title", "Final Boss", "inferno", "Legendary", "Arcade: survive 120 s in Don't Stand in the Fire", palInferno)
	rew("badge:crosshair", "badge", "Crosshair", "velocity", "Epic", "Arcade: 100% accuracy with 30+ hits in Skill Issue", palVelocity)
	rew("title:built-different", "title", "Built Different", "velocity", "Legendary", "Arcade: reach Built Different in Skill Issue", palVelocity)
	rew("frame:arcade-purple", "frame", "Aim Assist (Not)", "cyber", "Epic", "Arcade: a 25-target streak in Skill Issue", [3]uint32{0xA855F7, 0x1A0B2E, 0xE879F9})
	rew("frame:legendary-loot", "frame", "Legendary Loot", "prestige", "Legendary", "Arcade: Certified Loot Goblin tier in Loot Goblin", palPrestige)
	rew("title:loremaster", "title", "Loremaster", "mythic", "Legendary", "Arcade: name 250 different NPCs", palMythic)
	rew("badge:npc-loremaster", "badge", "NPC Loremaster", "mythic", "Mythic", "Arcade: name 500 different NPCs", palMythic)
	rew("title:flight-master", "title", "Flight Master", "cyber", "Epic", "Arcade: name 40 different flight points", palCyber)
	rew("title:queue-warrior", "title", "Queue Warrior", "original", "Rare", "Arcade: complete The Daily Sweat 7 times", palOriginal)
	rew("title:loading-screen-legend", "title", "Loading Screen Legend", "ascendant", "Legendary", "Arcade: complete The Daily Sweat 30 times", palAscendant)
	rew("title:professionally-afk", "title", "Professionally AFK", "original", "Rare", "Arcade: play four different games in one day", palOriginal)
	rew("card:insert-coin", "card", "Insert Coin", "original", "Epic", "Arcade: finish 100 games", palOriginal)

	const c = "AFK Arcade"
	a := func(id, name, desc, counter string, need int, reward ...string) {
		ach("arcade-"+id, name, desc, c, counter, need, 100, reward...)
	}
	// Don't Stand in the Fire.
	a("first-wipe", "First Wipe", "Finish your first Don't Stand in the Fire attempt.", "arcade_runs_fire", 1)
	a("mechanics-enjoyer", "Mechanics Enjoyer", "Survive 30 seconds in Don't Stand in the Fire.", "arcade_fire_s", 30)
	a("healer-approved", "Healer Approved", "Survive 60 seconds in Don't Stand in the Fire.", "arcade_fire_s", 60, "frame:standing-in-fire")
	a("raid-carry", "Raid Carry", "Survive 90 seconds in Don't Stand in the Fire.", "arcade_fire_s", 90, "title:raid-carry")
	a("unkillable", "Unkillable", "Survive 120 seconds in Don't Stand in the Fire.", "arcade_fire_s", 120, "title:final-boss")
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
	// Name That NPC.
	a("fresh-spawn", "Fresh Spawn", "Finish your first Name That NPC challenge.", "arcade_runs_npc", 1)
	a("azeroth-enjoyer", "Azeroth Enjoyer", "Name 25 NPCs.", "arcade_npc_correct", 25)
	a("quest-text-reader", "Quest Text Reader", "Name 100 NPCs.", "arcade_npc_correct", 100)
	a("loremaster", "Loremaster", "Name 250 different NPCs.", "arcade_npc_named", 250, "title:loremaster")
	a("you-live-here", "You Live Here", "Name 500 different NPCs.", "arcade_npc_named", 500, "badge:npc-loremaster")
	a("needs-grass", "Definitely Needs Grass", "Finish the daily Name That NPC 30 days in a row.", "arcade_npc_dailyrun", 30)
	// Flight Path Trivia.
	a("window-seat", "Window Seat", "Finish your first Flight Path Trivia run.", "arcade_runs_flight", 1)
	a("frequent-flyer", "Frequent Flyer", "Name 25 flight points.", "arcade_flight_correct", 25)
	a("flight-master", "Flight Master", "Name 40 different flight points.", "arcade_flight_named", 40, "title:flight-master")
	// The Daily Sweat and the Arcade as a whole.
	a("queue-warrior", "Queue Warrior", "Complete The Daily Sweat 7 times.", "arcade_sweats", 7, "title:queue-warrior")
	a("loading-screen-legend", "Loading Screen Legend", "Complete The Daily Sweat 30 times.", "arcade_sweats", 30, "title:loading-screen-legend")
	a("professionally-afk", "Professionally AFK", "Play four different Arcade games in one day.", "arcade_allfour", 1, "title:professionally-afk")
	a("hardcore-casual", "Hardcore Casual", "Finish 100 Arcade games.", "arcade_runs", 100, "card:insert-coin")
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
		if a.Category == "AFK Arcade" {
			out = append(out, a)
		}
	}
	return out
}
