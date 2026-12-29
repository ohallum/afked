package xp

import (
	"fmt"
	"time"
)

// Achievement: original AFKed achievements (handoff §05). Counters come
// from AFKed use only; none reward long hours, late nights or streaks.
type Achievement struct {
	ID       string
	Name     string
	Desc     string
	Category string
	Counter  string // State counter (or derived: see value)
	Need     int
	XP       int
	Hidden   bool   // revealed once unlocked (or close)
	Reward   string // optional cosmetic
	// Archived: its feature left the app (v0.95.1: Side Quests and The
	// Tavern, Build Lab). It no longer unlocks or lists; a player who
	// earned it keeps it, and its XP stays in their level.
	Archived bool
}

// archivedCategories: achievement groups whose feature is archived.
var archivedCategories = map[string]bool{"Side Quests": true, "Build Lab": true}

var achievementList []Achievement

func ach(id, name, desc, cat, counter string, need, xp int, opts ...string) {
	a := Achievement{ID: "ach:" + id, Name: name, Desc: desc, Category: cat, Counter: counter, Need: need, XP: xp, Archived: archivedCategories[cat]}
	for _, o := range opts {
		switch {
		case o == "hidden":
			a.Hidden = true
		default:
			a.Reward = o
		}
	}
	achievementList = append(achievementList, a)
}

