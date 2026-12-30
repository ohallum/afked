package brand

import "testing"

// TestApprovedLines guards the approved wording (R3 messaging, 2026-12-30).
func TestApprovedLines(t *testing.T) {
	if Slogan != "Game time is for gaming. Not catching up." || Support != "Life nerfed your game time. We buffed it." || AFKLine != "You were AFK. We weren't." || Tagline != "Built by sweaty no-lifers. For hardcore casuals." {
		t.Fatal("brand lines changed: they need founder approval")
	}
}
