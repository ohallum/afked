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
	// The redesign (founder handoff "The Tavern UI/UX Redesign",
	// 2026-12-14): artwork and words per theme, one layout for all.
	HeaderArt  string            // bundled artwork behind the title ("" = the Side Quests sky)
	GameArts   map[GameID]string // a game's card artwork (defaults in GameArt)
	PlayLabels map[GameID]string // "Play Trivia" (default "Play")
	GameTitle  string            // the games section ("Tavern Games")
	GameIntro  string            // one line under it
}

// GameArt: a game's card artwork in this theme.
func (t Theme) GameArt(g GameID) string {
	if a := t.GameArts[g]; a != "" {
		return a
	}
	return map[GameID]string{Fire: "card-fire", Aim: "card-aim", Loot: "card-loot", Flight: "card-trivia", NPC: "card-trivia"}[g]
}

// PlayLabel: a game card's button.
func (t Theme) PlayLabel(g GameID) string {
	if l := t.PlayLabels[g]; l != "" {
		return l
	}
	return "Play"
}

// Header: the theme's header artwork.
func (t Theme) Header() string {
	if t.HeaderArt != "" {
		return t.HeaderArt
	}
	return "sidequests-header"
}

// GamesTitle: the games section's heading.
func (t Theme) GamesTitle() string {
	if t.GameTitle != "" {
		return t.GameTitle
	}
	return "Games"
}

// Universal is Side Quests for every game.
var Universal = Theme{
	Name: "Side Quests", Tagline: "Your game is loading. Your XP doesn't have to.", Icon: "controller",
	Games:     []GameID{Fire, Aim, Loot, Flight},
	DailyName: "The Daily Sweat", DailyNew: "One challenge a day, the same for everyone.",
	GameIntro: "Quick games while you wait.",
	Complete:  []string{"Run complete."},
}

// Tavern is World of Warcraft Forever's Side Quests.
var Tavern = Theme{
	ID: "tavern", GameKeys: []string{"bnet-wow@forever"},
	Name: "The Tavern", Tagline: "Where adventurers go AFK.", Icon: "tankard",
	Welcome: []string{"Come in, adventurer. Stay awhile.", "Your raid can wait.", "No repair bills here.", "You've earned a hearthstone break.", "Welcome back, weary adventurer."},
	Games:   []GameID{Flight, Fire},
	GameLines: map[GameID]string{
		Flight: "Think you know Azeroth? Prove it. NPCs, bosses, zones and more.",
	},
	DailyName: "Today's Tavern Quest", DailyNew: "A new quest awaits, adventurer.",
	HeaderArt: "tavern-header", GameTitle: "Tavern Games", GameIntro: "Quick games, real rewards.",
	PlayLabels: map[GameID]string{Flight: "Play Trivia", Fire: "Play Challenge"},
	BoardName:  "Hall of Legends", Exit: "Back to Azeroth",
	Accent: 0xC9A227, Accent2: 0xE0A84A, // antique gold, amber
	Right:    []string{"Well played, adventurer.", "That's some serious lore knowledge.", "Critical hit.", "The Loremaster approves.", "Knowledge is your legendary weapon."},
	Wrong:    []string{"Too much Dwarven Ale?", "Even Murlocs knew that one.", "You stood in the fire again, didn't you?", "Skill issue, adventurer.", "Your raid leader is disappointed.", "Perhaps consult the quest log."},
	Perfect:  []string{"Certified No-Lifer.", "Legendary performance.", "Azeroth salutes you.", "You clearly haven't touched grass since 2004."},
	Complete: []string{"Quest complete.", "Rested XP earned.", "Another tale for the Tavern."},
}

// Themes: every theme, the universal one first. The Tavern is archived
// (v0.95.1, roadmap step 3): not listed, so WoW Forever has no Side Quests
// tab and no Tavern quest; its code stays on the archive/tavern branch.
var Themes = []Theme{Universal}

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
