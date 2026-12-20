package main

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

// TestVideoTitlesUseNicknames: the first YouTube run found nothing for 11
// games because creators write "CS2", "FFXIV", "Rainbow Six Siege" or
// "Dark Souls 3", not the store name.
func TestVideoTitlesUseNicknames(t *testing.T) {
	cases := []struct {
		name    string
		aliases []string
		title   string
		want    bool
	}{
		{"Counter-Strike 2", []string{"CS2"}, "CS2 Major recap", true},
		{"Tom Clancy's Rainbow Six Siege", nil, "Rainbow Six Siege Y11 tier list", true},
		{"FINAL FANTASY XIV Online", []string{"FFXIV"}, "FFXIV 7.4 patch notes", true},
		{"DARK SOULS III", nil, "Dark Souls 3 SL1 run", true},
		{"Ghost of Tsushima DIRECTOR'S CUT", nil, "Ghost of Tsushima Legends", true},
		{"Team Fortress 2", []string{"TF2"}, "STF2X music video", false},
		{"Path of Exile 2", nil, "Path of Exile 1 league", false},
	}
	for _, c := range cases {
		if got := titleNames(c.title, matchTerms(c.name, c.aliases)); got != c.want {
			t.Errorf("%q in %q: got %v", c.name, c.title, got)
		}
	}
}

// TestWatchRules: content plan 2026-12-14 S2. No Shorts, no doom or
// clickbait, one official video at most, ranked by views.
func TestWatchRules(t *testing.T) {
	if isoSeconds("PT1H2M3S") != 3723 || isoSeconds("PT45S") != 45 {
		t.Fatal("durations")
	}
	key = ""
	got := finish([]sources.TopVideo{
		{ID: "a", Title: "Is CS2 Dying?", Channel: "X", Views: 900},
		{ID: "b", Title: "New killer tier list", Channel: "Otzdarva", Views: 500, Seconds: 900},
		{ID: "c", Title: "Short clip", Channel: "Y", Views: 800, Seconds: 30},
		{ID: "d", Title: "Official trailer", Channel: "Dead by Daylight", Views: 700, Official: true},
		{ID: "e", Title: "Official teaser", Channel: "Dead by Daylight", Views: 600, Official: true},
		{ID: "b", Title: "New killer tier list", Channel: "Otzdarva", Views: 500},
	})
	var ids []string
	for _, v := range got {
		ids = append(ids, v.ID)
	}
	if strings.Join(ids, ",") != "d,b" {
		t.Fatalf("kept %v, want d,b", ids)
	}
	if independent(got) != 1 {
		t.Fatalf("independent creators: %d", independent(got))
	}
}

// QA v0.94.3: Watch must reach 8+ on every game; Call of Duty needs its
// own searches per title (BO7, MW4, Warzone); GTA V searches as players
// do ("gta online"); every game ends on a plain widening search.
func TestQueriesWidenAndSplitTitles(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	cod := queries(cat, cat.LookupKey("steam-1938090"))
	var titles int
	for _, q := range cod {
		if strings.HasPrefix(q.Q, "Black Ops 7 ") || strings.HasPrefix(q.Q, "Warzone ") || strings.HasPrefix(q.Q, "Modern Warfare 4 ") {
			titles++
		}
	}
	if titles < 3 {
		t.Errorf("CoD queries %+v: want one per title", cod)
	}
	gta := queries(cat, cat.LookupKey("steam-271590"))
	if !strings.HasPrefix(gta[0].Q, "gta") || gta[len(gta)-1].Order != "relevance" {
		t.Errorf("GTA V queries %+v", gta)
	}
	if WatchKeep < 2*WatchMin {
		t.Errorf("keep %d: curation must still leave %d", WatchKeep, WatchMin)
	}
}

// QA v0.94.3: the 4-hourly creators pass replaced a game's searched videos
// with its creators' only (GTA V, Battlefield 6, Diablo III, Rust at 0 by
// the afternoon). Current searched videos carry over.
func TestSearchedVideosSurviveTheCreatorsPass(t *testing.T) {
	now := time.Now()
	since := now.AddDate(0, 0, -14)
	set := sources.TopVideoSet{Videos: []sources.TopVideo{
		{ID: "a", Via: "search", Published: now.Add(-48 * time.Hour)},
		{ID: "b", Via: "search", Published: now.AddDate(0, 0, -20)},
		{ID: "c", Via: "creator", Published: now.Add(-24 * time.Hour)},
	}}
	got := searchedStill(set, since)
	if len(got) != 1 || got[0].ID != "a" {
		t.Errorf("kept %+v, want the current searched video only", got)
	}
}

