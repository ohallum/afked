package buildlab

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Retail (modern) WoW talents: class, spec and hero trees with node
// prerequisites, choice nodes, point gates and per-tree budgets. The data
// comes only from Blizzard's Game Data API via CI (cmd/wowtalents,
// ADR-0023) and is never older than 30 days in the app (Blizzard terms).

// RetailSource credits Blizzard wherever the data shows (terms 2.13).
const RetailSource = "Talent data: Blizzard Entertainment (World of Warcraft Game Data API)"

// RetailMaxAge: Blizzard's terms cap stored API data at 30 days.
const RetailMaxAge = 30 * 24 * time.Hour

// RetailBudget: points at the level cap. The API doesn't publish budgets;
// these are The War Within's 31/30/10 plus Blizzard's announced Midnight
// additions (+3 class, +4 spec, +3 hero; "Level Up Your Talents in
// Midnight", worldofwarcraft.blizzard.com/news/24230699).
var RetailBudget = RBudget{Level: 90, Class: 34, Spec: 34, Hero: 13, Note: "Level 90 budgets per Blizzard's Midnight announcement"}

type RBudget struct {
	Level             int
	Class, Spec, Hero int
	Note              string
}

// RetailData is the file CI publishes (afked.ai/data/wow-talents.json).
type RetailData struct {
	Source    string         `json:"source"`
	Fetched   string         `json:"fetched"`
	GameBuild string         `json:"game_build"`
	Budget    RBudget        `json:"budget"`
	Specs     []RSpec        `json:"specs"`
	Nodes     map[int]*RNode `json:"nodes"`
}

type RSpec struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	ClassID    int     `json:"class_id"`
	Class      string  `json:"class"`
	Tree       int     `json:"tree"`
	ClassNodes []int   `json:"class_nodes"`
	SpecNodes  []int   `json:"spec_nodes"`
	Hero       []RHero `json:"hero"`
	Gates      []RGate `json:"gates"`
}

type RHero struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Nodes []int  `json:"nodes"`
}

// RGate: placing a node below Row needs Points spent in Row and above
// (Blizzard's restricted_row is the last row before the gate: with the
// inclusive reading, real trees can't pass their first gate).
type RGate struct {
	Tree   string `json:"tree"`
	Row    int    `json:"row"`
	Points int    `json:"points"`
}

