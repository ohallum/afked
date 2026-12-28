package layout

import (
	"afked/internal/intel"
	"afked/internal/nav"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/store"
)

// TestNewsRulesEverySurface (audit 2026-12-14 rules 4, 5 and 9; P0-5,
// P1-9): patch notes from several games, as the audit found them, render
// on every tab with no "Buffed:"/"Nerfed:" prefix, no chapter timestamps,
// no source typos, and no balance line that names nothing; the catch-up
// carries the numbers What's New has.
func TestNewsRulesEverySurface(t *testing.T) {
	cases := []struct {
		key, name string
		items     []sources.Item
		want      []string // in the catch-up
		never     []string // on any tab
	}{
		{"riot-lol", "League of Legends", []sources.Item{
			item("lol", "League of Legends Patch 26.24 Notes", "League of Legends", sources.CatPatch, 5*24*time.Hour,
				"Patch 26.24 balance changes.",
				"Akshan: Damage increased from 8 to 12", "Kai'Sa: Damage reduced from 40 to 35", "Wall Damage reduced from 140 to 120", "Maximum Damage reduced from 220 to 200")},
			[]string{"Akshan", "→ 12"}, []string{"Wall Damage 140", "Maximum Damage 220"}},
		{"steam-1172470", "Apex Legends", []sources.Item{
			item("apex", "Apex Legends Mid-Season Patch Notes", "Apex Legends", sources.CatPatch, 2*24*time.Hour,
				"Balance updates.",
				"Wingman: Damage increased from 45 to 50", "Time to deploy and enter Crpyto's drone increased from 0.3s to 0.6s", "fog density reduced from 2 to 1")},
			[]string{"Wingman"}, []string{"Crpyto"}},
		{"steam-2507950", "Delta Force", []sources.Item{
			item("df", "Delta Force Patch Notes: Season Update", "Delta Force", sources.CatPatch, 3*24*time.Hour,
				"Vehicle and weapon balance.",
				"The vehicle's Secondary Weapon damage increased from 100 to 120", "M4A1: Recoil reduced from 10 to 8", "Deep Space Chrome Barrel: Damage reduced from 30 to 25")},
			[]string{"M4A1"}, []string{"The vehicle's Secondary Weapon damage"}},
		{"bnet-overwatch2", "Overwatch 2", []sources.Item{
			{ID: "ow", Title: "Overwatch - EVERY HUDSON ABILITY | Full Breakdown Guide & Tips", URL: "https://www.youtube.com/watch?v=x", Source: "Creator", Kind: "video", Role: "creator", Category: sources.CatGuide,
				Published: catchNow.Add(-24 * time.Hour), Views: 50000, Highlights: []string{"6:52 STORM PROTECTION [Minor Perk 1]", "7:03 WIRETAP [Minor Perk 2]", "7:51 KNOCKOUT [Major Perk 2]"}}},
			nil, []string{"7:03", "6:52", "7:51"}},
	}
	reTime := regexp.MustCompile(`(^|\s|•)\d{1,2}:\d{2}\s+[A-Z]`)
	for _, c := range cases {
		b := intelBrief(t, c.key, c.name, store.IntelPrefs{}, c.items...)
		var all strings.Builder
		for _, tab := range GameTabs(b) {
			all.WriteString(texts(Build(b, UIState{Tab: tab.ID}, ApproxMeasurer{}, 560, 1e5, catchNow)))
		}
		tx := all.String()
		for _, bad := range append([]string{"Buffed:", "Nerfed:"}, c.never...) {
			if strings.Contains(tx, bad) {
				t.Errorf("%s shows %q", c.name, bad)
			}
		}
		if reTime.MatchString(tx) {
			t.Errorf("%s shows a chapter timestamp: %q", c.name, reTime.FindString(tx))
		}
		cu := texts(Build(b, UIState{}, ApproxMeasurer{}, 560, 1e5, catchNow))
		for _, w := range c.want {
			if !strings.Contains(cu, w) {
				t.Errorf("%s catch-up lacks %q:\n%s", c.name, w, cu)
			}
		}
	}
}

