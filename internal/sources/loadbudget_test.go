package sources

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestLoadBudget (class 7, 2026-12-15): one slow site doesn't hold a
// player's briefing back. What has arrived shows after the budget; the
// slow source lands in the cache and OnLate redraws.
func TestLoadBudget(t *testing.T) {
	rss := func(title string) string {
		return `<?xml version="1.0"?><rss><channel><item><title>` + title + `</title><link>https://example.com/` + strings.ReplaceAll(title, " ", "-") + `</link><pubDate>Mon, 14 Dec 2026 10:00:00 +0000</pubDate></item></channel></rss>`
	}
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, rss("Fast patch notes")) }))
	defer fast.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(600 * time.Millisecond)
		io.WriteString(w, rss("Slow patch notes"))
	}))
	defer slow.Close()
	late := make(chan string, 1)
	f := NewFeedFetcher(func(string) []Feed {
		return []Feed{{ID: "fast", Name: "Fast", URL: fast.URL}, {ID: "slow", Name: "Slow", URL: slow.URL}}
	})
	f.Client = fast.Client()
	f.LoadBudget = 150 * time.Millisecond
	f.OnLate = func(k string) { late <- k }
	t0 := time.Now()
	items, err := f.Fetch(context.Background(), "g", 0)
	if err != nil || len(items) != 1 || items[0].Title != "Fast patch notes" {
		t.Fatalf("items %v err %v", items, err)
	}
	if d := time.Since(t0); d > 500*time.Millisecond {
		t.Errorf("waited %v for the slow source", d)
	}
	select {
	case k := <-late:
		if k != "g" {
			t.Errorf("late for %q", k)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("OnLate never fired")
	}
	items, _ = f.Fetch(context.Background(), "g", 0) // within the dedupe window: both from cache
	if len(items) != 2 {
		t.Errorf("after the late source: %d items", len(items))
	}
	// A background refresh waits for every source.
	f.LoadBudget = 50 * time.Millisecond
	if items, _ := f.Fetch(WithBackground(context.Background()), "g", 0); len(items) != 2 {
		t.Errorf("background refresh: %d items", len(items))
	}
}