// QA v0.94.4 job run: "World of Warcraft" searches returned WoW Forever
// videos and "pubg" PUBG Mobile ones; the app rightly listed none. A
// search steers off the game's siblings with the app's own lists.
func TestSearchesSteerOffSiblings(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string][]string{
		"bnet-wow":         {"-forever", "-classic"},
		"bnet-wow@forever": {"-classic"},
		"steam-578080":     {"-mobile", "-bgmi"},
		"steam-252490":     {"-laravel", "-php"},
	} {
		n := negatives(cat, cat.LookupKey(key), key)
		for _, w := range want {
			if !strings.Contains(n+" ", " "+w+" ") {
				t.Errorf("%s: %q lacks %s", key, n, w)
			}
		}
		for _, bad := range []string{"-the", "-war", "-of"} {
			if strings.Contains(n+" ", " "+bad+" ") {
				t.Errorf("%s: %q excludes %s", key, n, bad)
			}
		}
	}
}

// QA v0.94.5: GTA V's search found Bangla kids' cartoons and Rust's found
// programming videos. The second search uses the game's own words.
func TestSecondSearchUsesTheGamesOwnWords(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"steam-271590", "steam-3932890"} {
		qs := queries(cat, cat.LookupKey(key))
		if len(qs) < 2 || !strings.Contains(qs[1].Q, "|") || !strings.Contains(qs[1].Q, cat.ProfileForKey(key).Terms[0]) {
			t.Errorf("%s: second search %+v", key, qs)
		}
	}
}

// Founder, 2026-12-18: a second key (YT_API_KEY_2, its own free project).
// When the first is out of quota the same request goes out on the second;
// a wrong key or a bad request is not retried, and nothing passes the last.
func TestSecondKeyTakesOverOnQuota(t *testing.T) {
	keys = keysFrom("AAA", " ", "BBB", "AAA")
	key = keys[0]
	defer func() { keys, key = nil, "" }()
	if len(keys) != 2 {
		t.Fatalf("keys %v", keys)
	}
	quota := `{"error":{"errors":[{"reason":"quotaExceeded"}]}}`
	if _, ok := nextKey("https://x/search?q=a&key=AAA", 400, quota); ok {
		t.Error("a 400 moved to the next key")
	}
	if _, ok := nextKey("https://x/search?q=a&key=AAA", 403, `{"reason":"forbidden"}`); ok {
		t.Error("a 403 that is not quota moved to the next key")
	}
	keys, key = []string{"AAA", "BBB"}, "AAA"
	if u, ok := nextKey("https://x/search?q=a&key=AAA", 429, `{"error":{"code":429}}`); !ok || u != "https://x/search?q=a&key=BBB" {
		t.Fatalf("a 429 on key 1 didn't move to key 2: %q %v", u, ok)
	}
	keys, key = []string{"AAA", "BBB"}, "AAA"
	u, ok := nextKey("https://x/search?q=a&key=AAA", 403, quota)
	if !ok || u != "https://x/search?q=a&key=BBB" || key != "BBB" {
		t.Fatalf("quota on key 1: %q %v key=%s", u, ok, key)
	}
	if _, ok := nextKey(u, 403, quota); ok {
		t.Error("moved past the last key")
	}
}

