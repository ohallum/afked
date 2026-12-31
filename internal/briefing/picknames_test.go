package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.95.2-RC3: WoW Forever's CREATOR PICK "Choosing" ("Choosing My Final
// Build") and Warframe's "Weapon" ("Weapon & Companion Builds") survived a
// blocklist that fixed only Path of Exile 2. A chapter becomes a pick only
// when it names something, judged from the game's own text, for any game;
// real names (model numbers, frames, skills) stay.
func TestChapterPicksAreNames(t *testing.T) {
	now := time.Date(2026, 12, 31, 7, 0, 0, 0, time.UTC)
	vid := func(ch, title string, chapters ...string) Story {
		var cs []sources.Chapter
		for i, c := range chapters {
			cs = append(cs, sources.Chapter{At: i * 60, Title: c})
		}
		return Story{Item: sources.Item{ID: ch + title, Title: title, Source: ch, Publisher: "YouTube · " + ch, Kind: "video", Role: "creator",
			URL: "https://www.youtube.com/watch?v=" + ch, Published: now.Add(-48 * time.Hour), Chapters: cs}}
	}
	b := Briefing{Generated: now,
		Stories: []Story{{Item: sources.Item{ID: "pn", Title: "Hotfix 41.0.3", Official: true, Summary: "Fixed a weapon not reloading. Fixed choosing a reward twice. Adjusted companion damage."}}},
		TopVideos: []Story{
			vid("Xaryu", "I Had One Day to Prepare for WoW Forever's Hardest Boss", "Choosing My Final Build", "Weapon Enchant and Raid Prep"),
			vid("Brozime", "Zero Forma to MAXED Out | Hildryn Prime Build & Test", "Hildryn Prime Build", "Weapon & Companion Builds"),
			vid("WhosImmortal", "TOP 5 META LOADOUTS", "Kastov 762 Build", "CSG-35 Build"),
		}}
	got := map[string]bool{}
	for _, p := range MetaFor(b).Picks {
		got[p.Name] = true
	}
	for _, bad := range []string{"Choosing", "Weapon", "Companion"} {
		if got[bad] {
			t.Errorf("%q became a creator pick", bad)
		}
	}
	for _, good := range []string{"Hildryn Prime", "Kastov 762", "CSG-35"} {
		if !got[good] {
			t.Errorf("%q lost as a creator pick; have %v", good, got)
		}
	}
}
