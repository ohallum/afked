package siteexport

import (
	"encoding/json"
	"fmt"
	"os"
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

// whatsNew renders /whats-new/: every release, newest first (SEO: a
// linkable page per update stream; the home page shows only the latest).
func whatsNew(c chrome) (string, bool) {
	log := loadChangelog()
	if len(log) == 0 {
		return "", false
	}
	var m strings.Builder
	fmt.Fprintf(&m, "<main class=\"afk-g\" %s>\n", sMain)
	fmt.Fprintf(&m, "<nav aria-label=\"Breadcrumb\"><p %s><a href=\"/\">AFKed</a> / What's new</p></nav>\n", sCrumb)
	fmt.Fprintf(&m, "<h1 %s>AFKed patch notes</h1>\n", sH1)
	fmt.Fprintf(&m, "<p %s>Every AFKed update, newest first. AFKed gets buffed too.</p>\n", sLead)
	for _, e := range log {
		fmt.Fprintf(&m, "<section id=\"v%s\" style=\"margin-top: 36px; border-top: 1px solid #2E2A44; padding-top: 20px\">\n<h2 style=\"margin: 0; font-family: 'Space Grotesk', Inter, sans-serif; font-size: 24px\">Version %s</h2>\n<p style=\"margin: 4px 0 0; font-family: 'JetBrains Mono', monospace; font-size: 12px; color: #8E8EA3\"><time datetime=\"%s\">%s</time></p>\n<ul style=\"margin: 12px 0 0; padding: 0; list-style: none; font-size: 16px; line-height: 1.7; color: #E4E4EE\">\n",
			strings.ReplaceAll(e.Version, ".", "-"), esc(e.Version), attr(e.Date), esc(e.Date))
		for _, ch := range e.Changes {
			mark := "▲"
			if ch.Kind == "fix" {
				mark = "✓"
			}
			fmt.Fprintf(&m, "<li><b style=\"color: #34D399\">%s</b> %s</li>\n", mark, ch.Text) // Text is the site's own copy (already HTML-safe)
		}
		m.WriteString("</ul>\n</section>\n")
	}
	fmt.Fprintf(&m, "<p %s><br><a href=\"/download/\">Get AFKed free for Windows</a> · <a href=\"/games/\">Games</a></p>\n</main>\n", sP)
	meta := Meta{Route: "/whats-new/", Title: "AFKed patch notes: what's new in every update",
		Desc:   fmt.Sprintf("Every AFKed update, newest first. Latest: version %s.", log[0].Version),
		JSONLD: []any{breadcrumbLD([2]string{"AFKed", "/"}, [2]string{"What's new", "/whats-new/"})}}
	return c.page(meta, m.String()), true
}
