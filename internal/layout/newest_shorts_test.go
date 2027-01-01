package layout

import (
	"fmt"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

func siegeWatch(now time.Time) briefing.Briefing {
	v := func(id, title, ch, role string, ageDays float64, views int, url string) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: id, Title: title, Source: ch, Channel: ch, Role: role, Kind: "video", Category: sources.CatVideo,
			URL: url, Published: now.Add(-time.Duration(ageDays*24) * time.Hour), Views: views}}
	}
	b := briefing.Briefing{GameKey: "steam-359550", GameName: "Rainbow Six Siege", Generated: now, CachedAt: now, State: briefing.StateFresh}
	b.TopVideos = []briefing.Story{
		v("yts:a", "The BEST Operators in Rainbow Six Siege Y10S4", "GhostyZ", "", 9, 19000, "https://www.youtube.com/watch?v=a1"),
		v("yts:b", "Rainbow Six Siege Ranked Guide for Y10S4", "Kudos", "", 16, 49000, "https://www.youtube.com/watch?v=b1"),
		v("yts:c", "Rainbow Six Siege: every map ban explained", "SpoitLIVE", "", 22, 73000, "https://www.youtube.com/watch?v=c1"),
		v("yt:d", "FLORES DRONES CAN KILL THROUGH FLOORS", "VarsityGaming", "creator", 1, 54000, "https://www.youtube.com/watch?v=d1"),
		v("yt:e", "THE NEW META IS CRAZY", "VarsityGaming", "creator", 2, 41000, "https://www.youtube.com/watch?v=e1"),
		v("yt:f", "RANKED MATCHMAKES OFF THE HIGHEST RANK (SIEGE SCHOOL)", "VarsityGaming", "creator", 3, 55000, "https://www.youtube.com/shorts/f1"),
	}
	return b
}

// QA v0.95.2-RC4: Siege's Newest listed 9 and 10 days ago, Dec 15, 9 and 5,
// then yesterday. Newest is strictly newest first, whatever was topped up,
// new or a favorite.
func TestNewestStrictlyByDate(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	rows := watchRows(siegeWatch(now), "latest", now, nil)
	for i := 1; i < len(rows); i++ {
		if rows[i].s.Published.After(rows[i-1].s.Published) {
			var got []string
			for _, r := range rows {
				got = append(got, fmt.Sprintf("%s %s", r.s.Source, now.Sub(r.s.Published).Round(time.Hour)))
			}
			t.Fatalf("Newest out of date order: %v", got)
		}
	}
	for _, r := range rows {
		if IsShort(r.s) {
			t.Errorf("Short %q in Newest", r.s.Title)
		}
	}
}

// QA v0.95.2-RC4: Siege's Shorts filter said "Nothing here yet" while the
// page listed the Siege School Short. The Shorts filter lists every Short
// the page shows; a filter with nothing in it isn't offered.
func TestShortsFilterHasThePagesShorts(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	b := siegeWatch(now)
	page, shorts := 0, len(watchRows(b, "shorts", now, nil))
	for _, r := range watchRows(b, "", now, nil) {
		if IsShort(r.s) {
			page++
		}
	}
	if page > 0 && shorts == 0 {
		t.Errorf("page shows %d Shorts, Shorts filter none", page)
	}
	for _, f := range watchFilters(b, UIState{Now: now}) {
		switch f.ID {
		case "latest", "trending", "shorts", "guides", "official", "top":
			if len(watchRows(b, f.ID, now, nil)) == 0 {
				t.Errorf("filter %q offered with nothing in it", f.Label)
			}
		}
	}
}