func init() {
	// Getting started.
	ach("press-start", "Press Start", "Open AFKed for the first time.", "Getting started", "active_days", 1, 100)
	ach("tutorial-complete", "Tutorial Complete", "Finish five briefings.", "Getting started", "briefs", 5, 150)
	ach("time-to-play", "Time to Play", "Hit Time to Play and go play.", "Getting started", "time_to_play", 1, 100)
	ach("good-intel", "Good Intel", "Open your first guide, build or patch.", "Getting started", "views", 1, 100)
	ach("bookmarked", "Bookmarked", "Open a Toolkit or creator link.", "Getting started", "links", 1, 100)
	ach("keeper", "Keeper", "Save something to come back to.", "Getting started", "saves", 1, 100)
	ach("fan-club", "Fan Club", "Favorite a creator.", "Getting started", "favorites", 1, 100)
	ach("squad-up", "Squad Up", "Share AFKed with a friend.", "Getting started", "shares", 1, 250, "title:squad-leader")
	// Briefings.
	for _, t := range []struct {
		n, x     int
		id, name string
	}{{25, 250, "briefed", "Briefed"}, {100, 500, "well-informed", "Well Informed"}, {250, 1000, "never-out-of-the-loop", "Never Out of the Loop"}, {500, 2000, "intel-officer", "Intel Officer"}} {
		ach(t.id, t.name, fmt.Sprintf("Finish %d briefings.", t.n), "Briefings", "briefs", t.n, t.x)
	}
	for _, t := range []struct {
		n, x     int
		id, name string
	}{{10, 200, "ready-check", "Ready Check"}, {50, 500, "queue-popped", "Queue Popped"}, {200, 1500, "ready-player", "Ready, Player"}} {
		ach(t.id, t.name, fmt.Sprintf("Hit Time to Play %d times.", t.n), "Briefings", "time_to_play", t.n, t.x)
	}
	// Reading.
	ach("lore-accurate", "Lore Accurate", "Open 50 different guides.", "Knowledge", "guides", 50, 750, "title:lore-accurate")
	ach("walking-wiki", "Walking Wiki", "Open 250 different guides.", "Knowledge", "guides", 250, 2500)
	ach("patch-reader", "Patch Reader", "Read 10 patch notes or hotfixes.", "Knowledge", "view_patches", 10, 250)
	ach("patch-scholar", "Patch Scholar", "Read 50 patch notes or hotfixes.", "Knowledge", "view_patches", 50, 1000, "title:patch-scholar")
	ach("theorycrafter", "Theorycrafter", "Open 25 builds or loadouts.", "Knowledge", "view_builds", 25, 750, "title:theorycrafter")
	ach("min-maxer", "The Min-Maxer", "Open 100 builds or loadouts.", "Knowledge", "view_builds", 100, 2000)
	ach("first-build", "Blueprint Reader", "Open your first build or loadout.", "Knowledge", "view_builds", 1, 100)
	ach("meta-watcher", "Meta Watcher", "Check 10 meta or tier-list stories.", "Knowledge", "view_meta", 10, 300)
	ach("boss-rush", "Boss Rush", "Open 25 boss or raid guides.", "Knowledge", "view_boss", 25, 750)
	ach("first-pull", "First Pull", "Open your first boss or raid guide.", "Knowledge", "view_boss", 1, 100)
	ach("loot-goblin", "Loot Goblin", "Save 50 farming, build or gear guides.", "Knowledge", "save_gear", 50, 1500, "title:loot-goblin")
	ach("gold-sense", "Gold Sense", "Open 10 farming or money guides.", "Knowledge", "view_farm", 10, 300)
	ach("market-mover", "Market Mover", "Open 50 farming or money guides.", "Knowledge", "view_farm", 50, 1000)
	ach("factory-builder", "Factory Builder", "Open 20 base, factory or automation guides.", "Knowledge", "view_base", 20, 750)
	ach("architect", "Architect", "Open 5 base or build designs.", "Knowledge", "view_base", 5, 200)
	ach("decked-out", "Decked Out", "Open 25 decks.", "Knowledge", "view_decks", 25, 750)
	ach("shuffle-up", "Shuffle Up", "Open your first deck.", "Knowledge", "view_decks", 1, 100)
	ach("full-send", "Full Send", "Open 20 setups, tunes or settings guides.", "Knowledge", "view_setups", 20, 750)
	ach("dialed-in", "Dialed In", "Open your first setup or tune.", "Knowledge", "view_setups", 1, 100)
	ach("modder", "Load Order", "Open 10 mod guides or mod news.", "Knowledge", "view_mods", 10, 300)
	ach("cartographer", "Cartographer", "Open 15 map, route or lineup guides.", "Knowledge", "view_maps", 15, 500)
	ach("secret-finder", "Secret Finder", "Open 5 secrets or discoveries.", "Knowledge", "view_secrets", 5, 250)
	ach("easter-egg", "Egg Hunter", "Open 25 secrets or discoveries.", "Knowledge", "view_secrets", 25, 1000, "hidden")
	// Genres (by guides read in each genre).
	for _, g := range []struct{ tag, id, name, desc string }{
		{"shooter", "locked-and-loaded", "Locked and Loaded", "Open 25 guides for shooters."},
		{"rpg", "party-of-one", "Party of One", "Open 25 guides for RPGs."},
		{"strategy", "one-more-turn", "One More Turn", "Open 25 strategy guides."},
		{"racing", "pit-stop", "Pit Stop", "Open 15 racing guides."},
		{"sports", "season-ticket", "Season Ticket", "Open 15 sports guides."},
		{"sandbox", "block-by-block", "Block by Block", "Open 25 sandbox guides."},
		{"survival", "day-one-survivor", "Still Breathing", "Open 25 survival guides."},
		{"fighting", "perfect-parry", "Perfect Parry", "Open 20 fighting game guides."},
		{"card game", "card-sharp", "Card Sharp", "Open 15 card game guides."},
		{"puzzle", "big-brain", "Big Brain", "Open 10 puzzle game guides."},
		{"mmo", "server-first", "Server First", "Open 50 MMO guides."},
		{"moba", "lane-control", "Lane Control", "Open 25 MOBA guides."},
		{"roguelike", "one-more-run", "One More Run", "Open 15 roguelike guides."},
		{"horror", "lights-on", "Lights On", "Open 10 horror game guides."},
		{"simulation", "sim-city-planner", "Sim Specialist", "Open 15 simulation guides."},
		{"co-op", "duo-queue", "Duo Queue", "Open 25 co-op game guides."},
		{"battle royale", "final-circle", "Final Circle", "Open 25 battle royale guides."},
		{"story", "plot-armor", "Plot Armor", "Open 15 guides for story games."},
		{"indie", "hidden-gem", "Hidden Gem", "Open 10 indie game guides."},
		{"looter", "loot-pinata", "Loot Piñata", "Open 25 looter guides."},
	} {
		n := 25
		fmt.Sscanf(g.desc, "Open %d", &n)
		ach(g.id, g.name, g.desc, "Genres", "genre:"+g.tag, n, 500)
	}
	// Exploring games.
	for _, t := range []struct {
		n, x     int
		id, name string
	}{{3, 100, "tourist", "Tourist"}, {5, 100, "side-quest-enjoyer", "Side Quest Enjoyer"}, {8, 100, "variety-streamer", "Variety Streamer"}, {12, 100, "passport-stamped", "Passport Stamped"}, {16, 100, "every-game-one-legacy", "Every Game, One Legacy"}} {
		// Rule 3 (v0.71 P0.4): real playtime, not tile views. Genres of
		// games played 5+ minutes (launched_genres).
		ach(t.id, t.name, fmt.Sprintf("Play games in %d different genres.", t.n), "Passport", "launched_genres", t.n, t.x)
	}
	for _, t := range []struct {
		n, x     int
		id, name string
	}{{1, 100, "first-launch", "First Launch"}, {5, 300, "multi-classing", "Multi-Classing"}, {15, 1000, "backlog-buster", "Backlog Buster"}, {40, 2500, "library-card", "Library Card"}} {
		ach(t.id, t.name, fmt.Sprintf("Launch %d different games with AFKed running.", t.n), "Passport", "launched", t.n, t.x)
	}
	for _, g := range []struct{ tag, id, name string }{
		{"cozy", "cozy-gamer", "Cozy Gamer"}, {"shooter", "arsenal", "Arsenal"}, {"strategy", "grand-strategist", "Grand Strategist"},
		{"rpg", "character-select", "Character Select"}, {"survival", "base-camp", "Base Camp"}, {"racing", "garage", "The Garage"},
		{"fighting", "roster-complete", "Fight Night"}, {"card game", "collector", "Collector's Edition"},
	} {
		need := 5
		if g.tag != "cozy" {
			need = 3
		}
		word := map[string]string{"cozy": "cozy", "card game": "card", "rpg": "RPG"}[g.tag]
		if word == "" {
			word = g.tag
		}
		ach(g.id, g.name, fmt.Sprintf("Play %d different %s games.", need, word), "Passport", "launched_genre:"+g.tag, need, 100)
	}
	// Mastery.
	ach("bronze-age", "Bronze Age", "Reach Bronze mastery in any game.", "Mastery", "mastery_tiers", 1, 200)
	ach("mastery-5", "Specialist", "Earn 5 mastery tiers.", "Mastery", "mastery_tiers", 5, 500)
	ach("mastery-15", "Main Character", "Earn 15 mastery tiers.", "Mastery", "mastery_tiers", 15, 1500)
	ach("mastery-40", "Generalist", "Earn 40 mastery tiers.", "Mastery", "mastery_tiers", 40, 3000)
	ach("gold-standard", "Gold Standard", "Reach Gold mastery in any game.", "Mastery", "mastery_max", 3, 750)
	ach("platinum-plus", "Platinum Plus", "Reach Platinum mastery in any game.", "Mastery", "mastery_max", 4, 2000)
	ach("legendary-main", "Legendary Main", "Reach Legendary mastery in any game.", "Mastery", "mastery_max", 5, 5000)
	// Levels and prestige.
	for _, t := range []struct {
		n, x     int
		id, name string
	}{{5, 100, "level-5", "Rookie Numbers"}, {10, 200, "level-10", "Double Digits"}, {25, 500, "level-25", "Quarter Way"}, {50, 1000, "level-50", "Halfway There"}, {75, 2000, "level-75", "Endgame Content"}, {100, 5000, "final-boss", "Final Boss"}} {
		ach(t.id, t.name, fmt.Sprintf("Reach level %d.", t.n), "Progression", "level", t.n, t.x)
	}
	ach("new-game-plus", "New Game Plus", "Prestige for the first time.", "Progression", "prestiges", 1, 2500, "hidden")
	ach("prestige-5", "Five Stars", "Reach Prestige V.", "Progression", "prestiges", 5, 5000, "hidden")
	ach("eternal", "Eternal", "Reach Prestige IX.", "Progression", "prestiges", 9, 5000, "hidden")
	ach("inventory-full", "Inventory Full", "Unlock 25 cosmetics.", "Collection", "cosmetics", 25, 750)
	ach("fashion-week", "Drip Check", "Unlock 50 cosmetics.", "Collection", "cosmetics", 50, 1500)
	ach("wardrobe", "Walk-In Closet", "Unlock 75 cosmetics.", "Collection", "cosmetics", 75, 2500)
	ach("achievement-hunter", "Achievement Hunter", "Earn 25 achievements.", "Collection", "achievements", 25, 1000)
	ach("trophy-case", "Trophy Case", "Earn 50 achievements.", "Collection", "achievements", 50, 2000)
	ach("completionist", "The Completionist", "Earn 100 achievements.", "Collection", "achievements", 100, 5000, "title:completionist")
	// Days (calendar presence, never streaks).
	for _, t := range []struct {
		n, x     int
		id, name string
	}{{7, 200, "regular", "Regular"}, {30, 750, "familiar-face", "Familiar Face"}, {100, 2000, "part-of-the-squad", "Part of the Squad"}, {365, 5000, "year-of-gaming", "A Year of Gaming"}} {
		ach(t.id, t.name, fmt.Sprintf("Use AFKed on %d different days (any days, no streaks).", t.n), "Presence", "active_days", t.n, t.x)
	}
	ach("touch-grass", "Touch Grass", "Come back after a week away. Good for you.", "Presence", "away7", 1, 200, "title:touch-grass", "hidden")
	ach("afk-irl", "AFK IRL", "Come back after 30 days away. Welcome back.", "Presence", "away30", 1, 500, "hidden")
	// Social.
	ach("word-of-mouth", "Word of Mouth", "Share AFKed on 5 different days.", "Social", "shares", 5, 1000)
	ach("tastemaker", "Tastemaker", "Favorite 10 creators.", "Social", "favorites", 10, 500)
	ach("curator", "Curator", "Save 25 videos or guides.", "Social", "saves", 25, 750)
	ach("toolbelt", "Toolbelt", "Open 25 different Toolkit or creator links.", "Social", "links", 25, 500)
	// Build Lab.
	ach("built-different", "Built Different", "Save your first valid build in Build Lab.", "Build Lab", "builds_valid", 1, 200)
	ach("mad-scientist", "Mad Scientist", "Save 10 valid builds.", "Build Lab", "builds_valid", 10, 750)
	ach("master-architect", "Master Architect", "Save 50 valid builds.", "Build Lab", "builds_valid", 50, 2500)
	ach("copy-that", "Copy That", "Import a shared or creator build.", "Build Lab", "builds_imported", 1, 150)
	ach("make-it-yours", "Make It Yours", "Customize 5 imported builds.", "Build Lab", "builds_customized", 5, 500)
	ach("side-by-side", "Side by Side", "Compare 10 pairs of builds.", "Build Lab", "builds_compared", 10, 500)
	ach("sharing-is-caring", "Sharing Is Caring", "Share a build with a friend.", "Build Lab", "builds_shared", 1, 250)
	ach("lab-rat", "Lab Rat", "Use 5 different Build Lab tools.", "Build Lab", "build_tools", 5, 750)
	ach("master-of-the-lab", "Master of the Lab", "Use 15 different Build Lab tools.", "Build Lab", "build_tools", 15, 2500)
}