// TestMetaOnlyMeta (audit 2026-12-14 P1-4): a hardware story whose
// headline ends "in Counter-Strike" is not CS2's meta; with nothing else,
// Meta says so honestly and keeps the YouTube way in.
func TestMetaOnlyMeta(t *testing.T) {
	// CS2's own menu has no Meta (Smokes & Lineups, Strategies…); the Meta
	// page's filtering is checked with the standard tabs.
	navFor = func(string) (nav.Game, bool) { return nav.Game{}, false }
	defer func() { navFor = nav.For }()
	foot := item("pcg", "You use this 3D-printed mouse with your foot, and I really wanna try this in Counter-Strike", "PC Gamer", "", 4*24*time.Hour,
		"A foot-operated mouse for players with mobility issues.")
	b := briefing.Build(briefing.Input{GameKey: "steam-730", GameName: "Counter-Strike 2", Items: []sources.Item{foot}, Now: catchNow, CachedAt: catchNow,
		Intel: catalog.ProfileFor("steam-730"), Settings: store.Settings{FirstRunLookbackD: 30}})
	b.YouTubeMeta = "https://www.youtube.com/results?search_query=cs2+meta"
	tx := texts(Build(b, UIState{Tab: tabID("meta")}, ApproxMeasurer{}, 560, 1e5, catchNow))
	if strings.Contains(tx, "3D-printed mouse") {
		t.Fatal("a hardware story is on Meta")
	}
	for _, want := range []string{"No meta content for", "builds & meta on YouTube"} {
		if !strings.Contains(tx, want) {
			t.Fatalf("missing %q in %s", want, tx)
		}
	}
	// A real CS2 meta story still lands there ("counter-strafing" is not the game's name).
	b = intelBrief(t, "steam-730", "Counter-Strike 2", store.IntelPrefs{}, item("tier", "CS2 rifle tier list: the best AK-47 and M4 picks", "HLTV", "", 24*time.Hour, "Rankings."))
	if tx := texts(Build(b, UIState{Tab: tabID("meta")}, ApproxMeasurer{}, 560, 1e5, catchNow)); !strings.Contains(tx, "tier list") || strings.Contains(tx, "No meta content") {
		t.Fatal("a tier list stays on Meta")
	}
}

// TestHeaderNeverFalselyChecking (audit 2026-12-14 P1-6): a failed check
// with nothing saved says so; "Checking what changed…" only while one runs.
func TestHeaderNeverFalselyChecking(t *testing.T) {
	b := briefing.Build(briefing.Input{GameKey: "steam-1245620", GameName: "ELDEN RING", Now: catchNow, Offline: true,
		Intel: catalog.ProfileFor("steam-1245620"), Settings: store.Settings{FirstRunLookbackD: 30}})
	tx := texts(Build(b, UIState{}, ApproxMeasurer{}, 560, 1e5, catchNow))
	if strings.Contains(tx, "Checking what changed") || !strings.Contains(tx, "Couldn't") {
		t.Fatalf("a failed check shows as checking (state %v): %s", b.State, tx)
	}
}

// TestEmptyCatchUpExplains (audit 2026-12-14 P1-5): TFT's and
// Hearthstone's checks succeeded with no items; Catch Up says why instead
// of a bare "All caught up" over a blank page.
func TestEmptyCatchUpExplains(t *testing.T) {
	b := briefing.Build(briefing.Input{GameKey: "riot-tft", GameName: "Teamfight Tactics", Now: catchNow, CachedAt: catchNow,
		Intel: catalog.ProfileFor("riot-tft"), Settings: store.Settings{FirstRunLookbackD: 30}})
	tx := texts(Build(b, UIState{}, ApproxMeasurer{}, 560, 1e5, catchNow))
	if !strings.Contains(strings.ReplaceAll(tx, "\n", " "), "Teamfight Tactics' news sources just now: nothing from the last 30 days") {
		t.Fatalf("an empty check doesn't explain itself: %s", tx)
	}
	if cat, err := catalog.Load(); err == nil {
		for _, id := range []string{"riot-tft", "bnet-hearthstone"} {
			official := false
			for _, f := range cat.LookupKey(id).Feeds {
				official = official || f.Kind == "official"
			}
			if !official {
				t.Errorf("%s has no official news source", id)
			}
		}
	}
}

