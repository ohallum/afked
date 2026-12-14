package arcade

import (
	"math"
	"testing"
)

// TestRaidFair (Endless Raid spec §6, §13): every ground effect that hurts
// warns first, enemies show where they spawn before they move, nothing
// spawns on the player, counts stay capped; a seed is the same raid for
// everyone and a logged run replays to the same score.
func TestRaidFair(t *testing.T) {
	for _, tier := range []int{1, 6, 12, 30} {
		for enc := 1; enc <= RaidEncounters; enc++ {
			r := NewRaid(uint64(enc*31+tier), false, enc, tier)
			for r.Tick < 60*24 && !r.Dead {
				r.SetInput(FireInput{Mouse: true, MX: 0.5 + 0.4*math.Cos(r.T()), MY: 0.5 + 0.4*math.Sin(r.T()*1.3)})
				before, enc0 := len(r.Enemies), r.Enc
				r.Step()
				if r.Enc != enc0 || len(r.Enemies) < before || r.Phase != "fight" {
					before = len(r.Enemies)
				}
				for _, z := range r.Zones {
					if z.Dmg > 0 && z.Warn < 0.7 {
						t.Fatalf("%s tier %d: a %s %s zone warns only %.2fs", Encounters[enc-1].Name, tier, z.Kind, z.Shape, z.Warn)
					}
				}
				for _, e := range r.Enemies[before:] {
					if e.Ready-r.T() < 0.8 {
						t.Fatalf("%s: a %s attacks without a spawn warning", Encounters[enc-1].Name, e.Kind)
					}
				}
				if len(r.Zones) > raidMaxZones+2 || len(r.Shots) > raidMaxShots || len(r.Enemies) > raidMaxEnemies {
					t.Fatalf("%s tier %d: %d zones, %d shots, %d enemies", Encounters[enc-1].Name, tier, len(r.Zones), len(r.Shots), len(r.Enemies))
				}
			}
		}
	}
	a := NewRaid(42, true, 0, 1)
	dirs := []uint8{DirLeft, DirUp, DirRight, DirDown, DirLeft | DirUp}
	for a.Tick < 60*600 && !a.Dead {
		if a.Tick%45 == 0 {
			a.SetInput(FireInput{Dir: dirs[(a.Tick/45)%len(dirs)]})
		}
		a.Step()
	}
	if !a.Dead {
		t.Fatal("a wandering player survived ten minutes")
	}
	if got := ReplayFire(42, a.Log, a.Tick+10); got != a.Score() {
		t.Fatalf("replay %d, run %d", got, a.Score())
	}
	b, c := NewRaid(7, true, 0, 1), NewRaid(7, true, 0, 1)
	for b.Tick < 60*20 {
		b.Step()
		c.Step()
	}
	if len(b.Zones) != len(c.Zones) || b.HP != c.HP || (len(b.Zones) > 0 && b.Zones[0].X != c.Zones[0].X) {
		t.Fatal("same seed, different raid")
	}
}

// TestRaidDodgeable: a bot that steps away from what's about to hurt clears
// more encounters than one that stands still: the raid rewards play.
func TestRaidDodgeable(t *testing.T) {
	still, dodge := 0, 0
	for seed := uint64(1); seed <= 12; seed++ {
		a := NewRaid(seed, true, 0, 1)
		for !a.Dead && a.Tick < 60*400 {
			a.Step()
		}
		still += a.Score()
		b := NewRaid(seed, true, 0, 1)
		for !b.Dead && b.Tick < 60*400 {
			x, y := raidBot(b)
			b.SetInput(FireInput{Mouse: true, MX: x, MY: y})
			b.Step()
		}
		dodge += b.Score()
	}
	if dodge <= still*3/2 {
		t.Fatalf("dodging (%d) isn't much better than standing still (%d)", dodge, still)
	}
}

