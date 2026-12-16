package sources

import (
	"strings"
	"testing"
)

func TestExtractDated(t *testing.T) {
	body := `<p>Get ready for the most wonderful time of the year.</p><p>December 3–9: FIB Files are awarding 2X GTA$ and RP.</p><p>December 17–January 6: Snow returns to Southern San Andreas with festive modes.</p><p>The Winter Express Event embarks on December 8.</p>`
	got := strings.Join(ExtractDated(body), "\n")
	for _, want := range []string{"December 17–January 6: Snow returns", "embarks on December 8"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "most wonderful") {
		t.Errorf("an undated line kept:\n%s", got)
	}
}
