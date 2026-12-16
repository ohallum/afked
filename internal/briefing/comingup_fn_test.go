package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// TestComingUpFromOfficialChannel (v0.93.6, founder: Epic's Fortnite news
// as a source; Epic's site answers AFKed with HTTP 403, so the developer's
// own channel is the official word): "December 17 🚨 Doctor Doom lands in
// Fortnite Reload" from Fortnite's channel is Coming up on Dec 16; the
// same words from a creator aren't.
func TestComingUpFromOfficialChannel(t *testing.T) {
	loc := time.FixedZone("CST", -6*3600)
	now := time.Date(2026, 12, 16, 7, 0, 0, 0, loc)
	mk := func(src, role string) Story {
		return Story{Item: sources.Item{ID: src, Title: "December 17 🚨 Doctor Doom lands in Fortnite Reload with a new Marvel map!", Source: src, Role: role, Kind: "video",
			Published: time.Date(2026, 12, 13, 18, 0, 0, 0, time.UTC)}}
	}
	ups := ComingUp(Briefing{Stories: []Story{mk("Fortnite", "official")}}, now)
	if len(ups) != 1 || ups[0].Name != "Doctor Doom" || ups[0].When(now) != "Thu Dec 17 · tomorrow" {
		t.Fatalf("got %+v", ups)
	}
	if ups := ComingUp(Briefing{Stories: []Story{mk("SypherPK", "creator")}}, now); len(ups) != 0 {
		t.Errorf("a creator's video dated something: %+v", ups)
	}
}