// raidBot: the nearby point with the least danger soon.
func raidBot(r *RaidRun) (float64, float64) {
	best, bx, by := math.MaxFloat64, r.X, r.Y
	for gx := 0.05; gx < 1; gx += 0.075 {
		for gy := 0.05; gy < 1; gy += 0.075 {
			d := math.Hypot(gx-r.X, gy-r.Y) * 3
			for _, b := range r.Blocks {
				if gx > b.X-0.03 && gx < b.X+b.W+0.03 && gy > b.Y-0.03 && gy < b.Y+b.H+0.03 {
					d += 100
				}
			}
			for _, z := range r.Zones {
				if z.Dmg > 0 && r.ZonePhase(z) >= 1 && r.inZone(z, gx, gy) {
					d += 20
				}
				if z.Label == "safe" && r.Bomb > 0 && r.inZone(z, gx, gy) {
					d -= 30
				}
			}
			for _, e := range r.Enemies {
				if k := math.Hypot(gx-e.X, gy-e.Y); k < e.R+0.12 {
					d += 15 * (e.R + 0.12 - k) / 0.12
				}
			}
			for _, s := range r.Shots {
				for _, dt := range []float64{0.1, 0.3} {
					if math.Hypot(gx-(s.X+s.VX*dt), gy-(s.Y+s.VY*dt)) < 0.06 {
						d += 8
					}
				}
			}
			for _, p := range r.Pickups {
				if math.Hypot(gx-p.X, gy-p.Y) < 0.05 && (p.Kind != "potion" && p.Kind != "greater" || r.HP < 80) {
					d -= 6
				}
			}
			if len(r.Blocks) > 0 && r.ExposedAt(gx, gy) {
				d += 12
			}
			if r.Polarity != 0 && (r.Polarity > 0) != (gx < 0.5) {
				d += 10
			}
			if d < best {
				best, bx, by = d, gx, gy
			}
		}
	}
	return bx, by
}

// TestRaidTiers (spec §5, §6): tier names, scaling with soft caps, and
// abilities that unlock 3, 5, 8 and 11.
func TestRaidTiers(t *testing.T) {
	for tier, want := range map[int]string{1: "Raid Finder", 4: "Mythic", 7: "Certified Sweat", 9: "Certified Sweat", 10: "No-Lifer", 15: "Raid God", 30: "Ascended", 50: "Immortal", 100: "Endless Prestige 1", 102: "Endless Prestige 3"} {
		if got := TierName(tier); got != want {
			t.Errorf("tier %d: %q, want %q", tier, got, want)
		}
	}
	prev := [4]float64{0, 0, 10, 10}
	for tier := 1; tier <= 300; tier++ {
		s, d, p, w := tierSpeed(tier), tierDamage(tier), tierPotion(tier), tierWarn(tier)
		if s < prev[0] || d < prev[1] || p > prev[2] || w > prev[3] {
			t.Fatalf("tier %d: scaling must only get harder", tier)
		}
		if s > 4.4 || d > 8.0 || p < 0.4 || w != 2.4 {
			t.Fatalf("tier %d: past the soft caps (speed %.2f, damage %.2f, potions %.2f, warning %.2f)", tier, s, d, p, w)
		}
		prev = [4]float64{s, d, p, w}
	}
	// Faster, not shorter (founder, 2026-12-14): warnings keep their
	// length, mechanics come more often, damage grows 15% a tier.
	if math.Abs(tierDamage(2)-1.15) > 1e-9 || tierDensity(5) <= tierDensity(4) {
		t.Fatalf("damage %.3f at tier 2, density %.2f→%.2f", tierDamage(2), tierDensity(4), tierDensity(5))
	}
	for _, tier := range []int{1, 8, 20} {
		r := NewRaid(3, false, 4, tier) // Living Bomb
		for k := 0; k < int(12/Tick) && r.Bomb == 0; k++ {
			r.Step()
		}
		if r.Bomb < 4.3 {
			t.Fatalf("tier %d: Living Bomb's countdown %.2f s shrank", tier, r.Bomb)
		}
	}
	if len(Encounters) != RaidEncounters || Encounters[0].Name != "Don't Stand in the Fire" || Encounters[19].Name != "Everything Is on Fire" {
		t.Fatal("the raid opens with Don't Stand in the Fire and ends with Everything Is on Fire")
	}
	for _, e := range Encounters {
		if len(e.Extras) < 2 || e.Hint == "" || e.Announce == "" {
			t.Errorf("%s: needs abilities to unlock, a hint and an announcement", e.Name)
		}
		r := NewRaid(1, false, e.ID, 2)
		if r.extras() != 0 {
			t.Errorf("%s: tier 2 is the primary mechanic only", e.Name)
		}
		r = NewRaid(1, false, e.ID, 3)
		if r.extras() != 1 || len(r.New) != 1 {
			t.Errorf("%s: tier 3 unlocks one ability and announces it (%v)", e.Name, r.New)
		}
		if NewRaid(1, false, e.ID, 11).extras() != len(e.Extras) {
			t.Errorf("%s: tier 11 has everything", e.Name)
		}
	}
	for _, sc := range []int{0, 999, 1000, 19500, 20000, 41234} {
		tier, enc := RaidScore(sc)
		if (tier-1)*RaidEncounters+enc-1 != sc/1000 {
			t.Fatalf("score %d reads back as tier %d encounter %d", sc, tier, enc)
		}
	}
}

