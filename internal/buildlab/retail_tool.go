package buildlab

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RetailToolID: the Retail talent calculator (real Blizzard data).
const RetailToolID = "wow-retail"

var (
	retailMu  sync.RWMutex
	retailDat *RetailData
	retailNow = time.Now
)

// SetRetail installs the talent data the app downloaded (nil = none).
// Data older than 30 days is refused (Blizzard terms).
func SetRetail(d *RetailData) {
	retailMu.Lock()
	defer retailMu.Unlock()
	if d != nil && (CheckRetail(d) != nil || !d.Fresh(retailNow())) {
		d = nil
	}
	if d != nil {
		d.Normalize()
	}
	retailDat = d
}

// RetailSource: where the app's copy comes from (the downloaded file's
// bytes; nil = none). Parsed again only when the bytes change.
var (
	retailSrc  func() []byte
	retailSeen []byte
	// RetailStale is called when the stored copy passed 30 days, so the
	// app can delete it (Blizzard terms: keep data no longer than 30 days).
	RetailStale func()
)

// SetRetailSource installs the loader (the app's data file).
func SetRetailSource(src func() []byte) {
	retailMu.Lock()
	retailSrc, retailSeen = src, nil
	retailMu.Unlock()
}

// Retail: the current talent data, if fresh.
func Retail() *RetailData {
	retailMu.RLock()
	src, seen := retailSrc, retailSeen
	retailMu.RUnlock()
	if src != nil {
		if b := src(); len(b) > 0 && (len(b) != len(seen) || &b[0] != &seen[0]) {
			var d RetailData
			ok := json.Unmarshal(b, &d) == nil
			retailMu.Lock()
			retailSeen = b
			retailMu.Unlock()
			if ok {
				SetRetail(&d)
				if !d.Fresh(retailNow()) && RetailStale != nil {
					RetailStale()
				}
			}
		}
	}
	retailMu.RLock()
	defer retailMu.RUnlock()
	if retailDat == nil || !retailDat.Fresh(retailNow()) {
		return nil
	}
	return retailDat
}

// RetailGame: the catalog key of modern (Retail) WoW.
const RetailGame = "bnet-wow"

func init() {
	register(&Tool{
		ID: RetailToolID, Name: "Talent Calculator", Icon: "talents",
		Desc:       "Pick a spec and hero tree, then spend class, spec and hero points with every rule enforced: prerequisites, choice nodes, row gates and level 90 budgets.",
		Provenance: RetailSource + ". Refreshed weekly.",
		Applies:    func(g string, tags, kinds []string) bool { return g == RetailGame && Retail() != nil },
		Fields:     func(string, Config) []Field { return nil },
		Validate: func(g string, c Config) (string, []string) {
			d := Retail()
			if d == nil {
				return Incomplete, []string{"Talent data isn't available right now."}
			}
			a := ReadAlloc(c)
			if a.Spec == 0 {
				return Incomplete, []string{"Pick your class and specialization."}
			}
			if bad := d.RetailCheck(a); len(bad) > 0 {
				return Incompatible, bad
			}
			s := d.Spec(a.Spec)
			var notes []string
			left := 0
			for _, t := range d.Trees(s, a) {
				left += t.Budget - t.Spent(a, -1)
			}
			if a.Hero == 0 {
				notes = append(notes, "Pick a hero tree to spend hero points.")
			}
			if left > 0 {
				notes = append(notes, fmt.Sprintf("%d points left to spend.", left))
				return Incomplete, notes
			}
			return Valid, notes
		},
		Results: func(g string, c Config) []Result {
			d := Retail()
			if d == nil {
				return nil
			}
			a := ReadAlloc(c)
			s := d.Spec(a.Spec)
			if s == nil {
				return nil
			}
			r := []Result{{Label: "Specialization", Value: s.Name + " " + s.Class, Emph: true}}
			for _, t := range d.Trees(s, a) {
				r = append(r, Result{Label: strings.ToUpper(t.Kind[:1]) + t.Kind[1:] + " points" + map[bool]string{true: " · " + t.Name}[t.Kind == "hero"], Value: fmt.Sprintf("%d of %d", t.Spent(a, -1), t.Budget)})
			}
			if d.GameBuild != "" {
				r = append(r, Result{Label: "Game data", Value: "Build " + d.GameBuild})
			}
			return r
		},
	})
}

// RetailTalentNames: the build's chosen talents in tree order (share card,
// compare, summary).
func (d *RetailData) TalentNames(a RAlloc) []string {
	s := d.Spec(a.Spec)
	if s == nil {
		return nil
	}
	var out []string
	for _, t := range d.Trees(s, a) {
		for _, n := range t.Nodes {
			if r := a.Rank[n.ID]; r > 0 && len(n.Opts) > 0 {
				name := nodeName(n, a)
				if n.Max > 1 {
					name += " " + strconv.Itoa(r) + "/" + strconv.Itoa(n.Max)
				}
				out = append(out, name)
			}
		}
	}
	return out
}
