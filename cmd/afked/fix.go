package main

import (
	"context"
	"strconv"
	"strings"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/sources"
)

// fixCandidates answers "Which game is this?": AFKed's own catalog first
// (full sources), then Steam's store search (Steam News and art). Up to 8.
func fixCandidates(ctx context.Context, cat *catalog.Catalog, ss *sources.SteamSearch, q string) ([]briefing.GameRef, error) {
	var out []briefing.GameRef
	seen := map[string]bool{}
	add := func(r briefing.GameRef) {
		if r.Key == "" || seen[r.Key] || len(out) >= 8 {
			return
		}
		seen[r.Key] = true
		out = append(out, r)
	}
	nq := sources.NormTitle(q)
	if nq != "" {
		for i := range cat.Games {
			g := &cat.Games[i]
			hit := strings.Contains(sources.NormTitle(g.Name), nq)
			for _, al := range g.Aliases {
				hit = hit || sources.NormTitle(al) == nq
			}
			if hit {
				add(briefing.GameRef{Key: g.ID, Name: g.Name, SteamAppID: g.SteamAppID, Art: sources.SteamHeader(g.SteamAppID)})
			}
		}
	}
	apps, err := ss.Search(ctx, q)
	for _, ap := range apps {
		key := "steam-" + strconv.Itoa(ap.ID)
		if g := cat.BySteamAppID(ap.ID); g != nil {
			key = g.ID // the catalog's entry carries more sources
		}
		add(briefing.GameRef{Key: key, Name: ap.Name, SteamAppID: ap.ID, Art: sources.SteamHeader(ap.ID)})
	}
	return out, err
}
