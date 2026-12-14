package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// Founder Cost Mandate §12: Retry-After, Cache-Control and a per-site
// circuit breaker; one failing site never blocks another.
func TestPoliteTransport(t *testing.T) {
	var hits int32
	mode := "429"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		switch mode {
		case "429":
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(429)
		case "500":
			w.WriteHeader(500)
		default:
			w.Header().Set("Cache-Control", "public, max-age=600")
			w.Write([]byte("ok"))
		}
	}))
	defer srv.Close()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	p := &Polite{Now: func() time.Time { return now }}
	c := &http.Client{Transport: p}
	get := func() error {
		resp, err := c.Get(srv.URL + "/feed")
		if err == nil {
			resp.Body.Close()
		}
		return err
	}
	get()
	if err := get(); err == nil || atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("Retry-After honoured: no second request (hits %d, err %v)", hits, err)
	}
	now = now.Add(3 * time.Minute)
	mode = "500"
	for i := 0; i < 3; i++ {
		get()
	}
	h := atomic.LoadInt32(&hits)
	get()
	if atomic.LoadInt32(&hits) != h || !p.Cooling(srv.URL) {
		t.Fatal("circuit breaker opens after repeated failures")
	}
	now = now.Add(7 * time.Hour)
	mode = "ok"
	if err := get(); err != nil || p.Cooling(srv.URL) {
		t.Fatalf("recovers after backoff: %v", err)
	}
	if fu := p.FreshUntil(srv.URL + "/feed"); !fu.Equal(now.Add(10 * time.Minute)) {
		t.Fatalf("Cache-Control max-age recorded: %v", fu)
	}
}

// TestCancelledIsNotAFailure (founder, 2026-12-14: briefing ten games in a
// row): requests AFKed stops itself never put a site on cooldown.
func TestCancelledIsNotAFailure(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	defer close(block)
	p := &Polite{}
	c := &http.Client{Transport: p}
	for i := 0; i < 5; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/feed", nil)
		go func() { time.Sleep(20 * time.Millisecond); cancel() }()
		if resp, err := c.Do(req); err == nil {
			resp.Body.Close()
		}
	}
	req, _ := http.NewRequest("GET", srv.URL+"/feed", nil)
	go func() { time.Sleep(20 * time.Millisecond); block <- struct{}{} }()
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("five stopped requests put the site on cooldown: %v", err)
	}
	resp.Body.Close()
}

// TestFeedErrorsLogged (founder, 2026-12-14: Fortnite's official news
// page gave nothing and the log never said why): one feed failing is
// reported, the others still count.
func TestFeedErrorsLogged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer srv.Close()
	f := NewFeedFetcher(func(string) []Feed {
		return []Feed{{ID: "x", Name: "Official news", URL: srv.URL + "/news", Kind: "official", LinkPattern: "^/news/.+"}}
	})
	f.Client = &http.Client{Transport: &Polite{}}
	var got []string
	f.OnError = func(key string, fd Feed, err error) { got = append(got, key+" "+fd.Name) }
	f.Fetch(context.Background(), "epic-fortnite", 0)
	if len(got) != 1 || got[0] != "epic-fortnite Official news" {
		t.Fatalf("feed failure not reported: %v", got)
	}
}