// AllAchievements in display order.
func AllAchievements() []Achievement { return achievementList }

// VisibleAchievements: what the Journey lists: every live achievement,
// and an archived one only if this player earned it.
func VisibleAchievements(s State) []Achievement {
	var out []Achievement
	for _, a := range achievementList {
		if _, got := s.Unlocked[a.ID]; a.Archived && !got {
			continue
		}
		out = append(out, a)
	}
	return out
}

// value: a counter's current value (some are derived).
func (s *State) value(counter string) int {
	switch counter {
	case "explored":
		return len(s.Explored)
	case "launched":
		return len(s.Launched)
	case "active_days":
		return s.ActiveDays
	case "level":
		if s.Prestige > 0 {
			return MaxLevel
		}
		return s.Level
	case "cosmetics":
		n := 0
		for id := range s.Unlocked {
			if len(id) > 4 && id[:4] != "ach:" {
				n++
			}
		}
		return n
	case "achievements":
		n := 0
		for id := range s.Unlocked {
			if len(id) > 4 && id[:4] == "ach:" {
				n++
			}
		}
		return n
	case "mastery_max":
		m := 0
		for _, x := range s.Mastery {
			if t := MasteryTier(x); t > m {
				m = t
			}
		}
		return m
	}
	return s.Counters[counter]
}

