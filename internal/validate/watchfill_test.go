package validate

import (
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