// TestRaidEndless (spec §4, §7): twenty encounters, a camp that heals,
// then the next tier, forever; healing never passes 100; Decimate never
// kills; Inevitable Doom blocks healing; practice repeats one encounter.
func TestRaidEndless(t *testing.T) {
	r := NewRaid(9, true, 0, 1)
	r.SetInput(FireInput{Attack: true}) // attacking: bosses go down (2026-12-14)
	sawCamp := false
	for r.Tier < 3 && r.Tick < 60*60*20 {
		r.HP = RaidMaxHP // an unkillable tester
		r.Step()
		sawCamp = sawCamp || r.Phase == "camp"
		if r.HP > RaidMaxHP {
			t.Fatal("healed past 100")
		}
	}
	if r.Tier != 3 || r.Completed != 2*RaidEncounters || !sawCamp {
		t.Fatalf("tier %d, %d cleared, camp %v", r.Tier, r.Completed, sawCamp)
	}
	d := NewRaid(1, false, 14, 1) // Decimate
	d.HP = 3
	for d.Tick < 60*8 {
		d.Step()
	}
	if d.Dead && d.Cause == "decimate" {
		t.Fatal("Decimate killed")
	}
	doom := NewRaid(1, false, 17, 1)
	doom.HP = 50
	doom.heal(25)
	if doom.HP != 50 {
		t.Fatal("Inevitable Doom must block healing")
	}
	p := NewRaid(1, false, 5, 1)
	p.SetInput(FireInput{Attack: true})
	for p.Tick < 60*60 {
		p.HP = RaidMaxHP
		p.Step()
	}
	if p.Enc != 4 || p.Completed < 2 {
		t.Fatalf("practice moved on to encounter %d", p.Enc+1)
	}
}

// TestRaidReadable (founder, 2026-12-13: "I don't understand how the +
// minus boss fight works… and the 4 horseman one"): both now follow a
// rule you can see. Polarity Shift: only the half that doesn't match your
// charge blows, so standing on your own sign's side never hurts. The Four
// Marks: one lit corner is safe and the next one moves clockwise to an
// adjacent corner, so following the safe corner never hurts.
func TestRaidReadable(t *testing.T) {
	r := NewRaid(3, false, 15, 1)
	for r.Tick < 60*40 {
		x := 0.25
		if r.Polarity < 0 {
			x = 0.75
		}
		r.SetInput(FireInput{Mouse: true, MX: x, MY: 0.5})
		r.Step()
		if r.Cause == "polarity" || r.DamageTaken > 0 {
			t.Fatalf("standing on your own sign's side hurt (%s)", r.Cause)
		}
	}
	m := NewRaid(4, false, 16, 1)
	last, done, seen := -1, 0, false
	for m.Tick < 60*40 {
		if m.Completed != done { // practice restarts the encounter (and its rotation)
			last, done = -1, m.Completed
		}
		// Stand in the corner of the most recent safe zone that's active.
		safe := -1 // walk to the corner marked NEXT as soon as it glows
		for _, z := range m.Zones {
			if z.Shape == "quad" && m.ZonePhase(z) >= 1 {
				safe = z.Q
			}
		}
		if safe >= 0 {
			if last >= 0 && safe != last {
				order := []int{0, 1, 3, 2}
				i := 0
				for k, q := range order {
					if q == last {
						i = k
					}
				}
				if order[(i+1)%4] != safe {
					t.Fatalf("the safe corner jumped from %d to %d (not clockwise)", last, safe)
				}
			}
			last, seen = safe, true
			m.SetInput(FireInput{Mouse: true, MX: 0.25 + 0.5*float64(safe&1), MY: 0.25 + 0.5*float64(safe>>1)})
		}
		m.Step()
		if m.DamageTaken > 0 { // tier 1: the corners are the only hazard
			t.Fatal("following the safe corner hurt")
		}
	}
	if !seen {
		t.Fatal("no safe corner appeared")
	}
}

// TestRaidClockWaitsForIntro (audit 2026-12-14 P2): the raid's clock
// doesn't run during the encounter intro's count.
func TestRaidClockWaitsForIntro(t *testing.T) {
	r := NewRaid(1, false, 0, 1)
	if r.Phase != "announce" {
		t.Skipf("starts in %q", r.Phase)
	}
	for r.Phase == "announce" {
		r.Step()
	}
	if r.FightT != 0 {
		t.Fatalf("clock ran %.2f s during the intro", r.FightT)
	}
	for i := 0; i < int(1/Tick); i++ {
		r.Step()
	}
	if r.FightT < 0.9 {
		t.Fatalf("clock %.2f s after a second of fighting", r.FightT)
	}
}

