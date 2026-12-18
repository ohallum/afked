package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
)

// contentTexts: the page's content lines, top to bottom.
func contentTexts(L Layout) []string {
	var out []string
	for _, op := range L.Content {
		if op.Kind == OpText {
			out = append(out, op.Text)
		}
	}
	return out
}

func indexOf(lines []string, pred func(string) bool) int {
	for i, l := range lines {
		if pred(l) {
			return i
		}
	}
	return -1
}

// TestDiscoverIsDefault (RT-D29, founder D29, 2026-12-15): Discover is the
// first and default tab for WoW, CoD, PoE 2, Minecraft and GTA V. It opens
// "Back from AFK: N days", then "While you were AFK" with three items. No
// catalog game has a tab labelled "Catch Up" or "What's New".
func TestDiscoverIsDefault(t *testing.T) {
	at := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, g := range []struct{ key, name string }{
		{"bnet-wow", "World of Warcraft"}, {"steam-1938090", "Call of Duty"}, {"ggg-poe2", "Path of Exile 2"},
		{"mojang-minecraft", "Minecraft"}, {"steam-271590", "Grand Theft Auto V"},
	} {
		b := briefing.Demo(at)
		b.GameKey, b.GameName = g.key, g.name
		b.AwayFrom = at.Add(-7 * 24 * time.Hour)
		tabs := GameTabs(b)
		if len(tabs) == 0 || tabs[0].Label != "Discover" || tabs[0].ID != 0 || validTab(b, 0) != 0 {
			t.Fatalf("%s: Discover isn't the first, default tab: %+v", g.key, tabs)
		}
		for _, w := range []float64{400, 760} {
			L := Build(b, UIState{}, ApproxMeasurer{}, w, 1e5, at)
			lines := contentTexts(L)
			back := indexOf(lines, func(s string) bool { return s == "Back from AFK: 7 days" })
			afk := indexOf(lines, func(s string) bool { return s == CatchUpTitle })
			if back < 0 || afk < 0 || back > afk {
				t.Fatalf("%s at %v: want \"Back from AFK: 7 days\" then %q, got %v", g.key, w, CatchUpTitle, lines[:min(len(lines), 12)])
			}
			rows := 0
			for _, h := range L.Hits {
				if h.Action == ActToggle && (h.Tip == "Show details" || h.Tip == "Hide details") {
					rows++
				}
			}
			if rows != 3 {
				t.Fatalf("%s at %v: %q has %d items, want 3", g.key, w, CatchUpTitle, rows)
			}
		}
	}
	// Under a day, or a first session: "Since your last session".
	b := briefing.Demo(at)
	b.AwayFrom = at.Add(-5 * time.Hour)
	if got := awayTitle(b, at); got != "Since your last session" {
		t.Fatalf("under a day: %q", got)
	}
	b.AwayFrom = time.Time{}
	if got := awayTitle(b, at); got != "Since your last session" {
		t.Fatalf("first session: %q", got)
	}
	// No catalog game has a Catch Up or What's New tab.
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range c.Games {
		b := briefing.Demo(at)
		b.GameKey, b.GameName = g.ID, g.Name
		for _, tb := range GameTabs(b) {
			if tb.Label == "Catch Up" || tb.Label == "What's New" {
				t.Errorf("%s (%s) has a %q tab", g.ID, g.Name, tb.Label)
			}
		}
	}
}

// d3Season41: Blizzard's Diablo III post announcing Season 41 (fixture).
func d3Season41(b *briefing.Briefing) {
	pub := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	b.GameKey, b.GameName = "bnet-diablo3", "Diablo III"
	b.Stories = append(b.Stories, briefing.Story{Item: sources.Item{
		ID: "blizzard-d3-news:/en-us/article/24250000/season-41-eternal-conflict", Title: "Season 41: Eternal Conflict",
		Summary:   "Season 41 starts Fri Dec 18, 2026. The Eternal Conflict season theme returns with new Season Journey rewards.",
		URL:       "https://news.blizzard.com/en-us/article/24250000/season-41-eternal-conflict",
		Source:    "Blizzard (Diablo III)",
		Kind:      "official",
		Official:  true,
		Published: pub,
	}})
}