// TestWatchEmptyExplains (audit 2026-12-14 P1-7): with no videos, Watch
// says why first and the YouTube/Twitch links follow, never a bare "No
// recent videos" under them.
// A game with no top-creators snapshot: a key no catalog game has, so the
// weekly creators job can't fill it (2026-12-15 it added Dead by Daylight's
// creators; 2026-12-24 Stardew Valley's, which this test used, and the
// gate failed on main's data, not the app).
func TestWatchEmptyExplains(t *testing.T) {
	b := briefing.Build(briefing.Input{GameKey: "test-no-creators", GameName: "Stardew Valley", Now: catchNow, CachedAt: catchNow,
		Items:    []sources.Item{item("p", "Stardew Valley 1.6.16 patch", "Steam", sources.CatPatch, 24*time.Hour, "Fixes.")},
		Intel:    catalog.ProfileFor("steam-413150"),
		Settings: store.Settings{FirstRunLookbackD: 30}})
	tx := texts(Build(b, UIState{Tab: tabID("media")}, ApproxMeasurer{}, 560, 1e5, catchNow))
	// No video came at all: it says AFKed follows no channel or couldn't
	// reach it, never "nothing in 30 days" (audit v0.86).
	i, j := strings.Index(tx, "doesn't follow a video channel for Stardew Valley yet"), strings.Index(tx, "on YouTube ↗")
	if i < 0 || j < 0 || i > j || strings.Contains(tx, "No recent videos") {
		t.Fatalf("empty Watch: %s", tx)
	}
}

// TestReadTimeOneFigure (audit 2026-12-14 P2): the header's "N min read"
// and the body's "N minutes away" are the same number.
func TestReadTimeOneFigure(t *testing.T) {
	b := briefing.Demo(catchNow)
	tx := texts(Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, catchNow))
	h := regexp.MustCompile(`(\d+) min read`).FindStringSubmatch(tx)
	a := regexp.MustCompile(`You're (\d+) minutes? away`).FindStringSubmatch(strings.ReplaceAll(tx, "\n", " "))
	if h == nil || a == nil || h[1] != a[1] {
		t.Fatalf("read time: header %v, body %v", h, a)
	}
}

// TestPatchCardWholeLines (audit 2026-12-14, rules 3 and 4): a voice-line
// removal isn't a nerf, and the patch card shows whole lines before ones
// the source cut off.
func TestPatchCardWholeLines(t *testing.T) {
	b := intelBrief(t, "riot-valorant", "VALORANT", store.IntelPrefs{},
		item("v", "VALORANT Patch Notes 11.11", "VALORANT (Riot)", sources.CatPatch, 3*24*time.Hour, "Agent and weapon updates.",
			"We’ve removed some lines from Agents who say the word “hush” in their voice lines because players found them confusing in combat",
			"Warden: Fire rate increased from 6.5 to 7 rounds per second",
			"Warden: Wall penetration increased from Medium to High"))
	for _, st := range b.Stories {
		for _, f := range st.Facts {
			if strings.Contains(f.Text, "hush") && f.Kind == "nerf" {
				t.Fatalf("voice lines marked a nerf: %+v", f)
			}
		}
	}
}

// TestWatchEmptyHonest (audit v0.86: 12 games said "nothing … from the last
// 30 days" with no channel followed): "nothing in 30 days" only when the
// sources did return videos, all older.
func TestWatchEmptyHonest(t *testing.T) {
	old := item("v", "Dead by Daylight killer tier list", "Otzdarva", sources.CatVideo, 60*24*time.Hour)
	old.Kind, old.Role, old.Views = "video", "creator", 1000
	b := briefing.Build(briefing.Input{GameKey: "steam-381210", GameName: "Dead by Daylight", Now: catchNow, CachedAt: catchNow,
		Items: []sources.Item{old, item("p", "Dead by Daylight patch 9.4.0", "Steam", sources.CatPatch, 24*time.Hour, "Killer changes.")},
		Intel: catalog.ProfileFor("steam-381210"), Settings: store.Settings{FirstRunLookbackD: 30}})
	if b.VideosSeen != 1 {
		t.Fatalf("videos seen %d", b.VideosSeen)
	}
	b.TopVideos, b.Creators = nil, nil
	ops, _, _ := watchTab(ApproxMeasurer{}, b, UIState{}, 560, catchNow)
	tx := texts(Layout{Content: ops})
	if !strings.Contains(tx, "No creator videos about Dead by Daylight in the last 14 days (the newest is") || strings.Contains(tx, "nothing about") || strings.Contains(tx, "doesn't follow") {
		t.Fatalf("old videos only: %s", tx)
	}
}

