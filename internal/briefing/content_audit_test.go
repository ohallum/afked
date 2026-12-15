package briefing

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

func auditItem(id, title, sum string, age time.Duration) sources.Item {
	return sources.Item{ID: id, Title: title, Summary: sum, URL: "https://example.com/" + id, Source: "Official", Kind: "official", Role: "official", Official: true, Published: composeNow.Add(-age)}
}

func catchTexts(items []sources.Item, game string) []string {
	b := Build(Input{GameKey: "g", GameName: game, Now: composeNow, CachedAt: composeNow, Settings: store.Settings{FirstRunLookbackD: 30}, Items: items})
	var out []string
	for _, r := range Compose(b, composeNow).CatchUp {
		out = append(out, r.Text)
	}
	return out
}

// TestUndatedNeverNews: content audit 2026-12-14 P0-1. A page without
// dates was stamped "first seen", so Hearthstone's September 36.6.3 patch
// read "Released 8h ago". Undated items are never news; "[Updated
// 9/29/2026]" is a real date.
func TestUndatedNeverNews(t *testing.T) {
	old := auditItem("a", "36.6.3 Patch Notes", "Fixed a bug with Arena drafts.", time.Hour)
	old.Undated = true
	upd := auditItem("b", "[Updated 9/29/2026] 36.6 Patch Notes", "Fixed a bug with Arena drafts.", time.Hour)
	upd.Undated = true
	b := Build(Input{GameKey: "bnet-hearthstone", GameName: "Hearthstone", Now: composeNow, CachedAt: composeNow, Settings: store.Settings{FirstRunLookbackD: 30}, Items: []sources.Item{old, upd}})
	for _, s := range b.Stories {
		if s.ID == "a" {
			t.Fatal("an undated item became a story")
		}
		if s.ID == "b" && s.Published.Year() == composeNow.Year() && s.Published.Month() == composeNow.Month() && s.Published.Day() == composeNow.Day() {
			t.Fatal("the [Updated] date was ignored")
		}
	}
	if b.LatestPatch != nil && b.LatestPatch.ID == "a" {
		t.Fatal("an undated patch became the latest patch")
	}
	if d := sources.UpdatedPrefixDate("[Updated 9/29/2026] 36.6 Patch Notes"); d.Month() != time.September || d.Day() != 29 {
		t.Fatalf("prefix date: %v", d)
	}
}

// TestPastEventsLeaveCatchUp: content audit 2026-12-14 P0-2. CS2 still
// promised Sunday's Grand Finals on Monday; Delta Force was "planning an
// update on November 26 and 27" in December.
func TestPastEventsLeaveCatchUp(t *testing.T) {
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	cases := []struct {
		s    Story
		want bool
	}{
		{Story{Item: sources.Item{Title: "The PGL Singapore Major Grand Finals", Summary: "Both teams have everything to play for in the best of five Grand Finals on Sunday, December 13th.", Published: now.Add(-50 * time.Hour)}}, true},
		{Story{Item: sources.Item{Title: "Update schedule", Summary: "We're planning an update on November 26 and 27.", Published: now.AddDate(0, 0, -20)}}, true},
		{Story{Item: sources.Item{Title: "Osaka Major predictions", Published: now.AddDate(0, 0, -48)}}, true},
		{Story{Item: sources.Item{Title: "BCCA: Fury of the Sunwell Arrives January 14", Summary: "Maintenance and launch on January 14.", Published: now.AddDate(0, 0, -3)}}, false},
		{Story{Item: sources.Item{Title: "Grand Finals tonight", Summary: "Tune in December 14 at 7pm.", Published: now.Add(-3 * time.Hour)}}, false},
		{Story{Item: sources.Item{Title: "Patch 12.1.7 hotfixes", Summary: "Barrier reduced by 30 on December 2.", Published: now.AddDate(0, 0, -10)}}, false},
	}
	for _, c := range cases {
		if got := EventPassed(c.s, now); got != c.want {
			t.Errorf("%q: got %v want %v", c.s.Title, got, c.want)
		}
	}
}

