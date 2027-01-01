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
	s := string(src)
	i := strings.Index(s, "if o.st.Ready && layout.LoadingDone(o.st) {")
	if i < 0 {
		t.Fatal("loading completion branch not found")
	}
	branch := s[i : i+600]
	if strings.Contains(branch, "o.fadeFrom = o.L\n") || !strings.Contains(branch, "o.fadeFrom = layout.EmptyPanel(o.L)") {
		t.Fatal("loading completion must fade from layout.EmptyPanel(o.L), not the loading frame")
	}
}
