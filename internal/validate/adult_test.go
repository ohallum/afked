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

// R30 (QA v0.95.1-RC2, founder 2026-12-30): no game ever shows an adult,
// sexual or fetish video or story: the Minecraft vore mod, the Skyrim NSFW
// modlist, and two more games. Harmless titles that share a word stay
// (Hunger Games, Garuda armor, a naked no-armor run). Also checks that the
// kept titles still show, so the filter can't pass by blocking everything.
func TestNoAdultContentOnAnyTab(t *testing.T) {
	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		key        string
		bad, keeps []string
	}{
		{"mojang-minecraft", []string{"HungerCraft Update 3.7, Minecraft Vore Digestion Mod for 1.20.1"}, []string{"Minecraft Hunger Games but every chest is OP", "I Cheated With SANTA CLAUS in Minecraft Build Battle"}},
		{"steam-489830", []string{"SKYRIM GARUDA NSFW MODLISTS GAMEPLAY CINEMATIC COMBAT | BOTTLED SHADERS | DLSS 5", "Skyrim Garuda NSFW modlist gameplay, cinematic combat"}, []string{"Skyrim Garuda armor and cinematic combat mod showcase"}},
		{"steam-252490", []string{"Rust nude skins mod (server plugin)"}, []string{"Rust naked fresh spawn to full kit in one wipe"}},
		{"steam-252490", []string{"Rust but it's 18+ (lewd skins)"}, []string{"Rust Hard Mode duo vs cheaters (full wipe)"}},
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
		for _, title := range c.bad {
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
				for _, ch := range c.bad {
					if s.Title == ch {
						t.Errorf("%s: briefing keeps the adult item %q", name, ch)
					}
				}
			}
		}
		for _, ch := range c.bad {
			if strings.Contains(all.String(), ch[:24]) {
				t.Errorf("%s: a tab shows %q", name, ch)
			}
		}
		if c.key == "mojang-minecraft" {
			if b.Dropped["adult content"] != 2*len(c.bad) {
				t.Errorf("%s: dropped %d adult items, want %d", name, b.Dropped["adult content"], 2*len(c.bad))
			}
		}
		for _, keep := range c.keeps {
			for _, ex := range b.Examples["adult content"] {
				if ex == keep {
					t.Errorf("%s: the harmless %q was dropped as adult content", name, keep)
				}
			}
		}
	}
}

// The same on the exact data QA saw it in (RC2's video file): Minecraft's
// Mods tab and Watch, Skyrim's Watch. Harmless neighbours stay listed.
func TestNoAdultVideoInRC2Data(t *testing.T) {
	for _, c := range []struct{ key, bad, keep string }{
		{"mojang-minecraft", "Vore Digestion", "Build Battle"},
		{"steam-489830", "NSFW", "Modlist Just Got a Huge Update"},
	} {
		_, urls, text := rc2Watch(t, c.key)
		if strings.Contains(strings.ToLower(text), strings.ToLower(c.bad)) {
			t.Errorf("%s: a tab shows the %q video", c.key, c.bad)
		}
		if !strings.Contains(text, c.keep) {
			t.Errorf("%s: the harmless %q video is gone", c.key, c.keep)
		}
		if len(urls) == 0 {
			t.Errorf("%s: Watch is empty", c.key)
		}
	}
}
