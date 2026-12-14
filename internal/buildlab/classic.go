package buildlab

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// WoW Forever talents (founder, 2026-12-12: "see the actual talent points
// and click them in"). Classic-style rules from Blizzard's Forever data
// (namespace static-forever, built in CI like Retail; ADR-0023):
//   - three trees per class, 51 points at level 60 (one per level from 10);
//   - a row opens after 5 points per row above it in that tree (row 2: 5,
//     row 7: 30); points in other trees don't count;
//   - an arrow's talent needs its prerequisite maxed;
//   - never older than 30 days in the app (Blizzard terms).

// ForeverTalentToolID: the Forever talent calculator.
const ForeverTalentToolID = "wow-forever-talents"

// ForeverSource: the credit shown wherever the data shows.
const ForeverSource = "Talent data: Blizzard Entertainment (World of Warcraft Game Data API, WoW Forever)"

// ForeverPoints: talent points at level 60; ForeverRowPoints per row.
const (
	ForeverPoints    = 51
	ForeverRowPoints = 5
)

// ClassicData is the published Forever file (afked.ai/data/wow-talents-forever.json).
type ClassicData struct {
	Source    string         `json:"source"`
	Fetched   string         `json:"fetched"`
	GameBuild string         `json:"game_build"`
	Classes   []CClass       `json:"classes"`
	Nodes     map[int]*RNode `json:"nodes"`
}

// CClass: a class and its three trees, in game order.
type CClass struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Trees []CTree `json:"trees"`
}

// CTree: one talent tree (a specialization's tree).
type CTree struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Spec  int    `json:"spec"`
	Nodes []int  `json:"nodes"`
}

// CheckClassic rejects an unusable file.
func CheckClassic(d *ClassicData) error {
	if d == nil || len(d.Classes) < 9 || len(d.Nodes) < 300 {
		return fmt.Errorf("Forever talent data incomplete")
	}
	if _, err := time.Parse(time.RFC3339, d.Fetched); err != nil {
		return fmt.Errorf("Forever talent data has no fetch time")
	}
	for _, c := range d.Classes {
		if len(c.Trees) != 3 {
			return fmt.Errorf("%s has %d trees", c.Name, len(c.Trees))
		}
		for _, t := range c.Trees {
			if len(t.Nodes) == 0 {
				return fmt.Errorf("%s %s is empty", c.Name, t.Name)
			}
			for _, id := range t.Nodes {
				if d.Nodes[id] == nil {
					return fmt.Errorf("%s %s: missing node %d", c.Name, t.Name, id)
				}
			}
		}
	}
	return nil
}

// Normalize: trees in the game's left-to-right order (the API's columns run
// across the whole talent window: 1-4, 7-10, 14-17). Idempotent.
func (d *ClassicData) Normalize() {
	for ci := range d.Classes {
		ts := d.Classes[ci].Trees
		sort.SliceStable(ts, func(i, j int) bool { return d.MinCol(ts[i]) < d.MinCol(ts[j]) })
	}
}

// MinCol: a tree's leftmost column.
func (d *ClassicData) MinCol(t CTree) int {
	m := 1 << 30
	for _, id := range t.Nodes {
		if n := d.Nodes[id]; n != nil && n.Col < m {
			m = n.Col
		}
	}
	return m
}

// Fresh: under Blizzard's 30-day limit.
func (d *ClassicData) Fresh(now time.Time) bool {
	t, err := time.Parse(time.RFC3339, d.Fetched)
	return err == nil && now.Sub(t) <= RetailMaxAge
}

// Class by ID.
func (d *ClassicData) Class(id int) *CClass {
	for i := range d.Classes {
		if d.Classes[i].ID == id {
			return &d.Classes[i]
		}
	}
	return nil
}

// ClassByName (case-insensitive).
func (d *ClassicData) ClassByName(name string) *CClass {
	for i := range d.Classes {
		if strings.EqualFold(d.Classes[i].Name, name) {
			return &d.Classes[i]
		}
	}
	return nil
}

// CAlloc: a Forever build (config keys: class, n.<node>=rank).
type CAlloc struct {
	Class int
	Rank  map[int]int
}

// ReadCAlloc reads the talent part of a config.
func ReadCAlloc(c Config) CAlloc {
	a := CAlloc{Rank: map[int]int{}}
	a.Class, _ = strconv.Atoi(c["class"])
	for k, v := range c {
		if id, ok := strings.CutPrefix(k, "n."); ok {
			i, e1 := strconv.Atoi(id)
			n, e2 := strconv.Atoi(v)
			if e1 == nil && e2 == nil && n > 0 {
				a.Rank[i] = n
			}
		}
	}
	return a
}

// Write stores the allocation, replacing the old talent keys.
func (a CAlloc) Write(c Config) {
	for k := range c {
		if strings.HasPrefix(k, "n.") {
			delete(c, k)
		}
	}
	c["class"] = strconv.Itoa(a.Class)
	for id, r := range a.Rank {
		if r > 0 {
			c["n."+strconv.Itoa(id)] = strconv.Itoa(r)
		}
	}
}

