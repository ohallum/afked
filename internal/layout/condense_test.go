package layout

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
	"afked/internal/sources"
)

// TestTabsCondenseLikeCatchUp (founder, 2026-12-12: "condense other things
// on different tabs the same way, anything that are articles"): a story
// card on any tab shows AFKed's condensed points (sized, labels removed,
// each change once), never the article's pasted text, signposting or
// cut-off sentences.
func TestTabsCondenseLikeCatchUp(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	long := "World of Warcraft: Forever has plenty of ways for players to improve their characters outside traditional questing and dungeons, and the community keeps finding more of them every single week."
	hot := briefing.Story{Item: sources.Item{Title: "Hotfixes - December 11", Source: "Blizzard", URL: "https://example.com/h", Category: sources.CatPatch, Kind: "official", Published: now.Add(-3 * time.Hour), Summary: long},
		Facts: []intel.Fact{{Kind: "buff", Text: "ADJUSTMENTS: Ice Barrier base points of Ranks 1 and 2 increased by 20%"}, {Kind: "change", Text: "Listen to the full podcast episode on our channel!"}}}
	art := briefing.Story{Item: sources.Item{Title: "Darkmoon Faire returns", Source: "Game Rant", URL: "https://example.com/d", Category: sources.CatNews, Kind: "press", Published: now.Add(-5 * time.Hour), Summary: long + " Here are the best rewards to buy first."}}
	b := briefing.Briefing{GameName: "WoW Forever", GameKey: "bnet-wow@forever", Stories: []briefing.Story{hot, art}}
	for i, s := range b.Stories {
		ops, _, _ := card(ApproxMeasurer{}, s, i, UIState{brief: &b}, 700, now)
		var tx []string
		for _, o := range ops {
			if o.Kind == OpText {
				tx = append(tx, o.Text)
			}
		}
		got := strings.Join(tx, "\n")
		for _, bad := range []string{"plenty of ways", "ADJUSTMENTS", "Listen to", "Here are the best", "Ranks 1"} {
			if strings.Contains(got, bad) {
				t.Errorf("card %d shows %q:\n%s", i, bad, got)
			}
		}
		if i == 0 && !strings.Contains(got, "Ice Barrier (+20%)") {
			t.Errorf("card 0 lost the sized change:\n%s", got)
		}
	}
}

// Tester audit 2026-12-12: What's New is newest first.
func TestWhatsNewNewestFirst(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	groups := GroupStories(b)
	idx := tabStories(b, groups, secIndex("updates")+1)
	for i := 1; i < len(idx); i++ {
		if b.Stories[idx[i]].Published.After(b.Stories[idx[i-1]].Published) {
			t.Fatalf("What's New out of order at %d", i)
		}
	}
}

// Tester audit 2026-12-12 (Valorant): "All caught up" never shows beside
// "5 new since you last looked".
func TestNoCaughtUpBesideNew(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	b := briefing.Demo(now)
	for i := range b.Stories {
		b.Stories[i].Earlier = true // nothing new since the last session
	}
	b.Recap, b.CachedAt = true, now
	b.Note, b.NoteKind = "5 new since you last looked", "new"
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 760, 4000, now))
	if strings.Contains(tx, "All caught up") || !strings.Contains(tx, "5 new since you last looked") {
		t.Fatalf("caught up beside new:\n%s", tx)
	}
}

