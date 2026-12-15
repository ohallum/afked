package intel

import (
	"testing"

	"afked/internal/sources"
)

// TestDirectionFromSemantics: content audit 2026-12-14 R3. A lower
// recharge time is a buff; a shorter duration of your own effect is a
// nerf; per-star values compare top rank to top rank (TFT's Final Strike
// "200/300 → 235/350" is a buff, not "300 → 235 (−22%)").
func TestDirectionFromSemantics(t *testing.T) {
	kind := func(h string) string {
		fs := extractFactsN([]sources.Item{{ID: "x", Highlights: []string{h}}}, 5)
		if len(fs) == 0 {
			return ""
		}
		return fs[0].Kind
	}
	for h, want := range map[string]string{
		"Decreased time for Feral Frenzy gauge to fully recharge to 13 (was 15s)": "buff",
		"Synthwave Shield Duration: 6s → 4s":                                      "nerf",
		"Final Strike Damage (AD or AP): 200/300 → 235/350":                       "buff",
		"Zealous duration 60s → 30s":                                              "nerf",
		"Cooldown: 8s → 6s":                                                       "buff",
	} {
		if got := kind(h); got != want {
			t.Errorf("%q: %s, want %s", h, got, want)
		}
	}
	c := Quantify(Fact{Kind: "buff", Text: "Final Strike Damage (AD or AP): 200/300 → 235/350"})
	if c.From != 300 || c.To != 350 || c.Pct < 16 || c.Pct > 17 {
		t.Fatalf("per-star values: %+v", c)
	}
}

// TestSafetyFixesAreFixes: PQ-14 (2026-12-14). Civ VI's security hotfix and
// Sims 4's Mac crash fix each read "1 buff".
func TestSafetyFixesAreFixes(t *testing.T) {
	for _, h := range []string{"Improved security of the multiplayer handshake", "Improved stability: resolved a crash on Mac when loading saves"} {
		fs := extractFactsN([]sources.Item{{ID: "x", Highlights: []string{h}}}, 5)
		if len(fs) == 0 || fs[0].Kind != "fix" {
			t.Errorf("%q: %+v", h, fs)
		}
	}
}
