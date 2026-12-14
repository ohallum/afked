package catalog

import (
	"strings"
	"unicode"
)

// OffTopic reports whether a creator video's title is clearly about a
// different game: it names another catalog game and nothing of this game or
// its family (founder 2026-12-09: Call of Duty creators' GTA 6 videos showed
// in the Call of Duty briefing). A title naming no game at all is on topic.
func (c *Catalog) OffTopic(key, title string) bool {
	g := c.LookupKey(key)
	if g == nil || strings.TrimSpace(title) == "" {
		return false
	}
	c.topicOnce.Do(c.buildTopics)
	t := " " + topicWords(title) + " "
	// Another game's name that contains this game's ("GTA VI" holds
	// "GTA"): that mention isn't this game's (audit 2026-12-14: the GTA
	// VI Discord in GTA V's communities).
	other := false
	for _, k := range otherGames {
		mine := false // "dark souls" is part of DARK SOULS III's own name
		for _, ok := range c.topicOwn[g.ID] {
			if strings.Contains(" "+ok+" ", " "+k+" ") {
				mine = true
			}
		}
		if !mine && strings.Contains(t, " "+k+" ") {
			t = strings.ReplaceAll(t, " "+k+" ", " ~ ")
			other = true
		}
	}
	if other && strings.TrimSpace(strings.ReplaceAll(t, "~", "")) == "" {
		return true // nothing but another game's name
	}
	fam := g.Family
	ownAt := -1
	for _, o := range c.Games {
		if o.ID == g.ID || (fam != "" && o.Family == fam) {
			for _, k := range c.topicOwn[o.ID] {
				if i := strings.Index(t, " "+k+" "); i >= 0 && (ownAt < 0 || i < ownAt) {
					ownAt = i
				}
			}
		}
	}
	if ownAt >= 0 && c.onlyAsComparison(g, t) {
		// "New Marvel gacha game leak reveals co-op ARPG with Genshin
		// Impact-style mechanics" is about the Marvel game (audit
		// 2026-12-14 P1-15, in Genshin's Meta as ESTABLISHED).
		return true
	}
	if ownAt >= 0 {
		// The game is named, but another game leads and this one is only
		// the comparison (audit 2026-12-14: "Path of Exile 2 Is Exploding
		// While Diablo 4 Struggles" in Diablo IV's Watch).
		otherAt := -1
		if other {
			otherAt = strings.Index(t, " ~ ") // an outside game's name, taken out above
		}
		for _, o := range c.Games {
			if o.ID == g.ID || (fam != "" && o.Family == fam) {
				continue
			}
			for _, k := range c.topicOther[o.ID] {
				if i := strings.Index(t, " "+k+" "); i >= 0 && (otherAt < 0 || i < otherAt) {
					otherAt = i
				}
			}
		}
		if otherAt >= 0 && otherAt < ownAt {
			// A headline that opens with another game is about that game
			// ("GTA 6 mod lets players … play Minecraft"), unless it's a
			// collaboration of the two.
			if otherAt == 0 && !strings.Contains(t, " x ") && !strings.Contains(t, " collab") && !strings.Contains(t, " crossover ") && !strings.Contains(t, " vs ") && !strings.Contains(t, " versus ") {
				return true
			}
			between := t[otherAt : ownAt+1]
			for _, w := range []string{" while ", " than ", " compared ", " instead of ", " over ", " beats ", " killer ", " competing with ", " compete with ", " rival "} {
				if strings.Contains(between, w) {
					return true
				}
			}
		}
		return false
	}
	for _, o := range c.Games {
		if o.ID == g.ID || (fam != "" && o.Family == fam) {
			continue
		}
		for _, k := range c.topicOther[o.ID] {
			if strings.Contains(t, " "+k+" ") {
				return true
			}
		}
	}
	if other {
		return true // an outside game named, this one not
	}
	// Games AFKed doesn't cover that share a publisher or a world with one
	// it does (tester P1, 2026-12-13: Armored Core in Elden Ring's Meta).
	for _, k := range otherGames {
		if strings.Contains(t, " "+k+" ") {
			return true
		}
	}
	return false
}

