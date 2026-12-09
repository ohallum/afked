package intel

import (
	"strings"
	"testing"
)

// TestSectionLabelIsNotTheSubject: founder 2026-12-09, the Call of Duty
// summary read "Multiplayer 3x→1.4x" for "MULTIPLAYER: Decreased Minimap zoom
// out for Birdseye Perk from 3x to 1.4x".
func TestSectionLabelIsNotTheSubject(t *testing.T) {
	c := Quantify(Fact{Kind: "nerf", Text: "MULTIPLAYER: Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x"})
	if c.Subject != "Minimap zoom out for Birdseye Perk" || c.From != 3 || c.To != 1.4 {
		t.Fatalf("subject %q, %v→%v", c.Subject, c.From, c.To)
	}
	if c := Quantify(Fact{Kind: "buff", Text: "Sniper damage increased from 80 to 90"}); c.Subject != "Sniper damage" {
		t.Fatalf("plain lines unchanged: %q", c.Subject)
	}
	if c := Quantify(Fact{Kind: "buff", Text: "Ahri: Q damage 40 → 50"}); !strings.HasPrefix(c.Subject, "Ahri") {
		t.Fatalf("a name before a colon is kept: %q", c.Subject)
	}
}
