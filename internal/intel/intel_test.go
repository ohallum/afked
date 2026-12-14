package intel

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

var now = time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)

func ago(h int) time.Time { return now.Add(-time.Duration(h) * time.Hour) }

func TestClassifySections(t *testing.T) {
	cases := []struct {
		it   sources.Item
		want Section
	}{
		{sources.Item{Title: "Season 1 Reloaded Patch Notes", Category: sources.CatPatch, Official: true}, Updates},
		{sources.Item{Title: "Best Warzone loadouts after the update", Role: "site", Kind: "press"}, Meta},
		{sources.Item{Title: "Mythic+ tier list for Season 3", Role: "site", Kind: "press"}, Meta},
		{sources.Item{Title: "When the sniper glint hits different", Role: "community", Kind: "community", Media: true}, Viral},
		{sources.Item{Title: "Look at this", Role: "community", Kind: "community", Flair: "Humor"}, Viral},
		{sources.Item{Title: "Hidden room found under the docks", Role: "community", Kind: "community"}, Discoveries},
		{sources.Item{Title: "Easy gold farming method", Role: "community", Kind: "community", Flair: "Guide"}, Guides},
		{sources.Item{Title: "Free Twitch drops this weekend: how to claim", Role: "press", Kind: "press"}, Events},
		{sources.Item{Title: "Ranked changes are coming", Role: "community", Kind: "community", DevPost: true}, Dev},
		{sources.Item{Title: "Season 2 roadmap revealed", Role: "official", Official: true}, ComingSoon},
		{sources.Item{Title: "Servers down: login issues across all platforms", Role: "official", Official: true}, Health},
		{sources.Item{Title: "Scheduled maintenance tonight", Category: sources.CatMaintenance, Official: true}, Health},
		{sources.Item{Title: "Fastest way to level weapons in Season 1", Role: "site", Kind: "press"}, Guides},
		{sources.Item{Title: "NEW Best SMG Loadout", Kind: "video", Role: "creator"}, Media},
		{sources.Item{Title: "Is solo queue ever going to be fixed?", Role: "community", Kind: "community", Flair: "Discussion"}, Community},
	}
	for _, c := range cases {
		if got := Classify(c.it); got != c.want {
			t.Errorf("%q (flair %q) = %s, want %s", c.it.Title, c.it.Flair, got, c.want)
		}
	}
}

func TestClusterVerifiesAcrossSources(t *testing.T) {
	items := []sources.Item{
		{ID: "a", Title: "Kar98k nerfed in Warzone Season 1 Reloaded update", Source: "Dexerto", Publisher: "Dexerto", Role: "site", Kind: "press", Published: ago(5),
			Highlights: []string{"Kar98k one-shot range reduced from 60m to 45m"}},
		{ID: "b", Title: "Warzone Kar98k nerfed in Season 1 Reloaded", Source: "CharlieIntel", Publisher: "CharlieIntel", Role: "site", Kind: "press", Published: ago(7)},
		{ID: "c", Title: "Kar98k nerf in Season 1 Reloaded is too much", Source: "r/CODWarzone", Publisher: "r/CODWarzone", Role: "community", Kind: "community", Published: ago(3), Engagement: 4200},
		{ID: "d", Title: "Rumour: new map leaked for Season 2", Source: "r/CODWarzone", Publisher: "r/CODWarzone", Role: "community", Kind: "community", Published: ago(2)},
	}
	st := Analyze(items, nil, now)
	if len(st) != 2 {
		t.Fatalf("want 2 stories (one merged from 3 reports), got %d: %+v", len(st), st)
	}
	var nerf, rumour Story
	for _, s := range st {
		if len(s.Members) == 3 {
			nerf = s
		} else {
			rumour = s
		}
	}
	if nerf.Confidence != Confirmed || len(nerf.Sources) != 3 {
		t.Fatalf("3 independent reports = confirmed: %v %v", nerf.Confidence, nerf.Sources)
	}
	if len(nerf.Facts) == 0 || nerf.Facts[0].Kind != "nerf" {
		t.Fatalf("fact extracted as nerf: %+v", nerf.Facts)
	}
	if rumour.Confidence != PlayerReport {
		t.Fatal("a single community post is labelled a player report, never upgraded")
	}
	if nerf.Score <= rumour.Score {
		t.Fatal("corroborated story ranks first")
	}
}

