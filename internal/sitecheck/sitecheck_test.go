// Package sitecheck enforces the founder rule (2026-12-07): every app
// release updates the marketing site. CI fails when the site's version,
// "What's new" entry or download line falls behind the app's version.
package sitecheck

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"afked/internal/siteexport"
)

const (
	appSrc  = "../../cmd/afked/main_windows.go"
	siteSrc = "../../site/marketing/project/Main.dc.html"
)

func appVersion(t *testing.T) string {
	b, err := os.ReadFile(appSrc)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`version\s*=\s*"(\d+\.\d+\.\d+)`).FindSubmatch(b)
	if m == nil {
		t.Fatal("app version not found in " + appSrc)
	}
	return string(m[1])
}

func TestMarketingSiteMatchesRelease(t *testing.T) {
	v := appVersion(t)
	b, err := os.ReadFile(siteSrc)
	if err != nil {
		t.Fatal(err)
	}
	site := string(b)
	for _, want := range []string{
		`data-site-version="` + v + `"`, // stamp
		"Version " + v + " ·",           // closing download section
	} {
		if !strings.Contains(site, want) {
			t.Errorf("marketing site not updated for app v%s: missing %q.\n"+
				"Rule (CLAUDE.md): every app release updates site/marketing (What's new, version, any changed features), "+
				"republishes the AFKed.ai canvas and the live site. See docs/MARKETING-SITE.md.", v, want)
		}
	}
	// The download page shows the current version too (founder, 2026-12-07).
	dl, err := os.ReadFile("../../site/marketing/project/Download.dc.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`data-site-version="` + v + `"`, "VERSION " + v + " ·"} {
		if !strings.Contains(string(dl), want) {
			t.Errorf("download page not updated for app v%s: missing %q", v, want)
		}
	}
	// R3 (2026-12-30): release notes live on /whats-new/ only (checked
	// below); the home page links to it from the footer.
	if !strings.Contains(site, `id="patch-notes" href="https://afked.ai/whats-new/"`) {
		t.Error("the home page footer has no What's new link (id patch-notes)")
	}
}

// Each release report says what changed on the marketing site.
func TestReleaseReportCoversSite(t *testing.T) {
	v := appVersion(t)
	p := "../../docs/releases/v" + v + "-cost.md"
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("release report %s missing: %v", p, err)
	}
	if !strings.Contains(string(b), "Marketing site:") {
		t.Errorf("%s needs a \"Marketing site:\" line (what changed on AFKed.ai)", p)
	}
}

// The hostable pages (site/public) are generated from the canvas source and
// must be current; every internal link and image must resolve; no
// placeholder or fictional sample content may ship.
func TestPublicSiteCurrent(t *testing.T) {
	out, err := siteexport.Build("../..")
	if err != nil {
		t.Fatal(err)
	}
	norm := func(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") } // Windows checkouts
	reLink := regexp.MustCompile(`(?:href|src)="(/[^"#]*)`)
	for p, want := range out {
		got, _ := os.ReadFile("../../site/public/" + p)
		if norm(got) != norm(want) {
			t.Errorf("site/public/%s is stale: run go run ./cmd/siteexport", p)
		}
		page := string(want)
		for _, m := range reLink.FindAllStringSubmatch(page, -1) {
			target := strings.TrimPrefix(m[1], "/")
			if target == "" || strings.HasSuffix(target, "/") {
				target += "index.html"
			}
			if _, ok := out[target]; ok {
				continue
			}
			if _, err := os.Stat("../../site/public/" + target); err != nil {
				t.Errorf("%s links to missing %s", p, m[1])
			}
		}
		for _, bad := range []string{"[DOWNLOAD LINK]", "afked.ai/sample", "Starfall Arena", "lorem"} {
			if strings.Contains(page, bad) {
				t.Errorf("%s contains %q", p, bad)
			}
		}
	}
}

// TestWhatsNewListsCurrentRelease: /whats-new/ (from changelog.json) leads
// with the app's version, shows only that release, and the home page does
// not link to it.
func TestWhatsNewListsCurrentRelease(t *testing.T) {
	v := appVersion(t)
	b, err := os.ReadFile("../../site/public/whats-new/index.html")
	if err != nil {
		t.Fatal("no /whats-new/ page: ", err)
	}
	page := string(b)
	first := strings.Index(page, "<h2")
	if first < 0 || !strings.Contains(page[first:first+300], "Version "+v) {
		t.Fatalf("/whats-new/ must start with Version %s", v)
	}
	// Founder, 2026-12-10: the site shows only the latest patch notes.
	if n := strings.Count(page, "<section id=\"v"); n != 1 {
		t.Fatalf("/whats-new/ must show only the latest release, has %d", n)
	}
	// Founder, 2026-12-10: no link to the patch notes page from the home
	// card. R3 (2026-12-30) removed that card; the only link is the
	// footer's What's new.
	home, _ := os.ReadFile("../../site/public/index.html")
	if n := strings.Count(string(home), `href="/whats-new/"`); n != 1 || !strings.Contains(string(home), `id="patch-notes" href="/whats-new/">What's new<`) {
		t.Fatalf("home page links to /whats-new/ %d times, want once, from the footer", n)
	}
}

// TestBuildStampsRealVersion: scripts/build.sh had a hard-coded 0.20.4
// default, so every test kit logged and registered itself as 0.20.4 and
// hid which build a tester was really running (founder debug 2026-12-08).
func TestBuildStampsRealVersion(t *testing.T) {
	b, err := os.ReadFile("../../scripts/build.sh")
	if err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`VERSION:-\d`).Match(b) || !strings.Contains(string(b), "cmd/afked/main_windows.go") {
		t.Fatal("build.sh must take its version from cmd/afked/main_windows.go, not a literal")
	}
}
