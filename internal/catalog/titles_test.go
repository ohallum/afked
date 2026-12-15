package catalog

import (
	"os"
	"strings"
	"testing"
)

// TestHubTitles (founder, 2026-12-12: "I have them all, but some people
// only play a few"): Call of Duty players choose their titles; headlines
// naming only titles they don't play are left out; general news stays;
// nothing chosen shows everything.
func TestHubTitles(t *testing.T) {
	p := ProfileFor("steam-1938090")
	if p == nil || p.Pins == nil || !p.Pins.Filter || len(p.Pins.Values) != 5 {
		t.Fatalf("CoD hub titles: %+v", p)
	}
	ps := p.Pins
	mine := []string{"Black Ops 7", "Warzone"}
	for title, want := range map[string]bool{
		"Call of Duty: Modern Warfare 4 Season 1 Reloaded":                  false,
		"Real footage to be removed from Modern Warfare 4 after backlash":   false,
		"All weapon buffs and nerfs in Modern Warfare 4 & Warzone Season 1": true,
		"Black Ops 7 Season 1 patch notes":                                  true,
		"Best BO6 loadouts":                                                 false,
		"Call of Duty League 2027 schedule":                                 false, // CDL is a title of its own now
		"Season 1 Reloaded is live":                                         true,
		"BO70 is not a title":                                               true,
	} {
		if got := ps.Keeps(mine, title); got != want {
			t.Errorf("%q: kept %v, want %v", title, got, want)
		}
	}
	if !ps.Keeps(nil, "Call of Duty: Modern Warfare 4 Season 1 Reloaded") {
		t.Error("nothing chosen shows everything")
	}
}

// TestCoDTitleLabels: content audit 2026-12-14 §1. Every Call of Duty story
// says its title: DMZ is Modern Warfare 4, the Kickoff Classic is CDL.
func TestCoDTitleLabels(t *testing.T) {
	ps := ProfileFor("steam-1938090").Pins
	for title, want := range map[string]string{
		"DMZ gets PvE mode in Season 1 Reloaded":  "MW4",
		"#CDL2027 Kickoff Classic | Day 2":        "CDL",
		"Black Ops 7 Season 1 patch notes":        "BO7",
		"Warzone Resurgence playlist update":      "WZ",
		"Call of Duty: Season 1 Reloaded is live": "",
	} {
		v := ps.TitleOf(title)
		got := ""
		if v != "" {
			got = ps.Short(v)
		}
		if got != want {
			t.Errorf("%q: %q, want %q", title, got, want)
		}
	}
	if ps.Chosen(nil, "bo7") != nil {
		t.Error("a Black Ops 7 install filtered titles without a choice")
	}
}

// TestFCIsCurrent: content audit 2026-12-14 P0-4. The live game is EA
// SPORTS FC 27 (Steam 4080220, Sep 25 2026), not FC 25.
func TestFCIsCurrent(t *testing.T) {
	cat, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	g := cat.BySteamAppID(4080220)
	if g == nil || g.Name != "EA SPORTS FC 27" || g.ID != "steam-4080220" {
		t.Fatalf("FC entry: %+v", g)
	}
	if cat.LookupKey("steam-2669320") != nil && cat.LookupKey("steam-2669320").Name == "EA SPORTS FC 25" {
		t.Fatal("FC 25 is still a catalog game")
	}
}

// TestSourceRegistryB101: source-intel batch 1 (B1-01). No Dot Esports
// (403, never polled) or PC Invasion (stale) feeds; Warframe reads its own
// updates page, not the 403 forum XML; WoW Classic has its own Wowhead feed.
func TestSourceRegistryB101(t *testing.T) {
	b, err := os.ReadFile("catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, gone := range []string{"dotesports.com", "pcinvasion.com", "forums.warframe.com/forum/3-pc-update-notes.xml"} {
		if strings.Contains(s, gone) {
			t.Errorf("%s is still in the catalog", gone)
		}
	}
	cat, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	has := func(id, url string) bool {
		g := cat.LookupKey(id)
		for _, f := range g.Feeds {
			if f.URL == url {
				return true
			}
		}
		return false
	}
	if !has("bnet-wowclassic", "https://www.wowhead.com/news/rss/classic") {
		t.Error("WoW Classic has no Wowhead Classic feed")
	}
	if !has("steam-230410", "https://www.warframe.com/updates") {
		t.Error("Warframe doesn't read warframe.com/updates")
	}
}

// TestOfficialFeedsB106: source intel B1-06 (2026-12-14). Games whose Steam
// tag is stale read their developer's own feed.
func TestOfficialFeedsB106(t *testing.T) {
	cat, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for id, url := range map[string]string{
		"steam-1422450": "https://forums.playdeadlock.com/forums/changelog.10/index.rss",
		"steam-252490":  "https://rust.facepunch.com/rss/news",
		"steam-1085660": "https://www.bungie.net/en/Rss/NewsByCategory",
		"roblox":        "https://devforum.roblox.com/c/updates/announcements/36.rss",
		"steam-227300":  "https://blog.scssoft.com/feeds/posts/default",
		"steam-39210":   "https://na.finalfantasyxiv.com/lodestone/news/topics.xml",
	} {
		ok := false
		for _, f := range cat.LookupKey(id).Feeds {
			ok = ok || f.URL == url && f.Kind == "official"
		}
		if !ok {
			t.Errorf("%s lacks %s", id, url)
		}
	}
}
