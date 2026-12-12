package buildlab

import (
	"strings"
	"testing"
	"time"
)

// synthRetail: a small synthetic data set shaped like Blizzard's (never
// shipped). 30 specs and 500 nodes satisfy CheckRetail.
func synthRetail(now time.Time) *RetailData {
	d := &RetailData{Source: RetailSource, Fetched: now.Add(-48 * time.Hour).UTC().Format(time.RFC3339), Budget: RBudget{Class: 3, Spec: 4, Hero: 2}, Nodes: map[int]*RNode{}}
	opt := func(name string, ranks int) ROpt {
		o := ROpt{Name: name}
		for i := 0; i < ranks; i++ {
			o.Desc = append(o.Desc, name+" rank")
		}
		return o
	}
	id := 1000
	for sp := 0; sp < 30; sp++ {
		s := RSpec{ID: 100 + sp, Name: "Spec" + string(rune('A'+sp%26)), ClassID: 1, Class: "Testclass"}
		mk := func(row, col, max int, typ string, after ...int) int {
			id++
			n := &RNode{ID: id, Row: row, Col: col, Max: max, Type: typ, After: after, Opts: []ROpt{opt("T"+string(rune('a'+id%26)), max)}}
			if typ == "CHOICE" {
				n.Opts = append(n.Opts, opt("Alt", max))
			}
			d.Nodes[id] = n
			for _, p := range after {
				d.Nodes[p].Unlocks = append(d.Nodes[p].Unlocks, id)
			}
			return id
		}
		// class: root(1) -> mid(2 ranks) -> gated(1) at row 3 needing 2 above
		r := mk(1, 2, 1, "ACTIVE")
		mid := mk(2, 2, 2, "PASSIVE", r)
		g := mk(3, 2, 1, "PASSIVE", mid)
		s.ClassNodes = []int{r, mid, g}
		// spec: root -> choice -> leaf
		sr := mk(1, 2, 1, "ACTIVE")
		ch := mk(2, 2, 1, "CHOICE", sr)
		lf := mk(3, 2, 1, "PASSIVE", ch)
		s.SpecNodes = []int{sr, ch, lf}
		for k := 0; k < 12; k++ {
			s.SpecNodes = append(s.SpecNodes, mk(9, k, 1, "PASSIVE", lf))
		}
		h1 := mk(1, 1, 1, "ACTIVE")
		h2 := mk(2, 1, 1, "PASSIVE", h1)
		s.Hero = []RHero{{ID: 7, Name: "Hero A", Nodes: []int{h1, h2}}, {ID: 8, Name: "Hero B", Nodes: []int{mk(1, 1, 1, "ACTIVE")}}}
		s.Gates = []RGate{{Tree: "class", Row: 3, Points: 2}}
		d.Specs = append(d.Specs, s)
	}
	return d
}

func TestRetailTalents(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	d := synthRetail(now)
	if err := CheckRetail(d); err != nil {
		t.Fatal(err)
	}
	if !d.Fresh(now) || d.Fresh(now.Add(31*24*time.Hour)) {
		t.Fatal("30-day limit (Blizzard terms)")
	}
	s := d.Specs[0]
	c := s.ClassNodes
	a := d.Seed(s.ID, 7)
	var err error
	// Prerequisites: the mid node needs its parent maxed.
	if _, err = d.Add(a, c[1], 0); err == nil {
		t.Fatal("prerequisite not enforced")
	}
	a, _ = d.Add(a, c[0], 0)
	a, _ = d.Add(a, c[1], 0)
	// Gate: row 3 needs 2 points above; we have 2 (1 + 1)... parent not maxed yet.
	if _, err = d.Add(a, c[2], 0); err == nil {
		t.Fatal("parent must be maxed")
	}
	a, _ = d.Add(a, c[1], 0) // mid 2/2: 3 points spent = budget
	if _, err = d.Add(a, c[2], 0); err == nil || !strings.Contains(err.Error(), "no class points left") {
		t.Fatalf("budget: %v", err)
	}
	// Removing the root would orphan the mid node: refused.
	if _, err = d.Remove(a, c[0]); err == nil {
		t.Fatal("orphaning removal must be refused")
	}
	if b, err := d.Remove(a, c[1]); err != nil || b.Rank[c[1]] != 1 {
		t.Fatal("removing a leaf rank works")
	}
	// Choice nodes: pick a side, swap sides for free.
	sp := s.SpecNodes
	a, _ = d.Add(a, sp[0], 0)
	a, _ = d.Add(a, sp[1], 1)
	if a.Choice[sp[1]] != 1 || a.Rank[sp[1]] != 1 {
		t.Fatal("choice side")
	}
	a, _ = d.Add(a, sp[1], 0)
	if a.Choice[sp[1]] != 0 || a.Rank[sp[1]] != 1 {
		t.Fatal("swap sides")
	}
	// Hero tree: only the chosen one's nodes; switching clears points.
	h := s.Hero[0].Nodes
	a, _ = d.Add(a, h[0], 0)
	a, _ = d.Add(a, h[1], 0)
	if _, err = d.Add(a, s.Hero[1].Nodes[0], 0); err == nil {
		t.Fatal("the other hero tree is not in this build")
	}
	b := d.SetHero(a, 8)
	if b.Rank[h[0]] != 0 || b.Hero != 8 {
		t.Fatal("switching hero trees clears the old tree")
	}
	// Round trip through a build config (share code) stays valid.
	cfg := Config{}
	a.Write(cfg)
	back := ReadAlloc(cfg)
	if len(d.RetailCheck(back)) != 0 || back.Rank[c[1]] != 2 || back.Choice[sp[1]] != 0 {
		t.Fatalf("config round trip: %+v %v", back, d.RetailCheck(back))
	}
	code, err := Encode(Payload{V: 1, Game: RetailGame, Tool: RetailToolID, Name: "x", Config: cfg})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Decode(code)
	if err != nil || len(d.RetailCheck(ReadAlloc(p.Config))) != 0 {
		t.Fatalf("share code keeps a valid talent build: %v %v", err, d.RetailCheck(ReadAlloc(p.Config)))
	}
	// A tampered import is reported, not trusted.
	cfg["n.999999"] = "3"
	if len(d.RetailCheck(ReadAlloc(cfg))) == 0 {
		t.Fatal("unknown talents in an import must be flagged")
	}
	// The tool appears for Retail only with fresh data; the text-only
	// tool stays for other editions.
	retailNow = func() time.Time { return now }
	defer func() { retailNow = time.Now; SetRetail(nil) }()
	SetRetail(d)
	if Retail() == nil || len(For(RetailGame, nil, nil)) == 0 || Tools[RetailToolID].Applies("bnet-wowclassic", nil, nil) {
		t.Fatal("tool availability")
	}
	for _, tl := range For(RetailGame, nil, nil) {
		if tl.ID == "wow-talents" {
			t.Fatal("Retail with data: the live calculator replaces the text-only one")
		}
	}
	old := synthRetail(now.Add(-40 * 24 * time.Hour))
	SetRetail(old)
	if Retail() != nil {
		t.Fatal("data older than 30 days is refused")
	}
}
