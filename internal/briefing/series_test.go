package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.94.9-RC2: two back-to-back BG Fox Gaming cards on GTA V's Watch
// with the same title and picture (a daily series, Dec 23 and Dec 20);
// the same pattern on Tarkov (LVNDMARK's title three times, Pestily's
// numbered streams). One episode per channel's series, the newest, on
// every game; different videos and other channels stay.
func TestOneEpisodePerSeries(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 18, 0, 0, 0, time.UTC) }
	v := func(ch, title string, d int) Story {
		return Story{Item: sources.Item{ID: "yts:" + ch + title, Source: ch, Title: title, Category: sources.CatVideo, Published: day(d)}}
	}
	cases := []struct {
		game string
		in   []Story
		want []string // titles kept, in order
	}{
		{"Grand Theft Auto V", []Story{
			v("BG Fox Gaming", "GTA Online: Street Dealers, Gun Van &amp; Shipwreck Locations (December 23rd 2026) - Ultimate Guide!", 23),
			v("BG Fox Gaming", "GTA Online: Street Dealers, Gun Van &amp; Shipwreck Locations (December 20th 2026) - Ultimate Guide!", 20),
			v("Another creator", "GTA Online: Street Dealers, Gun Van & Shipwreck Locations (December 22nd 2026)", 22),
			v("BG Fox Gaming", "GTA Online Weekly Update: Double Money on Heists", 24),
		}, []string{
			"GTA Online: Street Dealers, Gun Van &amp; Shipwreck Locations (December 23rd 2026) - Ultimate Guide!",
			"GTA Online: Street Dealers, Gun Van & Shipwreck Locations (December 22nd 2026)",
			"GTA Online Weekly Update: Double Money on Heists",
		}},
		{"Escape from Tarkov", []Story{
			v("Pestily", "LVL 0-18 | SEASON 2 START LIVE AND GAMING!", 27),
			v("Pestily", "First Raid with Schizo Perk - Full Raid - Escape from Tarkov", 26),
			v("Pestily", "LVL 28+ | DAY 2 | SEASON 2 START LIVE AND GAMING!", 28),
			v("LVNDMARK", "ESCAPE FROM TARKOV - SEASON 2 IS HERE", 27),
			v("LVNDMARK", "ESCAPE FROM TARKOV - SEASON 2 TOMORROW", 26),
			v("LVNDMARK", "ESCAPE FROM TARKOV - SEASON 2 IS HERE", 28),
		}, []string{
			"First Raid with Schizo Perk - Full Raid - Escape from Tarkov",
			"LVL 28+ | DAY 2 | SEASON 2 START LIVE AND GAMING!",
			"ESCAPE FROM TARKOV - SEASON 2 TOMORROW",
			"ESCAPE FROM TARKOV - SEASON 2 IS HERE",
		}},
		{"Old School RuneScape", []Story{
			v("Creator", "OSRS Weekly News Recap Episode 12", 21),
			v("Creator", "OSRS Weekly News Recap Episode 13", 28),
			v("Creator", "Ironman Guide to Varlamore", 25),
		}, []string{"OSRS Weekly News Recap Episode 13", "Ironman Guide to Varlamore"}},
		{"Call of Duty", []Story{ // a number in a name is not an episode number
			v("UnitedG", "Call of Duty: Black Ops 6 Multiplayer Gameplay [4K]", 26),
			v("UnitedG", "Call of Duty: Black Ops 7 Multiplayer Gameplay [4K]", 27),
		}, []string{"Call of Duty: Black Ops 6 Multiplayer Gameplay [4K]", "Call of Duty: Black Ops 7 Multiplayer Gameplay [4K]"}},
		{"Counter-Strike 2", []Story{ // short titles say too little: both stay
			v("Creator", "CS2 Update 2", 27),
			v("Creator", "CS2 Update 3", 28),
		}, []string{"CS2 Update 2", "CS2 Update 3"}},
	}
	for _, c := range cases {
		got := oneEpisodePerSeries(c.in)
		var titles []string
		for _, s := range got {
			titles = append(titles, s.Title)
		}
		if len(titles) != len(c.want) {
			t.Errorf("%s: kept %q, want %q", c.game, titles, c.want)
			continue
		}
		for i := range titles {
			if titles[i] != c.want[i] {
				t.Errorf("%s: kept %q, want %q", c.game, titles, c.want)
				break
			}
		}
	}
}

// Through the whole briefing: the episodes a player sees in Watch.
func TestBuildShowsOneEpisodePerSeries(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	var items []sources.Item
	for i, d := range []int{23, 20} {
		items = append(items, sources.Item{ID: "yts:fox" + string(rune('a'+i)), GameKey: "steam-271590", Source: "BG Fox Gaming", Publisher: "YouTube", Kind: "video", Category: sources.CatVideo,
			Title: "GTA Online: Street Dealers, Gun Van & Shipwreck Locations (December " + map[int]string{23: "23rd", 20: "20th"}[d] + " 2026) - Ultimate Guide!",
			URL:   "https://www.youtube.com/watch?v=fox" + string(rune('a'+i)), Views: 370, Published: time.Date(2026, 12, d, 15, 0, 0, 0, time.UTC)})
	}
	b := Build(Input{GameKey: "steam-271590", GameName: "Grand Theft Auto V", Now: now, CachedAt: now, Items: items})
	n := 0
	for _, v := range b.TopVideos {
		if v.Source == "BG Fox Gaming" {
			n++
			if v.Published.Day() != 23 {
				t.Errorf("kept the Dec %d episode, want the newest (Dec 23)", v.Published.Day())
			}
		}
	}
	if n != 1 {
		t.Errorf("BG Fox Gaming's daily series appears %d times in Watch, want 1", n)
	}
}
