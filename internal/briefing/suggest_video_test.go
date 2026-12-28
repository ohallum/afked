package briefing

import (
	"testing"

	"afked/internal/sources"
)

// QA v0.94.9-RC1: GTA V's search chips were "sheru bhai", "bangla gameplay",
// "chop", "franklin shinchan", all words from creator video titles. Chips
// come from articles only, on every game (founder: never from unverified
// YouTube titles). Checked on four games, GTA V and three others.
func TestSuggestionsNeverComeFromVideoTitles(t *testing.T) {
	vid := func(title string) Story {
		return Story{Item: sources.Item{Title: title, Category: sources.CatVideo, URL: "https://www.youtube.com/watch?v=x"}}
	}
	art := func(title string) Story {
		return Story{Item: sources.Item{Title: title, Category: sources.CatNews, URL: "https://example.com/a"}}
	}
	cases := []struct {
		game        string
		videos      []string
		articles    []string
		want, never string
	}{
		{"Grand Theft Auto V", []string{"SHERU BHAI Bought A New Mansion", "Sheru Bhai Franklin Shinchan Prank", "Bangla Gameplay Franklin Shinchan"},
			[]string{"Cayo Perico Heist Payouts Doubled", "Cayo Perico Heist Returns This Week"}, "cayo perico", "sheru bhai"},
		{"Fortnite", []string{"Peter Griffin Mansion Challenge", "Peter Griffin Mansion Hide And Seek"},
			[]string{"Winterfest Presents Are Live", "All Winterfest Presents Listed"}, "winterfest presents", "peter griffin"},
		{"Minecraft", []string{"Hardcore Herobrine Seed Survival", "Hardcore Herobrine Seed Again"},
			[]string{"Copper Golem Arrives In Snapshot", "Copper Golem Behaviour Explained"}, "copper golem", "herobrine seed"},
		{"Rust", []string{"Zerg Raid Vlog Insane", "Zerg Raid Vlog Again"},
			[]string{"Monument Rework Patch Notes", "Monument Rework Brings New Loot"}, "monument rework", "zerg raid"},
	}
	for _, c := range cases {
		b := Briefing{GameName: c.game}
		for _, v := range c.videos {
			b.Stories = append(b.Stories, vid(v))
			b.TopVideos = append(b.TopVideos, vid(v))
		}
		for _, a := range c.articles {
			b.Stories = append(b.Stories, art(a))
		}
		got := SuggestionsFor(b)
		has := map[string]bool{}
		for _, s := range got {
			has[s] = true
		}
		if !has[c.want] || has[c.never] {
			t.Errorf("%s: chips %q; want %q, never %q", c.game, got, c.want, c.never)
		}
		for _, s := range got {
			for _, bad := range []string{"bhai", "bangla", "shinchan", "griffin", "herobrine", "zerg"} {
				if containsWord(s, bad) {
					t.Errorf("%s: chip %q comes from a video title", c.game, s)
				}
			}
		}
	}
}

func containsWord(s, w string) bool {
	for i := 0; i+len(w) <= len(s); i++ {
		if s[i:i+len(w)] == w {
			return true
		}
	}
	return false
}
