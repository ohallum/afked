package sources

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type h2Fail struct{}

func (h2Fail) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New(`Get "https://www.minecraft.net/en-us/feeds/community-content/rss": stream error: stream ID 1; INTERNAL_ERROR; received from peer`)
}

// TestHTTP2RefusalRetriesOverHTTP1 (2026-12-15): Minecraft.net reset every
// HTTP/2 request, so Mojang's own news never arrived. A stream error is
// asked again over HTTP/1.1.
func TestHTTP2RefusalRetriesOverHTTP1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	defer srv.Close()
	p := &Polite{}
	p.Base = h2Fail{}
	req, _ := http.NewRequest("GET", srv.URL, nil)
	resp, err := p.RoundTrip(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("no HTTP/1.1 retry: %v", err)
	}
	resp.Body.Close()
}
