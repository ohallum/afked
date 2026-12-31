package sitecheck

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Pinned site screenshots (R3 hotfix, 2026-12-30): every hero and Adaptive
// Menus slot pins a top supported game AND a tab, and no two slots of one
// kind ask for the same tab first, so the twice-weekly refresh can't push
// every slot back to one tab.
func TestScreenshotPinsVaried(t *testing.T) {
	b, err := os.ReadFile("../../scripts/marketing-pins.txt")
	if err != nil {
		t.Fatal(err)
	}
	first := map[string]map[string]string{}
	games := map[string]map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "|")
		if len(f) != 5 || (f[0] != "hero" && f[0] != "menu") {
			t.Fatalf("bad pin line %q", line)
		}
		tab := strings.TrimSpace(strings.Split(f[4], ",")[0])
		if tab == "" {
			t.Errorf("%s %s pins no tab", f[0], f[3])
		}
		if first[f[0]] == nil {
			first[f[0]], games[f[0]] = map[string]string{}, map[string]bool{}
		}
		if g, dup := first[f[0]][strings.ToLower(tab)]; dup {
			t.Errorf("%s slots %s and %s both ask for %q first", f[0], g, f[3], tab)
		}
		first[f[0]][strings.ToLower(tab)] = f[3]
		games[f[0]][f[3]] = true
	}
	for _, g := range []string{"League of Legends", "Fortnite", "Call of Duty", "Counter-Strike 2", "Marvel Rivals", "Path of Exile 2", "GTA V", "VALORANT"} {
		if !games["hero"][g] {
			t.Errorf("hero has no %s slot", g)
		}
	}
	if len(games["menu"]) < 5 {
		t.Errorf("only %d Adaptive Menus slots", len(games["menu"]))
	}
}

// The phones-only bottom bar (R3 mobile pass): on the homepage and every
// game page, never on /download/, with only the two buttons in it, and the
// body padded so it covers nothing.
func TestMobileBarPlacement(t *testing.T) {
	bar := regexp.MustCompile(`(?s)<div class="?mbar"?[^>]*>(.*?)</div></div>`)
	for _, p := range []string{"index.html", "games/index.html", "games/minecraft/index.html", "games/league-of-legends/index.html"} {
		b, err := os.ReadFile("../../site/public/" + p)
		if err != nil {
			t.Fatal(err)
		}
		m := bar.FindStringSubmatch(string(b))
		if m == nil {
			t.Errorf("%s has no mobile bar", p)
			continue
		}
		if strings.Contains(m[1], "<p") || strings.Count(m[1], "<button") != 2 {
			t.Errorf("%s bar should hold only the two buttons: %s", p, m[1])
		}
		if !strings.Contains(string(b), "padding-bottom:calc(72px") {
			t.Errorf("%s doesn't pad the body for the bar", p)
		}
	}
	b, _ := os.ReadFile("../../site/public/download/index.html")
	if strings.Contains(string(b), "mbar") {
		t.Error("/download/ has the mobile bar")
	}
}
