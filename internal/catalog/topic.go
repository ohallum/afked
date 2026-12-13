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
	fam := g.Family
	for _, o := range c.Games {
		if o.ID == g.ID || (fam != "" && o.Family == fam) {
			for _, k := range c.topicOwn[o.ID] {
				if strings.Contains(t, " "+k+" ") {
					return false
				}
			}
		}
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
	// Games AFKed doesn't cover that share a publisher or a world with one
	// it does (tester P1, 2026-12-13: Armored Core in Elden Ring's Meta).
	for _, k := range otherGames {
		if strings.Contains(t, " "+k+" ") {
			return true
		}
	}
	return false
}

// otherGames: names of games outside the catalog that press coverage of a
// catalog game's publisher often mentions.
var otherGames = []string{"armored core", "runescape 3", "rs3", "dark souls", "bloodborne", "duskbloods"}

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
