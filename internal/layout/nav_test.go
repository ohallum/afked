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
	if !hasHit(mini, ActOpenDiscord) || !hasHit(mini, ActRefresh) || !hasHit(mini, ActMinimize) || mini.W != MiniW+MiniRefreshW+MiniDiscordGap {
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
	// v0.71 P0.5: "Pin for all WoW editions" only on a pinned site that
	// serves several editions.
	if hasHit(Build(b, UIState{Tab: TabToolkit, ResPrefs: fav}, ApproxMeasurer{}, 760, 6000, now), ActResPinAll) {
		t.Fatal("no edition option without editions")
	}
	share := fav
	share.Share = map[string]string{"wowhead": "WoW"}
	if !hasHit(Build(b, UIState{Tab: TabToolkit, ResPrefs: share}, ApproxMeasurer{}, 760, 6000, now), ActResPinAll) {
		t.Fatal("a pinned site that serves every WoW edition offers 'all WoW editions'")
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
	// Smooth autoscroll: still near the press point, then faster the
	// further the pointer goes, both ways.
	if AutoScrollSpeed(5) != 0 || AutoScrollSpeed(40) <= 0 || AutoScrollSpeed(120) <= AutoScrollSpeed(40) || AutoScrollSpeed(-40) >= 0 {
		t.Fatal("autoscroll speed")
	}
	// Dragging the scrollbar: top of the track is the top, bottom the end.
	if ScrollForBar(100, 100, 500, 50, 1000) != 0 || ScrollForBar(600, 100, 500, 50, 1000) != 1000 || ScrollForBar(350, 100, 500, 50, 1000) != 500 {
		t.Fatal("scrollbar drag position")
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
	var games []string
	for _, it := range items {
		if it.game > 0 {
			games = append(games, it.label)
		}
	}
	if items[0].label != "Briefing" || strings.Join(games, "|") != "Old Favorite|Installed Favorite" {
		t.Fatalf("side menu: Briefing first, then only favorites: %+v", items)
	}
	// The favorite being viewed stays listed (founder bug: clicking it
	// from the side menu removed it).
	b.GameKey = "c"
	found := false
	for _, it := range navItems(b) {
		found = found || (it.label == "Old Favorite" && it.current)
	}
	if !found {
		t.Fatal("the current favorite must stay in the side menu")
	}
	if !hasHit(Build(b, UIState{Page: PageGames}, ApproxMeasurer{}, 760, 1200, now), ActGameFav) {
		t.Fatal("My Games tiles need a favorite star")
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
	if !strings.Contains(txt, "Follow the creators you like") || hasHit(L, ActFavScope) || !hasHit(L, ActTabSearch) {
		t.Fatal("empty favorites: an explanation and a box to follow by @handle, no scope chips")
	}
}

// TestMetaLeadsWithRankingVideos (founder, 2026-12-11): every game's Meta
// tab leads with a few ranking / build videos, tier lists first.
func TestMetaLeadsWithRankingVideos(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	v := func(id, title string, views int) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: id, Title: title, Kind: "video", Views: views, URL: "https://www.youtube.com/watch?v=" + id, Published: now.Add(-time.Hour), Source: "C"}}
	}
	b := briefing.Briefing{GameKey: "steam-1938090", GameName: "Call of Duty", State: briefing.StateFresh, Generated: now, Tags: []string{"shooter"},
		TopVideos: []briefing.Story{v("a", "Best SMG loadout after the patch", 90000), v("b", "Funny moments", 500000), v("c", "Assault rifle tier list season 1", 20000), v("d", "Best sniper loadout", 40000), v("e", "Best AR loadout", 30000), v("f", "Best LMG loadout", 10000)}}
	L := Build(b, UIState{Tab: secIndex("meta") + 1}, ApproxMeasurer{}, 760, 3000, now)
	var texts []string
	for _, op := range L.Content {
		if op.Kind == OpText {
			texts = append(texts, op.Text)
		}
	}
	all := strings.Join(texts, "|")
	i := strings.Index(all, "Top meta loadouts videos right now")
	if i < 0 {
		t.Fatalf("Meta should lead with ranking videos: %s", all)
	}
	rest := all[i:]
	if strings.Index(rest, "Assault rifle tier list") > strings.Index(rest, "Best SMG loadout") || strings.Contains(rest[:strings.Index(rest, "Best AR loadout")+20], "Funny moments") || strings.Contains(rest, "Best LMG loadout") {
		t.Fatalf("tier list first, top 4 build videos, no off-topic: %s", rest)
	}
}

