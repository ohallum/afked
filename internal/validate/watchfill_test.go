package validate

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/layout"
	"afked/internal/sources"
)

// rc2Watch builds a game's briefing from the exact video data QA ran
// v0.95.1-RC2 with (testdata/top-videos-rc2.json, the kit's file for five
// games, SHA-256 18080d0e… for the whole file), the way the app does.
func rc2Watch(t *testing.T, key string) (layout.TabRef, []string, string) {
	t.Helper()
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/top-videos-rc2.json")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 29, 23, 0, 0, 0, time.UTC)
	g := cat.LookupKey(key)
	b := BuildForState(cat, g, key, cat.NameFor(key), sources.TopVideoItems(raw, key, now), now, nil)
	var all strings.Builder
	for _, tb := range append([]layout.TabRef{{ID: layout.TabWatch}}, layout.Tabs(b)...) {
		for _, op := range layout.Build(b, layout.UIState{Tab: tb.ID}, layout.ApproxMeasurer{}, 627, 6000, now).Content {
			all.WriteString(op.Text + "\n")
		}
	}
	return layout.TabRef{ID: layout.TabWatch}, layout.WatchURLs(b, now), all.String()
}

// QA v0.95.1-RC2: Rainbow Six Siege's Watch showed 6 videos, PUBG's 7 and
// Dead by Daylight's 7, with 15-16 safe videos from the last 30 days in the
// data. Two causes: a title tidied for display lost the game's name and
// was then judged "about another game" (12 of Dead by Daylight's 16), and
// only descriptive titles could fill the page. Short pages now backfill
// with the game's other safe, current videos.
func TestWatchBackfillsToEight(t *testing.T) {
	for _, key := range []string{"steam-359550", "steam-578080", "steam-381210"} {
		_, urls, _ := rc2Watch(t, key)
		if len(urls) < 8 {
			t.Errorf("%s: Watch lists %d videos, want at least 8 (the data has 15-16 from the last 30 days)", key, len(urls))
		}
	}
}

// QA v0.95.1-RC3: Genshin Impact's Watch showed four official cinematics
// (Newest) and four official Shorts, "Only 5 current videos", while Zy0x's
// guide and gameplay videos from the creator's own feed sat in the data.
// Shorts no longer make a page look full, a creator's own feed counts as
// the game's own channel for backfill, and Newest shows at most two from
// one channel while others are left.
func TestWatchNotOnlyOfficialCinematics(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	key := "mihoyo-genshin"
	now := time.Date(2026, 12, 30, 18, 49, 0, 0, time.UTC)
	var items []sources.Item
	add := func(id, title, src, role, url string, ago time.Duration, views int) {
		items = append(items, sources.Item{ID: id, GameKey: key, Title: title, URL: url, Source: src, Kind: "video", Role: role,
			Official: role == "official", Category: sources.CatVideo, Published: now.Add(-ago), Views: views})
	}
	for i, ti := range []string{`Cutscene Animation: "To a Dawn Unstained" | Genshin Impact`, `Genshin Impact Special EP - "And the Snow Falls" MV`, `Cutscene Animation: "The False Horned Steed" | Genshin Impact`, `Anastasya Animated Music Video - "And the Snow Falls" | Genshin Impact`} {
		add(fmt.Sprintf("youtube:o%d", i), ti, "Genshin Impact", "official", fmt.Sprintf("https://www.youtube.com/watch?v=offic%04d", i), time.Duration(8+12*i)*time.Hour, 600000)
	}
	for i, ti := range []string{"Matrix of Eternally Transcendent Algorithms #GenshinImpact", "Your next adventure. is Paimon invited too. #Paimon", "I just assumed you'll be with me on every journey #Genshin", "Let the fire of heaven rain down #GenshinImpact"} {
		add(fmt.Sprintf("youtube:s%d", i), ti, "Genshin Impact", "official", fmt.Sprintf("https://www.youtube.com/shorts/short%04d", i), time.Duration(30+24*i)*time.Hour, 80000)
	}
	for i, ti := range []string{"I Built The Tsaritsa and She SHATTERED All Expectations. | Genshin Impact", "COMPLETE ANASTASYA GUIDE (DPS & SUPPORT) - Best Artifacts, Weapons, Teams | Genshin Impact", "The Genshin Impact Story Just Wrapped up... and people are mad"} {
		add(fmt.Sprintf("youtube:c%d", i), ti, []string{"Zy0x", "Zy0x", "Mtashed"}[i], "creator", fmt.Sprintf("https://www.youtube.com/watch?v=creat%04d", i), time.Duration(96+96*i)*time.Hour, 300000)
	}
	b := BuildForState(cat, cat.LookupKey(key), key, "Genshin Impact", items, now, nil)
	var page strings.Builder
	for _, op := range layout.Build(b, layout.UIState{Tab: layout.TabWatch}, layout.ApproxMeasurer{}, 623, 6000, now).Content {
		page.WriteString(op.Text + "\n")
	}
	tx := page.String()
	for _, want := range []string{"I Built The Tsaritsa", "COMPLETE ANASTASYA GUIDE"} {
		if !strings.Contains(tx, want) {
			t.Errorf("Genshin's Watch page lacks the creator video %q", want)
		}
	}
	if strings.Contains(tx, "Only 5 current videos") {
		t.Error("Genshin's Watch page still says only 5 current videos")
	}
	i, j := strings.Index(tx, "Newest\n"), strings.Index(tx, "Shorts\n")
	if i >= 0 && j > i && strings.Count(tx[i:j], "Genshin Impact ·") > 2 {
		t.Error("Newest shows more than two videos from one channel while others are left")
	}
}
