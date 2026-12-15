package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

var composeNow = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func planTexts(p Plan) []string {
	var out []string
	if p.Alert != nil {
		out = append(out, p.Alert.Text)
	}
	for _, r := range p.CatchUp {
		out = append(out, r.Text)
	}
	for _, a := range p.NextMove {
		out = append(out, a.Text)
	}
	return out
}

// TestComposeEachStoryOnce: acceptance "avoid repeated stories". The demo
// game had the Winter Solstice event in four places; it now appears once,
// and no story index is used twice.
func TestComposeEachStoryOnce(t *testing.T) {
	p := Compose(Demo(composeNow), composeNow)
	seen := map[int]bool{}
	idx := []int{}
	if p.Alert != nil {
		idx = append(idx, p.Alert.Index)
	}
	for _, r := range p.CatchUp {
		idx = append(idx, r.Index)
	}
	for _, a := range p.NextMove {
		idx = append(idx, a.Index)
	}
	for _, i := range idx {
		if seen[i] {
			t.Fatalf("story %d shown twice: %q", i, planTexts(p))
		}
		seen[i] = true
		if !p.Has(i) {
			t.Fatalf("story %d not marked used", i)
		}
	}
	n := 0
	for _, s := range planTexts(p) {
		if strings.Contains(strings.ToLower(s), "winter solstice") {
			n++
		}
	}
	if n > 1 {
		t.Fatalf("Winter Solstice shown %d times", n)
	}
}

// TestComposeTopDevelopmentFirst: a new patch leads; 3–5 rows; the
// conclusion carries real counts and the biggest sized change.
func TestComposeTopDevelopmentFirst(t *testing.T) {
	p := Compose(Demo(composeNow), composeNow)
	if len(p.CatchUp) < 3 || len(p.CatchUp) > catchMax {
		t.Fatalf("catch-up has %d rows", len(p.CatchUp))
	}
	r := p.CatchUp[0]
	if r.Index != PatchIndex || !strings.Contains(r.Text, "is live") {
		t.Fatalf("first row should be the new patch: %+v", r)
	}
	// The same summary as the patch's card: every change, sized (founder,
	// 2026-12-12).
	// The row sums up; opened, it gives every change with its size.
	// Audit 2026-12-14 P0-5: the sizes are in the row itself (What's New's
	// numbers), and the details never repeat them.
	if !strings.Contains(r.Text, "▲ ") || !strings.Contains(r.Text, "▼ ") || !strings.Contains(r.Text, "→") || strings.Contains(strings.Join(r.Detail, " "), "→") {
		t.Fatalf("patch row should carry its changes with sizes, said once: %q / %q", r.Text, r.Detail)
	}
	for _, x := range p.CatchUp {
		if x.Kind == "video" {
			t.Fatalf("a video title is not a takeaway: %q", x.Text)
		}
	}
}

func eventBriefing(ends time.Time, conf intel.Confidence, sec intel.Section, title string) Briefing {
	s := Story{Item: sources.Item{ID: "e1", Title: title, Source: "Official"}, Section: sec, Confidence: conf, Ends: ends, Score: 1}
	b := Briefing{GameName: "Test Game", Stories: []Story{s}}
	b.Opportunities = []Opportunity{{Kind: "Claim", Text: title, Source: "Official", Ends: ends, Index: 0}}
	return b
}

// TestComposeExpiredRewardRemoved: acceptance "expired reward removed".
func TestComposeExpiredRewardRemoved(t *testing.T) {
	p := Compose(eventBriefing(composeNow.Add(-time.Hour), intel.Official, intel.Events, "Free skin event"), composeNow)
	if len(p.NextMove) != 0 || len(p.CatchUp) != 0 {
		t.Fatalf("expired reward still suggested: %q", planTexts(p))
	}
}

// TestComposeUnknownExpiryNoCountdown: acceptance "unknown expiration has
// no countdown". It's still a move, with no end date.
func TestComposeUnknownExpiryNoCountdown(t *testing.T) {
	// A gameplay item (R1, 2026-12-15: a store/event item is never a move).
	p := Compose(eventBriefing(time.Time{}, intel.Official, intel.Events, "New mode: Snowball Fight arrives"), composeNow)
	if len(p.NextMove) > 1 || len(p.NextMove) == 1 && !p.NextMove[0].Ends.IsZero() {
		t.Fatalf("got %+v", p.NextMove)
	}
	for _, s := range planTexts(p) {
		if strings.Contains(s, "Ends") {
			t.Fatalf("countdown without a verified date: %q", s)
		}
	}
	// A store/event item, even one ending soon, is neither a card row nor
	// a move (R1, 2026-12-15): it stays in Events with its countdown.
	p = Compose(eventBriefing(composeNow.Add(30*time.Hour), intel.Official, intel.Events, "Free skin event"), composeNow)
	if len(p.CatchUp) != 0 || len(p.NextMove) != 0 {
		t.Fatalf("event in the card or moves: %+v / %+v", p.CatchUp, p.NextMove)
	}
}

