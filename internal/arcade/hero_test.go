package arcade

import (
	"math"
	"testing"
)

// TestLootTable (spec §12–13): drop rarities follow the table, Legendary
// is the top, item levels keep climbing with no maximum, the same seed and
// encounter give the same item, and the ten Legendaries are what they say.
func TestLootTable(t *testing.T) {
	var n [6]int
	g := NewRNG(1)
	const draws = 200000
	for i := 0; i < draws; i++ {
		it := MakeGear(g, 1, 1, Poor)
		n[it.Rarity]++
		if it.Rarity > Legendary || it.Name == "" || len(it.Stats) == 0 {
			t.Fatalf("bad item %+v", it)
		}
	}
	for r, o := range rarityOdds {
		got := float64(n[r]) / draws * 1000
		if math.Abs(got-float64(o)) > math.Max(3, float64(o)*0.08) {
			t.Errorf("%s: %.1f‰, want %d‰", GearRarity[r], got, o)
		}
	}
	if MakeGear(NewRNG(5), 1, 20, Uncommon).Rarity < Uncommon {
		t.Fatal("a tier clear gives Uncommon or better")
	}
	if ILvlFor(500, 20) <= ILvlFor(499, 20) || ILvlFor(2, 1) <= ILvlFor(1, 20) {
		t.Fatal("item levels climb with tiers, forever")
	}
	a, b := MakeGear(NewRNG(77), 3, 4, Poor), MakeGear(NewRNG(77), 3, 4, Poor)
	if a.Name != b.Name || a.Stats[0] != b.Stats[0] {
		t.Fatal("same seed, different loot")
	}
	if len(Legendaries) != 10 {
		t.Fatal("ten Legendaries")
	}
	g = NewRNG(3)
	for i := 0; i < 20000; i++ {
		it := MakeGear(g, 4, 2, Poor)
		if it.Rarity == Legendary && (it.Legendary == "" || LegendaryByID(it.Legendary).Slot != it.Slot) {
			t.Fatalf("legendary %+v", it)
		}
	}
}

// TestHeroGear: equipping, quick-equip, salvage, favourites, the bag limit,
// soft caps (never invulnerable), and infinite levels with upgrade choices
// every second level that don't reroll.
func TestHeroGear(t *testing.T) {
	h := NewHero(9)
	g := NewRNG(2)
	for i := 0; i < 40; i++ {
		h.AddLoot(MakeGear(g, 2+i/10, i%20+1, Poor), "2026-12-13")
	}
	if len(h.Bag) != BagMax {
		t.Fatalf("bag %d", len(h.Bag))
	}
	if n := h.QuickEquip(); n == 0 || h.ItemLevel() == 0 {
		t.Fatal("quick-equip wears the upgrades")
	}
	for _, it := range h.Bag {
		if h.Better(it) {
			t.Fatalf("%s is still an upgrade after quick-equip", it.Name)
		}
	}
	id := h.Bag[0].ID
	h.Favorite(id)
	if h.Salvage(id) != 0 {
		t.Fatal("favourites aren't salvaged")
	}
	h.Favorite(id)
	lv, xp := h.Level, h.XP
	if h.Salvage(id) == 0 || (h.Level == lv && h.XP == xp) {
		t.Fatal("salvage gives character XP")
	}
	// Soft caps: piles of damage reduction stay under 60%.
	for i := range h.Equip {
		h.Equip[i] = &Gear{Slot: i, Stats: []Stat{{StDR, 0.5}, {StFire, 0.5}, {StSpeed, 0.5}}}
	}
	if h.Stat(StDR) >= 0.6 || h.Stat(StFire) >= 0.75 || h.Stat(StSpeed) >= 0.4 {
		t.Fatalf("past the caps: dr %.2f fire %.2f speed %.2f", h.Stat(StDR), h.Stat(StFire), h.Stat(StSpeed))
	}
	// Levels: infinite; a choice every second level; reloads don't reroll.
	h = NewHero(4)
	h.GainXP(100000)
	if h.Level < 20 || h.Pending != h.Level/2 || len(h.Offer) != 3 {
		t.Fatalf("level %d, %d choices owed, offer %v", h.Level, h.Pending, h.Offer)
	}
	c := h.Copy()
	c.Offer = nil
	if o := c.offer(); o[0] != h.Offer[0] || o[2] != h.Offer[2] {
		t.Fatal("the offer rerolled")
	}
	for h.Pending > 0 {
		if !h.Choose(h.Offer[0]) {
			t.Fatal("choose")
		}
	}
	for _, u := range Upgrades {
		if h.Rank(u.ID) > u.Max {
			t.Fatalf("%s past its limit", u.Name)
		}
	}
	if h.Choose("vitality") {
		t.Fatal("nothing owed, nothing to choose")
	}
}