type RNode struct {
	ID      int    `json:"id"`
	Row     int    `json:"row"`
	Col     int    `json:"col"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Type    string `json:"type"` // ACTIVE | PASSIVE | CHOICE
	Max     int    `json:"max"`
	Free    int    `json:"free,omitempty"` // granted ranks
	Unlocks []int  `json:"unlocks,omitempty"`
	After   []int  `json:"after,omitempty"` // any one of these maxed unlocks this node
	Opts    []ROpt `json:"opts"`
}

type ROpt struct {
	Talent int      `json:"talent"`
	Name   string   `json:"name"`
	Spell  int      `json:"spell,omitempty"`
	Cast   string   `json:"cast,omitempty"`
	// Icon: the spell's icon on Blizzard's image server, as the Game Data
	// API's media endpoint returns it (shown from there, cached ≤30 days).
	Icon string `json:"icon,omitempty"`
	Desc   []string `json:"desc"` // per rank
}

// CheckRetail rejects an unusable file (CI refuses to publish it).
func CheckRetail(d *RetailData) error {
	if d == nil || len(d.Specs) < 30 || len(d.Nodes) < 500 {
		return fmt.Errorf("talent data incomplete")
	}
	if _, err := time.Parse(time.RFC3339, d.Fetched); err != nil {
		return fmt.Errorf("talent data has no fetch time")
	}
	for _, s := range d.Specs {
		if len(s.ClassNodes) == 0 || len(s.SpecNodes) == 0 {
			return fmt.Errorf("%s %s has an empty tree", s.Name, s.Class)
		}
		for _, id := range append(append([]int{}, s.ClassNodes...), s.SpecNodes...) {
			if d.Nodes[id] == nil {
				return fmt.Errorf("%s %s references missing node %d", s.Name, s.Class, id)
			}
		}
	}
	return nil
}

// Normalize applies what the API leaves implicit: a hero tree's entry
// node is granted when the tree is chosen (13 points fill the other 13 of
// 14 nodes at level 90). Idempotent.
func (d *RetailData) Normalize() {
	for si := range d.Specs {
		s := &d.Specs[si]
		// The API lists hero nodes inside spec_talent_nodes too: they
		// belong to their hero tree only (budgets, gates, layout).
		hero := map[int]bool{}
		for _, h := range s.Hero {
			for _, id := range h.Nodes {
				hero[id] = true
			}
		}
		spec := s.SpecNodes[:0:0]
		for _, id := range s.SpecNodes {
			if !hero[id] {
				spec = append(spec, id)
			}
		}
		s.SpecNodes = spec
		for _, h := range s.Hero {
			in := map[int]bool{}
			for _, id := range h.Nodes {
				in[id] = true
			}
			for _, id := range h.Nodes {
				n := d.Nodes[id]
				if n == nil {
					continue
				}
				root := true
				for _, p := range n.After {
					if in[p] {
						root = false
					}
				}
				if root && n.Free == 0 {
					n.Free = n.Max
				}
			}
		}
	}
}

// Fresh: usable under Blizzard's 30-day limit.
func (d *RetailData) Fresh(now time.Time) bool {
	t, err := time.Parse(time.RFC3339, d.Fetched)
	return err == nil && now.Sub(t) <= RetailMaxAge
}

// Spec by ID.
func (d *RetailData) Spec(id int) *RSpec {
	for i := range d.Specs {
		if d.Specs[i].ID == id {
			return &d.Specs[i]
		}
	}
	return nil
}

// SpecByName: "Marksmanship Hunter" or "Hunter: Marksmanship".
func (d *RetailData) SpecByName(name string) *RSpec {
	l := strings.ToLower(name)
	for i := range d.Specs {
		s := &d.Specs[i]
		if strings.Contains(l, strings.ToLower(s.Name)) && strings.Contains(l, strings.ToLower(s.Class)) {
			return s
		}
	}
	return nil
}

// ---- Allocation (stored in a build's Config) ----

// Config keys: spec, hero, n.<node>=rank, c.<node>=option index.

// RAlloc reads the talent part of a config.
type RAlloc struct {
	Spec, Hero int
	Rank       map[int]int
	Choice     map[int]int
}

func ReadAlloc(c Config) RAlloc {
	a := RAlloc{Rank: map[int]int{}, Choice: map[int]int{}}
	a.Spec, _ = strconv.Atoi(c["spec"])
	a.Hero, _ = strconv.Atoi(c["hero"])
	for k, v := range c {
		n, _ := strconv.Atoi(v)
		if id, ok := strings.CutPrefix(k, "n."); ok {
			if i, err := strconv.Atoi(id); err == nil && n > 0 {
				a.Rank[i] = n
			}
		} else if id, ok := strings.CutPrefix(k, "c."); ok {
			if i, err := strconv.Atoi(id); err == nil {
				a.Choice[i] = n
			}
		}
	}
	return a
}

// Write stores the allocation, replacing the old talent keys.
func (a RAlloc) Write(c Config) {
	for k := range c {
		if strings.HasPrefix(k, "n.") || strings.HasPrefix(k, "c.") {
			delete(c, k)
		}
	}
	c["spec"] = strconv.Itoa(a.Spec)
	if a.Hero != 0 {
		c["hero"] = strconv.Itoa(a.Hero)
	} else {
		delete(c, "hero")
	}
	for id, r := range a.Rank {
		if r > 0 {
			c["n."+strconv.Itoa(id)] = strconv.Itoa(r)
		}
	}
	for id, o := range a.Choice {
		if a.Rank[id] > 0 {
			c["c."+strconv.Itoa(id)] = strconv.Itoa(o)
		}
	}
}

func (a RAlloc) clone() RAlloc {
	b := RAlloc{Spec: a.Spec, Hero: a.Hero, Rank: map[int]int{}, Choice: map[int]int{}}
	for k, v := range a.Rank {
		b.Rank[k] = v
	}
	for k, v := range a.Choice {
		b.Choice[k] = v
	}
	return b
}

// ---- Rules ----

// RTree is one of a spec's trees, resolved.
type RTree struct {
	Kind   string // class | spec | hero
	Name   string
	Nodes  []*RNode
	Budget int
	Gates  []RGate
}

// Trees of a spec for an allocation (the hero tree only once chosen).
func (d *RetailData) Trees(s *RSpec, a RAlloc) []RTree {
	res := func(ids []int) []*RNode {
		var ns []*RNode
		for _, id := range ids {
			if n := d.Nodes[id]; n != nil {
				ns = append(ns, n)
			}
		}
		return ns
	}
	gates := func(kind string) []RGate {
		var g []RGate
		for _, x := range s.Gates {
			if x.Tree == kind {
				g = append(g, x)
			}
		}
		return g
	}
	t := []RTree{
		{Kind: "class", Name: s.Class, Nodes: res(s.ClassNodes), Budget: d.Budget.Class, Gates: gates("class")},
		{Kind: "spec", Name: s.Name, Nodes: res(s.SpecNodes), Budget: d.Budget.Spec, Gates: gates("spec")},
	}
	for _, h := range s.Hero {
		if h.ID == a.Hero {
			t = append(t, RTree{Kind: "hero", Name: h.Name, Nodes: res(h.Nodes), Budget: d.Budget.Hero})
		}
	}
	return t
}

// Spent in a tree (granted ranks are free).
func (t RTree) Spent(a RAlloc, beforeRow int) int {
	n := 0
	for _, x := range t.Nodes {
		if beforeRow >= 0 && x.Row >= beforeRow {
			continue
		}
		if r := a.Rank[x.ID] - x.Free; r > 0 {
			n += r
		}
	}
	return n
}

func (t RTree) has(id int) bool {
	for _, n := range t.Nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

// reachable: the node is an entry point, or any prerequisite in the same
// tree is maxed. Prerequisites outside the tree are ignored.
func (t RTree) reachable(n *RNode, a RAlloc) bool {
	inTree := 0
	for _, p := range n.After {
		if !t.has(p) {
			continue
		}
		inTree++
		for _, x := range t.Nodes {
			if x.ID == p && a.Rank[p] >= x.Max {
				return true
			}
		}
	}
	return inTree == 0
}

// gateOK: the points spent at or above each gate's row meet it, for
// every gate above the node.
func (t RTree) gateOK(n *RNode, a RAlloc) (bool, string) {
	for _, g := range t.Gates {
		if n.Row > g.Row {
			if got := t.Spent(a, g.Row+1); got < g.Points {
				return false, fmt.Sprintf("Spend %d more %s points above this row first", g.Points-got, t.Kind)
			}
		}
	}
	return true, ""
}

// RetailCheck validates a whole allocation: every point reachable, gates
// met, budgets kept, choices valid. Returns problems (none = valid).
func (d *RetailData) RetailCheck(a RAlloc) []string {
	s := d.Spec(a.Spec)
	if s == nil {
		return []string{"Pick a specialization"}
	}
	var bad []string
	seen := map[int]bool{}
	for _, t := range d.Trees(s, a) {
		if sp := t.Spent(a, -1); sp > t.Budget {
			bad = append(bad, fmt.Sprintf("%s tree: %d of %d points", t.Name, sp, t.Budget))
		}
		for _, n := range t.Nodes {
			seen[n.ID] = true
			r := a.Rank[n.ID]
			if r == 0 {
				continue
			}
			if r > n.Max {
				bad = append(bad, fmt.Sprintf("%s: rank %d of %d", nodeName(n, a), r, n.Max))
			}
			if r > n.Free {
				if !t.reachable(n, a) {
					bad = append(bad, nodeName(n, a)+" isn't connected")
				}
				if ok, why := t.gateOK(n, a); !ok {
					bad = append(bad, nodeName(n, a)+": "+why)
				}
			}
			if n.Type == "CHOICE" && (a.Choice[n.ID] < 0 || a.Choice[n.ID] >= len(n.Opts)) {
				bad = append(bad, fmt.Sprintf("Pick one side of the choice node %d", n.ID))
			}
		}
	}
	for id, r := range a.Rank {
		if r > 0 && !seen[id] {
			bad = append(bad, fmt.Sprintf("Talent %d isn't in this spec's trees", id))
		}
	}
	sort.Strings(bad)
	return bad
}

func nodeName(n *RNode, a RAlloc) string {
	if len(n.Opts) == 0 {
		return fmt.Sprintf("Talent %d", n.ID)
	}
	o := a.Choice[n.ID]
	if o < 0 || o >= len(n.Opts) {
		o = 0
	}
	return n.Opts[o].Name
}

// Seed: a fresh allocation with granted ranks.
func (d *RetailData) Seed(spec, hero int) RAlloc {
	a := RAlloc{Spec: spec, Hero: hero, Rank: map[int]int{}, Choice: map[int]int{}}
	if s := d.Spec(spec); s != nil {
		for _, t := range d.Trees(s, a) {
			for _, n := range t.Nodes {
				if n.Free > 0 {
					a.Rank[n.ID] = n.Free
				}
			}
		}
	}
	return a
}

// Add one rank (or pick option opt on a choice node). Returns the new
// allocation or why not.
func (d *RetailData) Add(a RAlloc, id, opt int) (RAlloc, error) {
	s := d.Spec(a.Spec)
	if s == nil {
		return a, fmt.Errorf("pick a specialization")
	}
	for _, t := range d.Trees(s, a) {
		if !t.has(id) {
			continue
		}
		n := d.Nodes[id]
		if len(n.Opts) == 0 {
			return a, fmt.Errorf("that talent isn't available to this specialization")
		}
		b := a.clone()
		if n.Type == "CHOICE" && b.Rank[id] > 0 {
			if opt == b.Choice[id] {
				return a, fmt.Errorf("already chosen")
			}
			b.Choice[id] = opt // swap sides, same cost
			return b, nil
		}
		if b.Rank[id] >= n.Max {
			return a, fmt.Errorf("%s is at its max rank", nodeName(n, b))
		}
		if t.Spent(a, -1) >= t.Budget {
			return a, fmt.Errorf("no %s points left (%d of %d)", t.Kind, t.Budget, t.Budget)
		}
		if !t.reachable(n, a) {
			return a, fmt.Errorf("max a connected talent above it first")
		}
		if ok, why := t.gateOK(n, a); !ok {
			return a, fmt.Errorf("%s", why)
		}
		if n.Type == "CHOICE" {
			if opt < 0 || opt >= len(n.Opts) {
				opt = 0
			}
			b.Choice[id] = opt
		}
		b.Rank[id]++
		return b, nil
	}
	return a, fmt.Errorf("that talent isn't in this build's trees")
}

// Remove one rank; refused when it would orphan or un-gate other points.
func (d *RetailData) Remove(a RAlloc, id int) (RAlloc, error) {
	n := d.Nodes[id]
	if n == nil || a.Rank[id] <= n.Free {
		return a, fmt.Errorf("nothing to remove")
	}
	b := a.clone()
	b.Rank[id]--
	if b.Rank[id] == 0 {
		delete(b.Rank, id)
		delete(b.Choice, id)
	}
	if bad := d.RetailCheck(b); len(bad) > 0 {
		return a, fmt.Errorf("other talents depend on it (%s)", bad[0])
	}
	return b, nil
}

// SetHero switches hero trees, clearing the old tree's points.
func (d *RetailData) SetHero(a RAlloc, hero int) RAlloc {
	s := d.Spec(a.Spec)
	b := a.clone()
	if s != nil {
		for _, h := range s.Hero {
			if h.ID == a.Hero {
				for _, id := range h.Nodes {
					delete(b.Rank, id)
					delete(b.Choice, id)
				}
			}
		}
	}
	b.Hero = hero
	seed := d.Seed(a.Spec, hero)
	for id, r := range seed.Rank {
		if b.Rank[id] < r {
			b.Rank[id] = r
		}
	}
	return b
}
