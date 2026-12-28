package layout

import (
	"fmt"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// QA v0.94.9-RC2: GTA V's Watch listed 8, one of them 17 days old; the
// video job counted 8 and stopped searching. Its count is the 14-day one.
func TestWatchFreshCountIsFourteenDays(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	var vs []briefing.Story
	for i, age := range []int{1, 2, 4, 5, 8, 10, 12, 17} {
		vs = append(vs, briefing.Story{Item: sources.Item{ID: fmt.Sprintf("yts:v%d", i), Source: fmt.Sprintf("Creator %d", i), Kind: "video", Category: sources.CatVideo,
			Title: fmt.Sprintf("GTA Online Weekly Update Guide number %c", 'A'+i), URL: fmt.Sprintf("https://www.youtube.com/watch?v=v%d", i),
			Views: 50000, Published: now.Add(-time.Duration(age) * 24 * time.Hour)}})
	}
	b := briefing.Briefing{GameName: "Grand Theft Auto V", TopVideos: vs}
	if all, fresh := WatchCount(b, now), WatchFreshCount(b, now); all != 8 || fresh != 7 {
		t.Errorf("Watch lists %d (want 8, the page widens to 30 days), %d within 14 days (want 7)", all, fresh)
	}
}
