package layout

import (
	"fmt"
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

// TestSettingsStreamlined (founder, 2026-12-10: "make it more streamlined,
// seems a little busy"): groups in a fixed order; Advanced starts closed
// and opens on click.
func TestSettingsStreamlined(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	rows := []SettingRow{
		{Group: "Advanced", Label: "Reset settings…", Cmd: 9},
		{Group: "Appearance", Label: "Theme", Choices: []SettingChoice{{Label: "Dark", Cmd: 1, On: true}, {Label: "Light", Cmd: 2}}},
		{Group: "General", Label: "Pause all briefings", Toggle: true, Cmd: 3},
		{Group: "Briefings", Label: "Show new stories and reading time", Toggle: true, Cmd: 4},
	}
	b := briefing.Demo(now)
	L := Build(b, UIState{Page: PageSettings, Settings: rows}, ApproxMeasurer{}, 760, 2000, now)
	txt := allText(L)
	last := -1
	for _, g := range []string{"General", "Briefings", "Appearance", "Advanced"} {
		i := strings.Index(txt, g)
		if i < last {
			t.Fatalf("group %q out of order", g)
		}
		last = i
	}
	if strings.Contains(txt, "Reset settings") || !hasHit(L, ActSettingsAdvanced) {
		t.Fatal("Advanced starts closed, with a toggle")
	}
	if !strings.Contains(allText(Build(b, UIState{Page: PageSettings, Settings: rows, SettingsAdvanced: true}, ApproxMeasurer{}, 760, 2000, now)), "Reset settings") {
		t.Fatal("Advanced opens")
	}
}

// TestMinimize (founder, 2026-12-10: "add a minimize button instead of
// just closing… you can just maximize it"): a header button collapses the
// overlay to a small pill showing the new count; clicking it restores.
func TestMinimize(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	if !hasHit(Build(b, UIState{}, ApproxMeasurer{}, 760, 900, now), ActMinimize) {
		t.Fatal("header has a minimize button")
	}
	L := Build(b, UIState{Minimized: true}, ApproxMeasurer{}, 760, 900, now)
	if L.W != MiniW || L.H != MiniH || len(L.Hits) != 1 || L.Hits[0].Action != ActMinimize || L.Hits[0].Index != 1 {
		t.Fatalf("minimized pill: %vx%v hits %+v", L.W, L.H, L.Hits)
	}
	if n := b.NewsCount(); n > 0 && !strings.Contains(allText(L), fmt.Sprint(n)) {
		t.Fatal("the pill shows how many new stories wait")
	}
}
