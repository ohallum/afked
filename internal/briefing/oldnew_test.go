package briefing

import (
	"afked/internal/sources"
	"strings"
	"testing"
	"time"
)

// TestOldNewLines (QA v0.93.8 B121, B124): the notes' own change lines,
// shortened with the subject, ability, stat and both values.
func TestOldNewLines(t *testing.T) {
	got := strings.Join(OldNewLines([]string{
		"Akshan, E - Heroic Swing: Damage : 8 / 16 / 24 / 32 / 40 (+25% AD) x (1 + .3 per 100% bonus AS) ⇒ 12 / 21 / 30 / 39 / 48 (+25% AD)",
		"Akshan, E - Heroic Swing: On-Hit and On-Attack Effects : 25% Damage ⇒ 30% Damage",
		"Akshan, E - Heroic Swing: Bug Fix : Hurricane no longer ignores this damage reduction",
		"ALL PLATFORMS, Warden: Fire rate increased from 6.5 to 7 rounds per second",
		"ALL PLATFORMS: We’ve removed some lines from Agents who say the word “hush”",
		"Necromancer: Before: Your Critical Strike Chance is increased by 5%[+], but the amount of Skirmishers you can Summon is reduced by 50%",
		"Necromancer: Now: You gain 5%[+] Critical Strike Chance and 10%[+] Attack Speed, but the amount of Skirmishers is reduced by 50%",
		"C.A.R. SMG: Damage decreased to 13 (was 14)",
		"Darius, Passive - Hemorrhage: Bleed Damage per Stack : 13 - 30 (+30% bonus AD) ⇒ 13 - 30 (+25% bonus AD)",
	}), "\n")
	for _, want := range []string{
		"Akshan, E - Heroic Swing: Damage 8 → 12",
		"Akshan, E - Heroic Swing: On-Hit and On-Attack Effects 25% → 30%",
		"Warden: Fire rate 6.5 → 7 rounds per second",
		"Necromancer: now You gain 5%[+] Critical Strike Chance",
		"C.A.R. SMG: Damage 14 → 13",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	for _, bad := range []string{"ALL PLATFORMS", "Bug Fix", "Before:", "13 - 30 → 13 - 30"} {
		if strings.Contains(got, bad) {
			t.Errorf("%q shown:\n%s", bad, got)
		}
	}
}

// TestOldNewLinesVerbFirst (QA v0.93.8: Marvel Rivals, CoD): "Subject:
// Reduce X from a to b" and "x" multipliers.
func TestOldNewLinesVerbFirst(t *testing.T) {
	got := strings.Join(OldNewLines([]string{
		"VANGUARD, Captain America: Reduce Living Legend Shield Value from 350 to 300",
		"Multiplayer, New - Specialist: Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x",
		"6-Piece Damage Amp: 35% → 38%",
	}), "\n")
	for _, want := range []string{"Captain America: Living Legend Shield Value 350 → 300", "Birdseye Perk 3x → 1.4x", "6-Piece Damage Amp 35% → 38%"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "VANGUARD") {
		t.Errorf("category shown as subject:\n%s", got)
	}
}

// TestPatchDateFromBuilds (QA v0.93.8: Diablo IV's living notes page,
// posted Nov 24, added 3.3.1 on Dec 15): the card's date is the newest
// build's.
func TestPatchDateFromBuilds(t *testing.T) {
	p := &Story{Item: sources.Item{Title: "Diablo IV Patch Notes", Published: time.Date(2026, 11, 24, 19, 0, 0, 0, time.UTC),
		Dated: []string{"3.3.1 Build #74542 (All Platforms)—December 15, 2026 .", "3.3.0 Build #74415 (All Platforms)—December 1, 2026 ."}}}
	if d := PatchDate(p); d.Month() != time.December || d.Day() != 15 {
		t.Errorf("date %v", d)
	}
}

// TestTopPatchPrefersTheChanges (QA v0.93.8: Marvel Rivals): of two posts
// for the same update, the one naming the changes leads.
func TestTopPatchPrefersTheChanges(t *testing.T) {
	at := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	fixes := Story{Item: sources.Item{ID: "f", Title: "Marvel Rivals Version 20261211 Patch Notes", Source: "Steam News", Official: true, Published: at, Highlights: []string{"Fixes: Fixed an issue where Jeff could clip"}}}
	bal := Story{Item: sources.Item{ID: "b", Title: "Marvel Rivals Version 20261211 Balance Post", Source: "Steam News", Official: true, Published: at.Add(-time.Minute), Highlights: []string{
		"VANGUARD, Captain America: Increase Sentinel Strike shield throw damage from 45 to 50",
		"VANGUARD, Peni Parker: Reduce Bionic Spider-Nest Health from 350 to 300",
		"DUELIST, Black Cat: Reduce Mento-Fish Fortune cost from 300 to 200",
		"STRATEGIST, Groot: Increase continuous damage on hit from 40/s to 50/s"}}}
	b := Briefing{LatestPatch: &fixes, Stories: []Story{fixes, bal}}
	if p := b.TopPatch(); p == nil || p.ID != "b" {
		t.Fatalf("top: %+v", p)
	}
	if ls := PatchFirstLines(b.TopPatch(), 3); len(ls) < 3 || !strings.HasPrefix(ls[0], "Captain America: Sentinel Strike") {
		t.Errorf("lines %q", ls)
	}
}

// TestTopPatchLiveServiceUpdate (QA v0.93.8: GTA Online's weekly update
// wasn't treated as an update): with no patch notes, the developer's
// newest post about the game's live content leads.
func TestTopPatchLiveServiceUpdate(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	wk := Story{Item: sources.Item{ID: "w", Title: "Enjoy the Holidays in GTA Online with a Free Maibatsu MonstroCiti", Source: "Steam News", Official: true, Published: now.AddDate(0, 0, -12)}}
	old := Story{Item: sources.Item{ID: "o", Title: "Experience Halloween Thrills in GTA Online", Source: "Steam News", Official: true, Published: now.AddDate(0, 0, -70)}}
	if p := (Briefing{Generated: now, Stories: []Story{old, wk}}).TopPatch(); p == nil || p.ID != "w" || IsPatchPost(p) {
		t.Fatalf("top: %+v", p)
	}
	if p := (Briefing{Generated: now, Stories: []Story{old}}).TopPatch(); p != nil {
		t.Errorf("a post from 10 weeks ago isn't the latest update: %s", p.Title)
	}
}

// TestOldNewLinesToFrom (v0.94: Rainbow Six Siege): "increased to 80
// (from 50)" reads as 50 → 80; a "…Balancing Patch:" heading isn't the
// subject.
func TestOldNewLinesToFrom(t *testing.T) {
	got := strings.Join(OldNewLines([]string{
		"Y11S3.2 Balancing Patch: Horus Lance impact damage against an operator is increased to 80 (from 50)",
		"Captião: Delay between fire expansions reduced to 0.9 seconds (from 1 second)",
		"REFINEMENT CHANGES: Total ammo increased to 36 (was 31)",
	}), "\n")
	for _, want := range []string{"Horus Lance impact damage against an operator 50 → 80", "Captião: Delay between fire expansions 1 → 0.9"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "Balancing Patch") || strings.Contains(got, "Total ammo") {
		t.Errorf("heading as subject:\n%s", got)
	}
}

// TestOldNewLinesWithUnits (v0.94: Call of Duty Warzone): "from 30 meters
// to 22 meters" is a sized change.
func TestOldNewLinesWithUnits(t *testing.T) {
	got := strings.Join(OldNewLines([]string{"PERKS, Hunter: Decreased the enemy detection radius from 30 meters to 22 meters"}), "\n")
	if !strings.Contains(got, "Hunter: Enemy detection radius 30 → 22") {
		t.Errorf("got %q", got)
	}
}
