package sources

import "afked/internal/catalog"

// Relevant keeps the items that belong in a game's briefing, the same way
// for the app and for every tool that replays a cache (audit 2026-12-14,
// rule 9: "fix once, apply everywhere"; the audit tool used to skip the
// app's filters). In order:
//   - never-show headlines (Unsafe) and the game's exclude rules (another
//     game or platform on its own feeds), on every surface;
//   - another game's story (catalog.OffTopic; the game's own official
//     posts are never judged here);
//   - another edition's story (InScope);
//   - a hub's titles the player doesn't play: their choice, else what the
//     install's edition plays (PinSet.Chosen), else everything.
//
// edition: the edition the player plays when the key has none (the
// umbrella Call of Duty entry; "" for none).
func Relevant(cat *catalog.Catalog, key, edition string, chosen []string, items []Item) []Item {
	g := cat.LookupKey(key)
	if g == nil {
		return items
	}
	var pins *catalog.PinSet
	prof := cat.ProfileForKey(key)
	if prof != nil {
		pins = prof.Pins
	}
	if _, ed := catalog.SplitKey(key); ed != "" {
		edition = ed
	}
	titles := pins.Chosen(chosen, edition)
	ed := g.EditionOf(key)
	out := make([]Item, 0, len(items))
	for _, it := range items {
		if catalog.Unsafe(it.Title) || prof.Excludes(it.Title) {
			continue
		}
		if !it.Official && it.Role != "official" && cat.OffTopic(key, it.Title) {
			continue
		}
		if !InScope(ed, it) || (ed == nil && !BaseInScope(g, it)) {
			continue
		}
		if len(titles) > 0 && !pins.Keeps(titles, it.Title) {
			continue
		}
		out = append(out, it)
	}
	return out
}
