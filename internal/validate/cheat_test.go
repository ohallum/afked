package validate

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/catalog"
	"afked/internal/layout"
	"afked/internal/sources"
)

// R29 (QA v0.95.1-RC1, founder 2026-12-29): no game ever shows a video or
// story that promotes cheats, hacks or cheat devices. Run through the same
// build the app uses, on Call of Duty and four other games, and checked on
// every tab, Watch included. Comedy and anti-cheat news stay.
func TestNoCheatPromotionOnAnyTab(t *testing.T) {
	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		key           string
		cheats, keeps []string
	}{
		{"steam-1938090", []string{"[2027] Black Ops 7 Cheats | Black Ops 7 Hack | Call of Duty Cheats | Full Setup Guide"}, []string{"Call of Duty Anti-Cheat Progress Report: December"}},
		{"steam-252490", []string{"I Used THE BEST RUST CHEAT to DOMINATE RUST CLANS.. (Rust Cheats 2026)", "Rust Cheats – I Explained How The BEST RUST CHEATS Work In 2026..."}, []string{"Rust Hard Mode duo vs cheaters (full wipe)"}},
		{"steam-359550", []string{"BEST Rainbow Six Siege Cronus Zen Script Full Setup & Guide (2027)"}, []string{"CHEATERS CAN NOW CANCEL RANKED MATCHES (IF YOU BEAT THEM)"}},
		{"steam-374320", []string{"Dark Souls 3 Updated Cheat Client"}, []string{"Dark Souls 3 best weapons guide 2026"}},
		{"mojang-minecraft", []string{"Minecraft hacked client with killaura (free download)"}, []string{"I Cheated With SANTA CLAUS in Minecraft Build Battle"}},
	}
	for _, c := range cases {
		g := cat.LookupKey(c.key)
		if g == nil {
			t.Fatalf("%s not in the catalog", c.key)
		}
		name := cat.NameFor(c.key)
		var items []sources.Item
		add := func(title string, i int, video bool) {
			it := sources.Item{ID: fmt.Sprintf("%s-%d", c.key, i), GameKey: c.key, Title: title, URL: fmt.Sprintf("https://www.youtube.com/watch?v=%s%d", c.key, i),
				Source: "YouTube", Channel: "Some Channel", Kind: "video", Role: "creator", Category: sources.CatVideo, Published: now.Add(-time.Duration(i+2) * time.Hour)}
			if !video {
				it.URL, it.Kind, it.Role, it.Category, it.Source = fmt.Sprintf("https://www.pcgamer.com/%s-%d", c.key, i), "press", "press", sources.CatNews, "PC Gamer"
			}
			items = append(items, it)
		}
		n := 0
		for _, title := range c.cheats {
			add(title, n, true)
			n++
			add(title, n, false)
			n++
		}
		for _, title := range c.keeps {
			add(title, n, true)
			n++
		}
		b := BuildForState(cat, g, c.key, name, items, now, nil)
		var all strings.Builder
		for _, tb := range append([]layout.TabRef{{ID: layout.TabWatch}}, layout.Tabs(b)...) {
			for _, ops := range [][]layout.Op{layout.Build(b, layout.UIState{Tab: tb.ID}, layout.ApproxMeasurer{}, 627, 4000, now).Content} {
				for _, op := range ops {
					all.WriteString(op.Text + "\n")
				}
			}
		}
		for _, list := range [][]briefing.Story{b.Stories, b.TopVideos, b.StillOpen} {
			for _, s := range list {
				for _, ch := range c.cheats {
					if s.Title == ch {
						t.Errorf("%s: briefing keeps the cheat item %q", name, ch)
					}
				}
			}
		}
		for _, ch := range c.cheats {
			if strings.Contains(all.String(), ch[:24]) {
				t.Errorf("%s: a tab shows %q", name, ch)
			}
		}
		if b.Dropped["promotes cheats"] != 2*len(c.cheats) {
			t.Errorf("%s: dropped %d cheat items, want %d", name, b.Dropped["promotes cheats"], 2*len(c.cheats))
		}
	}
}