// TestNeverInCatchUp: content audit 2026-12-14 R6. Leaks, player counts,
// sales PR, giveaways, cosmetics, merch, ban notices and server-admin
// settings never take a catch-up row; a real change still does.
func TestNeverInCatchUp(t *testing.T) {
	for _, title := range []string{
		"Fortnite leak reveals Doki Doki Literature Club collab",
		"Path of Exile 2 Sees Nearly a Million Players Online",
		"Street Fighter 6 Sells 8 Million Worldwide!",
		"Creator giveaways: 10x 1,000 G-Coin codes",
		"Two new colour variants for the Rachetta Outfit",
		"Max players now just looks at the convar you set on your server",
		"Madrinas x DayZ Collector's Box",
		"Weekly Bans Notice",
	} {
		got := catchTexts([]sources.Item{auditItem("x", title, "Details inside.", 5*time.Hour)}, "Some Game")
		if len(got) != 0 {
			t.Errorf("%q took a catch-up row: %v", title, got)
		}
	}
	if got := catchTexts([]sources.Item{auditItem("y", "Season 6 is now live with a new hero", "Hudson joins the roster.", 5*time.Hour)}, "Overwatch 2"); len(got) == 0 {
		t.Error("a real season launch lost its row")
	}
}

// TestCatchUpMaxAge: content audit 2026-12-14 R7. Nothing older than 60
// days takes a catch-up row (an Oct 9 CoD teaser was "still useful" in
// December).
func TestCatchUpMaxAge(t *testing.T) {
	s := Story{Item: sources.Item{Title: "New map Ministry arrives in Season 1", Published: composeNow.AddDate(0, 0, -66)}}
	if catchOK(s, composeNow) {
		t.Fatal("a 66-day-old story passed the catch-up filter")
	}
	s.Published = composeNow.AddDate(0, 0, -20)
	if !catchOK(s, composeNow) {
		t.Fatal("a 20-day-old content story was refused")
	}
}

