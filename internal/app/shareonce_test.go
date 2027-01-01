package app

import (
	"testing"
	"time"
)

// QA v0.95.2-RC3/RC4: the referral card closed every briefing. It closes
// the first game opened each day, and that game again that day; another
// game's briefing the same day ends without it; tomorrow starts over.
func TestShareEndOneGameADay(t *testing.T) {
	a, _, _, _ := newApp(t, &fakeFetcher{})
	day := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	a.Now = func() time.Time { return day }
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.shareEndTodayLocked("riot-lol") || !a.shareEndTodayLocked("riot-lol") {
		t.Error("first game of the day has no share card")
	}
	if a.shareEndTodayLocked("steam-730") {
		t.Error("second game of the day has the share card")
	}
	day = day.Add(24 * time.Hour)
	if !a.shareEndTodayLocked("steam-730") {
		t.Error("next day: no share card")
	}
}
