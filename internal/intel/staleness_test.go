package intel

import (
	"testing"
	"time"

	"afked/internal/sources"
)

func TestStaleNotice(t *testing.T) {
	now := time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC)
	title := "Blizzard has announced emergency WoW: Forever realm maintenance tonight to fix a critical issue"
	if !StaleNotice(title, "", now.Add(-22*time.Hour), time.Time{}, now) {
		t.Error("yesterday's 'tonight' maintenance has passed")
	}
	if StaleNotice(title, "", now.Add(-4*time.Hour), time.Time{}, now) {
		t.Error("this afternoon's notice for tonight is still ahead")
	}
	if StaleNotice("Maintenance: known issue with lost items, compensation coming", "", now.Add(-48*time.Hour), time.Time{}, now) {
		t.Error("an ongoing gameplay problem stays")
	}
	if !StaleNotice("Scheduled maintenance", "", now.Add(-2*time.Hour), now.Add(-time.Hour), now) {
		t.Error("ended")
	}
	if StaleNotice("Tier Token Grouping", "", now.Add(-72*time.Hour), time.Time{}, now) {
		t.Error("not a maintenance notice")
	}
}

func TestLowContextTitle(t *testing.T) {
	for title, want := range map[string]bool{
		"Ditto, we were thinking about playing WoW: Forever while writing this caption 😂": true,
		"😳🔥":                                     true,
		"WoW: Forever Raid Overview | Blizzard":  false,
		"New dungeon first look: Hall of Thanes": false,
		"Patch 1.60.2 hotfixes are now live":     false,
	} {
		if got := LowContextTitle(title); got != want {
			t.Errorf("%q: got %v want %v", title, got, want)
		}
	}
}

// TestRaidDropsAreNotRewards (founder review, 2026-12-10): "drops tier
// tokens from across all three raids" is loot, not a Twitch Drops event.
func TestRaidDropsAreNotRewards(t *testing.T) {
	loot := sources.Item{Title: "Tier Token Grouping The first tier of WoW: Forever drops tier tokens from across all three raids", Kind: "press", Role: "site"}
	if Classify(loot) == Events {
		t.Fatal("raid loot classified as a reward event")
	}
	if Classify(sources.Item{Title: "Twitch Drops are live: earn a free mount this weekend", Kind: "press", Role: "site"}) != Events {
		t.Fatal("real Twitch Drops are a reward event")
	}
}