func TestOfficialWinsAndShortTitlesNeverMerge(t *testing.T) {
	items := []sources.Item{
		{ID: "o", Title: "Patch 11.0.7 notes: Mage and Warrior class changes", Category: sources.CatPatch, Official: true, Source: "Blizzard", Published: ago(10)},
		{ID: "p", Title: "Patch 11.0.7 Mage and Warrior class changes explained", Source: "Wowhead", Role: "site", Kind: "press", Published: ago(8)},
		{ID: "x", Title: "Hotfixes", Source: "Blizzard", Official: true, Published: ago(4)},
		{ID: "y", Title: "Hotfixes", Source: "Wowhead", Role: "site", Kind: "press", Published: ago(3)},
	}
	st := Analyze(items, nil, now)
	for _, s := range st {
		if s.Lead.ID == "p" || (s.Lead.ID == "o" && len(s.Members) != 2) {
			t.Fatalf("the official report leads the merged story: %+v", s)
		}
		if len(s.Members) > 1 && (s.Lead.ID == "x" || s.Lead.ID == "y") {
			t.Fatal("one-word titles never merge")
		}
	}
}

func TestEventsEndAndExpire(t *testing.T) {
	items := []sources.Item{
		{ID: "e1", Title: "Winter event rewards available until Dec 20", Role: "press", Kind: "press", Published: ago(24)},
		{ID: "e2", Title: "Halloween event ends Nov 3", Role: "press", Kind: "press", Published: now.AddDate(0, 0, -40)},
	}
	st := Analyze(items, nil, now)
	if len(st) != 1 || st[0].Lead.ID != "e1" || st[0].Section != Events {
		t.Fatalf("running event kept, finished event dropped: %+v", st)
	}
	if got := st[0].EndsIn(now); got != "Ends in 14 days" {
		t.Fatalf("EndsIn = %q", got)
	}
}

func TestEmptySectionsStayEmpty(t *testing.T) {
	st := Analyze([]sources.Item{{ID: "1", Title: "Patch notes 2.1", Category: sources.CatPatch, Official: true, Published: ago(3)}}, nil, now)
	for _, s := range st {
		if s.Section != Updates {
			t.Fatal("nothing invented for other sections")
		}
	}
}

func TestRecommend(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	owned := map[string]bool{"steam-1938090": true, "steam-1172470": true}
	got := Recommend(cat, "steam-1938090", owned, 3)
	if len(got) == 0 {
		t.Fatal("no suggestions for Call of Duty")
	}
	for _, s := range got {
		if owned[s.GameID] || s.Name == "Call of Duty" || s.Name == "Call of Duty: Black Ops 6" {
			t.Fatalf("suggested something already owned / the same game: %+v", s)
		}
		if s.Reason == "" || s.Blurb == "" {
			t.Fatalf("every suggestion says why: %+v", s)
		}
	}
	for _, g := range cat.Games {
		if len(g.Tags) == 0 || g.Blurb == "" {
			t.Errorf("%s: missing tags/blurb", g.Name)
		}
	}
}

func TestBuffNerfSemantics(t *testing.T) {
	c := []sources.Item{{Highlights: []string{
		"Rifle recoil reduced by 15%",
		"Fireball cooldown increased from 8s to 10s",
		"Sniper damage reduced from 120 to 100",
		"Shotgun range increased by 2m",
		"Fixed a crash when loading Harbor",
	}}}
	want := []string{"buff", "nerf", "nerf", "buff", "fix"}
	got := extractFacts(c)
	for i, f := range got {
		if f.Kind != want[i] {
			t.Errorf("%q = %s, want %s", f.Text, f.Kind, want[i])
		}
	}
}