// TestAdventure (spec §3, §12, §16, §18): loot drops into the bag, each
// encounter rolls loot once ever, a tier clear guarantees gear and moves
// the checkpoint, the camp waits for Continue, and gear makes the
// character stronger in the fights.
func TestAdventure(t *testing.T) {
	h := NewHero(21)
	r := NewAdventure(h, "2026-12-13")
	r.SetInput(FireInput{Attack: true})
	for r.Tick < 60*60*10 && !r.CampWait {
		r.HP = r.MaxHP
		r.Step()
	}
	if !r.CampWait || h.Tier != 2 || len(h.Looted) != RaidEncounters+1 || len(h.Bag) == 0 || h.Level < 2 || !r.Saved {
		t.Fatalf("camp %v, checkpoint %d, rolled %d, bag %d, level %d", r.CampWait, h.Tier, len(h.Looted), len(h.Bag), h.Level)
	}
	got := len(h.Bag)
	tk := r.Tick
	r.Step()
	if r.Tick != tk {
		t.Fatal("the camp waits")
	}
	r.Continue()
	if r.Tier != 2 || r.Enc != 0 || r.CampWait {
		t.Fatal("Continue starts the next tier")
	}
	// Replaying tier 1 can't drop again.
	h.Tier = 1
	r2 := NewAdventure(h, "2026-12-13")
	r2.SetInput(FireInput{Attack: true})
	for r2.Tick < 60*60*10 && !r2.CampWait {
		r2.HP = r2.MaxHP
		r2.Step()
	}
	if len(h.Bag) != got {
		t.Fatalf("tier 1 dropped again (%d → %d)", got, len(h.Bag))
	}
	// Gear helps: the same bot lasts longer geared than naked at tier 4.
	naked, geared := 0, 0
	for seed := uint64(1); seed <= 6; seed++ {
		for _, gear := range []bool{false, true} {
			hh := NewHero(seed)
			hh.Tier = 4
			if gear {
				for i := range hh.Equip {
					hh.Equip[i] = &Gear{Slot: i, ILvl: 40, Stats: []Stat{{StHP, 25}, {StDR, 0.08}, {StFire, 0.15}, {StPoison, 0.1}}}
				}
				hh.Upgrades["regen"] = 2
			}
			rr := NewAdventure(hh, "x")
			for !rr.Dead && rr.Tick < 60*400 && !rr.CampWait {
				x, y := raidBot(rr)
				rr.SetInput(FireInput{Mouse: true, MX: x, MY: y, Attack: true})
				rr.Step()
			}
			if gear {
				geared += rr.Completed
			} else {
				naked += rr.Completed
			}
		}
	}
	if geared <= naked {
		t.Fatalf("gear didn't help: %d vs %d encounters", geared, naked)
	}
}

// TestLegendaryEffects (spec §14): each works, none makes you invulnerable.
func TestLegendaryEffects(t *testing.T) {
	wear := func(leg string) (*Hero, *RaidRun) {
		h := NewHero(1)
		l := LegendaryByID(leg)
		h.Equip[l.Slot] = &Gear{Slot: l.Slot, Rarity: Legendary, Legendary: leg}
		r := NewAdventure(h, "x")
		r.Phase = "fight"
		return h, r
	}
	h, r := wear("phoenix")
	r.HP = 5
	r.take(50, "fire")
	if r.HP <= 0 || h.Phoenix != 1 {
		t.Fatal("the Phoenix saves a fatal hit")
	}
	r.HP = 5
	r.take(50, "fire")
	if r.HP > 0 {
		t.Fatal("only once every five tiers")
	}
	_, r = wear("flamewalker")
	r.take(30, "fire")
	r.take(30, "fire")
	if r.HP != r.MaxHP {
		t.Fatal("Flamewalker: fire immunity")
	}
	r.Imm[StFire] = 0
	r.take(30, "fire")
	if r.HP == r.MaxHP {
		t.Fatal("…on a cooldown")
	}
	_, r = wear("aegis")
	r.hurt(30, "panther")
	if r.HP != r.MaxHP {
		t.Fatal("Frozen Aegis absorbs a hit")
	}
	r.Inv = 0
	r.hurt(30, "panther")
	if r.HP == r.MaxHP {
		t.Fatal("…one every 15 seconds")
	}
	_, r = wear("lastlight")
	r.take(r.MaxHP*0.85, "zombie")
	if r.Shield != 30 {
		t.Fatalf("Last Light's shield %.0f", r.Shield)
	}
	_, r = wear("shadowstep")
	x := r.X
	r.SetInput(FireInput{Dir: DirRight, Act: true})
	r.Step()
	if r.X-x < 0.1 || r.Ready("blink") {
		t.Fatal("Shadowstep teleports, then cools down")
	}
	// Everything at once still dies to enough damage.
	h = NewHero(1)
	for _, l := range Legendaries {
		h.Equip[l.Slot] = &Gear{Slot: l.Slot, Legendary: l.ID}
	}
	h.Upgrades["cheatdeath"] = 1
	r = NewAdventure(h, "x")
	r.Phase = "fight"
	for i := 0; i < 60*60 && r.HP > 0; i++ {
		r.Inv = 0
		r.hurt(40, "panther")
		r.Step()
		r.Phase = "fight"
	}
	if r.HP > 0 {
		t.Fatal("legendary combinations made the character invulnerable")
	}
}

// TestLootStaysVisible (founder, 2026-12-14: "I'm not seeing the bosses
// dropping any loot?"): a drop lies on the floor through the next boss's
// whole intro instead of vanishing 0.6 s after it fell.
func TestLootStaysVisible(t *testing.T) {
	h := NewHero(21)
	r := NewAdventure(h, "2026-12-13")
	r.SetInput(FireInput{Attack: true})
	for r.Tick < 60*60*10 && len(r.Drops) == 0 && !r.CampWait {
		r.HP = r.MaxHP
		r.Step()
	}
	if len(r.Drops) == 0 {
		t.Fatal("no boss dropped anything in a whole tier")
	}
	r.X, r.Y = 0.02, 0.98 // nowhere near it
	for r.Phase == "announce" && r.PhaseT < RaidAnnounce-0.1 {
		r.HP = r.MaxHP
		r.Step()
	}
	if len(r.Drops) == 0 {
		t.Fatalf("the drop vanished %.1f s into the intro", r.PhaseT)
	}
}
