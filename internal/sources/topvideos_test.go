package sources

import (
	"testing"
	"time"
)

// TestTopVideosFromDailyFile: Watch's top videos come from AFKed's daily
// file (any creator, ranked by YouTube views), never a key on the PC; an
// edition uses its base game; anything over 30 days old is not shown
// (YouTube's terms); a broken or missing file shows nothing.
func TestTopVideosFromDailyFile(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	b := []byte(`{"poe2":{"updated":"2026-12-14T09:00:00Z","videos":[
	 {"id":"abc","title":"PoE2 best league starter","channel":"Zizaran","views":250000,"published":"2026-12-12T00:00:00Z","thumb":"https://i.ytimg.com/vi/abc/hqdefault.jpg"},
	 {"id":"","title":"no id"}]},
	 "old":{"updated":"2026-10-01T00:00:00Z","videos":[{"id":"x","title":"stale"}]}}`)
	items := TopVideoItems(b, "poe2", now)
	if len(items) != 1 {
		t.Fatalf("want 1 video, got %d", len(items))
	}
	v := items[0]
	if v.Category != CatVideo || v.Views != 250000 || v.Source != "Zizaran" || v.URL != "https://www.youtube.com/watch?v=abc" || v.Image == "" {
		t.Fatalf("video item wrong: %+v", v)
	}
	if got := TopVideoItems(b, "poe2@standard", now); len(got) != 1 {
		t.Fatalf("an edition should use its base game, got %d", len(got))
	}
	if got := TopVideoItems(b, "old", now); got != nil {
		t.Fatalf("videos over 30 days old must not show (YouTube terms), got %d", len(got))
	}
	if TopVideoItems(nil, "poe2", now) != nil || TopVideoItems([]byte("{"), "poe2", now) != nil {
		t.Fatal("no file or a broken file must show nothing")
	}
	if _, ok := Registry["top-videos"]; !ok {
		t.Fatal("top-videos must be a registered source")
	}
}
