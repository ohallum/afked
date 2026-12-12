package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Founder review 2026-12-12: "in the summaries we are just trying to find
// what is important". Built from the real headlines in the founder's
// cached briefings (WoW Forever, Call of Duty, CS2, Path of Exile 2).

var impNow = time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

func st(i int, title string, sec intel.Section, score float64, kind string, facts []intel.Fact, hl ...string) Story {
	return Story{Item: sources.Item{ID: title, URL: "https://example.com/" + strings.ReplaceAll(title, " ", "-"), Title: title, Kind: kind, Source: "Wowhead",
		Published: impNow.Add(-time.Duration(i+1) * time.Hour), Highlights: hl}, Section: sec, Score: score, Facts: facts}
}

func rowTexts(p Plan) string {
	var out []string
	for _, r := range p.CatchUp {
		out = append(out, r.Text)
	}
	return strings.Join(out, "\n")
}

func TestCatchUpLeadsWithWhatMatters(t *testing.T) {
	buff := func(s string) intel.Fact { return intel.Fact{Kind: "buff", Text: s} }
	nerf := func(s string) intel.Fact { return intel.Fact{Kind: "nerf", Text: s} }
	b := Briefing{GameName: "WoW Forever", Stories: []Story{
		st(0, "Mage and Priest Shields Buffed in Latest Hotfixes for WoW: Forever", intel.Meta, 120.9, "press",
			[]intel.Fact{buff("This article originally mentioned that max rank increased by 20%"), buff("Mage Ice Barrier shield increased by 20%"), buff("Mana Shield increased by 20%")}),
		st(1, "Massive WoW: Forever Raid Nerfs to Barrow Deeps and Hyjal Summit - 25% Melee Damage Across", intel.Meta, 118.2, "press",
			[]intel.Fact{nerf("Deepfrost Webspinner’s Poison Spray damage reduced by 25%"), nerf("Deepscar Brute’s War Stomp damage reduced by 25%")}),
		st(2, "The Dawn Waker Secret has been Solved in WoW: Forever (For Now?)", intel.Discoveries, 104.6, "press", nil,
			"WoW Secret Finding Discord Completing the final step rewards Eluvi'tor"),
		st(3, "Josh Greenfield Announces Significant Reduction to Consumable Cost Coming in WoW: Forever", intel.ComingSoon, 92.4, "press", nil,
			"Undermine Real crates value and volume have been increased"),
		st(4, "Watch the WoW: Forever Podcast – Design Philosophy and More", intel.Dev, 86.5, "official", nil),
	}}
	got := rowTexts(Compose(b, impNow))
	for _, want := range []string{"Buffed: Mage Ice Barrier shield", "Nerfed: Deepfrost Webspinner’s Poison Spray damage", "Significant Reduction to Consumable Cost"} {
		if !strings.Contains(got, want) {
			t.Errorf("catch-up misses %q:\n%s", want, got)
		}
	}
	for _, bad := range []string{"Undermine", "Secret Finding Discord", "This article", "Podcast"} {
		if strings.Contains(got, bad) {
			t.Errorf("catch-up shows %q:\n%s", bad, got)
		}
	}
	// What changed comes before what's coming and before finds.
	if i, j := strings.Index(got, "Nerfed: Deepfrost"), strings.Index(got, "Consumable Cost"); i < 0 || j < i {
		t.Errorf("order:\n%s", got)
	}
}

