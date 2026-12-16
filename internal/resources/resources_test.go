package resources

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
)

func cat(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func ids(xs []Resource) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x.ID] = true
	}
	return m
}

// TestRegistryValid: every record is complete, HTTPS, public, unique,
// uses known categories/intents and maps to real games and editions.
func TestRegistryValid(t *testing.T) {
	r, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if probs := r.Validate(cat(t)); len(probs) > 0 {
		t.Fatalf("%d problems:\n%s", len(probs), strings.Join(probs, "\n"))
	}
}

// TestUnsafeURLs: handoff §04 (https only, no local/private targets,
// no credentials, no executables).
func TestUnsafeURLs(t *testing.T) {
	for _, u := range []string{"http://example.com/", "https://localhost/", "https://127.0.0.1/", "https://10.0.0.5/x",
		"https://intranet/", "https://user:pw@example.com/", "javascript:alert(1)", "file:///C:/x", "https://example.com/tool.exe", "https://example.com/pack.zip"} {
		if SafeURL(u) == nil {
			t.Errorf("accepted %s", u)
		}
	}
	if err := SafeURL("https://www.raidbots.com/"); err != nil {
		t.Fatal(err)
	}
}

// TestEditionsAreSeparate: never assume Retail WoW tools support Classic
// or WoW Forever; PoE 1 and 2 stay separate; unknown edition = shared only.
func TestEditionsAreSeparate(t *testing.T) {
	c := cat(t)
	retail, classic, forever, unknown := ids(For("bnet-wow@retail", c, nil)), ids(For("bnet-wow@classic", c, nil)), ids(For("bnet-wow@forever", c, nil)), ids(For("bnet-wow", c, nil))
	if !retail["raidbots"] || classic["raidbots"] || forever["raidbots"] || unknown["raidbots"] {
		t.Fatalf("Raidbots is Retail-only: retail=%v classic=%v forever=%v unknown=%v", retail["raidbots"], classic["raidbots"], forever["raidbots"], unknown["raidbots"])
	}
	if !classic["wowhead-classic"] || retail["wowhead-classic"] {
		t.Fatal("Wowhead Classic belongs to Classic")
	}
	// WoW Forever: its own verified tools (founder, 2026-12-10: the
	// Forever toolkit was empty), never Retail or Classic sites.
	if !forever["wow-official"] || !forever["wowhead-forever"] || !forever["icyveins-forever"] || !forever["curseforge-wow"] ||
		forever["wowhead"] || forever["wowhead-classic"] || forever["warcraftlogs"] || forever["icyveins-classic"] {
		t.Fatalf("WoW Forever toolkit: %v", forever)
	}
	// CurseForge serves every WoW edition, so it is shared: Retail WoW
	// detected without its edition (bnet-wow) gets it too (QA v0.93.8:
	// retail Add-ons had no CurseForge).
	if !unknown["wow-official"] || !unknown["curseforge-wow"] || unknown["wowhead-forever"] {
		t.Fatal("unknown edition: shared resources only")
	}
	if c1, c2 := ids(For("steam-238960", c, nil)), ids(For("ggg-poe2", c, nil)); c1["poe2db"] || c2["poe-trade"] || !c1["pob"] || !c2["pob-poe2"] {
		t.Fatal("PoE 1 and PoE 2 must not mix")
	}
	if cs := ids(For("steam-730", c, nil)); !cs["leetify"] || cs["dotabuff"] {
		t.Fatal("CS2 tools only for CS2")
	}
}

// TestEveryGameHasAToolkit: universal coverage across the whole catalog,
// from verified catalog data (no invented URLs). Reports coverage.
func TestEveryGameHasAToolkit(t *testing.T) {
	c := cat(t)
	empty, curated := 0, 0
	for _, g := range c.Games {
		xs := For(g.ID, c, g.Communities)
		if len(xs) == 0 {
			empty++
			t.Logf("no resources: %s", g.Name)
		}
		for _, x := range xs {
			if !x.Auto {
				curated++
				break
			}
		}
		for _, x := range xs {
			if err := SafeURL(x.URL); err != nil {
				t.Fatalf("%s: %v", g.Name, err)
			}
		}
	}
	t.Logf("%d games: %d with curated tools, %d with none at all", len(c.Games), curated, empty)
	if empty > len(c.Games)/10 {
		t.Fatalf("%d games have no resources", empty)
	}
}

// TestRankingAndFilters: favorites lift a resource; essentials stay
// between 0 and 8; filters and search combine.
func TestRankingAndFilters(t *testing.T) {
	c := cat(t)
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	xs := For("bnet-wow@retail", c, nil)
	r := Rank(xs, Prefs{}, now)
	fav := Rank(xs, Prefs{Favorites: map[string]bool{"murlok": true}}, now)
	pos := func(list []Resource, id string) int {
		for i, x := range list {
			if x.ID == id {
				return i
			}
		}
		return -1
	}
	if pos(fav, "murlok") > pos(r, "murlok") {
		t.Fatal("a favorite should not rank lower")
	}
	if e := Essentials(r, Prefs{}, now); len(e) == 0 || len(e) > 8 {
		t.Fatalf("essentials: %d", len(e))
	}
	n := 0
	for _, x := range r {
		if Match(x, "Builds", "improve build", "sim") {
			n++
			if x.ID != "raidbots" {
				t.Fatalf("unexpected match %s", x.ID)
			}
		}
	}
	if n != 1 {
		t.Fatalf("combined filter matched %d", n)
	}
}

