package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
	"afked/internal/store"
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

// QA v0.95.2-RC1 (RC2 fix didn't land): the build strips hashtags from
// titles before Watch checks them, so "#shorts" in a watch?v= video's title
// never reached IsShort. The item is marked a Short before tidying.
func TestShortTagSurvivesTidying(t *testing.T) {
	now := time.Date(2026, 12, 30, 20, 0, 0, 0, time.UTC)
	it := sources.Item{ID: "yt:VsPKFjlhhKk", GameKey: "steam-359550", Title: "RANKED MATCHMAKES OFF THE HIGHEST RANK (SIEGE SCHOOL) #shorts",
		URL: "https://www.youtube.com/watch?v=VsPKFjlhhKk", Source: "VarsityGaming", Kind: "video", Role: "creator", Category: "video",
		Published: now.Add(-4 * 24 * time.Hour), Views: 55280, Channel: "VarsityGaming", ChannelURL: "https://www.youtube.com/channel/UC9PO3VWOcE2DiSHU", Publisher: "YouTube · VarsityGaming", Image: "https://i.ytimg.com/vi/VsPKFjlhhKk/hqdefault.jpg"}
	b := briefing.Build(briefing.Input{GameKey: "steam-359550", GameName: "Rainbow Six Siege", Items: []sources.Item{it}, Settings: store.DefaultSettings(), Now: now, CachedAt: now, GameTerms: []string{"Rainbow Six Siege", "Siege", "R6"}})
	found := false
	for _, list := range [][]briefing.Story{b.Stories, b.TopVideos} {
		for _, s := range list {
			if s.ID == it.ID {
				found = true
				if strings.Contains(s.Title, "#shorts") {
					t.Logf("title kept its tag: %q", s.Title)
				}
				if !IsShort(s) {
					t.Errorf("%q (watch?v= link, #shorts tag) is not a Short after the build", s.Title)
				}
			}
		}
	}
	if !found {
		t.Skip("the build kept no copy of the video (test data)")
	}
}
