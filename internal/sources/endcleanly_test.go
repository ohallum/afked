package sources

import "testing"

// QA v0.95.2-RC4: GTA V's excerpt stopped mid-sentence ("…while the event
// runs from December 30 to"). Prose ends at its last full sentence or says
// it was cut; patch change lines are never touched.
func TestEndCleanly(t *testing.T) {
	for in, want := range map[string]string{
		"This update brings plenty of seasonal-themed content throughout Los Santos and Blaine County while the event runs from December 30 to": "This update brings plenty of seasonal-themed content throughout Los Santos and Blaine County while the event runs from December 30 to…",
		"Snow is back in Los Santos for the holidays. This update brings plenty of seasonal-themed content while the event runs from":           "Snow is back in Los Santos for the holidays.",
		"Horadric Items, Horadric Affixes: Now: +7-10% Vulnerable Damage":                                                                       "Horadric Items, Horadric Affixes: Now: +7-10% Vulnerable Damage",
		"The cabin is now back in the lobby for every player.":                                                                                  "The cabin is now back in the lobby for every player.",
	} {
		if got := EndCleanly(in); got != want {
			t.Errorf("EndCleanly(%q) = %q, want %q", in, got, want)
		}
	}
}
