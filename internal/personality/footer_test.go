package personality

import "testing"

// TestFootballIsNotRacing: B70 (v0.90 test, 2026-12-14). EA SPORTS FC
// ended with "Engines on. Go race." because sports shared racing's copy.
func TestFootballIsNotRacing(t *testing.T) {
	set, _ := Footers().Resolve("steam-4080220", []string{"sports", "football", "competitive"})
	if set == nil || set.ID != "sports" {
		t.Fatalf("FC resolves to %+v", set)
	}
	set, _ = Footers().Resolve("x", []string{"racing"})
	if set == nil || set.ID != "racing" {
		t.Fatalf("racing resolves to %+v", set)
	}
}
