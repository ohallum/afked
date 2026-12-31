package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.95.2-RC3: Diablo III's "The Darkening of Tristram Returns December
// 31, 2026" starts at 4 p.m. PST; at 11:55 PM MT on Dec 30 AFKed said
// "Live". An event with a stated time isn't live before it, in any zone.
func TestEventNotLiveBeforeItsStatedTime(t *testing.T) {
	mt := time.FixedZone("MT", -7*3600)
	it := sources.Item{ID: "d3", Title: "The Darkening of Tristram Returns December 31, 2026", Source: "Blizzard (Diablo III)", Official: true, Kind: "official",
		Summary: "The Darkening of Tristram returns December 31 at 4 p.m. PST. Both parts of the event end January 31 at 4 p.m. PST.",
		URL:     "https://news.blizzard.com/en-gb/article/24322562", Published: time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)}
	b := Briefing{GameKey: "bnet-diablo3", GameName: "Diablo III", Stories: []Story{{Item: it, Ends: time.Date(2027, 1, 31, 16, 0, 0, 0, time.FixedZone("PST", -8*3600))}}}
	at := func(now time.Time) string {
		for _, u := range ComingUp(b, now) {
			if strings.Contains(u.Name, "Darkening") {
				return u.When(now)
			}
		}
		return ""
	}
	if w := at(time.Date(2026, 12, 30, 23, 55, 0, 0, mt)); strings.HasPrefix(w, "Live") || w == "" {
		t.Errorf("Dec 30 11:55 PM MT: %q, want tomorrow", w)
	}
	if w := at(time.Date(2026, 12, 31, 12, 0, 0, 0, mt)); w != "Today · starts 5:00 PM" {
		t.Errorf("Dec 31 noon MT: %q, want \"Today · starts 5:00 PM\"", w)
	}
	if w := at(time.Date(2026, 12, 31, 17, 1, 0, 0, mt)); !strings.HasPrefix(w, "Live") {
		t.Errorf("Dec 31 5:01 PM MT: %q, want Live", w)
	}
}

// QA v0.95.2-RC3: Fortnite's Latest update stayed empty with Polygon's
// "Fortnite Winterfest Officially Goes Live…" (Dec 17) in the cache: the
// press fallback read four outlets and patch words only. Any editorial
// outlet's coverage of a live update or event counts; leaks, countdowns,
// codes, guides, lists, the shop and fan sites don't.
func TestPressFallbackCoversLiveUpdates(t *testing.T) {
	now := time.Date(2026, 12, 31, 7, 0, 0, 0, time.UTC)
	mk := func(id, title, src, role, cat string, age int) sources.Item {
		return sources.Item{ID: id, Title: title, Source: src, Role: role, Kind: "press", Category: sources.Category(cat), URL: "https://example.com/" + id, Published: now.AddDate(0, 0, -age)}
	}
	in := Input{Now: now, Items: []sources.Item{
		mk("live", "Fortnite Winterfest Officially Goes Live with Free Presents for Every Player", "Polygon", "press", "news", 14),
		mk("leak", "Fortnite leak reveals Lord of the Rings crossover with Sauron boss", "Polygon", "press", "news", 13),
		mk("count", "Fortnite x The Lord of the Rings release countdown: Exact date and time", "Destructoid", "press", "update", 4),
		mk("list", "All Fortnite Winterfest 2026 presents and gifts list", "Polygon", "press", "news", 13),
		mk("skins", "Fortnite Doctor Doom & Cyclops Skins Release Time", "Game Rant", "press", "update", 16),
		mk("site", "New Trinkets from Season 3 Raids in Patch 12.2", "Wowhead", "site", "patch", 1),
		mk("codes", "Shinobi Origins codes (December 2026)", "PCGamesN", "press", "news", 1),
	}}
	p := pressPatch(in)
	if p == nil || p.ID != "live" {
		t.Fatalf("pressPatch = %v, want Polygon's Winterfest goes live", p)
	}
	if strings.Contains(PressPatchWhy, "posted none") {
		t.Error("the empty card claims outlets posted nothing: AFKed only knows what it read")
	}
}

// QA v0.95.2-RC3: "On Dec. 17, the highly anticipated patch dropped…"
// became the highlight "17, the highly…". Abbreviations don't end
// sentences; old cached fragments are dropped.
func TestAbbreviationsDontSplitSentences(t *testing.T) {
	got := sources.SplitSentences("Fortnite Winterfest is back. On Dec. 17, the highly anticipated patch dropped in the early morning. It ends Jan. 6 at 9 a.m. ET for everyone.")
	if len(got) != 3 || !strings.HasPrefix(got[1], "On Dec. 17") {
		t.Errorf("sentences: %q", got)
	}
	if !reBrokenSentence.MatchString("17, the highly anticipated patch dropped in the early morning") || reBrokenSentence.MatchString("The cabin is now back in the lobby") {
		t.Error("broken-sentence guard is wrong")
	}
}
