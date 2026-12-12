package buildlab

import "time"

// SyntheticRetail: a small synthetic data set shaped like Blizzard's, for
// tests only (never shown: the app loads only the downloaded file). 30 specs and 500 nodes satisfy CheckRetail.
func SyntheticRetail(now time.Time) *RetailData {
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
		s.Gates = []RGate{{Tree: "class", Row: 2, Points: 2}}
		d.Specs = append(d.Specs, s)
	}
	return d
}
