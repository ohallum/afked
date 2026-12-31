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

// RC3 CI, second run: Minecraft.net answered with a web page, the creators
// were cooling down, Dexerto's items were old and the general press named
// Minecraft nowhere this month. An outage, named; the press's zero isn't a
// fault. A dedicated family's silent zero still is.
func TestOutageOfficialAndCreatorsDown(t *testing.T) {
	r := GameReport{Game: "Minecraft", Families: map[string]int{"Game sites": 15, "Gaming press": 0},
		FamilyErrors: map[string]string{"Official (non-Steam)": "Minecraft.net: site answered with a web page, not its feed (often a bot check)", "YouTube creators": "Get \"https://www.youtube.com/@Grian\": source cooling down (Retry-After / circuit breaker)"},
		FeedsTotal:   22, FeedsUpstream: 6}
	if out, why := r.Outage(2); !out {
		t.Errorf("Minecraft on CI: not an outage (%s)", why)
	}
	r.Families["YouTube creators"] = 0
	delete(r.FamilyErrors, "YouTube creators")
	if out, _ := r.Outage(2); out {
		t.Error("a dedicated family that silently gave nothing counted as an outage")
	}
}