// TestComposeAlertNeedsConfirmation: one player's report never raises a
// critical alert; an official one does.
func TestComposeAlertNeedsConfirmation(t *testing.T) {
	title := "Servers down: can't log in to ranked"
	if p := Compose(eventBriefing(time.Time{}, intel.PlayerReport, intel.Health, title), composeNow); p.Alert != nil {
		t.Fatal("a player report raised an alert")
	}
	if p := Compose(eventBriefing(time.Time{}, intel.Official, intel.Health, title), composeNow); p.Alert == nil {
		t.Fatal("an official outage should raise an alert")
	}
}

// TestComposeNoRepeatOnRelaunch: acceptance "repeat launch: no unchanged
// stories presented as new". Stories already seen (Earlier) never lead.
func TestComposeNoRepeatOnRelaunch(t *testing.T) {
	b := eventBriefing(time.Time{}, intel.Official, intel.Meta, "Warden jumps to S-tier")
	b.Opportunities = nil
	b.Stories[0].Earlier = true
	if p := Compose(b, composeNow); len(p.CatchUp) != 0 {
		t.Fatalf("seen story presented as new: %q", planTexts(p))
	}
}

func TestComposeIsPure(t *testing.T) {
	b := Demo(composeNow)
	a, c := Compose(b, composeNow), Compose(b, composeNow)
	if strings.Join(planTexts(a), "|") != strings.Join(planTexts(c), "|") {
		t.Fatal("same input, different plan")
	}
}

// TestComposeLeakLabelled: a leak is labelled Speculation, never Reported
// or Confirmed (found on the v0.38.0 Fortnite capture).
func TestComposeLeakLabelled(t *testing.T) {
	b := eventBriefing(time.Time{}, intel.Confirmed, intel.ComingSoon, "Fortnite leak reveals a new collab")
	b.Opportunities = nil
	b.Stories[0].Claim = intel.ClaimSpeculation
	p := Compose(b, composeNow)
	// Content audit 2026-12-14 R6: a leak is never in Catch Up (Fortnite's
	// row 1 was a DDLC leak); it stays labelled Speculation elsewhere.
	if len(p.CatchUp) != 0 {
		t.Fatalf("a leak took a catch-up row: %+v", p.CatchUp)
	}
}

// TestSourcesOnlyOnArticles: founder, 2026-12-10. Only media articles
// name their source, and AFKed never summarizes an article's contents
// (the player reads it on the outlet's own page).
func TestSourcesOnlyOnArticles(t *testing.T) {
	b := Demo(composeNow)
	p := Compose(b, composeNow)
	arts := 0
	for _, r := range p.CatchUp {
		if r.Article {
			arts++
			if r.Source == "" || len(r.Detail) != 0 {
				t.Fatalf("article row: %+v", r)
			}
		} else if r.Source != "" {
			t.Fatalf("non-article row names a source: %+v", r)
		}
	}
	if arts == 0 {
		t.Fatal("demo should include at least one press article")
	}
	for _, a := range p.NextMove {
		if (a.Source != "") != a.Article {
			t.Fatalf("next move source rule broken: %+v", a)
		}
	}
	if p.Alert != nil && p.Alert.Source != "" {
		t.Fatal("official alert names a source")
	}
}

// TestFounderCatchUpReview (founder, 2026-12-10, WoW: Forever 30-second
// catch-up): passed maintenance is no heads-up; the tier-token article
// lists its groups in the dropdown (source kept); a caption-only official
// short takes no slot; the 300-items and reputation rows stay as they were.
func TestFounderCatchUpReview(t *testing.T) {
	now := time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC)
	wh := func(id, title string, ageH int) sources.Item {
		return sources.Item{ID: id, Title: title, URL: "https://www.wowhead.com/forever/news/" + id, Source: "Wowhead", Publisher: "Wowhead", Kind: "press", Role: "site", Category: sources.Classify(title, "", nil), Published: now.Add(-time.Duration(ageH) * time.Hour)}
	}
	maint := wh("m", "Blizzard has announced emergency WoW: Forever realm maintenance tonight to fix a critical issue", 22)
	maint.Category = sources.CatMaintenance
	tier := wh("t", "Tier Token Grouping The first tier of WoW: Forever drops tier tokens from across all three raids", 10)
	tier.Groups = []string{"Venerated: Paladin, Priest, Shaman", "Zenith: Warrior, Hunter, Druid", "Dreadful: Rogue, Mage, Warlock"}
	short := sources.Item{ID: "s", Title: "Ditto, we were thinking about playing WoW: Forever while writing this caption 😂", URL: "https://www.youtube.com/shorts/x", Source: "World of Warcraft", Kind: "video", Role: "official", Official: true, Category: sources.CatVideo, Published: now.Add(-6 * time.Hour), Views: 40000}
	items := []sources.Item{maint, wh("i", "Over 300 new items were discovered yesterday from WoW: Forever's first raid tier and we're highlighting some of the coolest new items!", 12), tier, short,
		wh("r", "Up until Friendly, players can farm reputation with The Watchers from trash, gaining between 5 and 40 reputation per trash mob", 8)}
	b := Build(Input{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings(),
		Game: &store.GameState{Launches: 5, LastEnd: now.AddDate(0, 0, -2)}})
	p := Compose(b, now)
	if p.Alert != nil {
		t.Fatalf("passed maintenance raised a heads-up: %q", p.Alert.Text)
	}
	for _, s := range b.Stories {
		if strings.Contains(s.Title, "maintenance tonight") {
			t.Fatal("passed maintenance should leave the briefing")
		}
	}
	var tierRow *CatchRow
	for i, r := range p.CatchUp {
		if strings.Contains(r.Text, "caption") {
			t.Fatal("a caption-only short took a catch-up slot")
		}
		if strings.Contains(r.Text, "Tier Token") {
			tierRow = &p.CatchUp[i]
		}
	}
	if tierRow == nil {
		for _, r := range p.CatchUp {
			t.Logf("row: %q", r.Text)
		}
		for _, s := range b.Stories {
			t.Logf("story: %s | %s | earlier=%v", s.Section, s.Title, s.Earlier)
		}
	}
	if tierRow == nil || len(tierRow.Detail) != 3 || tierRow.Detail[0] != "Venerated: Paladin, Priest, Shaman" || tierRow.Source == "" {
		t.Fatalf("tier tokens: groups in the dropdown, Wowhead kept: %+v", tierRow)
	}
}