// TestShareToDiscord (founder, 2026-12-11): the reader offers Share to
// Discord, which copies a headline with its link.
func TestShareToDiscord(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	L := Build(b, UIState{Reader: 1, HasDiscord: true}, ApproxMeasurer{}, 760, 2000, now)
	if !hasHit(L, ActShareDiscord) {
		t.Fatal("the reader needs a Share to Discord button")
	}
	if got := ShareText(" Patch 3.2 is live ", "https://x/p"); got != "**Patch 3.2 is live**\nhttps://x/p\n(found with AFKed · afked.ai)" {
		t.Fatalf("share text: %q", got)
	}
}

// TestMinimizedTeaser (founder, 2026-12-11): a new story slides out under
// the minimized icon; clicking it opens that story.
func TestMinimizedTeaser(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	calm := Build(b, UIState{Minimized: true}, ApproxMeasurer{}, 760, 900, now)
	L := Build(b, UIState{Minimized: true, Teaser: 1}, ApproxMeasurer{}, 760, 900, now)
	if L.H != MiniH+TeaserH || L.W < MiniTeaserW || calm.H != MiniH {
		t.Fatalf("teaser grows the icon: %vx%v", L.W, L.H)
	}
	open := false
	for _, h := range L.Hits {
		open = open || (h.Action == ActOpen && h.Index == 0 && h.Y >= MiniH)
	}
	if !open || !hasHit(L, ActRefresh) {
		t.Fatal("the teaser row opens the story; the icon keeps its buttons")
	}
}

// TestWideCatchUp (founder's mockup, 2026-12-11): a wide overlay shows the
// stat strip and Top updates beside Worth watching; narrow stays stacked.
func TestWideCatchUp(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	wide := Build(b, UIState{}, ApproxMeasurer{}, 1180, 2000, now)
	narrow := Build(b, UIState{}, ApproxMeasurer{}, 760, 2000, now)
	has := func(L Layout, s string) bool {
		for _, op := range L.Content {
			if op.Text == s {
				return true
			}
		}
		return false
	}
	// No video column since QA v0.94.4 (founder: videos live on Watch).
	if !has(wide, "Key updates") || !has(wide, "Min read") || has(wide, "Worth watching") {
		t.Fatal("wide Catch Up: stat strip, and no Worth watching column")
	}
	if has(narrow, "Key updates") {
		t.Fatal("narrow Catch Up stays as it was")
	}
}

// TestMoveKey (founder, 2026-12-11): the locked-move key is the player's
// choice, Ctrl by default, and the lock tooltip names it.
func TestMoveKey(t *testing.T) {
	if MoveKeyVK("") != 0x11 || MoveKeyVK("alt") != 0x12 || MoveKeyVK("shift") != 0x10 || MoveKeyLabel("alt") != "Alt" {
		t.Fatal("move keys")
	}
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	L := Build(briefing.Demo(now), UIState{MoveKey: "alt"}, ApproxMeasurer{}, 900, 900, now)
	for _, h := range L.Hits {
		if h.Action == ActLock && !strings.Contains(h.Tip, "hold Alt") {
			t.Fatalf("lock tooltip: %q", h.Tip)
		}
	}
}

// TestCatchUpDiscovery (founder, 2026-12-11): the card at the bottom of
// Catch Up also suggests similar games, even with no other games played.
func TestCatchUpDiscovery(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	b.MyGames = nil
	b.Discover = []intel.Suggestion{{GameID: "steam-1", Name: "Halo Infinite", Reason: "Like games you play: shooter", SteamAppID: 1240440}}
	if ops, h, hits := yourGamesCard(ApproxMeasurer{}, b, 700, UIState{}); h == 0 || len(hits) != 1 || hits[0].Action != ActDiscoverGame || len(ops) == 0 {
		t.Fatal("Worth a look in the Catch Up card")
	}
}

