package catalog

import (
	"fmt"
	"regexp"
)

// R27 (QA 2026-12-28): the playable PC catalog holds only games that are
// out on PC. PCProblems lists every entry that breaks the rule; the
// catalog tests and the quality gate (R27.pc) require it to be empty.

// inClient: games with no exe or Steam app of their own because they are
// played inside another game's client. Each needs a reason.
var inClient = map[string]string{
	"riot-tft": "played inside the League of Legends client",
}

var reConsoleOnly = regexp.MustCompile(`(?i)\b(PS5|PS4|PlayStation|Xbox|Switch)\b`)
var reNamesPC = regexp.MustCompile(`(?i)\b(PC|Windows|Steam)\b`)

// PCProblems: entries that would put a game not out on PC into the
// playable PC catalog, or mark a PC game as unreleased.
func (c *Catalog) PCProblems() []string {
	var out []string
	for i := range c.Games {
		g := &c.Games[i]
		if g.PC != "" && g.PC != PCUnreleased {
			out = append(out, fmt.Sprintf("%s: pc %q is not a known value (only %q)", g.ID, g.PC, PCUnreleased))
		}
		if !g.OnPC() {
			if len(g.Exe) > 0 || g.SteamAppID != 0 {
				out = append(out, fmt.Sprintf("%s (%s): marked unreleased on PC but has a PC exe or Steam app", g.ID, g.Name))
			}
			continue
		}
		if len(g.Exe) == 0 && g.SteamAppID == 0 && g.Family == "" && g.Canonical == "" && inClient[g.ID] == "" {
			out = append(out, fmt.Sprintf("%s (%s): no PC exe, Steam app or host client, so AFKed can never see it launch; mark it pc:%q if it isn't out on PC", g.ID, g.Name, PCUnreleased))
		}
		if reConsoleOnly.MatchString(g.Blurb) && !reNamesPC.MatchString(g.Blurb) {
			out = append(out, fmt.Sprintf("%s (%s): blurb names consoles only (%q); mark it pc:%q or say it's on PC", g.ID, g.Name, g.Blurb, PCUnreleased))
		}
	}
	return out
}
