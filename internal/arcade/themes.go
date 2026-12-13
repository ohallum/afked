package arcade

// Side Quests themes (founder handoff "AFKed.ai — The Tavern",
// 2026-12-13): one set of mini-games and one engine, presented per game.
// The universal feature is Side Quests; World of Warcraft Forever gets The
// Tavern. A theme only names things, picks which games it shows, colours
// them and gives them their lines, so The Barracks or The Nexus later is a
// new entry here, not new code.

// Theme is one game's Side Quests.
type Theme struct {
	ID       string   // "" universal, "tavern"
	GameKeys []string // the games it belongs to ("" = every game)
	Name     string   // "The Tavern"
	Tagline  string   // "Where adventurers go AFK."
	Welcome  []string // a line under the tagline, one a day
	Icon     string   // "controller" or "tankard"
	Games    []GameID
	// Names and taglines that read better in this theme.
	GameNames, GameLines map[GameID]string
	DailyName, DailyNew  string // "Today's Tavern Quest", "A new quest awaits, adventurer."
	BoardName            string // "Hall of Legends"
	Exit                 string // "Back to Azeroth" ("" = none)
	Accent, Accent2      uint32 // 0 = AFKed purple
	// Lines for answers and results (handoff §9: sparing humor).
	Right, Wrong, Perfect, Complete []string
}

// Universal is Side Quests for every game.
var Universal = Theme{
	Name: "Side Quests", Tagline: "Your game is loading. Your XP doesn't have to.", Icon: "controller",
	Games:     []GameID{Fire, Aim, Loot, NPC, Flight},
	DailyName: "The Daily Sweat", DailyNew: "One challenge a day, the same for everyone.",
	Complete: []string{"Run complete."},
}

// Tavern is World of Warcraft Forever's Side Quests.
var Tavern = Theme{
	ID: "tavern", GameKeys: []string{"bnet-wow@forever"},
	Name: "The Tavern", Tagline: "Where adventurers go AFK.", Icon: "tankard",
	Welcome: []string{"Come in, adventurer. Stay awhile.", "Your raid can wait.", "No repair bills here.", "You've earned a hearthstone break.", "Welcome back, weary adventurer."},
	Games:   []GameID{Flight, NPC, Fire},
	GameLines: map[GameID]string{
		Flight: "Think you know Azeroth? Prove it.",
		NPC:    "You've seen them a thousand times.",
	},
	DailyName: "Today's Tavern Quest", DailyNew: "A new quest awaits, adventurer.",
	BoardName: "Hall of Legends", Exit: "Back to Azeroth",
	Accent: 0xC9A227, Accent2: 0xE0A84A, // antique gold, amber
	Right:    []string{"Well played, adventurer.", "That's some serious lore knowledge.", "Critical hit.", "The Loremaster approves.", "Knowledge is your legendary weapon."},
	Wrong:    []string{"Too much Dwarven Ale?", "Even Murlocs knew that one.", "You stood in the fire again, didn't you?", "Skill issue, adventurer.", "Your raid leader is disappointed.", "Perhaps consult the quest log."},
	Perfect:  []string{"Certified No-Lifer.", "Legendary performance.", "Azeroth salutes you.", "You clearly haven't touched grass since 2004."},
	Complete: []string{"Quest complete.", "Rested XP earned.", "Another tale for the Tavern."},
}

// Themes: every theme, the universal one first.
var Themes = []Theme{Universal, Tavern}

// ThemeFor: the theme for a game key (the universal one when it has none).
func ThemeFor(gameKey string) Theme {
	for _, t := range Themes[1:] {
		for _, k := range t.GameKeys {
			if k == gameKey {
				return t
			}
		}
	}
	return Universal
}

// ThemeByID: a theme by its ID.
func ThemeByID(id string) Theme {
	for _, t := range Themes {
		if t.ID == id {
			return t
		}
	}
	return Universal
}

// Has: whether the theme shows a game.
func (t Theme) Has(g GameID) bool {
	for _, x := range t.Games {
		if x == g {
			return true
		}
	}
	return false
}

// GameName: the game's name in this theme.
func (t Theme) GameName(g GameID) string {
	if n := t.GameNames[g]; n != "" {
		return n
	}
	return InfoOf(g).Name
}

// GameLine: the game's tagline in this theme.
func (t Theme) GameLine(g GameID) string {
	if n := t.GameLines[g]; n != "" {
		return n
	}
	return InfoOf(g).Tagline
}

// Line picks one of a list by a number (deterministic, so a screen
// doesn't flicker between lines from frame to frame).
func Line(lines []string, n int) string {
	if len(lines) == 0 {
		return ""
	}
	if n < 0 {
		n = -n
	}
	return lines[n%len(lines)]
}
