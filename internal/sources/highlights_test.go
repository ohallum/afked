package sources

import "testing"

// AFKed.ai game pages 2026-12-08: dates and headings glued onto changes.
func TestTidyGluedHeadings(t *testing.T) {
	cases := map[string]string{
		"December 7, 2026 Characters Fixed an issue where typing lol caused your character to punch the air": "Characters: Fixed an issue where typing lol caused your character to punch the air",
		"Dungeons and Raids The Venomous Abyss Fixed an issue where spawns could not be picked up":            "Dungeons and Raids The Venomous Abyss: Fixed an issue where spawns could not be picked up",
		"Fixed an issue where the Operator could become stuck":                                                "Fixed an issue where the Operator could become stuck",
		"MULTIPLAYER: Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x":                           "MULTIPLAYER: Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x",
		"Hunters with the Animal Companion talent now have a bonus pet slot":                                  "Hunters with the Animal Companion talent now have a bonus pet slot",
		"12/07/2026 Weapons Increased AK-47 damage from 30 to 32":                                             "Weapons: Increased AK-47 damage from 30 to 32",
	}
	for in, want := range cases {
		if got := tidyLine(in); got != want {
			t.Errorf("tidyLine(%q)\n got %q\nwant %q", in, got, want)
		}
	}
}