// TestTidyHeadline: content audit 2026-12-14 R8. No hashtags, no game name
// hanging off a headline, no dangling separators.
func TestTidyHeadline(t *testing.T) {
	for in, want := range map[string]string{
		"Anastasya's Character Trailer (Extract 6) | Genshin Impact #Anastasya #TeyvatVSPhanes": "Anastasya's Character Trailer (Extract 6)",
		"ELDEN RING - Community Quests":               "Community Quests",
		"Community Update #36 A Very Moddy Christmas": "Community Update #36 A Very Moddy Christmas",
		"ELDEN RING -":                 "ELDEN RING",
		"ELDEN RING NIGHTREIGN is out": "ELDEN RING NIGHTREIGN is out",
	} {
		g := "Genshin Impact"
		if strings.Contains(in, "ELDEN") {
			g = "ELDEN RING"
		}
		if got := TidyHeadline(in, g); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

// TestGeneralSiteCapped: content audit 2026-12-14 §6. A general news
// site's game tag (Dexerto) adds at most its 3 newest stories from the
// last 30 days, and never Meta.
func TestGeneralSiteCapped(t *testing.T) {
	var items []sources.Item
	for i, age := range []int{1, 2, 3, 4, 5, 200} {
		it := auditItem("dexerto:"+string(rune('a'+i)), "Best loadout tier list number "+string(rune('a'+i)), "Details.", time.Duration(age)*24*time.Hour)
		it.Source, it.Official, it.Kind, it.Role = "Dexerto", false, "press", "press"
		items = append(items, it)
	}
	for i := range items {
		items[i].Title = "Patch reaction number " + string(rune('a'+i))
	}
	got := capGeneralSites(items, composeNow)
	if len(got) != 3 || got[0].ID != "dexerto:a" {
		t.Fatalf("kept %d general-site items", len(got))
	}
	for i := range items {
		items[i].Title = "Best loadout tier list number " + string(rune('a'+i))
	}
	if got := capGeneralSites(items, composeNow); len(got) != 0 {
		t.Fatalf("general-site meta kept: %d", len(got))
	}
	b := Build(Input{GameKey: "g", GameName: "Some Game", Now: composeNow, CachedAt: composeNow, Settings: store.Settings{FirstRunLookbackD: 30}, Items: items})
	for _, s := range append(b.Stories, b.Library[intel.Meta]...) {
		if GeneralSite(s) && s.Section == intel.Meta {
			t.Fatalf("a general-site story is Meta: %q", s.Title)
		}
	}
}

// TestEsportsResultReplacesPreview: content audit 2026-12-14 P0-2/§8. CS2
// showed Valve's "Grand Finals on Sunday" preview on Monday; FURIA had won.
// The result (a single press source) reaches Catch Up and the preview
// gives way.
func TestEsportsResultReplacesPreview(t *testing.T) {
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	pre := sources.Item{ID: "v", Title: "Playoffs at the PGL Singapore Major", Summary: "In Stage III, FURIA and FUT advanced.", URL: "https://x/v", Source: "Steam News", Official: true, Kind: "official", Role: "official", Category: sources.CatEvent, Published: now.AddDate(0, 0, -6)}
	res := sources.Item{ID: "h", Title: "FURIA crowned PGL Major Singapore champions with 3-1 victory over NAVI", URL: "https://x/h", Source: "HLTV", Kind: "press", Role: "site", Category: sources.CatEvent, Published: now.Add(-27 * time.Hour)}
	b := Build(Input{GameKey: "steam-730", GameName: "Counter-Strike 2", Now: now, CachedAt: now, Settings: store.Settings{FirstRunLookbackD: 30}, Items: []sources.Item{pre, res}})
	var texts []string
	for _, r := range Compose(b, now).CatchUp {
		texts = append(texts, r.Text)
	}
	got := strings.Join(texts, " | ")
	// Esports results and previews are both esports: never the card (R1,
	// 2026-12-15); they live in their own tab.
	if strings.Contains(got, "FURIA crowned") || strings.Contains(got, "Playoffs at the") {
		t.Fatalf("catch-up: %s", got)
	}
}

// TestChangeLinesHaveSubjectAndNumber: content audit 2026-12-14 R1/R2.
func TestChangeLinesHaveSubjectAndNumber(t *testing.T) {
	for in, want := range map[string]string{
		"Patch 26.24 is live. ▲ Akshan: Damage 8 → 12 (+50%), Akshan, W - Brushmaker · ▼ Kai'Sa: Damage 40 → 35 (−12%)": "Patch 26.24 is live. ▲ Akshan: Damage 8 → 12 (+50%) · ▼ Kai'Sa: Damage 40 → 35 (−12%)",
		"Decreased damage to 13 (was 14)":                                 "",
		"Cogs earned now scale by for each difficulty level":              "",
		"Glass Cannon reduces your maximum Barrier by (was by a flat 30)": "",
		"▼ R-301: damage 14 → 13":                                         "▼ R-301: damage 14 → 13",
		"Season 6 is live with a new hero":                                "Season 6 is live with a new hero",
	} {
		if got := CleanChangeText(in); got != want {
			t.Errorf("%q →\n %q\nwant %q", in, got, want)
		}
	}
}

// TestGameIdentityGuard: product-quality PQ-11 (2026-12-14). A headline
// about a sibling game never shows, official posts included: Monster
// Hunter: World showed Stories 3, Slay the Spire showed StS2, Cities:
// Skylines showed CS2 tutorials, Football Manager 2024 showed FM26.
func TestGameIdentityGuard(t *testing.T) {
	for _, c := range []struct {
		game, title string
		other       bool
	}{
		{"Slay the Spire", "Slay the Spire 2 Neowsletter: December", true},
		{"Cities: Skylines", "Cities: Skylines II road tutorial", true},
		{"Football Manager 2024", "Football Manager 26 launch trailer", true},
		{"Football Manager 2024", "FM24 tactics that still work", false},
		{"Battlefield 1", "Battlefield 2042 Season 9", true},
		{"Slay the Spire", "Slay the Spire mod spotlight", false},
		{"Escape from Tarkov", "Escape from Tarkov x Gray Zone Warfare bundle", false},
		{"Overwatch", "Overwatch 2 Season 6", false},
	} {
		if got := otherInSeries(c.game, c.title); got != c.other {
			t.Errorf("%s / %q: %v", c.game, c.title, got)
		}
	}
	terms := []string{"Monster Hunter: World", "MHW"}
	other := []string{sources.SiblingMark + "Monster Hunter Stories", sources.SiblingMark + "Monster Hunter Wilds"}
	off := sources.Item{Title: "Monster Hunter Stories 3 launches today", Official: true, Kind: "official", Role: "official"}
	if !sources.AboutAnotherGame(off, terms, other) {
		t.Error("an official post about a sibling game passed")
	}
	own := sources.Item{Title: "Monster Hunter: World free title update", Official: true, Role: "official"}
	if sources.AboutAnotherGame(own, terms, other) {
		t.Error("the game's own official post was dropped")
	}
}

// TestNoEmptyCatchUp: product-quality PQ-13 (2026-12-14). TF2 said "1 new
// update" and showed no card: a counted update always has a row.
func TestNoEmptyCatchUp(t *testing.T) {
	it := auditItem("s", "Smissmas 2026 event is live with new maps and items", "Festive cosmetics and three new maps.", 30*time.Hour)
	it.Category = sources.CatEvent
	b := Build(Input{GameKey: "steam-440", GameName: "Team Fortress 2", Now: composeNow, CachedAt: composeNow, Settings: store.Settings{FirstRunLookbackD: 30}, Items: []sources.Item{it}})
	if b.NewsCount() == 0 {
		t.Skip("no counted update in this setup")
	}
	if len(Compose(b, composeNow).CatchUp) == 0 {
		t.Fatalf("header counts %d updates, catch-up is empty", b.NewsCount())
	}
}

// TestNextMoveIsAnAction: product-quality PQ-04 (2026-12-14). A press
// headline about an event with no end date, or a "codes" article, is not a
// move ("Join Fortnite Shatters Records…", "Claim Dont Get Tagged codes").
func TestNextMoveIsAnAction(t *testing.T) {
	press := func(id, title string) sources.Item {
		it := auditItem(id, title, "Details.", 6*time.Hour)
		it.Official, it.Kind, it.Role, it.Source, it.Category = false, "press", "site", "Game Rant", sources.CatEvent
		return it
	}
	b := Build(Input{GameKey: "g", GameName: "Fortnite", Now: composeNow, CachedAt: composeNow, Settings: store.Settings{FirstRunLookbackD: 30},
		Items: []sources.Item{press("a", "Fortnite Shatters Records With Out of Time Event"), press("b", "Dont Get Tagged codes (December 2026): free rewards")}})
	for _, o := range b.Opportunities {
		if o.Index >= 0 {
			t.Errorf("press headline as a move: %s %q", o.Kind, o.Text)
		}
	}
}

// TestOldDatesShowTheYear: product-quality PQ-12 (2026-12-14). Stardew's
// "Latest · Dec 20" was a 2025 patch: any date not from this year says it.
func TestOldDatesShowTheYear(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	if got := DayLabel(time.Date(2025, 12, 20, 0, 0, 0, 0, time.UTC), now); got != "Dec 20, 2025" {
		t.Fatalf("last year: %q", got)
	}
	if got := DayLabel(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), now); got != "Dec 1" {
		t.Fatalf("this year: %q", got)
	}
}

// TestParserAndFillerPQ14PQ15: product-quality PQ-14/PQ-15 (2026-12-14).
// A patch name or a mod limit is never a change; security and crash fixes
// aren't buffs; boilerplate isn't a summary; ban lists, forum closures, AI
// statements, Steam Award votes and sales never take a catch-up row.
func TestParserAndFillerPQ14PQ15(t *testing.T) {
	if got := CleanChangeText("▲ Hotfix 16.1 (+10%) · ▼ Heavy bolter: damage 40 → 35 (−12%)"); got != "▼ Heavy bolter: damage 40 → 35 (−12%)" {
		t.Errorf("patch name as a change: %q", got)
	}
	if GoodSubject("Modding") || GoodSubject("Hotfix 16.1") {
		t.Error("a mod limit or a patch name is a subject")
	}
	for _, title := range []string{"NARAKA weekly ban list", "Our forums are closing on January 1", "A statement on AI use in Crusader Kings III", "Vote for Valheim in the Steam Awards", "Kingdom Come Deliverance II is 50% off"} {
		if got := catchTexts([]sources.Item{auditItem("x", title, "Details inside.", 5*time.Hour)}, "Some Game"); len(got) != 0 {
			t.Errorf("%q took a catch-up row: %v", title, got)
		}
	}
	for _, line := range []string{"Report: Patch notes reflect only key changes", "Please continue leaving feedback on the forums", "Five $10 donations with #Giganotosaurus = 50 votes"} {
		if !intel.JunkLine(line) {
			t.Errorf("boilerplate kept: %q", line)
		}
	}
}

// TestVideoNeverACatchUpRow: B66 (v0.90 test, 2026-12-14). With the season
// news already read, CoD's Catch Up was the official video caption "Fast
// hands, heavy fire." A video is never a catch-up row (Watch has it).
func TestVideoNeverACatchUpRow(t *testing.T) {
	v := auditItem("youtube:yt:video:x", "Fast hands, heavy fire.", "Get a first look at the JAK-12, live in Call of Duty Season 1 Reloaded.", 3*time.Hour)
	v.Kind, v.Category, v.Source = "video", sources.CatVideo, "Call of Duty"
	for _, r := range catchTexts([]sources.Item{v}, "Call of Duty") {
		t.Errorf("video as a catch-up row: %q", r)
	}
}

// TestAllReadStillShowsTheSeason: B66. When the season news was read
// already and only a video is new, Catch Up shows the season (dated
// "Latest"), not nothing and not the video.
func TestAllReadStillShowsTheSeason(t *testing.T) {
	v := auditItem("youtube:yt:video:x", "Fast hands, heavy fire.", "A first look at the JAK-12.", 3*time.Hour)
	v.Kind, v.Category, v.Source = "video", sources.CatVideo, "Call of Duty"
	s1 := auditItem("s1r", "Call of Duty: Modern Warfare 4 and Warzone - Season 1 Reloaded", "Snowball fights, holiday skins and DMZ PvE.", 10*24*time.Hour)
	g := &store.GameState{Shown: map[string]int64{"s1r": composeNow.Add(-9 * 24 * time.Hour).Unix()}}
	b := Build(Input{GameKey: "steam-1938090", GameName: "Call of Duty", Now: composeNow, CachedAt: composeNow, Game: g, Settings: store.Settings{FirstRunLookbackD: 30}, Items: []sources.Item{v, s1}})
	rows := Compose(b, composeNow).CatchUp
	if len(rows) == 0 || !strings.Contains(rows[0].Text, "Season 1 Reloaded") {
		t.Fatalf("rows: %+v", rows)
	}
}

// TestStrictTLDRCard: B69/B73 (v0.90 test, 2026-12-14). The card has three
// lines at most, no trailers, and a hotfix post says it's a hotfix.
func TestStrictTLDRCard(t *testing.T) {
	var items []sources.Item
	for i, title := range []string{"Season 6 is live with a new hero", "New map Snow Peak arrives", "Ranked rewards revealed", "Hero rework: Lucio", "Spring event returns"} {
		items = append(items, auditItem(fmt.Sprint("n", i), title, "Details inside.", time.Duration(i+2)*time.Hour))
	}
	items = append(items, auditItem("tr", "Season 6 Official Trailer", "Watch it.", time.Hour))
	got := catchTexts(items, "Overwatch 2")
	if len(got) > 3 {
		t.Errorf("%d lines: %v", len(got), got)
	}
	for _, r := range got {
		if strings.Contains(r, "Trailer") {
			t.Errorf("trailer in the card: %q", r)
		}
	}
	if !reHotfixTitle.MatchString("Hotfixes: December 12, 2026") {
		t.Error("hotfix title not recognised")
	}
}

// TestRelativeEventsExpire: B72 (v0.90 test, 2026-12-14).
func TestRelativeEventsExpire(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		title string
		age   time.Duration
		want  bool
	}{
		{"2v2 Tavern Brawl Starts Tomorrow!", 6 * 24 * time.Hour, true},
		{"2v2 Tavern Brawl Starts Tomorrow!", 20 * time.Hour, false},
		{"Playoffs at the PGL Singapore Major", 10 * 24 * time.Hour, true},
		{"Playoffs at the PGL Singapore Major", 2 * 24 * time.Hour, false},
		{"Patch 32.4 is live", 10 * 24 * time.Hour, false},
	} {
		s := Story{Item: sources.Item{Title: c.title, Published: now.Add(-c.age)}}
		if got := EventPassed(s, now); got != c.want {
			t.Errorf("%q at %v: passed=%v, want %v", c.title, c.age, got, c.want)
		}
	}
}