// TestWatchFromYouTubeSearch: content audit 2026-12-14 §5. Eleven games
// said "nothing in 30 days"; AFKed's daily YouTube search fills Watch with
// the week's most-viewed videos from any creator, labelled as such.
func TestWatchFromYouTubeSearch(t *testing.T) {
	file := []byte(`{"steam-381210":{"updated":"` + catchNow.Add(-6*time.Hour).Format(time.RFC3339) + `","videos":[
	 {"id":"a1","title":"Dead by Daylight new killer guide","channel":"Otzdarva","views":410000,"via":"search","published":"` + catchNow.Add(-48*time.Hour).Format(time.RFC3339) + `","thumb":"https://i.ytimg.com/vi/a1/hq.jpg"},
	 {"id":"b2","title":"Dead by Daylight best perks this patch","channel":"Hens","views":120000,"published":"` + catchNow.Add(-72*time.Hour).Format(time.RFC3339) + `","thumb":"https://i.ytimg.com/vi/b2/hq.jpg"}]}}`)
	vids := sources.TopVideoItems(file, "steam-381210", catchNow)
	if len(vids) != 2 {
		t.Fatalf("videos from the file: %d", len(vids))
	}
	b := briefing.Build(briefing.Input{GameKey: "steam-381210", GameName: "Dead by Daylight", Now: catchNow, CachedAt: catchNow,
		Items: vids, Intel: catalog.ProfileFor("steam-381210"), Settings: store.Settings{FirstRunLookbackD: 30}})
	ops, _, _ := watchTab(ApproxMeasurer{}, b, UIState{}, 560, catchNow)
	tx := texts(Layout{Content: ops})
	if strings.Contains(tx, "nothing about") || strings.Contains(tx, "doesn't follow") {
		t.Fatalf("false empty state with videos found: %s", tx)
	}
	if !strings.Contains(tx, "From YouTube search") {
		t.Fatalf("search videos not labelled: %s", tx)
	}
}

// TestNoMinutesAwayWhenFew: content audit 2026-12-14 §7. "You're N
// minutes away from being caught up" only with more than three real rows,
// never beside "All caught up".
func TestNoMinutesAwayWhenFew(t *testing.T) {
	b := briefing.Build(briefing.Input{GameKey: "steam-271590", GameName: "Grand Theft Auto V", Now: catchNow, CachedAt: catchNow,
		Items:    []sources.Item{item("a", "GTA Online weekly bonuses: 4X GTA$ on Junk Energy Skydives", "Rockstar", sources.CatEvent, 5*time.Hour, "Through Dec 16.")},
		Settings: store.Settings{FirstRunLookbackD: 30}})
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, catchNow)
	if strings.Contains(allText(L), "away from being caught up") {
		t.Fatal("minutes-away line with one story")
	}
}

// TestSlayTheSpire2IsItsOwnGame: v0.90 test (Obie approved, 2026-12-14).
// "slay the spire 2" finds Slay the Spire 2 first; its news stays out of
// Slay the Spire.
func TestSlayTheSpire2IsItsOwnGame(t *testing.T) {
	hits := SearchGames("slay the spire 2", 3)
	if len(hits) == 0 || hits[0].Key != "steam-2868840" {
		t.Fatalf("search: %+v", hits)
	}
	cat, _ := catalog.Load()
	g := cat.LookupKey("steam-646570")
	terms, other := sources.GameTermsForKey(cat, g, "steam-646570")
	for _, title := range []string{"Neowsletter: December beta branch notes", "Slay the Spire 2 Early Access patch 0.115"} {
		if !sources.AboutAnotherGame(sources.Item{Title: title, Official: true, Role: "official"}, terms, other) {
			t.Errorf("%q stayed in Slay the Spire", title)
		}
	}
}

