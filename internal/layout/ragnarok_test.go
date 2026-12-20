package layout

import "testing"

// QA v0.94.8-RC3: "god of war ragnarok" listed only God of War; the
// catalog spells it "Ragnarök".
func TestSearchIgnoresAccents(t *testing.T) {
	hits := SearchGames("god of war ragnarok", 5)
	if len(hits) == 0 || hits[0].Name != "God of War Ragnarök" {
		t.Fatalf("god of war ragnarok: %v", hits)
	}
	if foldName("Pokémon") != "pokemon" || foldName("Ragnarök") != "ragnarok" {
		t.Errorf("fold: %q %q", foldName("Pokémon"), foldName("Ragnarök"))
	}
	both := SearchGames("god of war", 5)
	if len(both) < 2 {
		t.Errorf("god of war: %v", both)
	}
}
