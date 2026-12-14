// Package arcade is AFK Arcade (founder handoff "AFK Arcade", Arcade V1,
// 2026-12-13): four short mini-games for the minutes before a match
// starts. Everything here is local, deterministic and platform-neutral:
// each game is a simulation stepped at a fixed rate from a seed, so a
// daily challenge is the same run for every player and a finished run can
// be replayed from its inputs. Rendering lives in internal/layout, input
// and the frame clock in internal/overlay, XP in internal/xp.
//
// Global leaderboards need a score server AFKed doesn't have yet; the
// founder chose "local first" (2026-12-13), so nothing here talks to the
// network. Personal records are kept locally (records.go).
package arcade

import (
	"hash/fnv"
	"time"
)

// RulesVersion: bump when a game's rules or scoring change, so records
// and daily runs only compare like with like (handoff §7).
const RulesVersion = 1

// RulesFor: a game's own rules version. Don't Stand in the Fire became the
// Endless Raid in v0.79.0 (scored by tier and encounter, not seconds), so
// its old seconds bests are set aside.
func RulesFor(g GameID) int {
	if g == Fire {
		return 3 // boss fights (2026-12-14): earlier bests were timed rounds
	}
	return RulesVersion
}

// Tick: the fixed simulation step (seconds). Games advance in whole ticks
// so a run is the same on every PC whatever its frame rate.
const Tick = 1.0 / 60

// GameID names a game.
type GameID string

const (
	Fire GameID = "fire" // Don't Stand in the Fire
	Aim  GameID = "aim"  // Skill Issue
	Loot GameID = "loot" // Loot Goblin
	NPC  GameID = "npc"  // Name That NPC
	// Flight: Flight Path Trivia (founder, 2026-12-13: "add one more game
	// that is flight path trivia … wow trivia on flight paths"). Same
	// clue engine as Name That NPC, its own verified bank.
	Flight GameID = "flight"
)

// Info describes a game for the landing page.
type Info struct {
	ID       GameID
	Name     string
	Tagline  string
	Duration string // estimated play time
	// Better: how scores rank ("higher" for all four today).
	Unit string // how a score reads: "s", "pts", "gold"
}

// InfoNPC: Name That NPC, a clue-mode trivia engine kept for future banks.
// Its WoW Forever NPCs are Loremaster Trivia questions since v0.78.1
// (founder, 2026-12-13: "merge name that NPC into loremaster Trivia").
var InfoNPC = Info{NPC, "Name That NPC", "You've spent 20 years in Azeroth. Prove it.", "1 – 2 min", "pts"}

// Games in landing-page order.
var Games = []Info{
	{Fire, "Don't Stand in the Fire", "An endless raid. Your healer has already given up.", "Endless", "tier"},
	{Aim, "Skill Issue", "It's definitely your mouse.", "30 s", "pts"},
	{Loot, "Loot Goblin", "You don't need it. You're taking it anyway.", "60 s", "gold"},
	// Loremaster Trivia (The Tavern handoff): timed four-choice WoW questions,
	// sized to the flight you're on (1, 2 or 3 minutes).
	{Flight, "Loremaster Trivia", "Think you know Azeroth? Prove it.", "1 – 3 min, your flight", "pts"},
}

// InfoOf returns a game's description.
func InfoOf(id GameID) Info {
	for _, g := range Games {
		if g.ID == id {
			return g
		}
	}
	if id == NPC {
		return InfoNPC
	}
	return Info{ID: id, Name: string(id)}
}

// Day: the UTC calendar day a daily challenge belongs to (handoff §11:
// "reset challenges at a consistent UTC boundary").
func Day(t time.Time) string { return t.UTC().Format("2006-01-02") }

// DayLeft: time until the next UTC day.
func DayLeft(t time.Time) time.Duration {
	u := t.UTC()
	next := time.Date(u.Year(), u.Month(), u.Day()+1, 0, 0, 0, 0, time.UTC)
	return next.Sub(u)
}

// Seed: a game's seed for a day (the daily challenge) or for practice.
func Seed(game GameID, day string) uint64 {
	h := fnv.New64a()
	h.Write([]byte("afked-arcade|" + string(game) + "|" + day))
	return h.Sum64()
}

// RNG: SplitMix64, small and the same on every platform.
type RNG struct{ s uint64 }

// NewRNG seeds a generator.
func NewRNG(seed uint64) *RNG { return &RNG{s: seed} }

// Next returns the next 64 random bits.
func (r *RNG) Next() uint64 {
	r.s += 0x9E3779B97F4A7C15
	z := r.s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Float: uniform in [0, 1).
func (r *RNG) Float() float64 { return float64(r.Next()>>11) / (1 << 53) }

// Range: uniform in [a, b).
func (r *RNG) Range(a, b float64) float64 { return a + (b-a)*r.Float() }

// Intn: uniform in [0, n).
func (r *RNG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.Next() % uint64(n))
}

// Result is a finished run, as records, XP and the share card read it.
type Result struct {
	Game    GameID
	Daily   bool   // the day's seeded challenge (not practice)
	Day     string // UTC day of the run
	Score   int    // what ranks: milliseconds survived, points or gold
	Seconds float64
	// Game-specific facts for achievements and the Daily Sweat.
	Hits, Misses, Clicks, Streak int
	Accuracy                     float64 // 0..100
	ReactAvg, ReactBest          int     // ms
	Tier                         int     // 0..4 performance tier (aim, loot)
	Rarities                     map[string]int
	ItemsHeld                    int
	Correct, FirstClue           int      // NPC: right answers, right on clue 1
	Identified                   []string // NPC IDs named correctly
	Theme                        string   // the Side Quests theme it was played in ("" universal)
	Asked                        []string // trivia: the questions shown (asked first next time: no repeats)
	Hurt                         bool     // fire: hit at any point
	Completed                    bool     // the run reached its end (not quit)
	Raid                         *RaidFacts
	Practice                     bool // Practice Arena: no records, no ranked score (spec §3)
}

// RaidFacts: what a raid run did (achievements, results screen).
type RaidFacts struct {
	Tier, Enc, Cleared, Potions, Flawless int
	Damage, Healed                        float64
	Cause                                 string
	Strikes                               int // practice: the third ends it
	NoHeal, NoDamage, Dance, Whelps       bool
	// Adventure: the character's run (records apart from Ranked).
	Adventure            bool
	Level, XP, Legendary int
	Loot                 []*Gear
}

// Pretty formats a score the way its game reads it.
func Pretty(g GameID, score int) string {
	switch g {
	case Fire:
		t, e := RaidScore(score)
		return "Tier " + itoa(t) + " · " + itoa(e) + "/20"
	case Loot:
		return comma(score) + " gold"
	}
	return comma(score) + " pts"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func comma(n int) string {
	s := itoa(n)
	if len(s) <= 3 || n < 0 {
		return s
	}
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return string(out)
}