func TestJunkIsDropped(t *testing.T) {
	items := []sources.Item{
		{ID: "j1", Title: "Best gaming headsets for Call of Duty in 2026", Role: "press", Kind: "press", Source: "X", Published: ago(5)},
		{ID: "j2", Title: "Call of Duty Black Friday deals: 40% off", Role: "press", Kind: "press", Source: "Y", Published: ago(5)},
		{ID: "j3", Title: "Activision CEO talks quarterly earnings", Role: "press", Kind: "press", Source: "Z", Published: ago(5)},
		{ID: "j4", Title: "Does anyone else lag on Rebirth?", Role: "community", Kind: "community", Source: "r/x", Engagement: 60, Published: ago(5)},
		{ID: "j5", Title: "LFG ranked tonight", Role: "community", Kind: "community", Source: "r/x", Flair: "LFG", Engagement: 80, Published: ago(5)},
		{ID: "k1", Title: "Kar98k nerfed in Season 1 Reloaded", Role: "site", Kind: "press", Source: "Dexerto", Published: ago(5)},
		{ID: "k2", Title: "Free double XP weekend starts Friday", Role: "press", Kind: "press", Source: "W", Published: ago(5)},
		{ID: "k3", Title: "Does the new recoil change make the MCW the best AR?", Role: "community", Kind: "community", Source: "r/x", Engagement: 2500, Published: ago(5)},
	}
	kept := map[string]bool{}
	for _, s := range Analyze(items, nil, now) {
		kept[s.Lead.ID] = true
	}
	for _, id := range []string{"j1", "j2", "j3", "j4", "j5"} {
		if kept[id] {
			t.Errorf("junk kept: %s", id)
		}
	}
	for _, id := range []string{"k1", "k2", "k3"} {
		if !kept[id] {
			t.Errorf("useful dropped: %s", id)
		}
	}
}

func TestQuantify(t *testing.T) {
	cases := []struct {
		text, kind, subject, values, pct string
	}{
		{"Sniper damage reduced from 120 to 100", "nerf", "Sniper damage", "120 → 100", "−17%"},
		{"Fireball cooldown increased from 8s to 10s", "nerf", "Fireball cooldown", "8s → 10s", "+25%"},
		{"Rifle recoil reduced by 15%", "buff", "Rifle recoil", "", "−15%"},
		{"Kar98k one-shot range: 60m → 45m", "nerf", "Kar98k one-shot range", "60m → 45m", "−25%"},
	}
	for _, c := range cases {
		q := Quantify(Fact{Kind: c.kind, Text: c.text})
		if q.Subject != c.subject || q.Values() != c.values || q.PctLabel() != c.pct {
			t.Errorf("%q: subject %q values %q pct %q", c.text, q.Subject, q.Values(), q.PctLabel())
		}
	}
	s := Summarize([]Fact{{Kind: "nerf", Text: "Sniper damage reduced from 120 to 100"}, {Kind: "buff", Text: "Rifle recoil reduced by 15%"}, {Kind: "fix", Text: "Fixed a crash"}, {Kind: "nerf", Text: "Fireball cooldown increased from 8s to 10s"}})
	if s.Buffs != 1 || s.Nerfs != 2 || s.Fixes != 1 || len(s.Biggest) != 3 || s.Biggest[0].Subject != "Fireball cooldown" {
		t.Fatalf("summary %+v", s)
	}
}

func TestClaimsAndValueFilter(t *testing.T) {
	items := []sources.Item{
		{ID: "leak", Title: "Leak: Season 2 map revealed by dataminers", Role: "site", Kind: "press", Source: "A", Publisher: "A", Published: ago(5)},
		{ID: "op", Title: "The new recoil feels terrible, thoughts?", Role: "community", Kind: "community", Source: "r/x", Engagement: 3000, Comments: 900, Published: ago(4)},
		{ID: "rec", Title: "Best SMG for ranked right now is the Kogot", Role: "community", Kind: "community", Source: "r/x", Engagement: 1200, Published: ago(6)},
		{ID: "dull", Title: "Some thoughts", Role: "community", Kind: "community", Source: "r/x", Engagement: 40, Published: ago(6)},
		{ID: "disp", Title: "Is it true the Kar98k got nerfed again?", Role: "community", Kind: "community", Source: "r/x", Engagement: 800, Published: ago(3)},
	}
	got := map[string]Story{}
	for _, s := range Analyze(items, nil, now) {
		got[s.Lead.ID] = s
	}
	if got["leak"].Claim != ClaimSpeculation || got["leak"].Section != ComingSoon {
		t.Errorf("leak: %v %v", got["leak"].Claim, got["leak"].Section)
	}
	if got["op"].Claim != ClaimOpinion {
		t.Errorf("opinion: %v", got["op"].Claim)
	}
	if got["rec"].Claim != ClaimRecommendation || got["rec"].Section != Meta {
		t.Errorf("recommendation: %v %v", got["rec"].Claim, got["rec"].Section)
	}
	if got["disp"].Claim != ClaimDisputed {
		t.Errorf("disputed: %v", got["disp"].Claim)
	}
	if _, ok := got["dull"]; ok {
		t.Error("no value reason: must not be shown")
	}
	for id, s := range got {
		if len(s.Value) == 0 {
			t.Errorf("%s shown without a value reason", id)
		}
	}
}

