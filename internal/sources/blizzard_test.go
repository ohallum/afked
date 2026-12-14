package sources

import (
	"testing"
	"time"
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
