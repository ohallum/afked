package catalog

import (
	"strings"
	"testing"
)

func TestCandidatesParse(t *testing.T) {
	cands, err := DiscordCandidates()
	if err != nil {
		t.Fatal(err)
	}
	c, _ := Load()
	for key, list := range cands {
		if c.LookupKey(key) == nil {
			t.Errorf("candidate game %q is not in the catalog", key)
		}
		for _, d := range list {
			if d.Code == "" || strings.ContainsAny(d.Code, "/ ") {
				t.Errorf("%s: bad invite code %q", key, d.Code)
			}
		}
	}
}

func TestTopCommunitiesFile(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for key, list := range c.top {
		if len(list) > 10 {
			t.Errorf("%s: %d servers, max 10", key, len(list))
		}
		for i, m := range list {
			if m.Verified == "" || !strings.HasPrefix(m.URL, "https://discord.gg/") {
				t.Errorf("%s: unverified or non-invite entry %+v", key, m)
			}
			if i > 0 && m.Members > list[i-1].Members {
				t.Errorf("%s: not sorted by members", key)
			}
		}
	}
}

func TestCommunitiesForEditionFallback(t *testing.T) {
	c := &Catalog{top: map[string][]Community{"bnet-wow": {{Name: "WoW", URL: "https://discord.gg/wow", Verified: "2026-12-07", Members: 5}}}}
	if got := c.CommunitiesFor("bnet-wow@forever"); len(got) != 1 {
		t.Fatalf("edition should fall back to base game, got %v", got)
	}
}