// TestBannerAndIconBranding (founder, 2026-12-11): the game's name in the
// banner refreshes; the small icon shows the two-tone wordmark.
func TestBannerAndIconBranding(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 900, now)
	n := 0
	for _, h := range L.Hits {
		if h.Action == ActRefresh && h.Index == 1 && h.Y > 50 && h.Y < 140 {
			n++ // below the top bar: the game's name
		}
	}
	if n == 0 {
		t.Fatal("clicking the game's name should refresh")
	}
	mini := Build(b, UIState{Minimized: true}, ApproxMeasurer{}, 760, 900, now)
	paths := 0
	for _, op := range mini.Header {
		if op.Kind == OpPath {
			paths++
		}
	}
	if paths < 3 {
		t.Fatal("the small icon should use the wordmark (afk · ed · dot)")
	}
}

// TestPulseButtonWhenUnlocked (founder, 2026-12-11): Make AFKed Better stays
// in the header when the overlay is unlocked.
func TestPulseButtonWhenUnlocked(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	for _, unlocked := range []bool{false, true} {
		L := Build(briefing.Demo(now), UIState{Unlocked: unlocked}, ApproxMeasurer{}, 900, 900, now)
		found := false
		for _, op := range L.Header {
			found = found || op.Text == "Help make AFKed better"
		}
		if !found {
			t.Fatalf("Make AFKed Better missing (unlocked %v)", unlocked)
		}
	}
}

// TestLightModeContrast (founder, 2026-12-11: "light mode… too bright and
// pills / buttons and contrast isn't good"): every piece of text in a
// light-mode briefing and Settings meets 3:1 against the fill under it.
func TestLightModeContrast(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	ratio := func(a, b Color) float64 {
		la, lb := luminance(a)+0.05, luminance(b)+0.05
		if la < lb {
			la, lb = lb, la
		}
		return la / lb
	}
	for _, st := range []UIState{{}, {Page: PageSettings, Settings: []SettingRow{{Group: "General", Label: "Start with Windows", Toggle: true, On: true}}}, {Tab: TabWatch}} {
		L := Lighten(Build(briefing.Demo(now), st, ApproxMeasurer{}, 760, 1400, now))
		for _, part := range [][]Op{L.Header, L.Content} {
			for i, op := range part {
				if op.Kind != OpText || strings.TrimSpace(op.Text) == "" {
					continue
				}
				bg, ok := fillUnder(part[:i], L.Panel, op)
				if !ok {
					bg = L.Panel[0].Fill
				}
				if r := ratio(op.Color, bg); r < 3 {
					t.Fatalf("low contrast %.2f:1 for %q (%06x on %06x)", r, op.Text, uint32(op.Color), uint32(bg))
				}
			}
		}
	}
}

// TestDiscordButtonLit (founder, 2026-12-11): the Discord button lights
// while Discord is in front (header and small icon), and says it minimizes.
func TestDiscordButtonLit(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	for _, st := range []UIState{{HasDiscord: true, DiscordUp: true}, {HasDiscord: true, DiscordUp: true, Minimized: true}} {
		L := Build(briefing.Demo(now), st, ApproxMeasurer{}, 900, 900, now)
		ok := false
		for _, h := range L.Hits {
			ok = ok || (h.Action == ActOpenDiscord && h.Tip == "Minimize Discord")
		}
		if !ok {
			t.Fatalf("Discord in front: lit button that minimizes (minimized %v)", st.Minimized)
		}
	}
}

// TestMenuLogoDoesNotRefresh (founder, 2026-12-11): the slide-out menu's
// logo closes the menu; it doesn't refresh.
func TestMenuLogoDoesNotRefresh(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	L := Build(briefing.Demo(now), UIState{DrawerT: 1}, ApproxMeasurer{}, 760, 900, now)
	if h, ok := L.HitTest(80, 26, 0); !ok || h.Action == ActRefresh {
		t.Fatalf("menu logo: %+v", h)
	}
}

