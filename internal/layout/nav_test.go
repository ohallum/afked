package layout

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/resources"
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
	if L.W != MiniW || L.H != MiniH || !hasHit(L, ActMinimize) || !hasHit(L, ActRefresh) {
		t.Fatalf("minimized pill: %vx%v hits %+v", L.W, L.H, L.Hits)
	}
	if n := b.NewsCount(); n > 0 && !strings.Contains(allText(L), fmt.Sprint(n)) {
		t.Fatal("the pill shows how many new stories wait")
	}
}

// TestMiniNewsGlow (founder, 2026-12-11): while minimized AFKed checks
// for news; when the count rises, the pill lights up and its refresh
// button opens a refreshed briefing.
func TestMiniNewsGlow(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	n := b.NewsCount()
	if n == 0 {
		t.Skip("demo has no news")
	}
	calm := Build(b, UIState{Minimized: true, MiniSeen: n}, ApproxMeasurer{}, 760, 900, now)
	lit := Build(b, UIState{Minimized: true, MiniSeen: n - 1}, ApproxMeasurer{}, 760, 900, now)
	if calm.Panel[0].Border == lit.Panel[0].Border || lit.Panel[0].Border != TokBrandAfkPurple {
		t.Fatal("new stories since minimizing light the pill")
	}
	ok := false
	for _, h := range lit.Hits {
		ok = ok || (h.Action == ActRefresh && h.Index == 1)
	}
	if !ok {
		t.Fatal("the pill's refresh opens a refreshed briefing")
	}
}

// TestDiscordButton (founder, 2026-12-11: "a button at the top of AFKed
// that opens your discord… there too when it is minimized"): only when
// Discord is installed; in the header and on the minimized icon.
func TestDiscordButton(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	if hasHit(Build(b, UIState{}, ApproxMeasurer{}, 760, 900, now), ActOpenDiscord) {
		t.Fatal("no Discord button when Discord isn't installed")
	}
	if !hasHit(Build(b, UIState{HasDiscord: true}, ApproxMeasurer{}, 760, 900, now), ActOpenDiscord) {
		t.Fatal("header Discord button")
	}
	mini := Build(b, UIState{HasDiscord: true, Minimized: true}, ApproxMeasurer{}, 760, 900, now)
	if !hasHit(mini, ActOpenDiscord) || !hasHit(mini, ActRefresh) || !hasHit(mini, ActMinimize) || mini.W != MiniW+MiniRefreshW {
		t.Fatal("minimized icon: open, Discord and refresh")
	}
}

// TestMiniTools (founder, 2026-12-11: "links to the toolkit to get you
// there faster say to wowhead"): starred Toolkit sites sit on the
// minimized icon (up to three), each opening its site.
func TestMiniTools(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	b.Resources = []resources.Resource{{ID: "wowhead", Name: "Wowhead", URL: "https://www.wowhead.com"}, {ID: "icy", Name: "Icy Veins", URL: "https://www.icy-veins.com"}, {ID: "logs", Name: "Warcraft Logs"}, {ID: "x", Name: "X"}, {ID: "y", Name: "Y"}}
	fav := resources.Prefs{Favorites: map[string]bool{"wowhead": true, "icy": true, "logs": true, "x": true}}
	L := Build(b, UIState{Minimized: true, ResPrefs: fav}, ApproxMeasurer{}, 760, 900, now)
	n := 0
	for _, h := range L.Hits {
		if h.Action == ActResOpen {
			n++
		}
	}
	if n != 3 || L.W != MiniW+3*MiniRefreshW {
		t.Fatalf("three starred tools on the icon, got %d (w=%v)", n, L.W)
	}
	if hasHit(Build(b, UIState{Minimized: true, ResPrefs: fav, HideMiniTools: true}, ApproxMeasurer{}, 760, 900, now), ActResOpen) {
		t.Fatal("the setting turns them off")
	}
}
