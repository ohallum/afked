package catalog

import (
	"regexp"
	"strings"
	"testing"
)

// TestEveryGameHasAProfile (founder brief 2026-12-12): every supported game
// has its own intelligence profile with 4–6 primary categories, valid
// kinds, sources over HTTPS for its own topics, and working matchers.
func TestEveryGameHasAProfile(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	ps, err := Profiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range c.Games {
		id := g.ID
		if g.Canonical != "" {
			id = g.Canonical // a title of a hub: steam-1938090@bo7 (v0.71 P0.2)
		}
		if ps[id] == nil {
			t.Errorf("%s (%s) has no intelligence profile", g.ID, g.Name)
		}
	}
	access := map[string]bool{"feed": true, "link": true, "api-needs-approval": true}
	kinds := map[string]bool{"official": true, "specialist": true, "database": true, "stats": true, "wiki": true, "creator": true, "community": true}
	for key, p := range ps {
		if c.LookupKey(key) == nil {
			t.Errorf("profile %s: not a catalog game", key)
		}
		if n := len(p.Primary); n < 4 || n > 6 {
			t.Errorf("%s: %d primary categories, want 4–6", key, n)
		}
		if strings.TrimSpace(p.Why) == "" {
			t.Errorf("%s: no research summary (why)", key)
		}
		ids := map[string]bool{}
		for _, tp := range p.Topics() {
			if ids[tp.ID] {
				t.Errorf("%s: topic %s twice", key, tp.ID)
			}
			ids[tp.ID] = true
			if Kinds[tp.Kind] == "" {
				t.Errorf("%s: topic %s has unknown kind %q", key, tp.ID, tp.Kind)
			}
			if tp.Label == "" {
				t.Errorf("%s: topic %s has no label", key, tp.ID)
			}
			p.Matcher(tp) // compiles
		}
		for _, n := range p.Notify {
			if !ids[n] {
				t.Errorf("%s: notify %s is not a topic", key, n)
			}
		}
		for _, s := range p.Sources {
			if !strings.HasPrefix(s.URL, "https://") {
				t.Errorf("%s: source %s not HTTPS", key, s.Name)
			}
			if !access[s.Access] || !kinds[s.Kind] {
				t.Errorf("%s: source %s access %q kind %q", key, s.Name, s.Access, s.Kind)
			}
			for _, tp := range s.Topics {
				if !ids[tp] {
					t.Errorf("%s: source %s names unknown topic %s", key, s.Name, tp)
				}
			}
		}
		for _, m := range p.Modes {
			if len(m.Match) == 0 {
				t.Errorf("%s: mode %s has no words", key, m.Name)
			}
		}
	}
}

// Real headlines land in the game's own topics (founder's reference games).
func TestProfilesSortRealHeadlines(t *testing.T) {
	cases := []struct{ key, title, topic string }{
		{"steam-1938090", "The best Warzone loadouts for long range after the Season 1 Reloaded update", "loadouts"},
		{"steam-1938090", "Double XP weekend is live in Black Ops 7 and Warzone", "xp"},
		{"bnet-wow@forever", "Best Mage leveling build and talents for WoW Forever", "builds"},
		{"bnet-wow@forever", "Barrow Deeps raid guide: every boss in WoW Forever's 10-player raid", "raids"},
		{"bnet-wow@forever", "Best gold farming spots for level 60 in WoW Forever", "farming"},
		{"steam-271590", "GTA Online weekly update: 3x GTA$ on Acid Lab sell missions", "weekly"},
		{"riot-lol", "Patch 26.24 notes: Ahri and Jinx buffs", "patch"},
		{"mojang-minecraft", "Easy iron farm for Minecraft 1.21", "farms"},
		{"steam-252490", "Best solo base design for wipe day", "bases"},
		{"steam-553850", "Best loadout against the Illuminate on difficulty 10", "loadouts"},
	}
	for _, c := range cases {
		p := ProfileFor(c.key)
		if p == nil {
			t.Fatalf("%s: no profile", c.key)
		}
		if got := p.TopicOf(c.title); got != c.topic {
			t.Errorf("%s %q: topic %q, want %q", c.key, c.title, got, c.topic)
		}
	}
	if m := ProfileFor("steam-1938090").ModeOf("Warzone Resurgence loadout"); len(m) != 1 || m[0] != "Warzone" {
		t.Errorf("CoD mode: %v", m)
	}
	if !regexp.MustCompile(`.`).MatchString(ProfileFor("steam-1245620").Why) {
		t.Fatal("empty")
	}
}

// Founder, 2026-12-12 (screenshot): "How to get your Battle.net 30-year
// recap" sat under Call of Duty's Ranked Play tab. A specific topic of a
// broad kind matches its own words only; generic topics keep the kind's.
func TestSpecificTopicsDontBorrowCatchAlls(t *testing.T) {
	ps, err := Profiles()
	if err != nil {
		t.Fatal(err)
	}
	cod := ps["steam-1938090"]
	if cod == nil {
		t.Fatal("no CoD profile")
	}
	if got := cod.TopicOf("How to get your Battle.net 30-year recap"); got == "ranked" {
		t.Fatal("Battle.net recap filed under Ranked Play")
	}
	if got := cod.TopicOf("Ranked Play returns with new skill divisions"); got != "ranked" {
		t.Fatalf("real ranked story: %q", got)
	}
	// A topic named for its kind still borrows the kind's words.
	if !borrowsKind(Topic{Kind: "progression", Label: "Beginner Tips", Match: []string{"x"}}) ||
		borrowsKind(Topic{Kind: "progression", Label: "Ranked Play", Match: []string{"ranked"}}) ||
		!borrowsKind(Topic{Kind: "patch", Label: "Balance Updates", Match: []string{"x"}}) {
		t.Fatal("borrowsKind rule")
	}
}

// TestTopicOwnWordsFirst (founder, 2026-12-14: Best Builds showed a raid
// boss guide and a Tier 0.5 gear guide): a topic's own words beat the
// generic words of another topic's kind.
func TestTopicOwnWordsFirst(t *testing.T) {
	p := ProfileFor("bnet-wow@forever")
	if p == nil {
		t.Skip("no profile")
	}
	for title, want := range map[string]string{
		"How to beat Ancient of Decay in Hyjal Summit, the first real gear check in WoW Forever": "raids",
		"How to Earn Tier 0.5 Gear in WoW: Forever - Gear Up for Raid":                           "raids",
		"Best Mage leveling build for WoW Forever":                                               "builds",
		"Best gear for your alt": "gear", // Gear Progression names it
	} {
		if got := p.TopicOf(title); got != want {
			t.Errorf("%q → %q, want %q", title, got, want)
		}
	}
}
