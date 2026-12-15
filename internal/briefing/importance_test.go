package briefing

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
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
	// The catch-up sums up (founder, 2026-12-12): "Mage absorbs", not the
	// first line of the notes.
	for _, want := range []string{"▲ Mage absorbs", "Deepfrost Webspinner’s Poison Spray", "Significant Reduction to Consumable Cost"} {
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
	if i, j := strings.Index(got, "Deepfrost"), strings.Index(got, "Consumable Cost"); i < 0 || j < i {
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
	// The Major is esports: its own tab, never the card (R1, 2026-12-15).
	if !strings.Contains(got, "Removed Boulder, Fachwerk, and Shelter") {
		t.Errorf("want the real change:\n%s", got)
	}
	for _, bad := range []string{"chicken", "3D-printed", "avx", "Counter-Strike 2 Update", "PGL Singapore Major"} {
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

// TestSameChangeSaidOnce (founder, 12:36: "for the mage shields… make
// sure it doesnt say things multiple times… across all the platform").
func TestSameChangeSaidOnce(t *testing.T) {
	buff := func(s string) intel.Fact { return intel.Fact{Kind: "buff", Text: s} }
	nerf := func(s string) intel.Fact { return intel.Fact{Kind: "nerf", Text: s} }
	official := st(0, "WoW: Forever Hotfixes - December 11, 2026", intel.Updates, 134, "official", []intel.Fact{
		buff("Hotfixes: Ice Barrier base points of Ranks 1 and 2 increased by 20% and Rank 3 by 10%"),
		buff("Hotfixes: Mana Shield base points of Ranks 1-4 increased by 20% and Rank 5 by 8%"),
		buff("Hotfixes: Fire Ward and Frost Ward base points of Ranks 1-3 increased by 30%"),
		buff("Hotfixes: Lacerate weapon damage per stack increased to 20% (was 10%)")})
	official.Official, official.Source, official.Sources = true, "Blizzard", []string{"Blizzard"}
	shields := st(1, "Mage and Priest Shields Buffed in Latest Hotfixes for WoW: Forever", intel.Meta, 120, "press", []intel.Fact{
		buff("Mage Ice Barrier shield increased by 10% to 20% at lower ranks"),
		buff("Fire Ward and Frost Ward shields increased by 15% to 30% at lower ranks"),
		buff("Mana Shield shield increased by 8% to 20% at lower ranks")})
	shields.Sources = []string{"Wowhead"}
	roundup := st(2, "More Changes to Anara Chillwind in Hyjal Summit - WoW: Forever Hotfixes", intel.Updates, 110, "press", []intel.Fact{
		buff("Mage Ice Barrier base points of Ranks 1 and 2 increased by 20%"),
		buff("Mana Shield base points of Ranks 1-4 increased by 20%"),
		nerf("Hyjal Summit Anara Chillwind Singularity damage reduced by 35%")})
	roundup.Sources = []string{"Wowhead"}
	out := foldRepeats([]Story{shields, roundup, official}, nil, "WoW Forever")
	var titles []string
	for _, s := range out {
		titles = append(titles, s.Title)
	}
	if len(out) != 2 {
		t.Fatalf("stories: %v", titles)
	}
	for _, s := range out {
		switch {
		case s.Title == official.Title:
			if len(s.Sources) != 2 {
				t.Errorf("the official post should credit Wowhead too: %v", s.Sources)
			}
		case s.Title == roundup.Title:
			if len(s.Facts) != 1 || !strings.Contains(s.Facts[0].Text, "Anara") {
				t.Errorf("the roundup keeps only what it adds: %+v", s.Facts)
			}
		default:
			t.Errorf("unexpected story %q", s.Title)
		}
	}
}

// TestNotTheLatestPatch: a trinket article, a dungeon journal preview or
// an anti-cheat report is never the latest patch.
func TestNotTheLatestPatch(t *testing.T) {
	hl := []string{"a", "b", "c", "d", "e"}
	for _, title := range []string{"New Trinkets from Season 3 Raids in Patch 12.2", "Patch 12.2 Dungeon Journal for The Worldcore Raid & The Gearhold Lair", "An Update from the Anti-Cheat Team - 11/19/2026"} {
		role, kind := "site", "press"
		if strings.Contains(title, "Anti-Cheat") {
			role, kind = "official", "official"
		}
		p, _ := latestPatch(Input{Items: []sources.Item{{ID: "x", Title: title, Category: sources.CatPatch, Role: role, Kind: kind, Published: impNow.Add(-time.Hour), Highlights: hl}}, Now: impNow})
		if p != nil {
			t.Errorf("%q became the latest patch", title)
		}
	}
}

// TestPatchRowSaysSomething: boilerplate-only patches take no slot; a
// patch that starts a season says so.
func TestPatchRowSaysSomething(t *testing.T) {
	tf2 := &Story{Item: sources.Item{Title: "Team Fortress 2 Update Released", Official: true}, Facts: []intel.Fact{
		{Kind: "change", Text: "An update to Team Fortress 2 has been released"},
		{Kind: "change", Text: "The update will be applied automatically when you restart Team Fortress 2"},
		{Kind: "fix", Text: "Updated the Celestial Aegis Unusual effects to fix position and jittering issues"}}}
	if _, ok := patchRow(Briefing{LatestPatch: tf2, LatestPatchNew: true}, impNow); ok {
		t.Error("TF2's boilerplate update took a catch-up row")
	}
	mr := &Story{Item: sources.Item{Title: "Marvel Rivals Version 20261211 Patch Notes - Season 11.5 Begins!", Official: true}, Facts: []intel.Fact{{Kind: "fix", Text: "Fixed a bug"}}}
	r, ok := patchRow(Briefing{LatestPatch: mr, LatestPatchNew: true, Version: "Season 11"}, impNow)
	if !ok || !strings.Contains(r.Text, "Season 11.5 Begins") {
		t.Errorf("season patch row: %q", r.Text)
	}
}

// TestNoDatedLeftoversOrRepeats: past cups, tests and windows; daily
// posts said once; tag-only titles; spoilers stay out.
func TestNoDatedLeftoversOrRepeats(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	for title, want := range map[string]bool{
		"How to compete in the $100,000 November Fortnite PlayStation Cup": true,
		"Upcoming Matchmaking Test - 12/01/2026":                           true,
		"Available from November 27 to November 29, 2026":                  true,
		"Starlight Celebration Begins December 17!":                        false,
		"Hunters fall in huge new World of Warcraft Forever patch notes":   false,
	} {
		if staleByDate(title, now) != want {
			t.Errorf("staleByDate(%q) = %v", title, !want)
		}
	}
	for title, want := range map[string]bool{"Competition": true, "Fiction, Waypoint Chronicles": true, "Games, Halo: Campaign Evolved": true, "Halo Fest Showcase | Halo Infinite Playlist": false, "Tennobaum 2026": false} {
		if tagTitle(title) != want {
			t.Errorf("tagTitle(%q) = %v", title, !want)
		}
	}
	var ss []Story
	for d := 5; d >= 1; d-- {
		ss = append(ss, st(5-d, fmt.Sprintf("PGC 2026: Survival Stage Day %d is LIVE!", d), intel.Events, float64(100-d), "official", nil))
	}
	ss[0].Ends = now.Add(5 * time.Hour)
	for i := range ss {
		ss[i].Ends = now.Add(5 * time.Hour)
	}
	got := rowTexts(Compose(Briefing{GameName: "PUBG", Stories: ss}, now))
	// Esports (PGC) never fills the card (R1, v0.92 QA 2026-12-15); the
	// rule this test began with (no daily repeats) holds trivially.
	if strings.Count(got, "Survival Stage") != 0 {
		t.Errorf("daily posts:\n%s", got)
	}
}

// TestNoMovesFromAsidesOrWhatsComing: Your Next Move never suggests
// trying a change that isn't live, an aside, or a stat with no subject.
func TestNoMovesFromAsidesOrWhatsComing(t *testing.T) {
	b := Briefing{GameName: "Halo Infinite", Stories: []Story{
		st(0, "The games featured in Secret Level Season 2 have been announced", intel.Discoveries, 100, "press", nil),
		st(1, "Holy Paladin, Restoration Shaman and Warrior Buffs Coming Next Week", intel.Meta, 99, "press", []intel.Fact{{Kind: "buff", Text: "Oath of Light bonus to Holy Shock increased by 10%"}}),
	}}
	b.LatestPatch = &Story{Item: sources.Item{Title: "VALORANT Patch Notes 13.11", Official: true}, Facts: []intel.Fact{{Kind: "buff", Text: "Fire rate increased from 6.5 to 7"}}}
	for _, ti := range tryToday(b, impNow) {
		t.Errorf("try today: %+v", ti)
	}
	for _, o := range opportunities(b, impNow) {
		t.Errorf("opportunity: %+v", o)
	}
}

// TestDemoPassesAudit: the demo briefings (also the site's pictures) keep
// every intelligence rule (briefing.Audit).
func TestDemoPassesAudit(t *testing.T) {
	for name, b := range map[string]Briefing{"demo": Demo(impNow), "caught up": DemoCaughtUp(impNow)} {
		for _, v := range Audit(b, impNow) {
			t.Errorf("%s: %s", name, v)
		}
	}
}

// TestQuietGameLatestWord (Destiny 2, founder 2026-12-12): a game with no
// news in weeks leads with its latest word, the developer's own first,
// dated; never relabelled as new; repeats of numbered posts once; the
// curated status line comes through.
func TestQuietGameLatestWord(t *testing.T) {
	now := time.Date(2026, 12, 10, 16, 0, 0, 0, time.UTC)
	mk := func(id, title string, days int, kind string, cat sources.Category) sources.Item {
		return sources.Item{ID: id, Title: title, Kind: kind, Official: kind == "official", Source: id, URL: "https://x/" + id, Category: cat, Published: now.AddDate(0, 0, -days)}
	}
	items := []sources.Item{
		mk("cu", "Bungie Community Update – October 2026", 42, "official", sources.CatUpdate),
		mk("nc", "The Next Chapter for Bungie", 80, "official", sources.CatNews),
		mk("tw1", "This Week in Destiny – 06/18/2026", 175, "official", sources.CatNews),
		mk("tw2", "This Week In Destiny - 06/11/2026", 182, "official", sources.CatNews),
		mk("pet", "Destiny 3 petition hits 400k signatures as fans demand sequel", 141, "press", sources.CatNews),
	}
	st := &catalog.GameStatus{Text: "Live-service updates ended with Monument of Triumph (June 9, 2026).", Source: "Bungie", URL: "https://x/end", Date: "2026-05-21"}
	b := Build(Input{GameKey: "steam-1085660", GameName: "Destiny 2", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings(),
		Game: &store.GameState{Launches: 2, LastEnd: now.AddDate(0, 0, -7), Shown: map[string]int64{}}, Status: st})
	if b.GameStatus == nil || b.GameStatus.Source != "Bungie" {
		t.Error("status line lost")
	}
	p := Compose(b, now)
	// No gameplay change in months: the card hides (R1, 2026-12-15, founder:
	// "If no gameplay item exists, say so and hide the card"); the status
	// line says where the game stands and What's New has Bungie's posts.
	if len(p.CatchUp) != 0 {
		t.Fatalf("card for a quiet game: %q", rowTexts(p))
	}
	if n := strings.Count(rowTexts(p), "This Week in Destiny") + strings.Count(rowTexts(p), "This Week In Destiny"); n > 1 {
		t.Errorf("numbered posts repeated:\n%s", rowTexts(p))
	}
	for _, r := range p.CatchUp {
		if !strings.HasPrefix(r.Label, "Latest · ") {
			t.Errorf("history must be dated, never new: %+v", r)
		}
	}
	if b.NewsCount() != 0 {
		t.Errorf("history counted as news: %d", b.NewsCount())
	}
}

// TestModulesFollowTheRules (founder, 2026-12-12: "the rule needs to carry
// forward for everything"): the game's module drops asides, tag titles,
// numbered repeats and superseded fix-only patches, like the catch-up.
func TestModulesFollowTheRules(t *testing.T) {
	prof := catalog.ProfileFor("steam-730")
	if prof == nil {
		t.Skip("no CS2 profile")
	}
	mk := func(i int, title string, facts ...intel.Fact) Story {
		s := st(i, title, intel.Updates, float64(100-i), "official", facts)
		s.Topic = "updates"
		return s
	}
	change := intel.Fact{Kind: "change", Text: "Removed Boulder from the official matchmaking pool"}
	b := Briefing{GameName: "Counter-Strike 2", Intel: prof, Stories: []Story{
		mk(0, "Counter-Strike 2 Update", change),
		mk(1, "Counter-Strike 2 Update", intel.Fact{Kind: "fix", Text: "Fixed a rendering hang on DX11"}),
		func() Story { // press, filed under Meta, as in the founder's cache
			s := st(2, "Counter-Strike 2 enthusiasts collected over 88,000 pet chicken names", intel.Meta, 98, "press", nil)
			s.Topic = "updates"
			return s
		}(),
		mk(3, "Competition"),
	}}
	b.LatestPatch = &b.Stories[0]
	var got []string
	for _, tp := range b.IntelTopics(nil, "", impNow) {
		if tp.Topic.ID != "updates" {
			continue
		}
		for _, r := range tp.Rows {
			if r.Story != nil {
				got = append(got, r.Story.Title+" / "+r.Story.Line())
			}
		}
	}
	txt := strings.Join(got, "\n")
	if strings.Contains(txt, "chicken") || strings.Contains(txt, "Competition") || strings.Contains(txt, "DX11") || strings.Count(txt, "Counter-Strike 2 Update") > 1 {
		t.Errorf("module rows:\n%s", txt)
	}
}

// TestPinnedClassesComeFirst (founder, 2026-12-12: "you can pin the
// classes you want prioritized, but still needs to include information in
// the 30 second catch about the changes as a whole").
// TestClassesAllShow (founder, 2026-12-13: "let it just auto show the
// classes, make it less busy there like they're all pinned"): a class
// pinned before no longer reorders anything; every class shows.
func TestClassesAllShow(t *testing.T) {
	buff := func(s string) intel.Fact { return intel.Fact{Kind: "buff", Text: s} }
	nerf := func(s string) intel.Fact { return intel.Fact{Kind: "nerf", Text: s} }
	mk := func() Briefing {
		return Briefing{GameName: "WoW Forever", Stories: []Story{
			st(0, "Hunter Nerfed in WoW: Forever Hotfixes", intel.Updates, 110, "press", []intel.Fact{nerf("Hunter Arcane Shot damage reduced by 10%"), nerf("Hunter Summon Hawk damage reduced by 15%")}),
			st(1, "Mage and Priest Shields Buffed in Latest Hotfixes", intel.Updates, 100, "press", []intel.Fact{
				buff("Warlock Drain Life increased by 20%"), buff("Mage Ice Barrier shield increased by 20%"), buff("Priest Power Word: Shield increased by 30%")}),
			st(2, "Rogue Buffs and Tank Threat Changes", intel.Updates, 95, "press", []intel.Fact{buff("Rogue Sinister Strike damage increased by 10%"), buff("Rogue Eviscerate damage increased by 8%")}),
		}}
	}
	plain := rowTexts(Compose(mk(), impNow))
	b := mk()
	b.Intel = catalog.ProfileFor("bnet-wow@forever")
	b.IntelPrefs.Pins = []string{"Mage"} // pinned in an older version
	p := Compose(b, impNow)
	got := rowTexts(p)
	for _, r := range p.CatchUp {
		if r.Pinned {
			t.Errorf("a class pin still applies: %q", r.Label)
		}
	}
	for _, want := range []string{"Hunter", "Rogue", "Warlock", "Priest", "Mage"} {
		if strings.Contains(plain, want) && !strings.Contains(got, want) {
			t.Errorf("%s missing:\n%s", want, got)
		}
	}
	if PinOf("Mage's Ice Barrier", []string{"Mage"}) != "Mage" || PinOf("Image quality", []string{"Mage"}) != "" {
		t.Error("PinOf matches whole words only")
	}
}

// TestEsportsByGame (founder, 2026-12-12): esports near the top where it's
// central to the game (CS2, League, Dota 2: their profiles say so), lower
// for WoW.
func TestEsportsByGame(t *testing.T) {
	cs := Briefing{GameName: "Counter-Strike 2", Intel: catalog.ProfileFor("steam-730")}
	wow := Briefing{GameName: "WoW Forever", Intel: catalog.ProfileFor("bnet-wow@forever")}
	if cs.Intel == nil || wow.Intel == nil {
		t.Skip("profiles")
	}
	major := st(0, "Playoffs at the PGL Singapore Major", intel.Community, 88, "official", nil)
	if got := importanceIn(cs, major); got != ImportanceContent {
		t.Errorf("CS2 Major: %d", got)
	}
	rwf := st(0, "World First Hyjal Summit Cleared by Vexillum in WoW: Forever", intel.Viral, 62, "press", nil)
	if got := importanceIn(wow, rwf); got != ImportanceUseful {
		t.Errorf("WoW world first: %d", got)
	}
}

// TestCatchUpStretchesForChanges (founder: 3–5 lines, up to 7 when the
// relevant changes need it; replaced 2026-12-14 by the strict TL;DR, B69:
// "max 3 named changes"): three lines at most, changes or not.
func TestCatchUpStretchesForChanges(t *testing.T) {
	var ss []Story
	for i, c := range []string{"Warrior", "Paladin", "Hunter", "Rogue", "Priest", "Shaman", "Mage", "Warlock"} {
		ss = append(ss, st(i, c+" Buffed in Latest Hotfixes", intel.Updates, float64(100-i), "press", []intel.Fact{{Kind: "buff", Text: c + " core ability damage increased by 10%"}}))
	}
	if n := len(Compose(Briefing{GameName: "WoW Forever", Stories: ss}, impNow).CatchUp); n != 3 {
		t.Errorf("8 class changes: %d lines, want 3", n)
	}
	var news []Story
	for i := 0; i < 8; i++ {
		news = append(news, st(i, fmt.Sprintf("New raid guide part %d for the best builds", i), intel.Guides, float64(90-i), "press", nil))
	}
	if n := len(Compose(Briefing{GameName: "WoW Forever", Stories: news}, impNow).CatchUp); n > 3 {
		t.Errorf("guides stretched the catch-up to %d lines", n)
	}
}

// TestChipPolarity (audit 2026-12-14 v0.81.1, acceptance 10): a story
// with buffs and nerfs is labelled "Buffs & nerfs", never "Buff" with a
// ▼ line; a Buff or Nerf row that would be a bare headline shows its
// change, or is dropped when it has none.
func TestChipPolarity(t *testing.T) {
	mixed := st(0, "Shaman Buffs and Hunter Nerfs in Hotfixes", intel.Updates, 99, "press", []intel.Fact{
		{Kind: "buff", Text: "Earth Shock damage increased by 10%"}, {Kind: "nerf", Text: "Stormstrike damage reduced by 15%"}})
	bare := st(1, "Hunter nerfs are here", intel.Updates, 98, "press", nil)
	one := st(2, "Mage Buffs in Hotfixes", intel.Updates, 97, "press", []intel.Fact{{Kind: "buff", Text: "Frostbolt damage increased by 5%"}})
	p := Compose(Briefing{GameName: "WoW Forever", Stories: []Story{mixed, bare, one}}, impNow)
	for _, r := range p.CatchUp {
		lines := append([]string{r.Text}, r.Detail...)
		for _, l := range lines {
			if strings.HasPrefix(r.Label, "Buff") && !strings.HasPrefix(r.Label, "Buffs & nerfs") && strings.HasPrefix(l, "▼") {
				t.Errorf("Buff row holds %q", l)
			}
			if strings.HasPrefix(r.Label, "Nerf") && strings.HasPrefix(l, "▲") {
				t.Errorf("Nerf row holds %q", l)
			}
		}
		if r.Text == "Hunter nerfs are here" && claimsChange(r.Label) && len(r.Detail) == 0 {
			t.Errorf("a Nerf row with nothing but its headline: %+v", r)
		}
		if strings.Contains(r.Text, "Shaman Buffs") || strings.Contains(r.Text, "Earth Shock") || strings.Contains(r.Text, "Stormstrike") {
			if r.Label != "Buffs & nerfs" {
				t.Errorf("mixed story labelled %q", r.Label)
			}
		}
	}
	if !strings.Contains(rowTexts(p), "Frostbolt") && !strings.Contains(rowTexts(p), "Mage Buffs") {
		t.Errorf("the plain buff story is missing:\n%s", rowTexts(p))
	}
}

// TestStoredTextTidied (founder, 2026-12-14): a highlight cached before
// the cleaning fix ("Winterspring Blood Sample ()") shows without the
// empty brackets.
func TestStoredTextTidied(t *testing.T) {
	b := Build(Input{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Now: impNow, CachedAt: impNow,
		Items: []sources.Item{{ID: "a", Title: "How to Earn Tier 0.5 Gear ()", URL: "https://example.com/a", Source: "Wowhead", Published: impNow.Add(-time.Hour),
			Highlights: []string{"Collect 15x Winterspring Blood Sample () or 15x Silithus Venom Sample ()"}}}})
	for _, s := range b.Stories {
		for _, txt := range append([]string{s.Title}, s.Highlights...) {
			if strings.Contains(txt, "()") {
				t.Fatalf("empty brackets left: %q", txt)
			}
		}
	}
	if len(b.Stories) == 0 {
		t.Fatal("no story")
	}
}

// TestNoLowValueLeads (BACKLOG P1-2; founder audits v0.79–v0.81.1): a
// TikTok story or a collab trailer never leads over a real change; a free
// item stays (it's something to claim) but ranks below changes.
func TestNoLowValueLeads(t *testing.T) {
	for _, title := range []string{"'Minecraft Mommy' goes viral on TikTok for giving good boys gaming tips", "Fortnite Officially Teams Up With Avengers: Doomsday for Exclusive Trailer", "OnlyFangs guild drama explodes after raid night"} {
		if Importance(st(0, title, intel.Viral, 99, "press", nil)) != ImportanceAside {
			t.Errorf("%q isn't an aside", title)
		}
	}
	free := st(0, "Enjoy the Holidays in GTA Online with a Free Maibatsu MonstroCiti", intel.Events, 99, "official", nil)
	if Importance(free) == ImportanceAside {
		t.Error("a free item to claim isn't an aside")
	}
	b := Briefing{GameName: "Minecraft", Stories: []Story{
		st(0, "'Minecraft Mommy' goes viral on TikTok for giving good boys gaming tips", intel.Guides, 99, "press", nil),
		st(1, "Minecraft reveals new throwing disc weapon and off-hand support for Bedrock", intel.Updates, 80, "press", nil),
	}}
	rows := Compose(b, impNow).CatchUp
	if len(rows) == 0 || strings.Contains(rows[0].Text, "TikTok") {
		t.Fatalf("lead: %v", rowTexts(Compose(b, impNow)))
	}
	if q := Quality(b, impNow); hasCheck(q, "low-value lead") {
		t.Fatalf("benchmark still sees a low-value lead: %v", q.Findings)
	}
}

// TestPoE2Launch (founder, 2026-12-14: "we really need to work on path of
// exile"): the 1.0 launch leads over a director's interview from before
// the last session; milestone brags are asides; a "releases soon" post
// goes once the release is here; the launch row shows its own article's
// words, never another outlet's.
func TestPoE2Launch(t *testing.T) {
	away := impNow.AddDate(0, 0, -7)
	interview := st(0, "Path of Exile 2's Director reveals his 1.0 priorities, and what GGG still wants to deliver for the ARPG's future", intel.ComingSoon, 99, "press", nil)
	interview.Published = away.AddDate(0, 0, -8)
	launch := st(1, "Path of Exile 2 1.0 Full Release is Here!", intel.Dev, 80, "official", []intel.Fact{{Kind: "change", Text: "It’s a massive update that clocked in at 91GB in size, which is as big as some games", Src: "destructoid"}})
	launch.Summary = "Path of Exile 2 is now fully released! With the epic conclusion to the campaign, two new playable classes, four new Ascendancy Classes, an ambitious new league and a wealth of improvements across the game, there's never been a better time…"
	launch.Published = away.AddDate(0, 0, 5)
	brag := st(2, "958,000 Concurrent Players!", intel.Dev, 90, "official", nil)
	if Importance(brag) != ImportanceAside || Importance(launch) < ImportanceContent {
		t.Fatalf("importance: brag %d, launch %d", Importance(brag), Importance(launch))
	}
	b := Briefing{GameName: "Path of Exile 2", AwayFrom: away, Stories: []Story{interview, launch, brag}}
	rows := Compose(b, impNow).CatchUp
	if len(rows) == 0 || rows[0].Text != launch.Title {
		t.Fatalf("lead: %v", rowTexts(Compose(b, impNow)))
	}
	for _, d := range rows[0].Detail {
		if strings.Contains(d, "91GB") {
			t.Fatalf("another outlet's line under GGG's post: %q", d)
		}
	}
	if len(rows[0].Detail) == 0 || !strings.Contains(rows[0].Detail[0], "two new playable classes") {
		t.Fatalf("the launch row says nothing of its own: %v", rows[0].Detail)
	}
	if q := Quality(b, impNow); hasCheck(q, "stale lead") {
		t.Fatal("benchmark flags a stale lead")
	}
	soon := st(3, "Path of Exile 2 Fully Releases Soon - What You Need to Know", intel.Updates, 70, "official", nil)
	soon.Published = launch.Published.AddDate(0, 0, -2)
	var dropped []string
	if kept := dropSuperseded([]Story{soon, launch}, "Path of Exile 2", func(s string) { dropped = append(dropped, s) }); len(kept) != 1 || len(dropped) != 1 {
		t.Fatalf("superseded announcement kept: %v", dropped)
	}
	if kept := dropSuperseded([]Story{soon}, "Path of Exile 2", func(string) {}); len(kept) != 1 {
		t.Fatal("an announcement with no launch yet stays")
	}
}

// TestDota2NewHeroLeads (founder, 2026-12-14, Dota 2: "this isnt looking
// good for following the rule"): a new hero out while you were away leads
// above a dated roundup of fixes; Valve's post, not its trailer, is the
// story; the shouted headline reads normally.
func TestDota2NewHeroLeads(t *testing.T) {
	away := impNow.AddDate(0, 0, -7)
	fixes := st(0, "Dota 2 Update - 12/7/2026", intel.Updates, 90, "official", []intel.Fact{{Kind: "change", Text: "Midway of Madness: Cogs earned now scale by 10% for each difficulty level above Difficulty 1"}})
	fixes.Category = sources.CatPatch
	fixes.Published = away.AddDate(0, 0, 1)
	hero := st(1, "New Hero: Bex & Bogg", intel.Updates, 80, "official", nil)
	hero.Published = away.AddDate(0, 0, 3)
	if Importance(hero) != ImportanceChange || Importance(fixes) != ImportanceContent {
		t.Fatalf("importance: hero %d, fixes %d", Importance(hero), Importance(fixes))
	}
	b := Briefing{GameName: "Dota 2", AwayFrom: away, Stories: []Story{fixes, hero}, LatestPatch: &fixes}
	rows := Compose(b, impNow).CatchUp
	if len(rows) == 0 || rows[0].Text != hero.Title {
		t.Fatalf("lead: %v", rowTexts(Compose(b, impNow)))
	}
	post := sources.Item{ID: "p", Title: "NEW HERO: BEX & BOGG", Source: "Steam News", Category: sources.CatUpdate, Engagement: 10}
	trailer := sources.Item{ID: "v", Title: "New Hero - Bex & Bogg", Source: "dota2", Category: sources.CatVideo, Kind: "video", Official: true, Engagement: 900000}
	if got := intel.LeadOf([]sources.Item{trailer, post}); got.ID != "p" {
		t.Fatalf("the trailer led its story over Valve's post")
	}
	if intel.Classify(post) == intel.ComingSoon {
		t.Fatal("Valve's release post filed as coming soon")
	}
}

// TestOneEventOneRow (audit v0.86, rule 2): Tarkov's outage from four
// outlets is one row with the others as sources; WoW Forever's podcast
// episode as a video and a post is one; a caption is no story; Warframe's
// "Tau Arrives Next Week" goes once Tau is out; distinct events and
// recurring patch headlines stay apart.
func TestOneEventOneRow(t *testing.T) {
	at := func(title, src string, h int, cat sources.Category, official bool) sources.Item {
		return sources.Item{ID: title, Title: title, URL: "https://x/" + url.PathEscape(title), Source: src, Category: cat, Official: official, Published: impNow.Add(-time.Duration(h) * time.Hour)}
	}
	build := func(game string, items ...sources.Item) Briefing {
		return Build(Input{GameName: game, Items: items, Settings: store.DefaultSettings(), Now: impNow, CachedAt: impNow})
	}
	titles := func(b Briefing) []string {
		var out []string
		for _, s := range b.Stories {
			out = append(out, s.Title)
		}
		return out
	}
	b := build("Escape from Tarkov",
		at("Escape from Tarkov servers down 'indefinitely' as unscheduled maintenance lasts over 12 hours", "PC Gamer", 3, sources.CatMaintenance, false),
		at("Escape from Tarkov goes offline \"indefinitely,\" devs promise \"compensation\" for downtime in the FPS", "GamesRadar+", 4, sources.CatMaintenance, false),
		at("Escape From Tarkov Has Been Offline For Almost A Day, With Downtime 'Extended Indefinitely'", "Kotaku", 5, sources.CatMaintenance, false),
		at("Escape from Tarkov still unplayable as sudden maintenance \"extended indefinitely\"", "Eurogamer", 6, sources.CatMaintenance, false),
		at("Escape from Tarkov x Gray Zone Warfare bundle!", "Steam News", 8, sources.CatNews, true))
	if len(b.Stories) != 2 {
		t.Fatalf("Tarkov: %q", titles(b))
	}
	for _, s := range b.Stories {
		if strings.Contains(s.Title, "indefinitely") && len(s.Sources) < 4 {
			t.Fatalf("the outage lost its sources: %v", s.Sources)
		}
	}
	w := build("WoW Forever",
		at("Watch the WoW: Forever Podcast – Design Philosophy and More", "Blizzard", 30, sources.CatNews, true),
		at("The WoW: Forever design philosophy episode is live!", "World of Warcraft", 33, sources.CatVideo, true),
		at("Ditto, we were thinking about playing WoW: Forever while writing this caption 🧠", "World of Warcraft", 31, sources.CatVideo, true),
		at("Watch the WoW: Forever Podcast – Get Ready for Raiding", "Blizzard", 100, sources.CatNews, true))
	if len(w.Stories) != 2 {
		t.Fatalf("WoW Forever podcast: %q", titles(w))
	}
	f := build("Warframe",
		at("Warframe: Tau - Free Update Available Now", "Steam News", 100, sources.CatUpdate, true),
		at("Warframe: Tau Arrives Next Week", "Steam News", 220, sources.CatNews, true),
		at("Tau Bundles Available Now", "Steam News", 10, sources.CatNews, true))
	if len(f.Stories) != 2 {
		t.Fatalf("Warframe: %q", titles(f))
	}
	c := build("Call of Duty",
		at("Black Ops 7 and Warzone patch notes: SMG nerfs and AR buffs", "Call of Duty", 1, sources.CatPatch, true),
		at("Double XP weekend is live across Black Ops 7 and Warzone", "Call of Duty", 2, sources.CatEvent, true))
	if len(c.Stories) != 2 {
		t.Fatalf("distinct CoD news merged: %q", titles(c))
	}
}

// TestNoPlayerCountBrags (audit v0.86 AH1): Path of Exile 2's catch-up
// leads with GGG's 1.0 post, not "Sees Nearly a Million Players Online";
// player-count brags are nowhere; a queue story stays.
func TestNoPlayerCountBrags(t *testing.T) {
	mk := func(title, src string, h int, official bool) sources.Item {
		return sources.Item{ID: title, Title: title, URL: "https://x/" + url.PathEscape(title), Source: src, Category: sources.CatNews, Official: official, Published: impNow.Add(-time.Duration(h) * time.Hour)}
	}
	b := Build(Input{GameName: "Path of Exile 2", Settings: store.DefaultSettings(), Now: impNow, CachedAt: impNow, Items: []sources.Item{
		mk("Path of Exile 2 Sees Nearly a Million Players Online After 1.0 Launch", "Polygon", 2, false),
		mk("958,000 Concurrent Players!", "Steam News", 20, true),
		mk("Path of Exile 2's 1.0 release crushes player count records, reaches Steam's most-played podium", "Destructoid", 40, false),
		mk("Path of Exile 2 1.0 Full Release is Here!", "Steam News", 50, true),
		mk("Path of Exile 2 login queues: servers at capacity for the 1.0 launch", "Steam News", 30, true),
	}})
	for _, s := range b.Stories {
		if strings.Contains(s.Title, "Million Players") || strings.Contains(s.Title, "958,000") || strings.Contains(s.Title, "player count") {
			t.Fatalf("a player-count brag is shown: %q", s.Title)
		}
	}
	if len(b.Stories) != 2 {
		t.Fatalf("stories: %d", len(b.Stories))
	}
}
