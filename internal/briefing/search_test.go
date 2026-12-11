package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"

	"afked/internal/sources"
)

// Retention P1: Quick Intel search over what AFKed already knows; no
// invented answers.
func TestSearch(t *testing.T) {
	b := Demo(now)
	if r := b.Search("recoil"); len(r) == 0 {
		t.Fatal("finds the recoil change")
	}
	if r := b.Search("loadout"); len(r) == 0 {
		t.Fatal("synonyms: loadout finds builds/loadouts")
	}
	if r := b.Search("zzzz nothing like this"); len(r) != 0 {
		t.Fatalf("no match, no result: %+v", r)
	}
	r := b.Search("grenade nerf")
	if len(r) == 0 {
		t.Fatal("multi-word search")
	}
	for _, x := range r {
		if x.Index >= 0 {
			if _, ok := b.StoryAt(x.Index); !ok {
				t.Fatalf("result index %d must resolve", x.Index)
			}
		}
	}
	if len(SearchSuggestions([]string{"shooter"})) == 0 {
		t.Fatal("suggestions")
	}
}

// TestSuggestionsForGame (founder, 2026-12-11): search ideas come from the
// game's own news and videos.
func TestSuggestionsForGame(t *testing.T) {
	st := func(title string) Story { return Story{Item: sources.Item{Title: title, URL: "https://x/" + title}} }
	b := Briefing{GameName: "WoW Forever", Tags: []string{"mmo"}, Stories: []Story{
		st("Onyxia raid opens next week"), st("Arcane Mage rotation for Onyxia"), st("How to play Arcane Mage in Forever"),
		st("Patch notes: hotfixes"), st("Onyxia attunement guide")}}
	got := SuggestionsFor(b)
	j := strings.Join(got, "|")
	if !strings.Contains(j, "onyxia") || !strings.Contains(j, "arcane mage") || strings.Contains(j, "forever") || strings.Contains(j, "patch|") {
		t.Fatalf("tailored suggestions: %v", got)
	}
	if len(got) < 4 {
		t.Fatalf("genre searches fill in: %v", got)
	}
}

// TestSeasonAnnouncementIsNotABuff (founder): one buff line inside a season
// announcement doesn't label the story "Buff"; a balance story keeps it.
func TestSeasonAnnouncementIsNotABuff(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	season := Story{Item: sources.Item{Title: "Black Ops 7 Season 1 Reloaded: everything coming"}, Confidence: intel.Official, Facts: []intel.Fact{{Kind: "buff", Text: "SMG damage up"}}}
	if _, lbl := impactOf(season, now); lbl == "Buff" {
		t.Fatal("a season announcement isn't a Buff")
	}
	balance := Story{Item: sources.Item{Title: "Weapon balance changes: SMG buffs"}, Facts: []intel.Fact{{Kind: "buff", Text: "SMG damage up"}}}
	if _, lbl := impactOf(balance, now); lbl != "Buff" {
		t.Fatalf("a balance story keeps Buff, got %q", lbl)
	}
}
