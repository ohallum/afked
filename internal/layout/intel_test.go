package layout

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
	"afked/internal/store"
)

func intelBrief(t *testing.T, key, name string, prefs store.IntelPrefs, items ...sources.Item) briefing.Briefing {
	t.Helper()
	p := catalog.ProfileFor(key)
	if p == nil {
		t.Fatalf("%s: no profile", key)
	}
	return briefing.Build(briefing.Input{GameKey: key, GameName: name, Items: items, Now: catchNow, Intel: p, IntelPrefs: prefs,
		Settings: store.Settings{FirstRunLookbackD: 30}})
}

func item(id, title, src string, cat sources.Category, h time.Duration, extra ...string) sources.Item {
	it := sources.Item{ID: id, Title: title, URL: "https://example.com/" + id, Source: src, Kind: "press", Role: "site", Category: cat, Published: catchNow.Add(-h)}
	if len(extra) > 0 {
		it.Summary = extra[0]
	}
	if len(extra) > 1 {
		it.Highlights = extra[1:]
	}
	return it
}

func texts(L Layout) string {
	var b strings.Builder
	for _, op := range append(append(append([]Op{}, L.Header...), L.Content...), L.Top...) {
		if op.Kind == OpText {
			b.WriteString(op.Text + "\n")
		}
	}
	return b.String()
}

// TestDiscoverIsBuiltForTheGame (founder brief 2026-12-12): Catch Up shows
// the game's own primary categories in its own words, answers first, the
// mode filter keeps Warzone advice away from Zombies, and a game with no
// matching content shows no empty module.
func TestDiscoverIsBuiltForTheGame(t *testing.T) {
	// Call of Duty: a loadout, a Zombies guide, Double XP and a patch.
	b := intelBrief(t, "steam-1938090", "Call of Duty", store.IntelPrefs{},
		item("a", "Best Warzone long range loadout after the Reloaded update", "Dot Esports", sources.CatGuide, 3*time.Hour, "The meta long range build."),
		item("b", "Black Ops 7 Zombies Easter egg guide: how to get the wonder weapon", "Dot Esports", sources.CatGuide, 5*time.Hour),
		item("c", "Double XP weekend is live across Black Ops 7 and Warzone", "Call of Duty", sources.CatEvent, 2*time.Hour),
		item("d", "Black Ops 7 and Warzone patch notes: SMG nerfs and AR buffs", "Call of Duty", sources.CatPatch, 1*time.Hour))
	ts := b.IntelTopics(nil, "", catchNow)
	if len(ts) == 0 {
		t.Fatal("no intelligence topics for Call of Duty")
	}
	got := map[string]bool{}
	for _, tp := range ts {
		got[tp.Topic.ID] = true
	}
	for _, want := range []string{"loadouts", "xp", "patch"} {
		if !got[want] {
			t.Errorf("CoD topic %s missing; have %v", want, got)
		}
	}
	// Mode filter: Zombies hides the Warzone loadout, keeps the Zombies guide.
	for _, tp := range b.IntelTopics(nil, "Zombies", catchNow) {
		for _, r := range tp.Rows {
			if r.Story != nil && strings.Contains(r.Story.Title, "Warzone long range") {
				t.Fatal("Warzone loadout shown with the Zombies filter")
			}
		}
	}
	L := Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, catchNow)
	tx := texts(L)
	if !strings.Contains(tx, "For Call of Duty") || !strings.Contains(tx, "Best Loadouts") {
		t.Fatalf("Catch Up has no Call of Duty intelligence module:\n%s", tx)
	}
	// Call of Duty switches by title (MW4, BO7, WZ… since v0.89), not mode.
	if !strings.Contains(tx, "Warzone") || !strings.Contains(tx, "BO7") || !strings.Contains(tx, "WZ") {
		t.Fatalf("no mode switch for Call of Duty:\n%s", tx)
	}

	// WoW Forever: the founder's hotfix article lands in Patch Notes with
	// every change named; farming and raid guides land in their topics.
	w := intelBrief(t, "bnet-wow@forever", "WoW Forever", store.IntelPrefs{Topic: "patch"},
		item("h", "Mage and Priest Shields Buffed in Latest Hotfixes for WoW: Forever", "Wowhead", sources.CatNews, 2*time.Hour, "",
			"Mage Ice Barrier shield increased by 10% to 20% at lower ranks", "Priest Power Word: Shield shield increased by 6.9% down to 30% at lower ranks", "Warlock Drain Life healing increased by 20%"),
		item("f", "Best gold farming spots at level 60 in WoW Forever", "Wowhead", sources.CatGuide, 6*time.Hour, "Where to farm cloth, herbs and gold solo at level 60, with mob levels and routes.", "Felwood satyrs drop Felcloth and Runecloth."),
		item("r", "Hyjal Summit raid guide: every boss in WoW Forever", "Wowhead", sources.CatGuide, 8*time.Hour, "Boss abilities, roles and loot for the 20-player raid.", "Tanks swap at three stacks of Doom."))
	if p := w.IntelTopics(nil, "", catchNow); len(p) == 0 || p[0].Topic.ID != "patch" || !strings.HasPrefix(p[0].Rows[0].Story.Line(), "▲ ") {
		t.Fatalf("hotfix not in Patch Notes with every change named: %+v", p)
	}
	wt := map[string]int{}
	for _, tp := range w.IntelTopics(nil, "", catchNow) {
		wt[tp.Topic.ID] = len(tp.Rows)
	}
	if wt["farming"] == 0 || wt["raids"] == 0 {
		t.Fatalf("WoW Forever topics: %v", wt)
	}
	// No profile, no module.
	nb := b
	nb.Intel = nil
	if strings.Contains(texts(Build(nb, UIState{}, ApproxMeasurer{}, 760, 1e5, catchNow)), "For Call of Duty") {
		t.Fatal("module without a profile")
	}
}

