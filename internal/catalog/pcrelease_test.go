package catalog

import (
	"strings"
	"testing"
)

// R27 (QA 2026-12-28, v0.95.0): searching "grand theft auto v" listed
// Grand Theft Auto VI (PS5 and Xbox only) as a game to open. The rule runs
// on the whole catalog, so a future console-first title can't slip in.
func TestR27PlayablePCCatalogHoldsOnlyGamesOutOnPC(t *testing.T) {
	cat, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range cat.PCProblems() {
		t.Error(p)
	}
	gta6 := cat.LookupKey("rockstar-gta6")
	if gta6 == nil || gta6.OnPC() {
		t.Fatal("Grand Theft Auto VI must stay in the catalog (so its news is recognized as another game's) and be marked unreleased on PC")
	}
	for _, g := range cat.Playable() {
		if !g.OnPC() {
			t.Errorf("Playable() returned %s, which is not out on PC", g.ID)
		}
	}
	if len(cat.Playable()) != len(cat.Games)-1 {
		t.Errorf("Playable() = %d games, want %d (all but GTA VI)", len(cat.Playable()), len(cat.Games)-1)
	}
}

// Any future console-first title trips the same rule until it is marked,
// and marking it drops it from Playable().
func TestR27RuleCatchesAnyUnreleasedTitle(t *testing.T) {
	cat, err := Parse([]byte(`{"games":[
		{"id":"x-console","name":"Future Game","blurb":"Coming to PS5 and Xbox Series"},
		{"id":"x-pc","name":"Out Now","exe":["outnow.exe"],"blurb":"Also on PS5"},
		{"id":"x-pcnamed","name":"Ported","exe":["ported.exe"],"blurb":"From PS5 to PC"},
		{"id":"x-marked","name":"Later Game","pc":"unreleased"},
		{"id":"x-bad","name":"Wrong Mark","exe":["wrong.exe"],"pc":"unreleased"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, p := range cat.PCProblems() {
		count[strings.SplitN(p, " ", 2)[0]]++
	}
	// x-console: undetectable and a console-only blurb; x-pc: console-only
	// blurb; x-bad: marked unreleased but has a PC exe.
	if count["x-console"] != 2 || count["x-pc"] != 1 || count["x-bad"] != 1 || count["x-pcnamed"] != 0 || count["x-marked"] != 0 {
		t.Errorf("PCProblems = %q", cat.PCProblems())
	}
	var ids []string
	for _, p := range cat.Playable() {
		ids = append(ids, p.ID)
	}
	if len(ids) != 3 || ids[0] != "x-console" || ids[1] != "x-pc" || ids[2] != "x-pcnamed" {
		t.Fatalf("Playable() = %v, want the three not marked unreleased", ids)
	}
}
