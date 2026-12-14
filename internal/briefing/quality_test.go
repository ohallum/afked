package briefing

import (
	"testing"

	"afked/internal/intel"
)

func hasCheck(r QualityReport, check string) bool {
	for _, f := range r.Findings {
		if f.Check == check {
			return true
		}
	}
	return false
}

// TestQualityFindsFounderDefects (BACKLOG P1-1): the benchmark finds the
// kinds of defect the founder's audits found by hand: a TikTok lead, an
// empty catch-up, broken text, a leak near the top. A clean briefing of
// real changes scores higher than a noisy one.
func TestQualityFindsFounderDefects(t *testing.T) {
	noisy := Briefing{GameName: "Minecraft", Stories: []Story{
		st(0, "'Minecraft Mommy' goes viral on TikTok for giving good boys gaming tips", intel.Guides, 99, "press", nil),
	}}
	r := Quality(noisy, impNow)
	if !hasCheck(r, "low-value lead") {
		t.Fatalf("the TikTok lead isn't flagged: %v", r.Findings)
	}
	clean := Briefing{GameName: "WoW Forever", Stories: []Story{
		st(0, "Mage Buffs in Hotfixes", intel.Updates, 99, "press", []intel.Fact{{Kind: "buff", Text: "Frostbolt damage increased by 5%"}}),
	}}
	if rc := Quality(clean, impNow); rc.Score <= r.Score || hasCheck(rc, "low-value lead") || hasCheck(rc, "chip polarity") {
		t.Fatalf("clean %.0f %v vs noisy %.0f", rc.Score, rc.Findings, r.Score)
	}
	// Broken text, as the founder saw it.
	for _, l := range []string{"Patch 1.17 has been released for ELDEN RING .", "Collect 15x Winterspring Blood Sample ()", "You'll be able to [. ]", "Hunter:", "Read the full announcement here"} {
		var got []string
		artifacts(func(check, where, text string, w float64) { got = append(got, check) }, "x", l)
		if len(got) == 0 {
			t.Errorf("%q isn't flagged", l)
		}
	}
	for _, l := range []string{"Frostbolt damage increased by 5%", "Patch 1.17 is live.", "Hunter: Decreased the enemy detection radius from 30 meters to 22 meters"} {
		var got []string
		artifacts(func(check, where, text string, w float64) { got = append(got, check+": "+text) }, "x", l)
		if len(got) > 0 {
			t.Errorf("a clean line is flagged: %v", got)
		}
	}
	// Stories but no catch-up rows (TF2).
	empty := Briefing{GameName: "Team Fortress 2", Stories: []Story{st(0, "Community spotlight: hats of the week", intel.Community, 10, "community", nil)}}
	if !hasCheck(Quality(empty, impNow), "empty catch-up") && len(Compose(empty, impNow).CatchUp) == 0 {
		t.Fatal("an empty catch-up over news isn't flagged")
	}
}
