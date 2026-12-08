package validate

import (
	"strings"
	"testing"
	"time"
)

func TestHealthStatusAndReport(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	hs := []SourceHealth{
		{Name: "A", Where: "https://a", Items: 5, Newest: now.Add(-24 * time.Hour)},
		{Name: "B", Where: "https://b", Items: 5, Newest: now.Add(-90 * 24 * time.Hour)},
		{Name: "C", Where: "https://c", Err: "HTTP 404"},
		{Name: "D", Where: "https://d"},
		{Name: "E", Where: "https://e", Err: "source cooling down (Retry-After)"},
	}
	want := []string{"ok", "stale", "error", "empty", "skipped"}
	for i, h := range hs {
		if got := h.Status(now); got != want[i] {
			t.Fatalf("%s: %s, want %s", h.Name, got, want[i])
		}
	}
	if b := Broken(hs, now); b != 0.4 {
		t.Fatalf("broken share %v", b)
	}
	md := HealthMarkdown(hs, now)
	if !strings.Contains(md, "5 sources: **1 ok**, 1 stale") || !strings.Contains(md, "error: HTTP 404") {
		t.Fatalf("report:\n%s", md)
	}
}
