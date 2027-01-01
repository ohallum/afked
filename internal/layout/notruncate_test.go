package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// QA v0.95.2-RC3 and RC4: Diablo IV's balance lines were cut ("…+7-10%
// Vulnerable…", "…Skirmishers you can Summon is reduced…") in the TL;DR,
// the patch card and Discover. A change line never ends in "…": it wraps
// as far as it needs, on every patch view, for any game.
func TestBalanceLinesNeverCut(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	long := []string{ // Diablo IV's own lines, as cached on Dec 31
		"Horadric Items, Horadric Affixes: Before: +7-10% Damage when swapping weapons",
		"Horadric Items, Horadric Affixes: Now: +7-10% Vulnerable Damage",
		"Horadric Items, Horadric Affixes: Before: +7-10% Damage while Call of the Ancients is active",
		"Horadric Items, Horadric Affixes: Now: +7-10% Direct Damage",
		"Necromancer: Now: You gain 20% Damage Reduction, but the amount of Cold Mages you can Summon is reduced by 50%",
		"Warlock, Unique Items: Ring of Starless Skies cost reduction increased from 10% to 20%",
	}
	it := sources.Item{ID: "pn", GameKey: "bnet-diablo4", Title: "Diablo IV Patch Notes", Source: "Blizzard (Diablo IV)", Official: true, Kind: "official",
		Category: sources.CatPatch, URL: "https://news.blizzard.com/x", Published: now.Add(-48 * time.Hour), Highlights: long}
	b := briefing.Build(briefing.Input{GameKey: "bnet-diablo4", GameName: "Diablo IV", Items: []sources.Item{it}, Now: now, CachedAt: now})
	p := b.TopPatch()
	if p == nil {
		t.Fatal("no patch")
	}
	// The TL;DR's own lines, drawn by both patch cards (latestPatchCard,
	// patchSummaryCard): every one must show to its end.
	tl := briefing.PatchTLDR(p)
	for _, w := range []float64{300, 360, 440} {
		for _, card := range []func(Measurer, briefing.Briefing, UIState, float64, time.Time) ([]Op, float64, []Hit){latestPatchCard, patchSummaryCard} {
			ops, _, _ := card(ApproxMeasurer{}, b, UIState{}, w, now)
			var parts []string
			for _, o := range ops {
				if o.Kind == OpText {
					parts = append(parts, o.Text)
					if strings.HasSuffix(o.Text, "…") && (strings.Contains(o.Text, "→") || strings.Contains(o.Text, "%")) {
						t.Errorf("width %v: cut change line %q", w, o.Text)
					}
				}
			}
			flat := strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
			for _, l := range tl {
				if !strings.Contains(flat, strings.Join(strings.Fields(l), " ")) {
					t.Errorf("width %v: TL;DR line %q not shown whole", w, l)
				}
			}
		}
	}
}
