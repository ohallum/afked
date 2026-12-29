package xp

import (
	"fmt"
	"time"
)

// Rank: a level band's name (handoff §03). The emblem art is drawn from the
// rank index (layout.Emblem), original to AFKed.
type Rank struct {
	Level int    // first level of the rank
	Name  string //
	Tier  int    // 0..13, emblem tier
}

// Ranks in level order.
var Ranks = []Rank{
	{1, "Fresh Spawn", 0}, {5, "Rookie", 1}, {10, "Player One", 2}, {15, "Side Quest Enjoyer", 3},
	{20, "Hardcore Casual", 4}, {25, "Adventurer", 5}, {30, "Grinder", 6}, {40, "Veteran", 7},
	{50, "Elite", 8}, {60, "Certified Sweat", 9}, {70, "Mastermind", 10}, {80, "Grandmaster", 11},
	{90, "Mythic", 12}, {100, "Legend", 13},
}

// RankAt: the rank for a level.
func RankAt(level int) Rank {
	r := Ranks[0]
	for _, x := range Ranks {
		if level >= x.Level {
			r = x
		}
	}
	return r
}

// NextRank: the next rank above a level (zero Rank at the top).
func NextRank(level int) (Rank, bool) {
	for _, x := range Ranks {
		if x.Level > level {
			return x, true
		}
	}
	return Rank{}, false
}

// Prestige names I–IX (handoff §03).
var PrestigeNames = []string{"Veteran", "Elite", "Champion", "Master", "Grandmaster", "Mythic", "Immortal", "Ascendant", "Eternal"}

// Rarity, lowest to highest.
var Rarities = []string{"Common", "Uncommon", "Rare", "Epic", "Legendary", "Mythic", "Exotic", "Legacy"}

// Collections: the Locker's design families (handoff §04).
var Collections = []struct{ ID, Name, Language string }{
	{"original", "Original", "AFKed purple and midnight"},
	{"mythic", "Mythic", "Fantasy metals, runes, original winged frames"},
	{"operator", "Operator", "Titanium, angular tactical insignias"},
	{"pixel", "Pixel", "8-bit geometry and arcade accents"},
	{"cyber", "Cyber", "Holographic circuits and neon"},
	{"velocity", "Velocity", "Carbon fiber, chrome and speed lines"},
	{"evergreen", "Evergreen", "Botanical, cozy and nature-inspired"},
	{"survivor", "Survivor", "Weathered metal and industrial shapes"},
	{"ascendant", "Ascendant", "Celestial geometry, cosmic energy"},
	{"prestige", "Prestige", "Earned once per prestige"},
	{"legacy", "Legacy", "History on this PC (local, not verified)"},
}

// Slots a player equips independently.
var Slots = []struct{ ID, Name string }{
	{"frame", "Portrait frame"}, {"theme", "Theme"}, {"title", "Title"}, {"bar", "XP bar"},
	{"effect", "Level-up effect"}, {"background", "Profile background"}, {"card", "Calling card"}, {"badge", "Mastery badges"},
	{"logo", "Logo effect"},
}

// FreeLogos: the animated logo themes everyone owns (AFKed Inferno stays
// the level 100 reward).
var FreeLogos = []struct {
	ID, Name string
	Pal      [3]uint32
}{
	{"logo:seasonal", "Automatic Seasonal", [3]uint32{0x6944CC, 0x1A1A26, 0xFDE047}},
	{"logo:christmas", "Christmas", [3]uint32{0xEF4444, 0x14532D, 0xFBBF24}},
	{"logo:frostbite", "Frostbite", [3]uint32{0x7DD3FC, 0x0C1A2E, 0xE0F2FE}},
	{"logo:haunted", "Haunted", [3]uint32{0xEA580C, 0x1F1530, 0xFDE68A}},
	{"logo:lucky", "Lucky", [3]uint32{0x16A34A, 0x052E16, 0xFDE047}},
	{"logo:fireworks", "Fireworks", [3]uint32{0xF472B6, 0x0B1026, 0xFDE047}},
	{"logo:cosmic", "Cosmic", [3]uint32{0x818CF8, 0x0E0B2E, 0xFFFFFF}},
	{"logo:overcharged", "Overcharged", [3]uint32{0xA855F7, 0x14052A, 0xE9D5FF}},
	{"logo:autumn", "Autumn", [3]uint32{0xEA580C, 0x2A1505, 0xFCD34D}},
	{"logo:valentines", "Valentine's", [3]uint32{0xEC4899, 0x2A0A1A, 0xFDA4AF}},
	{"logo:easter", "Easter", [3]uint32{0xC4B5FD, 0x1E1B2E, 0xFDE68A}},
	{"logo:summer", "Summer", [3]uint32{0xFACC15, 0x2A1F05, 0xFFFBEB}},
}