func (a CAlloc) clone() CAlloc {
	b := CAlloc{Class: a.Class, Rank: map[int]int{}}
	for k, v := range a.Rank {
		b.Rank[k] = v
	}
	return b
}

// rowTop: a tree's first row (rows count from there).
func (d *ClassicData) rowTop(t CTree) int {
	top := 1 << 30
	for _, id := range t.Nodes {
		if n := d.Nodes[id]; n != nil && n.Row < top {
			top = n.Row
		}
	}
	return top
}

// TreeSpent: points in a tree, optionally only rows above row (-1: all).
func (d *ClassicData) TreeSpent(t CTree, a CAlloc, beforeRow int) int {
	n := 0
	for _, id := range t.Nodes {
		if nd := d.Nodes[id]; nd != nil && (beforeRow < 0 || nd.Row < beforeRow) {
			n += a.Rank[id]
		}
	}
	return n
}

// Spent: all points.
func (d *ClassicData) Spent(a CAlloc) int {
	n := 0
	for _, r := range a.Rank {
		n += r
	}
	return n
}

// RowNeed: points a row needs in its tree.
func (d *ClassicData) RowNeed(t CTree, row int) int {
	return (row - d.rowTop(t)) * ForeverRowPoints
}

func (d *ClassicData) treeOf(a CAlloc, id int) (CTree, bool) {
	if c := d.Class(a.Class); c != nil {
		for _, t := range c.Trees {
			for _, n := range t.Nodes {
				if n == id {
					return t, true
				}
			}
		}
	}
	return CTree{}, false
}

func (d *ClassicData) prereqOK(t CTree, n *RNode, a CAlloc) bool {
	in := map[int]bool{}
	for _, id := range t.Nodes {
		in[id] = true
	}
	need := 0
	for _, p := range n.After {
		if !in[p] {
			continue
		}
		need++
		if pn := d.Nodes[p]; pn != nil && a.Rank[p] >= pn.Max {
			return true
		}
	}
	return need == 0
}

// CheckCAlloc: every point legal (row points, arrows, 51 total, ranks,
// class). Returns problems (none = valid).
func (d *ClassicData) CheckCAlloc(a CAlloc) []string {
	c := d.Class(a.Class)
	if c == nil {
		return []string{"Pick a class"}
	}
	var bad []string
	if sp := d.Spent(a); sp > ForeverPoints {
		bad = append(bad, fmt.Sprintf("%d of %d points", sp, ForeverPoints))
	}
	seen := map[int]bool{}
	for _, t := range c.Trees {
		for _, id := range t.Nodes {
			seen[id] = true
			r := a.Rank[id]
			if r == 0 {
				continue
			}
			n := d.Nodes[id]
			name := nodeLabel(n)
			if r > n.Max {
				bad = append(bad, fmt.Sprintf("%s: rank %d of %d", name, r, n.Max))
			}
			if got, need := d.TreeSpent(t, a, n.Row), d.RowNeed(t, n.Row); got < need {
				bad = append(bad, fmt.Sprintf("%s needs %d points above it in %s", name, need, t.Name))
			}
			if !d.prereqOK(t, n, a) {
				bad = append(bad, name+" needs its arrow's talent maxed first")
			}
		}
	}
	for id, r := range a.Rank {
		if r > 0 && !seen[id] {
			bad = append(bad, fmt.Sprintf("Talent %d isn't in this class's trees", id))
		}
	}
	sort.Strings(bad)
	return bad
}

func nodeLabel(n *RNode) string {
	if n != nil && len(n.Opts) > 0 {
		return n.Opts[0].Name
	}
	return "That talent"
}

// CAdd: one more rank, or why not.
func (d *ClassicData) CAdd(a CAlloc, id int) (CAlloc, error) {
	t, ok := d.treeOf(a, id)
	if !ok {
		return a, fmt.Errorf("that talent isn't in this class's trees")
	}
	n := d.Nodes[id]
	switch {
	case a.Rank[id] >= n.Max:
		return a, fmt.Errorf("%s is at its max rank", nodeLabel(n))
	case d.Spent(a) >= ForeverPoints:
		return a, fmt.Errorf("all %d points are spent", ForeverPoints)
	}
	if got, need := d.TreeSpent(t, a, n.Row), d.RowNeed(t, n.Row); got < need {
		return a, fmt.Errorf("spend %d more points in %s to open this row", need-got, t.Name)
	}
	if !d.prereqOK(t, n, a) {
		return a, fmt.Errorf("max the talent its arrow comes from first")
	}
	b := a.clone()
	b.Rank[id]++
	return b, nil
}