// Progress of an achievement: value and need.
func (s State) AchievementProgress(a Achievement) (int, int) {
	v := (&s).value(a.Counter)
	if v > a.Need {
		v = a.Need
	}
	return v, a.Need
}

// checkAchievements unlocks what's earned; achievement XP is granted
// without re-entering this check (no recursion), then checked once more
// for level/collection achievements the XP itself unlocked.
func (s *State) checkAchievements(res *Result, now time.Time) {
	for pass := 0; pass < 3; pass++ {
		got := false
		for _, a := range achievementList {
			if _, done := s.Unlocked[a.ID]; done || a.Archived {
				continue
			}
			if s.value(a.Counter) < a.Need {
				continue
			}
			s.Unlocked[a.ID] = now.Unix()
			res.Achievements = append(res.Achievements, a.ID)
			c := Celebration{Kind: "achievement", Title: a.Name, Detail: a.Desc, At: now.Unix()}
			if a.Reward != "" {
				if _, ok := s.Unlocked[a.Reward]; !ok {
					s.Unlocked[a.Reward] = now.Unix()
					res.Unlocked = append(res.Unlocked, a.Reward)
				}
				c.Reward = []string{a.Reward}
			}
			s.Pending = append(s.Pending, c)
			if a.XP > 0 {
				carry := s.Carry
				paid := s.grant(a.XP, "", false, now, res)
				res.Bonus += paid + (s.Carry - carry) // what was awarded (capped), paid or queued
				if paid > 0 {
					s.remember(Gain{Kind: "achievement", XP: paid, At: now.Unix(), Note: a.Name})
				}
			}
			got = true
		}
		if !got {
			return
		}
	}
}

