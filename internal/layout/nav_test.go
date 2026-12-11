package layout

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/brand"
	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/resources"
	"afked/internal/sources"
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
	fav := resources.Prefs{Favorites: map[string]bool{"wowhead": true, "icy": true, "logs": true, "x": true, "y": true}, Pinned: map[string]bool{"wowhead": true, "icy": true, "logs": true, "x": true}}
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
	// Starring alone doesn't pin (founder: "another option to add it to
	// the minimized window"); starred rows in Toolkit offer the pin.
	starOnly := resources.Prefs{Favorites: map[string]bool{"wowhead": true}}
	if hasHit(Build(b, UIState{Minimized: true, ResPrefs: starOnly}, ApproxMeasurer{}, 760, 900, now), ActResOpen) {
		t.Fatal("a star alone shouldn't put a site on the icon")
	}
	if !hasHit(Build(b, UIState{Tab: TabToolkit, ResPrefs: starOnly}, ApproxMeasurer{}, 760, 6000, now), ActResPin) {
		t.Fatal("a starred Toolkit site offers 'add to the minimized icon'")
	}
	// Pinned sites also sit under the top bar of the full overlay (founder,
	// 2026-12-11), even with the minimized-icon setting off.
	full := Build(b, UIState{ResPrefs: fav, HideMiniTools: true}, ApproxMeasurer{}, 760, 1200, now)
	top := 0
	for _, h := range full.Hits {
		if h.Action == ActResOpen && !h.InContent && h.Y < 120 {
			top++
		}
	}
	if top != 3 {
		t.Fatalf("pinned tools under the top bar: got %d", top)
	}
}

// TestRefreshFromIconShowsLoadingAtOnce: the icon's refresh opens straight
// on the loading screen for the same game, never the old briefing.
func TestRefreshFromIconShowsLoadingAtOnce(t *testing.T) {
	b := briefing.Demo(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
	l := LoadingFor(b)
	if !IsLoading(l) || l.GameKey != b.GameKey || l.GameName != b.GameName || len(l.Stories) != 0 {
		t.Fatalf("refresh should open on the loading screen for %s: %+v", b.GameKey, l.State)
	}
}

// TestHeaderIsGrouped (founder, 2026-12-11: "make that more orderly"):
// tools | you | window, left to right.
func TestHeaderIsGrouped(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	L := Build(briefing.Demo(now), UIState{HasDiscord: true}, ApproxMeasurer{}, 900, 900, now)
	xs := map[Action]float64{}
	for _, h := range L.Hits {
		if _, ok := xs[h.Action]; !ok && h.Y < 60 {
			xs[h.Action] = h.X
		}
	}
	order := []Action{ActSearch, ActOpenDiscord, ActSettings, ActProfile, ActLock, ActMinimize, ActClose}
	for i := 1; i < len(order); i++ {
		a, b := xs[order[i-1]], xs[order[i]]
		if a == 0 || b == 0 || a >= b {
			t.Fatalf("header order wrong at %d: %v", i, xs)
		}
	}
}

// TestSearchFindsEverything (founder, 2026-12-11: "say priest… it should
// come up with videos, builds, etc, everything"; "a button that takes me
// out"): grouped results across videos, builds and Toolkit, and an ×.
func TestSearchFindsEverything(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameKey: "bnet-wow@forever", GameName: "WoW Forever", State: briefing.StateFresh, Generated: now,
		TopVideos: []briefing.Story{{Item: sources.Item{ID: "v1", Title: "Holy Priest raid healing guide", Kind: "video", URL: "https://www.youtube.com/watch?v=v1", Published: now.Add(-time.Hour)}}},
		Library:   map[intel.Section][]briefing.Story{intel.Meta: {{Item: sources.Item{ID: "m1", Title: "Shadow Priest best build for Onyxia", URL: "https://example.com/sp", Published: now.Add(-2 * time.Hour)}, Section: intel.Meta}}},
		Resources: []resources.Resource{{ID: "pd", Name: "Priest Discord", URL: "https://discord.gg/warcraftpriest", Desc: "Class community"}, {ID: "x", Name: "Wowhead", URL: "https://www.wowhead.com", Desc: "Database"}},
	}
	res := b.Search("priest")
	var titles []string
	for _, g := range GroupSearch(b, res) {
		titles = append(titles, g.Title)
	}
	got := "|" + strings.Join(titles, "|") + "|"
	for _, want := range []string{"Videos", "Builds & meta", "Toolkit"} {
		if !strings.Contains(got, "|"+want+"|") {
			t.Fatalf("search for priest should find %s, got %s", want, got)
		}
	}
	L := Build(b, UIState{Page: PageSearch, Query: "priest"}, ApproxMeasurer{}, 760, 1200, now)
	closeBtn := false
	for _, h := range L.Hits {
		closeBtn = closeBtn || (h.Action == ActSearch && h.Index == 2)
	}
	if !closeBtn {
		t.Fatal("search needs a close button")
	}
}

