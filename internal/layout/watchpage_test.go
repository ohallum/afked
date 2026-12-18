package layout

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.5: Battlefield 6 had 16 videos behind "See all" but only 6 on
// the Watch page (Top this week and Trending were empty), and the founder
// counts what the page shows. The page itself lists at least
// 10 videos whenever the game has them.
func TestWatchPageShowsAtLeastTen(t *testing.T) {
	var vs []string
	for i := 0; i < 16; i++ {
		vs = append(vs, fmt.Sprintf(`{"id":"v%02d","title":"Battlefield 6 loadout number %d explained","channel":"Chan%d","views":%d,"via":"search","published":"%s","thumb":"https://i.ytimg.com/vi/v%02d/hq.jpg"}`,
			i, i, i, 1000+i, catchNow.Add(-time.Duration(30+i*20)*time.Hour).Format(time.RFC3339), i))
	}
	file := []byte(`{"steam-2807960":{"updated":"` + catchNow.Add(-2*time.Hour).Format(time.RFC3339) + `","videos":[` + strings.Join(vs, ",") + `]}}`)
	vids := sources.TopVideoItems(file, "steam-2807960", catchNow)
	b := briefing.Build(briefing.Input{GameKey: "steam-2807960", GameName: "Battlefield 6", Now: catchNow, CachedAt: catchNow,
		Items: vids, Intel: catalog.ProfileFor("steam-2807960"), Settings: store.Settings{FirstRunLookbackD: 30}})
	total := WatchCount(b, catchNow)
	if total < watchPageMin {
		t.Fatalf("setup: %d videos", total)
	}
	_, _, hs := watchTab(ApproxMeasurer{}, b, UIState{}, 660, catchNow)
	seen := map[int]bool{}
	for _, h := range hs {
		if h.Action == ActOpen && h.Index >= 0 {
			seen[h.Index] = true
		}
	}
	if len(seen) < watchPageMin {
		t.Fatalf("the Watch page lists %d of %d videos; want at least %d", len(seen), total, watchPageMin)
	}
}

// QA v0.94.5: GTA V's Watch listed Bangla and Telugu kids' videos.
func TestWatchSkipsVideosLabelledAnotherLanguage(t *testing.T) {
	for _, s := range []string{
		"Franklin & Shinchan Turn Everything Into Gold! | GTA 5 Bangla Gameplay",
		"SHERU BHAI Introduces His SON to FRANKLIN ! | GTA 5 | in Telugu",
		"GTA 5 Hindi gameplay part 3",
		"¿TF2 Lograra Tener Una Update En Source 2?",
		"¡Nuevas filtraciones de la próxima season 32 de Apex Legends!",
		"Diablo 4 Season 16: Warum ich nach 15 Stunden aufhöre",
	} {
		if !otherLanguage(s) {
			t.Errorf("%q is labelled another language", s)
		}
	}
	for _, s := range []string{"There's a NEW Prison in GTA 5!", "Hindsight: Tarkov wipe review"} {
		if otherLanguage(s) {
			t.Errorf("%q is English", s)
		}
	}
	_ = store.Settings{}
}

// Founder, 2026-12-17: when the last 14 days hold fewer than 8 good
// videos, Watch reaches back 30 days; if 30 days still falls short, it
// shows what it has and says so.
func TestWatchWidensToThirtyDaysThenSaysSo(t *testing.T) {
	mk := func(ages ...int) briefing.Briefing {
		var vs []string
		for i, d := range ages {
			vs = append(vs, fmt.Sprintf(`{"id":"w%02d","title":"Battlefield 6 loadout number %d explained","channel":"Chan%d","views":%d,"via":"search","published":"%s","thumb":"https://i.ytimg.com/vi/w%02d/hq.jpg"}`,
				i, i, i, 1000+i, catchNow.Add(-time.Duration(d)*24*time.Hour).Format(time.RFC3339), i))
		}
		file := []byte(`{"steam-2807960":{"updated":"` + catchNow.Add(-2*time.Hour).Format(time.RFC3339) + `","videos":[` + strings.Join(vs, ",") + `]}}`)
		return briefing.Build(briefing.Input{GameKey: "steam-2807960", GameName: "Battlefield 6", Now: catchNow, CachedAt: catchNow,
			Items: sources.TopVideoItems(file, "steam-2807960", catchNow), Intel: catalog.ProfileFor("steam-2807960"), Settings: store.Settings{FirstRunLookbackD: 30}})
	}
	page := func(b briefing.Briefing) (int, string) {
		ops, _, hs := watchTab(ApproxMeasurer{}, b, UIState{}, 660, catchNow)
		seen := map[int]bool{}
		for _, h := range hs {
			if h.Action == ActOpen && h.Index >= 0 {
				seen[h.Index] = true
			}
		}
		return len(seen), texts(Layout{Content: ops})
	}
	if n, _ := page(mk(2, 3, 4, 5, 6, 20, 21, 22, 23, 25)); n != 10 {
		t.Errorf("5 within 14 days + 5 within 30: page lists %d, want 10", n)
	}
	if n, _ := page(mk(2, 3, 4, 5, 6, 7, 8, 9, 20)); n != 8 {
		t.Errorf("8 within 14 days: the window stays 14 days, page lists %d, want 8", n)
	}
	n, tx := page(mk(2, 10, 20, 45, 50))
	if n != 3 || !strings.Contains(tx, "Only 3 current videos about Battlefield 6 in the last 30 days") {
		t.Errorf("3 within 30 days: page lists %d:\n%s", n, tx)
	}
}

