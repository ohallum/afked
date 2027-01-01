package briefing

import "testing"

// QA v0.95.2-RC4..RC6: Warframe's pick "Rauta Prime Vitrica Prime" read as
// one merged name (Brozime's chapter "Rauta Prime Vitrica Prime & Companion
// Builds" names two weapons).
func TestTwoItemsInAPickNameAreJoined(t *testing.T) {
	for in, want := range map[string]string{
		"Rauta Prime Vitrica Prime": "Rauta Prime & Vitrica Prime",
		"Kullervo Prime":            "Kullervo Prime",
		"Soma Prime Riven build":    "Soma Prime Riven build",
	} {
		if got := cleanPickName(in); got != want {
			t.Errorf("cleanPickName(%q) = %q, want %q", in, got, want)
		}
	}
	if got := splitVariants([]string{"Rauta Prime Vitrica Prime", "Kullervo"}); len(got) != 3 || got[0] != "Rauta Prime" || got[1] != "Vitrica Prime" {
		t.Errorf("splitVariants = %q", got)
	}
}
