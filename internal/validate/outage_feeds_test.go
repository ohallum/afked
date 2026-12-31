package validate

import "testing"

// RC3 CI (run 52895382249): YouTube answered 503 to most of Minecraft's
// feeds; the one that answered had nothing current, so the flagship check
// failed on an outage. Most feeds down upstream, none failing otherwise:
// an outage. A silent zero with feeds up is still a fault.
func TestOutageWhenMostFeedsDown(t *testing.T) {
	down := GameReport{Game: "Minecraft", Families: map[string]int{"Video": 12}, FamilyErrors: map[string]string{}, FeedsTotal: 15, FeedsUpstream: 14}
	if out, why := down.Outage(2); !out {
		t.Errorf("14 of 15 feeds down: not an outage (%s)", why)
	}
	up := GameReport{Game: "Minecraft", Families: map[string]int{"Video": 12}, FamilyErrors: map[string]string{}, FeedsTotal: 15, FeedsUpstream: 2}
	if out, _ := up.Outage(2); out {
		t.Error("2 of 15 feeds down and nothing useful counted as an outage")
	}
	bug := GameReport{Game: "Minecraft", Families: map[string]int{"Video": 12}, FamilyErrors: map[string]string{}, FeedsTotal: 15, FeedsUpstream: 10, FeedsOtherErr: 1}
	if out, _ := bug.Outage(2); out {
		t.Error("a feed failing for another reason counted as an outage")
	}
}
