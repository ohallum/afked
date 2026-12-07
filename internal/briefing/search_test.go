package briefing

import "testing"

// Retention P1: Quick Intel search over what AFKed already knows; no
// invented answers.
func TestSearch(t *testing.T) {
	b := Demo(now)
	if r := b.Search("recoil"); len(r) == 0 {
		t.Fatal("finds the recoil change")
	}
	if r := b.Search("loadout"); len(r) == 0 {
		t.Fatal("synonyms: loadout finds builds/loadouts")
	}
	if r := b.Search("zzzz nothing like this"); len(r) != 0 {
		t.Fatalf("no match, no result: %+v", r)
	}
	r := b.Search("grenade nerf")
	if len(r) == 0 {
		t.Fatal("multi-word search")
	}
	for _, x := range r {
		if x.Index >= 0 {
			if _, ok := b.StoryAt(x.Index); !ok {
				t.Fatalf("result index %d must resolve", x.Index)
			}
		}
	}
	if len(SearchSuggestions([]string{"shooter"})) == 0 {
		t.Fatal("suggestions")
	}
}
