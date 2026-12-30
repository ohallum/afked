package sitecheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// R3 messaging (2026-12-30): no public page names a retired feature
// (Build Lab, The Tavern, Side Quests) or carries retired marketing lines.
// The stored changelog history is data, not a page, so it isn't checked.
func TestNoRetiredFeaturesOrLines(t *testing.T) {
	bad := regexp.MustCompile(`(?i)build[ _-]?lab|loadout builder|the tavern|side quests|less catching up\. more gaming|every game starts here|free forever|about 15 MB|an hour to play|community tab`)
	n := 0
	err := filepath.Walk("../../site/public", func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		n++
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if m := bad.FindString(string(b)); m != "" {
			t.Errorf("%s says %q", strings.TrimPrefix(p, "../../site/public/"), m)
		}
		return nil
	})
	if err != nil || n < 150 {
		t.Fatalf("walked %d pages: %v", n, err)
	}
}

// Every body download CTA leads to /download/ and, while the installer
// isn't signed, says "Coming soon for Windows."; /download/ has no live
// download link.
func TestPreLaunchCTAs(t *testing.T) {
	for _, p := range []string{"index.html", "games/index.html", "games/minecraft/index.html"} {
		b, err := os.ReadFile("../../site/public/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.Contains(s, "Coming soon for Windows.") {
			t.Errorf("%s has no pre-launch line", p)
		}
		for _, m := range regexp.MustCompile(`<a [^>]*href="([^"]*)"[^>]*>(?:<svg.*?</svg>)?Download AFKed — Free</a>`).FindAllStringSubmatch(s, -1) {
			if m[1] != "/download/" {
				t.Errorf("%s: a download CTA leads to %s", p, m[1])
			}
		}
	}
	b, _ := os.ReadFile("../../site/public/download/index.html")
	dl := string(b)
	main := dl[strings.Index(dl, "<main"):strings.Index(dl, "</main>")]
	if regexp.MustCompile(`href="[^"]*\.(exe|msi|zip)"|github\.com/[^"]*/releases|apps\.microsoft\.com`).MatchString(main) || !strings.Contains(main, `aria-disabled="true"`) {
		t.Error("/download/ must keep its download disabled until launch")
	}
}

// The homepage hero: one H1 with the locked copy, white then purple.
func TestHeroCopy(t *testing.T) {
	b, err := os.ReadFile("../../site/public/index.html")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Count(s, "<h1") != 1 || !strings.Contains(s, `<h1><span class="h-white">Game time is for gaming.</span> <span class="h-purple">Not catching up.</span></h1>`) {
		t.Error("the hero H1 isn't the approved copy")
	}
	for _, want := range []string{"Built by sweaty no-lifers. For hardcore casuals.", "Life nerfed your game time. We buffed it.", "Lightweight Windows app"} {
		if !strings.Contains(s, want) {
			t.Errorf("home page lacks %q", want)
		}
	}
}

// Game pages use the site's link style (they had browser-default blue,
// underlined links: the exporter picked the shared font block).
func TestGamePagesStyled(t *testing.T) {
	b, err := os.ReadFile("../../site/public/games/minecraft/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "a{color:#C4B5FD;text-decoration:none}") {
		t.Error("game pages lost the site's link style")
	}
}

// Adaptive Menus captions are the game's name only (2026-12-30): the
// pictures are recaptured twice a week, and a caption that lists tabs went
// wrong after the next capture (League of Legends gained Builds & Runes).
func TestMenuCaptionsNameOnly(t *testing.T) {
	b, err := os.ReadFile("../../site/marketing/project/Main.dc.html")
	if err != nil {
		t.Fatal(err)
	}
	caps := regexp.MustCompile(`<p><b>[^<]+</b>([^<]*)</p><a class="zoom"`).FindAllStringSubmatch(string(b), -1)
	if len(caps) != 5 {
		t.Fatalf("found %d menu captions, want 5", len(caps))
	}
	for _, c := range caps {
		if c[1] != "" {
			t.Errorf("a menu caption lists tabs: %q", c[1])
		}
	}
}
