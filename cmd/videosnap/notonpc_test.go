package main

import (
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

// R27 (QA v0.95.0-RC1): GTA VI's old Watch entry stayed in the kit's
// top-videos.json after the job stopped searching it. A game not out on
// PC leaves the published file; every other entry stays.
func TestPublishedFileDropsGamesNotOnPC(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	file := sources.TopVideoFile{
		"rockstar-gta6":    {Updated: now},
		"steam-271590":     {Updated: now},
		"bnet-wow@forever": {Updated: now},
		"epic-fortnite":    {Updated: now},
	}
	dropNotOnPC(cat, file)
	if _, ok := file["rockstar-gta6"]; ok {
		t.Error("GTA VI (not out on PC) is still in the published file")
	}
	for _, k := range []string{"steam-271590", "bnet-wow@forever", "epic-fortnite"} {
		if _, ok := file[k]; !ok {
			t.Errorf("%s left the published file", k)
		}
	}
}
