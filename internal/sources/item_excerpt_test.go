package sources

import (
	"strings"
	"testing"
)

// Founder text rule (2026-12-07): at most 3 sentences of ≤200 chars.
func TestExcerptTextRule(t *testing.T) {
	body := "Treasure Hours are back tonight. They run from 6pm to 9pm ET! Epic says rewards are doubled? This fourth sentence is dropped."
	ex := Excerpt(body)
	if strings.Contains(ex, "fourth") || !strings.Contains(ex, "doubled?") {
		t.Fatalf("three sentences kept: %q", ex)
	}
	long := strings.Repeat("word ", 80) + "end."
	if n := len([]rune(Excerpt(long))); n > ExcerptSentenceChars {
		t.Fatalf("long sentence capped at %d, got %d", ExcerptSentenceChars, n)
	}
	if Excerpt("") != "" {
		t.Fatal("empty")
	}
	// Longer than the old 260-char cut when the sentences allow it.
	three := strings.Repeat("Sentence with useful gaming detail here and more. ", 3)
	if len(Excerpt(three)) <= 140 {
		t.Fatal("keeps all three short sentences")
	}
}