// TestComingUpSeason41 (RT-UP, founder D29, 2026-12-15): Diablo III's
// announced Season 41 (starts Fri Dec 18 2026) reads "Coming up · Season
// 41: Eternal Conflict · Fri Dec 18 · in 3 days" on Dec 15, "Live" on Dec
// 18, and is gone the day after (no end stated).
func TestComingUpSeason41(t *testing.T) {
	dec15 := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(dec15)
	d3Season41(&b)
	ups := briefing.ComingUp(b, dec15)
	if len(ups) != 1 || ComingUpLine(ups[0], dec15) != "Season 41: Eternal Conflict · Fri Dec 18 · in 3 days" {
		t.Fatalf("Dec 15: %+v", ups)
	}
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, dec15)
	lines := contentTexts(L)
	cu := indexOf(lines, func(s string) bool { return s == ComingUpTitle })
	row := indexOf(lines, func(s string) bool { return s == "Season 41: Eternal Conflict · Fri Dec 18 · in 3 days" })
	back := indexOf(lines, func(s string) bool { return strings.HasPrefix(s, "Back from AFK: ") })
	afk := indexOf(lines, func(s string) bool { return s == CatchUpTitle })
	if !(back >= 0 && back < cu && cu+1 == row && (afk < 0 || row < afk)) {
		t.Fatalf("Dec 15: want Back from AFK, then Coming up · Season 41 row, then %q: %v", CatchUpTitle, lines[:min(len(lines), 16)])
	}
	if indexOf(lines[row:], func(s string) bool { return strings.HasPrefix(s, "Blizzard (Diablo III)") }) != 1 {
		t.Fatal("the row credits who announced it")
	}
	opens := false
	for _, h := range L.Hits {
		opens = opens || (h.Action == ActOpen && h.Index == ups[0].Index && h.Tip == "Read the announcement")
	}
	if !opens {
		t.Fatal("the row opens the announcement")
	}
	// Each story once per screen: not a catch-up row as well.
	if n := countIn(L, "season 41"); n != 1 {
		t.Fatalf("Season 41 shown %d times on Discover", n)
	}
	// Narrow: the line wraps, the text stays whole.
	N := Build(b, UIState{}, ApproxMeasurer{}, 400, 1e5, dec15)
	if !strings.Contains(strings.Join(strings.Fields(strings.Join(contentTexts(N), " ")), " "), "Season 41: Eternal Conflict · Fri Dec 18 · in 3 days") {
		t.Fatal("400 px: Coming up row")
	}
	// Dec 17: tomorrow. Dec 18: Live. Dec 19: "Started Fri Dec 18" (no
	// stated end; announced ahead, so a week: QA v0.94.7-RC2). Dec 25: gone.
	dec17 := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	if ups := briefing.ComingUp(b, dec17); len(ups) != 1 || ups[0].When(dec17) != "Fri Dec 18 · tomorrow" {
		t.Fatalf("Dec 17: %+v", ups)
	}
	dec18 := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	if ups := briefing.ComingUp(b, dec18); len(ups) != 1 || ComingUpLine(ups[0], dec18) != "Season 41: Eternal Conflict · Live" {
		t.Fatalf("Dec 18: %+v", ups)
	}
	if !strings.Contains(strings.Join(contentTexts(Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, dec18)), "\n"), "Season 41: Eternal Conflict · Live") {
		t.Fatal("Dec 18: Coming up shows Live")
	}
	dec19 := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	if ups := briefing.ComingUp(b, dec19); len(ups) != 1 || ComingUpLine(ups[0], dec19) != "Season 41: Eternal Conflict · Started Fri Dec 18" {
		t.Fatalf("Dec 19: %+v", ups)
	}
	dec25 := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	if ups := briefing.ComingUp(b, dec25); len(ups) != 0 {
		t.Fatalf("Dec 25: still listed %+v", ups)
	}
	if countIn(Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, dec25), ComingUpTitle) != 0 {
		t.Fatal("Dec 25: an empty Coming up block")
	}
}
