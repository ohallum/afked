package briefing

import (
	"strings"
	"testing"

	"afked/internal/intel"
	"afked/internal/sources"
)

// TestCatchUpSumsUp (founder, 2026-12-12): "instead of summarizing it by
// saying 'Mage and Priest absorbs, Warlock Drain Life buffed' it was just
// saying the first listed note … Rather than effectively summarizing, it
// was just shortening it."
func TestCatchUpSumsUp(t *testing.T) {
	f := func(kind, text string) intel.Fact { return intel.Fact{Kind: kind, Text: text} }
	cases := []struct {
		name  string
		facts []intel.Fact
		want  string
	}{
		{"absorbs", []intel.Fact{
			f("buff", "Mage Ice Barrier base points of Ranks 1 and 2 increased by 20% and Rank 3 by 10%"),
			f("buff", "Mana Shield base points of Ranks 1-4 increased by 20% and Rank 5 by 8%"),
			f("buff", "Fire Ward and Frost Ward base points of Ranks 1-3 increased by 30% and Rank 4 by 15%"),
			f("buff", "Priest Power Word: Shield base points of Ranks 1-6 increased by 30%, Rank 7 increased 20%, Rank 8 by 15%, and Rank 9 by 7%"),
			f("buff", "Warlock Drain Life base points of Ranks 1-4 increased by 20% and Rank 5 by 9%"),
		}, "▲ Mage and Priest absorbs, Warlock Drain Life"},
		{"raid enemies are easier, not a class nerf; NPCs aren't classes", []intel.Fact{
			f("nerf", "Barrow Deeps All enemies’ melee damage reduced by 25%"),
			f("nerf", "Deepfrost Webspinner’s Poison Spray damage reduced by 12%"),
			f("nerf", "Deepscar Hunter's Rend Flesh damage reduced by 10%"),
			f("nerf", "Chillhowl Health reduced by 20%"),
		}, "Easier: Barrow Deeps"},
		{"boss cooldowns: longer is easier", []intel.Fact{
			f("nerf", "Dungeons and Raids Hyjal Summit Anara Chillwind Singularity damage reduced by 35%"),
			f("nerf", "Lunar Mark cooldown increased by 7 seconds"),
		}, "Easier: Hyjal Summit"},
		{"a class's changes and consumables", []intel.Fact{
			f("buff", "Druid: Lacerate weapon damage per stack increased to 20% (was 10%)"),
			f("buff", "Health granted by bandages, food, and healing potions (including rejuvenation and discolored potions) increased by 25%"),
			f("buff", "Mana gained from drinks increased by 25%"),
			f("nerf", "Shaman: Stormstrike damage reduced to 100% weapon damage (was 150%), and cooldown increased to 8 seconds (was 6 seconds)"),
		}, "▲ Druid Lacerate, consumable health and mana · ▼ Shaman Stormstrike"},
		{"pets", []intel.Fact{
			f("buff", "All Pet Base Health increased by 25%"),
			f("buff", "Mend Pet healing increased by 25%"),
			f("nerf", "Pet auto attack damage reduced by 20%"),
		}, "▲ pet health and healing · ▼ pet damage"},
	}
	for _, c := range cases {
		if got := Distill(c.facts); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
	// The article's own order decides what a line belongs to, even when the
	// headline is about the raid (the live capture said "Warlock Drain Life
	// and Lunar Fire").
	anara := Story{Item: sources.Item{Title: "More Changes to Anara Chillwind in Hyjal Summit - WoW: Forever Hotfixes for December 11th", GameKey: "bnet-wow@forever"}, Facts: []intel.Fact{
		f("buff", "Mage Ice Barrier base points of Ranks 1 and 2 increased by 20% and Rank 3 by 10%"),
		f("buff", "Priest Power Word: Shield base points of Ranks 1-6 increased by 30%"),
		f("buff", "Warlock Drain Life base points of Ranks 1-4 increased by 20% and Rank 5 by 9%"),
		f("nerf", "Dungeons and Raids Hyjal Summit Anara Chillwind Singularity damage reduced by 35%"),
		f("nerf", "Starfall damage reduced by 35%"),
		f("nerf", "Lunar Mark cooldown increased by 7 seconds"),
		f("buff", "Lunar Fire cooldown decreased by 2 seconds"),
	}}
	if got := DistillStory(anara); got != "▲ Mage and Priest absorbs, Warlock Drain Life · Easier: Hyjal Summit" {
		t.Errorf("Anara: %q", got)
	}
	// Call of Duty has no classes: "Hunter" is a perk, and the notes say so
	// on the next line (founder, 2026-12-12: "Call of duty doesn't have hunters").
	wz := Story{Item: sources.Item{Title: "Call of Duty: Warzone Season 1 Reloaded Patch Notes", GameKey: "steam-1938090",
		Highlights: []string{"Hunter: Decreased the enemy detection radius from 30 meters to 22 meters", "This adjustment affects the maximum distance at which nearby enemies can be detected by the Perk"}},
		Facts: []intel.Fact{f("buff", "Extreme Resurgence: Increased the number of squads on Zodiac and Rebirth Island from 11 to 25 in Quads"), f("nerf", "Hunter: Decreased the enemy detection radius from 30 meters to 22 meters")}}
	if got := DistillStory(wz); got != "▲ Extreme Resurgence: number of squads on Zodiac and… 11 → 25 (+127%) · ▼ Hunter perk: enemy detection radius 30m → 22m (−27%)" {
		t.Errorf("Warzone: %q", got)
	}
	if got := StorySummary(wz); !strings.Contains(got, "Hunter perk") {
		t.Errorf("Warzone sized: %q", got)
	}
	// Other games: no classes or raids, the names themselves.
	s := Story{Facts: []intel.Fact{f("buff", "Groot: Thorned Spores damage increased from 10 to 12"), f("nerf", "Peni Parker: Cyber-Bond health reduced from 350 to 300")}}
	if got := DistillStory(s); got != "▲ Groot: Thorned Spores damage 10 → 12 (+20%) · ▼ Peni Parker: Cyber-Bond health 350 → 300 (−14%)" {
		t.Errorf("heroes: %q", got)
	}
}

// TestClassNeverCarriesWrong (BACKLOG P0-1, founder cache 2026-12-14):
// "Arcane Shot" after Druid lines is a Hunter change, whether the lines
// come from another article or the Hunter heading was lost; a boss's
// Cleave or Blizzard is never a Warrior or Mage change.
func TestClassNeverCarriesWrong(t *testing.T) {
	druid := intel.Fact{Kind: "buff", Text: "Classes Druid Natural Reaction Dodge bonus increased to 2/4/6/8/10% (was 1/2/3/4/5%)"}
	lacerate := intel.Fact{Kind: "buff", Text: "Lacerate weapon damage per stack increased to 20% (was 10%)"}
	arcane := intel.Fact{Kind: "nerf", Text: "Damage on all ranks of Arcane Shot reduced by approximately 30%"}
	// One article, heading lost.
	got := Distill([]intel.Fact{druid, lacerate, arcane})
	if strings.Contains(got, "Druid Arcane") || !strings.Contains(got, "Hunter Arcane Shot") || !strings.Contains(got, "Druid") {
		t.Fatalf("one article: %q", got)
	}
	// Two articles: the second starts with no class of its own.
	d2, a2 := druid, intel.Fact{Kind: "nerf", Text: "Summon Hawk damage reduced by approximately 25%", Src: "b"}
	d2.Src = "a"
	if got := Distill([]intel.Fact{d2, a2}); strings.Contains(got, "Druid Summon") {
		t.Fatalf("two articles: %q", got)
	}
	// A raid's bosses keep their own section.
	raid := Distill([]intel.Fact{
		{Kind: "nerf", Text: "Barrow Deeps All enemies’ melee damage reduced by 25%"},
		{Kind: "nerf", Text: "Deepscar Brute’s War Stomp damage reduced by 30%, Cleave damage reduced by 40%"},
		{Kind: "nerf", Text: "Blizzard damage reduced by 10%"},
	})
	if strings.Contains(raid, "Warrior") || strings.Contains(raid, "Mage") || !strings.Contains(raid, "Barrow Deeps") {
		t.Fatalf("raid lines: %q", raid)
	}
	if AbilityClass("Arcane Shot") != "Hunter" || AbilityClass("Arcane Missiles") != "Mage" || AbilityClass("a new mount") != "" {
		t.Fatal("ability lookup")
	}
}

// QA v0.94.5: Marvel Rivals' buffs and nerfs said "▲ VANGUARD, Captain
// America 45 → 50 (+11%), VANGUARD, …": the notes' role label instead of
// the ability, and every change on one run-on line. Each change names its
// hero and what changed, old → new, one line each.
func TestBalanceLinesNameHeroAndAbility(t *testing.T) {
	f := func(kind, text string) intel.Fact { return intel.Fact{Kind: kind, Text: text} }
	mr := Story{Item: sources.Item{Title: "Marvel Rivals Version 20261211 Balance Post", GameKey: "steam-2767030"},
		Facts: []intel.Fact{
			f("buff", "VANGUARD, Captain America: Increase Sentinel Strike shield throw damage from 45 to 50"),
			f("nerf", "VANGUARD, Peni Parker: Reduce Bionic Spider-Nest Health from 350 to 300"),
			f("buff", "DUELIST, Black Cat: Reduce Mento-Fish Fortune cost from 300 to 200"),
		}}
	got := DistillStory(mr)
	for _, want := range []string{"▲ Captain America: Sentinel Strike shield throw damage 45 → 50 (+11%)", "▼ Peni Parker: Bionic Spider-Nest Health 350 → 300 (−14%)", "▲ Black Cat: Mento-Fish Fortune cost 300 → 200"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "VANGUARD") || strings.Contains(got, "DUELIST") {
		t.Errorf("role label in %q", got)
	}
	for _, part := range strings.Split(got, " · ") {
		if !strings.HasPrefix(part, "▲ ") && !strings.HasPrefix(part, "▼ ") {
			t.Errorf("a change without its own arrow: %q in %q", part, got)
		}
	}
}
