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
	u, ok := nextKey("https://x/search?q=a&key=AAA", 403, quota)
	if !ok || u != "https://x/search?q=a&key=BBB" || key != "BBB" {
		t.Fatalf("quota on key 1: %q %v key=%s", u, ok, key)
	}
	if _, ok := nextKey(u, 403, quota); ok {
		t.Error("moved past the last key")
	}
}
