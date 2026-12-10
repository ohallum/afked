package siteexport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"afked/internal/catalog"
)

func TestLatestUpdateBlock(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	latestFile = filepath.Join(dir, "latest.json")
	defer func() { latestFile = "" }()
	os.WriteFile(latestFile, []byte(`{"steam-730":{"game":"Counter-Strike 2","title":"Counter-Strike 2 Update","date":"2026-12-04T00:00:00Z","facts":["AK-47 <b>first-shot</b> accuracy reduced"],"source":"Steam News","url":"https://store.steampowered.com/news/app/730"}}`), 0o644)
	pages := gamePages(cat, chrome{})
	cs := string(pages["games/counter-strike-2/index.html"])
	for _, want := range []string{"LATEST UPDATE", "DEC 4, 2026", "Counter-Strike 2 Update", "AK-47 &lt;b&gt;first-shot&lt;/b&gt; accuracy reduced", `href="https://store.steampowered.com/news/app/730"`, "Full notes there"} {
		if !strings.Contains(cs, want) {
			t.Fatalf("CS2 page lacks %q", want)
		}
	}
	if strings.Contains(string(pages["games/dota-2/index.html"]), "LATEST UPDATE") {
		t.Fatal("no block without a recent official update")
	}
}

// TestHudFor: the home page's made-up game screen shows a HUD that fits
// each hero game (founder, 2026-12-10: radar and gun for Call of Duty).
func TestHudFor(t *testing.T) {
	for name, want := range map[string]string{
		"Call of Duty": "fps", "VALORANT": "fps", "Rainbow Six Siege": "fps", "Counter-Strike 2": "fps",
		"League of Legends": "moba", "Elden Ring": "souls", "Dead by Daylight": "horror",
		"Path of Exile 2": "arpg", "World of Warcraft": "mmo", "Rocket League": "sport",
	} {
		if got := hudFor(name); got != want {
			t.Errorf("hudFor(%q) = %q, want %q", name, got, want)
		}
	}
}