// TestNewWhileMinimized (founder, 2026-12-11): the icon pulses when a check
// finds something new, and Catch Up opens with what arrived on top until
// it's opened or dismissed.
func TestNewWhileMinimized(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	if len(b.Stories) < 3 {
		t.Skip("demo too small")
	}
	known := map[string]bool{}
	for _, s := range b.Stories[1:] {
		known[s.URL+"|"+s.Title] = true
	}
	fresh := FreshSince(b, known)
	if len(fresh) != 1 || fresh[0] != 0 || FreshSince(b, nil) != nil {
		t.Fatalf("only the story that arrived while minimized is fresh: %v", fresh)
	}
	L := Build(b, UIState{Fresh: fresh}, ApproxMeasurer{}, 760, 1400, now)
	strip, dismiss := false, false
	for _, op := range L.Content {
		strip = strip || strings.HasPrefix(op.Text, "New while minimized")
	}
	for _, h := range L.Hits {
		dismiss = dismiss || h.Action == ActDismissFresh
	}
	if !strip || !dismiss {
		t.Fatal("Catch Up should lead with 'New while minimized' and a dismiss")
	}
	if strings.Contains(fmt.Sprint(Build(b, UIState{}, ApproxMeasurer{}, 760, 1400, now).Content), "New while minimized") {
		t.Fatal("no strip without fresh stories")
	}
	calm := Build(b, UIState{Minimized: true}, ApproxMeasurer{}, 760, 900, now)
	pulse := Build(b, UIState{Minimized: true, MiniPulse: 0.5}, ApproxMeasurer{}, 760, 900, now)
	if len(pulse.Panel) <= len(calm.Panel) {
		t.Fatal("the icon pulses when something new arrives")
	}
}

// TestNoEmptyChipRow: Catch Up has no filter chips, so no empty row may
// push the first card down (a 42 px gap under the summary).
func TestNoEmptyChipRow(t *testing.T) {
	if ops, hits, h := chipBar(ApproxMeasurer{}, nil, "", 600); h != 0 || ops != nil || hits != nil {
		t.Fatalf("empty chip bar takes %v px", h)
	}
}

// TestMiddleDragScrolls (founder, 2026-12-11: "it should work when clicking
// mouse wheel and dragging"): dragging down moves through the content.
func TestMiddleDragScrolls(t *testing.T) {
	if DragScroll(30) <= 30 || DragScroll(-30) >= -30 {
		t.Fatal("a middle-button drag scrolls with the pointer, a little faster")
	}
}

// TestFeedbackCarriesTagline (founder, 2026-12-11): Make AFKed Better says
// "Built by sweaty no-lifers. For hardcore casuals."
func TestFeedbackCarriesTagline(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	L := Build(briefing.Demo(now), UIState{Page: PageFeedback}, ApproxMeasurer{}, 760, 900, now)
	found := false
	for _, op := range L.Content {
		found = found || op.Text == brand.Tagline
	}
	if !found {
		t.Fatal("the feedback page should carry the tagline")
	}
}

// TestFavoriteGamesInSideMenu (founder, 2026-12-11): a starred game is
// listed first in the side menu, and Your games rows offer the star.
func TestFavoriteGamesInSideMenu(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	b.MyGames = []briefing.GameRef{
		{Key: "a", Name: "Recent One", LastPlayed: now.Add(-time.Hour)},
		{Key: "b", Name: "Recent Two", LastPlayed: now.Add(-2 * time.Hour)},
		{Key: "c", Name: "Old Favorite", LastPlayed: now.Add(-900 * time.Hour), Favorite: true},
		{Key: "d", Name: "Installed Favorite", Installed: true, Favorite: true},
	}
	items := navItems(b)
	if len(items) < 3 || items[1].label != "Old Favorite" || !items[1].fav || items[2].label != "Installed Favorite" {
		t.Fatalf("favorites first: %+v", items)
	}
	L := Build(b, UIState{Page: PageDiscover}, ApproxMeasurer{}, 760, 1200, now)
	if !hasHit(L, ActGameFav) {
		t.Fatal("Your games rows need a favorite star")
	}
}

// TestWatchFiltersMakeSense (founder, 2026-12-11: "I don't understand
// this… needs to be reworked and re-ordered"): All videos first, Favorite
// creators last, and an empty favorites view explains itself without
// filters or a search box.
func TestWatchFiltersMakeSense(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	fs := TabFilters(b, UIState{Tab: TabWatch})
	if len(fs) < 2 || fs[0].Label != "All videos" || fs[len(fs)-1].Label != "Favorite creators" {
		t.Fatalf("Watch filters: %+v", fs)
	}
	L := Build(b, UIState{Tab: TabWatch, TabFilter: "fav"}, ApproxMeasurer{}, 760, 1200, now)
	txt := fmt.Sprint(L.Content)
	if !strings.Contains(txt, "Follow the creators you like") || hasHit(L, ActFavScope) || hasHit(L, ActTabSearch) {
		t.Fatal("empty favorites: an explanation, no scope chips or search box")
	}
}
