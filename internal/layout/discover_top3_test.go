package layout

import (
	"strings"
	"testing"
	"time"

	"afked/internal/briefing"
	"afked/internal/sources"
)

// TestTop3WithoutGameplay (founder, 2026-12-15, RB-1 + R1): with nothing
// gameplay new, "While you were AFK" still shows the top stories, from
// news, events and content, never a trailer or a store post.
func TestTop3WithoutGameplay(t *testing.T) {
	now := catchNow
	st := func(title, body string, h time.Duration) briefing.Story {
		return briefing.Story{Item: sources.Item{ID: title, Title: title, Summary: body, URL: "https://example.com/" + strings.ReplaceAll(title, " ", "-"), Source: "Minecraft.net", Published: now.Add(-h * time.Hour)}}
	}
	b := briefing.Briefing{GameKey: "mojang-minecraft", GameName: "Minecraft", State: briefing.StateFresh, Generated: now, CachedAt: now,
		Stories: []briefing.Story{
			st("Official trailer: the Chase the Skies movie tie-in", "Watch the new trailer.", 20),
			st("Minecraft Live returns next month with a new show format", "Mojang announced the date of the next Minecraft Live broadcast.", 24),
			st("Holiday skin pack now in the Marketplace", "Buy the festive skin pack today.", 30),
			st("Minecraft Education adds a winter coding lesson", "A new lesson for classrooms.", 40),
			st("'Minecraft Mommy' goes viral on TikTok for giving good boys gaming tips", "A creator's clip.", 22),
		}}
	lines := strings.Split(allText(Build(b, UIState{}, ApproxMeasurer{}, 560, 3000, now)), "\n")
	start := -1
	for i, l := range lines {
		if l == "While you were AFK" {
			start = i
		}
	}
	if start < 0 {
		t.Fatalf("no top-3 block:\n%s", strings.Join(lines, "\n"))
	}
	end := start + 12
	if end > len(lines) {
		end = len(lines)
	}
	blk := strings.Join(lines[start:end], " | ")
	for _, want := range []string{"Minecraft Live returns", "Minecraft Education adds"} {
		if !strings.Contains(blk, want) {
			t.Errorf("%q isn't in the block: %s", want, blk)
		}
	}
	for _, bad := range []string{"Official trailer", "Holiday skin pack", "goes viral on TikTok"} {
		if strings.Contains(blk, bad) {
			t.Errorf("%q in the top 3: %s", bad, blk)
		}
	}
}
