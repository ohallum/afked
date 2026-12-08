package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSteamSearchExactMatchOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"total":3,"items":[{"type":"app","name":"STAR WARS™ Battlefront™ II","id":1237950},{"type":"app","name":"STAR WARS™ Battlefront II (Classic, 2005)","id":6060},{"type":"bundle","name":"STAR WARS Battlefront II","id":9}]}`))
	}))
	defer srv.Close()
	s := &SteamSearch{Endpoint: srv.URL}
	a, err := s.Resolve(context.Background(), "STAR WARS Battlefront II")
	if err != nil || a == nil || a.ID != 1237950 {
		t.Fatalf("exact match: %+v %v", a, err)
	}
	if a, _ := s.Resolve(context.Background(), "Battlefront"); a != nil {
		t.Fatalf("a partial name must not match: %+v", a)
	}
	s.Disabled = func(id string) bool { return id == "steamsearch" }
	if _, err := s.Search(context.Background(), "x"); err == nil {
		t.Fatal("kill switch")
	}
}
