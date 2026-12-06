package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		title string
		tags  []string
		want  Category
	}{
		{"Release Notes for 12/4/2026", nil, CatPatch},
		{"Hotfix 1.4.2", nil, CatPatch},
		{"Anything at all", []string{"patchnotes"}, CatPatch},
		{"Scheduled Server Maintenance – Dec 8", nil, CatMaintenance},
		{"Servers are down: known issues", nil, CatMaintenance},
		{"Winter Festival begins now!", nil, CatEvent},
		{"Season 12: Frostbite Battle Pass", nil, CatEvent},
		{"Autumn Sale: 50% off", nil, CatSale},
		{"The Frozen Depths expansion is out now", nil, CatUpdate},
		{"2027 Roadmap", nil, CatUpdate},
		{"A message from the team", nil, CatNews},
	}
	for _, c := range cases {
		if got := Classify(c.title, "", c.tags); got != c.want {
			t.Errorf("Classify(%q) = %s, want %s", c.title, got, c.want)
		}
	}
	if got := Classify("Heads up", "Servers will be offline for maintenance tonight", nil); got != CatMaintenance {
		t.Errorf("body maintenance = %s", got)
	}
}

func TestCleanAndTruncate(t *testing.T) {
	in := `[h1]Gameplay[/h1][list][*]Fixed a bug &amp; a crash[/list] {STEAM_CLAN_IMAGE}/123/abc.png [img]http://x/y.png[/img] <b>Bold</b> see https://example.com/x [url=https://a.b]link[/url]`
	got := CleanText(in)
	want := "Gameplay Fixed a bug & a crash Bold see link"
	if got != want {
		t.Fatalf("CleanText = %q\nwant      %q", got, want)
	}
	long := strings.Repeat("word ", 100)
	tr := Truncate(long, 50)
	if len([]rune(tr)) > 50 || !strings.HasSuffix(tr, "…") {
		t.Fatalf("Truncate = %q", tr)
	}
	if Truncate("short", 50) != "short" {
		t.Fatal("short strings unchanged")
	}
}

func TestSteamNewsFetch(t *testing.T) {
	fixture, err := os.ReadFile("../../testdata/steam_news_730.json")
	if err != nil {
		t.Fatal(err)
	}
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		if r.URL.Path != "/ISteamNews/GetNewsForApp/v2/" {
			http.NotFound(w, r)
			return
		}
		w.Write(fixture)
	}))
	defer srv.Close()

	s := NewSteamNews()
	s.BaseURL = srv.URL
	items, err := s.Fetch(context.Background(), "steam-730", 730)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotQuery, "appid=730") || !strings.Contains(gotQuery, "feeds=steam_community_announcements") {
		t.Fatalf("query = %s", gotQuery)
	}
	if len(items) != 4 {
		t.Fatalf("items = %d, want 4 (external press item dropped)", len(items))
	}
	if items[0].Category != CatPatch || items[0].GameKey != "steam-730" || items[0].ID == "" {
		t.Fatalf("first item = %+v", items[0])
	}
	for _, it := range items {
		if strings.ContainsAny(it.Summary, "[]{}") {
			t.Errorf("summary not cleaned: %q", it.Summary)
		}
	}

	if items, err := s.Fetch(context.Background(), "x", 0); err != nil || items != nil {
		t.Fatal("appID 0 should be a no-op")
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer bad.Close()
	s.BaseURL = bad.URL
	if _, err := s.Fetch(context.Background(), "steam-730", 730); err == nil {
		t.Fatal("HTTP error should surface")
	}
}
