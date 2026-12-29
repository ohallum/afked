package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/intel"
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
	if strings.Contains(tx, "No patch feed") || strings.Contains(tx, "patch notes in AFKed's sources yet") {
		t.Error("says no patch feed over a dated patch post")
	}
}

// RC2 check on the founder's catalog: ten latest-patch cards dated a past
// year without it ("Latest patch · Tue Nov 4" was Nov 4, 2025).
func TestOldLatestPatchSaysItsYear(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	items := []sources.Item{{ID: "p", Title: "Patch 3.1 notes", Summary: "Fixed a crash when loading saves.", Category: sources.CatPatch, Official: true, Source: "Steam News", Published: time.Date(2025, 11, 4, 18, 0, 0, 0, time.UTC), URL: "https://x/p"}}
	b := briefing.Build(briefing.Input{GameKey: "steam-1", GameName: "Test Game", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 701, 3000, now))
	if b.TopPatch() == nil {
		t.Skip("no latest-patch card for a 13-month-old patch")
	}
	if !strings.Contains(tx, "Latest patch · Nov 4, 2025") {
		t.Errorf("want the year on an old patch's card:\n%s", tx)
	}
	items[0].Published = now.AddDate(0, 0, -10)
	b = briefing.Build(briefing.Input{GameKey: "steam-1", GameName: "Test Game", Items: items, Now: now, CachedAt: now, Settings: store.DefaultSettings()})
	if tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 701, 3000, now)); !strings.Contains(tx, "Latest patch · Tue Dec 8") {
		t.Errorf("a recent patch keeps its weekday date:\n%s", tx)
	}
}

// QA v0.94.7-RC2: Roblox said "1 event running" over no Coming up row, and
// Tarkov counted a Steam sale as an event. The header's count is Coming
// up's live rows.
func TestEventCountMatchesComingUp(t *testing.T) {
	now := time.Date(2026, 12, 18, 3, 52, 0, 0, time.FixedZone("CST", -6*3600))
	sale := briefing.Story{Item: sources.Item{Title: "Christmas discounts!", Source: "Battlestate Games on Steam", Official: true, Published: now.Add(-12 * time.Hour), URL: "https://x/s"}, Ends: now.AddDate(0, 0, 24)}
	sale.Section = intel.Events
	b := briefing.Briefing{GameKey: "steam-3932890", GameName: "Escape from Tarkov", State: briefing.StateFresh, Stories: []briefing.Story{sale}}
	if tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 701, 3000, now)); strings.Contains(tx, "event running") {
		t.Errorf("a sale counted as a running event:\n%s", tx)
	}
	gift := briefing.Story{Item: sources.Item{Title: "bring an umbrella. or don't. Giftsplosion starts Dec 17.", Source: "Roblox", Official: true, Published: time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC), URL: "https://x/g"}}
	ign := briefing.Story{Item: sources.Item{Title: "Roblox Giftsplosion Returns With Free Avatar Items Until the End of December", Source: "IGN", Published: time.Date(2026, 12, 17, 22, 16, 0, 0, time.UTC), URL: "https://x/i"}, Ends: time.Date(2026, 12, 31, 23, 59, 0, 0, now.Location())}
	b = briefing.Briefing{GameKey: "roblox", GameName: "Roblox", State: briefing.StateFresh, Stories: []briefing.Story{gift, ign}}
	tx := allText(Build(b, UIState{}, ApproxMeasurer{}, 701, 3000, now))
	if !strings.Contains(tx, "1 event running") || !strings.Contains(tx, "Giftsplosion · Live · ends in 13 days, per IGN") {
		t.Errorf("Roblox: want the count and the Coming up row together:\n%s", tx)
	}
}
