package catalog

import (
	"strings"
	"testing"
)

func TestCandidatesParse(t *testing.T) {
	cands, err := DiscordCandidates()
	if err != nil {
		t.Fatal(err)
	}
	c, _ := Load()
	for key, list := range cands {
		if c.LookupKey(key) == nil {
			t.Errorf("candidate game %q is not in the catalog", key)
		}
		for _, d := range list {
			if d.Code == "" || strings.ContainsAny(d.Code, "/ ") {
				t.Errorf("%s: bad invite code %q", key, d.Code)
			}
		}
	}
}

func TestTopCommunitiesFile(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for key, list := range c.top {
		// 20 since v0.43.0 ("20 Discords per game", validate.MaxCommunities);
		// this test still said 10, so the weekly Discord job failed its own
		// check from Dec 11 and the lists stopped updating.
		if len(list) > 20 {
			t.Errorf("%s: %d servers, max 20", key, len(list))
		}
		for i, m := range list {
			if m.Verified == "" || !strings.HasPrefix(m.URL, "https://discord.gg/") {
				t.Errorf("%s: unverified or non-invite entry %+v", key, m)
			}
			if i > 0 && m.Members > list[i-1].Members {
				t.Errorf("%s: not sorted by members", key)
			}
		}
	}
}

func TestCommunitiesForEditionFallback(t *testing.T) {
	c := &Catalog{top: map[string][]Community{"bnet-wow": {{Name: "WoW", URL: "https://discord.gg/wow", Verified: "2026-12-07", Members: 5}}}}
	if got := c.CommunitiesFor("bnet-wow@forever"); len(got) != 1 {
		t.Fatalf("edition should fall back to base game, got %v", got)
	}
}

// TestCommunitiesOwnGameOnly (audit 2026-12-14, rule 8): GTA V's community
// list never shows the GTA VI Discord; its own servers stay.
func TestCommunitiesOwnGameOnly(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cs := c.CommunitiesFor("steam-271590")
	if len(cs) == 0 {
		t.Fatal("GTA V has no communities")
	}
	for _, cm := range cs {
		if cm.Name == "GTA VI" {
			t.Fatal("GTA VI's Discord in GTA V")
		}
	}
	// Series-wide servers stay; another game's doesn't.
	has := func(key, name string) bool {
		for _, cm := range c.CommunitiesFor(key) {
			if cm.Name == name {
				return true
			}
		}
		return false
	}
	if !has("steam-2246340", "Monster Hunter Gathering Hall") || !has("bnet-wowclassic", "Wowhead: World of Warcraft (WoW)") {
		t.Fatal("a series-wide server was dropped")
	}
	if has("riot-lol", "Teamfight Tactics") {
		t.Fatal("TFT's server in League of Legends")
	}
	// No game loses its own communities to the check.
	for _, g := range c.Games {
		if len(c.top[g.ID]) > 0 && len(c.CommunitiesFor(g.ID)) == 0 {
			t.Errorf("%s lost all its communities", g.ID)
		}
	}
}

// TestOwnNameInsideOutsideName: an outside game's name that is part of
// this game's own ("dark souls" in DARK SOULS III) never hides its news;
// an outside game that contains this one's ("GTA VI" holds "GTA") is
// still another game.
func TestOwnNameInsideOutsideName(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.OffTopic("steam-374320", "Dark Souls III patch 1.15 balance changes") {
		t.Fatal("DARK SOULS III's own news marked off-topic")
	}
	if !c.OffTopic("steam-271590", "GTA VI trailer 3 breakdown") {
		t.Fatal("GTA VI news kept in GTA V")
	}
	if c.OffTopic("steam-1716740", "Starfield update 1.15 adds new ships") {
		t.Fatal("Starfield's own news marked off-topic")
	}
}

// TestOutsideGameLeads: an outside game leading the headline is still that
// game's story even when this one is named later ("GTA 6 mod lets players
// browse the internet and play Minecraft").
func TestOutsideGameLeads(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.OffTopic("mojang-minecraft", "GTA 6 mod lets players browse the internet and play Minecraft") {
		t.Fatal("GTA 6 story kept in Minecraft")
	}
	if c.OffTopic("mojang-minecraft", "Minecraft x GTA 6 crossover map is wild") {
		t.Fatal("a crossover is both games'")
	}
}