func TestAsidesNeverLead(t *testing.T) {
	b := Briefing{GameName: "Call of Duty", Stories: []Story{
		st(0, "How to get your Battle.net 30-year recap", intel.Guides, 92.5, "press", nil),
		st(1, "DMZ gets PvE mode in Modern Warfare 4 Season 1 Reloaded", intel.Events, 93.3, "press", nil),
		st(2, "Modern Warfare 4: Campaign Early Access Now Live", intel.Updates, 89.0, "official", []intel.Fact{{Kind: "reward", Text: "Double Weapon XP Token"}}),
		st(3, "Real footage of a South Korean tragedy to be removed from Modern Warfare 4 after backlash", intel.Updates, 82.1, "press", nil),
		st(4, "Call of Duty: Warzone Season 1 Reloaded Patch Notes", intel.Updates, 80, "official",
			[]intel.Fact{{Kind: "buff", Text: "Extreme Resurgence: Increased the number of squads from 11 to 25"}, {Kind: "nerf", Text: "Hunter perk duration reduced"}}),
	}}
	got := rowTexts(Compose(b, impNow))
	for _, want := range []string{"DMZ gets PvE mode", "Campaign Early Access Now Live", "Extreme Resurgence"} {
		if !strings.Contains(got, want) {
			t.Errorf("catch-up misses %q:\n%s", want, got)
		}
	}
	for _, bad := range []string{"30-year recap", "tragedy", "Double Weapon XP Token"} {
		if strings.Contains(got, bad) {
			t.Errorf("catch-up shows %q:\n%s", bad, got)
		}
	}
}

func TestHumanInterestAndBareUpdates(t *testing.T) {
	b := Briefing{GameName: "Counter-Strike 2", Stories: []Story{
		st(0, "Counter-Strike 2 enthusiasts collected over 88,000 pet chicken names, and Jeffrey Epstein finished just behind Nugget", intel.Meta, 112.7, "press", nil),
		st(1, "You use this 3D-printed mouse with your foot, and I know it's for people with mobility issues but I really wanna try this in Counter-Strike", intel.Meta, 108.9, "press", nil),
		st(2, "Counter-Strike 2 Update", intel.Updates, 101, "official", []intel.Fact{{Kind: "change", Text: "Removed Boulder, Fachwerk, and Shelter from official matchmaking pool"}}),
		st(3, "Counter-Strike 2 Update", intel.Updates, 100, "official", []intel.Fact{{Kind: "change", Text: "Improved avx / avx512 instruction set detection"}, {Kind: "fix", Text: "Fixed a rendering hang on DX11"}}),
		st(4, "Playoffs at the PGL Singapore Major", intel.Community, 88, "official", []intel.Fact{{Kind: "reward", Text: "Team stickers are available in the Major Shop"}}),
	}}
	got := rowTexts(Compose(b, impNow))
	if !strings.Contains(got, "Removed Boulder, Fachwerk, and Shelter") || !strings.Contains(got, "PGL Singapore Major") {
		t.Errorf("want the real change and the Major:\n%s", got)
	}
	for _, bad := range []string{"chicken", "3D-printed", "avx", "Counter-Strike 2 Update"} {
		if strings.Contains(got, bad) {
			t.Errorf("catch-up shows %q:\n%s", bad, got)
		}
	}
}

func TestOtherGameInSeriesStaysOut(t *testing.T) {
	if !otherInSeries("Path of Exile 2", "Path of Exile 1: Covens of Umbra Launches Soon") {
		t.Error("PoE1 news in PoE2")
	}
	for _, title := range []string{"How to fix Path of Exile 2 1.0 crashing", "Path of Exile 2: Conquerors of Wraeclast Challenge Rewards"} {
		if otherInSeries("Path of Exile 2", title) {
			t.Errorf("own game dropped: %q", title)
		}
	}
	if otherInSeries("Overwatch", "Overwatch 2 Season 6") {
		t.Error("an unnumbered game has no siblings to compare")
	}
}

func TestFuturePatchIsNeverTheLatest(t *testing.T) {
	items := []sources.Item{
		{ID: "a", Title: "WoW: Forever Hotfixes - December 11, 2026", Category: sources.CatPatch, Kind: "official", Published: impNow.Add(-26 * time.Hour), Highlights: []string{"Mana Shield increased by 20%"}},
		{ID: "b", Title: "New Level 60 Only Zone Content Coming in Future Patch", Category: sources.CatPatch, Role: "site", Published: impNow.Add(-time.Hour), Highlights: []string{"Kris ZierhutIt's for level 60s", "More soon"}},
	}
	p, _ := latestPatch(Input{Items: items, Now: impNow})
	if p == nil || p.ID != "a" {
		t.Fatalf("latest patch: %+v", p)
	}
}