// QA v0.94.7-RC4: PUBG's page showed 6 videos and no "Only N" line, because
// the line counted listable videos, not the page. For every count, the
// line is there exactly when the page shows fewer than 8, and says how many.
func TestWatchLineCountsThePage(t *testing.T) {
	for n := 1; n <= 12; n++ {
		var vs []string
		for i := 0; i < n; i++ {
			vs = append(vs, fmt.Sprintf(`{"id":"p%02d","title":"PUBG Erangel rotation number %d explained","channel":"Chan%d","views":%d,"via":"search","published":"%s","thumb":"https://i.ytimg.com/vi/p%02d/hq.jpg"}`,
				i, i, i, 1000+i, catchNow.Add(-time.Duration(1+i)*24*time.Hour).Format(time.RFC3339), i))
		}
		file := []byte(`{"steam-578080":{"updated":"` + catchNow.Add(-2*time.Hour).Format(time.RFC3339) + `","videos":[` + strings.Join(vs, ",") + `]}}`)
		items := sources.TopVideoItems(file, "steam-578080", catchNow)
		// Two Shorts from PUBG's own channel (QA v0.94.7-RC5: they made 6
		// videos count as 8, and the line never showed).
		for i := 0; i < 2; i++ {
			items = append(items, sources.Item{ID: fmt.Sprintf("yt:s%d", i), GameKey: "steam-578080", Kind: "video", Role: "official", Source: "PUBG: BATTLEGROUNDS", Official: true,
				Title: fmt.Sprintf("PUBG holiday short number %d", i), URL: fmt.Sprintf("https://www.youtube.com/shorts/s%d", i), Views: 4000, Published: catchNow.Add(-time.Duration(30+i) * time.Hour)})
		}
		b := briefing.Build(briefing.Input{GameKey: "steam-578080", GameName: "PUBG: BATTLEGROUNDS", Now: catchNow, CachedAt: catchNow,
			Items: items, Intel: catalog.ProfileFor("steam-578080"), Settings: store.Settings{FirstRunLookbackD: 30}})
		ops, _, hs := watchTab(ApproxMeasurer{}, b, UIState{}, 627, catchNow)
		base := len(b.Stories) + len(b.Library[intel.Meta]) + len(b.Library[intel.Guides])
		seen, shorts := map[int]bool{}, 0
		for _, h := range hs {
			if h.Action != ActOpen || h.Index < 0 || seen[h.Index] {
				continue
			}
			if k := h.Index - base; k >= 0 && k < len(b.TopVideos) && IsShort(b.TopVideos[k]) {
				shorts++
				continue
			}
			seen[h.Index] = true
		}
		if n >= 2 && shorts == 0 {
			t.Fatalf("setup: %d videos, no Shorts on the page", n)
		}
		tx := strings.Join(strings.Fields(texts(Layout{Content: ops})), " ")
		has := strings.Contains(tx, "current video")
		if want := len(seen) < 8; has != want {
			t.Errorf("%d videos, page shows %d: line %v, want %v", n, len(seen), has, want)
		}
		if has && !strings.Contains(tx, fmt.Sprintf("Only %d current", len(seen))) {
			t.Errorf("%d videos: the line's count isn't the page's %d:\n%s", n, len(seen), tx)
		}
	}
}