// Founder (2026-12-11): arrow keys swap through the tabs (Catch Up, What's
// New, …) in the bar's order and stop at the ends; Up/Down scroll.
func TestArrowKeysWalkTheTabs(t *testing.T) {
	b := briefing.Demo(catchNow)
	tabs := GameTabs(b)
	if len(tabs) < 3 {
		t.Skip("demo has too few tabs")
	}
	st := UIState{Tab: tabs[0].ID}
	if NextTab(b, st, -1) != tabs[0].ID {
		t.Fatal("Left on the first tab stays")
	}
	for i := 0; i+1 < len(tabs); i++ {
		st.Tab = tabs[i].ID
		if got := NextTab(b, st, 1); got != tabs[i+1].ID {
			t.Fatalf("Right from %s: got %d, want %s", tabs[i].Label, got, tabs[i+1].Label)
		}
		st.Tab = tabs[i+1].ID
		if got := NextTab(b, st, -1); got != tabs[i].ID {
			t.Fatalf("Left from %s", tabs[i+1].Label)
		}
	}
	st.Tab = tabs[len(tabs)-1].ID
	if NextTab(b, st, 1) != tabs[len(tabs)-1].ID {
		t.Fatal("Right on the last tab stays")
	}
	if ArrowScroll < 40 {
		t.Fatal("Up/Down scroll step")
	}
}

// TestSearchScopeFollowsQuery (audit 2026-12-14 P1-10): with Honkai: Star
// Rail open, "escape from tarkov" lists Tarkov and never "0 results in
// AFKed for Honkai: Star Rail"; the web links search the query alone.
func TestSearchScopeFollowsQuery(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameKey: "mihoyo-hsr", GameName: "Honkai: Star Rail", State: briefing.StateFresh, Generated: now}
	L := Build(b, UIState{Page: PageSearch, Query: "escape from tarkov"}, ApproxMeasurer{}, 760, 1200, now)
	tx := texts(L)
	if !strings.Contains(tx, "Escape from Tarkov") || strings.Contains(tx, "for Honkai") || strings.Contains(tx, "Nothing in AFKed's intelligence") {
		t.Fatalf("search scope: %s", tx)
	}
	for _, h := range L.Hits {
		if strings.Contains(h.URL, "youtube.com/results") && strings.Contains(h.URL, "Honkai") {
			t.Fatalf("the YouTube link names the open game: %s", h.URL)
		}
	}
	// Searching the open game's own content keeps its scope.
	// The count names the query it's for (audit 2026-12-14 v0.81.1).
	if tx := texts(Build(b, UIState{Page: PageSearch, Query: "relic"}, ApproxMeasurer{}, 760, 1200, now)); !strings.Contains(tx, "0 results for “relic” in Honkai: Star Rail") {
		t.Fatalf("own scope: %s", tx)
	}
}

// TestSearchIgnoresPunctuation (audit 2026-12-14 v0.81.1, acceptance 9):
// "honkai star rail" finds Honkai: Star Rail; "baldurs gate" finds
// Baldur's Gate 3.
func TestSearchIgnoresPunctuation(t *testing.T) {
	for q, want := range map[string]string{"honkai star rail": "Honkai: Star Rail", "Honkai Star Rail": "Honkai: Star Rail", "baldurs gate": "Baldur's Gate 3"} {
		hits := SearchGames(q, 3)
		if len(hits) == 0 || hits[0].Name != want {
			t.Errorf("%q → %v, want %s", q, hits, want)
		}
	}
}

// TestSearchWoWNames (audit 2026-12-14 P1-11): "wow forever", "wow" and
// "warcraft" find World of Warcraft, and "wow forever" opens the Forever
// edition itself.
func TestSearchWoWNames(t *testing.T) {
	first := func(q string) GameHit {
		hs := SearchGames(q, 6)
		if len(hs) == 0 {
			t.Fatalf("%q finds nothing", q)
		}
		return hs[0]
	}
	if h := first("wow forever"); h.Key != "bnet-wow@forever" || h.Name != "WoW Forever" {
		t.Fatalf("wow forever → %+v", h)
	}
	for _, q := range []string{"wow", "warcraft", "world of warcraft"} {
		if h := first(q); h.Key != "bnet-wow" && !strings.HasPrefix(h.Key, "bnet-wow") {
			t.Fatalf("%q → %+v", q, h)
		}
	}
}
