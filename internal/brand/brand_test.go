package brand

import "testing"

// TestApprovedLines guards the approved wording (brand messaging update).
func TestApprovedLines(t *testing.T) {
	if Slogan != "Every game starts here." || Support != "You were AFK. We weren't." || Tagline != "Built by sweaty no-lifers. For hardcore casuals." {
		t.Fatal("brand lines changed: they need founder approval")
	}
}
