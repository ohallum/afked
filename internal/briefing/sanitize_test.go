package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Tester audit 2026-12-12 (b): one sanitizer for every surface.
func TestSanitizer(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`At 9:05 in "Best SMG": the Kogot-7 is back on top`, "the Kogot-7 is back on top"},
		{"Game Updates 2026-12-11T04:00:00.000Z.", ""},
		{"Blizzard News World of Warcraft . Ice Barrier absorbs more", "Ice Barrier absorbs more"},
		{"ADJUSTMENTS: Reduce Living Legend Shield Value from 350 to 300", "Reduce Living Legend Shield Value from 350 to 300"},
		{"Reported by 2 sources: Blizzard, Wowhead.", ""},
		{"The season ends soon . . get your rewards", "The season ends soon. get your rewards"},
		{"Players seemed to have also introduced some… and then more text", ""},
		{"Highlights from 01:02:06 the finals", "Highlights from the finals"},
	} {
		got, ok := Sanitize(c.in)
		if c.want == "" && ok {
			t.Errorf("%q kept as %q", c.in, got)
		}
		if c.want != "" && got != c.want {
			t.Errorf("%q → %q, want %q", c.in, got, c.want)
		}
	}
}

// (c): a sized balance line names its weapon, hero or ability.
func TestBalanceLinesNameTheirSubject(t *testing.T) {
	for _, l := range []string{"Fire rate 6.5 → 7 (+7.7%)", "Wall penetration Medium → High", "Damage (+10%)"} {
		if !genericSized(l) {
			t.Errorf("%q has no subject but passes", l)
		}
	}
	for _, l := range []string{"Vandal fire rate 9.75 → 10 (+2.6%)", "Ice Barrier (+20%)", "Living Legend Shield Value 350 → 300 (−14%)"} {
		if genericSized(l) {
			t.Errorf("%q names its subject", l)
		}
	}
}

// (d) and rule 1: store promos and Battle.net's own news stay out of
// Catch Up and Meta (kept in What's New).
func TestPromoAndPlatformNewsAreAsides(t *testing.T) {
	for _, title := range []string{"Path of Exile 2 Full Release - Mystery Box", "PoE 2 Launch Twitch Drops", "Unlock Gorr's Holiday Costume FOR FREE!", "Battle.net turned 30, and Blizzard's Timewalking recap", "The Major Sticker Shop is open"} {
		if Importance(Story{Item: sources.Item{Title: title}}) != ImportanceAside {
			t.Errorf("%q should be an aside", title)
		}
	}
}

// (a) at card level: a cumulative hotfix post's card says only its own day.
func TestCardsSayEachChangeOnce(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	mk := func(title string, ago time.Duration, facts ...string) Story {
		s := Story{Item: sources.Item{Title: title, Source: "Blizzard", URL: "https://example.com/" + title, Category: sources.CatPatch, Kind: "official", Published: now.Add(-ago)}}
		for _, f := range facts {
			s.Facts = append(s.Facts, intel.Fact{Kind: "buff", Text: f})
		}
		return s
	}
	d9 := mk("Hotfixes - December 9", 72*time.Hour, "Ice Barrier base points increased by 20%", "Mana Shield base points increased by 20%")
	d10 := mk("Hotfixes - December 10", 48*time.Hour, "Ice Barrier base points increased by 20%", "Lacerate weapon damage per stack increased to 20% (was 10%)")
	d11 := mk("Hotfixes - December 11", 24*time.Hour, "Ice Barrier base points increased by 20%", "Mana Shield base points increased by 20%", "Lacerate weapon damage per stack increased to 20% (was 10%)", "Power Word: Shield base points increased by 30%")
	b := Briefing{GameName: "WoW Forever", Stories: []Story{d11, d10, d9}}
	var all []string
	for _, s := range b.Stories {
		for _, p := range CardPoints(b, s, now) {
			all = append(all, s.Title+": "+p.Text)
		}
	}
	got := strings.Join(all, "\n")
	for _, key := range []string{"Ice Barrier", "Mana Shield", "Lacerate"} {
		if n := strings.Count(got, key); n != 1 {
			t.Errorf("%s said %d times:\n%s", key, n, got)
		}
	}
	if !strings.Contains(got, "December 11: Power Word: Shield (+30%)") {
		t.Errorf("Dec 11 lost its own change:\n%s", got)
	}
}