// Reward is one cosmetic. Every unlock is deterministic (no loot boxes).
type Reward struct {
	ID         string
	Slot       string
	Name       string
	Collection string
	Rarity     string
	// How it's earned, in plain words.
	Unlock string
	// Palette: colors the renderer uses (primary, secondary, accent).
	Colors [3]uint32
	// Default: equipped on a fresh profile.
	Default bool
	// Archived: earned only through an archived feature (v0.95.1: Side
	// Quests and The Tavern). Not listed unless owned; an owned one stays
	// equippable.
	Archived bool
}

var rewardList []Reward

func rew(id, slot, name, coll, rarity, unlock string, c [3]uint32) {
	rewardList = append(rewardList, Reward{ID: id, Slot: slot, Name: name, Collection: coll, Rarity: rarity, Unlock: unlock, Colors: c})
}

// Palettes per collection (original colors, AFKed tokens first).
var (
	palOriginal  = [3]uint32{0x6944CC, 0x1A1A26, 0xA78BFA}
	palMythic    = [3]uint32{0xC9A227, 0x4A2E0E, 0xF4E3A1}
	palOperator  = [3]uint32{0x7C8590, 0x22272E, 0xC8D0D8}
	palPixel     = [3]uint32{0x31C48D, 0x0F2A1E, 0xF5D547}
	palCyber     = [3]uint32{0x22D3EE, 0x0B1A2E, 0xE879F9}
	palVelocity  = [3]uint32{0xEF4444, 0x161616, 0xD1D5DB}
	palEvergreen = [3]uint32{0x4ADE80, 0x163021, 0xFDE68A}
	palSurvivor  = [3]uint32{0xB45309, 0x2A2118, 0x9CA3AF}
	palAscendant = [3]uint32{0x818CF8, 0x0E0B2E, 0xFDE047}
	palPrestige  = [3]uint32{0xF59E0B, 0x1C1306, 0xFFF7D6}
	palLegacy    = [3]uint32{0xA78BFA, 0x140F24, 0xF5F3FF}
	palInferno   = [3]uint32{0xEA580C, 0x1F0A04, 0xFDE68A}
)

// levelRewards: level -> reward IDs (rank table plus steady small rewards
// so early levels feel good).
var levelRewards = map[int][]string{}

