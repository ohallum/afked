package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.8-RC1: Diablo III's Latest update card ("Season 41: Eternal
// Conflict", posted Nov 27 CT, "Diablo III Season 41 begins on December
// 18") turned into "No patch feed" on the evening of Dec 18: the
// three-week window counted from the post, not from the day it went live.
func TestAnnouncedUpdateStaysThreeWeeksFromItsStart(t *testing.T) {
	post := sources.Item{ID: "blizzard-d3-news:/en-us/article/24315748/season-41-eternal-conflict", Title: "Season 41: Eternal Conflict",
		Summary: "Diablo III Season 41 begins on December 18. Eradicate Hell's emissaries using powerful boons granted by the season theme, and more.",
		URL:     "https://news.blizzard.com/en-us/article/24315748/season-41-eternal-conflict",
		Source:  "Blizzard (Diablo III)", Category: "event", Published: time.Date(2026, 11, 28, 1, 0, 0, 0, time.UTC),
		Official: true, Kind: "official", Role: "official"}
	ct := time.FixedZone("CT", -6*3600)
	for _, c := range []struct {
		now  time.Time
		want bool
	}{
		{time.Date(2026, 12, 18, 0, 58, 0, 0, ct), true}, // RC6's pass
		{time.Date(2026, 12, 18, 21, 6, 0, 0, ct), true}, // RC1's pass: 21 days after the post
		{time.Date(2027, 1, 7, 12, 0, 0, 0, ct), true},   // under three weeks after Dec 18
		{time.Date(2027, 1, 10, 12, 0, 0, 0, ct), false}, // over three weeks after Dec 18
	} {
		b := Build(Input{GameKey: "bnet-diablo3", GameName: "Diablo III", Items: []sources.Item{post}, Settings: store.DefaultSettings(),
			Now: c.now, CachedAt: c.now, GameTerms: []string{"Diablo III", "Diablo 3"}})
		p := b.TopPatch()
		if got := p != nil && p.Title == post.Title; got != c.want {
			t.Errorf("%s: latest update shown %v, want %v", c.now.Format("Jan 2 15:04"), got, c.want)
		}
	}
}
