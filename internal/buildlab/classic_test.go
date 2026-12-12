package buildlab

import (
	"strings"
	"testing"
	"time"
)

// WoW Forever talents: 51 points, 5 per row in the same tree, arrows,
// orphan-safe removal, share round trip, 30-day limit.
func TestForeverTalentRules(t *testing.T) {
	now := time.Now()
	d := SyntheticClassic(now)
	if err := CheckClassic(d); err != nil {
		t.Fatal(err)
	}
	cl := d.Classes[0]
	t0, t1 := cl.Trees[0], cl.Trees[1]
	a := CAlloc{Class: cl.ID, Rank: map[int]int{}}
	row := func(tr CTree, r, c int) int { return tr.Nodes[(r-1)*3+(c-1)] }
	var err error
	// Row 2 needs 5 points in that tree; points in another tree don't count.
	for i := 0; i < 5; i++ {
		a, _ = d.CAdd(a, row(t1, 1, 1))
	}
	if _, err = d.CAdd(a, row(t0, 2, 2)); err == nil || !strings.Contains(err.Error(), "5 more points") {
		t.Fatalf("other tree's points opened the row: %v", err)
	}
	for i := 0; i < 4; i++ {
		a, _ = d.CAdd(a, row(t0, 1, 2))
	}
	if _, err = d.CAdd(a, row(t0, 2, 2)); err == nil {
		t.Fatal("4 points opened row 2")
	}
	a, _ = d.CAdd(a, row(t0, 1, 3))
	if a, err = d.CAdd(a, row(t0, 2, 2)); err != nil {
		t.Fatalf("5 points in the tree open row 2: %v", err)
	}
	// Arrow: row 3 col 1 needs row 1 col 1 maxed (and 10 points above).
	for i := 0; i < 4; i++ {
		a, _ = d.CAdd(a, row(t0, 2, 2))
	}
	if _, err = d.CAdd(a, row(t0, 3, 1)); err == nil || !strings.Contains(err.Error(), "arrow") {
		t.Fatalf("arrow not enforced: %v", err)
	}
	for i := 0; i < 5; i++ {
		a, _ = d.CAdd(a, row(t0, 1, 1))
	}
	if a, err = d.CAdd(a, row(t0, 3, 1)); err != nil {
		t.Fatalf("arrow met: %v", err)
	}
	// Removing the arrow's source would orphan it: refused.
	if _, err = d.CRemove(a, row(t0, 1, 1)); err == nil {
		t.Fatal("orphaning removal allowed")
	}
	// Removing a point that drops a row below its need: refused.
	t2 := cl.Trees[2]
	c := CAlloc{Class: cl.ID, Rank: map[int]int{}}
	for i := 0; i < 5; i++ {
		c, _ = d.CAdd(c, row(t2, 1, 1))
	}
	c, _ = d.CAdd(c, row(t2, 2, 1))
	if _, err = d.CRemove(c, row(t2, 1, 1)); err == nil {
		t.Fatal("row-breaking removal allowed")
	}
	if _, err = d.CRemove(c, row(t2, 2, 1)); err != nil {
		t.Fatal("a leaf comes off")
	}
	if d.TreeSplit(a) != "16/5/0" {
		t.Fatalf("split %s", d.TreeSplit(a))
	}
	// 51 points maximum.
	b := CAlloc{Class: cl.ID, Rank: map[int]int{}}
	for _, tr := range cl.Trees {
		for _, id := range tr.Nodes {
			for k := 0; k < 5; k++ {
				if nb, err := d.CAdd(b, id); err == nil {
					b = nb
				}
			}
		}
	}
	if d.Spent(b) != ForeverPoints || len(d.CheckCAlloc(b)) != 0 {
		t.Fatalf("filled %d points, problems %v", d.Spent(b), d.CheckCAlloc(b))
	}
	// Share round trip keeps a valid build; a tampered one is flagged.
	cfg := Config{}
	a.Write(cfg)
	link, err := Link(Payload{V: 1, Game: ForeverKey, Tool: ForeverTalentToolID, Name: "x", Config: cfg})
	if err != nil || !strings.HasPrefix(link, ShareBase) {
		t.Fatal(err, link)
	}
	p, err := Decode(link)
	if err != nil || len(d.CheckCAlloc(ReadCAlloc(p.Config))) != 0 || ReadCAlloc(p.Config).Rank[row(t0, 3, 1)] != 1 {
		t.Fatalf("link round trip: %v", err)
	}
	cfg["n.1"] = "5"
	if len(d.CheckCAlloc(ReadCAlloc(cfg))) == 0 {
		t.Fatal("foreign talent not flagged")
	}
	// Tool availability and the 30-day limit.
	SetClassic(d)
	defer SetClassic(nil)
	if Classic() == nil || Tools["wow-talents"].Applies(ForeverKey, nil, nil) || !Tools[ForeverTalentToolID].Applies(ForeverKey, nil, nil) {
		t.Fatal("Forever gets the live calculator in place of the text tool")
	}
	SetClassic(SyntheticClassic(now.Add(-40 * 24 * time.Hour)))
	if Classic() != nil {
		t.Fatal("stale data used")
	}
}
