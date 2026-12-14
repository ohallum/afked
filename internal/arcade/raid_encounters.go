package arcade

import "math"

// Encounter is one boss of the raid (spec §26: data, not engine).
type Encounter struct {
	ID       int
	Name     string // AFKed's own name for it
	Announce string // the raid warning
	Arena    string // molten, dragon, jungle, desert, necropolis, frozen, void
	Hint     string // what to do, for practice
	Setup    func(r *RaidRun)
	Tick     func(r *RaidRun)
	Borrow   func(r *RaidRun) // a lighter version other encounters borrow (tier 16+)
	Extras   []Ability
}

// Ability is an additional mechanic that unlocks at a tier.
type Ability struct {
	Announce string
	Tier     int // set by init from its place: 3, 5, 8, then 11
	Tick     func(r *RaidRun)
}

func init() {
	Encounters = encounterList()
	unlock := []int{3, 5, 8, 11}
	for i := range Encounters {
		Encounters[i].ID = i + 1
		for j := range Encounters[i].Extras {
			Encounters[i].Extras[j].Tier = unlock[min(j, len(unlock)-1)]
		}
	}
}

// Fire pools, the signature mechanic (also borrowed by others).
func firePools(r *RaidRun, period float64) {
	if r.every("fire", period) {
		x, y := r.free(0.06)
		r.pool("fire", x, y, r.rng.Range(0.08, 0.13), 3, 28)
	}
}

func meteors(r *RaidRun, period float64) {
	if r.every("meteor", period) {
		x, y := r.free(0.0)
		r.blast("fire", x, y, 0.09, 22)
	}
}

// Encounters: the raid, in order. Don't Stand in the Fire opens it and
// Everything Is on Fire ends it, always (spec §4).
var Encounters []Encounter

