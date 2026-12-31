package feedback

import (
	"net/url"
	"strings"
	"testing"
)

// v0.95.2 scope: "Request a game" opens mail with the typed name and the
// version; the feedback email carries the text and the version.
func TestMailto(t *testing.T) {
	u := RequestGame("  Hollow Knight: Silksong ", "0.95.2")
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "mailto" || p.Opaque != Address {
		t.Fatalf("bad link %q: %v", u, err)
	}
	q, _ := url.ParseQuery(p.RawQuery)
	if q.Get("subject") != "Request a game: Hollow Knight: Silksong (AFKed 0.95.2)" || !strings.Contains(q.Get("body"), "Hollow Knight: Silksong") || !strings.HasSuffix(q.Get("body"), "AFKed 0.95.2") {
		t.Errorf("request: %q", q)
	}
	if strings.Contains(u, "+") {
		t.Error("spaces must be %20, not +")
	}
	q2, _ := url.ParseQuery(strings.SplitN(Mailto("AFKed feedback: bug", "The tray menu does nothing", "0.95.2"), "?", 2)[1])
	if q2.Get("body") != "The tray menu does nothing\n\nAFKed 0.95.2" {
		t.Errorf("feedback body: %q", q2.Get("body"))
	}
}
