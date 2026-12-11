package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
)

// TestBuildsNotLoadoutsForRPGs (founder, 2026-12-10: "why does it say
// loadouts on wow forever?"): only shooters say loadouts.
func TestBuildsNotLoadoutsForRPGs(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	b.ApplyTags([]string{"mmo", "rpg", "raiding"})
	for _, tab := range []int{tabID("meta"), 0} {
		txt := allText(Build(b, UIState{Tab: tab}, ApproxMeasurer{}, 760, 4000, now))
		for _, f := range TabFilters(b, UIState{Tab: tab}) {
			txt += " " + f.Label
		}
		// AFKed's own words only: titles are the sources' wording.
		for _, x := range append(append([]briefing.Story{}, b.Stories...), b.TopVideos...) {
			txt = strings.ReplaceAll(txt, x.Title, "")
			for _, ln := range Wrap(ApproxMeasurer{}, x.Title, FontBody, 9999, 1) {
				txt = strings.ReplaceAll(txt, strings.TrimSuffix(ln, "…"), "")
			}
		}
		txt = strings.ReplaceAll(txt, "LoadoutLab", "")
		for _, cut := range []string{"The NEW #1 loadout after Patch 3.2"} {
			txt = strings.ReplaceAll(txt, cut, "")
		}
		if strings.Contains(strings.ToLower(txt), "loadout") {
			low := strings.ToLower(strings.ReplaceAll(txt, "LoadoutLab", ""))
			i := strings.Index(low, "loadout")
			t.Fatalf("tab %d: an MMO says loadout: …%s…", tab, txt[max(0, i-80):min(len(txt), i+40)])
		}
	}
	if strings.Contains(b.YouTubeMeta, "loadout") {
		t.Fatal("YouTube meta search says loadout for an MMO")
	}
	b.ApplyTags([]string{"shooter", "battle royale"})
	found := false
	for _, f := range TabFilters(b, UIState{Tab: tabID("meta")}) {
		found = found || f.Label == "Loadouts"
	}
	if !found {
		t.Fatal("shooters keep Loadouts")
	}
}