func init() {
	// Defaults (level 1).
	rew("theme:original", "theme", "AFKed Original", "original", "Common", "Level 1", palOriginal)
	rew("title:fresh-spawn", "title", "Fresh Spawn", "original", "Common", "Level 1", palOriginal)
	rew("frame:original", "frame", "Midnight Ring", "original", "Common", "Level 1", palOriginal)
	rew("bar:original", "bar", "AFKed Purple", "original", "Common", "Level 1", palOriginal)
	rew("effect:original", "effect", "Pulse", "original", "Common", "Level 1", palOriginal)
	rew("background:original", "background", "Midnight", "original", "Common", "Level 1", palOriginal)
	rew("card:original", "card", "You Were AFK", "original", "Common", "Level 1", palOriginal)
	rew("logo:original", "logo", "Classic", "original", "Common", "Level 1", palOriginal)
	// Seasonal logos (founder, 2026-12-14): free for everyone, any time;
	// Automatic Seasonal follows the calendar and is the default.
	for _, l := range FreeLogos {
		rew(l.ID, "logo", l.Name, "seasonal", "Common", "Free", l.Pal)
	}
	// Day-streak rewards (daily.go StreakRewards).
	rew("title:warming-up", "title", "Warming Up", "streak", "Uncommon", "3-day streak", palInferno)
	rew("bar:streak", "bar", "Hot Streak", "streak", "Rare", "7-day streak", palInferno)
	rew("frame:streak", "frame", "Ember Ring", "streak", "Epic", "14-day streak", palInferno)
	rew("title:daily-driver", "title", "Daily Driver", "streak", "Epic", "30-day streak", palInferno)
	rew("effect:streak", "effect", "Afterburner", "streak", "Legendary", "60-day streak", palInferno)
	rew("card:streak", "card", "Century Run", "streak", "Mythic", "100-day streak", palInferno)
	rew("title:365-club", "title", "365 Club", "streak", "Exotic", "365-day streak", palInferno)
	levelRewards[1] = []string{"theme:original", "title:fresh-spawn", "frame:original", "bar:original", "effect:original", "background:original", "card:original", "logo:original"}

	type lv struct {
		level                     int
		id, slot, name, coll, rar string
		pal                       [3]uint32
	}
	steps := []lv{
		{2, "bar:spark", "bar", "Spark", "original", "Common", palOriginal},
		{3, "card:first-steps", "card", "First Steps", "evergreen", "Common", palEvergreen},
		{4, "background:grid", "background", "Lobby Grid", "pixel", "Common", palPixel},
		{5, "title:rookie", "title", "Rookie", "original", "Uncommon", palOriginal},
		{5, "card:rookie", "card", "Rookie Season", "operator", "Uncommon", palOperator},
		{6, "bar:pixel", "bar", "8-Bit Meter", "pixel", "Uncommon", palPixel},
		{7, "effect:spark", "effect", "Spark Burst", "original", "Uncommon", palOriginal},
		{8, "card:loading", "card", "Loading Screen", "pixel", "Uncommon", palPixel},
		{9, "background:dusk", "background", "Dusk Server", "evergreen", "Uncommon", palEvergreen},
		{10, "frame:operator", "frame", "Operator Plate", "operator", "Rare", palOperator},
		{10, "title:player-one", "title", "Player One", "operator", "Rare", palOperator},
		{12, "bar:operator", "bar", "Tactical Gauge", "operator", "Rare", palOperator},
		{15, "theme:pixel", "theme", "Arcade", "pixel", "Rare", palPixel},
		{15, "title:side-quest-enjoyer", "title", "Side Quest Enjoyer", "pixel", "Rare", palPixel},
		{18, "card:side-quest", "card", "Side Quest", "pixel", "Rare", palPixel},
		{20, "frame:mythic", "frame", "Runebound", "mythic", "Rare", palMythic},
		{20, "title:hardcore-casual", "title", "Hardcore Casual", "original", "Rare", palOriginal},
		{22, "bar:velocity", "bar", "Redline", "velocity", "Rare", palVelocity},
		{25, "background:adventurer", "background", "Map Room", "mythic", "Epic", palMythic},
		{25, "title:adventurer", "title", "Adventurer", "mythic", "Epic", palMythic},
		{27, "card:campfire", "card", "Campfire", "evergreen", "Epic", palEvergreen},
		{30, "theme:cyber", "theme", "Neon Grid", "cyber", "Epic", palCyber},
		{30, "title:grinder", "title", "Grinder", "survivor", "Epic", palSurvivor},
		{33, "frame:pixel", "frame", "Cartridge", "pixel", "Epic", palPixel},
		{35, "effect:cyber", "effect", "Glitch Cascade", "cyber", "Epic", palCyber},
		{38, "background:circuit", "background", "Circuit Board", "cyber", "Epic", palCyber},
		{40, "card:survivor", "card", "Last One Standing", "survivor", "Epic", palSurvivor},
		{40, "title:veteran", "title", "Veteran", "survivor", "Epic", palSurvivor},
		{42, "frame:survivor", "frame", "Scrap Iron", "survivor", "Epic", palSurvivor},
		{45, "card:velocity", "card", "Photo Finish", "velocity", "Epic", palVelocity},
		{48, "bar:evergreen", "bar", "Vinebar", "evergreen", "Epic", palEvergreen},
		{50, "frame:elite", "frame", "Elite Crest", "operator", "Legendary", palOperator},
		{50, "title:elite", "title", "Elite", "operator", "Legendary", palOperator},
		{52, "frame:velocity", "frame", "Carbon Ring", "velocity", "Legendary", palVelocity},
		{55, "theme:evergreen", "theme", "Evergreen", "evergreen", "Legendary", palEvergreen},
		{58, "background:speedlines", "background", "Speed Lines", "velocity", "Legendary", palVelocity},
		{60, "bar:animated", "bar", "Living Current", "cyber", "Legendary", palCyber},
		{60, "title:certified-sweat", "title", "Certified Sweat", "original", "Legendary", palOriginal},
		{63, "frame:evergreen", "frame", "Grove Ring", "evergreen", "Legendary", palEvergreen},
		{65, "card:sweat", "card", "One More Game", "velocity", "Legendary", palVelocity},
		{68, "effect:velocity", "effect", "Nitro", "velocity", "Legendary", palVelocity},
		{70, "frame:cyber", "frame", "Holo Lattice", "cyber", "Mythic", palCyber},
		{70, "title:mastermind", "title", "Mastermind", "cyber", "Mythic", palCyber},
		{73, "background:forge", "background", "The Forge", "survivor", "Mythic", palSurvivor},
		{75, "theme:void", "theme", "Void", "ascendant", "Mythic", palAscendant},
		{78, "card:theorycrafter", "card", "Theorycrafter", "mythic", "Mythic", palMythic},
		{80, "frame:exotic", "frame", "Seraph Wings", "mythic", "Exotic", palMythic},
		{80, "title:grandmaster", "title", "Grandmaster", "mythic", "Exotic", palMythic},
		{83, "bar:ascendant", "bar", "Starlight", "ascendant", "Exotic", palAscendant},
		{85, "background:exotic", "background", "Aurora", "ascendant", "Exotic", palAscendant},
		{88, "card:legend-in-making", "card", "Legend in the Making", "ascendant", "Exotic", palAscendant},
		{90, "theme:celestial", "theme", "Celestial", "ascendant", "Exotic", palAscendant},
		{90, "title:mythic", "title", "Mythic", "ascendant", "Exotic", palAscendant},
		{93, "frame:ascendant", "frame", "Orbit", "ascendant", "Exotic", palAscendant},
		{95, "effect:celestial", "effect", "Supernova", "ascendant", "Exotic", palAscendant},
		{98, "card:final-boss", "card", "Final Boss", "mythic", "Exotic", palMythic},
		{100, "frame:legend", "frame", "Legend's Halo", "ascendant", "Exotic", palPrestige},
		{100, "title:legend", "title", "Legend", "ascendant", "Exotic", palPrestige},
		// Founder, 2026-12-12: the level 100 unlock sets the AFKed logo on fire.
		{100, "logo:inferno", "logo", "AFKed Inferno", "ascendant", "Exotic", palInferno},
	}
	for _, s := range steps {
		rew(s.id, s.slot, s.name, s.coll, s.rar, fmt.Sprintf("Level %d", s.level), s.pal)
		levelRewards[s.level] = append(levelRewards[s.level], s.id)
	}
	for i, n := range PrestigeNames {
		p := i + 1
		rew(fmt.Sprintf("insignia:p%d", p), "badge", "Prestige "+Roman(p)+" Insignia", "prestige", "Legacy", "Prestige "+Roman(p), palPrestige)
		rew(fmt.Sprintf("frame:prestige-%d", p), "frame", n+" Frame", "prestige", "Legacy", "Prestige "+Roman(p), palPrestige)
		rew(fmt.Sprintf("title:prestige-%d", p), "title", n, "prestige", "Legacy", "Prestige "+Roman(p), palPrestige)
	}
	rew("title:prestige-master", "title", "Prestige Master", "prestige", "Legacy", "Complete Prestige IX", palPrestige)
	// Legacy (local history; never a verified identity).
	rew("card:day-one", "card", "Day One", "legacy", "Legacy", "Earned XP in AFKed's first release year (before Dec 6, 2027)", palLegacy)
	rew("frame:original-153", "frame", "Original Roster", "legacy", "Legacy", "Explored a game from the original 153-game roster", palLegacy)
	rew("title:beta-survivor", "title", "Beta Survivor", "legacy", "Legacy", "Earned XP on an AFKed version before 1.0", palLegacy)
	rew("title:year-one", "title", "Year One", "legacy", "Legacy", "Active on 50 different days in AFKed's first year", palLegacy)
	// Achievement rewards.
	rew("title:completionist", "title", "The Completionist", "legacy", "Legacy", "Achievement: The Completionist", palLegacy)
	rew("title:lore-accurate", "title", "Lore Accurate", "mythic", "Epic", "Achievement: Lore Accurate", palMythic)
	rew("title:loot-goblin", "title", "Loot Goblin", "survivor", "Epic", "Achievement: Loot Goblin", palSurvivor)
	rew("title:theorycrafter", "title", "Theorycrafter", "cyber", "Epic", "Achievement: Theorycrafter", palCyber)
	rew("title:touch-grass", "title", "Touched Grass", "evergreen", "Rare", "Achievement: Touch Grass", palEvergreen)
	rew("title:patch-scholar", "title", "Patch Scholar", "operator", "Epic", "Achievement: Patch Scholar", palOperator)
	rew("title:squad-leader", "title", "Squad Leader", "velocity", "Rare", "Achievement: Squad Up", palVelocity)
}

