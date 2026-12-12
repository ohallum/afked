package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestPooledSamplesPublishMoreSpecs: founder 2026-12-09 "I am not seeing the
// other class builds on WoW Forever in Meta". One week gave 3 specs with 8+
// players. Players are pooled over 28 days (newest sample per player, no
// names stored), and specs still under 8 players are listed as thin, not
// published and not silently dropped.
func TestPooledSamplesPublishMoreSpecs(t *testing.T) {
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	mk := func(i int, class, spec, seen string, talent int) Sample {
		return Sample{Key: playerKey(fmt.Sprint("p", i), "srv", class), Class: class, Spec: spec, Role: "dps", Seen: seen,
			Talents: []talentPick{{ID: talent, Rank: 1}}, Log: fmt.Sprintf("https://x/%d", i),
			Gear: []SampleItem{{Slot: 0, Name: "Helm", ID: 1}}}
	}
	var lastWeek, thisWeek []Sample
	for i := 0; i < 5; i++ {
		lastWeek = append(lastWeek, mk(i, "Mage", "Frost", "2026-12-01", 10))
		thisWeek = append(thisWeek, mk(100+i, "Mage", "Frost", "2026-12-08", 11))
	}
	thisWeek = append(thisWeek, mk(0, "Mage", "Frost", "2026-12-08", 11)) // same player again: counted once, newest build
	lastWeek = append(lastWeek, mk(200, "Rogue", "Combat", "2026-12-01", 5))
	lastWeek = append(lastWeek, mk(300, "Druid", "Feral", "2026-10-01", 7)) // outside 28 days: dropped

	pooled := mergeSamples(lastWeek, thisWeek, now, SampleWindowDays)
	if len(pooled) != 11 {
		t.Fatalf("pooled players = %d, want 11 (5 old + 5 new Mages, 1 Rogue; repeat and stale dropped)", len(pooled))
	}
	eo := aggregate(Edition{Name: "WoW Forever"}, pooled, "test", 3)
	if len(eo.Specs) != 1 || eo.Specs[0].Spec != "Frost" || eo.Specs[0].Sample != 10 {
		t.Fatalf("Frost Mage published from 10 pooled players: %+v", eo.Specs)
	}
	if eo.Specs[0].Talents[0].ID != 11 {
		t.Fatal("most common build wins (the repeat player's newest build counts)")
	}
	if len(eo.Thin) != 1 || eo.Thin[0].Class != "Rogue" || eo.Thin[0].Sample != 1 {
		t.Fatalf("specs under %d players are listed as thin: %+v", MinSample, eo.Thin)
	}
	if eo.Players != 11 {
		t.Fatalf("players = %d", eo.Players)
	}
}

// Every samples file name is valid on Windows (2026-12-12: the raid
// edition's ":" broke the Windows checkout in CI).
func TestSamplesPathsWindowsSafe(t *testing.T) {
	for _, ed := range editions {
		p := samplesPath(ed)
		if strings.ContainsAny(filepath.Base(p), `<>:"/\|?*`) {
			t.Fatalf("%s: %s", ed.Key, p)
		}
	}
}
