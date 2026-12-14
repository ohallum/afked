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
	if !strings.Contains(txt, "Muzzle: Hush-9 Compensator") || !strings.Contains(txt, "Source: Dot Esports") {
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

func TestMetaForCreatorAndGuidePicks(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	vid := Story{Item: sources.Item{Title: "Warzone Season 1 Long Range Meta - Best Builds", URL: "https://www.youtube.com/watch?v=abc", Source: "TrueGameData",
		Published: now.Add(-48 * time.Hour), Category: sources.CatVideo,
		Chapters: []sources.Chapter{{At: 0, Title: "Intro"}, {At: 756, Title: "Jackal Best Build"}, {At: 874, Title: "Static HV Best Build"}}}}
	old := vid
	old.Published = now.Add(-90 * 24 * time.Hour)
	old.Chapters = []sources.Chapter{{At: 10, Title: "Ancient Best Build"}, {At: 20, Title: "Relic Build"}}
	guide := Story{Item: sources.Item{Title: "Best Feng 82 loadout in Warzone", URL: "https://www.charlieintel.com/x", Source: "CharlieIntel", Published: now.Add(-5 * 24 * time.Hour)}, Section: intel.Meta}
	b := Briefing{Generated: now, TopVideos: []Story{vid, old}, Stories: []Story{guide}}
	mb := MetaFor(b)
	var names []string
	for _, p := range mb.Picks {
		names = append(names, p.Name+"/"+p.Evidence)
	}
	got := strings.Join(names, ",")
	if got != "Jackal/creator,Static HV/creator,Feng 82/expert" {
		t.Fatalf("picks: %s", got)
	}
	if mb.Picks[0].URL != "https://www.youtube.com/watch?v=abc&t=756s" || (!strings.Contains(mb.Picks[0].Why, "TrueGameData") || strings.Contains(mb.Picks[0].Why, "At 12:36")) {
		t.Errorf("creator pick links to the moment: %+v", mb.Picks[0])
	}
}

func TestClassBuildsForExactEditionOnly(t *testing.T) {
	file := []byte(`{"bnet-wow@forever":{"edition":"WoW Forever","specs":[{"class":"Priest","spec":"Shadow","sample":20}]}}`)
	if ClassBuildsFor(file, "bnet-wow@forever") == nil {
		t.Fatal("Forever builds")
	}
	if ClassBuildsFor(file, "bnet-wow") != nil {
		t.Fatal("Retail must never get Forever builds")
	}
	if ClassBuildsFor([]byte(`{"steam-1938090":{"specs":[{"class":"x"}]}}`), "steam-1938090") != nil {
		t.Fatal("class builds are for WoW only")
	}
	if ClassBuildsFor([]byte("not json"), "bnet-wow@forever") != nil {
		t.Fatal("bad file: no builds")
	}
}

func TestBrandLogoExactEditionOnly(t *testing.T) {
	idx := []byte(`{"bnet-wow":{"file":"/brand/wow.png"},"bnet-wow@forever":{"file":"/brand/wow-forever.png"}}`)
	if BrandLogoFor(idx, "bnet-wow@forever") != "https://afked.ai/brand/wow-forever.png" {
		t.Fatal("Forever logo")
	}
	if BrandLogoFor(idx, "bnet-wow@classic") != "" {
		t.Fatal("no borrowing another edition's logo")
	}
}

func TestStorySigMaterialChangesOnly(t *testing.T) {
	s := Story{Item: sources.Item{Title: "Patch 3.2 notes", Summary: "Rifles were adjusted."}}
	base := StorySig(s)
	same := s
	same.Title, same.Summary = "PATCH 3.2 Notes!", "Rifles were  adjusted"
	if StorySig(same) != base {
		t.Fatal("case, punctuation and spacing aren't changes")
	}
	more := s
	more.Facts = []intel.Fact{{Kind: "nerf", Text: "AK-47 damage reduced"}}
	if StorySig(more) == base {
		t.Fatal("a new fact is a material change")
	}
	ret := s
	ret.Title = "Patch 3.2 notes [Updated]"
	if StorySig(ret) == base {
		t.Fatal("a retitled story is a material change")
	}
	if ReadMinutes([]Story{{Item: sources.Item{Title: "x", Summary: strings.Repeat("word ", 450)}}}) != 3 {
		t.Fatal("451 words ≈ 3 minutes")
	}
}

func TestLatestPatchFromPressNotes(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	press := sources.Item{ID: "pr", Title: "Palworld update 0.6.2 patch notes: every change", Category: sources.CatPatch, Role: "press", Kind: "press", Source: "Dot Esports",
		Published: now.Add(-48 * time.Hour), URL: "https://example.com/p", Highlights: []string{"Increased base capacity to 30", "Fixed a crash in co-op", "Reduced egg hatch time by 20%", "Added two new Pals"}}
	st, _ := latestPatch(Input{Items: []sources.Item{press}, Now: now})
	if st == nil || st.ID != "pr" || st.Confidence == intel.Official {
		t.Fatalf("press patch notes as a last resort: %+v", st)
	}
	vague := press
	vague.ID, vague.Title = "v", "Palworld is getting big changes soon"
	if st, _ := latestPatch(Input{Items: []sources.Item{vague}, Now: now}); st != nil {
		t.Fatal("a press article that isn't the notes doesn't count")
	}
	official := press
	official.ID, official.Role, official.Kind, official.Official, official.Source = "of", "official", "official", true, "Steam News"
	official.Published = now.Add(-47 * time.Hour)
	if st, _ := latestPatch(Input{Items: []sources.Item{press, official}, Now: now}); st == nil || st.ID != "of" {
		t.Fatal("official wins over press on the same day")
	}
}

// Founder (2026-12-11): "youtube videos aren't updating" (Top picks kept
// coming from the most-viewed video for days). The newest creator video's
// picks come first, even when an older one has far more views.
func TestTopPicksPreferNewestVideo(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	mk := func(id string, age time.Duration, views int, weapon string) Story {
		return Story{Item: sources.Item{Title: "TOP 10 META LOADOUTS " + id, URL: "https://www.youtube.com/watch?v=" + id, Source: "WhosImmortal",
			Published: now.Add(-age), Views: views, Category: sources.CatVideo,
			Chapters: []sources.Chapter{{At: 0, Title: "Intro"}, {At: 100, Title: weapon + " Best Build"}}}}
	}
	b := Briefing{Generated: now, TopVideos: []Story{mk("old", 8*24*time.Hour, 900000, "Mosin Nagant"), mk("new", 3*time.Hour, 4000, "Kar98k")}}
	mb := MetaFor(b)
	if len(mb.Picks) < 2 || mb.Picks[0].Name != "Kar98k" {
		t.Fatalf("newest video's pick first, got %+v", mb.Picks)
	}
}