// TestNoNetwork: resolving resources never needs the network (the
// registry is bundled; universal ones come from the catalog).
func TestNoNetwork(t *testing.T) {
	c := cat(t)
	start := time.Now()
	for _, g := range c.Games {
		For(g.ID, c, g.Communities)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("too slow for a local lookup: %v", d)
	}
}

// TestDiscordDoesNotDominate: founder screenshot (WoW Forever, 2026-12-10)
// showed six Discord servers in the toolkit. At most two.
func TestDiscordDoesNotDominate(t *testing.T) {
	c := cat(t)
	var comms []catalog.Community
	for i := 0; i < 6; i++ {
		comms = append(comms, catalog.Community{Name: fmt.Sprintf("Server %d", i), URL: fmt.Sprintf("https://discord.gg/x%d", i), Verified: "2026-12-01"})
	}
	n := 0
	for _, x := range For("bnet-wow@forever", c, comms) {
		if strings.Contains(x.URL, "discord.gg") {
			n++
		}
	}
	if n != 0 {
		t.Fatalf("%d Discord servers in the Toolkit (they belong in Community)", n)
	}
	for _, x := range For("bnet-wow@forever", c, comms) {
		if strings.Contains(x.URL, "reddit.com") {
			t.Fatal("subreddits belong in Community, not the Toolkit")
		}
	}
}

// TestEveryEditionHasTools (founder, 2026-12-10): when a game's editions
// have their own tools, no edition may be left with only the official
// site and community links.
func TestEveryEditionHasTools(t *testing.T) {
	c := cat(t)
	for _, g := range c.Games {
		if len(g.Editions) == 0 || g.Hub {
			continue // a hub's titles share the hub's tools (TestHubTitlesShareTools)
		}
		any := false
		count := map[string]int{}
		for _, e := range g.Editions {
			for _, x := range For(g.ID+"@"+e.ID, c, nil) {
				if x.Compat == "exact" && !has(x.Categories, "Community") && !has(x.Categories, "Official") {
					count[e.ID]++
					any = true
				}
			}
		}
		if !any {
			continue
		}
		for _, e := range g.Editions {
			if count[e.ID] < 3 {
				t.Errorf("%s: edition %q has %d tools of its own", g.Name, e.Name, count[e.ID])
			}
		}
	}
}

// TestHubTitlesShareTools (v0.71 P0.2): Black Ops 7 became a title of the
// Call of Duty hub; it keeps every tool the hub has (it had none of its
// own before) and nothing is lost from the hub.
func TestHubTitlesShareTools(t *testing.T) {
	c := cat(t)
	names := func(key string) map[string]bool {
		m := map[string]bool{}
		for _, x := range For(key, c, nil) {
			if x.Compat == "exact" {
				m[x.Name] = true
			}
		}
		return m
	}
	hub := names("steam-1938090")
	if len(hub) < 3 {
		t.Fatalf("hub tools: %v", hub)
	}
	for _, title := range []string{"steam-1938090@bo7", "steam-1938090@bo6"} {
		got := names(title)
		for n := range hub {
			if !got[n] {
				t.Errorf("%s lost %s", title, n)
			}
		}
	}
}

// TestPinScope (v0.71 P0.5): the CurseForge (WoW addons) pin serves WoW's
// editions only; "all WoW editions" lists exactly those; 20 other games
// never qualify.
func TestPinScope(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !ServesKey("curseforge-wow", "bnet-wow@forever", cat) || !ServesKey("curseforge-wow", "bnet-wow@classic", cat) {
		t.Error("CurseForge serves WoW editions")
	}
	n := 0
	for i := range cat.Games {
		k := cat.KeyOf(&cat.Games[i])
		if strings.HasPrefix(k, "bnet-wow") || n >= 20 {
			continue
		}
		n++
		if ServesKey("curseforge-wow", k, cat) || ServesKey("curseforge-wow", k+"@x", cat) {
			t.Errorf("CurseForge (WoW) serves %s", k)
		}
	}
	if n < 20 {
		t.Fatalf("only %d games checked", n)
	}
	eds := EditionKeys("curseforge-wow", "bnet-wow@forever", cat)
	if len(eds) != 3 {
		t.Errorf("editions %v", eds)
	}
	for _, k := range eds {
		if !strings.HasPrefix(k, "bnet-wow@") {
			t.Errorf("edition %s", k)
		}
	}
	if EditionKeys("curseforge-wow", "steam-730", cat) != nil {
		t.Error("no editions outside WoW")
	}
	if ShortFamily("World of Warcraft") != "WoW" || ShortFamily("Call of Duty") != "CoD" || ShortFamily("Fortnite") != "Fortnite" {
		t.Error("ShortFamily")
	}
}

// TestTimeoutIsNotGone (2026-12-15): callofduty.com timed out twice from
// the CI link checker and the Call of Duty hub lost its tools.
func TestTimeoutIsNotGone(t *testing.T) {
	if (linkStatus{Failures: 2, Last: `Get "https://www.callofduty.com/blog": context deadline exceeded`}).gone() {
		t.Error("a timeout hid a tool")
	}
	if !(linkStatus{Failures: 2, Last: "HTTP 404"}).gone() {
		t.Error("a 404 page stays")
	}
}
