package siteexport

import (
	"strings"
	"testing"
)

// Build Lab archived (founder, 2026-12-29): /build/ shows a shared build
// read-only, never mentions Build Lab (R3), and links only back to AFKed.
func TestBuildPageReadOnlyNoBuildLabCall(t *testing.T) {
	p := buildPage(chromeFrom(""))
	i, j := strings.Index(p, "<main"), strings.Index(p, "</main>")
	if i < 0 || j < i {
		t.Fatal("no main")
	}
	main := p[i:j]
	for _, bad := range []string{"Build Lab →", "Build Lab › Import", "Import", "Copy link", "/download/", "made in AFKed's Build Lab", "open it in AFKed", "Open it in AFKed"} {
		if strings.Contains(p, bad) {
			t.Errorf("/build/ still says %q", bad)
		}
	}
	// R3 (2026-12-30): no Build Lab mention at all, anywhere on the page.
	if strings.Contains(strings.ToLower(p), "build lab") {
		t.Error("/build/ still mentions Build Lab")
	}
	if n := strings.Count(main, "<a "); n != 1 || !strings.Contains(main, `>Back to AFKed</a>`) {
		t.Errorf("/build/ has %d links, want one back to AFKed", n)
	}
	if !strings.Contains(p, "DecompressionStream") || !strings.Contains(p, `id="bl"`) {
		t.Error("/build/ no longer shows the shared build")
	}
}
