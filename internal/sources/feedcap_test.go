package sources

import (
	"fmt"
	"strings"
	"testing"
)

// A feed longer than the cap (PC Gamer's full-text RSS, v0.95.0: 109 of 109
// checks failed with "request body too large") keeps every whole item
// before the cap instead of failing.
func TestFeedPastTheCapKeepsWholeItems(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0"?><rss xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel><title>PC Gamer</title>`)
	body := strings.Repeat("Full article text. ", 2000) // ~38 KB each
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&b, `<item><title>Story %d</title><link>https://www.pcgamer.com/s%d/</link><pubDate>Mon, 28 Dec 2026 10:00:00 +0000</pubDate><content:encoded><![CDATA[%s]]></content:encoded></item>`, i, i, body)
	}
	b.WriteString(`</channel></rss>`)
	if b.Len() <= feedCap {
		t.Fatalf("test feed is %d bytes, must pass the %d cap", b.Len(), feedCap)
	}
	doc, err := decodeFeed(strings.NewReader(b.String()), feedCap)
	if err != nil {
		t.Fatalf("a feed past the cap failed: %v", err)
	}
	n := len(doc.Channel.Items)
	if n < 50 || n >= 200 {
		t.Fatalf("kept %d items, want the whole ones before the cap", n)
	}
	for i, it := range doc.Channel.Items {
		if it.Title != fmt.Sprintf("Story %d", i) || !strings.HasSuffix(it.Content, "text. ") {
			t.Fatalf("item %d is cut or out of order: %q (%d bytes)", i, it.Title, len(it.Content))
		}
	}
	// Small feeds, RSS and Atom, read whole as before.
	doc, err = decodeFeed(strings.NewReader(`<rss><channel><item><title>A</title></item><item><title>B</title></item></channel></rss>`), feedCap)
	if err != nil || len(doc.Channel.Items) != 2 {
		t.Fatalf("small RSS: %v %d", err, len(doc.Channel.Items))
	}
	doc, err = decodeFeed(strings.NewReader(`<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>A</title><link href="https://x/a"/></entry></feed>`), feedCap)
	if err != nil || len(doc.Entries) != 1 || doc.Entries[0].Links[0].Href != "https://x/a" {
		t.Fatalf("small Atom: %v %+v", err, doc.Entries)
	}
	// Not a feed at all, or cut before any item: still an error.
	if _, err := decodeFeed(strings.NewReader(`<rss><channel><item><title>A`), feedCap); err == nil {
		t.Fatal("a feed with no whole item should fail")
	}
}
