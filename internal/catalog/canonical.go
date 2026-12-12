package catalog

import (
	"regexp"
	"strconv"
	"strings"
)

// v0.71.0 P0.2: one identity per game. A detected key (a launcher
// library's, a Steam app's, a guessed "local-…" name) resolves to the one
// canonical key the rest of AFKed stores things under. Call of Duty is a
// hub (steam-1938090) and its games are titles of it, using the same
// edition model as WoW: steam-1938090@bo7, steam-1938090@bo6.

// KeyOf: the key AFKed uses for a catalog game.
func (c *Catalog) KeyOf(g *Game) string {
	switch {
	case g == nil:
		return ""
	case g.Canonical != "":
		return g.Canonical
	case g.SteamAppID != 0:
		return "steam-" + strconv.Itoa(g.SteamAppID)
	}
	return g.ID
}

// Canonical resolves a detected game key (P0.2 resolveGameKey). A key the
// catalog knows by ID, Steam app, name, alias or exe stem becomes that
// game's key; "local-…" is kept only for games the catalog doesn't know.
// An edition already on the key is kept when the game has it.
func (c *Catalog) Canonical(key string) string {
	base, ed := SplitKey(key)
	g := c.LookupKey(base)
	if g == nil && strings.HasPrefix(base, "local-") {
		g = c.ByExe(strings.TrimPrefix(base, "local-") + ".exe")
	}
	switch {
	case g == nil:
		return key
	case g.Canonical != "":
		return g.Canonical // a title or edition of another game
	case strings.HasPrefix(base, "local-"):
		// A guess from before the catalog knew the game. Other launcher
		// keys ("epic-Fortnite", "bnet-…") already are the game's identity
		// and stay as saved.
		if ed != "" && g.Edition(ed) != nil {
			return c.KeyOf(g) + "@" + ed
		}
		return c.KeyOf(g)
	}
	return key
}

// MasteryKey: where a game's XP mastery adds up. A hub's titles share the
// hub's (founder handoff v0.71 P0.2: Call of Duty mastery is one number);
// editions of other games keep their own (WoW Forever ≠ Retail).
func (c *Catalog) MasteryKey(key string) string {
	key = c.Canonical(key)
	base, ed := SplitKey(key)
	if ed != "" {
		if g := c.LookupKey(base); g != nil && g.Hub {
			return base
		}
	}
	return key
}

// NameFor: the display name of a canonical key (an edition's own name).
func (c *Catalog) NameFor(key string) string {
	g := c.LookupKey(key)
	if g == nil {
		return ""
	}
	if ed := g.EditionOf(key); ed != nil {
		return ed.Name
	}
	return g.Name
}

// Not games: test builds, servers and tools that launchers list next to
// the real thing (P0.2: "Battlefield 2042 Technical Playtest" showed in My
// Games), and Epic's raw catalog IDs with no readable name.
var (
	reNotAGame = regexp.MustCompile(`(?i)\b((technical|insider|closed|open)[ -]?playtest|playtest|test server|public test realm|\bptr\b|benchmark|dedicated server|server tool|sdk|mod tools?)\b`)
	reEpicGUID = regexp.MustCompile(`^epic-[0-9a-f]{32}$`)
)

// NotAGame reports a launcher entry that is not a game to brief (by name
// or key). Catalog games never match (their names are curated).
func (c *Catalog) NotAGame(key, name string) bool {
	if c.LookupKey(key) != nil {
		return false
	}
	return reNotAGame.MatchString(name) || reNotAGame.MatchString(strings.ReplaceAll(key, "-", " ")) || reEpicGUID.MatchString(strings.ToLower(key))
}
