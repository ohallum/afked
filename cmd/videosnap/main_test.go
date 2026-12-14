package main

import "testing"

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
