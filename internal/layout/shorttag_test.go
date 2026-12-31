package layout

import (
	"testing"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// QA RC3: Rainbow Six Siege videos tagged #shorts but linked as watch?v=
// were listed as regular videos. Generalized: any title tag counts.
func TestShortByTitleTag(t *testing.T) {
	for _, c := range []struct {
		title, url string
		want       bool
	}{
		{"Insane ACE clutch #shorts", "https://www.youtube.com/watch?v=a", true},
		{"New operator #Short #r6s", "https://www.youtube.com/watch?v=b", true},
		{"Shorts are fun: a guide", "https://www.youtube.com/watch?v=c", false},
		{"Rank reset explained", "https://www.youtube.com/shorts/d", true},
		{"#shortstop tactics", "https://www.youtube.com/watch?v=e", false},
	} {
		if got := IsShort(briefing.Story{Item: sources.Item{Title: c.title, URL: c.url}}); got != c.want {
			t.Errorf("%q: IsShort=%v, want %v", c.title, got, c.want)
		}
	}
}
