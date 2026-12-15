package intel

import (
	"testing"

	"afked/internal/sources"
)

// TestTypeOf: the v0.91 audit's class-1 test cases (2026-12-15) plus
// cases from games nobody reported. Only Balance and Content are gameplay.
func TestTypeOf(t *testing.T) {
	for _, c := range []struct {
		title string
		cat   sources.Category
		url   string
		want  ItemType
	}{
		// reported
		{"GTA Online: Get the Pfister Comet S2 Cabrio Free This Week", "", "", TypeStore},
		{"Winterfest 2026 is here: countdown to the gifts", "", "", TypeEvent},
		{"Fortnite Shatters Records With Out of Time Event", "", "", TypeEvent},
		{"Apex Legends: Winter Express Event Trailer", "", "", TypeTrailer},
		{"Burn Every Pixel codes (December 2026)", "", "", TypeStore},
		{"Open Cloud Memory Stores: Hash Map", "", "", TypePlatform},
		{"Pre-Roll Ads: A New Way to Earn on Roblox", "", "", TypePlatform},
		{"PGC 2026: Survival Stage Day 5 is LIVE!", "", "", TypeEsports},
		{"Table of contents: All Path of Exile 2 Act 5 buffs", "", "", TypeGuide},
		{"Watch The OPERATION NIGHTFALL Trailer and Claim a New Player Card", "", "", TypeTrailer},
		{"Playoffs at the PGL Singapore Major", "", "", TypeEsports},
		{"FURIA crowned PGL Major Singapore champions with 3-1 victory over NAVI", "", "", TypeEsports},
		{"New cosmetics in the store this week", sources.CatPatch, "", TypeStore},
		{"Call of Duty: Black Ops 7 Season 1 Reloaded Patch Notes", "", "", TypeBalance},
		{"Season 1 Reloaded is live in Black Ops 7 and Warzone", "", "", TypeContent},
		{"Try Cities: Skylines II this weekend for free", "", "", TypeEvent},
		{"Resident Evil 4 has sold over 6 million units", "", "", TypeNews},
		{"Patch 26.24 Notes", "", "", TypeBalance},
		{"Hotfixes: December 12, 2026", "", "", TypeBalance},
		{"Y11S3.2 Balancing Patch", "", "", TypeBalance},
		{"Gielinor Gazette - December 2026", sources.CatPatch, "", TypeNews},
		{"How to get your Battle.net 30-year recap", "", "", TypeGuide},
		{"Path of Exile 2: Mystery Box now available", "", "", TypeStore},
		{"EA SPORTS FC 27: Save 60% this week", "", "", TypeStore},
		{"Best Warden build after the patch", "", "https://www.youtube.com/watch?v=x", TypeVideo},
		// not reported (generalization)
		{"Rocket League Season 21 is live: new arena and ranked rewards", "", "", TypeContent},
		{"Escape from Tarkov 0.17.2 patch notes", "", "", TypeBalance},
		{"World of Tanks: Holiday Ops 2027 begins", "", "", TypeEvent},
		{"Dota 2 The International 2026 Grand Finals", "", "", TypeEsports},
		{"Valheim: Deep North cinematic trailer", "", "", TypeTrailer},
		{"Stardew Valley 1.6.16 update", "", "", TypeBalance},
	} {
		if got := TypeOf(sources.Item{Title: c.title, Category: c.cat, URL: c.url}); got != c.want {
			t.Errorf("%q: %s, want %s", c.title, got, c.want)
		}
	}
}