// QA v0.94.6/v0.94.7: Pestily, listed for Escape from Tarkov, now posts
// Path of Exile 2 builds; they filled Tarkov's Watch. A video naming
// another game leaves; a channel whose uploads mostly do has moved on, and
// its unnamed videos ("MOVED TO HC TRADE") leave too. A Tarkov video stays.
func TestDedicatedChannelThatMovedOn(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	g := cat.LookupKey("steam-3932890")
	terms := matchTerms(g.Name, append(append([]string{}, g.Aliases...), g.Search...))
	up := func(title, desc string) upload {
		return upload{TopVideo: sources.TopVideo{Title: title}, desc: desc}
	}
	ups := []upload{
		up("[HCSSF] 1.0 IN 1 HR! TRYING SORC VARASHTA HYBRID BUILD (fully experimental)", "Path of Exile 2 hardcore SSF league start"),
		up("[HC] MOST FUN ETHICAL BUILD IVE EVER PLAYED POE2", ""),
		up("[HC] MOVED TO HC TRADE TO HAVE FUN WITH BUILDS | WAS RANK 50 TWICE IN HCSSF | !rip", "twitch.tv/pestily"),
		up("Tarkov Season 2 wipe: what to do first", ""),
	}
	if otherGame(cat, g, ups[1].Title, "") != "Path of Exile 2" {
		t.Errorf("POE2 in a title: %q", otherGame(cat, g, ups[1].Title, ""))
	}
	if !movedOn(cat, g, ups, terms) {
		t.Error("a channel posting Path of Exile 2 is still read as Tarkov's")
	}
	if movedOn(cat, g, ups[3:], terms) {
		t.Error("a Tarkov channel read as moved on")
	}
	// The real feed (2026-12-18): every upload carries the same "Bosses Of
	// Tarkov … #tarkov #eft" description, so the description can't name
	// the game once a title names another.
	stockDesc := "NEW DMCA FREE MUSIC AVAILABLE! - Bosses Of Tarkov - Maps Of Tarkov #tarkov #eft #escapefromtarkov"
	real := []upload{up("RANK 91 | DIED @ RANK 50 | 1.0 IS HERE! TRYING SORC VARASHTA HYBRID BUILD", stockDesc),
		up("MOVED TO HC TRADE TO HAVE FUN WITH BUILDS", stockDesc), up("[HC] MOST FUN ETHICAL BUILD IVE EVER PLAYED POE2", ""), up("CHECKING OUT THE NEW TARKOV PATCH!", stockDesc)}
	if !postsOtherGames(cat, g, real, terms) || !repeatedDescs(real)[stockDesc] {
		t.Error("Pestily's feed isn't read as posting another game with a stock description")
	}
	if postsOtherGames(cat, g, real[3:], terms) {
		t.Error("a Tarkov title read as another game")
	}
	// A WoW channel whose titles don't say WoW isn't moved on.
	wow := cat.LookupKey("bnet-wow")
	if wow != nil && movedOn(cat, wow, []upload{up("The BEST gold farm right now", ""), up("Mythic+ tier list", "")}, matchTerms(wow.Name, wow.Aliases)) {
		t.Error("WoW channel read as moved on")
	}
	// Path of Exile 2 doesn't count Path of Exile as another game.
	if o := otherGame(cat, cat.LookupKey("ggg-poe2"), "Path of Exile 2 league start", ""); o != "" {
		t.Errorf("PoE2 video names another game: %q", o)
	}
}

// QA v0.94.7-RC6: the developer's own channel is read too. A channel only
// one game lists may leave the game's name out; @Warcraft (WoW and WoW
// Classic) and @Halo are shared, so their videos have to name the game.
func TestOfficialChannelsShared(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for h, want := range map[string]int{"@dota2": 1, "@Warcraft": 2, "@halo": 2, "@nobody-lists-this": 0} {
		if got := officialFor(cat, h); got != want {
			t.Errorf("%s listed by %d games, want %d", h, got, want)
		}
	}
}

// Replay v0.94.8: Call of Duty creators who also posted GTA 6 lost their
// "MODERN WARFARE 4 …" and DMZ videos; "Solo vs Squad" read as Squad.
func TestCreatorTermsKeepTheGamesModes(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	g := cat.LookupKey("steam-1938090")
	ct := creatorTerms(cat, g, matchTerms(g.Name, g.Aliases))
	for _, title := range []string{"MODERN WARFARE 4 New UPDATE PATCH NOTES!", "WARZONE: New META UPDATE Explained!"} {
		if !titleNames(title, ct) {
			t.Errorf("%q doesn't name Call of Duty", title)
		}
	}
	if o := otherGame(cat, g, "#1 Solo vs Squad Player - BEST MnK POV", ""); o != "" {
		t.Errorf("Squad read as another game: %q", o)
	}
	if o := otherGame(cat, g, "GTA 6 LIBERTY CITY UPDATE...", ""); o == "" {
		t.Error("GTA 6 not read as another game")
	}
}

