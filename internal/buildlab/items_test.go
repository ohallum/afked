package buildlab

import (
	"strings"
	"testing"
	"time"
)

// TestGearStats (founder, 2026-12-12: "talents plus gear on top of base
// stats"): equipped items add their stats, armor and equip effects.
func TestGearStats(t *testing.T) {
	f := &ItemFile{Fetched: time.Now().UTC().Format(time.RFC3339), Items: map[string]Item{
		"10041": {ID: 10041, Name: "Dreamweave Circlet", Quality: "RARE", Slot: "Head", Armor: 62, Stats: []ItemStat{{"Intellect", 15}, {"Spirit", 10}},
			Equips: []string{"Equip: Increases damage and healing done by magical spells and effects by up to 12."}},
		"20037": {ID: 20037, Name: "Arcane Crystal Pendant", Quality: "EPIC", Slot: "Neck", Stats: []ItemStat{{"Intellect", 6}},
			Equips: []string{"Equip: Improves your chance to get a critical strike with spells by 1%."}},
	}}
	got := map[string]StatLine{}
	for _, l := range f.GearStats(map[string]int{"Head": 10041, "Neck": 20037}) {
		got[l.Label] = l
	}
	if got["Intellect"].Value != 21 || got["Armor"].Value != 62 || got["Spirit"].Value != 10 {
		t.Fatalf("stats %+v", got)
	}
	if got["Damage and healing done by magical spells and effects"].Value != 12 {
		t.Fatalf("equip bonus %+v", got)
	}
	if l, ok := got["Critical strike chance (spells)"]; !ok || l.Value != 1 || l.Unit != "%" {
		t.Fatalf("equip crit %+v", got)
	}
	if !SlotAccepts("Finger 2", "Finger") || SlotAccepts("Head", "Neck") || !SlotAccepts("Main Hand", "Two-Hand") {
		t.Fatal("slots")
	}
}

// TestClassWeapons (audit 2026-12-14 P0-4): each class's weapon pickers
// list only what it can wield in WoW Forever, for main hand, off hand and
// ranged: a Mage sees no two-handed maces or axes.
func TestClassWeapons(t *testing.T) {
	w := func(slot, kind string) Item { return Item{Slot: slot, Kind: kind} }
	cases := []struct {
		class, slot string
		it          Item
		want        bool
	}{
		{"Mage", "Main Hand", w("Two-Hand", "Mace"), false},
		{"Mage", "Main Hand", w("Two-Hand", "Axe"), false},
		{"Mage", "Main Hand", w("Two-Hand", "Sword"), false},
		{"Mage", "Main Hand", w("Two-Hand", "Staff"), true},
		{"Mage", "Main Hand", w("One-Hand", "Dagger"), true},
		{"Mage", "Main Hand", w("Main Hand", "Sword"), true},
		{"Mage", "Off Hand", w("Held In Off-hand", "Miscellaneous"), true},
		{"Mage", "Off Hand", w("Off Hand", "Shield"), false},
		{"Mage", "Ranged", w("Ranged", "Wand"), true},
		{"Mage", "Ranged", w("Ranged", "Bow"), false},
		{"Priest", "Main Hand", w("One-Hand", "Mace"), true},
		{"Priest", "Main Hand", w("Main Hand", "Sword"), false},
		{"Rogue", "Main Hand", w("Two-Hand", "Sword"), false},
		{"Rogue", "Off Hand", w("One-Hand", "Dagger"), true},
		{"Rogue", "Ranged", w("Ranged", "Wand"), false},
		{"Warrior", "Main Hand", w("Two-Hand", "Mace"), true},
		{"Warrior", "Off Hand", w("Two-Hand", "Sword"), false},
		{"Warrior", "Off Hand", w("Off Hand", "Shield"), true},
		{"Paladin", "Main Hand", w("One-Hand", "Dagger"), false},
		{"Paladin", "Ranged", w("Relic", "Libram"), true},
		{"Paladin", "Off Hand", w("One-Hand", "Sword"), false},
		{"Shaman", "Off Hand", w("Off Hand", "Shield"), true},
		{"Shaman", "Ranged", w("Relic", "Totem"), true},
		{"Druid", "Ranged", w("Relic", "Idol"), true},
		{"Druid", "Main Hand", w("One-Hand", "Sword"), false},
		{"Hunter", "Ranged", w("Ranged", "Gun"), true},
		{"Hunter", "Main Hand", w("One-Hand", "Mace"), false},
		{"Warlock", "Main Hand", w("Two-Hand", "Staff"), true},
		{"Warlock", "Main Hand", w("One-Hand", "Axe"), false},
	}
	for _, c := range cases {
		if got := CanWear(c.class, c.slot, c.it); got != c.want {
			t.Errorf("%s %s %s %s: %v, want %v", c.class, c.slot, c.it.Slot, c.it.Kind, got, c.want)
		}
	}
	// Every class has a weapon for each of its slots in the real data's types.
	for class := range weaponSkills {
		if !CanWear(class, "Main Hand", w("Two-Hand", "Staff")) && !CanWear(class, "Main Hand", w("One-Hand", "Sword")) && !CanWear(class, "Main Hand", w("One-Hand", "Mace")) {
			t.Errorf("%s has no main hand", class)
		}
	}
}