// RewardsAtLevel: rewards for reaching a level (in any prestige cycle;
// already-owned rewards are skipped by the caller).
func RewardsAtLevel(level, prestige int) []string { return levelRewards[level] }

// PrestigeRewards: rewards for reaching prestige p.
func PrestigeRewards(p int) []string {
	return []string{fmt.Sprintf("insignia:p%d", p), fmt.Sprintf("frame:prestige-%d", p), fmt.Sprintf("title:prestige-%d", p)}
}

// AllRewards: every cosmetic, in catalog order.
func AllRewards() []Reward { return rewardList }

// VisibleRewards: what the Locker lists: every live reward, and an
// archived one only if this player owns it.
func VisibleRewards(s State) []Reward {
	var out []Reward
	for _, r := range rewardList {
		if _, got := s.Unlocked[r.ID]; r.Archived && !got {
			continue
		}
		out = append(out, r)
	}
	return out
}

// RewardByID finds a reward (mastery badges are generated per game).
func RewardByID(id string) (Reward, bool) {
	for _, r := range rewardList {
		if r.ID == id {
			return r, true
		}
	}
	var game string
	var tier int
	if n, _ := fmt.Sscanf(id, "mastery:%s", &game); n == 1 {
		for i := len(id) - 1; i >= 0; i-- {
			if id[i] == ':' {
				fmt.Sscanf(id[i+1:], "%d", &tier)
				game = id[len("mastery:"):i]
				break
			}
		}
		if tier >= 1 && tier <= len(MasteryNames) {
			return Reward{ID: id, Slot: "badge", Name: MasteryNames[tier-1] + " Mastery", Collection: "mastery", Rarity: Rarities[min(tier+1, 6)], Unlock: fmt.Sprintf("%d game XP", MasteryThresholds[tier-1]), Colors: MasteryColors[tier-1]}, true
		}
	}
	return Reward{}, false
}

