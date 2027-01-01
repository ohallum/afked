package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.95.2-RC7, Delta Force: Latest update stayed on Nov 12's notes while
// the developer's Dec 30 "New Year Update | Midnight Fireworks and the
// Return of Red MandelBricks" sat below it.
func TestNewerNamedUpdateBeatsOlderNotes(t *testing.T) {
	now := time.Date(2027, 1, 1, 19, 30, 0, 0, time.UTC)
	mk := func(title string, cat sources.Category, days int) Story {
		s := Story{}
		s.Title, s.Category, s.Official, s.Source, s.Kind = title, cat, true, "Steam News", "official"
		s.URL, s.Published = "https://store.steampowered.com/news/"+title, now.AddDate(0, 0, -days)
		return s
	}
	notes := mk("November 12 Update | Balance Adjustments and Bug Fixes", sources.CatUpdate, 50)
	b := Briefing{GameName: "Delta Force", LatestPatch: &notes, Stories: []Story{
		mk("New Year Update | Midnight Fireworks and the Return of Red MandelBricks", sources.CatUpdate, 2),
		mk("G.T.I. Security | Notice of penalties for violations", sources.CatNews, 4),
		mk("Community Update: What's next in 2027", sources.CatUpdate, 1),
	}}
	if p := b.TopPatch(); p == nil || p.Title != b.Stories[0].Title {
		t.Fatalf("TopPatch = %v, want the Dec 30 New Year Update", p)
	}
}
