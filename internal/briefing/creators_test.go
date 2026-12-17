package briefing

import (
	"fmt"
	"testing"
	"time"

	"afked/internal/sources"
)

// TestCreatorsTop25: founder, 2026-12-10 ("a scroll down of say the top
// 25"). Ranked by views, at most 25, studios excluded, links always set.
func TestCreatorsTop25(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var items []sources.Item
	for i := 0; i < 40; i++ {
		items = append(items, sources.Item{ID: fmt.Sprint(i), Title: "Fortnite video", Kind: "video", Role: "creator",
			Source: fmt.Sprintf("Creator %02d", i), Views: 1000 * (i + 1), Published: now.Add(-time.Duration(i) * time.Hour),
			ChannelURL: fmt.Sprintf("https://www.youtube.com/@creator%02d", i)})
	}
	items = append(items, sources.Item{ID: "x", Title: "Official", Kind: "video", Role: "official", Source: "Fortnite", Views: 1e9, Published: now})
	cs, days := creators(Input{GameKey: "zz-no-snapshot", Items: items, Now: now}, Briefing{}) // a key the CI snapshot never has: the test stays about ranking
	if days != 30 {
		t.Fatalf("plenty in 30 days: window %d", days)
	}
	if len(cs) != 25 {
		t.Fatalf("want 25 creators, got %d", len(cs))
	}
	if cs[0].Name != "Creator 39" || cs[24].Name != "Creator 15" {
		t.Fatalf("ranking: first %s, last %s", cs[0].Name, cs[24].Name)
	}
	for _, c := range cs {
		if c.Name == "Fortnite" || len(c.Links) == 0 || c.Links[0][0] != "YouTube" {
			t.Fatalf("bad entry %+v", c)
		}
	}
}

// TestCreatorsWidenWindow (founder, 2026-12-10: Call of Duty showed two
// creators): fewer than 10 in 30 days widens to 90, and says so.
func TestCreatorsWidenWindow(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var items []sources.Item
	for i := 0; i < 12; i++ {
		items = append(items, sources.Item{ID: fmt.Sprint(i), Title: "CoD video", Kind: "video", Role: "creator",
			Source: fmt.Sprintf("Creator %02d", i), Views: 1000, Published: now.AddDate(0, 0, -5*i-1),
			ChannelURL: fmt.Sprintf("https://www.youtube.com/@creator%02d", i)})
	}
	cs, days := creators(Input{GameKey: "zz-no-snapshot", Items: items, Now: now}, Briefing{}) // (top_creators.json now lists Call of Duty)
	if days != 90 || len(cs) != 12 {
		t.Fatalf("want 12 creators over 90 days, got %d over %d", len(cs), days)
	}
}