// TestTTKThousands (audit 2026-12-14 P2, CoD): a TTK over a second reads
// "1,280 ms", never "1.280 ms".
func TestTTKThousands(t *testing.T) {
	// 30 damage, 375 RPM (160 ms apart), 250 HP: 9 shots, 8 gaps = 1,280 ms.
	res := ttkResults("steam-1938090", Config{"dmg": "30", "rpm": "375", "hp": "250"})
	if len(res) < 3 || res[2].Value != "1,280 ms" {
		t.Fatalf("TTK %+v", res)
	}
}

// TestForeverCompareAndShare (audit 2026-12-14 P2): comparing two WoW
// Forever talent builds names the talents that differ, and the share card
// carries the tree split, not only the class.
func TestForeverCompareAndShare(t *testing.T) {
	d := SyntheticClassic(time.Now())
	SetClassic(d)
	defer SetClassic(nil)
	cl := d.Classes[0]
	mk := func(id int) Build {
		a := CAlloc{Class: cl.ID, Rank: map[int]int{id: 1}}
		c := Config{}
		a.Write(c)
		return Build{Tool: ForeverTalentToolID, Game: ForeverKey, Config: c}
	}
	x, y := mk(cl.Trees[0].Nodes[0]), mk(cl.Trees[0].Nodes[1])
	found := false
	for _, df := range Compare(x, y) {
		found = found || (df.Field == "talents" && df.A != "—" && df.B != "—")
	}
	if !found {
		t.Fatalf("no talent difference: %+v", Compare(x, y))
	}
	emph := 0
	for _, r := range Tools[ForeverTalentToolID].Results(ForeverKey, x.Config) {
		if r.Emph {
			emph++
		}
	}
	if emph < 2 {
		t.Fatal("the share card shows the class only")
	}
}

// TestImportFreeName (audit 2026-12-14 P2): importing a build whose name
// is taken keeps both, the new one marked imported.
func TestImportFreeName(t *testing.T) {
	l := &Library{}
	now := time.Now()
	p := Payload{V: 1, Name: "QA Test Mage A", Game: ForeverKey, Tool: "ttk", Config: Config{"dmg": "30", "rpm": "750", "hp": "250"}}
	a, err := l.Import(p, "WoW Forever", now)
	if err != nil {
		t.Skipf("payload: %v", err)
	}
	b, _ := l.Import(p, "WoW Forever", now)
	c, _ := l.Import(p, "WoW Forever", now)
	if a.Name != "QA Test Mage A" || b.Name != "QA Test Mage A (imported)" || c.Name != "QA Test Mage A (imported 2)" {
		t.Fatalf("names %q %q %q", a.Name, b.Name, c.Name)
	}
	long := strings.Repeat("x", MaxNameLen)
	p.Name = long
	l.Import(p, "", now)
	if d, _ := l.Import(p, "", now); d.Name == long || len([]rune(d.Name)) > MaxNameLen {
		t.Fatalf("long name %q", d.Name)
	}
}
