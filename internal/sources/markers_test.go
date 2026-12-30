package sources

import "testing"

// QA v0.95.1-RC1 to RC3: Diablo IV's patch line "You gain 5%[+] Critical
// Strike Chance and 10%[+] Attack Speed" read as a broken placeholder.
func TestTidyMarkers(t *testing.T) {
	for in, want := range map[string]string{
		"Now: You gain 5%[+] Critical Strike Chance and 10%[+] Attack Speed": "Now: You gain 5% Critical Strike Chance and 10% Attack Speed",
		"Damage increased from 1.5[x] to 2.25[x]":                            "Damage increased from 1.5 to 2.25",
		"Lucky Hit: up to 12,500[+] damage":                                  "Lucky Hit: up to 12,500 damage",
		"[PH] Placeholder [+] stays as written":                              "[PH] Placeholder [+] stays as written",
		"Patch 2.5.0 [Season 11]":                                            "Patch 2.5.0 [Season 11]",
	} {
		if got := TidyMarkers(in); got != want {
			t.Errorf("TidyMarkers(%q) = %q, want %q", in, got, want)
		}
	}
}
