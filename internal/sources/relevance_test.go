package sources

import "testing"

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
		{Item{Title: "Fortnite x Call of Duty crossover?"}, true},
	}
	for _, c := range cases {
		if got := RelevantTo(c.it, terms, other); got != c.want {
			t.Errorf("%q: got %v want %v", c.it.Title, got, c.want)
		}
	}
}
