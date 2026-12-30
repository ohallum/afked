package siteexport

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// changelogFile: site/marketing/changelog.json, the public patch notes per
// version (rebuilt from the site's history 2026-12-08; each release adds an
// entry). Set by Build.
var changelogFile string

type changelogEntry struct {
	Version string `json:"version"`
	Date    string `json:"date"`
	Changes []struct {
		Kind string `json:"kind"` // new | fix
		Text string `json:"text"`
	} `json:"changes"`
}

func loadChangelog() []changelogEntry {
	var out []changelogEntry
	if changelogFile == "" {
		return nil
	}
	if b, err := os.ReadFile(changelogFile); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

// whatsNew renders /whats-new/: the latest release's patch notes only
// (founder, 2026-12-10: "just show the latest patch notes"). changelog.json
// keeps the full history as data; only log[0] is published.
func whatsNew(c chrome) (string, bool) {
	log := loadChangelog()
	if len(log) == 0 {
		return "", false
	}
	log = log[:1]
	var m strings.Builder
	fmt.Fprintf(&m, "<main class=\"afk-g\" %s>\n", sMain)
	fmt.Fprintf(&m, "<nav aria-label=\"Breadcrumb\"><p %s><a href=\"/\">AFKed</a> / What's new</p></nav>\n", sCrumb)
	fmt.Fprintf(&m, "<h1 %s>AFKed patch notes</h1>\n", sH1)
	fmt.Fprintf(&m, "<p %s>What's new in the latest AFKed update.</p>\n", sLead)
	for _, e := range log {
		fmt.Fprintf(&m, "<section id=\"v%s\" style=\"margin-top: 36px; border-top: 1px solid #2E2A44; padding-top: 20px\">\n<h2 style=\"margin: 0; font-family: 'Space Grotesk', Inter, sans-serif; font-size: 24px\">Version %s</h2>\n<p style=\"margin: 4px 0 0; font-family: 'JetBrains Mono', monospace; font-size: 12px; color: #8E8EA3\"><time datetime=\"%s\">%s</time></p>\n<ul style=\"margin: 12px 0 0; padding: 0; list-style: none; font-size: 16px; line-height: 1.7; color: #E4E4EE\">\n",
			strings.ReplaceAll(e.Version, ".", "-"), esc(e.Version), attr(e.Date), esc(e.Date))
		for _, ch := range e.Changes {
			if reRetired.MatchString(ch.Text) {
				continue // R3: a published note never promotes a retired feature
			}
			mark := "▲"
			if ch.Kind == "fix" {
				mark = "✓"
			}
			fmt.Fprintf(&m, "<li><b style=\"color: #34D399\">%s</b> %s</li>\n", mark, ch.Text) // Text is the site's own copy (already HTML-safe)
		}
		m.WriteString("</ul>\n</section>\n")
	}
	fmt.Fprintf(&m, "<p %s><br><a href=\"/download/\">Download AFKed — Free</a> · <a href=\"/games/\">Games</a></p>\n</main>\n", sP)
	meta := Meta{Route: "/whats-new/", Title: "AFKed patch notes: what's new in the latest update",
		Desc:   fmt.Sprintf("AFKed patch notes for version %s, the latest update.", log[0].Version),
		JSONLD: []any{breadcrumbLD([2]string{"AFKed", "/"}, [2]string{"What's new", "/whats-new/"})}}
	return c.page(meta, m.String()), true
}

// reRetired: features retired from the app (v0.95.1). The stored history
// in changelog.json keeps them; the published page never shows them.
var reRetired = regexp.MustCompile(`(?i)build[ _-]?lab|loadout builder|the tavern|side quests`)
