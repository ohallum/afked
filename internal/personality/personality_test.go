package personality

import (
	"afked/internal/brand"
	"math/rand"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)

func TestFranchiseMatching(t *testing.T) {
	r := Default()
	for game, want := range map[string]string{
		"World of Warcraft":                 "wow",
		"Call of Duty®":                     "cod",
		"Call of Duty: Warzone":             "cod",
		"Halo: The Master Chief Collection": "halo",
		"Counter-Strike 2":                  "cs",
		"Rust":                              "rust",
		"Trusted Friends":                   "",
		"Grand Theft Auto V":                "gta",
		"Old School RuneScape":              "osrs",
		"Stardew Valley":                    "",
		"Path of Exile 2":                   "arpg",
	} {
		if got := r.FranchiseOf(game); got != want {
			t.Errorf("%s: got %q want %q", game, got, want)
		}
	}
}

func TestPickLeadsWithGameAndAvoidsRepeats(t *testing.T) {
	r := Default()
	rnd := rand.New(rand.NewSource(1))
	c := r.Pick("World of Warcraft", false, nil, now, rnd)
	if len(c.Phrases) < 6 || c.Intro != "" {
		t.Fatalf("copy: %+v", c)
	}
	if !strings.HasPrefix(c.IDs[0], "wow-") {
		t.Fatalf("first phrase must be game-specific: %v", c.IDs)
	}
	seen := map[string]bool{}
	for _, p := range c.Phrases {
		if seen[p] {
			t.Fatalf("duplicate phrase %q", p)
		}
		seen[p] = true
	}
	// Consecutive launches don't repeat the opening lines.
	hist := Remember(nil, c.IDs, 60)
	c2 := r.Pick("World of Warcraft", false, hist, now, rnd)
	for _, id := range c2.IDs {
		for _, h := range hist {
			if id == h {
				t.Fatalf("repeated %s across consecutive launches", id)
			}
		}
	}
}

func TestUnknownGameUsesUniversal(t *testing.T) {
	c := Default().Pick("Some Indie Game", false, nil, now, rand.New(rand.NewSource(2)))
	if len(c.Phrases) == 0 || !strings.HasPrefix(c.IDs[0], "u-") {
		t.Fatalf("universal fallback: %+v", c)
	}
}

func TestFirstLaunchDiscovery(t *testing.T) {
	c := Default().Pick("Fortnite", true, nil, now, rand.New(rand.NewSource(3)))
	if c.Intro != "New game unlocked: Fortnite." || !strings.HasPrefix(c.IDs[0], "d-") || !strings.HasPrefix(c.IDs[1], "fortnite-") {
		t.Fatalf("discovery copy: %+v", c)
	}
}

func TestSeason(t *testing.T) {
	if !inSeason("12-01..01-05", now) || inSeason("06-01..06-30", now) || !inSeason("", now) {
		t.Fatal("season windows")
	}
}

// TestTaglineInRotation: the company tagline is one of the loading lines,
// word for word (brand messaging update, 2026-12-10).
func TestTaglineInRotation(t *testing.T) {
	found := false
	for _, m := range Default().Messages {
		found = found || (m.Scope == "universal" && m.Text == brand.Tagline)
	}
	if !found {
		t.Fatal("tagline missing from the loading rotation")
	}
}
