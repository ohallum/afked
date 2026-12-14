package catalog

import "testing"

// v0.71 P0.2: one identity per game.
func TestResolveGameKey(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ in, want, mastery string }{
		{"local-cod25", "steam-1938090@bo7", "steam-1938090"},       // Dec 7 guess from Windows' game list
		{"steam-3606480", "steam-1938090@bo7", "steam-1938090"},     // Black Ops 7's own Steam app
		{"steam-2933620", "steam-1938090@bo6", "steam-1938090"},     // Black Ops 6
		{"steam-1938090", "steam-1938090", "steam-1938090"},         // the hub
		{"steam-1938090@bo7", "steam-1938090@bo7", "steam-1938090"}, // already canonical
		{"bnet-wowclassic", "bnet-wow@classic", "bnet-wow@classic"}, // Classic's own exe
		{"bnet-wow@forever", "bnet-wow@forever", "bnet-wow@forever"},
		{"epic-Fortnite", "epic-Fortnite", "epic-Fortnite"},                   // a launcher key stays as saved
		{"local-my-indie-game", "local-my-indie-game", "local-my-indie-game"}, // unknown: local is fine
	} {
		if got := c.Canonical(tc.in); got != tc.want {
			t.Errorf("Canonical(%s) = %s, want %s", tc.in, got, tc.want)
		}
		if got := c.MasteryKey(tc.in); got != tc.mastery {
			t.Errorf("MasteryKey(%s) = %s, want %s", tc.in, got, tc.mastery)
		}
	}
	if c.Canonical(c.Canonical("local-cod25")) != "steam-1938090@bo7" {
		t.Error("Canonical isn't idempotent")
	}
	if n := c.NameFor("steam-1938090@bo7"); n != "Call of Duty: Black Ops 7" {
		t.Errorf("name %q", n)
	}
	if _, hub := c.FamilyOf("steam-1938090@bo7"); hub {
		t.Error("a hub's title is not the hub")
	}
	if f, hub := c.FamilyOf("steam-1938090"); f != "cod" || !hub {
		t.Error("the hub is the hub")
	}
}

func TestNotAGame(t *testing.T) {
	c, _ := Load()
	for _, tc := range []struct {
		key, name string
		want      bool
	}{
		{"ea-battlefield-2042-technical-playtest", "Battlefield 2042 Technical Playtest", true},
		{"steam-999", "Halo Infinite Insider Playtest", true},
		{"epic-0a2d9f6403244d12969e11da6713137b", "0a2d9f6403244d12969e11da6713137b", true},
		{"steam-123", "Some Game Dedicated Server", true},
		{"steam-124", "3DMark Benchmark", true},
		{"steam-1938090", "Call of Duty", false},
		{"epic-Fortnite", "Fortnite", false},
		{"steam-125", "Protest Simulator", false},
	} {
		if got := c.NotAGame(tc.key, tc.name); got != tc.want {
			t.Errorf("NotAGame(%s, %q) = %v", tc.key, tc.name, got)
		}
	}
}

// TestFortniteOfficialChannel (founder, 2026-12-14: Fortnite's catch-up
// was a creator's drama and a leak): Epic's own channel is a source,
// since fortnite.com refuses automated readers.
func TestFortniteOfficialChannel(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	g := c.LookupKey("epic-fortnite")
	if g == nil || len(g.YouTube) == 0 || g.YouTube[0] != "@Fortnite" {
		t.Fatalf("Fortnite has no official channel: %+v", g)
	}
}
