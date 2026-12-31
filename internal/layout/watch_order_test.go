package layout

import (
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// QA v0.95.2-RC3: Siege's Newest listed Dec 9 and Dec 5 videos before
// yesterday's: the per-channel variety rule appended its top-up at the
// end. A section keeps its own order whatever rows variety picks.
func TestVariedKeepsOrder(t *testing.T) {
	now := time.Date(2026, 12, 31, 7, 0, 0, 0, time.UTC)
	var rows []vrow
	for i, ch := range []string{"A", "A", "A", "A", "B", "C"} {
		rows = append(rows, vrow{s: briefing.Story{Item: sources.Item{ID: string(rune('a' + i)), Source: ch, Published: now.AddDate(0, 0, -i)}}})
	}
	got := varied(rows, 5)
	for i := 1; i < len(got); i++ {
		if got[i].s.Published.After(got[i-1].s.Published) {
			t.Fatalf("out of order at %d: %v after %v", i, got[i].s.Published, got[i-1].s.Published)
		}
	}
	if len(got) != 5 {
		t.Errorf("%d rows, want 5", len(got))
	}
}
