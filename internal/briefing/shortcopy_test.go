package briefing

import (
	"testing"
	"time"

	"afked/internal/sources"
)

// QA v0.95.2-RC8: tarik's "talking to the guy hacking valorant pros" came
// from his channel feed as a Short and from the Watch file as a plain video.
// The plain copy was kept, so VALORANT's Watch hid it as a vague long video.
// A Short stays a Short whichever copy is kept.
func TestAShortStaysAShortAcrossCopies(t *testing.T) {
	now := time.Date(2027, 1, 1, 22, 30, 0, 0, time.UTC)
	file := sources.Item{ID: "yt:L9w7XFXHGQE", Title: "talking to the guy hacking valorant pros", Kind: "video", Role: "creator", Source: "tarik",
		URL: "https://www.youtube.com/watch?v=L9w7XFXHGQE", Views: 90000, Published: now.AddDate(0, 0, -4)}
	feed := file
	feed.ID, feed.URL, feed.Short = "youtube-creator-tarik-L9w7XFXHGQE", "https://www.youtube.com/shorts/L9w7XFXHGQE", true
	for _, items := range [][]sources.Item{{file, feed}, {feed, file}} {
		vs := topVideos(Input{Now: now, Items: items}, nil)
		if len(vs) != 1 {
			t.Fatalf("got %d copies, want 1", len(vs))
		}
		if !vs[0].Short {
			t.Errorf("kept %s as a plain video", vs[0].URL)
		}
	}
	if ytID("https://youtu.be/L9w7XFXHGQE") != "L9w7XFXHGQE" || ytID("https://example.com/x") != "" {
		t.Error("ytID")
	}
}