func encounterList() []Encounter {
	return []Encounter{
		{Name: "Don't Stand in the Fire", Announce: "DON'T STAND IN THE FIRE!", Arena: "molten",
			Hint: "Pools glow orange before they ignite. Step out before they turn red.",
			Tick: func(r *RaidRun) { firePools(r, 0.9) }, Borrow: func(r *RaidRun) { firePools(r, 2.2) },
			Extras: []Ability{
				{Announce: "THE FIRE IS SPREADING!", Tick: func(r *RaidRun) {
					if r.every("expand", 2.2) {
						x, y := r.free(0.1)
						r.zone(Zone{Shape: "circle", X: x, Y: y, R: 0.04, VR: 0.05, Life: 3, Dmg: 28, Kind: "fire"})
					}
				}},
				{Announce: "METEORS INCOMING!", Tick: func(r *RaidRun) { meteors(r, 1.6) }},
				{Announce: "THE FIRE FOLLOWS YOU!", Tick: func(r *RaidRun) {
					if r.every("under", 2.4) {
						r.pool("fire", r.X, r.Y, 0.08, 2.5, 28) // under the player, with a warning
					}
				}},
				{Announce: "A FIRE ELEMENTAL AWAKENS!", Tick: func(r *RaidRun) {
					if r.once("elemental", 1) {
						r.spawn("elemental", "chase", 0.03, 0.16, 18, true)
					}
				}},
				{Announce: "THE SAFE ZONE IS SHRINKING!", Tick: func(r *RaidRun) {
					if r.once("shrink", 2) {
						r.zone(Zone{Shape: "outside", X: 0.5, Y: 0.5, R: 0.72, VR: -0.06, Life: 6, Dmg: 30, Kind: "fire"})
					}
				}},
			}},
		{Name: "The Safety Dance", Announce: "DO THE SAFETY DANCE!", Arena: "necropolis",
			Hint: "Four lanes. Three erupt, one is safe, and the safe lane moves in order. Dance with it.",
			Tick: func(r *RaidRun) {
				period := 2.6
				if r.On(0) {
					period = 1.9
				}
				if r.every("dance", period) {
					step := int(r.clock["danceN"])
					seq := []int{0, 1, 2, 3, 2, 1}
					safe := seq[step%len(seq)]
					r.clock["danceN"]++
					for q := 0; q < 4; q++ {
						if q != safe {
							r.zone(Zone{Shape: "strip", Q: q, Life: 0.45, Burst: true, Dmg: 30, Kind: "nature", Warn: math.Max(1.1, tierWarn(r.Tier)*0.75)})
						}
					}
				}
			},
			Borrow: func(r *RaidRun) {
				if r.every("danceB", 4) {
					q := r.rng.Intn(4)
					r.zone(Zone{Shape: "strip", Q: q, Life: 0.45, Burst: true, Dmg: 22, Kind: "nature"})
				}
			},
			Extras: []Ability{
				{Announce: "THE DANCE SPEEDS UP!"},
				{Announce: "PLAGUE CLOUDS LINGER!", Tick: func(r *RaidRun) {
					if r.every("plague", 3) {
						x, y := r.free(0.12)
						r.pool("poison", x, y, 0.07, 4, 18)
					}
				}},
				{Announce: "THE FLOOR IS ERUPTING!", Tick: func(r *RaidRun) { firePools(r, 2.4) }},
			}},
		{Name: "Deep Breath", Announce: "DEEP BREATH INCOMING!", Arena: "dragon",
			Hint: "A wide band of flame sweeps one way across the room. Read the warning and get out of its path.",
			Tick: func(r *RaidRun) {
				if r.every("breath", 3.2) {
					w := 0.36
					if r.rng.Intn(2) == 0 { // a horizontal band
						y := r.rng.Range(0, 1-w)
						r.zone(Zone{Shape: "rect", X: 0, Y: y, W: 1, H: w, Life: 0.6, Burst: true, Dmg: 34, Kind: "fire"})
					} else {
						x := r.rng.Range(0, 1-w)
						r.zone(Zone{Shape: "rect", X: x, Y: 0, W: w, H: 1, Life: 0.6, Burst: true, Dmg: 34, Kind: "fire"})
					}
				}
			},
			Borrow: func(r *RaidRun) {
				if r.every("breathB", 5) {
					r.zone(Zone{Shape: "rect", X: 0, Y: r.rng.Range(0, 0.7), W: 1, H: 0.28, Life: 0.6, Burst: true, Dmg: 26, Kind: "fire"})
				}
			},
			Extras: []Ability{
				{Announce: "THE WHELPS ARE HATCHING!", Tick: func(r *RaidRun) {
					if r.every("whelp", 1.6) { // and they keep coming
						r.spawn("whelp", "chase", 0.018, 0.22, 10, true)
					}
				}},
				{Announce: "FIREBALLS!", Tick: func(r *RaidRun) {
					if r.every("fireball", 1.4) {
						r.shot("fire", true, 0.45, 14)
					}
				}},
				{Announce: "THE GROUND IS BURNING!", Tick: func(r *RaidRun) { firePools(r, 2) }},
				{Announce: "THE BROOD IS FRENZIED!", Tick: func(r *RaidRun) {
					if r.every("frenzy", 1.2) {
						r.spawn("whelp", "chase", 0.016, 0.3, 10, true)
					}
				}},
			}},
		{Name: "Living Bomb", Announce: "YOU ARE THE BOMB!", Arena: "molten",
			Hint: "A countdown sits on you. Reach the marked containment ring before it hits zero.",
			Tick: func(r *RaidRun) {
				if r.Bomb == 0 && r.every("bomb", 4.6) {
					r.Bomb = math.Max(2.5, 4.5-0.1*float64(r.Tier))
					x, y := r.free(0.3)
					z := Zone{Shape: "circle", X: x, Y: y, R: 0.1, Life: r.Bomb + 0.3, Warn: 0.01, Kind: "arcane", Label: "safe"}
					if r.On(2) {
						z.VX, z.VY = r.rng.Range(-0.06, 0.06), r.rng.Range(-0.06, 0.06)
					}
					r.Zones = append(r.Zones, &Zone{})
					r.Zones = r.Zones[:len(r.Zones)-1]
					z.Start = r.T()
					r.Zones = append(r.Zones, &z)
				}
			},
			Borrow: func(r *RaidRun) { meteors(r, 3) },
			Extras: []Ability{
				{Announce: "INFERNO PULSES!", Tick: func(r *RaidRun) {
					if r.every("inferno", 3.4) {
						r.zone(Zone{Shape: "ring", X: 0.5, Y: 0.5, R0: 0.18, R: 0.32, Life: 0.5, Burst: true, Dmg: 22, Kind: "fire"})
					}
				}},
				{Announce: "THE FIRE SPREADS!", Tick: func(r *RaidRun) { firePools(r, 2) }},
				{Announce: "THE SAFE ZONE MOVES!"},
			}},
		{Name: "Burning Adrenaline", Announce: "BURNING ADRENALINE!", Arena: "dragon",
			Hint:  "You're fast and burning. Keep grabbing potions while you dodge.",
			Setup: func(r *RaidRun) {},
			Tick: func(r *RaidRun) {
				if r.once("adrenaline", 0) {
					r.Haste = r.Dur()
				}
				if r.every("adrPotion", 2) {
					x, y := r.free(0.15)
					r.Pickups = append(r.Pickups, &Pickup{Kind: "potion", X: x, Y: y, Born: r.T(), End: r.T() + 4})
				}
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "FIRE NOVA!", Tick: func(r *RaidRun) {
					if r.every("nova", 3) {
						r.zone(Zone{Shape: "ring", X: 0.5, Y: 0.5, R0: 0.05, R: 0.12, VR: 0.3, Life: 1.2, Burst: true, Dmg: 20, Kind: "fire"})
					}
				}},
				{Announce: "FLAME BREATH!", Tick: func(r *RaidRun) {
					if r.every("adrBreath", 3.5) {
						r.zone(Zone{Shape: "rect", X: r.rng.Range(0, 0.7), Y: 0, W: 0.3, H: 1, Life: 0.5, Burst: true, Dmg: 26, Kind: "fire"})
					}
				}},
				{Announce: "INCOMING!", Tick: func(r *RaidRun) {
					if r.every("adrShot", 1) {
						r.shot("fire", false, 0.5, 12)
					}
				}},
			}},
		{Name: "Flame Buffet", Announce: "BREAK LINE OF SIGHT!", Arena: "dragon",
			Hint: "Standing in view of the flame stacks burning. Hide behind a pillar to let it fade.",
			Setup: func(r *RaidRun) {
				r.Origin = [2]float64{0.5, 0.02}
				r.Blocks = []Block{{0.18, 0.4, 0.1, 0.1}, {0.45, 0.55, 0.1, 0.1}, {0.72, 0.4, 0.1, 0.1}}
			},
			Tick: func(r *RaidRun) {
				if r.exposed() {
					r.Stacks += Tick * 1.6
				} else {
					r.Stacks = math.Max(0, r.Stacks-Tick*2.4)
				}
				r.burn(2.2*r.Stacks, "flame buffet")
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "SHADOW FLAME!", Tick: func(r *RaidRun) {
					if r.every("shadowflame", 3.2) {
						r.zone(Zone{Shape: "rect", X: 0, Y: r.rng.Range(0.1, 0.8), W: 1, H: 0.14, Life: 0.5, Burst: true, Dmg: 24, Kind: "shadow"})
					}
				}},
				{Announce: "THE FLAME MOVES!", Tick: func(r *RaidRun) {
					if r.every("origin", 3.5) {
						r.Origin = [2]float64{r.rng.Range(0.1, 0.9), []float64{0.02, 0.98}[r.rng.Intn(2)]}
					}
				}},
				{Announce: "THE PILLARS ARE BURNING!", Tick: func(r *RaidRun) {
					if r.every("pillarfire", 4) && len(r.Blocks) > 0 {
						b := r.Blocks[r.rng.Intn(len(r.Blocks))]
						r.pool("fire", b.X+b.W/2, b.Y+b.H+0.05, 0.07, 2.5, 26)
					}
				}},
			}},
		{Name: "Blood Siphon", Announce: "GET THE POISON BUFF!", Arena: "jungle",
			Hint: "Green vials appear before each siphon. Carry their poison when it hits, or bleed.",
			Tick: func(r *RaidRun) {
				if r.every("siphon", 5) {
					// The siphon lands two seconds after the vials.
					r.clock["siphonAt"] = r.PhaseT + math.Max(1.4, 2.4-0.05*float64(r.Tier))
					n := 1
					if r.On(3) {
						n = 3
					}
					for i := 0; i < n; i++ {
						x, y := r.free(0.15)
						r.Pickups = append(r.Pickups, &Pickup{Kind: "poison", X: x, Y: y, Born: r.T(), End: r.T() + 3})
					}
				}
				if at := r.clock["siphonAt"]; at > 0 && r.PhaseT >= at {
					r.clock["siphonAt"] = 0
					if r.PoisonBuff <= 0 {
						r.Inv = 0
						r.hurt(30, "blood siphon")
					}
				}
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "THE SONS ARE COMING!", Tick: func(r *RaidRun) {
					if r.every("sons", 2.6) {
						r.spawn("son", "chase", 0.022, 0.15, 14, true)
					}
				}},
				{Announce: "POISON CLOUDS!", Tick: func(r *RaidRun) {
					if r.every("bsCloud", 2.6) {
						x, y := r.free(0.1)
						r.pool("poison", x, y, 0.08, 3.5, 18)
					}
				}},
				{Announce: "BLOOD BOLTS!", Tick: func(r *RaidRun) {
					if r.every("bloodbolt", 1.3) {
						r.shot("blood", true, 0.42, 12)
					}
				}},
				{Announce: "MORE VIALS, LESS TIME!"},
			}},
		{Name: "Marked for Death", Announce: "THE PANTHERS ARE COMING!", Arena: "jungle",
			Hint: "Panthers hunt you down. Keep moving and use the space.",
			Tick: func(r *RaidRun) {
				if r.every("panther", 2.9) {
					r.spawn("panther", "chase", 0.02, 0.2, 14, true)
				}
			},
			Borrow: func(r *RaidRun) {
				if r.every("pantherB", 4) {
					r.spawn("panther", "chase", 0.02, 0.18, 12, true)
				}
			},
			Extras: []Ability{
				{Announce: "THEY'RE FASTER NOW!", Tick: func(r *RaidRun) {
					if r.every("fastpanther", 4) {
						r.spawn("panther", "chase", 0.018, 0.28, 14, true)
					}
				}},
				{Announce: "AMBUSH!", Tick: func(r *RaidRun) {
					if r.every("ambush", 4) {
						for i := 0; i < 3; i++ {
							r.spawn("panther", "chase", 0.018, 0.2, 12, false)
						}
					}
				}},
				{Announce: "DARKNESS FALLS!"},
			}},
		{Name: "Whirlwind", Announce: "AVOID THE WHIRLWIND!", Arena: "desert",
			Hint: "Spinning guards roam the room. Their blades hurt on contact.",
			Setup: func(r *RaidRun) {
				for i := 0; i < 3; i++ {
					r.spawn("spinner", "wander", 0.05, 0.22, 16, false)
				}
			},
			Tick: func(r *RaidRun) {},
			Borrow: func(r *RaidRun) {
				if r.once("spinB", 0.5) {
					r.spawn("spinner", "wander", 0.045, 0.2, 14, false)
				}
			},
			Extras: []Ability{
				{Announce: "MORE GUARDS!", Tick: func(r *RaidRun) {
					if r.once("moreguards", 1) {
						r.spawn("spinner", "wander", 0.05, 0.22, 16, false)
						r.spawn("spinner", "wander", 0.05, 0.22, 16, false)
					}
				}},
				{Announce: "FRENZY!", Tick: func(r *RaidRun) {
					if r.once("spinfrenzy", 5) {
						for _, e := range r.Enemies {
							e.Speed *= 1.5
						}
					}
				}},
				{Announce: "THEY'RE HUNTING YOU!", Tick: func(r *RaidRun) {
					if r.once("spinchase", 3) && len(r.Enemies) > 0 {
						r.Enemies[0].Mode = "chase"
					}
				}},
			}},
		{Name: "Sand Traps", Announce: "WATCH YOUR FEET!", Arena: "desert",
			Hint: "Traps erupt where you stand. Keep moving.",
			Tick: func(r *RaidRun) {
				if r.every("sand", 1.3) {
					rad := 0.07
					if r.On(0) {
						rad = 0.1
					}
					r.blast("sand", r.X, r.Y, rad, 20)
				}
			},
			Borrow: func(r *RaidRun) {
				if r.every("sandB", 2.6) {
					r.blast("sand", r.X, r.Y, 0.07, 16)
				}
			},
			Extras: []Ability{
				{Announce: "BIGGER ERUPTIONS!"},
				{Announce: "QUICKSAND!", Tick: func(r *RaidRun) {
					if r.every("quicksand", 3) {
						x, y := r.free(0.12)
						r.zone(Zone{Shape: "circle", X: x, Y: y, R: 0.1, Life: 5, Dmg: 4, Kind: "sand"})
					}
				}},
				{Announce: "SWEEPING SANDS!", Tick: func(r *RaidRun) {
					if r.every("sandsweep", 4) {
						r.zone(Zone{Shape: "rect", X: -0.3, Y: r.rng.Range(0, 0.75), W: 0.3, H: 0.25, VX: 0.5, Life: 2.6, Dmg: 30, Kind: "sand"})
					}
				}},
				{Announce: "RAPID ERUPTIONS!", Tick: func(r *RaidRun) {
					if r.every("rapid", 0.9) {
						x, y := r.free(0.08)
						r.blast("sand", x, y, 0.08, 18)
					}
				}},
			}},
		{Name: "Dark Glare", Announce: "DON'T GET CAUGHT IN THE BEAM!", Arena: "void",
			Hint: "A beam sweeps around the centre. Stay ahead of it.",
			Setup: func(r *RaidRun) {
				r.Beams = append(r.Beams, &Beam{X: 0.5, Y: 0.5, A: r.rng.Range(0, 6.28), AV: 0.75, W: 0.016, Start: r.T(), Warn: RaidAnnounce + 1, Life: 99, Dmg: 30})
			},
			Tick: func(r *RaidRun) {},
			Borrow: func(r *RaidRun) {
				if r.once("beamB", 0.5) {
					r.Beams = append(r.Beams, &Beam{X: 0.5, Y: 0.5, A: r.rng.Range(0, 6.28), AV: 0.5, W: 0.012, Start: r.T(), Warn: 1.5, Life: 99, Dmg: 22})
				}
			},
			Extras: []Ability{
				{Announce: "EYE TENTACLES!", Tick: func(r *RaidRun) {
					if r.every("eyes", 2) {
						r.shot("void", true, 0.4, 12)
					}
				}},
				{Announce: "A SECOND GLARE!", Tick: func(r *RaidRun) {
					if r.once("beam2", 0.5) {
						r.Beams = append(r.Beams, &Beam{X: 0.5, Y: 0.5, A: r.rng.Range(0, 6.28), AV: -0.6, W: 0.014, Start: r.T(), Warn: 1.6, Life: 99, Dmg: 30})
					}
				}},
				{Announce: "CLAW TENTACLES!", Tick: func(r *RaidRun) {
					if r.every("claw", 3) {
						r.blast("void", r.X, r.Y, 0.08, 20)
					}
				}},
				{Announce: "THE GLARE REVERSES!", Tick: func(r *RaidRun) {
					if r.every("reverse", 4) {
						for _, b := range r.Beams {
							b.A = r.BeamAngle(b)
							b.Start, b.Warn = r.T(), 0.4
							b.AV = -b.AV
						}
					}
				}},
			}},
		{Name: "Locust Swarm", Announce: "RUN FROM THE SWARM!", Arena: "necropolis",
			Hint: "The swarm is slow but huge. Kite it around the room.",
			Setup: func(r *RaidRun) {
				r.spawn("swarm", "chase", 0.11, 0.17, 18, true)
			},
			Tick: func(r *RaidRun) {},
			Borrow: func(r *RaidRun) {
				if r.once("swarmB", 0.5) {
					r.spawn("swarm", "chase", 0.08, 0.13, 14, true)
				}
			},
			Extras: []Ability{
				{Announce: "CRYPT GUARDS!", Tick: func(r *RaidRun) {
					if r.once("guard", 1) {
						r.spawn("guard", "chase", 0.03, 0.14, 16, true)
					}
				}},
				{Announce: "SCARABS!", Tick: func(r *RaidRun) {
					if r.every("scarab", 2.3) {
						r.spawn("scarab", "chase", 0.012, 0.26, 8, true)
					}
				}},
				{Announce: "THE SWARM GROWS!", Tick: func(r *RaidRun) {
					for _, e := range r.Enemies {
						if e.Kind == "swarm" {
							e.R = math.Min(0.18, e.R+0.004*Tick)
						}
					}
				}},
			}},
		{Name: "Mutating Injection", Announce: "DROP THE POISON!", Arena: "necropolis",
			Hint: "When the countdown on you ends, a poison cloud drops where you stand. Drop it away from where you need to be.",
			Tick: func(r *RaidRun) {
				if r.Inject == 0 && r.every("inject", 3.6) {
					r.Inject = math.Max(2, 3.5-0.08*float64(r.Tier))
				}
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "SLIMES!", Tick: func(r *RaidRun) {
					if r.every("slime", 3) {
						r.spawn("slime", "chase", 0.025, 0.12, 12, true)
					}
				}},
				{Announce: "BIGGER CLOUDS!"},
				{Announce: "POISON BOLTS!", Tick: func(r *RaidRun) {
					if r.every("poisonbolt", 1.6) {
						r.shot("poison", true, 0.4, 10)
					}
				}},
			}},
		{Name: "Decimate", Announce: "DECIMATE! FIND HEALING!", Arena: "necropolis",
			Hint: "Decimate halves your health (it never kills). Grab the potions while the dead shamble after you.",
			Tick: func(r *RaidRun) {
				if r.once("decimate", 2) {
					// Never lethal: half of what's left, at least 1 HP remains.
					r.take(math.Min(r.HP/2, r.HP-1), "decimate")
					n := 3
					if r.On(2) {
						n = 2
					}
					for i := 0; i < n; i++ {
						x, y := r.free(0.2)
						r.Pickups = append(r.Pickups, &Pickup{Kind: "potion", X: x, Y: y, Born: r.T(), End: r.T() + 6})
					}
				}
				if r.every("zombie", 2.2) {
					r.spawn("zombie", "chase", 0.022, 0.1, 12, true)
				}
			},
			Borrow: func(r *RaidRun) {
				if r.every("zombieB", 3.5) {
					r.spawn("zombie", "chase", 0.022, 0.1, 10, true)
				}
			},
			Extras: []Ability{
				{Announce: "THE DEAD KEEP COMING!", Tick: func(r *RaidRun) {
					if r.every("zombie2", 1.4) {
						r.spawn("zombie", "chase", 0.02, 0.12, 12, true)
					}
				}},
				{Announce: "THEY'RE FRENZIED!", Tick: func(r *RaidRun) {
					if r.every("zfrenzy", 2.5) {
						r.spawn("zombie", "chase", 0.02, 0.2, 12, true)
					}
				}},
				{Announce: "FEWER POTIONS!"},
			}},
		{Name: "Polarity Shift", Announce: "MATCH YOUR CHARGE!", Arena: "frozen",
			Hint: "You carry a charge: + or −. The half of the room with the other sign lights up and blows. Stand on your own sign's side.",
			Setup: func(r *RaidRun) {
				// The two halves, marked with their signs (markers, not hazards).
				r.Zones = append(r.Zones, &Zone{Shape: "rect", X: 0, Y: 0, W: 0.5, H: 1, Life: 1e9, Kind: "arcane", Label: "+"},
					&Zone{Shape: "rect", X: 0.5, Y: 0, W: 0.5, H: 1, Life: 1e9, Kind: "frost", Label: "−"})
				r.Polarity = []int{1, -1}[r.rng.Intn(2)]
			},
			Tick: func(r *RaidRun) {
				period := 4.2
				if r.On(2) {
					period = 3
				}
				if r.every("polarity", period) {
					// A new charge (or the same one), then the wrong half blows.
					old := r.Polarity
					r.Polarity = []int{1, -1}[r.rng.Intn(2)]
					sign, other, q := "+", "−", 1 // + is safe on the left: the right half blows
					if r.Polarity < 0 {
						sign, other, q = "−", "+", 3
					}
					r.zone(Zone{Shape: "half", Q: q, Life: 0.45, Burst: true, Dmg: 30, Kind: "polarity", Warn: math.Max(1.6, tierWarn(r.Tier)+0.4)})
					if r.Polarity != old {
						r.toast("Your charge flipped to "+sign+"! Leave the "+other+" side", 0xFDE68A)
					} else {
						r.toast("Still "+sign+": stay on the "+sign+" side", 0xC4B5FD)
					}
				}
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "CHAIN LIGHTNING!", Tick: func(r *RaidRun) {
					if r.every("chain", 1.4) {
						r.shot("arcane", true, 0.5, 12)
					}
				}},
				{Announce: "THE GROUND IS CHARGED!", Tick: func(r *RaidRun) {
					if r.every("charged", 2.4) {
						x, y := r.free(0.1)
						r.pool("arcane", x, y, 0.07, 3, 22)
					}
				}},
				{Announce: "FASTER SHIFTS!"},
			}},
		{Name: "The Four Marks", Announce: "FOLLOW THE SAFE CORNER!", Arena: "necropolis",
			Hint: "Four riders hold the corners. Only the lit corner is safe; the rest of the room burns. The safe corner moves clockwise: when the next one starts to glow, walk to it.",
			Setup: func(r *RaidRun) {
				r.clock["safeQ"] = float64(r.rng.Intn(4))
			},
			Tick: func(r *RaidRun) {
				period := math.Max(2.6, 4.2-0.1*float64(r.Tier))
				if r.PhaseT >= r.clock["nextRot"] {
					r.clock["nextRot"] = r.PhaseT + period
					// Clockwise: top-left → top-right → bottom-right → bottom-left.
					order := []int{0, 1, 3, 2}
					i := int(r.clock["safeIdx"])
					r.clock["safeIdx"] = float64((i + 1) % 4)
					q := order[i%4]
					r.clock["safeQ"] = float64(q)
					for _, z := range r.Zones {
						if z.Shape == "quad" && r.ZonePhase(z) == 2 {
							z.Safe2, z.Q2 = true, q // the next corner is safe the moment it glows
						}
					}
					r.zone(Zone{Shape: "quad", Q: q, Life: period, Dmg: 26, Kind: "marks", Warn: math.Max(1.4, tierWarn(r.Tier))})
				}
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "METEORS!", Tick: func(r *RaidRun) { meteors(r, 2) }},
				{Announce: "VOID ZONES!", Tick: func(r *RaidRun) {
					if r.every("void", 2.4) {
						x, y := r.free(0.1)
						r.pool("shadow", x, y, 0.07, 4, 22)
					}
				}},
				{Announce: "HOLY BOLTS!", Tick: func(r *RaidRun) {
					if r.every("holy", 1.4) {
						r.shot("holy", true, 0.45, 12)
					}
				}},
			}},
		{Name: "Inevitable Doom", Announce: "HEALING DISABLED!", Arena: "jungle",
			Hint:  "No healing. Doom lands on a countdown; a spore, when there is one, shields you from the next.",
			Setup: func(r *RaidRun) { r.HealBlock = true },
			Tick: func(r *RaidRun) {
				if r.Doom == 0 && r.every("doom", 3.4) {
					r.Doom = 2.5
				}
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "SPORES!", Tick: func(r *RaidRun) {
					if r.every("spore", 4) {
						x, y := r.free(0.15)
						r.Pickups = append(r.Pickups, &Pickup{Kind: "spore", X: x, Y: y, Born: r.T(), End: r.T() + 3.5})
					}
				}},
				{Announce: "POISON AURA!", Tick: func(r *RaidRun) {
					if r.once("aura", 0.5) {
						r.zone(Zone{Shape: "circle", X: 0.5, Y: 0.5, R: 0.16, Life: 99, Dmg: 16, Kind: "poison"})
					}
				}},
				{Announce: "THEY HUNT YOU!", Tick: func(r *RaidRun) {
					if r.every("doomhunt", 3) {
						r.spawn("slime", "chase", 0.022, 0.13, 12, true)
					}
				}},
			}},
		{Name: "Frost Blast", Announce: "GET BEHIND THE ICE!", Arena: "frozen",
			Hint: "The blast comes from the marked side. Put an ice block between you and it.",
			Setup: func(r *RaidRun) {
				r.Origin = [2]float64{0.5, 0.02}
				r.Blocks = []Block{{0.15, 0.35, 0.12, 0.08}, {0.44, 0.48, 0.12, 0.08}, {0.73, 0.35, 0.12, 0.08}}
			},
			Tick: func(r *RaidRun) {
				if r.every("frostblast", 4.5) {
					r.clock["blastAt"] = r.PhaseT + math.Max(1.4, tierWarn(r.Tier))
				}
				if at := r.clock["blastAt"]; at > 0 && r.PhaseT >= at {
					r.clock["blastAt"] = 0
					if r.exposed() {
						r.Inv = 0
						r.hurt(36, "frost blast")
					}
				}
			},
			Borrow: func(r *RaidRun) {},
			Extras: []Ability{
				{Announce: "BLIZZARDS!", Tick: func(r *RaidRun) {
					if r.every("blizzard", 3) {
						x, y := r.free(0.15)
						r.zone(Zone{Shape: "circle", X: x, Y: y, R: 0.08, VX: r.rng.Range(-0.1, 0.1), VY: r.rng.Range(-0.1, 0.1), Life: 4, Dmg: 18, Kind: "frost"})
					}
				}},
				{Announce: "THE COLD SHIFTS!", Tick: func(r *RaidRun) {
					if r.every("frostorigin", 4.5) {
						r.Origin = [2]float64{[]float64{0.02, 0.98}[r.rng.Intn(2)], r.rng.Range(0.2, 0.8)}
					}
				}},
				{Announce: "ICE BOLTS!", Tick: func(r *RaidRun) {
					if r.every("icebolt", 1.4) {
						r.shot("frost", true, 0.42, 12)
					}
				}},
			}},
		{Name: "Shadow Fissure", Announce: "GET OUT OF THE SHADOWS!", Arena: "frozen",
			Hint: "Fissures open under your feet. Step away before they erupt.",
			Tick: func(r *RaidRun) {
				if r.every("fissure", 1.4) {
					r.blast("shadow", r.X, r.Y, 0.075, 26)
				}
			},
			Borrow: func(r *RaidRun) {
				if r.every("fissureB", 2.8) {
					r.blast("shadow", r.X, r.Y, 0.07, 20)
				}
			},
			Extras: []Ability{
				{Announce: "FROST BOLTS!", Tick: func(r *RaidRun) {
					if r.every("ktbolt", 1.3) {
						r.shot("frost", true, 0.45, 12)
					}
				}},
				{Announce: "THE DEAD RISE!", Tick: func(r *RaidRun) {
					if r.every("ktwave", 2.6) {
						r.spawn("skeleton", "chase", 0.02, 0.15, 12, true)
					}
				}},
				{Announce: "MORE FISSURES!", Tick: func(r *RaidRun) {
					if r.every("fissure2", 1.8) {
						x, y := r.free(0.05)
						r.blast("shadow", x, y, 0.08, 22)
					}
				}},
			}},
		{Name: "Everything Is on Fire", Announce: "EVERYTHING IS ON FIRE!", Arena: "molten",
			Hint: "Everything you've survived, together. Good luck.",
			Tick: func(r *RaidRun) {
				// A procedural mix of earlier mechanics (compatible ones only).
				firePools(r, 1.2)
				mix := []int{2, 7, 9, 10, 13, 18}
				n := 2 + min(r.Tier/3, 3)
				for i := 0; i < n; i++ {
					r.borrow(mix[(r.Tier*3+i)%len(mix)])
				}
			},
			Extras: []Ability{
				{Announce: "METEORS!", Tick: func(r *RaidRun) { meteors(r, 1.8) }},
				{Announce: "THE SAFE ZONE IS SHRINKING!", Tick: func(r *RaidRun) {
					if r.once("finalshrink", 4) {
						r.zone(Zone{Shape: "outside", X: 0.5, Y: 0.5, R: 0.72, VR: -0.04, Life: 8, Dmg: 28, Kind: "fire"})
					}
				}},
			}},
	}
}
