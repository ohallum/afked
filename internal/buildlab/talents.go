package buildlab

import (
	"fmt"
	"sort"
)

// Talent rules engine (Classic-style trees: three trees, a row unlocks
// every 5 points spent in that tree, prerequisites, rank caps, a budget by
// level). Data-agnostic: real trees load only from a permitted dataset
// (ADR-0023). Tests use a synthetic tree, never shipped as game data.

// TalentTree is one tree of a class.
type TalentTree struct {
	Name    string
	Talents []Talent
}

// Talent is one node.
type Talent struct {
	ID       string
	Name     string
	Row, Col int    // row 0 = top
	MaxRank  int    //
	Requires string // prerequisite talent ID (must be maxed)
	Desc     []string
}

// TalentRules: the edition's rules.
type TalentRules struct {
	PointsPerRow int // points spent in a tree to unlock the next row
	FirstLevel   int // level of the first point
}

// Budget: points available at a level.
func (r TalentRules) Budget(level int) int {
	if level < r.FirstLevel {
		return 0
	}
	return level - r.FirstLevel + 1
}

// Alloc: ranks by talent ID.
type Alloc map[string]int

func (a Alloc) spentIn(t TalentTree, belowRow int) int {
	n := 0
	for _, x := range t.Talents {
		if belowRow < 0 || x.Row < belowRow {
			n += a[x.ID]
		}
	}
	return n
}

// Total points spent.
func (a Alloc) Total() int {
	n := 0
	for _, v := range a {
		n += v
	}
	return n
}

func findTalent(trees []TalentTree, id string) (int, Talent, bool) {
	for i, t := range trees {
		for _, x := range t.Talents {
			if x.ID == id {
				return i, x, true
			}
		}
	}
	return 0, Talent{}, false
}

// CanAdd: whether one more rank can go into a talent, and why not.
func CanAdd(trees []TalentTree, r TalentRules, level int, a Alloc, id string) (bool, string) {
	ti, t, ok := findTalent(trees, id)
	if !ok {
		return false, "unknown talent"
	}
	if a[id] >= t.MaxRank {
		return false, fmt.Sprintf("%s is at its maximum rank (%d)", t.Name, t.MaxRank)
	}
	if a.Total() >= r.Budget(level) {
		return false, fmt.Sprintf("no points left at level %d", level)
	}
	if need := t.Row * r.PointsPerRow; a.spentIn(trees[ti], t.Row) < need {
		return false, fmt.Sprintf("spend %d points in %s to unlock this row", need, trees[ti].Name)
	}
	if t.Requires != "" {
		_, p, _ := findTalent(trees, t.Requires)
		if a[p.ID] < p.MaxRank {
			return false, fmt.Sprintf("needs %d/%d in %s first", p.MaxRank, p.MaxRank, p.Name)
		}
	}
	return true, ""
}

// CheckAlloc: the whole allocation obeys every rule (used after edits, imports
// and removals).
func CheckAlloc(trees []TalentTree, r TalentRules, level int, a Alloc) []string {
	var probs []string
	if a.Total() > r.Budget(level) {
		probs = append(probs, fmt.Sprintf("%d points spent, %d available at level %d", a.Total(), r.Budget(level), level))
	}
	for ti, tr := range trees {
		for _, t := range tr.Talents {
			n := a[t.ID]
			if n == 0 {
				continue
			}
			if n > t.MaxRank {
				probs = append(probs, t.Name+" is over its maximum rank")
			}
			if need := t.Row * r.PointsPerRow; a.spentIn(trees[ti], t.Row) < need {
				probs = append(probs, fmt.Sprintf("%s needs %d points above it in %s", t.Name, need, tr.Name))
			}
			if t.Requires != "" {
				_, p, _ := findTalent(trees, t.Requires)
				if a[p.ID] < p.MaxRank {
					probs = append(probs, t.Name+" needs "+p.Name+" maxed")
				}
			}
		}
	}
	return probs
}

// RemoveEffect: what removing one rank from a talent would invalidate
// (talents that depend on it, directly or by row requirements). The
// editor previews these and asks before cascading.
func RemoveEffect(trees []TalentTree, r TalentRules, level int, a Alloc, id string) []string {
	if a[id] == 0 {
		return nil
	}
	b := Alloc{}
	for k, v := range a {
		b[k] = v
	}
	b[id]--
	var lost []string
	for {
		bad := ""
		for ti, tr := range trees {
			for _, t := range tr.Talents {
				if b[t.ID] == 0 {
					continue
				}
				rowOK := b.spentIn(trees[ti], t.Row) >= t.Row*r.PointsPerRow
				reqOK := true
				if t.Requires != "" {
					_, p, _ := findTalent(trees, t.Requires)
					reqOK = b[p.ID] >= p.MaxRank
				}
				if !rowOK || !reqOK {
					bad = t.ID
				}
			}
		}
		if bad == "" {
			break
		}
		_, t, _ := findTalent(trees, bad)
		lost = append(lost, t.Name)
		b[bad] = 0
	}
	sort.Strings(lost)
	return lost
}

// Remove one rank, cascading removals of what it invalidates (confirmed
// by the player first).
func Remove(trees []TalentTree, r TalentRules, a Alloc, id string) Alloc {
	b := Alloc{}
	for k, v := range a {
		b[k] = v
	}
	if b[id] > 0 {
		b[id]--
	}
	for {
		changed := false
		for ti, tr := range trees {
			for _, t := range tr.Talents {
				if b[t.ID] == 0 {
					continue
				}
				rowOK := b.spentIn(trees[ti], t.Row) >= t.Row*r.PointsPerRow
				reqOK := true
				if t.Requires != "" {
					_, p, _ := findTalent(trees, t.Requires)
					reqOK = b[p.ID] >= p.MaxRank
				}
				if !rowOK || !reqOK {
					b[t.ID] = 0
					changed = true
				}
			}
		}
		if !changed {
			return b
		}
	}
}
