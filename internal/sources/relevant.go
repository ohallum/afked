package sources

import (
	"regexp"
	"strings"

	"afked/internal/catalog"
)

// reWholeGame: posts a hub's title choice never hides (patch notes,
// updates, balance, meta, loadouts, builds).
var reWholeGame = regexp.MustCompile(`(?i)\b(patch(es)?( notes)?|hotfix(es)?|update|balance|meta|loadouts?|builds?|tier list|best (weapons?|guns?|class(es)?|setups?|attachments?))\b`)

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
		if g.Developer != "" && it.Source == "Steam News" && strings.HasPrefix(it.ID, "steam:") {
			// The studio's own post: credited to the studio (QA v0.94.3,
			// Rocket League's patch credited "Steam News", not Psyonix).
			it.Source = g.Developer + " on Steam"
		}
		it.Summary = TidyDots(FixClock(TidyExcerpt(it.Summary)))
		if catalog.Unsafe(it.Title) || prof.Excludes(it.Title) {
			continue
		}
		if !it.Official && it.Role != "official" && cat.OffTopic(key, it.Title) {
			continue
		}
		if !InScope(ed, it) || (ed == nil && !BaseInScope(g, it)) {
			continue
		}
		// The player's title choice filters news and videos only: patch
		// notes, updates and meta/loadout articles of every title stay, so
		// the update card and the menu cover the whole game (founder,
		// 2026-12-16, QA v0.93.9 B122/B126: "Black Ops 7 only" left Call
		// of Duty with no patch card and two tabs).
		if len(titles) > 0 && !pins.Keeps(titles, it.Title) {
			if it.Kind == "video" || !reWholeGame.MatchString(it.Title) {
				continue
			}
			it.OtherTitle = true // names another title only
		}
		// Posts for game developers (Roblox's DevForum) are not for players:
		// never in a briefing (QA v0.94.0 B127).
		if reDevSource.MatchString(it.Source + " " + it.Publisher) {
			continue
		}
		out = append(out, dropBoilerplate(it))
	}
	return out
}

// reDevSource: a source written for the game's developers and creators.
var reDevSource = regexp.MustCompile(`(?i)devforum|developer forum|creator hub`)

// reBoilerplate: text that only points elsewhere or lists a page's parts
// (PUBG's Steam posts: "Read the full announcement here."; a guide's
// "Table of contents"): never a summary or a change line.
var reBoilerplate = regexp.MustCompile(`(?i)^\s*(read the full (announcement|article|patch notes|post)( here)?\.?|click here.{0,40})\s*$|^\s*[•\-]?\s*table of contents\b`)

func dropBoilerplate(it Item) Item {
	if reBoilerplate.MatchString(it.Summary) {
		it.Summary = ""
	}
	if len(it.Highlights) > 0 {
		var hs []string
		for _, h := range it.Highlights {
			if !reBoilerplate.MatchString(h) {
				hs = append(hs, h)
			}
		}
		it.Highlights = hs
	}
	return it
}
