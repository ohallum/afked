package briefing

import (
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// CI, v0.94.7 RC6: PoE 2's Your Next Move read "Farm · How to unlock all six
// Charm slots in Path of Exile 2", Destructoid's guide headline. A move
// whose words are a story's headline answers to that story's move rules,
// whatever index it carries.
func TestMoveThatIsAGuideHeadlineIsDropped(t *testing.T) {
	now := time.Date(2026, 12, 18, 19, 0, 0, 0, time.UTC)
	patch := Story{Item: sources.Item{ID: "p", Title: "0.4.0d Patch Notes", Summary: "Fixed a crash.", Category: sources.CatPatch, Official: true, Source: "Grinding Gear Games", Published: now.Add(-5 * time.Hour)}, Section: intel.Updates}
	guide := Story{Item: sources.Item{ID: "g", Title: "How to unlock all six Charm slots in Path of Exile 2", Source: "Destructoid", Kind: "press", Published: now.Add(-3 * time.Hour)}, Section: intel.Guides}
	b := Briefing{GameKey: "ggg-poe2", GameName: "Path of Exile 2", Generated: now, Stories: []Story{patch, guide},
		Opportunities: []Opportunity{{Kind: "Farm", Text: guide.Title, Source: "Destructoid", Index: 0}}}
	for _, m := range Compose(b, now).NextMove {
		if m.Text == guide.Title {
			t.Fatalf("a guide headline is a Next Move: %+v", m)
		}
	}
}
