package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.7-RC1: Dark Souls Remastered's page was a bare "All caught up."
// Its last patch post is from 2022: the page shows it, dated, and the
// latest-update card says when it was, not "No patch feed".
func TestDormantGamePageSaysWhenItsLastPatchWas(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	items := []sources.Item{{ID: "a", Title: "Online features for the PC version have been reactivated.", Summary: "Online features for the PC version of Dark Souls: Remastered have been reactivated.", Category: sources.CatPatch, Official: true, Source: "Steam News", Published: time.Date(2022, 11, 9, 13, 0, 0, 0, time.UTC), URL: "https://x/a"}}
	b := briefing.Build(briefing.Input{GameKey: "steam-570940", GameName: "DARK SOULS: REMASTERED", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	tx := strings.Join(strings.Fields(allText(Build(b, UIState{}, ApproxMeasurer{}, 701, 3000, now))), " ")
	for _, want := range []string{"Online features for the PC version have been reactivated.", "Nov 9, 2022", "No DARK SOULS: REMASTERED update in the last year. Its last patch post, from Nov 9, 2022, is below."} {
		if !strings.Contains(tx, want) {
			t.Errorf("missing %q in\n%s", want, tx)
		}
	}
	if strings.Contains(tx, "No patch feed") {
		t.Error("says no patch feed over a dated patch post")
	}
}
