package sitecheck

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Founder (2026-12-29): every FAQ question on afked.ai starts collapsed
// and opens when clicked. Each one is a <details> without "open".
func TestFAQCollapsedByDefault(t *testing.T) {
	b, err := os.ReadFile("../../site/public/index.html")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, `id="faq"`)
	if i < 0 {
		t.Fatal("no FAQ section")
	}
	faq := s[i:]
	if j := strings.Index(faq, "</section>"); j > 0 {
		faq = faq[:j]
	}
	n := strings.Count(faq, `<details class="qa">`)
	if n < 5 {
		t.Fatalf("%d collapsible FAQ questions, want every question as one", n)
	}
	if regexp.MustCompile(`<details[^>]*\bopen\b`).MatchString(faq) {
		t.Error("an FAQ question starts open")
	}
	if strings.Count(faq, "<h3") != n {
		t.Errorf("%d questions, %d of them collapsible", strings.Count(faq, "<h3"), n)
	}
}