// CRemove: one rank back, refused when other talents depend on it.
func (d *ClassicData) CRemove(a CAlloc, id int) (CAlloc, error) {
	if a.Rank[id] == 0 {
		return a, fmt.Errorf("nothing to remove")
	}
	b := a.clone()
	if b.Rank[id]--; b.Rank[id] == 0 {
		delete(b.Rank, id)
	}
	if bad := d.CheckCAlloc(b); len(bad) > 0 {
		return a, fmt.Errorf("other talents depend on it (%s)", bad[0])
	}
	return b, nil
}

// TreeSplit: "31/20/0" in tree order.
func (d *ClassicData) TreeSplit(a CAlloc) string {
	c := d.Class(a.Class)
	if c == nil {
		return ""
	}
	var p []string
	for _, t := range c.Trees {
		p = append(p, strconv.Itoa(d.TreeSpent(t, a, -1)))
	}
	return strings.Join(p, "/")
}

// TalentNames: the build's talents by name ("Starlight Wrath 5/5").
func (d *ClassicData) TalentNames(a CAlloc) []string {
	c := d.Class(a.Class)
	if c == nil {
		return nil
	}
	var out []string
	for _, t := range c.Trees {
		for _, id := range t.Nodes {
			if r := a.Rank[id]; r > 0 {
				out = append(out, fmt.Sprintf("%s %d/%d", nodeLabel(d.Nodes[id]), r, d.Nodes[id].Max))
			}
		}
	}
	return out
}

// ---- Data source (the app's daily file) ----

var (
	classicMu   sync.RWMutex
	classicDat  *ClassicData
	classicSrc  func() []byte
	classicSeen []byte
	// ClassicStale: called when the stored copy passed 30 days (delete it).
	ClassicStale func()
)

// SetClassicSource installs the loader.
func SetClassicSource(src func() []byte) {
	classicMu.Lock()
	classicSrc, classicSeen, classicDat = src, nil, nil
	classicMu.Unlock()
}

// SetClassic installs data directly (tests); refused when invalid or stale.
func SetClassic(d *ClassicData) {
	classicMu.Lock()
	defer classicMu.Unlock()
	if d != nil && (CheckClassic(d) != nil || !d.Fresh(retailNow())) {
		d = nil
	}
	if d != nil {
		d.Normalize()
	}
	classicDat = d
}

// Classic: the current Forever talent data, if fresh.
func Classic() *ClassicData {
	classicMu.RLock()
	src, seen := classicSrc, classicSeen
	classicMu.RUnlock()
	if src != nil {
		if b := src(); len(b) > 0 && (len(b) != len(seen) || &b[0] != &seen[0]) {
			var d ClassicData
			ok := json.Unmarshal(b, &d) == nil
			classicMu.Lock()
			classicSeen = b
			classicMu.Unlock()
			if ok {
				SetClassic(&d)
				if !d.Fresh(retailNow()) && ClassicStale != nil {
					ClassicStale()
				}
			}
		}
	}
	classicMu.RLock()
	defer classicMu.RUnlock()
	if classicDat == nil || !classicDat.Fresh(retailNow()) {
		return nil
	}
	return classicDat
}

func init() {
	register(&Tool{
		ID: ForeverTalentToolID, Name: "Talent Calculator", Icon: "talents",
		Desc:       "Pick your class and click talents in, three trees side by side: 51 points, every 5 points in a tree open its next row, arrows need their talent maxed. Share the build as a link.",
		Provenance: ForeverSource + ". Refreshed weekly.",
		Applies:    func(g string, tags, kinds []string) bool { return g == ForeverKey && Classic() != nil },
		Fields:     func(string, Config) []Field { return nil },
		Validate: func(g string, c Config) (string, []string) {
			d := Classic()
			if d == nil {
				return Incomplete, []string{"Talent data isn't available right now."}
			}
			a := ReadCAlloc(c)
			if a.Class == 0 {
				return Incomplete, []string{"Pick your class."}
			}
			if bad := d.CheckCAlloc(a); len(bad) > 0 {
				return Incompatible, bad
			}
			if left := ForeverPoints - d.Spent(a); left > 0 {
				return Incomplete, []string{fmt.Sprintf("%d points left to spend (level %d build).", left, 9+d.Spent(a))}
			}
			return Valid, nil
		},
		Results: func(g string, c Config) []Result {
			d := Classic()
			if d == nil {
				return nil
			}
			a := ReadCAlloc(c)
			cl := d.Class(a.Class)
			if cl == nil {
				return nil
			}
			sp := d.Spent(a)
			r := []Result{{Label: "Class", Value: cl.Name, Emph: true}, {Label: "Points", Value: fmt.Sprintf("%s (%d of %d)", d.TreeSplit(a), sp, ForeverPoints), Emph: true}}
			if sp > 0 {
				r = append(r, Result{Label: "Needs level", Value: strconv.Itoa(9 + sp)})
			}
			if d.GameBuild != "" {
				r = append(r, Result{Label: "Game data", Value: "Build " + d.GameBuild})
			}
			return r
		},
	})
}
