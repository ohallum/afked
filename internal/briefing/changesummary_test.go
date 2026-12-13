package briefing

import (
	"strings"
	"testing"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Founder (2026-12-11): "Mage Ice Barrier shield increased…" as the
// headline of Wowhead's "Mage and Priest Shields Buffed in Latest
// Hotfixes" dropped the priest and warlock changes; "we need solutions
// that will solve for future situations like this". Any article with
// balance changes to several things names them all (its own words), in
// any game; a single change keeps its sized line.
func TestMultiChangeHeadlineNamesEverything(t *testing.T) {
	facts := func(kind string, lines ...string) []intel.Fact {
		var out []intel.Fact
		for _, l := range lines {
			out = append(out, intel.Fact{Kind: kind, Text: l})
		}
		return out
	}
	// WoW Forever: the real hotfix lines, plus the warlock change.
	wow := facts("buff",
		"Mage Ice Barrier shield increased by 10% to 20% at lower ranks",
		"Fire Ward and Frost Ward shields increased by 15% to 30% at lower ranks",
		"Mana Shield shield increased by 8% to 20% at lower ranks",
		"Priest Power Word: Shield shield increased by 6.9% down to 30% at lower ranks",
		"Warlock Drain Life healing increased by 20%")
	got := ChangeSummary(wow)
	for _, want := range []string{"▲ ", "Mage Ice Barrier", "Fire Ward and Frost Ward", "Mana Shield", "Power Word: Shield", "Warlock Drain Life"} {
		if !strings.Contains(got, want) {
			t.Fatalf("WoW: %q missing %q", got, want)
		}
	}
	if strings.Contains(got, "shield shield") || strings.Contains(got, "Shield shield") {
		t.Fatalf("doubled word: %q", got)
	}
	s := Story{Item: sources.Item{Title: "Mage and Priest Shields Buffed in Latest Hotfixes for WoW: Forever"}, Facts: wow}
	if s.Line() != got {
		t.Fatalf("the story's line is the summary, got %q", s.Line())
	}
	// Call of Duty: buffs and nerfs in one update.
	cod := append(facts("buff", "MCW damage increased from 30 to 33", "Holger 556 recoil reduced by 10%"),
		facts("nerf", "Kar98k ADS time increased from 220ms to 250ms")...)
	if g := ChangeSummary(cod); !strings.Contains(g, "▲ MCW damage 30 → 33 (+10%) and Holger 556 recoil (−10%)") || !strings.Contains(g, "▼ Kar98k ADS time") {
		t.Fatalf("CoD: %q", g)
	}
	// League of Legends: three champions.
	lol := facts("buff", "Ahri Q damage increased from 40 to 50", "Jinx attack speed increased by 5%", "Garen W cooldown reduced from 23s to 20s")
	if g := ChangeSummary(lol); g != "▲ Ahri Q damage 40 → 50 (+25%), Jinx attack speed (+5.0%) and Garen W cooldown 23s → 20s (−13%)" {
		t.Fatalf("LoL: %q", g)
	}
	// One change, or the same thing twice: no summary (its own line stays).
	if ChangeSummary(facts("buff", "Ahri Q damage increased from 40 to 50")) != "" || ChangeSummary(facts("buff", "Ahri Q damage increased from 40 to 50", "Ahri Q damage increased at rank 5")) != "" {
		t.Fatal("a single change keeps its own line")
	}
	// Sentences aren't names.
	if intel.ChangeSubject("This can be very powerful when leveling, as 8% more stats from Fish Bowl and various other buffs can improve your leveling") != "" {
		t.Fatal("a sentence is not a subject")
	}
}

// "Is it over?" in any game: what's over is a change, never Don't Miss
// Out or "Join" (founder, 2026-12-11: Purple Campfire, removed).
func TestOverIsNeverAnOpportunity(t *testing.T) {
	for _, title := range []string{
		"Purple Campfire Toy Removed from Players - WoW: Forever Launch Celebration Over",
		"Fortnite Winterfest has ended",
		"Double XP weekend is over",
		"Halloween skins no longer available in the shop",
		"Event rewards expired",
		"Battle pass skin has been removed",
	} {
		if !intel.IsOver(title) {
			t.Fatalf("%q should read as over", title)
		}
		it := sources.Item{Title: title, Source: "Wowhead", Kind: "press", Role: "site", Category: sources.CatEvent}
		if got := intel.Classify(it); got == intel.Events {
			t.Fatalf("%q is in Don't Miss Out", title)
		}
	}
	for _, title := range []string{"Winter Solstice event is live until January 4", "Double XP ends today", "Overwatch 2 Season 14 starts", "Free skin: claim it before it's over in 3 days", "Removed and Hidden Talents Can Be Activated on WoW: Forever According to Dave on Dev YouTube Video"} {
		if intel.IsOver(title) {
			t.Fatalf("%q is still running", title)
		}
	}
}
