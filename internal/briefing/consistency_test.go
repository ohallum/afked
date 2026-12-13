package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Founder, 2026-12-12: "apply the same logic … to all the other parts of
// the briefing". The catch-up named Ice Barrier only; the patch section
// named every absorb; Drain Life was buffed at the same time. Every
// surface now leads with one summary that names every change with its size.
func TestOneSummaryEverywhere(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	hot := Story{Item: sources.Item{ID: "h9", Title: "WoW: Forever Hotfixes - December 9, 2026", URL: "https://worldofwarcraft.blizzard.com/x9", Published: now.Add(-72 * time.Hour), Category: sources.CatPatch, Official: true},
		Facts: []intel.Fact{
			{Kind: "buff", Text: "Mage Ice Barrier base points of Ranks 1 and 2 increased by 20% and Rank 3 by 10%"},
			{Kind: "buff", Text: "Mana Shield base points of Ranks 1-4 increased by 20% and Rank 5 by 8%"},
			{Kind: "buff", Text: "Fire Ward and Frost Ward base points of Ranks 1-3 increased by 30% and Rank 4 by 15%"},
			{Kind: "buff", Text: "Priest Power Word: Shield base points of Ranks 1-6 increased by 30%, Rank 7 increased 20%, Rank 8 by 15%, and Rank 9 by 7%"},
			{Kind: "buff", Text: "Warlock Drain Life base points of Ranks 1-4 increased by 20% and Rank 5 by 9%"},
		}}
	sum := StorySummary(hot)
	for _, want := range []string{"Mage Ice Barrier (up to +20%)", "Mana Shield (up to +20%)", "Fire Ward and Frost Ward (up to +30%)", "Priest Power Word: Shield (up to +30%)", "Warlock Drain Life (up to +20%)"} {
		if !strings.Contains(sum, want) {
			t.Fatalf("summary %q is missing %q", sum, want)
		}
	}
	if CatchLine(hot) != sum || hot.Line() != sum {
		t.Fatalf("the catch-up line and the section line must be the summary: %q / %q", CatchLine(hot), hot.Line())
	}

	// "what do 'Health granted (+25%)' refer to?": the line says what.
	dec11 := Story{Item: sources.Item{ID: "h11", Title: "WoW: Forever Hotfixes - December 11, 2026", URL: "https://worldofwarcraft.blizzard.com/x11", Published: now.Add(-20 * time.Hour), Category: sources.CatPatch, Official: true},
		Facts: []intel.Fact{
			{Kind: "buff", Text: "Druid: Lacerate weapon damage per stack increased to 20% (was 10%)"},
			{Kind: "buff", Text: "Health granted by bandages, food, and healing potions (including rejuvenation and discolored potions) increased by 25%"},
			{Kind: "buff", Text: "Mana gained from drinks increased by 25%"},
			{Kind: "nerf", Text: "Shaman: Stormstrike damage reduced to 100% weapon damage (was 150%), and cooldown increased to 8 seconds (was 6 seconds)"},
		}}
	s11 := StorySummary(dec11)
	for _, want := range []string{"Lacerate weapon damage per stack 10% → 20%", "Health from bandages, food, and healing potions (+25%)", "Mana from drinks (+25%)", "Stormstrike damage 150% → 100%"} {
		if !strings.Contains(s11, want) {
			t.Fatalf("summary %q is missing %q", s11, want)
		}
	}
	if strings.Contains(s11, "Health granted (") {
		t.Fatalf("a size with no subject: %q", s11)
	}

	// An earlier preview listed Lacerate: the official hotfix still says it.
	preview := Story{Item: sources.Item{ID: "p", Title: "Druid and Shaman Changes Coming", URL: "https://www.wowhead.com/p", Published: now.Add(-48 * time.Hour), Source: "Wowhead"},
		Facts: []intel.Fact{{Kind: "buff", Text: "Druid: Lacerate weapon damage per stack increased to 20% (was 10%)"}}}
	b := Briefing{GameName: "WoW Forever", Stories: []Story{dec11, preview, hot}, Generated: now}
	var got []string
	for _, p := range CardPoints(b, dec11, now) {
		got = append(got, p.Text)
	}
	if !strings.Contains(strings.Join(got, " | "), "Lacerate") {
		t.Fatalf("the official hotfix lost its own change to a preview: %v", got)
	}

	// A card's lines are about its headline first (the raid-nerf article
	// showed only the leftovers; the Anara article showed another patch).
	older := Story{Item: sources.Item{ID: "h8", Title: "WoW: Forever Hotfixes - December 8, 2026", URL: "https://worldofwarcraft.blizzard.com/x8", Published: now.Add(-96 * time.Hour), Official: true},
		Facts: []intel.Fact{{Kind: "nerf", Text: "Barrow Deeps All enemies’ melee damage reduced by 25%"}}}
	raid := Story{Item: sources.Item{ID: "w", Title: "Massive WoW: Forever Raid Nerfs to Barrow Deeps and Hyjal Summit - 25% Melee Damage Across the Board", URL: "https://www.wowhead.com/w", Published: now.Add(-50 * time.Hour), Source: "Wowhead"},
		Facts: []intel.Fact{
			{Kind: "nerf", Text: "Blizzard damage reduced by 10%"},
			{Kind: "nerf", Text: "With hotfixes that are now live: Barrow Deeps All enemies’ melee damage reduced by 25%"},
			{Kind: "nerf", Text: "Khalith the Dreadspinner health reduced by 10%"},
		}}
	b2 := Briefing{GameName: "WoW Forever", Stories: []Story{raid, older}, Generated: now}
	pts := CardPoints(b2, raid, now)
	if len(pts) == 0 || !strings.Contains(pts[0].Text, "melee damage") {
		t.Fatalf("the headline's own change must lead its card: %+v", pts)
	}
	if !strings.HasPrefix(CardSummary(raid), "▼ Barrow Deeps") {
		t.Fatalf("the card's summary leads with the headline's change: %q", CardSummary(raid))
	}
}

// TestSeriesAndSanitizer (tester P0/P1, 2026-12-13, tests (c) and (d)): GTA 6
// is not GTA V's; a line with a lost name or a bare arrow is never shown;
// a month-old patch is never NEW.
func TestSeriesAndSanitizer(t *testing.T) {
	for title, other := range map[string]bool{"GTA 6 boss reveals Lucia's story": true, "Grand Theft Auto VI trailer 3": true, "GTA Online: Free Maibatsu MonstroCiti": false, "GTA V Story Mode Tips": false} {
		if otherInSeries("Grand Theft Auto V", title) != other {
			t.Errorf("%q other-in-series should be %v", title, other)
		}
	}
	if !otherInSeries("Diablo IV", "Diablo 3 Season 35 starts") || otherInSeries("Diablo IV", "Diablo IV Season 16") {
		t.Error("Diablo IV vs Diablo 3")
	}
	for _, bad := range []string{"→ Reduced the stamina consumption of weapon-throwing attacks", "has been released for . This patch aims to bring support the , scheduled"} {
		if _, ok := Sanitize(bad); ok {
			t.Errorf("shown: %q", bad)
		}
	}
	for in, want := range map[string]string{"6:52 STORM PROTECTION reduced to 30%": "STORM PROTECTION reduced to 30%", "Nerfed: First draw time increased": "First draw time increased", "Reported by 2 sources: Crypto EMP deals 50 shield damage": "Crypto EMP deals 50 shield damage"} {
		if got, ok := Sanitize(in); !ok || got != want {
			t.Errorf("Sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}
