package main

import (
	"afked/internal/buildlab"

	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SampleWindowDays: how long a player's latest build counts.
const SampleWindowDays = 28

// MinSample: players needed before a spec is published (§06: insufficient
// samples are not published).
const MinSample = 8

// MinGearSample: players needed before a spec's gear list is published
// (Build Lab's gear lists; the count is always shown next to the list).
const MinGearSample = 3

// SamplesDir holds the rolling per-player samples (committed by the weekly
// job; no player names, only a hash).
var SamplesDir = "data/wcl"

// Sample is one player's build as last seen in a public log.
type Sample struct {
	Key     string       `json:"k"` // sha1(name-server-class), first 16 hex
	Class   string       `json:"class"`
	Spec    string       `json:"spec"`
	Role    string       `json:"role"`
	Talents []talentPick `json:"talents"`
	Gear    []SampleItem `json:"gear,omitempty"`
	Log     string       `json:"log"`
	Seen    string       `json:"seen"` // YYYY-MM-DD
}

// SampleItem is one equipped item.
type SampleItem struct {
	Slot int    `json:"slot"`
	Name string `json:"name"`
	ID   int    `json:"id"`
	Ench string `json:"ench,omitempty"`
}

func playerKey(name, server, class string) string {
	h := sha1.Sum([]byte(strings.ToLower(name + "-" + server + "-" + class)))
	return hex.EncodeToString(h[:8])
}

func samplesPath(ed Edition) string {
	// Only characters every OS accepts in a file name (2026-12-12: a ":" in
	// "bnet-wow@forever:raid" broke checkouts on Windows).
	return filepath.Join(SamplesDir, strings.NewReplacer("@", "_", "/", "_", ":", "_", "\\", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_").Replace(ed.Key)+".samples.json")
}

func loadSamples(path string) []Sample {
	var out []Sample
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

func saveSamples(path string, s []Sample) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// mergeSamples keeps the newest sample per player (fresh wins over stored)
// and drops anything older than days. Deterministic order (by key).
func mergeSamples(store, fresh []Sample, now time.Time, days int) []Sample {
	cut := now.AddDate(0, 0, -days).Format("2006-01-02")
	by := map[string]Sample{}
	for _, s := range store {
		if s.Seen >= cut {
			by[s.Key] = s
		}
	}
	for _, s := range fresh {
		if old, ok := by[s.Key]; !ok || s.Seen >= old.Seen {
			by[s.Key] = s
		}
	}
	out := make([]Sample, 0, len(by))
	for _, s := range by {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// aggregate turns pooled samples into the published per-spec builds.
func aggregate(ed Edition, samples []Sample, window string, fights int) EditionOut {
	type acc struct {
		class, spec, role string
		builds            map[string]int
		buildTal          map[string][]talentPick
		buildLog          map[string]string
		gear              map[int]map[string]int
		gearID            map[string]int
		ench              map[int]map[string]int
		n                 int
	}
	specs := map[string]*acc{}
	for _, p := range samples {
		k := p.Class + "/" + p.Spec
		a := specs[k]
		if a == nil {
			a = &acc{class: p.Class, spec: p.Spec, role: p.Role, builds: map[string]int{}, buildTal: map[string][]talentPick{}, buildLog: map[string]string{},
				gear: map[int]map[string]int{}, gearID: map[string]int{}, ench: map[int]map[string]int{}}
			specs[k] = a
		}
		a.n++
		tp := append([]talentPick(nil), p.Talents...)
		sort.Slice(tp, func(i, j int) bool { return tp[i].ID < tp[j].ID })
		var kb strings.Builder
		for _, t := range tp {
			fmt.Fprintf(&kb, "%d:%d,", t.ID, t.Rank)
		}
		bk := kb.String()
		a.builds[bk]++
		a.buildTal[bk] = tp
		if a.buildLog[bk] == "" || p.Log < a.buildLog[bk] {
			a.buildLog[bk] = p.Log
		}
		for _, g := range p.Gear {
			if a.gear[g.Slot] == nil {
				a.gear[g.Slot] = map[string]int{}
			}
			a.gear[g.Slot][g.Name]++
			a.gearID[g.Name] = g.ID
			if g.Ench != "" {
				if a.ench[g.Slot] == nil {
					a.ench[g.Slot] = map[string]int{}
				}
				a.ench[g.Slot][g.Ench]++
			}
		}
	}
	eo := EditionOut{Edition: ed.Name, Source: "Warcraft Logs", SourceURL: "https://forever.warcraftlogs.com", Window: window, Generated: time.Now().UTC(), Fights: fights, Players: len(samples)}
	top := func(m map[string]int) (string, int) {
		best, n := "", 0
		for k, v := range m {
			if v > n || (v == n && k < best) {
				best, n = k, v
			}
		}
		return best, n
	}
	seen := map[string]bool{}
	for _, a := range specs {
		seen[a.class] = true
		if a.n >= MinGearSample {
			g := GearOut{Class: a.class, Spec: a.spec, Role: a.role, Sample: a.n}
			for slot := 0; slot < len(slotNames); slot++ {
				if slot == 3 || slot == 18 { // shirt, tabard
					continue
				}
				if name, n := gearPick(a.gear, slot, top); name != "" {
					g.Gear = append(g.Gear, SlotPick{Slot: slotNames[slot], Name: name, Share: round1(100 * float64(n) / float64(a.n)), ID: a.gearID[name]})
				}
				if m := a.ench[slot]; len(m) > 0 && buildlab.Enchantable(slotNames[slot]) {
					name, n := top(m)
					g.Enchant = append(g.Enchant, SlotPick{Slot: slotNames[slot], Name: buildlab.EnchantName(name), Share: round1(100 * float64(n) / float64(a.n))})
				}
			}
			eo.Gear = append(eo.Gear, g)
		}
		if a.n < MinSample {
			eo.Thin = append(eo.Thin, ThinSpec{Class: a.class, Spec: a.spec, Sample: a.n})
			continue
		}
		bk, bn := top(a.builds)
		pts := 0
		for _, t := range a.buildTal[bk] {
			pts += t.Rank
		}
		bo := BuildOut{Class: a.class, Spec: a.spec, Role: a.role, Sample: a.n, Share: round1(100 * float64(bn) / float64(a.n)), Points: pts, TopLog: a.buildLog[bk], Talents: a.buildTal[bk]}
		for slot := 0; slot < len(slotNames); slot++ {
			if slot == 3 || slot == 18 { // shirt, tabard
				continue
			}
			if name, n := gearPick(a.gear, slot, top); name != "" {
				bo.Gear = append(bo.Gear, SlotPick{Slot: slotNames[slot], Name: name, Share: round1(100 * float64(n) / float64(a.n)), ID: a.gearID[name]})
			}
			if m := a.ench[slot]; len(m) > 0 && buildlab.Enchantable(slotNames[slot]) {
				name, n := top(m)
				bo.Enchant = append(bo.Enchant, SlotPick{Slot: slotNames[slot], Name: buildlab.EnchantName(name), Share: round1(100 * float64(n) / float64(a.n))})
			}
		}
		eo.Specs = append(eo.Specs, bo)
	}
	sort.Slice(eo.Specs, func(i, j int) bool {
		if eo.Specs[i].Class != eo.Specs[j].Class {
			return eo.Specs[i].Class < eo.Specs[j].Class
		}
		return eo.Specs[i].Spec < eo.Specs[j].Spec
	})
	sort.Slice(eo.Gear, func(i, j int) bool {
		if eo.Gear[i].Class != eo.Gear[j].Class {
			return eo.Gear[i].Class < eo.Gear[j].Class
		}
		return eo.Gear[i].Spec < eo.Gear[j].Spec
	})
	sort.Slice(eo.Thin, func(i, j int) bool {
		if eo.Thin[i].Class != eo.Thin[j].Class {
			return eo.Thin[i].Class < eo.Thin[j].Class
		}
		return eo.Thin[i].Spec < eo.Thin[j].Spec
	})
	return eo
}

// gearPick: the most worn item in a slot. Rings and trinkets come in pairs
// whose slot order is arbitrary, so both slots' counts are pooled and the
// second slot gets the second most worn item, never the first again
// (audit 2026-12-14 P1-2: BiS · Fury wore Blackhand's Breadth twice, and
// most rings and trinkets are unique-equipped).
func gearPick(gear map[int]map[string]int, slot int, top func(map[string]int) (string, int)) (string, int) {
	pair := map[int]int{10: 11, 11: 10, 12: 13, 13: 12}
	o, ok := pair[slot]
	if !ok {
		if m := gear[slot]; len(m) > 0 {
			return top(m)
		}
		return "", 0
	}
	pool := map[string]int{}
	for _, s := range []int{slot, o} {
		for k, v := range gear[s] {
			pool[k] += v
		}
	}
	if len(pool) == 0 {
		return "", 0
	}
	first, n := top(pool)
	if slot < o {
		return first, n
	}
	delete(pool, first)
	if len(pool) == 0 {
		return "", 0
	}
	return top(pool)
}