// Story-driven games hide possible spoilers by default.
func TestSpoilersHiddenByDefault(t *testing.T) {
	b := intelBrief(t, "steam-1245620", "ELDEN RING", store.IntelPrefs{},
		item("s", "Elden Ring secret ending explained: the true ending and who dies", "PC Gamer", sources.CatGuide, 2*time.Hour))
	tx := texts(Build(b, UIState{}, ApproxMeasurer{}, 760, 1e5, catchNow))
	if strings.Contains(tx, "who dies") {
		t.Fatal("spoiler shown in the intelligence module")
	}
}

// Founder, 2026-12-12: the game's topic tabs show names only, no counts
// (they read like unread badges).
func TestIntelTabsHaveNoCounts(t *testing.T) {
	re := regexp.MustCompile(`\s\d+$`)
	for _, o := range intelChipTexts(t) {
		if re.MatchString(o) {
			t.Fatalf("tab with a count: %q", o)
		}
	}
}

func intelChipTexts(t *testing.T) []string {
	b := intelBrief(t, "steam-1938090", "Call of Duty", store.IntelPrefs{},
		item("a", "Best Warzone long range loadout after the Reloaded update", "Dot Esports", sources.CatGuide, 3*time.Hour, "The meta long range build."),
		item("a2", "Best SMG loadout for close range", "Dexerto", sources.CatGuide, 4*time.Hour),
		item("c", "Double XP weekend is live across Black Ops 7 and Warzone", "Call of Duty", sources.CatEvent, 2*time.Hour),
		item("d", "Black Ops 7 and Warzone patch notes: SMG nerfs and AR buffs", "Call of Duty", sources.CatPatch, 1*time.Hour))
	L := Build(b, UIState{Expanded: map[int]bool{}}, ApproxMeasurer{}, 760, 3000, catchNow)
	var out []string
	for _, h := range L.Hits {
		if h.Action == ActIntelTopic {
			out = append(out, h.Tip)
		}
	}
	for _, o := range L.Content {
		if o.Kind == OpText {
			for _, tp := range b.IntelTopics(nil, "", catchNow) {
				if strings.HasPrefix(o.Text, tp.Topic.Label) {
					out = append(out, o.Text)
				}
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("no topic tabs drawn")
	}
	return out
}

// TestSpoilerWordsAreStoryWords (audit 2026-12-14 P2, Destiny 2): news
// that uses "ending" as a verb or "reveals" for a feature isn't masked;
// story spoilers still are.
func TestSpoilerWordsAreStoryWords(t *testing.T) {
	for _, news := range []string{"Destiny 2 devs found out support was ending when players did", "Bungie reveals the next raid's release date", "Who is ready for the new season?"} {
		if catalog.SpoilerWords.MatchString(news) {
			t.Errorf("masked as a spoiler: %q", news)
		}
	}
	for _, sp := range []string{"Elden Ring secret ending explained", "The Final Shape campaign ending: who dies", "Story reveal: the traitor's identity revealed"} {
		if !catalog.SpoilerWords.MatchString(sp) {
			t.Errorf("not masked: %q", sp)
		}
	}
}

// TestTitlesNoneMeansAll (founder, 2026-12-14: "for COD, when I unclick
// all of them it goes away, it needs to show all"): switching the last
// title off shows every title, not the install's defaults and not
// nothing; every headline passes the filter.
func TestTitlesNoneMeansAll(t *testing.T) {
	ps := &catalog.PinSet{Filter: true, Values: []string{"Black Ops 7", "Warzone", "Modern Warfare 4"},
		Terms:    map[string][]string{"Black Ops 7": {"BO7"}, "Warzone": {"Warzone"}, "Modern Warfare 4": {"MW4"}},
		Defaults: map[string][]string{"bo7": {"Black Ops 7", "Warzone"}}}
	pins := ToggleTitle([]string{"Warzone"}, ps.Values, "Warzone") // the last one off
	if len(pins) != 1 || pins[0] != catalog.AllTitles {
		t.Fatalf("pins %v", pins)
	}
	if got := ps.Chosen(pins, "bo7"); got != nil {
		t.Fatalf("none on must mean every title, got %v (the defaults)", got)
	}
	if !ps.Keeps(pins, "MW4 weapon tuning") || !ps.Keeps(pins, "BO7 Season 2") {
		t.Fatal("with every title shown, nothing is filtered")
	}
	// From "all", clicking one switches that one off; the rest stay.
	if got := ToggleTitle(nil, ps.Values, "Warzone"); len(got) != 2 {
		t.Fatalf("from all: %v", got)
	}
}

// TestTopicsMultiSelect (founder, 2026-12-14: "need to be able to click
// on or click off and click multiple"): topics toggle; several can be on;
// none on shows every topic.
func TestTopicsMultiSelect(t *testing.T) {
	p := store.IntelPrefs{}
	p = ToggleTopic(p, "builds")
	p = ToggleTopic(p, "farming")
	if len(p.Topics) != 2 {
		t.Fatalf("two on: %v", p.Topics)
	}
	p = ToggleTopic(p, "builds")
	if len(p.Topics) != 1 || p.Topics[0] != "farming" {
		t.Fatalf("click off: %v", p.Topics)
	}
	p = ToggleTopic(p, "farming")
	if len(p.Topics) != 0 {
		t.Fatalf("all off: %v", p.Topics)
	}
	ts := []briefing.IntelTopic{{Topic: catalog.Topic{ID: "builds"}}, {Topic: catalog.Topic{ID: "farming"}}, {Topic: catalog.Topic{ID: "raids"}}}
	b := briefing.Briefing{}
	if shown, _ := intelShownTopics(b, ts); len(shown) != 3 {
		t.Fatalf("none on shows every topic: %v", shown)
	}
	b.IntelPrefs.Topics = []string{"farming", "raids"}
	if shown, n := intelShownTopics(b, ts); len(shown) != 2 || n != 2 {
		t.Fatalf("two on: %v (%d rows each)", shown, n)
	}
}

// TestFeedbackBanner (founder, 2026-12-14): the feedback page opens with
// a banner, and it never states a made-up share of players.
func TestFeedbackBanner(t *testing.T) {
	L := Build(briefing.Briefing{GameName: "WoW Forever"}, UIState{Page: PageFeedback, Pulse: PulseUI{}}, ApproxMeasurer{}, 760, 1400, time.Now())
	first := ""
	for _, o := range L.Content {
		if o.Kind == OpText && first == "" {
			first = o.Text
		}
	}
	if !strings.HasPrefix(PulseBanner, first) || first == "" {
		t.Fatalf("first line %q", first)
	}
	if regexp.MustCompile(`\d+\s*(out of|in|/)\s*\d+|%`).MatchString(PulseBanner) {
		t.Fatal("no invented statistics")
	}
}

// TestTopicsAreSeparateBlocks (founder, 2026-12-14, WoW Forever: "the
// article / catch up briefings need to be [separated], it feels like one big
// mesh"): with several topics shown, each has a real heading (not a small
// grey label) and a rule sets it apart from the one above.
func TestTopicsAreSeparateBlocks(t *testing.T) {
	b := intelBrief(t, "steam-1938090", "Call of Duty", store.IntelPrefs{},
		item("a", "Best Warzone long range loadout after the Reloaded update", "Dot Esports", sources.CatGuide, 3*time.Hour, "The meta long range build."),
		item("b", "Black Ops 7 Zombies Easter egg guide: how to get the wonder weapon", "Dot Esports", sources.CatGuide, 5*time.Hour),
		item("d", "Black Ops 7 and Warzone patch notes: SMG nerfs and AR buffs", "Call of Duty", sources.CatPatch, 1*time.Hour))
	ts := b.IntelTopics(nil, "", catchNow)
	shown, _ := intelShownTopics(b, ts)
	if len(shown) < 2 {
		t.Skip("one topic only")
	}
	ops, _, _ := intelModule(ApproxMeasurer{}, b, UIState{}, nil, 620, catchNow)
	heads, markers := 0, 0
	for _, op := range ops {
		for _, ti := range shown {
			if op.Kind == OpText && op.Text == ts[ti].Topic.Label && op.Font == FontHeadline {
				heads++
			}
		}
		if op.Kind == OpRoundRect && op.W == 3 && op.Fill == TokBrandAfkPurple {
			markers++
		}
	}
	if heads != len(shown) || markers != len(shown) {
		t.Fatalf("%d topics, %d headings, %d markers", len(shown), heads, markers)
	}
}

// TestReadStoriesLoseNew (founder, 2026-12-14: "the new things should no
// longer have the new bubble by it when I click it").
func TestReadStoriesLoseNew(t *testing.T) {
	b := intelBrief(t, "steam-1938090", "Call of Duty", store.IntelPrefs{},
		item("a", "Best Warzone long range loadout after the Reloaded update", "Dot Esports", sources.CatGuide, 3*time.Hour, "The meta long range build."),
		item("b", "Black Ops 7 Zombies Easter egg guide: how to get the wonder weapon", "Dot Esports", sources.CatGuide, 5*time.Hour))
	count := func(b briefing.Briefing) int {
		ops, _, _ := intelModule(ApproxMeasurer{}, b, UIState{}, nil, 620, catchNow)
		n := 0
		for _, op := range ops {
			if op.Kind == OpText && op.Text == "NEW" {
				n++
			}
		}
		return n
	}
	if count(b) == 0 {
		t.Skip("no NEW rows")
	}
	b.Viewed = map[string]bool{}
	for _, s := range b.Stories {
		for _, id := range briefing.ViewIDs(s) {
			b.Viewed[id] = true
		}
	}
	if n := count(b); n != 0 {
		t.Fatalf("%d read stories still say NEW", n)
	}
}
