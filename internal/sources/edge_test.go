package sources

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestEdgeFetcher (v0.71 PR-6c): a conditional GET of the game's edge file;
// 304 reuses the copy; stale, empty, wrong-game or failing edges are
// refused so the app reads the sources directly.
func TestEdgeFetcher(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	gen := now.Add(-time.Hour)
	key := "bnet-wow@forever"
	hits, notMod := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/v1/games/bnet-wow@forever.json" {
			w.WriteHeader(404)
			return
		}
		if r.Header.Get("If-None-Match") == `"e1"` {
			notMod++
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"e1"`)
		json.NewEncoder(w).Encode(EdgeGame{Key: key, GeneratedAt: gen, Items: []Item{{Title: "Hotfixes", URL: "https://example.com/h"}}})
	}))
	defer srv.Close()
	e := NewEdgeFetcher("AFKed/test")
	e.Base, e.Now = srv.URL+"/v1", func() time.Time { return now }
	for i := 0; i < 2; i++ {
		items, err := e.Fetch(context.Background(), key, 0)
		if err != nil || len(items) != 1 {
			t.Fatalf("read %d: %v %v", i, items, err)
		}
	}
	if notMod != 1 {
		t.Errorf("second read should be a 304, got %d", notMod)
	}
	if _, err := e.Fetch(context.Background(), "steam-730", 0); err == nil {
		t.Error("a missing game falls back")
	}
	e.Now = func() time.Time { return now.Add(EdgeMaxAge + time.Hour) }
	if _, err := e.Fetch(context.Background(), key, 0); err == nil {
		t.Error("a stale edge falls back")
	}
	e.Base = "http://127.0.0.1:1/v1"
	if _, err := e.Fetch(context.Background(), key, 0); err == nil {
		t.Error("an unreachable edge falls back")
	}
}
