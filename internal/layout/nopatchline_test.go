package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// v0.95.0 (QA: Fortnite, Titanfall 2, Balatro, Sekiro and 12 more said "No
// patch feed for <game> yet" though their official news answered): the
// card says what is true. No patch notes in AFKed's sources; when the
// developer last posted, if AFKed has that post; never "No patch feed".
func TestNoPatchNotesLineIsHonest(t *testing.T) {
	now := time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC)
	story := func(title string, official bool, kind string, ago time.Duration) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: title, Title: title, URL: "https://example.com/" + title, Source: "x", Official: official, Kind: kind, Published: now.Add(-ago)}}
	}
	cases := []struct {
		game    string
		stories []briefing.Story
		want    string
	}{
		// Press only (Fortnite: fortnite.com answers 403; Dexerto, Polygon, Destructoid answer).
		{"Fortnite", []briefing.Story{story("Fortnite x The Lord of the Rings release countdown", false, "press", 24*time.Hour)},
			"No Fortnite patch notes in AFKed's sources yet. " + briefing.PressPatchWhy + " They show here as soon as a source posts them."},
		// The developer's own news answered, with no patch post (Titanfall 2 on Steam News).
		{"Titanfall 2", []briefing.Story{story("Titanfall 2 is 30% off", true, "official", 300*24*time.Hour)},
			"No Titanfall 2 patch notes in AFKed's sources yet. Its developer last posted on Mar 3."},
		// A post from an earlier year carries its year.
		{"Sekiro", []briefing.Story{story("Sekiro wins Game of the Year", true, "official", 700*24*time.Hour)},
			"No Sekiro patch notes in AFKed's sources yet. Its developer last posted on Jan 27, 2025."},
		// An official video is not "a post"; the newest official article counts.
		{"Balatro", []briefing.Story{story("Balatro trailer", true, "video", 2*24*time.Hour), story("Balatro 1.0.1 is out on mobile", true, "official", 40*24*time.Hour)},
			"No Balatro patch notes in AFKed's sources yet. Its developer last posted on Nov 18."},
	}
	for _, c := range cases {
		b := briefing.Briefing{GameKey: "g", GameName: c.game, State: briefing.StateFresh, Generated: now, CachedAt: now, Stories: c.stories}
		if got := NoPatchNotesLine(b, now); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.game, got, c.want)
		}
		tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now))
		if strings.Contains(tx, "No patch feed") || strings.Contains(tx, "All caught up") {
			t.Errorf("%s: card still says %q or claims caught up:\n%s", c.game, "No patch feed", tx)
		}
	}
}