// Equip: equip an owned reward in its slot (badges: up to 3).
func (s *State) Equip(id string) error {
	s.norm()
	r, ok := RewardByID(id)
	if !ok {
		return fmt.Errorf("unknown reward")
	}
	if _, owned := s.Unlocked[id]; !owned {
		return fmt.Errorf("locked")
	}
	if r.Slot == "badge" {
		cur := splitBadges(s.Equipped["badge"])
		for _, b := range cur {
			if b == id {
				return nil
			}
		}
		cur = append(cur, id)
		if len(cur) > 3 {
			cur = cur[len(cur)-3:]
		}
		s.Equipped["badge"] = joinBadges(cur)
		return nil
	}
	s.Equipped[r.Slot] = id
	return nil
}

// Unequip a badge, or restore a slot to its default.
func (s *State) Unequip(slot, id string) {
	s.norm()
	if slot == "badge" {
		var keep []string
		for _, b := range splitBadges(s.Equipped["badge"]) {
			if b != id {
				keep = append(keep, b)
			}
		}
		s.Equipped["badge"] = joinBadges(keep)
		return
	}
	delete(s.Equipped, slot)
}

// Equipped returns the reward equipped in a slot, or the default.
func (s State) EquippedIn(slot string) string {
	if id := s.Equipped[slot]; id != "" {
		return id
	}
	if slot == "title" {
		return "title:fresh-spawn"
	}
	if slot == "badge" {
		return ""
	}
	if slot == "logo" {
		return "logo:seasonal" // Automatic Seasonal unless the player picked one
	}
	return slot + ":original"
}

