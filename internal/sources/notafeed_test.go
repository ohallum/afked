package sources

import (
	"errors"
	"strings"
	"testing"
)

// v0.95.2-RC3 CI: Minecraft.net answered CI's Windows runner with a web
// page, reported as "XML syntax error on line 1". A page where a feed
// should be is named as such; a real feed still parses.
func TestWebPageIsNotAFeed(t *testing.T) {
	for _, page := range []string{"<!DOCTYPE html><html><body>Checking your browser</body></html>", "\n  <html lang=\"en\"><head><title>Access Denied</title></head></html>"} {
		if _, err := decodeFeed(strings.NewReader(page), feedCap); !errors.Is(err, ErrNotAFeed) {
			t.Errorf("%q: err = %v, want ErrNotAFeed", page[:20], err)
		}
	}
	doc, err := decodeFeed(strings.NewReader(`<?xml version="1.0"?><rss><channel><item><title>Snapshot 26w01a</title></item></channel></rss>`), feedCap)
	if err != nil || len(doc.Channel.Items) != 1 {
		t.Errorf("a real feed: %v, %d items", err, len(doc.Channel.Items))
	}
}
