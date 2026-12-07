package sources

import (
	"strings"
	"testing"
)

func TestCleanTextBBCodeAttributes(t *testing.T) {
	for _, in := range []string{`[p align="justify"]Even the Cloak works now.[/p]`, `[p align=&quot;justify&quot;]Even the Cloak works now.[/p]`} {
		if got := CleanText(in); got != "Even the Cloak works now." {
			t.Errorf("CleanText(%q) = %q", in, got)
		}
	}
}

func TestChaptersAndWeapons(t *testing.T) {
	desc := "To support my videos: 0:00 Intro and TGD Data Progress! 0:43 Best Stat Lookup Tool - Close Range 12:36 Jackal Best Build 14:34 Static HV Best Build 16:05 C9 Build (Easy Meta) 19:15 Kar98k Build (It is still great)"
	ch := ExtractChapters(desc)
	if len(ch) != 6 || ch[2].At != 756 || ch[2].Title != "Jackal Best Build" {
		t.Fatalf("chapters: %+v", ch)
	}
	var got []string
	for _, c := range ch {
		if w := ChapterWeapon(c.Title, false); w != "" {
			got = append(got, w)
		}
	}
	if strings.Join(got, ",") != "Jackal,Static HV,C9,Kar98k" {
		t.Errorf("weapons: %v", got)
	}
	if w := ChapterWeapon("#3 - XM4", true); w != "XM4" {
		t.Errorf("top-list rank: %q", w)
	}
	if w := ChapterWeapon("0:20 Best Perks & Equipment", true); w != "" {
		t.Errorf("not a weapon: %q", w)
	}
}
