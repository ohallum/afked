package sources

import (
	"testing"

	"afked/internal/catalog"
)

// UI & Animation Handoff §22: a GTA video must not appear in a Call of Duty
// briefing just because a CoD creator uploaded it.
func TestCreatorVideoRelevance(t *testing.T) {
	terms := []string{"Call of Duty", "Warzone", "Black Ops", "COD"}
	other := []string{"Grand Theft Auto V", "GTA V", "Fortnite"}
	cases := []struct {
		it   Item
		want bool
	}{
		{Item{Title: "The NEW #1 SMG in Warzone"}, true},
		{Item{Title: "This SMG is BROKEN", Summary: "Best Black Ops 6 loadout for ranked"}, true},
		{Item{Title: "GTA V is still the best game", Summary: "I usually play Call of Duty but…"}, false},
		{Item{Title: "My morning routine vlog"}, false},
		{Item{Title: "Fortnite x Call of Duty crossover?"}, false}, // names another game: excluded (founder: if in doubt, leave it out)
	}
	for _, c := range cases {
		if got := RelevantTo(c.it, terms, other); got != c.want {
			t.Errorf("%q: got %v want %v", c.it.Title, got, c.want)
		}
	}
}

// Founder, 2026-12-07: GTA videos still showed in Call of Duty. Real-style
// titles, with the live catalog's other-game list.
func TestCallOfDutyNeverShowsGTA(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	g := cat.LookupKey("steam-1938090")
	terms, other := GameTerms(cat, g)
	bad := []string{
		"GTA 6 Trailer 3 Breakdown",
		"GTA 6 is going to DESTROY Call of Duty",
		"I Played GTA Online For 24 Hours",
		"Fortnite Chapter 7 is HERE",
		"Minecraft but every block is TNT",
		"Red Dead Redemption 3 leak?",
	}
	good := []string{
		"The NEW #1 SMG in Warzone",
		"Black Ops 7 Season 1 Patch Notes",
		"This Call of Duty update changes everything",
		"WOW this Warzone loadout is insane",
		"Best Rust map strategy in Black Ops",
	}
	for _, title := range bad {
		it := Item{Title: title, Kind: "video", Role: "creator", Summary: "Call of Duty content creator"}
		if !AboutAnotherGame(it, terms, other) {
			t.Errorf("must be excluded from Call of Duty: %q", title)
		}
	}
	for _, title := range good {
		it := Item{Title: title, Kind: "video", Role: "creator"}
		if AboutAnotherGame(it, terms, other) {
			t.Errorf("must stay in Call of Duty: %q", title)
		}
	}
}