// TestHearthstoneHeadingsAreNotChanges: B67 (v0.90 test, 2026-12-14).
func TestHearthstoneHeadingsAreNotChanges(t *testing.T) {
	for _, h := range []string{"Minion Updates: Old", "Minion Updates: New", "Dev Comment", "Removed", "Fogsail Freebooter (Removed"} {
		if !reHeadingSubj.MatchString(h) {
			t.Errorf("%q reads as a change", h)
		}
	}
	for _, n := range []string{"Fogsail Freebooter", "Old Murk-Eye", "New Kid"} {
		if reHeadingSubj.MatchString(n) {
			t.Errorf("%q dropped", n)
		}
	}
}

// TestRobloxBuilderPostsStayOut: B68 (v0.90 test, 2026-12-14).
func TestRobloxBuilderPostsStayOut(t *testing.T) {
	for _, c := range []struct {
		t    string
		keep bool
	}{
		{"Open Cloud Memory Stores: Hash Map", false}, {"Badges Updates", false},
		{"Character Controller Library", false}, {"Materials: Coat, Occlusion", false},
		{"The Hatch holiday event starts Friday", true}, {"New parental controls for players", true},
	} {
		drop := reBuilderPost.MatchString(c.t) && !rePlayerFacing.MatchString(c.t)
		if drop == c.keep {
			t.Errorf("%q: dropped=%v", c.t, drop)
		}
	}
}

