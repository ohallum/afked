package buildlab

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Tool is one Build Lab tool: its fields, validation and results. Data
// comes only from permitted sources or from what the player types; each
// tool says where its numbers come from (Provenance).
type Tool struct {
	ID          string
	Name        string
	Desc        string
	Icon        string // icon key for the layout
	DataVersion string
	Provenance  string
	// Applies: whether the tool fits a game (key, catalog tags, the kinds
	// of the game's intelligence topics).
	Applies func(game string, tags, kinds []string) bool
	Fields  func(game string, c Config) []Field
	// Validate: incomplete / valid / incompatible, with reasons.
	Validate func(game string, c Config) (string, []string)
	Results  func(game string, c Config) []Result
	// Pending: the tool is built but its game data isn't permitted yet.
	Pending string
}

// Field is one input.
type Field struct {
	ID, Label, Kind string // kind: text | number | choice
	Options         []string
	Hint, Unit      string
	Required        bool
	Group           string
	Min, Max        float64
}

// Result is one computed output.
type Result struct {
	Label, Value string
	Emph         bool
}

// Tools: every tool by ID.
var Tools = map[string]*Tool{}

// ToolOrder: display order.
var ToolOrder []string

func register(t *Tool) {
	Tools[t.ID] = t
	ToolOrder = append(ToolOrder, t.ID)
}

// For: the tools that fit a game, in order (pending ones included, marked).
func For(game string, tags, kinds []string) []*Tool {
	var out []*Tool
	for _, id := range ToolOrder {
		t := Tools[id]
		if t.Applies(game, tags, kinds) {
			out = append(out, t)
		}
	}
	return out
}

func has(xs []string, want ...string) bool {
	for _, x := range xs {
		for _, w := range want {
			if x == w {
				return true
			}
		}
	}
	return false
}

func num(c Config, k string) (float64, bool) {
	v := strings.TrimSpace(strings.ReplaceAll(c[k], ",", ""))
	if v == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func fmtNum(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return commaInt(int64(f))
	}
	return strconv.FormatFloat(f, 'f', 2, 64)
}

