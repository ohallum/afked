package main

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

// TestEdgePublishingRules (v0.71 PR-6c): the edge publishes only what the
// app may show and may redistribute: official items only (press sites
// stay direct-from-PC until the founder confirms their terms), no Reddit,
// Blizzard items at most 30 days, the text rule, no discussion lines.
func TestEdgePublishingRules(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	long := strings.Repeat("A sentence that goes on. ", 20)
	in := []sources.Item{
		{Title: "r/wow post", URL: "https://www.reddit.com/r/wow/x", Published: now, Kind: "official"},
		{Title: "Old hotfix", URL: "https://news.blizzard.com/en-us/x", Published: now.Add(-40 * 24 * time.Hour), Kind: "official"},
		{Title: "New hotfix", URL: "https://news.blizzard.com/en-us/y", Published: now.Add(-time.Hour), Summary: long, TLDR: []string{"a comment"}, Kind: "official"},
		{Title: "New hotfix", URL: "https://news.blizzard.com/en-us/y", Published: now.Add(-time.Hour), Kind: "official"},
		{Title: "Press take", URL: "https://www.pcgamer.com/x", Published: now, Kind: "press", Role: "press"},
	}
	out := Clean(in, now)
	if len(out) != 1 || out[0].Title != "New hotfix" || len(out[0].TLDR) != 0 {
		t.Fatalf("%+v", out)
	}
	if strings.Count(out[0].Summary, ".") > sources.ExcerptSentences {
		t.Errorf("summary over the text rule: %q", out[0].Summary)
	}
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	ks := Keys(cat)
	has := map[string]bool{}
	for _, k := range ks {
		has[k] = true
	}
	if !has["bnet-wow@forever"] || !has["steam-1938090@bo7"] || has["steam-3606480"] || len(ks) < 100 {
		t.Errorf("keys: %d, forever %v bo7 %v", len(ks), has["bnet-wow@forever"], has["steam-1938090@bo7"])
	}
}
