package buildlab

import (
	"regexp"
	"sort"
	"strings"
	"time"
)

// Gunsmith (founder, 2026-12-12): "a ranking of the top loadouts and ways
// that I can build them exactly like I'm building them in the game … see
// which ones are better for long or mid range". The loadout builder lays
// a weapon out the way Call of Duty's Gunsmith does (one box per
// attachment slot), ranks the loadouts the permitted sources published
// right now (AFKed's own ranking: how many sources name the weapon, the
// latest patch's buffs and nerfs, how recent), and reads a loadout's range
// from what its own source says or, failing that, from its attachments'
// names. No weapon stats are bundled (no licensed source yet): nothing here
// is a damage number.

// GunsmithSlots: the Gunsmith's attachment slots, in the game's order.
var GunsmithSlots = []string{"Optic", "Muzzle", "Barrel", "Underbarrel", "Magazine", "Rear Grip", "Stock", "Laser", "Fire Mods", "Ammunition"}

// GunsmithLimit: attachments on one weapon (more needs a wildcard such as
// Black Ops' Gunfighter).
const GunsmithLimit = 5

// GunsmithSlot maps a source's slot name to the Gunsmith's ("Grip" ->
// "Rear Grip", "Fire Mod" -> "Fire Mods"); "" when it has none.
func GunsmithSlot(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	switch {
	case strings.Contains(n, "optic") || strings.Contains(n, "sight") || strings.Contains(n, "scope"):
		return "Optic"
	case strings.Contains(n, "muzzle"):
		return "Muzzle"
	case strings.Contains(n, "barrel") && !strings.Contains(n, "under"):
		return "Barrel"
	case strings.Contains(n, "underbarrel") || strings.Contains(n, "under barrel"):
		return "Underbarrel"
	case strings.Contains(n, "mag") || strings.Contains(n, "ammo capacity"):
		return "Magazine"
	case strings.Contains(n, "grip"):
		return "Rear Grip"
	case strings.Contains(n, "stock") || strings.Contains(n, "comb"):
		return "Stock"
	case strings.Contains(n, "laser"):
		return "Laser"
	case strings.Contains(n, "fire mod") || strings.Contains(n, "trigger"):
		return "Fire Mods"
	case strings.Contains(n, "ammo") || strings.Contains(n, "ammunition") || strings.Contains(n, "rounds"):
		return "Ammunition"
	}
	return ""
}

// Range: where a loadout is meant to fight.
const (
	RangeClose = "Close"
	RangeMid   = "Mid"
	RangeLong  = "Long"
)

// RangeRead: a loadout's range and why AFKed says so.
type RangeRead struct {
	Range   string   // Close, Mid or Long
	Lean    int      // below 0 close, above 0 long (attachment reading)
	Stated  bool     // the source said so
	Reasons []string // "Longline Barrel: built for range"
}

var (
	reLong  = regexp.MustCompile(`(?i)\b(long(line)?|extended barrel|heavy barrel|reinforced barrel|compensator|muzzle brake|[2-9](\.5)?x|scope|acog|thermal|vertical grip|bipod|marksman|sniper)\b`)
	reClose = regexp.MustCompile(`(?i)\b(short|stubby|stub|compact|laser|hip-?fire|no stock|stockless|lightweight|quickdraw|sprint|sleight|ergonomic|fast mag|rapid|close|cqb|shotgun|smg)\b`)
)

