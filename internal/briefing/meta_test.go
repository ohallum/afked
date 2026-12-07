package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

func TestMetaForPicksMoversAndLabels(t *testing.T) {
	now := time.Now()
	b := Demo(now)
	mb := MetaFor(b)
	if len(mb.Picks) < 2 {
		t.Fatalf("want build picks from published loadouts, got %+v", mb.Picks)
	}
	p := mb.Picks[0]
	if p.Name != "Vanta AR" || p.UseCase != "Long Range" || p.Evidence != EvExpert || len(p.Slots) != 5 || p.Story < 0 {
		t.Errorf("first pick: %+v", p)
	}
	if len(mb.Rising) == 0 || len(mb.Falling) == 0 {
		t.Errorf("movers from official patch facts: rising %v falling %v", mb.Rising, mb.Falling)
	}
	txt := BuildText(p)
	if !strings.Contains(txt, "Muzzle: Hush-9 Compensator") || !strings.Contains(txt, "Source: Dexerto") {
		t.Errorf("copy text: %q", txt)
	}
}

// No builds and no statistics: no picks at all (a buff is never a "pick").
func TestMetaForNoBuildsNoPicks(t *testing.T) {
	b := Briefing{LatestPatch: &Story{Item: sources.Item{Title: "Patch 9"}, Facts: []intel.Fact{{Kind: "buff", Text: "Sword damage 10 → 12"}}}}
	mb := MetaFor(b)
	if len(mb.Picks) != 0 {
		t.Fatalf("no picks without builds/stats, got %+v", mb.Picks)
	}
	if len(mb.Rising) != 1 {
		t.Errorf("mover expected: %+v", mb.Rising)
	}
}

func TestMetaForStatistics(t *testing.T) {
	now := time.Now()
	b := Briefing{MetaStats: &MetaStats{Source: "OpenDota", URL: "https://www.opendota.com/heroes", Bracket: "Divine+", Window: "recent public matches", Fetched: now,
		Picks: []StatPick{{Name: "Lich", Role: "Support", WinRate: 54.21, Matches: 41200}}}}
	mb := MetaFor(b)
	if len(mb.Picks) != 1 || mb.Picks[0].Evidence != EvStatistical || mb.Picks[0].Metric != "54.2% win rate" || !strings.Contains(mb.Picks[0].Sample, "41,200 matches · Divine+") {
		t.Fatalf("statistical pick: %+v", mb.Picks)
	}
}

func TestCleanPickName(t *testing.T) {
	for in, want := range map[string]string{"long-range Vanta AR": "Vanta AR", "Close-range Riot SMG": "Riot SMG", "kar98k": "Kar98k"} {
		if got := cleanPickName(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}
