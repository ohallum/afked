package layout

import (
	"testing"

	"afked/internal/briefing"
	"afked/internal/intel"
)

// TestRewardsNoDuplicateEvents: an event and its trailer are one row
// (founder, 2026-12-10: no redundancy on the site's pictures or in the app).
func TestRewardsNoDuplicateEvents(t *testing.T) {
	var b briefing.Briefing
	for _, title := range []string{"Apex Legends™: Winter Express Event", "Apex Legends™ Winter Express Event Trailer", "Double XP weekend"} {
		s := briefing.Story{Section: intel.Events}
		s.Title = title
		b.Stories = append(b.Stories, s)
	}
	if got := rewardsList(b); len(got) != 2 {
		t.Fatalf("want 2 events (trailer merged), got %d", len(got))
	}
}