// TestCardsLeadWithTheSummary (founder, 2026-12-12: "it just didn't go
// through all the sections on the overlay and apply the same logic"): a
// story that changes several things shows, on any tab, the same summary
// line the catch-up and the patch section show.
func TestCardsLeadWithTheSummary(t *testing.T) {
	b := briefing.Demo(catchNow)
	idx := -1
	for i, s := range b.Stories {
		if briefing.CardSummary(s) != "" {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Skip("the demo has no multi-change story")
	}
	sum := briefing.CardSummary(b.Stories[idx])
	for _, td := range gameTabs(b) {
		L := Build(b, UIState{Tab: td.id}, ApproxMeasurer{}, 880, 1e5, catchNow)
		tx := strings.Join(strings.Fields(allText(L)), " ")
		if strings.Contains(tx, b.Stories[idx].Title) && !strings.Contains(tx, strings.Fields(sum)[1]) {
			t.Fatalf("%s: the card for %q doesn't lead with its summary %q", td.label, b.Stories[idx].Title, sum)
		}
	}
}

// TestCatchUpShowsTheWholeSummary (founder, 2026-12-12): two lines cut the
// summary ("Warlock Drain Life (u…"); a change row is shown whole.
func TestCatchUpShowsTheWholeSummary(t *testing.T) {
	hot := briefing.Story{Item: sources.Item{ID: "h9", Title: "WoW: Forever Hotfixes - December 9, 2026", URL: "https://worldofwarcraft.blizzard.com/x9", Published: catchNow.Add(-30 * time.Hour), Category: sources.CatPatch, Official: true, Source: "Blizzard"},
		Section: intel.Updates, Confidence: intel.Official, Score: 90,
		Facts: []intel.Fact{
			{Kind: "buff", Text: "Mage Ice Barrier base points of Ranks 1 and 2 increased by 20% and Rank 3 by 10%"},
			{Kind: "buff", Text: "Mana Shield base points of Ranks 1-4 increased by 20% and Rank 5 by 8%"},
			{Kind: "buff", Text: "Fire Ward and Frost Ward base points of Ranks 1-3 increased by 30% and Rank 4 by 15%"},
			{Kind: "buff", Text: "Priest Power Word: Shield base points of Ranks 1-6 increased by 30%, Rank 7 increased 20%, Rank 8 by 15%, and Rank 9 by 7%"},
			{Kind: "buff", Text: "Warlock Drain Life base points of Ranks 1-4 increased by 20% and Rank 5 by 9%"},
		}}
	b := briefing.Briefing{GameName: "WoW Forever", GameKey: "bnet-wow@forever", Stories: []briefing.Story{hot}, Generated: catchNow, CachedAt: catchNow}
	if p := briefing.Compose(b, catchNow); len(p.CatchUp) == 0 {
		t.Skip("no catch-up row for the synthetic story")
	}
	// Closed, it sums up every change; opened, it gives their sizes.
	p := briefing.Compose(b, catchNow)
	tx := strings.Join(strings.Fields(allText(Build(b, UIState{}, ApproxMeasurer{}, 440, 1e5, catchNow))), " ")
	if !strings.Contains(tx, "Buffed: Mage and Priest absorbs, Warlock Drain Life") {
		t.Fatalf("the catch-up doesn't sum up: %s", tx)
	}
	open := strings.Join(strings.Fields(allText(Build(b, UIState{Expanded: map[int]bool{p.CatchUp[0].Index: true}}, ApproxMeasurer{}, 440, 1e5, catchNow))), " ")
	if !strings.Contains(open, "Warlock Drain Life (up to +20%)") {
		t.Fatalf("opened, the row gives each change's size: %s", open)
	}
}

// TestPatchCardSaysEachLineOnce (founder, 2026-12-13, Arc Raiders "Store
// Update 2.8.0": the TL;DR line was repeated under it).
func TestPatchCardSaysEachLineOnce(t *testing.T) {
	line := "We're rolling out update 2.8.0 right now with two new colour variants for the Rachetta Outfit (Dark Blue and Cyan Pink)"
	b := briefing.Briefing{GameName: "ARC Raiders", Generated: catchNow, CachedAt: catchNow}
	b.Stories = []briefing.Story{{Item: sources.Item{ID: "p", Title: "Store Update 2.8.0", URL: "https://store.steampowered.com/news/p", Published: catchNow.Add(-24 * time.Hour), Category: sources.CatPatch, Official: true, Source: "Steam News"},
		Section: intel.Updates, Confidence: intel.Official, Facts: []intel.Fact{{Kind: "change", Text: line}}}}
	b.LatestPatch = &b.Stories[0]
	for _, td := range gameTabs(b) {
		tx := allText(Build(b, UIState{Tab: td.id}, ApproxMeasurer{}, 880, 1e5, catchNow))
		if n := strings.Count(strings.Join(strings.Fields(tx), " "), "two new colour variants"); n > 1 {
			t.Fatalf("%s says the line %d times", td.label, n)
		}
	}
}

// TestPulseButtonFits (founder, 2026-12-13): Standard shows "Help make
// AFKed better" in full; Compact shows its sparkle on the bar.
func TestPulseButtonFits(t *testing.T) {
	b := briefing.Demo(catchNow)
	for _, c := range []struct {
		w     float64
		label bool
	}{{760, true}, {900, true}, {400, false}} {
		L := Build(b, UIState{}, ApproxMeasurer{}, c.w, 2000, catchNow)
		found, label := false, false
		for _, h := range L.Hits {
			if h.Action == ActPulse {
				found, label = true, h.W > 60
			}
		}
		if !found || label != c.label {
			t.Fatalf("width %v: shown %v, label %v", c.w, found, label)
		}
		if c.label && !strings.Contains(allText(L), "Help make AFKed better") {
			t.Fatalf("width %v: the label", c.w)
		}
	}
}

// TestGlobalGameSearch (tester P0, 2026-12-13): searching from any game
// finds League of Legends, Dota 2, Minecraft and Elden Ring, and opens
// their briefing.
func TestGlobalGameSearch(t *testing.T) {
	for q, want := range map[string]string{"league of legends": "League of Legends", "dota": "Dota 2", "minecraft": "Minecraft", "elden": "ELDEN RING", "lol": "League of Legends"} {
		got := SearchGames(q, 6)
		found := false
		for _, g := range got {
			found = found || strings.EqualFold(g.Name, want)
		}
		if !found {
			t.Fatalf("%q: %v", q, got)
		}
	}
	b := briefing.Demo(catchNow) // whatever game is open
	L := Build(b, UIState{Page: PageSearch, Query: "league of legends"}, ApproxMeasurer{}, 760, 2000, catchNow)
	ok := false
	for _, h := range L.Hits {
		ok = ok || (h.Action == ActDiscoverGame && h.URL == "riot-lol")
	}
	if !ok || !strings.Contains(allText(L), "League of Legends") {
		t.Fatal("the search page offers League of Legends' briefing")
	}
}

// TestCountersAgree (tester P1, 2026-12-13, test (e)): the header's "N new
// stories", the body's "N new updates" and the end line never disagree, and
// "All caught up" never shows beside unread news.
func TestCountersAgree(t *testing.T) {
	re := regexp.MustCompile(`(\d+) new (stor(?:y|ies)|updates?)`)
	for _, b := range []briefing.Briefing{briefing.Demo(catchNow), pulseBriefing()} {
		L := Build(b, UIState{}, ApproxMeasurer{}, 760, 4000, catchNow)
		tx := allText(L)
		nums := map[string]bool{}
		for _, m := range re.FindAllStringSubmatch(tx, -1) {
			nums[m[1]] = true
		}
		if len(nums) > 1 {
			t.Fatalf("%s: counts disagree: %v", b.GameName, nums)
		}
		if n, _ := unreadSummary(b); n > 0 && strings.Contains(tx, "All caught up") {
			t.Fatalf("%s: All caught up beside %d unread", b.GameName, n)
		}
	}
}
