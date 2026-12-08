package sources

import (
	"testing"

	"afked/internal/catalog"
)

func TestYouTubeHandlesInCatalog(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, fd := range CatalogFeeds(cat)("steam-252950") { // Rocket League
		if fd.ID == "youtube" {
			found = true
			if fd.Handle != "RocketLeague" || fd.URL != "" {
				t.Fatalf("@RocketLeague resolves by handle (legacy user feed is gone): %+v", fd)
			}
		}
	}
	if !found {
		t.Fatal("Rocket League official channel")
	}
}
