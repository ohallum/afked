package overlay

import (
	"os"
	"strings"
	"testing"
)

// QA v0.95.2-RC6: after a normal refresh the briefing faded in under the
// loading screen's logo, "Update Complete." and 100% bar (Call of Duty,
// Counter-Strike 2, Apex Legends). When loading completes, the fade must
// start from an empty panel (layout.EmptyPanel), never the loading frame.
func TestLoadingCompletionFadesFromAnEmptyPanel(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(src), "\r\n", "\n") // Windows checkouts use CRLF
	i := strings.Index(s, "if o.st.Ready && layout.LoadingDone(o.st) {")
	if i < 0 {
		t.Fatal("loading completion branch not found")
	}
	branch := s[i : i+600]
	if strings.Contains(branch, "o.fadeFrom = o.L\n") || !strings.Contains(branch, "o.fadeFrom = layout.EmptyPanel(o.L)") {
		t.Fatal("loading completion must fade from layout.EmptyPanel(o.L), not the loading frame")
	}
}

// Founder, 2027-01-01: does the seasonal theme switch (Christmas → New
// Year's Fireworks, Fireworks → Frostbite) re-show the loading screen or
// cancel or restart its fade? The two places a theme is applied
// (logoSync, fireFrame) must never touch the loading or fade state, or
// show anything. The self-test proves it on real Windows ("loading fade").
func TestThemeSwitchLeavesLoadingAndFadeAlone(t *testing.T) {
	src, err := os.ReadFile("overlay_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(src), "\r\n", "\n") // Windows checkouts use CRLF
	for _, fn := range []string{"func (o *Overlay) logoSync()", "func (o *Overlay) fireFrame() bool", "func (o *Overlay) relayout()"} {
		i := strings.Index(s, fn)
		if i < 0 {
			t.Fatalf("%s not found", fn)
		}
		j := strings.Index(s[i:], "\n}\n")
		if j < 0 {
			t.Fatalf("end of %s not found", fn)
		}
		body := s[i : i+j]
		for _, bad := range []string{"o.loading =", "o.loading,", "o.fading =", "o.fading,", "o.fadeStart =", "o.fadeStart,", "o.readyPending", "o.readyAt", "o.fadeFrom =", "o.show(", "o.quickFade(", "LoadingFor("} {
			if strings.Contains(body, bad) {
				t.Errorf("%s touches %q: a theme change must not restart or hold the loading screen", fn, bad)
			}
		}
	}
}
