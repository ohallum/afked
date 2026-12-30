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
		"Tarkov Season 2 – ALLES, was wir bisher wissen!",         // QA v0.94.7-RC6 (German)
		"Split Fiction Tapi Aku Asyik Kena EMOTIONAL DAMAGE",      // Indonesian
		"Split Fiction en coop avec ma fille : son verdict, 9/10", // French
	} {
		if !otherLanguage(s) {
			t.Errorf("%q is labelled another language", s)
		}
	}
	for _, s := range []string{"There's a NEW Prison in GTA 5!", "Hindsight: Tarkov wipe review", "What is this weapon? Everything we know", "Is the new patch worth it", "Aku Aku mask location guide"} {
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

// QA v0.94.7-RC6: Split Fiction's Watch page was blank with no word why.
// When videos were found but none can be listed, the page says why, by
// reason, and leads into the YouTube and Twitch links.
func TestEmptyWatchSaysWhy(t *testing.T) {
	mk := func(id, title string) string {
		return fmt.Sprintf(`{"id":"%s","title":%q,"channel":"C%s","views":120,"via":"search","published":"%s","thumb":"https://i.ytimg.com/vi/%s/hq.jpg","seconds":800}`,
			id, title, id, catchNow.Add(-50*time.Hour).Format(time.RFC3339), id)
	}
	file := []byte(`{"steam-2001120":{"updated":"` + catchNow.Add(-2*time.Hour).Format(time.RFC3339) + `","videos":[` +
		mk("a1", "Split Fiction Tapi Aku Asyik Kena EMOTIONAL DAMAGE") + "," +
		mk("a2", "Split Fiction en coop avec ma fille : son verdict, 9/10") + "," +
		mk("a3", "Split Fiction w/ my brother (Pt 1)") + `]}}`)
	vids := sources.TopVideoItems(file, "steam-2001120", catchNow)
	b := briefing.Build(briefing.Input{GameKey: "steam-2001120", GameName: "Split Fiction", Now: catchNow, CachedAt: catchNow,
		Items: vids, Settings: store.Settings{FirstRunLookbackD: 30}})
	if len(b.TopVideos) == 0 {
		t.Fatal("setup: no videos reached the briefing")
	}
	ops, _, _ := watchTab(ApproxMeasurer{}, b, UIState{}, 660, catchNow)
	var txt []string
	for _, o := range ops {
		if o.Kind == OpText {
			txt = append(txt, o.Text)
		}
	}
	all := strings.Join(txt, " ")
	if !strings.Contains(all, "AFKed found about Split Fiction") || !strings.Contains(all, "in another language") || !strings.Contains(all, "These links find more on YouTube and Twitch") {
		t.Errorf("empty Watch page doesn't say why: %s", all)
	}
	if got := emptyWatchLine(briefing.Briefing{GameName: "Split Fiction", TopVideos: []briefing.Story{{Item: sources.Item{Title: "Split Fiction en coop avec ma fille", URL: "https://youtube.com/watch?v=x", Published: catchNow}}}}, catchNow); got != "The one video AFKed found about Split Fiction can't go on this page: it's in another language. These links find more on YouTube and Twitch:" {
		t.Errorf("one video: %q", got)
	}
}

// QA v0.94.7-RC6 / v0.94.8 plan: Watch rows cut a title to one line.
// Hovering a video shows its full title, channel, views and day, under the
// row; nothing shows when nothing is hovered, or once it scrolls away.
func TestWatchHoverShowsTheFullTitle(t *testing.T) {
	long := "Battlefield 6 Season 2 complete loadout guide: every assault rifle, every attachment and the settings pros use"
	file := []byte(`{"steam-2807960":{"updated":"` + catchNow.Add(-2*time.Hour).Format(time.RFC3339) + `","videos":[` +
		fmt.Sprintf(`{"id":"vlong","title":%q,"channel":"LoadoutLab","views":48200,"via":"search","published":"%s","thumb":"https://i.ytimg.com/vi/vlong/hq.jpg"}`, long, catchNow.Add(-30*time.Hour).Format(time.RFC3339)) + `]}}`)
	b := briefing.Build(briefing.Input{GameKey: "steam-2807960", GameName: "Battlefield 6", Now: catchNow, CachedAt: catchNow,
		Items: sources.TopVideoItems(file, "steam-2807960", catchNow), Intel: catalog.ProfileFor("steam-2807960"), Settings: store.Settings{FirstRunLookbackD: 30}})
	L := Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 627, 1400, catchNow)
	var row *Hit
	for i, h := range L.Hits {
		if h.InContent && h.ContentTip && strings.HasPrefix(h.Tip, long) {
			row = &L.Hits[i]
		}
	}
	if row == nil {
		t.Fatal("no Watch row carries the full title")
	}
	topText := func(L Layout) string {
		var s []string
		for _, o := range L.Top {
			if o.Kind == OpText {
				s = append(s, o.Text)
			}
		}
		return strings.Join(s, " ")
	}
	if strings.Contains(topText(L), "LoadoutLab") {
		t.Error("a tooltip with nothing hovered")
	}
	hov := Build(b, UIState{Tab: TabWatch, Hover: HoverKey{Action: row.Action, Index: row.Index}}, ApproxMeasurer{}, 627, 1400, catchNow)
	got := topText(hov)
	for _, want := range []string{"every attachment", "LoadoutLab · 48K views · posted Dec", "Click to watch on YouTube"} {
		if !strings.Contains(got, want) {
			t.Errorf("hover tooltip lacks %q: %s", want, got)
		}
	}
	gone := Build(b, UIState{Tab: TabWatch, Hover: HoverKey{Action: row.Action, Index: row.Index}, Scroll: 5000}, ApproxMeasurer{}, 627, 400, catchNow)
	if gone.MaxScroll > row.Y+row.H && strings.Contains(topText(gone), "LoadoutLab") {
		t.Error("tooltip drawn for a row scrolled out of view")
	}
}

// QA v0.95.1-RC1 to RC3: No Man's Sky's Watch said "the newest is from Sep
// 13, 2010": the channel AFKed followed was someone else's, with Duke
// Nukem videos from 2010. The catalog no longer follows it, and no empty
// Watch names a date over a year old.
func TestEmptyWatchNoAncientDate(t *testing.T) {
	now := time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC)
	b := briefing.Briefing{GameName: "No Man's Sky", VideosSeen: 4, NewestVideo: time.Date(2010, 9, 13, 0, 0, 0, 0, time.UTC)}
	var tx strings.Builder
	for _, op := range Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 560, 2000, now).Content {
		tx.WriteString(op.Text + " ")
	}
	if strings.Contains(tx.String(), "2010") || !strings.Contains(tx.String(), "No creator videos about No Man's Sky") {
		t.Errorf("empty Watch: %q", tx.String())
	}
	b.NewestVideo = now.AddDate(0, 0, -40)
	tx.Reset()
	for _, op := range Build(b, UIState{Tab: TabWatch}, ApproxMeasurer{}, 560, 2000, now).Content {
		tx.WriteString(op.Text + " ")
	}
	if !strings.Contains(tx.String(), "the newest is from") {
		t.Error("a recent newest date is still named")
	}
}