// Badges: equipped badge IDs.
func (s State) Badges() []string { return splitBadges(s.Equipped["badge"]) }

func splitBadges(v string) []string {
	var out []string
	cur := ""
	for _, r := range v {
		if r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func joinBadges(b []string) string {
	out := ""
	for i, x := range b {
		if i > 0 {
			out += ","
		}
		out += x
	}
	return out
}

// Game mastery (handoff §05): five tiers per game.
var (
	MasteryNames      = []string{"Bronze", "Silver", "Gold", "Platinum", "Legendary"}
	MasteryThresholds = []int{100, 500, 1500, 4000, 10000}
	MasteryColors     = [][3]uint32{{0xB8743A, 0x2A1A0E, 0xE8B07A}, {0xA8B0BA, 0x23272D, 0xE5E9EE}, {0xE3B341, 0x2B2108, 0xFFF1B8}, {0x7DD3FC, 0x0C2533, 0xE0F7FF}, {0xC084FC, 0x220B33, 0xFDE68A}}
)

// MasteryTier: 0 (none) .. 5 (Legendary) for game XP.
func MasteryTier(xp int) int {
	t := 0
	for i, th := range MasteryThresholds {
		if xp >= th {
			t = i + 1
		}
	}
	return t
}

// Legacy eligibility (local history only; handoff §05: never claimed as a
// verified identity).
func (s *State) CheckLegacy(version string, now time.Time, originalRoster map[string]bool) []string {
	s.norm()
	var got []string
	give := func(id string) {
		if _, ok := s.Unlocked[id]; !ok {
			s.Unlocked[id] = now.Unix()
			got = append(got, id)
		}
	}
	if s.Lifetime > 0 && now.Before(time.Date(2027, 12, 6, 0, 0, 0, 0, time.UTC)) {
		give("card:day-one")
	}
	if s.Lifetime > 0 && len(version) > 2 && version[:2] == "0." {
		give("title:beta-survivor")
	}
	for g := range s.Explored {
		if originalRoster[g] {
			give("frame:original-153")
			break
		}
	}
	if s.ActiveDays >= 50 && now.Before(time.Date(2027, 12, 6, 0, 0, 0, 0, time.UTC)) {
		give("title:year-one")
	}
	return got
}