// TestCatchUpRowsStateSomething (audit 2026-12-14 P1-14, rule 5): an
// official post with only a headline and a summary gets the summary's
// first complete sentence that states something; greetings and slogans
// ("Hello, PUBG Esports fans.", "Welcome to the Club.") are never that
// line, and "E. Honda" doesn't end a sentence.
func TestCatchUpRowsStateSomething(t *testing.T) {
	mk := func(id, title, sum string, h time.Duration) sources.Item {
		return sources.Item{ID: id, Title: title, Summary: sum, URL: "https://example.com/" + id, Source: "Official", Kind: "official", Role: "official", Official: true, Published: composeNow.Add(-h)}
	}
	b := Build(Input{GameKey: "steam-578080", GameName: "PUBG: BATTLEGROUNDS", Now: composeNow, CachedAt: composeNow, Settings: store.Settings{FirstRunLookbackD: 30},
		Items: []sources.Item{
			mk("a", "Update 44.2 Is Live on Live Servers", "Hello, PUBG fans. Erangel gets a rebuilt bridge district and two new vehicles. More soon", 24*time.Hour),
			mk("b", "New stage Snowfall Shrine coming Dec 17!", "Welcome to the Club. The shrine stage adds breakable walls on both sides. More", 30*time.Hour),
		}})
	p := Compose(b, composeNow)
	got := map[string]string{}
	for _, r := range p.CatchUp {
		if len(r.Detail) > 0 {
			got[r.Text] = r.Detail[0]
		}
	}
	for title, want := range map[string]string{
		"Update 44.2 Is Live on Live Servers":      "Erangel gets a rebuilt bridge district and two new vehicles.",
		"New stage Snowfall Shrine coming Dec 17!": "The shrine stage adds breakable walls on both sides.",
	} {
		found := false
		for k, v := range got {
			if strings.Contains(k, title[:20]) {
				found = true
				if v != want {
					t.Errorf("%q states %q, want %q", title, v, want)
				}
			}
		}
		if !found {
			t.Errorf("%q has no stated line: %v", title, got)
		}
	}
	if s := sentences("New Outfits for Ed, Lily, and E. Honda. More here."); len(s) != 2 {
		t.Errorf("initials split a sentence: %q", s)
	}
}

// TestLeaksRankLast (audit 2026-12-14 P1-15): a leak never sits above
// confirmed news in Catch Up, and is never "established" Library material.
func TestLeaksRankLast(t *testing.T) {
	mk := func(id, title, role string, h time.Duration, eng int) sources.Item {
		return sources.Item{ID: id, Title: title, Summary: "Details in the post.", URL: "https://example.com/" + id, Source: "Dexerto", Kind: "press", Role: role, Published: composeNow.Add(-h), Engagement: eng}
	}
	b := Build(Input{GameKey: "epic-fortnite", GameName: "Fortnite", Now: composeNow, CachedAt: composeNow, Settings: store.Settings{FirstRunLookbackD: 30},
		Items: []sources.Item{
			mk("leak", "Fortnite leak reveals huge anime collab skins for next season", "site", 2*time.Hour, 90000),
			mk("news", "Fortnite Chapter 7 Season 1 patch notes: new map and weapons", "site", 40*time.Hour, 10),
			mk("meta", "Fortnite leak: best loadout in the next season, tier list", "site", 40*24*time.Hour, 10),
		}})
	p := Compose(b, composeNow)
	seenLeak := false
	for _, r := range p.CatchUp {
		st, _ := b.StoryAt(r.Index)
		if st.Claim == intel.ClaimSpeculation {
			seenLeak = true
		} else if seenLeak {
			t.Fatalf("confirmed row %q below a leak", r.Text)
		}
	}
	for _, sec := range b.Library {
		for _, s := range sec {
			if intel.IsSpeculation(s.Title) {
				t.Fatalf("leak in the Library: %q", s.Title)
			}
		}
	}
}
