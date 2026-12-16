package sources

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
)

// TestBlizzardArticleListDated: content audit 2026-12-14 P0-1/P0-5.
// Hearthstone's news page has no dates and stopped at an old post; the
// Hearthstone site's own article list has real publish times and the
// full post, so 37.2.2 (Dec 10) is dated and its changes are read.
func TestBlizzardArticleListDated(t *testing.T) {
	b := []byte(`[{"id":24323167,"blogId":24323167,"title":"37.2.2 Patch Notes","slug":"3722-patch-notes",
	 "summary":"Check out the latest round of balance changes.","publish":1796921700000,
	 "content":"<p>Patch 37.2.2, launching today, brings balance changes.</p><h2>Hearthstone Updates</h2><ul><li>Mastermind Yogg-Saron: Cost 8 → 9</li><li>Arena: fixed a draft bug</li></ul>",
	 "thumbnail":{"url":"//bnetcmsus-a.akamaihd.net/x.png"}},
	 {"id":1,"title":"no date"}]`)
	items := ParseBlizzardArticles(b, Feed{ID: "blizzard-hs-news", Name: "Blizzard (Hearthstone)", Kind: "official", Role: "official"})
	if len(items) != 1 {
		t.Fatalf("want 1 dated article, got %d", len(items))
	}
	it := items[0]
	if it.Undated || !it.Published.Equal(time.UnixMilli(1796921700000).UTC()) {
		t.Fatalf("publish time wrong: %v undated=%v", it.Published, it.Undated)
	}
	if it.URL != "https://news.blizzard.com/en-us/article/24323167/3722-patch-notes" || it.Image != "https://bnetcmsus-a.akamaihd.net/x.png" {
		t.Fatalf("link/image: %s %s", it.URL, it.Image)
	}
	if len(it.Highlights) == 0 {
		t.Fatal("the post's changes were not read")
	}
}

// TestSteamPatchTag: source intel B1-02 (2026-12-14). For apps whose
// publisher tags patches, the newest "patchnotes" posts are read too and
// merged by gid, so "latest patch" isn't lost behind 15 event posts.
func TestSteamPatchTag(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("tags") == "patchnotes" {
			fmt.Fprint(w, `{"appnews":{"newsitems":[{"gid":"p1","title":"Counter-Strike 2 Update","contents":"Fixed things","date":1796100000,"feedname":"steam_community_announcements","feed_type":1},{"gid":"e1","title":"Major week","contents":"x","date":1796500000,"feedname":"steam_community_announcements","feed_type":1}]}}`)
			return
		}
		fmt.Fprint(w, `{"appnews":{"newsitems":[{"gid":"e1","title":"Major week","contents":"x","date":1796500000,"feedname":"steam_community_announcements","feed_type":1}]}}`)
	}))
	defer srv.Close()
	s := NewSteamNews()
	s.BaseURL, s.PatchTags = srv.URL, true
	items, err := s.Fetch(context.Background(), "steam-730", 730)
	if err != nil || len(items) != 2 {
		t.Fatalf("items %d err %v", len(items), err)
	}
	for _, it := range items {
		if it.Category != CatPatch {
			t.Errorf("%q not marked as a patch", it.Title)
		}
	}
}

// TestClassicEdition: v0.90 test B54/B32 (2026-12-14). WoW Classic (the
// bnet-wow@classic edition) reads Wowhead Classic in full, and a WoW
// Forever video is never in it.
func TestClassicEdition(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	has := false
	for _, f := range CatalogFeeds(cat)("bnet-wow@classic") {
		if f.URL == "https://www.wowhead.com/news/rss/classic" {
			has = len(f.Keywords) == 0 && len(f.Exclude) == 0
		}
	}
	if !has {
		t.Error("WoW Classic doesn't read Wowhead Classic in full")
	}
	g := cat.LookupKey("bnet-wow@classic")
	terms, other := GameTermsForKey(cat, g, "bnet-wow@classic")
	if !AboutAnotherGame(Item{Title: "I Have a Problem With WoW Forever Raid Loot", Kind: "video", Role: "creator"}, terms, other) {
		t.Error("a WoW Forever video stayed in WoW Classic")
	}
	if AboutAnotherGame(Item{Title: "TBC Anniversary Phase 4 arrives January 14", Kind: "press", Role: "site"}, terms, other) {
		t.Error("a Classic story was dropped")
	}
}

// TestArticleDescriptionReachesSummary (B93, v0.93.4 QA): Blizzard's list
// gave link text as the summary, and the start date in the article's own
// description never reached Coming up. The description wins.
func TestArticleDescriptionReachesSummary(t *testing.T) {
	it := Item{Title: "Season 41: Eternal Conflict", Summary: "Blizzard News Diablo III . Season 41: Eternal Conflict Season 41: Eternal Conflict. Blizzard Entertainment.", Undated: true}
	EnrichFromArticle(&it, `<html><head><meta name="description" content="Season 41: Eternal Conflict begins on December 18 at 5 p.m. PST."><meta property="og:image" content="https://x/y.png"></head><body><article><p>Hello</p></article></body></html>`)
	if !strings.Contains(it.Summary, "begins on December 18") {
		t.Fatalf("summary %q", it.Summary)
	}
}
