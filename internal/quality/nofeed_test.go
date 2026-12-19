package quality

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.8-RC1: "No patch feed" over a developer item Coming up shows as
// started is a finding; Diablo III's Season 41 on Dec 18 has its card.
func TestNoPatchFeedUnderAStartedItem(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	ct := time.FixedZone("CT", -6*3600)
	now := time.Date(2026, 12, 18, 21, 6, 0, 0, ct)
	mk := func(title string) sources.Item {
		return sources.Item{ID: "d3-" + title, Title: title, Summary: "Diablo III Season 41 begins on December 18. Eradicate Hell's emissaries using powerful boons granted by the season theme, and more.",
			URL: "https://news.blizzard.com/en-us/article/24315748/" + strings.ReplaceAll(title, " ", "-"), Source: "Blizzard (Diablo III)", Category: "event",
			Published: time.Date(2026, 11, 28, 1, 0, 0, 0, time.UTC), Official: true, Kind: "official", Role: "official"}
	}
	find := func(it sources.Item) []string {
		b := briefing.Build(briefing.Input{GameKey: "bnet-diablo3", GameName: "Diablo III", Items: []sources.Item{it}, Settings: store.DefaultSettings(), Now: now, CachedAt: now, GameTerms: []string{"Diablo III"}})
		var out []string
		for _, f := range Check(cat, "bnet-diablo3", b, now).Findings {
			if f.Rule == RUpdateFirst {
				out = append(out, f.Detail)
			}
		}
		return out
	}
	if f := find(mk("Season 41: Eternal Conflict")); len(f) > 0 {
		t.Errorf("Diablo III on Dec 18: %v", f)
	}
	// A post the card can't use (a livestream) that Coming up shows as
	// started: the card's "No patch feed" contradicts it.
	if f := find(mk("Season 41 livestream: Eternal Conflict")); len(f) == 0 {
		t.Error("no finding for \"No patch feed\" under a started developer item")
	}
}

// R21 (QA v0.94.8-RC2): Frostpunk 2's started expansion and its latest
// patch stay when three new videos arrive.
func TestStableUnderNewVideos(t *testing.T) {
	now := time.Date(2026, 12, 19, 5, 30, 0, 0, time.FixedZone("CT", -6*3600))
	off := func(id, title string, cat sources.Category, at time.Time, sum string) sources.Item {
		return sources.Item{ID: id, Title: title, Summary: sum, URL: "https://store.steampowered.com/news/" + id, Source: "11 bit studios on Steam", Category: cat, Kind: "official", Role: "official", Official: true, Published: at}
	}
	items := []sources.Item{
		off("f", "The Surge: Third Expansion Arrives December 14th", "event", time.Date(2026, 11, 2, 17, 59, 0, 0, time.UTC), "The Surge, the third expansion for Frostpunk 2, arrives on December 14th."),
		off("g", "Hotfix 1.7.0 ver. 698730", sources.CatPatch, time.Date(2026, 12, 15, 14, 12, 0, 0, time.UTC), "We are preparing a bigger hotfix."),
	}
	build := func(its []sources.Item) briefing.Briefing {
		return briefing.Build(briefing.Input{GameKey: "steam-1601580", GameName: "Frostpunk 2", Items: its, Settings: store.DefaultSettings(), Now: now, CachedAt: now, GameTerms: []string{"Frostpunk 2"}})
	}
	if f := Stable("steam-1601580", build(items), build(append(items, NewVideos("Frostpunk 2", now)...)), now); len(f) > 0 {
		t.Errorf("unstable: %v", f)
	}
	// A briefing that loses its card is reported.
	if f := Stable("x", build(items), briefing.Briefing{Generated: now}, now); len(f) == 0 {
		t.Error("a lost card and Coming up row weren't reported")
	}
}