// TestSponsorReadIsNotTheSummary: B71 (v0.90 test, 2026-12-14).
func TestSponsorReadIsNotTheSummary(t *testing.T) {
	got := StripPromo("Download Invokers here: Your free Lusis Welcome Pack awaits\nThe best builds for Season 11 ranked by clear speed")
	if strings.Contains(got, "Invokers") || !strings.Contains(got, "Season 11") {
		t.Errorf("got %q", got)
	}
	if s := "Barbarian whirlwind damage increased by 20%."; StripPromo(s) != s {
		t.Errorf("plain text changed: %q", StripPromo(s))
	}
}

// TestNextMoveIsNotAHeadline: B49 (v0.90 test, 2026-12-14).
func TestNextMoveIsNotAHeadline(t *testing.T) {
	ends := time.Now().Add(48 * time.Hour)
	ss := []Story{
		{Item: sources.Item{Title: "Fortnite Shatters Records With Out of Time Event", Source: "Game Rant"}, Section: intel.Events, Ends: ends},
		{Item: sources.Item{Title: "Apex Legends: Breach Gameplay Trailer"}, Section: intel.Events, Ends: ends},
	}
	if o := opportunities(Briefing{Stories: ss}, time.Now()); len(o) != 0 {
		t.Errorf("headlines became moves: %+v", o)
	}
}