// TestNoCheckingBesideStories: B23 (v0.90 test, 2026-12-14).
func TestNoCheckingBesideStories(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	for _, st := range []briefing.State{briefing.StateRefreshing, briefing.StateLoading} {
		b.State, b.CachedAt = st, time.Time{}
		ops, _ := awayHeader(ApproxMeasurer{}, b, 520, now)
		for _, op := range ops {
			if strings.HasPrefix(op.Text, "Checking what changed") {
				t.Errorf("state %v: %q beside %d stories", st, op.Text, len(b.Stories))
			}
		}
	}
}

// TestNoGameplaySaysSo (R1, 2026-12-15): news came in but none of it is a
// gameplay change: no card, one line saying so.
func TestNoGameplaySaysSo(t *testing.T) {
	b := briefing.Build(briefing.Input{GameKey: "steam-440", GameName: "Team Fortress 2", Now: catchNow, CachedAt: catchNow,
		Items:    []sources.Item{item("s", "Community spotlight: the hats of the week", "Steam", sources.CatNews, 24*time.Hour, "Fan art.")},
		Settings: store.Settings{FirstRunLookbackD: 30}})
	tx := texts(Build(b, UIState{}, ApproxMeasurer{}, 560, 1e5, catchNow))
	if b.NewsCount() > 0 && (!strings.Contains(tx, NoGameplayLine) || strings.Contains(tx, "The 30-second catch-up")) {
		t.Fatalf("no-gameplay briefing:\n%s", tx)
	}
}

// TestTimeToPlayShowsTheSeasonalLogo (founder, 2026-12-15): the Time to
// Play animation carries the season's logo theme, as the header and the
// loading screen do.
func TestTimeToPlayShowsTheSeasonalLogo(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	count := func(logo string) int {
		st := UIState{Exiting: true, ExitT: ExitDur * 0.3, Logo: logo}
		if logo == "" {
			st.Logo = LogoOriginal
		}
		L := Build(b, st, ApproxMeasurer{}, 560, 960, now)
		return len(L.Top) // the animation's own layer (the page header has its own logo)
	}
	themed := SeasonalLogo(time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)) // December: the Christmas theme
	if themed == "" || !LogoAnimated(themed) {
		t.Fatalf("no seasonal logo for December: %q", themed)
	}
	if count(themed) <= count("") {
		t.Errorf("the %s theme adds nothing to the Time to Play animation", themed)
	}
}

// TestNoSentenceTwiceOnAScreen (R6, 2026-12-15, the live gate: Rocket
// League's "Season Start" line twice in What's New, from two stories'
// text): a sentence is drawn once per screen, whichever field it's in.
func TestNoSentenceTwiceOnAScreen(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	line := "Season Start - December 14, 2026 @ 9am PT / 5pm UTC."
	var b briefing.Briefing
	b.GameName, b.GameKey, b.CachedAt = "Rocket League", "steam-252950", now
	for i, title := range []string{"Season 21 is live", "Season 21 Rocket Pass revealed"} {
		var s briefing.Story
		s.ID, s.Title, s.Section, s.Published = fmt.Sprint(i), title, intel.Updates, now.Add(-time.Hour)
		s.Summary = line + " " + title + " brings new things to try."
		b.Stories = append(b.Stories, s)
	}
	// The latest-patch block at the top of What's New says it too.
	pt := b.Stories[0]
	pt.ID, pt.Title, pt.Category = "p", "Rocket League Season 21 patch notes", sources.CatPatch
	b.LatestPatch, b.LatestPatchNew = &pt, true
	for _, sc := range Render(b, now) {
		all := strings.Join(sc.Content, " ")
		if n := strings.Count(all, "Season Start"); n > 1 {
			t.Errorf("%s: the shared sentence is drawn %d times", sc.Tab.Label, n)
		}
	}
}
