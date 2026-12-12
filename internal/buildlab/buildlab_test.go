package buildlab

import (
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

// Codes, links and files round-trip the exact configuration; untrusted
// input is rejected (malformed, oversized, unknown tool, bad URL); notes
// never travel.
func TestShareRoundTrip(t *testing.T) {
	b := Build{Name: "MCW long range", Game: "steam-1938090", Mode: "Warzone", Tool: "loadout", Notes: "my private note",
		Config: Config{"weapon": "MCW", "att.1": "Monolithic Suppressor", "att.2": "Long Barrel", "range": "Long"},
		Source: &Source{Kind: "creator", Creator: "SomeCreator", URL: "https://example.com/post"}}
	code, err := Encode(PayloadOf(b))
	if err != nil || !strings.HasPrefix(code, CodePrefix) {
		t.Fatal(code, err)
	}
	p, err := Decode("Check this out: " + code + " gl")
	if err != nil {
		t.Fatal(err)
	}
	if p.Config.Hash(p.Tool, p.Game) != b.Config.Hash(b.Tool, b.Game) || p.Name != b.Name || p.Source.Creator != "SomeCreator" {
		t.Fatalf("code round trip: %+v", p)
	}
	link, _ := Link(PayloadOf(b))
	if p2, err := Decode(link); err != nil || p2.Mode != "Warzone" {
		t.Fatal("link round trip", err)
	}
	f, _ := FileOf(b)
	if strings.Contains(string(f), "private note") {
		t.Fatal("notes leaked into the file")
	}
	if p3, err := ReadFile(f); err != nil || p3.Config["att.2"] != "Long Barrel" {
		t.Fatal("file round trip", err)
	}
	for _, bad := range []string{"AFK1-!!!", "hello", CodePrefix + strings.Repeat("A", MaxCode)} {
		if _, err := Decode(bad); err == nil {
			t.Errorf("accepted %q", bad[:min(20, len(bad))])
		}
	}
	evil := PayloadOf(b)
	evil.Source = &Source{URL: "javascript:alert(1)"}
	if c, _ := Encode(evil); c != "" {
		if _, err := Decode(c); err == nil {
			t.Fatal("accepted a non-https source link")
		}
	}
	evil = PayloadOf(b)
	evil.Tool = "rm -rf"
	if c, _ := Encode(evil); c != "" {
		if _, err := Decode(c); err == nil {
			t.Fatal("accepted an invalid tool id")
		}
	}
	if _, err := ReadFile([]byte(`{"format":"afkedbuild","version":9,"build":{}}`)); err == nil {
		t.Fatal("accepted a newer file version")
	}
}

// The library: save, versions, duplicate, import as a new copy (never
// overwriting), favorites first, search across games, delete.
func TestLibrary(t *testing.T) {
	var l Library
	a := l.Save(Build{Name: "TTK test", Game: "steam-730", Tool: "ttk", Config: Config{"dmg": "35", "rpm": "600", "hp": "100"}}, t0)
	if a.Status != Valid {
		t.Fatalf("status %s", a.Status)
	}
	a.Config["dmg"] = "36"
	a = l.Save(a, t0.Add(time.Minute))
	if len(a.Prior) != 1 || a.Prior[0]["dmg"] != "35" {
		t.Fatal("previous version not kept")
	}
	d, ok := l.Duplicate(a.ID, t0.Add(2*time.Minute))
	if !ok || d.ID == a.ID || !strings.Contains(d.Name, "copy") {
		t.Fatal("duplicate")
	}
	p := PayloadOf(a)
	imp, err := l.Import(p, "Counter-Strike 2", t0.Add(3*time.Minute))
	if err != nil || imp.ID == a.ID || !imp.Imported {
		t.Fatal("import overwrote or failed", err)
	}
	if len(l.Builds) != 3 {
		t.Fatalf("%d builds", len(l.Builds))
	}
	_, x := l.Find(imp.ID)
	x.Favorite = true
	if got := l.Filter("", "", false); got[0].ID != imp.ID {
		t.Fatal("favorites first")
	}
	if got := l.Filter("ttk", "steam-730", false); len(got) != 3 {
		t.Fatalf("search: %d", len(got))
	}
	if !l.Delete(d.ID) || len(l.Builds) != 2 {
		t.Fatal("delete")
	}
	diffs := Compare(a, imp)
	if len(diffs) != 0 {
		t.Fatalf("identical builds differ: %+v", diffs)
	}
	b2 := a
	b2.Config = a.Config.Clone()
	b2.Config["rpm"] = "800"
	if diffs = Compare(a, b2); len(diffs) < 2 {
		t.Fatalf("compare missed changes: %+v", diffs)
	}
}

// Calculators: exact arithmetic and the OSRS formula.
func TestCalculators(t *testing.T) {
	if OSRSXP(2) != 83 || OSRSXP(99) != 13034431 || OSRSXP(92) != 6517253 {
		t.Fatalf("OSRS XP table: %d %d %d", OSRSXP(2), OSRSXP(99), OSRSXP(92))
	}
	if OSRSLevel(13034431) != 99 || OSRSLevel(82) != 1 {
		t.Fatal("OSRS level")
	}
	r := ttkResults("", Config{"dmg": "25", "rpm": "600", "hp": "100"})
	if r[0].Value != "4" || !strings.HasPrefix(r[2].Value, "300") {
		t.Fatalf("TTK: %+v", r)
	}
	r = ratioResults("", Config{"out": "1", "time": "2", "target": "60"})
	if r[2].Value != "2" {
		t.Fatalf("ratio: %+v", r)
	}
	r = cropResults("", Config{"seed": "50", "price": "120", "grow": "4", "days": "28"})
	if r[0].Value != "7" || r[1].Value != "490" {
		t.Fatalf("crop: %+v", r)
	}
	st, _ := Tools["comp-valorant"].Validate("riot-valorant", Config{"agent.1": "Jett", "agent.2": "Jett", "agent.3": "Omen", "agent.4": "Sova", "agent.5": "Killjoy"})
	if st != Incompatible {
		t.Fatal("duplicate agent allowed")
	}
	if got := For("riot-valorant", []string{"shooter"}, []string{"map", "meta"}); len(got) < 3 {
		t.Fatalf("valorant tools: %d", len(got))
	}
}

// Talent rules (synthetic tree, test-only): rows, prerequisites, ranks,
// budget, cascading removal preview.
func TestTalentRules(t *testing.T) {
	trees := []TalentTree{{Name: "Alpha", Talents: []Talent{
		{ID: "a1", Name: "A1", Row: 0, MaxRank: 5}, {ID: "a2", Name: "A2", Row: 1, MaxRank: 5},
		{ID: "a3", Name: "A3", Row: 2, MaxRank: 1, Requires: "a2"}}}, {Name: "Beta", Talents: []Talent{{ID: "b1", Name: "B1", Row: 0, MaxRank: 5}}}}
	r := TalentRules{PointsPerRow: 5, FirstLevel: 10}
	a := Alloc{}
	if ok, why := CanAdd(trees, r, 12, a, "a2"); ok || !strings.Contains(why, "unlock this row") {
		t.Fatal("row rule", why)
	}
	for i := 0; i < 5; i++ {
		if ok, why := CanAdd(trees, r, 60, a, "a1"); !ok {
			t.Fatal(why)
		}
		a["a1"]++
	}
	if ok, _ := CanAdd(trees, r, 60, a, "a1"); ok {
		t.Fatal("rank cap")
	}
	a["a2"] = 5
	a["a1"] = 5
	if ok, why := CanAdd(trees, r, 60, a, "a3"); !ok {
		t.Fatal(why)
	}
	a["a3"] = 1
	if ok, why := CanAdd(trees, r, 18, a, "b1"); ok || !strings.Contains(why, "no points") {
		t.Fatal("budget", why)
	}
	if p := CheckAlloc(trees, r, 60, a); len(p) != 0 {
		t.Fatal(p)
	}
	lost := RemoveEffect(trees, r, 60, a, "a2")
	if len(lost) != 1 || lost[0] != "A3" {
		t.Fatalf("cascade preview: %v", lost)
	}
	if b := Remove(trees, r, a, "a2"); b["a3"] != 0 || b["a2"] != 4 {
		t.Fatalf("cascade: %v", b)
	}
	if p := CheckAlloc(trees, r, 12, a); len(p) == 0 {
		t.Fatal("over-budget allocation passed")
	}
}
