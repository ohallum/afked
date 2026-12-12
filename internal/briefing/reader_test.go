package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Founder review 2026-12-12 of the reader (what opens when you click a
// story): every catch-up rule applies here too (rule 29), the reader says
// each change once across the briefing (rule 38), and quotes are whole
// sentences that aren't the headline again (rule 37).

func readerStory(title string, at time.Time, facts []intel.Fact, highlights ...string) Story {
	return Story{Item: sources.Item{Title: title, Source: "Blizzard", URL: "https://example.com/" + title,
		Category: sources.CatPatch, Published: at, Highlights: highlights}, Facts: facts}
}

func TestReaderSaysEachChangeOnce(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	dec8 := readerStory("Hotfixes - December 8", now.Add(-96*time.Hour), []intel.Fact{
		{Kind: "buff", Text: "Lacerate weapon damage per stack increased to 20% (was 10%)"},
	}, "Maelstrom Weapon now also increases Spell Hit chance by 1/3/5/7/9% per stack")
	dec11 := readerStory("Hotfixes - December 11", now.Add(-24*time.Hour), []intel.Fact{
		{Kind: "buff", Text: "Ice Barrier base points of Ranks 1 and 2 increased by 20%"},
		{Kind: "buff", Text: "Power Word: Shield base points of Ranks 1-6 increased by 30%"},
		{Kind: "buff", Text: "Lacerate weapon damage per stack increased to 20% (was 10%)"},
	}, "Maelstrom Weapon now also increases Spell Hit chance by 1/3/5/7/9% per stack",
		"Fixed a bug where Pets erroneously had 150% of their normal health.")
	b := Briefing{GameName: "WoW Forever", Stories: []Story{dec11, dec8}}
	d := DigestFor(b, dec11, now)
	var all []string
	for _, k := range d.KeyPoints {
		all = append(all, k.Text)
	}
	for _, q := range d.Quotes {
		all = append(all, q.Text)
	}
	got := strings.Join(all, "\n")
	for _, bad := range []string{"Lacerate", "Maelstrom", "Ranks 1", "Power Word (+"} {
		if strings.Contains(got, bad) {
			t.Errorf("reader repeats or mangles %q:\n%s", bad, got)
		}
	}
	for _, want := range []string{"Ice Barrier (+20%)", "Power Word: Shield (+30%)"} {
		if !strings.Contains(got, want) {
			t.Errorf("reader lost %q:\n%s", want, got)
		}
	}
	// The older story keeps its own change.
	if d8 := DigestFor(b, dec8, now); len(d8.KeyPoints) == 0 || !strings.Contains(d8.KeyPoints[0].Text, "Lacerate") {
		t.Errorf("Dec 8 lost Lacerate: %+v", d8.KeyPoints)
	}
	if v := Audit(b, now); len(v) != 0 {
		t.Errorf("audit: %v", v)
	}
}

func TestReaderLines(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Lacerate weapon damage per stack increased to 20% (was 10%)", "(+100%)"},
		{"With hotfixes that are now live: Barrow Deeps All enemies’ melee damage reduced by 25%", "Barrow Deeps All enemies’ melee damage (−25%)"},
		{"ADJUSTMENTS: Reduce Living Legend Shield Value from 350 to 300", "Reduce Living Legend Shield Value"},
	} {
		got := intel.Quantify(intel.Fact{Kind: "nerf", Text: c.in}).Compact()
		if !strings.Contains(intel.StripSectionLabel(got), c.want) || strings.HasPrefix(intel.StripSectionLabel(got), "ADJUSTMENTS") {
			t.Errorf("%q → %q, want %q", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"VALORANT Patch Notes 13.11", "Rather than a finish line, it's just the start, with PoE 2 [. ]", "First, let’s first find out how exactly you unlock all the rewards"} {
		if keyPointOK(bad) {
			t.Errorf("reader kept %q", bad)
		}
	}
	if quoteOK("Weapon speed decreased to 3.6 (was 3.2…", "x") || quoteOK("Hotfixes - December 8 Hotfixes - December 8.", "Hotfixes - December 8") {
		t.Error("cut-off and headline quotes must go")
	}
	got := sentences("Guangguang and Zhiyong are back for Dev Vision Vol. 24: Dracula Joins the Roster! Path of Exile 2 talks about 1. 0 priorities. Done.")
	if len(got) != 3 || !strings.Contains(got[0], "Vol. 24") || !strings.Contains(got[1], "1. 0 priorities") {
		t.Errorf("sentences: %q", got)
	}
}
