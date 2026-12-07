package sources

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseHeroStats(t *testing.T) {
	data := []byte(`[
	 {"localized_name":"Lich","roles":["Support"],"7_pick":3000,"7_win":1650,"8_pick":1000,"8_win":520},
	 {"localized_name":"Pudge","roles":["Disabler"],"7_pick":9000,"7_win":4300,"8_pick":2000,"8_win":950},
	 {"localized_name":"Rare","roles":[],"7_pick":100,"7_win":90,"8_pick":10,"8_win":9}]`)
	hs, err := ParseHeroStats(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 2 || hs[0].Name != "Lich" || hs[0].Matches != 4000 {
		t.Fatalf("ranked by win rate with a minimum sample: %+v", hs)
	}
	if w := hs[0].WinRate; w < 54.2 || w > 54.3 {
		t.Errorf("win rate %v", w)
	}
}

func TestParseHeroStatsFormatChange(t *testing.T) {
	if _, err := ParseHeroStats([]byte(`{"error":"moved"}`)); err == nil {
		t.Error("a changed format must be an error, not empty data")
	}
	if _, err := ParseHeroStats([]byte(`[{"localized_name":"X"}]`)); err == nil {
		t.Error("no sample: error")
	}
}

// Cache first: the snapshot on disk is served; a kill switch hides it.
func TestOpenDotaCacheAndKillSwitch(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "opendota.json")
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	os.WriteFile(p, []byte(`{"fetched":"2026-12-07T08:00:00Z","bracket":"Divine & Immortal","heroes":[{"Name":"Lich","WinRate":54.2,"Matches":4000}]}`), 0o644)
	o := &OpenDota{Path: p, Now: func() time.Time { return now }}
	s := o.Snapshot()
	if s == nil || s.Heroes[0].Name != "Lich" {
		t.Fatalf("cached snapshot: %+v", s)
	}
	o.Disabled = func(id string) bool { return id == "opendota" }
	if o.Snapshot() != nil {
		t.Error("kill switch must hide the source")
	}
}

func TestDataDragonChampions(t *testing.T) {
	data := []byte(`{"data":{"Annie":{"id":"Annie","name":"Annie","image":{"full":"Annie.png"}},"MissFortune":{"id":"MissFortune","name":"Miss Fortune","image":{"full":"MissFortune.png"}}}}`)
	m := ParseChampions(data, "15.24.1")
	if m["Miss Fortune"] != "https://ddragon.leagueoflegends.com/cdn/15.24.1/img/champion/MissFortune.png" {
		t.Fatalf("%v", m)
	}
	if got := EntityIn("Miss Fortune - Bullet Time damage 70 → 80", m); got != "Miss Fortune" {
		t.Errorf("EntityIn = %q", got)
	}
	if got := EntityIn("Annies are great", m); got != "" {
		t.Errorf("whole words only: %q", got)
	}
}