// launchGenres: a real launch (5+ minutes) counts its game's genres once
// per game (launched_genre:<g>) and each new genre once (launched_genres).
func (s *State) launchGenres(game string, genres []string) {
	if game == "" {
		return
	}
	for _, g := range genres {
		k := "lg:" + g + ":" + game
		if _, ok := s.Seen[k]; ok {
			continue
		}
		s.Seen[k] = 1
		s.Counters["launched_genre:"+g]++
		if s.Counters["launched_genre:"+g] == 1 {
			s.Counters["launched_genres"]++
		}
	}
}

// Explore records a game's genres once (analytics only since rule 3).
func (s *State) ExploreGenres(game string, genres []string) {
	s.norm()
	for _, g := range genres {
		k := "eg:" + g + ":" + game
		if _, ok := s.Seen[k]; ok {
			continue
		}
		s.Seen[k] = 1
		s.Counters["explored_genre:"+g]++
	}
}

// NormalizeGenres maps catalog tags to achievement genres ("farming",
// "life sim" → cozy; "card" → card game; "action rpg" → rpg).
func NormalizeGenres(tags []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(g string) {
		if !seen[g] {
			seen[g] = true
			out = append(out, g)
		}
	}
	for _, t := range tags {
		add(t)
		switch t {
		case "farming", "life sim", "cozy", "creature collector":
			add("cozy")
		case "card":
			add("card game")
		case "action rpg", "mmo":
			add("rpg")
		case "fps", "tactical", "hero":
			add("shooter")
		case "rts", "turn-based", "management":
			add("strategy")
		case "driving", "motorsport":
			add("racing")
		case "crafting", "building":
			add("sandbox")
		}
	}
	if seen["co-op"] && seen["indie"] {
		add("cozy")
	}
	return out
}
