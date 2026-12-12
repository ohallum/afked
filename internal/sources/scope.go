package sources

import "afked/internal/catalog"

// v0.71 P0.2: a title of a hub (Black Ops 7 in Call of Duty) shows only
// stories about that title. The hub's sources (Call of Duty HQ's Steam
// News, CoD sites) cover every CoD game, so each item is classified:
//   - it must name the title (an Include term) in its headline or summary;
//   - a headline naming another title (an Exclude term: MW4, BO6) and not
//     this one is that other game's story, whatever the summary says.
// Stories only about the hub (Warzone, "Call of Duty") stay in the hub's
// own briefing.

// InScope reports whether an item belongs to a strict edition.
func InScope(ed *catalog.Edition, it Item) bool {
	if ed == nil || !ed.Strict {
		return true
	}
	if MentionsAny(it.Title, ed.Exclude) && !MentionsAny(it.Title, ed.Include) {
		return false
	}
	return MentionsAny(it.Title, ed.Include) || MentionsAny(Truncate(it.Summary, 400), ed.Include)
}

// ScopeFilter: InScope for a game key through the catalog (nil-safe).
func ScopeFilter(cat *catalog.Catalog) func(key string, it Item) bool {
	return func(key string, it Item) bool {
		g := cat.LookupKey(key)
		if g == nil {
			return true
		}
		return InScope(g.EditionOf(key), it)
	}
}
