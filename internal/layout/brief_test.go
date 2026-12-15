package layout

import (
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
)

// TestRewardsNoDuplicateEvents: an event and its trailer are one row
// (founder, 2026-12-10: no redundancy on the site's pictures or in the app).
func TestRewardsNoDuplicateEvents(t *testing.T) {
	var b briefing.Briefing
	b.CachedAt = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, title := range []string{"Apex Legends™: Winter Express Event", "Apex Legends™ Winter Express Event Trailer", "Double XP weekend"} {
		s := briefing.Story{Section: intel.Events, Ends: b.CachedAt.Add(48 * time.Hour)} // R1: an opportunity has an end date
		s.Title = title
		b.Stories = append(b.Stories, s)
	}
	if got := rewardsList(b); len(got) != 2 {
		t.Fatalf("want 2 events (trailer merged), got %d", len(got))
	}
}
