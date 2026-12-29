package siteexport

import (
	"strings"
	"testing"
)

// Build Lab archived (founder, 2026-12-29): /build/ shows a shared build
// read-only, says AFKed no longer supports Build Lab, gives no instruction
// to use it, and links only back to afked.ai.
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
	if !strings.Contains(main, "AFKed no longer supports Build Lab.") {
		t.Error("/build/ doesn't say Build Lab is no longer supported")
	}
	if n := strings.Count(main, "<a "); n != 1 || !strings.Contains(main, `<a href="/">Back to afked.ai</a>`) {
		t.Errorf("/build/ has %d links, want one back to afked.ai", n)
	}
	if !strings.Contains(p, "DecompressionStream") || !strings.Contains(p, `id="bl"`) {
		t.Error("/build/ no longer shows the shared build")
	}
}
