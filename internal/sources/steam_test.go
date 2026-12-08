package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSteamNewsAppMapping(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query().Get("appid")
		w.Write([]byte(`{"appnews":{"newsitems":[]}}`))
	}))
	defer srv.Close()
	s := NewSteamNews()
	s.BaseURL = srv.URL
	s.NewsApp = func(id int) int {
		if id == 3606480 {
			return 1938090
		}
		return 0
	}
	s.Fetch(context.Background(), "steam-3606480", 3606480)
	if got != "1938090" {
		t.Fatalf("Black Ops 7 news comes from Call of Duty HQ, asked for %s", got)
	}
	s.Fetch(context.Background(), "steam-730", 730)
	if got != "730" {
		t.Fatalf("others unchanged, asked for %s", got)
	}
}
