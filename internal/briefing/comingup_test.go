package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// TestComingUpRules (D29): official posts only, a start date the post
// states right after a start word, within the next 14 days, soonest
// first; "Live" from the start day until the stated end, then gone.
func TestComingUpRules(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	pub := now.Add(-48 * time.Hour)
	st := func(title, summary, kind string) Story {
		return Story{Item: sources.Item{ID: title, Title: title, Summary: summary, Kind: kind, Official: kind == "official", Published: pub, Source: "Dev"}}
	}
	b := Briefing{Stories: []Story{
		st("Darkening of Tristram returns December 22", "", "official"),
		st("Season 41: Eternal Conflict", "Season 41 starts Fri Dec 18.", "official"),
		st("Rumour: Season 42 begins December 20", "", "press"),                               // not official
		st("Winter Fest begins January 30", "", "official"),                                   // beyond 14 days
		st("Patch 2.8 notes", "We shipped fixes on December 16. It starts soon.", "official"), // no date after the start word
	}}
	ups := ComingUp(b, now)
	if len(ups) != 2 || ups[0].Name != "Season 41: Eternal Conflict" || ups[1].Name != "Darkening of Tristram" {
		t.Fatalf("got %+v", ups)
	}
	if w := ups[0].When(now); w != "Fri Dec 18 · in 3 days" {
		t.Fatalf("countdown %q", w)
	}
	// A stated end: Live with the end's countdown, gone after it.
	ev := st("Holiday event begins December 14", "", "official")
	ev.Ends = time.Date(2026, 12, 20, 23, 59, 0, 0, time.UTC)
	b = Briefing{Stories: []Story{ev}}
	if ups := ComingUp(b, now); len(ups) != 1 || ups[0].When(now) != "Live · ends in 5 days" {
		t.Fatalf("live event: %+v", ups)
	}
	if ups := ComingUp(b, ev.Ends.Add(time.Minute)); len(ups) != 0 {
		t.Fatalf("ended event still listed: %+v", ups)
	}
}
