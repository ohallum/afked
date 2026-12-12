package buildlab

import (
	"testing"
	"time"
)

// TestGunsmith (founder, 2026-12-12: top loadouts ranked, built like the
// game's Gunsmith, compared for long or mid range).
func TestGunsmith(t *testing.T) {
	for in, want := range map[string]string{"Muzzle": "Muzzle", "Rear Grip": "Rear Grip", "Grip": "Rear Grip", "Fire Mod": "Fire Mods", "Optic": "Optic", "Underbarrel": "Underbarrel", "Barrel": "Barrel", "Magazine": "Magazine", "Perk 1": ""} {
		if got := GunsmithSlot(in); got != want {
			t.Errorf("GunsmithSlot(%q) = %q, want %q", in, got, want)
		}
	}
	long := LoadoutRange("XM4", "", map[string]string{"Barrel": `22" Longline Barrel`, "Optic": "Kestrel 3x", "Muzzle": "Compensator"})
	close := LoadoutRange("Jackal PDW", "", map[string]string{"Barrel": "Short Stub", "Laser": "Hipfire Laser", "Stock": "No Stock"})
	mid := LoadoutRange("AK-74", "", map[string]string{"Magazine": "Extended Mag"})
	if long.Range != RangeLong || close.Range != RangeClose || mid.Range != RangeMid || long.Lean <= close.Lean {
		t.Fatalf("range: %+v %+v %+v", long, close, mid)
	}
	if r := LoadoutRange("XM4", "Close range", map[string]string{"Barrel": "Longline"}); r.Range != RangeClose || !r.Stated {
		t.Fatalf("the source's own word wins: %+v", r)
	}
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	in := []LoadoutPick{
		{Weapon: "Krig C", Source: "A", Published: now, Slots: map[string]string{"Optic": "x"}},
		{Weapon: "XM4", Source: "A", Published: now.Add(-48 * time.Hour), Slots: map[string]string{"Optic": "a"}},
		{Weapon: "XM4", Source: "B", Published: now.Add(-24 * time.Hour), Slots: map[string]string{"Optic": "b", "Barrel": "c"}},
		{Weapon: "Jackal PDW", Source: "C", Published: now, Slots: map[string]string{"Laser": "x"}},
	}
	got := RankLoadouts(in, []string{"Jackal PDW"}, []string{"Krig C"}, now)
	if len(got) != 3 || got[0].Weapon != "XM4" || got[0].Sources != 2 || got[0].Slots["Barrel"] != "c" || got[1].Weapon != "Jackal PDW" || got[1].Trend != 1 || got[2].Trend != -1 || got[2].Rank != 3 {
		t.Fatalf("ranking: %+v", got)
	}
	c := LoadoutConfig(got[0])
	if c["weapon"] != "XM4" || c["gs.Barrel"] != "c" || attachments(c) != 2 {
		t.Fatalf("config %v", c)
	}
}
