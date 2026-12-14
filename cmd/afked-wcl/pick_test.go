package main

import "testing"

// TestGearPickPairs (audit 2026-12-14 P1-2): the builds file never names
// the same trinket or ring for both slots; the pair's counts are pooled.
func TestGearPickPairs(t *testing.T) {
	top := func(m map[string]int) (string, int) {
		best, n := "", 0
		for k, v := range m {
			if v > n || (v == n && k < best) {
				best, n = k, v
			}
		}
		return best, n
	}
	gear := map[int]map[string]int{
		12: {"Blackhand's Breadth": 5, "Hand of Justice": 1},
		13: {"Blackhand's Breadth": 4, "Diamond Flask": 3},
		0:  {"Lionheart Helm": 6},
	}
	a, _ := gearPick(gear, 12, top)
	b, _ := gearPick(gear, 13, top)
	if a != "Blackhand's Breadth" || b != "Diamond Flask" {
		t.Fatalf("trinkets %q, %q", a, b)
	}
	if h, n := gearPick(gear, 0, top); h != "Lionheart Helm" || n != 6 {
		t.Fatalf("head %q %d", h, n)
	}
}
