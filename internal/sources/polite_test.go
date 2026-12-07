package sources

import (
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
