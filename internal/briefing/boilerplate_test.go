package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.5: Pestily's Path of Exile 2 streams reached Tarkov's Watch
// because every video of his carries the same "Maps of Tarkov #tarkov #eft"
// description. A description a channel repeats on several videos says
// nothing about any one of them: the title decides.
func TestChannelBoilerplateDoesNotMakeAVideoRelevant(t *testing.T) {
	boiler := "NEW DMCA FREE MUSIC - Bosses Of Tarkov - Maps Of Tarkov #tarkov #eft #escapefromtarkov"
	mk := func(id, title, summary string) sources.Item {
		return sources.Item{ID: id, Title: title, Summary: summary, Role: "creator", Kind: "video", Category: sources.CatVideo,
			URL: "https://youtube.com/watch?v=" + id, Published: now.Add(-3 * time.Hour), Source: "Pestily", Publisher: "Pestily", Views: 50000}
	}
	items := []sources.Item{
		mk("a", "1.0 IN 1 HR! TRYING SORC VARASHTA HYBRID BUILD (fully experimental) Part 3", boiler),
		mk("b", "Rank 91 | Died @ Rank 50 | Trying Sorc Varashta Hybrid Build", boiler),
		mk("c", "Everything Coming in Tarkov Season 2", boiler),
		mk("d", "[HC] MOST FUN ETHICAL BUILD IVE EVER PLAYED POE2", ""),
		mk("e", "Wipe day plan", "Today we push Streets of Tarkov on wipe day."), // its own description counts
	}
	b := Build(Input{GameKey: "steam-3932890", GameName: "Escape from Tarkov", Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now,
		GameTerms: []string{"Escape from Tarkov", "Tarkov", "EFT"}, OtherGames: []string{"Path of Exile 2", "PoE2"}})
	var got []string
	for _, v := range b.TopVideos {
		got = append(got, v.Title)
	}
	for _, s := range b.Stories {
		got = append(got, s.Title)
	}
	all := strings.Join(got, " | ")
	// The game's own vocabulary still counts (TFT's "Set 19 Is Here").
	tft := Build(Input{GameKey: "riot-tft", GameName: "Teamfight Tactics", Settings: store.DefaultSettings(), Now: now, CachedAt: now,
		Items:     []sources.Item{mk("t1", "The Hyperpop Reroll Masterclass", "Follow me #tft #teamfighttactics"), mk("t2", "Set 19 Is Here", "Follow me #tft #teamfighttactics")},
		GameTerms: []string{"Teamfight Tactics", "TFT"}, OtherGames: []string{"League of Legends"}, Intel: &catalog.IntelProfile{Terms: []string{"reroll", "set"}}})
	if n := len(tft.TopVideos) + len(tft.Stories); n == 0 {
		t.Errorf("TFT videos named by the game's vocabulary were dropped: %v", tft.Dropped)
	}
	if strings.Contains(all, "VARASHTA") || strings.Contains(all, "Varashta") {
		t.Errorf("a Path of Exile 2 stream stayed on Tarkov: %s", all)
	}
	// A channel that only covers the game keeps its stock description as
	// a sign (QA replay v0.94.8: TenZ's VALORANT clips "hush gamer").
	val := Build(Input{GameKey: "riot-valorant", GameName: "VALORANT", Settings: store.DefaultSettings(), Now: now, CachedAt: now,
		Items:     []sources.Item{mk("v1", "hush gamer", "Follow me! #valorant #tenz"), mk("v2", "casual 1v5", "Follow me! #valorant #tenz")},
		GameTerms: []string{"VALORANT"}, OtherGames: []string{"Counter-Strike 2", "CS2"}})
	vt := map[string]bool{}
	for _, v := range append(append([]Story{}, val.TopVideos...), val.Stories...) {
		vt[v.Title] = true
	}
	if !vt["hush gamer"] || !vt["casual 1v5"] {
		t.Errorf("a dedicated channel's clips were dropped: %v, %v", vt, val.Dropped)
	}
	for _, ok := range []string{"Tarkov Season 2", "Wipe day plan"} {
		if !strings.Contains(all, ok) {
			t.Errorf("%q missing: %s", ok, all)
		}
	}
}