func commaInt(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// numbersValid: every number field parses and is in range; required ones
// are present.
func numbersValid(fs []Field, c Config) (string, []string) {
	var notes []string
	missing := false
	for _, f := range fs {
		if f.Kind == "multi" {
			n := 0
			for i := 1; i <= int(f.Max); i++ {
				v := c[fmt.Sprintf("%s.%d", f.ID, i)]
				if v != "" {
					n++
					if !has(f.Options, v) {
						notes = append(notes, v+" isn't one of the options")
					}
				}
			}
			if f.Required && n < int(f.Max) {
				missing = true
			}
			continue
		}
		v := strings.TrimSpace(c[f.ID])
		if v == "" {
			if f.Required {
				missing = true
			}
			continue
		}
		if f.Kind == "number" {
			x, ok := num(c, f.ID)
			if !ok {
				notes = append(notes, f.Label+" must be a number")
				continue
			}
			if (f.Min != 0 || f.Max != 0) && (x < f.Min || (f.Max > 0 && x > f.Max)) {
				notes = append(notes, fmt.Sprintf("%s must be between %s and %s", f.Label, fmtNum(f.Min), fmtNum(f.Max)))
			}
		}
		if f.Kind == "choice" && len(f.Options) > 0 && !has(f.Options, v) {
			notes = append(notes, f.Label+": pick one of the options")
		}
	}
	switch {
	case len(notes) > 0:
		return Incompatible, notes
	case missing:
		return Incomplete, []string{"Fill in the required fields to finish this build."}
	}
	return Valid, nil
}

func init() {
	// 1. Loadout builder: any game whose players care about loadouts
	// (the game's profile has a loadout topic). The player (or a permitted
	// published guide) supplies every part; AFKed never invents one.
	register(&Tool{
		ID: "loadout", Name: "Loadout Builder", Icon: "loadout", DataVersion: "1",
		Desc:       "Put together a complete loadout: weapon, attachments, perks and equipment. Save it, compare it, send it to your squad.",
		Provenance: "Your own choices, or a loadout a permitted guide published (credited).",
		Applies:    func(g string, tags, kinds []string) bool { return has(kinds, "loadout") },
		Fields: func(g string, c Config) []Field {
			fs := []Field{{ID: "weapon", Label: "Weapon", Kind: "text", Required: true, Group: "Primary"}}
			// The Gunsmith's slots (founder, 2026-12-12); builds saved before
			// keep their numbered attachments.
			for _, sl := range GunsmithSlots {
				fs = append(fs, Field{ID: "gs." + sl, Label: sl, Kind: "text", Group: "Attachments"})
			}
			for i := 1; i <= 8; i++ {
				if id := fmt.Sprintf("att.%d", i); strings.TrimSpace(c[id]) != "" {
					fs = append(fs, Field{ID: id, Label: fmt.Sprintf("Attachment %d", i), Kind: "text", Group: "Attachments"})
				}
			}
			fs = append(fs,
				Field{ID: "secondary", Label: "Secondary", Kind: "text", Group: "Loadout"},
				Field{ID: "perks", Label: "Perks", Kind: "text", Group: "Loadout", Hint: "Comma separated"},
				Field{ID: "lethal", Label: "Lethal", Kind: "text", Group: "Loadout"},
				Field{ID: "tactical", Label: "Tactical", Kind: "text", Group: "Loadout"},
				Field{ID: "range", Label: "Range you play it at", Kind: "choice", Options: []string{"Close", "Mid", "Long", "Any"}, Group: "Loadout"},
				Field{ID: "why", Label: "Why it works", Kind: "text", Group: "Loadout"})
			return fs
		},
		Validate: func(g string, c Config) (string, []string) {
			st, notes := numbersValid(Tools["loadout"].Fields(g, c), c)
			n := attachments(c)
			if st == Valid && n == 0 {
				return Incomplete, []string{"Add at least one attachment."}
			}
			if n > GunsmithLimit {
				notes = append(notes, fmt.Sprintf("More than %d attachments needs a wildcard (Gunfighter in Black Ops).", GunsmithLimit))
			}
			return st, notes
		},
		Results: func(g string, c Config) []Result {
			n := attachments(c)
			rs := []Result{{Label: "Attachments", Value: fmt.Sprint(n), Emph: true}}
			if n > 0 || strings.TrimSpace(c["weapon"]) != "" {
				// What the attachments suit, apart from the range you said you
				// play (audit 2026-12-14 v0.81.1: the two read as duplicates).
				r := LoadoutRange(c["weapon"], "", GunsmithOf(c))
				rs = append(rs, Result{Label: "Attachments suit", Value: r.Range})
			}
			return rs
		},
	})

	// 2. Time-to-kill calculator: pure arithmetic from numbers the player
	// enters (damage, fire rate, health). No game stats are bundled.
	register(&Tool{
		ID: "ttk", Name: "TTK Calculator", Icon: "ttk", DataVersion: "1",
		Desc:       "Shots to kill and time to kill from damage, fire rate and health. Enter the numbers from your game's stats screen or the patch notes.",
		Provenance: "Arithmetic on the numbers you enter.",
		Applies: func(g string, tags, kinds []string) bool {
			return has(tags, "shooter", "fps", "battle royale", "tactical", "hero", "extraction")
		},
		Fields: func(g string, c Config) []Field {
			return []Field{
				{ID: "weapon", Label: "Weapon", Kind: "text", Group: "Weapon"},
				{ID: "dmg", Label: "Body damage", Kind: "number", Required: true, Min: 0.01, Max: 100000, Group: "Weapon"},
				{ID: "head", Label: "Headshot multiplier", Kind: "number", Min: 1, Max: 10, Hint: "e.g. 1.5", Group: "Weapon"},
				{ID: "rpm", Label: "Fire rate", Kind: "number", Unit: "RPM", Required: true, Min: 1, Max: 6000, Group: "Weapon"},
				{ID: "hp", Label: "Target health", Kind: "number", Required: true, Min: 1, Max: 1000000, Hint: "Include armor/shields if they add health", Group: "Target"},
				{ID: "heads", Label: "Headshots", Kind: "number", Unit: "%", Min: 0, Max: 100, Group: "Target"},
				{ID: "acc", Label: "Accuracy", Kind: "number", Unit: "%", Min: 1, Max: 100, Hint: "100 = every shot hits", Group: "Target"},
				{ID: "delay", Label: "First-shot delay", Kind: "number", Unit: "ms", Min: 0, Max: 5000, Group: "Target"},
			}
		},
		Validate: func(g string, c Config) (string, []string) { return numbersValid(Tools["ttk"].Fields(g, c), c) },
		Results:  ttkResults,
	})

	// 3. OSRS XP calculator: the game's published level formula.
	register(&Tool{
		ID: "osrs-xp", Name: "Skill XP Planner", Icon: "xp", DataVersion: "osrs-formula",
		Desc:       "How much XP to your target level, and how many actions or hours at your rate.",
		Provenance: "RuneScape's level formula (floor of the sum of l + 300·2^(l/7), divided by 4).",
		Applies:    func(g string, tags, kinds []string) bool { return g == "jagex-osrs" },
		Fields: func(g string, c Config) []Field {
			return []Field{
				{ID: "skill", Label: "Skill", Kind: "choice", Options: osrsSkills, Group: "Goal"},
				{ID: "cur", Label: "Current level or XP", Kind: "number", Required: true, Min: 0, Max: 200000000, Hint: "1–99 for a level, more for XP", Group: "Goal"},
				{ID: "target", Label: "Target level", Kind: "number", Required: true, Min: 2, Max: 99, Group: "Goal"},
				{ID: "per", Label: "XP per action", Kind: "number", Min: 0.1, Max: 1000000, Group: "Method"},
				{ID: "rate", Label: "XP per hour", Kind: "number", Min: 1, Max: 10000000, Group: "Method"},
				{ID: "method", Label: "Method", Kind: "text", Group: "Method"},
			}
		},
		Validate: func(g string, c Config) (string, []string) { return numbersValid(Tools["osrs-xp"].Fields(g, c), c) },
		Results:  osrsResults,
	})

	// 4. Production ratios: machines needed for a target rate (Factorio,
	// Satisfactory and other factory games). The player enters the recipe.
	register(&Tool{
		ID: "ratio", Name: "Production Ratio Calculator", Icon: "ratio", DataVersion: "1",
		Desc:       "Machines needed for a target output, from a recipe's output, craft time and machine speed.",
		Provenance: "Arithmetic on the recipe numbers you enter (from the game's own recipe screen).",
		Applies: func(g string, tags, kinds []string) bool {
			return has(kinds, "base") && has(tags, "building", "crafting", "sandbox", "strategy")
		},
		Fields: func(g string, c Config) []Field {
			return []Field{
				{ID: "item", Label: "Item", Kind: "text", Group: "Recipe"},
				{ID: "out", Label: "Output per craft", Kind: "number", Required: true, Min: 0.0001, Max: 100000, Group: "Recipe"},
				{ID: "time", Label: "Craft time", Kind: "number", Unit: "s", Required: true, Min: 0.0001, Max: 100000, Group: "Recipe"},
				{ID: "speed", Label: "Machine speed", Kind: "number", Unit: "×", Min: 0.01, Max: 1000, Hint: "1 = base speed (clock or modules)", Group: "Recipe"},
				{ID: "target", Label: "Target rate", Kind: "number", Unit: "/min", Required: true, Min: 0.0001, Max: 10000000, Group: "Goal"},
				{ID: "in", Label: "Input per craft", Kind: "number", Min: 0, Max: 100000, Group: "Inputs", Hint: "Main ingredient"},
			}
		},
		Validate: func(g string, c Config) (string, []string) { return numbersValid(Tools["ratio"].Fields(g, c), c) },
		Results:  ratioResults,
	})

	// 5. Crop profit: per-day profit from numbers the player enters.
	register(&Tool{
		ID: "crop", Name: "Crop Profit Planner", Icon: "crop", DataVersion: "1",
		Desc:       "Profit per day for a crop over the days you have left, including regrowth.",
		Provenance: "Arithmetic on the prices and growth times you enter.",
		Applies:    func(g string, tags, kinds []string) bool { return has(tags, "farming", "life sim") },
		Fields: func(g string, c Config) []Field {
			return []Field{
				{ID: "crop", Label: "Crop", Kind: "text", Group: "Crop"},
				{ID: "seed", Label: "Seed cost", Kind: "number", Required: true, Min: 0, Max: 1e9, Group: "Crop"},
				{ID: "price", Label: "Sell price per harvest", Kind: "number", Required: true, Min: 0, Max: 1e9, Group: "Crop"},
				{ID: "grow", Label: "Days to grow", Kind: "number", Required: true, Min: 1, Max: 1000, Group: "Crop"},
				{ID: "regrow", Label: "Days to regrow", Kind: "number", Min: 0, Max: 1000, Hint: "0 = single harvest", Group: "Crop"},
				{ID: "days", Label: "Days left", Kind: "number", Required: true, Min: 1, Max: 1000, Group: "Season"},
				{ID: "plots", Label: "Plots", Kind: "number", Min: 1, Max: 100000, Group: "Season"},
			}
		},
		Validate: func(g string, c Config) (string, []string) { return numbersValid(Tools["crop"].Fields(g, c), c) },
		Results:  cropResults,
	})

	// 6. Team comp planner (VALORANT): roles from the public agent roster.
	register(&Tool{
		ID: "comp-valorant", Name: "Team Comp Planner", Icon: "comp", DataVersion: "roster-2026-12",
		Desc:       "Five agents, role balance at a glance, notes per map. Share the comp with your five-stack.",
		Provenance: "VALORANT's public agent roster and roles (names only; no Riot art).",
		Applies:    func(g string, tags, kinds []string) bool { return g == "riot-valorant" },
		Fields: func(g string, c Config) []Field {
			opts := append([]string{}, valorantAgents...)
			return []Field{
				{ID: "map", Label: "Map", Kind: "choice", Options: valorantMaps, Group: "Plan"},
				// "multi": up to Max picks stored as agent.1…agent.5.
				{ID: "agent", Label: "Pick five agents", Kind: "multi", Options: opts, Max: 5, Required: true, Group: "Team"},
				{ID: "plan", Label: "Plan", Kind: "text", Group: "Plan"},
			}
		},
		Validate: func(g string, c Config) (string, []string) {
			st, notes := numbersValid(Tools["comp-valorant"].Fields(g, c), c)
			seen := map[string]bool{}
			for i := 1; i <= 5; i++ {
				a := c[fmt.Sprintf("agent.%d", i)]
				if a != "" && seen[a] {
					return Incompatible, []string{a + " is picked twice (each agent once per team)"}
				}
				seen[a] = true
			}
			return st, notes
		},
		Results: compResults,
	})

	// 7. WoW talent calculator: the rules engine is built and tested; real
	// talent data needs a permitted source (founder decision pending).
	register(&Tool{
		ID: "wow-talents", Name: "Talent Calculator", Icon: "talents", DataVersion: "pending",
		Desc:       "Spend talent points tree by tree with every rule enforced: ranks, tiers, prerequisites and your level's budget.",
		Provenance: "Needs permitted talent data for each edition (Retail uses Blizzard's Game Data API; Classic-era and Forever have no permitted source yet).",
		// Retail uses the live calculator once Blizzard data is loaded.
		Applies: func(g string, tags, kinds []string) bool {
			return strings.HasPrefix(g, "bnet-wow") && !(g == RetailGame && Retail() != nil) && !(g == ForeverKey && Classic() != nil)
		},
		Fields: func(g string, c Config) []Field {
			return []Field{{ID: "class", Label: "Class", Kind: "text", Group: "Character"}, {ID: "spec", Label: "Spec", Kind: "text", Group: "Character"}, {ID: "level", Label: "Level", Kind: "number", Min: 10, Max: 80, Group: "Character"}, {ID: "talents", Label: "Talent string", Kind: "text", Group: "Talents", Hint: "The in-game talent export string"}, {ID: "purpose", Label: "Purpose", Kind: "choice", Options: []string{"Leveling", "Farming", "Raiding", "Dungeons", "PvP"}, Group: "Character"}}
		},
		Validate: func(g string, c Config) (string, []string) {
			if strings.TrimSpace(c["talents"]) == "" {
				return Incomplete, []string{"Paste your talent string to keep it with this build."}
			}
			return Valid, []string{"Saved as text: the interactive tree opens once talent data is permitted."}
		},
		Results: func(g string, c Config) []Result { return nil },
		Pending: "The interactive talent tree is ready but waiting for permitted talent data. Until then you can save, compare and share talent strings with notes.",
	})

	// 8. Build sheet: any game. Named slots the player fills (gear, skills,
	// cards, setups) to keep and share a build for games without a
	// dedicated tool yet.
	register(&Tool{
		ID: "sheet", Name: "Build Sheet", Icon: "sheet", DataVersion: "1",
		Desc:       "A clean, shareable sheet for any build: label each part and fill it in.",
		Provenance: "Your own notes.",
		Applies:    func(g string, tags, kinds []string) bool { return true },
		Fields: func(g string, c Config) []Field {
			fs := []Field{{ID: "role", Label: "Role / class / character", Kind: "text", Group: "Build"}, {ID: "purpose", Label: "For", Kind: "text", Group: "Build", Hint: "Leveling, ranked, boss, farming…"}}
			for i := 1; i <= 10; i++ {
				fs = append(fs, Field{ID: fmt.Sprintf("k.%d", i), Label: fmt.Sprintf("Part %d", i), Kind: "text", Group: "Parts", Hint: "e.g. Helmet, Skill 1, Card"},
					Field{ID: fmt.Sprintf("v.%d", i), Label: fmt.Sprintf("Choice %d", i), Kind: "text", Group: "Parts"})
			}
			return fs
		},
		Validate: func(g string, c Config) (string, []string) {
			for i := 1; i <= 10; i++ {
				if strings.TrimSpace(c[fmt.Sprintf("v.%d", i)]) != "" {
					return Valid, nil
				}
			}
			return Incomplete, []string{"Fill in at least one part."}
		},
		Results: func(g string, c Config) []Result {
			n := 0
			for i := 1; i <= 10; i++ {
				if strings.TrimSpace(c[fmt.Sprintf("v.%d", i)]) != "" {
					n++
				}
			}
			return []Result{{Label: "Parts", Value: fmt.Sprint(n), Emph: true}}
		},
	})
}

func ttkResults(g string, c Config) []Result {
	dmg, ok1 := num(c, "dmg")
	rpm, ok2 := num(c, "rpm")
	hp, ok3 := num(c, "hp")
	if !(ok1 && ok2 && ok3) || dmg <= 0 || rpm <= 0 || hp <= 0 {
		return nil
	}
	mult, ok := num(c, "head")
	if !ok || mult < 1 {
		mult = 1
	}
	hs, _ := num(c, "heads")
	acc, ok := num(c, "acc")
	if !ok || acc <= 0 {
		acc = 100
	}
	delay, _ := num(c, "delay")
	per := dmg * (1 + (mult-1)*hs/100) // average damage per hit
	stkBody := math.Ceil(hp / dmg)
	stkAvg := math.Ceil(hp / per)
	interval := 60000 / rpm
	// Body TTK is every shot landing; only "your mix" uses your accuracy
	// (audit 2026-12-14 v0.81.1: the body value moved with accuracy).
	ttk := func(shots, accuracy float64) float64 { return (shots-1)*interval/(accuracy/100) + delay }
	return []Result{
		{Label: "Shots to kill (body)", Value: fmtNum(stkBody)},
		{Label: "Shots to kill (your headshot mix)", Value: fmtNum(stkAvg), Emph: true},
		{Label: "TTK (body, every shot hits)", Value: fmtNum(math.Round(ttk(stkBody, 100))) + " ms"},
		{Label: "TTK (your mix and accuracy)", Value: fmtNum(math.Round(ttk(stkAvg, acc))) + " ms", Emph: true},
		{Label: "Time between shots", Value: fmtNum(math.Round(interval)) + " ms"},
	}
}

// OSRSXP: experience for a level (RuneScape's published formula).
func OSRSXP(level int) int {
	total := 0.0
	for l := 1; l < level; l++ {
		total += math.Floor(float64(l) + 300*math.Pow(2, float64(l)/7))
	}
	return int(math.Floor(total / 4))
}

// OSRSLevel: the level for an XP amount (1–99).
func OSRSLevel(xp int) int {
	l := 1
	for l < 99 && OSRSXP(l+1) <= xp {
		l++
	}
	return l
}

var osrsSkills = []string{"Attack", "Strength", "Defence", "Ranged", "Prayer", "Magic", "Runecraft", "Construction", "Hitpoints", "Agility", "Herblore", "Thieving", "Crafting", "Fletching", "Slayer", "Hunter", "Mining", "Smithing", "Fishing", "Cooking", "Firemaking", "Woodcutting", "Farming", "Sailing"}

func osrsResults(g string, c Config) []Result {
	cur, ok1 := num(c, "cur")
	tgt, ok2 := num(c, "target")
	if !ok1 || !ok2 {
		return nil
	}
	curXP := int(cur)
	if cur >= 1 && cur <= 99 && cur == math.Trunc(cur) {
		curXP = OSRSXP(int(cur))
	}
	need := OSRSXP(int(tgt)) - curXP
	if need < 0 {
		need = 0
	}
	out := []Result{{Label: "Current level", Value: fmt.Sprint(OSRSLevel(curXP))}, {Label: fmt.Sprintf("XP to level %d", int(tgt)), Value: commaInt(int64(need)), Emph: true}}
	if per, ok := num(c, "per"); ok && per > 0 {
		out = append(out, Result{Label: "Actions", Value: commaInt(int64(math.Ceil(float64(need) / per)))})
	}
	if rate, ok := num(c, "rate"); ok && rate > 0 {
		h := float64(need) / rate
		out = append(out, Result{Label: "Hours at your rate", Value: strconv.FormatFloat(h, 'f', 1, 64), Emph: true})
	}
	return out
}

func ratioResults(g string, c Config) []Result {
	out, ok1 := num(c, "out")
	t, ok2 := num(c, "time")
	tgt, ok3 := num(c, "target")
	if !(ok1 && ok2 && ok3) || out <= 0 || t <= 0 {
		return nil
	}
	speed, ok := num(c, "speed")
	if !ok || speed <= 0 {
		speed = 1
	}
	perMachine := out / t * speed * 60 // per minute
	machines := tgt / perMachine
	res := []Result{
		{Label: "One machine makes", Value: strconv.FormatFloat(perMachine, 'f', 2, 64) + " /min"},
		{Label: "Machines needed (exact)", Value: strconv.FormatFloat(machines, 'f', 2, 64)},
		{Label: "Machines to build", Value: fmtNum(math.Ceil(machines - 1e-9)), Emph: true},
	}
	if in, ok := num(c, "in"); ok && in > 0 {
		res = append(res, Result{Label: "Main input needed", Value: strconv.FormatFloat(tgt/out*in, 'f', 2, 64) + " /min"})
	}
	return res
}

func cropResults(g string, c Config) []Result {
	seed, _ := num(c, "seed")
	price, ok1 := num(c, "price")
	grow, ok2 := num(c, "grow")
	days, ok3 := num(c, "days")
	if !(ok1 && ok2 && ok3) || grow <= 0 || days <= 0 {
		return nil
	}
	regrow, _ := num(c, "regrow")
	plots, ok := num(c, "plots")
	if !ok || plots < 1 {
		plots = 1
	}
	harvests := 0.0
	cost := 0.0
	if regrow > 0 {
		if days >= grow {
			harvests = 1 + math.Floor((days-grow)/regrow)
		}
		cost = seed
	} else {
		harvests = math.Floor(days / grow)
		cost = seed * harvests
	}
	profit := (harvests*price - cost) * plots
	perDay := profit / days
	return []Result{
		{Label: "Harvests", Value: fmtNum(harvests)},
		{Label: "Profit", Value: fmtNum(math.Round(profit)), Emph: true},
		{Label: "Per day", Value: fmtNum(math.Round(perDay*100) / 100), Emph: true},
	}
}

// VALORANT roster and roles (public, names only), as of December 2026.
var valorantRoles = map[string]string{
	"Jett": "Duelist", "Raze": "Duelist", "Reyna": "Duelist", "Phoenix": "Duelist", "Neon": "Duelist", "Yoru": "Duelist", "Iso": "Duelist", "Waylay": "Duelist",
	"Sova": "Initiator", "Breach": "Initiator", "Skye": "Initiator", "KAY/O": "Initiator", "Fade": "Initiator", "Gekko": "Initiator", "Tejo": "Initiator",
	"Brimstone": "Controller", "Omen": "Controller", "Viper": "Controller", "Astra": "Controller", "Harbor": "Controller", "Clove": "Controller",
	"Sage": "Sentinel", "Cypher": "Sentinel", "Killjoy": "Sentinel", "Chamber": "Sentinel", "Deadlock": "Sentinel", "Vyse": "Sentinel",
}

var valorantAgents = func() []string {
	var out []string
	for _, role := range []string{"Duelist", "Initiator", "Controller", "Sentinel"} {
		for _, a := range []string{"Jett", "Raze", "Reyna", "Phoenix", "Neon", "Yoru", "Iso", "Waylay", "Sova", "Breach", "Skye", "KAY/O", "Fade", "Gekko", "Tejo", "Brimstone", "Omen", "Viper", "Astra", "Harbor", "Clove", "Sage", "Cypher", "Killjoy", "Chamber", "Deadlock", "Vyse"} {
			if valorantRoles[a] == role {
				out = append(out, a)
			}
		}
	}
	return out
}()

var valorantMaps = []string{"Any", "Ascent", "Bind", "Haven", "Split", "Icebox", "Breeze", "Fracture", "Pearl", "Lotus", "Sunset", "Abyss", "Corrode"}

func compResults(g string, c Config) []Result {
	count := map[string]int{}
	n := 0
	for i := 1; i <= 5; i++ {
		if r := valorantRoles[c[fmt.Sprintf("agent.%d", i)]]; r != "" {
			count[r]++
			n++
		}
	}
	if n == 0 {
		return nil
	}
	var out []Result
	for _, r := range []string{"Duelist", "Initiator", "Controller", "Sentinel"} {
		out = append(out, Result{Label: r + "s", Value: fmt.Sprint(count[r])})
	}
	var gaps []string
	if count["Controller"] == 0 {
		gaps = append(gaps, "no smokes (Controller)")
	}
	if count["Initiator"] == 0 {
		gaps = append(gaps, "no info (Initiator)")
	}
	if count["Sentinel"] == 0 {
		gaps = append(gaps, "no anchor (Sentinel)")
	}
	balance := "Every role covered"
	if len(gaps) > 0 {
		balance = "Missing: " + strings.Join(gaps, ", ")
	}
	return append(out, Result{Label: "Balance", Value: balance, Emph: true})
}

// attachments: a loadout's attachments (Gunsmith slots and numbered ones).
func attachments(c Config) int {
	n := len(GunsmithOf(c))
	for i := 1; i <= 8; i++ {
		if strings.TrimSpace(c[fmt.Sprintf("att.%d", i)]) != "" {
			n++
		}
	}
	return n
}