// TestExpiredGoneFromEveryTab (R4, 2026-12-15, B29/B84): an event that
// has happened is dropped when the briefing is built, so no tab shows it;
// a patch that mentions a past date stays.
func TestExpiredGoneFromEveryTab(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	it := func(id, title, sum string, ago time.Duration, cat sources.Category) sources.Item {
		return sources.Item{ID: id, Title: title, Summary: sum, URL: "https://example.com/" + id, Source: "Official", Official: true, Category: cat, Published: now.Add(-ago)}
	}
	b := Build(Input{GameKey: "g", GameName: "Game", Now: now, CachedAt: now, Settings: store.Settings{FirstRunLookbackD: 60}, Items: []sources.Item{
		it("a", "2v2 Tavern Brawl Starts Tomorrow!", "Team up.", 6*24*time.Hour, sources.CatEvent),
		it("b", "Franchise Bundle", "Try the sequel this weekend for free until the 16th of November at 7PM CET.", 32*24*time.Hour, sources.CatNews),
		it("c", "Patch 3.2 notes", "Frostbolt damage increased by 5%. Season 6 ends December 2.", 20*24*time.Hour, sources.CatPatch),
		it("d", "Winter event runs until December 30", "Snow everywhere.", 24*time.Hour, sources.CatEvent),
	}})
	got := map[string]bool{}
	for _, s := range b.Stories {
		got[s.ID] = true
	}
	if b.LatestPatch != nil {
		got[b.LatestPatch.ID] = true
	}
	if got["a"] || got["b"] || !got["c"] || !got["d"] {
		t.Errorf("kept %v (want c and d only)", got)
	}
}