// onlyAsComparison: every mention of the game is a comparison
// ("Genshin Impact-style", "Genshin-like", "like Genshin Impact", "a
// Genshin killer"), so the headline is about something else.
func (c *Catalog) onlyAsComparison(g *Game, t string) bool {
	fam := g.Family
	seen := false
	for _, o := range c.Games {
		if o.ID != g.ID && (fam == "" || o.Family != fam) {
			continue
		}
		for _, k := range c.topicOwn[o.ID] {
			for i := 0; ; {
				j := strings.Index(t[i:], " "+k+" ")
				if j < 0 {
					break
				}
				at := i + j
				end := at + len(k) + 1
				seen = true
				after, before := t[end:], t[:at+1]
				cmp := false
				for _, w := range []string{" style ", " like ", " inspired ", " esque ", " killer ", " clone "} {
					if strings.HasPrefix(after, w) {
						cmp = true
					}
				}
				if strings.HasSuffix(before, " like ") || strings.HasSuffix(before, " a la ") {
					cmp = true
				}
				if !cmp {
					return false
				}
				i = end
			}
		}
	}
	return seen
}

// otherGames: names of games outside the catalog that press coverage of a
// catalog game's publisher often mentions.
var otherGames = []string{"armored core", "runescape 3", "rs3", "dark souls", "bloodborne", "duskbloods",
	// Big games outside the catalog that general gaming press tags widely
	// (audit 2026-12-14: a Starfield mods story in Roblox's Catch Up).
	"gta 6", "gta vi", "grand theft auto vi", "hollow knight silksong", "silksong", "doki doki literature club", "the witcher 4", "witcher 4"}

// Words that are also game names or initialisms but appear in ordinary
// titles; they never mark a title as another game's.
var topicStop = map[string]bool{
	"rust": true, "deadlock": true, "satisfactory": true, "squad": true, "celeste": true, "hades": true,
	"lol": true, "wow": true, "old school": true, "the": true, "ow": true, "cs": true, "dayz": false,
}

func (c *Catalog) buildTopics() {
	c.topicOwn, c.topicOther = map[string][]string{}, map[string][]string{}
	for _, g := range c.Games {
		names := append([]string{g.Name}, g.Aliases...)
		own, other := map[string]bool{}, map[string]bool{}
		for _, n := range names {
			w := topicWords(n)
			if w == "" {
				continue
			}
			own[w] = true
			parts := strings.Fields(w)
			if len(parts) > 1 || len(w) >= 6 {
				other[w] = true
			}
			// "call of duty black ops 7" also as "call of duty"; "grand theft
			// auto v" as "grand theft auto": drop a trailing number or numeral.
			if base := baseName(parts); base != "" && base != w {
				own[base] = true
				if len(strings.Fields(base)) > 1 {
					other[base] = true
				}
			}
			// Before a colon: "call of duty" from "Call of Duty: Black Ops 7".
			if i := strings.IndexByte(n, ':'); i > 0 {
				if pre := topicWords(n[:i]); len(strings.Fields(pre)) > 1 {
					own[pre] = true
					other[pre] = true
				}
			}
			// Initialism of the base name: "gta", "cod".
			if ini := initialism(baseName(parts)); len(ini) >= 3 {
				own[ini] = true
				other[ini] = true
			}
		}
		for k := range own {
			c.topicOwn[g.ID] = append(c.topicOwn[g.ID], k)
		}
		for k := range other {
			if !topicStop[k] {
				c.topicOther[g.ID] = append(c.topicOther[g.ID], k)
			}
		}
	}
}

func topicWords(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

var numerals = map[string]bool{"i": true, "ii": true, "iii": true, "iv": true, "v": true, "vi": true, "vii": true, "viii": true, "ix": true, "x": true}

func baseName(parts []string) string {
	for len(parts) > 1 {
		last := parts[len(parts)-1]
		if numerals[last] || strings.Trim(last, "0123456789") == "" {
			parts = parts[:len(parts)-1]
			continue
		}
		break
	}
	if len(parts) < 2 {
		return ""
	}
	return strings.Join(parts, " ")
}

func initialism(base string) string {
	var b strings.Builder
	for _, w := range strings.Fields(base) {
		b.WriteByte(w[0])
	}
	return b.String()
}

// Unsafe: a headline AFKed never shows, on any surface (audit 2026-12-14
// P1-4: a CS2 story ranked a pet name after a notorious abuser). Plain
// words only; a short list of names and terms no game news needs.
func Unsafe(text string) bool {
	t := " " + topicWords(text) + " "
	for _, w := range unsafeWords {
		if strings.Contains(t, " "+w+" ") {
			return true
		}
	}
	return false
}

var unsafeWords = []string{"epstein", "porn", "porno", "pornhub", "onlyfans", "nsfw", "hentai", "nude", "nudes", "naked", "sex", "sexual", "rape", "pedophile", "paedophile", "nazi", "hitler", "suicide", "gore"}
