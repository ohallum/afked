package sources

import (
	"testing"
	"time"

	"afked/internal/catalog"
)

// QA v0.94.3 (Rocket League): the patch card credited "Steam News", not
// Psyonix, and its excerpt read "Scheduled Release: . Season Start - …".
func TestSteamPostsCreditTheStudio(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	items := []Item{{ID: "steam:1851729137134359", Title: "Rocket League S25 Patch Notes v2.80", Source: "Steam News", Official: true,
		Summary:   "Version: Rocket League 2.80. Scheduled Release: \u00a0. Season Start - December 14, 2026 @ 9am PT / 5pm UTC.",
		Published: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)}}
	got := Relevant(cat, "steam-252950", "", nil, items)
	if len(got) != 1 || got[0].Source != "Psyonix on Steam" {
		t.Fatalf("credit = %+v, want Psyonix on Steam", got)
	}
	if want := "Version: Rocket League 2.80. Season Start - December 14, 2026 @ 9am PT / 5pm UTC."; got[0].Summary != want {
		t.Errorf("summary = %q, want %q", got[0].Summary, want)
	}
	for _, g := range cat.Games {
		if g.SteamAppID != 0 && g.Developer == "" {
			t.Errorf("%s: Steam game without a developer to credit", g.Name)
		}
	}
}

func TestExcerptDropsEmptyFields(t *testing.T) {
	if got := Excerpt("Version: 2.80. Scheduled Release: . Notes follow."); got != "Version: 2.80. Notes follow." {
		t.Errorf("got %q", got)
	}
	if got := TidyExcerpt("Coming soon: a new map. Stay tuned."); got != "Coming soon: a new map. Stay tuned." {
		t.Errorf("valued field dropped: %q", got)
	}
}