func TestQuantifyRiotStyle(t *testing.T) {
	q := Quantify(Fact{Kind: "buff", Text: "Tibbers Health : 1150 - 3500 (Scaling with Champion Level) (+50% AP) ⇒ 1275 - 4000 (Scaling with Champion Level) (+50% AP) (+150% Bonus HP)"})
	if q.Subject != "Tibbers Health" || q.Values() != "1150 → 1275" || q.PctLabel() != "+11%" {
		t.Fatalf("%q %q %q", q.Subject, q.Values(), q.PctLabel())
	}
	q = Quantify(Fact{Kind: "buff", Text: "Total Magic Damage : 50 / 75 / 100 / 125 / 150 (+60% AP) over 5s ⇒ 50 / 80 / 110 / 140 / 170 (+60 / 65 / 70 / 75 / 80% AP) over 5s"})
	if q.Numeric && q.Pct != 0 {
		t.Fatalf("rank-1 value unchanged: no misleading percentage, got %q", q.PctLabel())
	}
	if arrowDirection("Total Magic Damage : 50 / 75 / 100 (+60% AP) ⇒ 50 / 80 / 110 (+65% AP)") != 1 {
		t.Fatal("rank scaling up is a buff")
	}
}

func TestQuantifyVerbFirstSubject(t *testing.T) {
	c := Quantify(Fact{Kind: "nerf", Text: "Decreased Minimap zoom out for Birdseye Perk from 3x to 1.4x"})
	if c.Subject != "Minimap zoom out for Birdseye Perk" || !c.Numeric {
		t.Errorf("got %+v", c)
	}
}

func TestFactsDedupNormalised(t *testing.T) {
	it := sources.Item{Highlights: []string{
		"Fixed an issue where the Operator could become stuck.",
		"fixed an issue where the operator could become stuck",
		"Weapons: Fixed an issue where the Operator could become stuck",
		"Increased AK-47 damage from 30 to 32",
	}}
	fs := extractFacts([]sources.Item{it})
	if len(fs) != 2 {
		t.Fatalf("near-duplicates collapse: %+v", fs)
	}
}

// TestRecommendMore (founder, 2026-12-11: "worth a look… needs to show a
// lot more games"): a shooter player gets far more than 3 suggestions.
func TestRecommendMore(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	got := Recommend(cat, "steam-1085660", nil, 12) // Destiny 2
	if len(got) < 8 {
		t.Fatalf("only %d suggestions for Destiny 2", len(got))
	}
	for _, s := range got {
		if strings.Contains(strings.ToLower(s.Name), "destiny") {
			t.Fatalf("same franchise suggested: %s", s.Name)
		}
	}
}

// TestRecommendForUnknownGame (founder, 2026-12-11: Star Wars Battlefront
// showed nothing): a game AFKed knows little about gets suggestions from
// the player's own library.
func TestRecommendForUnknownGame(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	owned := map[string]bool{"steam-1938090": true, "steam-730": true} // CoD, CS2
	got := Recommend(cat, "local-some-new-indie-shooter-xyz", owned, 12)
	if len(got) < 4 {
		t.Fatalf("only %d suggestions for an unknown game", len(got))
	}
	for _, s := range got {
		if !strings.HasPrefix(s.Reason, "Like games you play") {
			t.Fatalf("reason should point at the library: %q", s.Reason)
		}
	}
	if Recommend(cat, "local-unknown", nil, 12) != nil {
		t.Fatal("nothing known at all: no made-up suggestions")
	}
}
