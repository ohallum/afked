package sources

import "testing"

// Pinned-capture review (2026-12-30): Path of Exile 2's Builds tab named
// creator picks "How" and "tablet", from chapters like "How the build
// works" and "Tablet build". Generalized: a chapter's function words and
// item/system words (tablets, waystones, gear, crafting, PoB) are never a
// build, in any game.
func TestChapterNotABuild(t *testing.T) {
	for _, title := range []string{"How the build works", "Tablet build", "Tablets and the build", "Why this build is strong", "Gear for the build", "Crafting the build", "PoB links build", "Leveling build", "Waystone setup", "What is the best build"} {
		if w := ChapterWeapons(title, false); len(w) > 0 {
			t.Errorf("%q gave picks %q", title, w)
		}
	}
	for title, want := range map[string]string{"Expedition Juicing Build": "Expedition Juicing", "Jackal Best Build": "Jackal", "Monk Invoker build": "Monk Invoker"} {
		if got := ChapterWeapon(title, false); got != want {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
	}
}
