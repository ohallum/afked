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

// ScopeFilter: InScope for a game key through the catalog (nil-safe);
// a plain key gets the base guard (BaseInScope).
func ScopeFilter(cat *catalog.Catalog) func(key string, it Item) bool {
	return func(key string, it Item) bool {
		g := cat.LookupKey(key)
		if g == nil {
			return true
		}
		if ed := g.EditionOf(key); ed != nil {
			return InScope(ed, it)
		}
		return BaseInScope(g, it)
	}
}

// BaseInScope: the edition guard for a game's plain key (audit v0.86 P0-1,
// rule 8: retail World of Warcraft showed WoW Forever raids and hotfixes).
// A game with a "retail" edition: its plain key is retail, so a headline
// naming another edition (Forever, Classic, their raids) goes unless it
// also names retail's own (Midnight, Patch 12). Hubs with titles (Call of
// Duty) filter by the player's titles instead (catalog pins).
func BaseInScope(g *catalog.Game, it Item) bool {
	if g == nil {
		return true
	}
	for _, e := range g.Editions {
		if e.ID == "retail" {
			return !MentionsAny(it.Title, e.Exclude) || MentionsAny(it.Title, e.Include)
		}
	}
	return true
}
