package sources

import (
	"strings"
	"testing"
)

// AFKed.ai game pages 2026-12-08: dates and headings glued onto changes.
func TestTidyGluedHeadings(t *testing.T) {
	cases := map[string]string{
		"December 7, 2026 Characters Fixed an issue where typing lol caused your character to punch the air": "Characters: Fixed an issue where typing lol caused your character to punch the air",
		"Dungeons and Raids The Venomous Abyss Fixed an issue where spawns could not be picked up":           "Dungeons and Raids The Venomous Abyss: Fixed an issue where spawns could not be picked up",
		"Fixed an issue where the Operator could become stuck":                                               "Fixed an issue where the Operator could become stuck",
		"MULTIPLAYER: Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x":                          "MULTIPLAYER: Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x",
		"Hunters with the Animal Companion talent now have a bonus pet slot":                                 "Hunters with the Animal Companion talent now have a bonus pet slot",
		"12/07/2026 Weapons Increased AK-47 damage from 30 to 32":                                            "Weapons: Increased AK-47 damage from 30 to 32",
	}
	for in, want := range cases {
		if got := tidyLine(in); got != want {
			t.Errorf("tidyLine(%q)\n got %q\nwant %q", in, got, want)
		}
	}
}

// Tester audit 2026-12-12: a hero's sub-heading ("ADJUSTMENTS") keeps the
// hero as the line's subject; the label never becomes one.
func TestSubHeadingKeepsHero(t *testing.T) {
	raw := "[h3]Captain America[/h3][b]ADJUSTMENTS[/b][list][*]Increase Sentinel Strike shield throw damage from 45 to 50[/list][h3]Thor[/h3][b]Adjustments[/b][list][*]Reduce Living Legend Shield Value from 350 to 300[/list]"
	got := strings.Join(ExtractHighlights(raw, 10), "\n")
	if !strings.Contains(got, "Captain America: Increase Sentinel Strike") || !strings.Contains(got, "Thor: Reduce Living Legend") || strings.Contains(got, "ADJUSTMENTS:") {
		t.Fatalf("%s", got)
	}
}

// Tester audit 2026-12-12 (VALORANT): a weapon named in a bold line of its
// own heads the changes under it.
func TestBoldWeaponHeading(t *testing.T) {
	raw := "<p><strong>Vandal</strong></p><ul><li>Fire rate increased 9.75 → 10</li></ul><p><strong>Bulldog</strong></p><ul><li>Wall penetration increased from Medium to High</li></ul>"
	got := strings.Join(ExtractHighlights(raw, 10), "\n")
	if !strings.Contains(got, "Vandal: Fire rate") || !strings.Contains(got, "Bulldog: Wall penetration") {
		t.Fatalf("%s", got)
	}
}

// TestInlineBoldIsText (tester P0, 2026-12-13, Elden Ring): bold inside a
// sentence is kept ("has been released for ." lost "ELDEN RING"); a weapon
// in bold on its own line heads the "→" lines under it ("Buffed: →").
func TestInlineBoldIsText(t *testing.T) {
	raw := "[p]Patch 1.17 has been released for [b]ELDEN RING[/b]. This patch aims to bring support the [b]Tarnished Pack DLC[/b], scheduled for release on [b]Friday, August 28, 2026[/b], and to implement gameplay balance adjustments.[/p]" +
		"[p][b]Throwing Daggers[/b][/p][list][*]→ Reduced the stamina consumption of weapon-throwing attacks[*]→ Increased the power of weapon-throwing attacks[/list]"
	got := strings.Join(ExtractHighlights(raw, 10), "\n")
	for _, want := range []string{"released for ELDEN RING", "support the Tarnished Pack DLC", "Throwing Daggers: Reduced the stamina consumption", "Throwing Daggers: Increased the power"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "→") || strings.Contains(got, "for .") {
		t.Fatalf("a lost name or a bare arrow:\n%s", got)
	}
}
