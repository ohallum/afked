package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.94.3 (Rocket League): "S25 Patch Notes v2.80 · Live" was listed
// under Coming up. Patch notes are a changelog, not an event; the season
// post from the same day stays.
func TestPatchNotesAreNotComingUp(t *testing.T) {
	now := time.Date(2026, 12, 16, 21, 0, 0, 0, time.UTC)
	pub := time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC)
	b := Briefing{GameName: "Rocket League", Stories: []Story{
		{Item: sources.Item{Title: "Rocket League S25 Patch Notes v2.80", Official: true, Published: pub,
			Dated: []string{"Season Start - December 14, 2026 @ 9am PT / 5pm UTC."}}},
		{Item: sources.Item{Title: "Rocket League Season 25 Celebrates the Legends", Official: true, Published: pub,
			Dated: []string{"Season 25 starts December 14, 2026."}}},
	}}
	for _, u := range ComingUp(b, now) {
		if reChangelogName.MatchString(u.Name) {
			t.Errorf("patch notes listed as an event: %q", u.Name)
		}
	}
}