// LoadoutRange reads a loadout's range: what its own source says first
// (useCase, "Long range"), else its weapon class and attachments' names.
func LoadoutRange(weapon, useCase string, slots map[string]string) RangeRead {
	u := strings.ToLower(useCase)
	switch {
	case strings.Contains(u, "long") || strings.Contains(u, "sniper") || strings.Contains(u, "marksman"):
		return RangeRead{Range: RangeLong, Lean: 2, Stated: true, Reasons: []string{"Its source says: " + useCase}}
	case strings.Contains(u, "close") || strings.Contains(u, "short") || strings.Contains(u, "smg") || strings.Contains(u, "aggressive"):
		return RangeRead{Range: RangeClose, Lean: -2, Stated: true, Reasons: []string{"Its source says: " + useCase}}
	case strings.Contains(u, "mid"):
		return RangeRead{Range: RangeMid, Stated: true, Reasons: []string{"Its source says: " + useCase}}
	}
	r := RangeRead{}
	look := func(label, v string) {
		l, c := reLong.MatchString(v), reClose.MatchString(v)
		switch {
		case l && !c:
			r.Lean++
			r.Reasons = append(r.Reasons, label+": built for range")
		case c && !l:
			r.Lean--
			r.Reasons = append(r.Reasons, label+": built for speed up close")
		}
	}
	look(weapon, weapon)
	for _, sl := range GunsmithSlots {
		if v := strings.TrimSpace(slots[sl]); v != "" {
			look(v, v)
		}
	}
	switch {
	case r.Lean >= 2:
		r.Range = RangeLong
	case r.Lean <= -2:
		r.Range = RangeClose
	default:
		r.Range = RangeMid
	}
	if len(r.Reasons) == 0 {
		r.Reasons = []string{"Nothing in it leans close or long"}
	}
	return r
}

// GunsmithOf reads a loadout's slots from its config ("gs.<Slot>").
func GunsmithOf(c Config) map[string]string {
	out := map[string]string{}
	for _, sl := range GunsmithSlots {
		if v := strings.TrimSpace(c["gs."+sl]); v != "" {
			out[sl] = v
		}
	}
	return out
}

// LoadoutPick: one published loadout, ranked.
type LoadoutPick struct {
	Weapon    string
	UseCase   string
	Source    string
	URL       string
	Published time.Time
	Slots     map[string]string // Gunsmith slot -> attachment
	Extra     []string          // the source's other slots ("Perk: …")
	Trend     int               // +1 buffed, -1 nerfed in the latest patch
	Sources   int               // how many sources name this weapon
	Range     RangeRead
	Rank      int
}

// RankLoadouts: AFKed's own ranking. A weapon more sources name ranks
// higher; the latest patch's buff lifts it and a nerf drops it; then the
// newest. One loadout per weapon (the newest).
func RankLoadouts(in []LoadoutPick, rising, falling []string, now time.Time) []LoadoutPick {
	key := func(w string) string { return strings.ToLower(strings.Join(strings.Fields(w), " ")) }
	count := map[string]int{}
	srcs := map[string]map[string]bool{}
	for _, p := range in {
		k := key(p.Weapon)
		if srcs[k] == nil {
			srcs[k] = map[string]bool{}
		}
		srcs[k][strings.ToLower(p.Source)] = true
	}
	for k, v := range srcs {
		count[k] = len(v)
	}
	names := func(list []string, w string) bool {
		for _, s := range list {
			if s != "" && (strings.Contains(strings.ToLower(s), key(w)) || strings.Contains(key(w), strings.ToLower(s))) {
				return true
			}
		}
		return false
	}
	best := map[string]LoadoutPick{}
	var order []string
	for _, p := range in {
		k := key(p.Weapon)
		if k == "" {
			continue
		}
		p.Sources = count[k]
		switch {
		case names(rising, p.Weapon):
			p.Trend = 1
		case names(falling, p.Weapon):
			p.Trend = -1
		}
		p.Range = LoadoutRange(p.Weapon, p.UseCase, p.Slots)
		if q, ok := best[k]; !ok {
			order = append(order, k)
			best[k] = p
		} else if p.Published.After(q.Published) || (len(p.Slots) > len(q.Slots) && !q.Published.After(p.Published)) {
			best[k] = p
		}
	}
	out := make([]LoadoutPick, 0, len(order))
	for _, k := range order {
		out = append(out, best[k])
	}
	score := func(p LoadoutPick) float64 {
		s := float64(p.Sources)*10 + float64(p.Trend)*6
		if !p.Published.IsZero() {
			s -= now.Sub(p.Published).Hours() / 24 / 7 // a week older, one point lower
		}
		return s
	}
	sort.SliceStable(out, func(i, j int) bool { return score(out[i]) > score(out[j]) })
	for i := range out {
		out[i].Rank = i + 1
	}
	return out
}

