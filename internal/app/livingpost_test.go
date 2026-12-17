package app

import (
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.5: WoW Forever led with the December 15 hotfixes when the
// December 16 ones were cached. Blizzard rewrites one hotfix post at the
// same address each day; an older copy fetched later never replaces it.
func TestStaleCopyOfALivingPostNeverReturns(t *testing.T) {
	d15 := time.Date(2026, 12, 15, 20, 0, 0, 0, time.UTC)
	url := "https://worldofwarcraft.blizzard.com/en-us/news/24315281"
	cached := &store.CachedNews{Items: []sources.Item{
		{ID: "b16", URL: url, Title: "WoW: Forever Hotfixes - December 16, 2026", Published: d15.Add(24 * time.Hour)},
	}}
	fresh := []sources.Item{
		{ID: "b15", URL: url, Title: "WoW: Forever Hotfixes - December 15, 2026", Published: d15},
		{ID: "other", URL: "https://worldofwarcraft.blizzard.com/en-us/news/1", Title: "Winter Veil", Published: d15},
	}
	got := map[string]bool{}
	for _, it := range mergeItems(fresh, cached) {
		got[it.ID] = true
	}
	if got["b15"] || !got["b16"] || !got["other"] {
		t.Errorf("merged: %v", got)
	}
}
