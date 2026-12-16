package layout

import (
	"strings"
	"testing"

	"afked/internal/briefing"
)

// In-App Content Consumption Mandate: stories open in AFKed's reader with
// the intelligence itself; the original is a secondary, labelled link.
func TestReaderShowsDigestInApp(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	for i := range b.Stories {
		L := Build(b, UIState{Reader: i + 1, ReaderSources: true}, m, 760, 1600, now)
		svg := L.SVG(0)
		if !strings.Contains(svg, "MIN READ") || !strings.Contains(svg, "← Back") {
			t.Fatalf("story %d: reader with reading time and Back", i)
		}
		if !strings.Contains(svg, ">Time to Play<") {
			t.Fatalf("story %d: Time to Play stays reachable while reading", i)
		}
		ext := 0
		for _, h := range L.Hits {
			if h.Action == ActOpen && h.URL != "" {
				ext++
				if h.Tip != "Opens in your browser" {
					t.Fatal("external links say so")
				}
			}
		}
		if b.Stories[i].URL != "" && ext == 0 {
			t.Fatalf("story %d: the original is linked (attribution)", i)
		}
	}
	// Patch notes open in the reader too.
	if b.LatestPatch != nil {
		svg := Build(b, UIState{Reader: ReaderPatch}, m, 760, 1600, now).SVG(0)
		if !strings.Contains(svg, "KEY POINTS") {
			t.Fatal("patch reader lists the changes")
		}
	}
}

// Clicking a story card never carries a browser URL: it opens the reader.
func TestStoryCardsOpenReader(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	for _, st := range []UIState{{}, {Tab: 1}, {Tab: 2}} {
		for _, h := range Build(b, st, m, 760, 3000, now).Hits {
			if h.Action == ActOpen && h.Index >= 0 && h.URL != "" {
				t.Fatalf("tab %d: story card %d goes straight to the browser", st.Tab, h.Index)
			}
		}
	}
}

// Founder 2026-12-07: no Community (links) module on the Overview.
func TestOverviewHasNoCommunityLinks(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	svg := Build(b, UIState{}, m, 760, 1200, now).SVG(0)
	if strings.Contains(svg, ">All links →<") {
		t.Fatal("Community links module should not be on the Overview")
	}
	// v0.71 L1: the Community tab shows only when people are talking
	// about something (the demo has no discussions).
	if strings.Contains(svg, ">Community<") {
		t.Fatal("an empty Community tab is shown")
	}
}

// Founder 2026-12-07: Sources is a collapsed, expandable button.
func TestReaderSourcesCollapsed(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	L := Build(b, UIState{Reader: 1}, m, 760, 1600, now)
	toggle := false
	for _, h := range L.Hits {
		if h.Action == ActOpen && h.URL != "" && b.Stories[0].Category != "video" {
			t.Fatal("sources are hidden until expanded")
		}
		toggle = toggle || h.Action == ActSources
	}
	if !toggle || !strings.Contains(L.SVG(0), "Sources (") {
		t.Fatal("an expandable Sources button")
	}
}

// Navigation handoff (2026-12-10): seven tabs in the approved order for
// every kind of game, no More; old tab IDs still open their new home.
func TestSevenTabsAndLegacyRoutes(t *testing.T) {
	want := "Discover|Meta|Events" // D29: What's New is on Discover; v0.71 L1: no Community tab; Watch and Toolkit are fixed buttons (founder, 2026-12-16)
	for _, tags := range [][]string{nil, {"shooter"}, {"rpg"}, {"sandbox"}} {
		b := briefing.Demo(now)
		b.Tags = tags
		var got []string
		for _, t := range GameTabs(b) {
			got = append(got, t.Label)
		}
		if strings.Join(got, "|") != want {
			t.Fatalf("tags %v: %v", tags, got)
		}
	}
	b := briefing.Demo(now)
	for old, home := range map[int]int{TabMore: 0, tabOf("updates"): 0, TabCreators: TabWatch, TabLoadouts: tabOf("meta"), tabOf("guides"): tabOf("meta"),
		tabOf("media"): TabWatch, tabOf("rewards"): TabEvents, tabOf("culture"): 0 /* Community hidden: no discussions (v0.71 L1) */, tabOf("dev"): 0} {
		if got := validTab(b, old); got != home {
			t.Fatalf("legacy tab %d opens %d, want %d", old, got, home)
		}
	}
}

// Founder 2026-12-07: no "Why it matters" anywhere.
func TestNoWhyItMatters(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	views := []UIState{{}, {Full: true}}
	for i := range b.Stories {
		views = append(views, UIState{Reader: i + 1})
	}
	for _, st := range views {
		if strings.Contains(Build(b, st, m, 760, 3000, now).SVG(0), "Why it matters") {
			t.Fatalf("view %+v still shows Why it matters", st.Reader)
		}
	}
}

func TestIsVideo(t *testing.T) {
	b := briefing.Demo(now)
	vids := 0
	for _, s := range b.Stories {
		if IsVideo(s) {
			vids++
			if !strings.HasPrefix(s.URL, "http") {
				t.Fatalf("video %q needs a link to open", s.Title)
			}
		}
	}
	if vids == 0 {
		t.Skip("demo has no videos")
	}
}

func TestCardSVG(t *testing.T) {
	m := ApproxMeasurer{}
	b := briefing.Demo(now)
	if svg := CardSVG(b, UIState{}, m, 430, "edge", now); !strings.Contains(svg, "Read more") {
		t.Fatal("edge card renders on its own")
	}
	if svg := CardSVG(b, UIState{}, m, 430, "before-you-play", now); !strings.Contains(svg, "Before You Play") {
		t.Fatal("before-you-play card renders on its own")
	}
}
