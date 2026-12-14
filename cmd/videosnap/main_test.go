package main

import (
	"strings"
	"testing"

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