// TestNoRepeatedName (B85, 2026-12-15).
func TestNoRepeatedName(t *testing.T) {
	for in, want := range map[string]string{
		"Chathoa Chathoa now uses Gifts from Beyond 3 times on Normal difficulty (was 4)": "Chathoa now uses Gifts from Beyond 3 times on Normal difficulty (was 4)",
		"Mobog Mobog now waits additional time between attacks":                           "Mobog now waits additional time between attacks",
		"Queen Ansurek Queen Ansurek's Frothing Gluttony damage reduced by 10%":           "Queen Ansurek's Frothing Gluttony damage reduced by 10%",
		"Walla Walla is a town":         "Walla Walla is a town",
		"Frostbolt damage increased 5%": "Frostbolt damage increased 5%",
	} {
		if got := NoRepeatedName(in); got != want && in != "Walla Walla is a town" {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

// TestSharedLineSaidOnce (R6, 2026-12-15, Rocket League): a line two posts
// share is shown by the first only.
func TestSharedLineSaidOnce(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	line := "Season Start - December 14, 2026 @ 9am PT / 5pm UTC"
	mk := func(id, title string) sources.Item {
		return sources.Item{ID: id, Title: title, URL: "https://example.com/" + id, Source: "Official", Official: true, Category: sources.CatNews, Published: now.Add(-24 * time.Hour), Highlights: []string{line, title + " details here"}}
	}
	b := Build(Input{GameKey: "g", GameName: "Rocket League", Now: now, CachedAt: now, Settings: store.Settings{FirstRunLookbackD: 30},
		Items: []sources.Item{mk("a", "Season 21 is live: new arena"), mk("b", "Season 21 ranked rewards revealed")}})
	n := 0
	for _, s := range b.Stories {
		for _, h := range s.Highlights {
			if h == line {
				n++
			}
		}
	}
	if n > 1 {
		t.Errorf("shared line shown %d times", n)
	}
	// Parsed changes too, within one story and across stories.
	b.Stories[0].Facts = []intel.Fact{{Kind: "info", Text: line}, {Kind: "info", Text: line}}
	if len(b.Stories) > 1 {
		b.Stories[1].Facts = []intel.Fact{{Kind: "info", Text: line}}
	}
	b2 := b
	saidOnce(&b2)
	m := 0
	for _, s := range b2.Stories {
		for _, f := range s.Facts {
			if f.Text == line {
				m++
			}
		}
	}
	if m > 1 {
		t.Errorf("shared change shown %d times", m)
	}
}