// Job draft v0.94.8: Diablo III's creators' Diablo 4 and Path of Exile 2
// videos, and @Diablo's Diablo IV trailer, replaced its Diablo 3 videos.
// A title naming another game, not this one, leaves; "Modern Warfare 4"
// names Call of Duty itself.
func TestTitleNamingAnotherGameLeaves(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	d3 := cat.LookupKey("bnet-diablo3")
	terms := matchTerms(d3.Name, append(append([]string{}, d3.Aliases...), d3.Search...))
	for _, title := range []string{"Diablo 4 Season 16 Ultimate Guide", "Path of Exile 2 Patch Notes!", "Diablo IV: Season of Tyrael's Gambit"} {
		if otherGame(cat, d3, title, "") == "" || titleNames(title, terms) {
			t.Errorf("%q stays on Diablo III", title)
		}
	}
	if titleNames("Season 40 DMO Magic Missile GR150 - Diablo 3", terms) == false {
		t.Error("a Diablo 3 title doesn't name Diablo III")
	}
	cod := cat.LookupKey("steam-1938090")
	if o := otherGame(cat, cod, "MODERN WARFARE 4 New UPDATE & More CONTENT REMOVED", ""); o != "" {
		t.Errorf("MW4 read as another game than Call of Duty: %q", o)
	}
}

// QA, 2026-12-19: QA's Top-30 thin games are searched first, the six QA
// named before the rest; every other game after them.
func TestQATop30SearchedFirst(t *testing.T) {
	if qaRank("steam-578080") != 0 || qaRank("steam-230410") != 0 || qaRank("epic-fortnite") != 1 || qaRank("steam-2001120") != 2 {
		t.Errorf("ranks: PUBG %d, Warframe %d, Fortnite %d, Split Fiction %d", qaRank("steam-578080"), qaRank("steam-230410"), qaRank("epic-fortnite"), qaRank("steam-2001120"))
	}
	if len(qaTop30) != 29 {
		t.Errorf("%d games (Top-30 minus Oblivion's N/A... keep the list as QA scores it)", len(qaTop30))
	}
}

// QA v0.94.8-RC3: GTA V's Watch stayed at 5 while a channel listed for it
// posted GTA 6 walkthroughs ("GTA 6 Mission #88 - Sunset") that took 10 of
// its 16 kept videos. A title is about the game its longest name names.
func TestTitleAboutByItsLongestName(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	terms := func(k string) (*catalog.Game, []string) {
		g := cat.LookupKey(k)
		return g, creatorTerms(cat, g, matchTerms(g.Name, append(append([]string{}, g.Aliases...), g.Search...)))
	}
	gta5, t5 := terms("steam-271590")
	for title, want := range map[string]bool{
		"GTA 6 Mission #88 - Sunset (Chapter 4) [Full Walkthrough - PS5 4K]": true,
		"GTA 6 TRAIN VS GTA 5 VS TEARDOWN - WHICH IS BEST":                   false,
		"There's a NEW Prison in GTA 5!":                                     false,
		"GTA Online Weekly Update - December 9th":                            false,
	} {
		if got := aboutOther(cat, gta5, title, t5); got != want {
			t.Errorf("GTA V, %q: about another game %v, want %v", title, got, want)
		}
	}
	poe2, tp2 := terms("ggg-poe2")
	if aboutOther(cat, poe2, "Path of Exile 2 league start build", tp2) {
		t.Error("a Path of Exile 2 title read as another game on Path of Exile 2")
	}
	d3, td3 := terms("bnet-diablo3")
	if !aboutOther(cat, d3, "Diablo 4 Season 16 Ultimate Guide", td3) || aboutOther(cat, d3, "Season 40 DMO Magic Missile GR150 - Diablo 3", td3) {
		t.Error("Diablo III: Diablo 4 kept or Diablo 3 dropped")
	}
	cod, tc := terms("steam-1938090")
	if aboutOther(cat, cod, "#1 Solo vs Squad Player - BEST MnK POV", tc) || aboutOther(cat, cod, "MODERN WARFARE 4 New UPDATE", tc) {
		t.Error("Call of Duty: Squad or MW4 read as another game")
	}
}