// LoadoutConfig: a ranked loadout as a builder config (to edit or save).
func LoadoutConfig(p LoadoutPick) Config {
	c := Config{"weapon": p.Weapon}
	for sl, v := range p.Slots {
		c["gs."+sl] = v
	}
	switch p.Range.Range {
	case RangeClose, RangeMid, RangeLong:
		c["range"] = p.Range.Range
	}
	if p.Source != "" {
		c["why"] = "From " + p.Source
	}
	return c
}

// CoDLaunchWeapons: every launch weapon of AFKed's current Call of Duty
// titles, for the weapon field's suggestions (audit 2026-12-14 v0.81.1
// P0-2: the pool held only creator picks, so "XM4" found nothing).
// Season additions arrive through the published loadouts. Names as
// Activision lists them:
//   - Modern Warfare 4 (released 2026-10-23): callofduty.com/blog/2026/10/call-of-duty-modern-warfare-4-launch-multiplayer-operators-weapons-equipment-create-a-class
//   - Black Ops 7: callofduty.com/blog/2025/11/call-of-duty-black-ops-7-ready-for-launch-weapons-equipment
//   - Black Ops 6 (Warzone shares it): callofduty.com/blog/2024/10/call-of-duty-black-ops-6-launch-comms-weapons-attachments-intel
var CoDLaunchWeapons = []string{
	// Modern Warfare 4 (the current title).
	"Han 86", "M4", "Hyeon Burst", "Patriot XMR", "Kastov 762", "Oden", "Axion", "Cronen Squall",
	"ISO Nightshade", "VEL 46", "Wz.55 Striga", "PPSh-41", "X-58 Nyx", "Rezi 12", "Warlord",
	"FiNN LMG", "Type 73", "APOC-338", "MAR-9", "Oris 8.6", "Mosin-Nagant",
	"KG-7 Vulcan", "Astaroth .57", "Signal 50", "Sang 9mm", "Krait P68", ".50 GS", "Mojave .357",
	"PILA", "RPG-8", "JOKR", "PM-40 Anvil",
	// Black Ops 7.
	"M15 Mod 0", "MXR-17", "Peacekeeper Mk1", "X9 Maverick", "DS20 Mirage", "AK-27",
	"Ryden 45K", "Dravec 45", "Razor 9mm", "Carbon 57", "MPC-25", "RK-9",
	"M10 Breacher", "Echo 12", "Akita", "MK.78", "XM325", "M8A1", "Warden 308", "M34 Novaline",
	"VS Recon", "XR-3 Ion", "Shadow SK", "Jäger 45", "Coda 9", "Velox 5.7", "A.R.C. M1", "AAROW 109",
	// Black Ops 6.
	"XM4", "AK-74", "AMES 85", "GPR 91", "Model L", "Goblin Mk 2", "AS VAL",
	"C9", "KSV", "Tanto .22", "PP-919", "Jackal PDW", "Kompakt 92", "Marine SP", "ASG-89",
	"PU-21", "XMG", "GPMG-7", "SWAT 5.56", "Tsarkov 7.62", "AEK-973", "DM-10",
	"LW3A1 Frostline", "SVD", "LR 7.62", "9mm PM", "Grekhova", "GS45", "Stryder .22", "CIGMA 2B", "HE-1",
}

// WeaponKey: a weapon name folded for matching ("xm4" finds "XM4",
// "mk78" finds "MK.78", "jager" finds "Jäger 45").
func WeaponKey(s string) string {
	s = strings.ToLower(strings.NewReplacer("ä", "a", "ö", "o", "ü", "u").Replace(s))
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
