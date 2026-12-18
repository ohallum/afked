package quality

import "testing"

// CI, v0.94.7 RC6: PoE 2's "Featured Build" card sat under "Your Next
// Move", and its guide was read as a move. Every Discover card heading is a
// block of its own.
func TestFeaturedBuildIsItsOwnBlock(t *testing.T) {
	lines := []string{"Your Next Move", "1 Try Lightning Arrow Deadeye", "Featured Build", "How to unlock all six Charm slots in Path of Exile 2", "Featured Loadout", "Best Kar98k loadout"}
	var move []string
	for _, b := range blocks(lines, "Path of Exile 2") {
		if b.name == "move" {
			move = b.lines
		}
	}
	if len(move) != 1 || move[0] != "1 Try Lightning Arrow Deadeye" {
		t.Fatalf("the move block holds %q", move)
	}
}
