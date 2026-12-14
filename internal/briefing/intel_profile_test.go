package briefing

import (
	"testing"

	"afked/internal/catalog"
	"afked/internal/intel"
)

// TestNoEmptyTopic (founder, 2026-12-14: Path of Exile 2 showed a
// "Crafting" heading with nothing under it; WoW Forever "Gear
// Progression"): a topic whose only rows show elsewhere isn't listed.
func TestNoEmptyTopic(t *testing.T) {
	p := catalog.ProfileFor("ggg-poe2")
	if p == nil {
		t.Skip("no profile")
	}
	b := Briefing{GameName: "Path of Exile 2", Intel: p, Stories: []Story{
		st(0, "POE 2 Shadow Infiltrator Ascendancy build guide", intel.Guides, 90, "press", nil),
	}}
	tagIntel(b.Stories, p, false)
	for _, tp := range b.IntelTopics(nil, "", impNow) {
		if len(tp.Rows) == 0 {
			t.Fatalf("topic %q listed with no rows", tp.Topic.Label)
		}
	}
}