// TestPracticeRoundsStartFull (audit 2026-12-14 P2): each practice round
// starts at full health.
func TestPracticeRoundsStartFull(t *testing.T) {
	r := NewRaid(1, false, 6, 3) // Living Bomb, tier 3
	r.HP = 4
	r.endEncounter()
	if r.HP != r.MaxHP || r.Completed != 1 {
		t.Fatalf("HP %v after a practice round", r.HP)
	}
}

// TestPracticeCanFail (audit 2026-12-14 v0.81.1 P0-3): standing still
// through Living Bomb practice loses HP at each detonation and fails on
// the third, instead of clearing round after round at full HP.
func TestPracticeCanFail(t *testing.T) {
	lb := 0
	for i, e := range Encounters {
		if e.Name == "Living Bomb" {
			lb = i + 1
		}
	}
	r := NewRaid(5, false, lb, 1)
	lost := false
	for k := 0; k < int(120/Tick) && !r.Dead; k++ {
		hp := r.HP
		r.Step()
		lost = lost || r.HP < hp
	}
	if !lost || !r.Dead || r.Strikes != PracticeStrikes || r.Cause != "living bomb" || r.Completed != 0 {
		t.Fatalf("standing still: lost HP %v, dead %v, strikes %d, cause %q, cleared %d", lost, r.Dead, r.Strikes, r.Cause, r.Completed)
	}
	// Dodging every bomb while attacking clears rounds and costs no strike.
	r = NewRaid(5, false, lb, 1)
	r.SetInput(FireInput{Attack: true})
	for k := 0; k < int(80/Tick); k++ {
		for _, z := range r.Zones {
			if z.Label == "safe" {
				r.X, r.Y = z.X, z.Y
			}
		}
		r.Step()
	}
	if r.Dead || r.Strikes != 0 || r.Completed < 2 {
		t.Fatalf("dodging: dead %v, strikes %d, cleared %d", r.Dead, r.Strikes, r.Completed)
	}
}

// TestBossFight (founder, 2026-12-14): an encounter ends when its boss
// reaches 0 HP, not on a timer; holding Space drains mana and damages it,
// slowing you; letting go regenerates mana; mana potions refill it.
func TestBossFight(t *testing.T) {
	r := NewRaid(3, false, 1, 1)
	for r.Phase != "fight" {
		r.Step()
	}
	for k := 0; k < int(30/Tick); k++ { // idle: the boss doesn't fall
		r.HP = RaidMaxHP
		r.Step()
	}
	if r.Completed != 0 || r.BossHP != r.BossMax {
		t.Fatalf("idle for 30 s: cleared %d, boss %.0f/%.0f", r.Completed, r.BossHP, r.BossMax)
	}
	r.SetInput(FireInput{Attack: true})
	m0, b0 := r.Mana, r.BossHP
	r.Step()
	if !r.Channeling || r.Mana >= m0 || r.BossHP >= b0 {
		t.Fatalf("attacking: channeling %v, mana %.1f→%.1f, boss %.1f→%.1f", r.Channeling, m0, r.Mana, b0, r.BossHP)
	}
	for k := 0; k < int(60/Tick) && r.Completed == 0; k++ {
		r.HP = RaidMaxHP
		r.Step()
	}
	if r.Completed != 1 {
		t.Fatal("attacking brings the boss down")
	}
	// Slower while casting.
	a, b := NewRaid(3, false, 1, 1), NewRaid(3, false, 1, 1)
	for a.Phase != "fight" {
		a.Step()
		b.Step()
	}
	a.SetInput(FireInput{Dir: DirRight})
	b.SetInput(FireInput{Dir: DirRight, Attack: true})
	x0 := a.X
	a.Step()
	b.Step()
	if !(b.X-x0 < a.X-x0) {
		t.Fatal("channeling slows you")
	}
	// A mana potion refills.
	c := NewRaid(3, false, 1, 1)
	for c.Phase != "fight" {
		c.Step()
	}
	c.Mana = 10
	c.Pickups = append(c.Pickups, &Pickup{Kind: "mana", X: c.X, Y: c.Y, End: c.T() + 5})
	c.Step()
	if c.Mana < 10+RaidManaPotion-1 || c.ManaPots != 1 {
		t.Fatalf("mana potion: %.0f", c.Mana)
	}
	// Spell power and level raise Adventure damage.
	h := NewHero(1)
	adv := NewAdventure(h, "x")
	base := adv.DPS()
	h.Level = 10
	if adv.DPS() <= base {
		t.Fatal("levels raise damage")
	}
}
