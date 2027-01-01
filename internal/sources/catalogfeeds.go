package sources

import (
	"afked/internal/personality"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"afked/internal/catalog"
)

// CatalogFeeds builds a game's feed list from the catalog: game-specific
// sites, the game's subreddits (top of the week), official YouTube channels
// and general gaming news sites filtered to the game's name.
func CatalogFeeds(cat *catalog.Catalog) func(gameKey string) []Feed {
	return func(gameKey string) (out []Feed) {
		g := cat.LookupKey(gameKey)
		if g == nil {
			return nil
		}
		ed := g.EditionOf(gameKey)
		defer func() {
			// Edition scoping: every source keeps only this edition's items.
			// Strict titles (Call of Duty's) are scoped later, on every
			// source at once (InScope), Steam News included.
			if ed == nil {
				return
			}
			own := map[string]bool{}
			for _, f := range ed.Feeds {
				out = append(out, Feed{ID: f.ID, Name: f.Name, URL: f.URL, Kind: f.Kind, Role: f.Role, Max: f.Max, LinkPattern: f.LinkPattern, TitlesOnly: f.TitlesOnly, PostPath: f.PostPath})
				own[f.ID] = true
			}
			if ed.Strict {
				return
			}
			for i := range out {
				if own[out[i].ID] {
					continue // the edition's own source
				}
				if len(ed.Include) > 0 {
					if len(out[i].Keywords) > 0 {
						out[i].Require = ed.Include // general site: game AND edition
					} else {
						out[i].Keywords = ed.Include
					}
				}
				out[i].Exclude = ed.Exclude
			}
		}()
		// The game's source profile first: official sites, dedicated game
		// sites, meta/guide sites (catalog.json "feeds").
		for _, f := range g.Feeds {
			out = append(out, Feed{ID: f.ID, Name: f.Name, URL: f.URL, Kind: f.Kind, Role: f.Role, Max: f.Max, LinkPattern: f.LinkPattern, TitlesOnly: f.TitlesOnly, PostPath: f.PostPath})
		}
		for _, sub := range g.Subreddits {
			if !RedditDataAuthorized {
				break // Founder Cost Mandate §9: link-out only
			}
			out = append(out, Feed{
				ID: "reddit", Name: "r/" + sub, Kind: "community", Role: "community", Max: 15, Subreddit: sub,
				URL: fmt.Sprintf("https://www.reddit.com/r/%s/top/.rss?t=week&limit=25", url.PathEscape(sub)),
			})
		}
		for _, user := range g.YouTube {
			if h := strings.TrimPrefix(user, "@"); h != user {
				// A modern @handle (YouTube retired many legacy user feeds).
				out = append(out, Feed{ID: "youtube", Name: "YouTube · " + user, Kind: "video", Role: "official", Max: 4, Handle: h})
				continue
			}
			out = append(out, Feed{
				ID: "youtube", Name: "YouTube · " + user, Kind: "video", Role: "official", Max: 4,
				URL: "https://www.youtube.com/feeds/videos.xml?user=" + url.QueryEscape(user),
			})
		}
		kw := g.Keywords
		if len(kw) == 0 {
			kw = append([]string{g.Name}, g.Aliases...)
		}
		if len(g.Creators) > 0 {
			terms, other := GameTerms(cat, g)
			for _, h := range g.Creators {
				out = append(out, Feed{
					ID: "youtube-creator", Name: "YouTube · @" + strings.TrimPrefix(h, "@"), Kind: "video", Role: "creator", Max: 6,
					Handle: h, Relevant: terms, OffTopic: other,
				})
			}
		}
		// The player's favorite creators (global): their own channels, for
		// this game only (founder refresh rules 2026-12-11: favorite
		// creators every 2 h, the one exception to "active game only").
		if FavoriteCreators != nil {
			terms, other := GameTerms(cat, g)
			have := map[string]bool{}
			for _, h := range g.Creators {
				have[strings.ToLower(strings.TrimPrefix(h, "@"))] = true
			}
			for _, c := range FavoriteCreators() {
				switch {
				case c.Handle != "" && !have[strings.ToLower(c.Handle)]:
					have[strings.ToLower(c.Handle)] = true
					out = append(out, Feed{ID: "youtube-creator", Name: "YouTube · @" + c.Handle, Kind: "video", Role: "creator", Max: 6, Handle: c.Handle, Relevant: terms, OffTopic: other})
				case c.ChannelID != "":
					out = append(out, Feed{ID: "youtube-creator", Name: "YouTube · " + c.Name, Kind: "video", Role: "creator", Max: 6,
						URL: "https://www.youtube.com/feeds/videos.xml?channel_id=" + url.QueryEscape(c.ChannelID), Relevant: terms, OffTopic: other})
				}
			}
		}
		if g.SkipNewsSites {
			return out
		}
		for _, s := range cat.NewsSites {
			out = append(out, Feed{ID: s.ID, Name: s.Name, URL: s.URL, Kind: s.Kind, Role: "press", Keywords: kw, Max: 10})
		}
		return out
	}
}

// otherGames: names, aliases, keywords and franchise words of other games,
// to spot content about a different game (a GTA video in a Call of Duty
// briefing). Words that are also ordinary words or this game's own map
// names are not used ("WOW this SMG", the "Rust" map in Call of Duty).
func otherGames(cat *catalog.Catalog, g *catalog.Game, terms []string) []string {
	ambiguous := map[string]bool{"wow": true, "rust": true, "destiny": true, "lol": true, "cs": true, "cod": true, "halo": false}
	var cand []string
	for _, o := range cat.Games {
		if o.ID == g.ID {
			continue
		}
		cand = append(cand, o.Name)
		cand = append(cand, o.Aliases...)
		cand = append(cand, o.Keywords...)
	}
	mine := personality.Default().FranchiseOf(g.Name)
	for _, f := range personality.Default().Franchises {
		if f.ID != mine {
			cand = append(cand, f.Match...)
			cand = append(cand, extraFranchise[f.ID]...)
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, n := range cand {
		ln := strings.ToLower(strings.TrimSpace(n))
		if len(ln) < 3 || seen[ln] || ambiguous[ln] {
			continue
		}
		overlap := false
		for _, t := range terms {
			lt := strings.ToLower(t)
			if lt != "" && (strings.Contains(ln, lt) || strings.Contains(lt, ln)) {
				overlap = true
				break
			}
		}
		if !overlap {
			seen[ln] = true
			out = append(out, n)
		}
	}
	return out
}

// extraFranchise: common ways players name games that the catalog doesn't
// list (sequels, numbered titles).
var extraFranchise = map[string][]string{
	"gta":       {"GTA 6", "GTA VI", "GTA 5", "GTA V", "GTA Online", "GTA RP", "Red Dead"},
	"fortnite":  {"Fortnite Battle Royale"},
	"minecraft": {"Minecraft Java", "Minecraft Bedrock"},
	"eldenring": {"Nightreign"},
	"apex":      {"Apex"},
	"lol":       {"League of Legends"},
}

// seriesBase: a numbered game's name without its number ("Dota 2" → "Dota",
// "Overwatch 2" → "Overwatch") when no other catalog game shares that base:
// players and creators drop the number ("The Most Broken Item Combo In Dota
// History", QA v0.95.2-RC5: dropped from Dota 2's Watch as another game's).
// "Path of Exile 2" keeps its number: Path of Exile is its own game.
func seriesBase(cat *catalog.Catalog, g *catalog.Game) string {
	name := strings.TrimSpace(g.Name)
	i := strings.LastIndexByte(name, ' ')
	if i < 0 {
		return ""
	}
	num, base := name[i+1:], strings.TrimSpace(name[:i])
	if len(base) < 4 || num == "" || strings.Trim(num, "0123456789") != "" {
		return ""
	}
	lb := strings.ToLower(base)
	for k := range cat.Games {
		h := &cat.Games[k]
		if h == g {
			continue
		}
		hn := strings.ToLower(h.Name)
		if hn == lb || strings.HasPrefix(hn, lb+" ") || strings.HasPrefix(hn, lb+":") {
			return "" // another game of the series is in the catalog
		}
	}
	return base
}

// GameTerms: the words that identify a game (name, aliases, keywords,
// franchise terms) and the names of other catalog games, for relevance
// checks (UI handoff §22, Phase 2 §21).
func GameTerms(cat *catalog.Catalog, g *catalog.Game) (terms, other []string) {
	terms = append(append(append([]string{g.Name}, g.Aliases...), g.Keywords...), personality.Default().Terms(g.Name)...)
	if base := seriesBase(cat, g); base != "" {
		terms = append(terms, base)
	}
	other = otherGames(cat, g, terms)
	for _, s := range g.Siblings {
		other = append(other, SiblingMark+s)
	}
	// Symmetric: a game that names this one as its sibling is this one's
	// sibling too (Cities: Skylines II ↔ Cities: Skylines).
	mine := map[string]bool{strings.ToLower(g.Name): true}
	for _, a := range g.Aliases {
		mine[strings.ToLower(a)] = true
	}
	for i := range cat.Games {
		h := &cat.Games[i]
		if h == g || h.Name == g.Name {
			continue
		}
		for _, s := range h.Siblings {
			if mine[strings.ToLower(s)] {
				other = append(other, SiblingMark+h.Name)
				for _, a := range h.Aliases {
					other = append(other, SiblingMark+a)
				}
				break
			}
		}
	}
	// A longer catalog title that contains this game's name is its sibling
	// automatically ("Path of Exile 2" for Path of Exile, "WoW: Forever"
	// for World of Warcraft Classic): a headline that names only the longer
	// title is about that game (QA catalog audit, 2026-12-17: Path of
	// Exile's page led with "Path of Exile 2 Patch Should…", WoW Classic's
	// with "WoW: Forever Class Design…").
	other = append(other, longerTitles(cat, g, terms)...)
	return terms, other
}

// longerTitles: other catalog games' names, aliases and edition names that
// contain one of this game's terms (3+ letters) plus more words, marked as
// siblings. A longer title whose extra words are this game's own ("WoW
// Classic" for World of Warcraft Classic) is another name for it, not a
// sibling.
func longerTitles(cat *catalog.Catalog, g *catalog.Game, terms []string) []string {
	var mine []string
	for _, t := range terms {
		if n := normWords(t); len(n) >= 3 {
			mine = append(mine, n)
		}
	}
	own := map[string]bool{}
	for _, n := range append([]string{g.Name}, g.Aliases...) {
		for _, w := range strings.Fields(normWords(n)) {
			own[w] = true
		}
	}
	var out []string
	seen := map[string]bool{}
	for i := range cat.Games {
		h := &cat.Games[i]
		if h == g || h.Name == g.Name || h.ID == g.ID || strings.HasPrefix(h.Canonical, g.ID+"@") {
			continue // one of this game's own titles (Black Ops 7 in the Call of Duty hub)
		}
		// A game that is an edition of h (World of Warcraft Classic is WoW's
		// Classic) counts h's other editions only (WoW: Forever).
		var names []string
		mineEd := ""
		if rest, ok := strings.CutPrefix(g.Canonical, h.ID+"@"); ok {
			mineEd = rest
		} else {
			names = append([]string{h.Name}, h.Aliases...)
		}
		for _, e := range h.Editions {
			if mineEd != "" && e.ID == mineEd {
				continue
			}
			names = append(names, e.Name)
			names = append(names, e.Aliases...)
		}
		for _, n := range names {
			nn := normWords(n)
			if nn == "" || seen[nn] {
				continue
			}
			for _, m := range mine {
				if nn == m || !strings.Contains(" "+nn+" ", " "+m+" ") {
					continue
				}
				extra := strings.Fields(strings.Replace(" "+nn+" ", " "+m+" ", " ", 1))
				mineToo := false
				for _, w := range extra {
					mineToo = mineToo || own[w]
				}
				if !mineToo {
					seen[nn] = true
					out = append(out, SiblingMark+n)
				}
				break
			}
		}
	}
	return out
}

// sharesWord: s has one of the words.
func sharesWord(s string, words map[string]bool) bool {
	for _, w := range strings.Fields(s) {
		if words[w] {
			return true
		}
	}
	return false
}

// AboutAnotherGame is the cross-game quality gate (Phase 2 §20–§21): an
// item whose headline names another game and not this one is about that
// other game. A creator's video must also name this game somewhere.
// Official and developer posts are always kept.
func AboutAnotherGame(it Item, terms, other []string) bool {
	if len(terms) == 0 {
		return false
	}
	// Siblings apply to official posts too: a publisher's feed carries its
	// other games (Capcom's Monster Hunter Stories 3 in World's news).
	var sib, own []string
	plain := other[:0:0]
	for _, o := range other {
		if s, ok := strings.CutPrefix(o, SiblingMark); ok {
			sib = append(sib, s)
		} else if s, ok := strings.CutPrefix(o, OwnMark); ok {
			own = append(own, s)
		} else {
			plain = append(plain, o)
		}
	}
	other = plain
	ownTerms := terms
	if len(own) > 0 {
		ownTerms = own // an edition: "WoW Forever" names World of Warcraft, not WoW Classic
	}
	if len(sib) > 0 && MentionsAny(it.Title, sib) {
		// Sibling names are marked in place, so both positions come from
		// the same text.
		marked := tagPhrases(it.Title, ownTerms, sib)
		ownAt := firstMention(marked, []string{"zzown"})
		if ownAt < 0 {
			return true // "Slay the Spire 2 …" names Slay the Spire only inside the sibling's name
		}
		// The first game a headline names is its subject (LEARNED_RULES R5,
		// 2026-12-15: WoW Classic kept "New WoW Stats for WoW: Forever,
		// Midnight and MoP Classic" because Classic came last).
		if sibAt := firstMention(marked, []string{"zzsibling"}); sibAt >= 0 && sibAt < ownAt {
			return true
		}
	}
	// A headline that doesn't name this game, over a body about a sibling
	// ("Monster Hunter news" over "Monster Hunter Stories 3 … is available
	// from today", B65; Cities: Skylines' "Franchise Bundle" over "Try
	// Cities: Skylines II this weekend for free", 2026-12-15). The body is
	// the summary's start and the item's highlights.
	if len(sib) > 0 && !MentionsAny(it.Title, ownTerms) {
		body := it.Summary
		if len(body) > 300 {
			body = body[:300]
		}
		body += " " + strings.Join(it.Highlights, " ")
		if MentionsAny(body, sib) && !MentionsAny(withoutAny(body, sib), ownTerms) {
			return true
		}
	}
	if it.Official || it.Role == "official" || it.Role == "dev" || it.DevPost {
		return false
	}
	if it.Kind == "video" || it.Role == "creator" {
		// Videos: about this game only. Naming another game in the title
		// excludes it ("GTA 6 vs Call of Duty"); relevance must be shown.
		if MentionsAny(it.Title, other) {
			return true
		}
		return it.Role == "creator" && !it.NamedGame && !RelevantTo(it, terms, other)
	}
	if MentionsAny(it.Title, terms) {
		return false
	}
	return MentionsAny(it.Title, other)
}

// RedditDataAuthorized gates every Reddit request. It stays false until the
// founder approves an authorized agreement (Founder Cost Mandate §9, §14);
// Reddit is reached through locally generated links instead. The adapter
// is kept so authorized access can be switched on later.
var RedditDataAuthorized = false

// CreatorRef is a favorite creator's YouTube channel (by @handle or ID).
type CreatorRef struct{ Handle, ChannelID, Name string }

// FavoriteCreators, when set, lists the player's favorite creators.
var FavoriteCreators func() []CreatorRef

// CreatorRefFromURL reads a YouTube channel address ("@handle",
// youtube.com/@handle, youtube.com/channel/UC…); ok false otherwise.
func CreatorRefFromURL(s string) (CreatorRef, bool) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "@") && len(s) > 2 && !strings.ContainsAny(s, " /") {
		return CreatorRef{Handle: s[1:], Name: s[1:]}, true
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		if !strings.Contains(s, "youtube.com/") {
			return CreatorRef{}, false
		}
		if u, err = url.Parse("https://" + s); err != nil {
			return CreatorRef{}, false
		}
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if h != "youtube.com" && h != "m.youtube.com" {
		return CreatorRef{}, false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case len(parts) >= 1 && strings.HasPrefix(parts[0], "@") && len(parts[0]) > 2:
		return CreatorRef{Handle: parts[0][1:], Name: parts[0][1:]}, true
	case len(parts) >= 2 && parts[0] == "channel" && strings.HasPrefix(parts[1], "UC"):
		return CreatorRef{ChannelID: parts[1], Name: parts[1]}, true
	}
	return CreatorRef{}, false
}

// SiblingMark prefixes a sibling title in the "other games" list.
const SiblingMark = "!sib:"

// OwnMark prefixes an edition's own names in the "other games" list: the
// names that keep an item when it also names a sibling.
const OwnMark = "!own:"

// GameTermsForKey: GameTerms, plus an edition's other editions as
// siblings, on every source, official posts and creators' videos included
// (v0.90 test B54, 2026-12-14: WoW Classic's only item was a WoW Forever
// video).
func GameTermsForKey(cat *catalog.Catalog, g *catalog.Game, key string) (terms, other []string) {
	terms, other = GameTerms(cat, g)
	ed := g.EditionOf(key)
	if ed == nil {
		ed = defaultEdition(g) // "bnet-wow" is retail: it gets retail's guard too (B01, 2026-12-15)
	}
	if ed == nil {
		return terms, other
	}
	// Symmetric editions (LEARNED_RULES R5, 2026-12-15, B01: Forever's
	// Wowhead post leaked into retail because only Classic listed Forever).
	// Each edition names its own anchors (Name, Aliases, Include); every
	// other edition's anchors are this edition's siblings automatically.
	// The base game's own names are never a sibling.
	base := map[string]bool{}
	for _, n := range append([]string{g.Name}, g.Aliases...) {
		base[strings.ToLower(n)] = true
	}
	ownSet := map[string]bool{}
	ownList := append(append([]string{ed.Name}, ed.Aliases...), ed.Include...)
	if ed.Name == g.Name { // the default edition also owns the base names ("WoW")
		ownList = append(ownList, g.Aliases...)
	}
	for _, o := range ownList {
		if o != "" {
			ownSet[strings.ToLower(o)] = true
			other = append(other, OwnMark+o)
		}
	}
	// A longer title with this edition's own word is this edition's
	// ("World of Warcraft Classic" for WoW's Classic edition).
	edWords := map[string]bool{}
	for _, o := range ownList {
		for _, w := range strings.Fields(normWords(o)) {
			if len(w) >= 4 && !base[w] && !strings.Contains(" "+normWords(g.Name)+" ", " "+w+" ") {
				edWords[w] = true
			}
		}
	}
	kept := other[:0]
	for _, o := range other {
		if x, ok := strings.CutPrefix(o, SiblingMark); ok && sharesWord(normWords(x), edWords) {
			continue
		}
		kept = append(kept, o)
	}
	other = kept
	seen := map[string]bool{}
	addSib := func(x string) {
		k := strings.ToLower(strings.TrimSpace(x))
		if k == "" || base[k] || ownSet[k] || seen[k] {
			return
		}
		seen[k] = true
		other = append(other, SiblingMark+x)
	}
	for i := range g.Editions {
		o := &g.Editions[i]
		if o.ID == ed.ID {
			continue
		}
		for _, x := range append(append([]string{o.Name}, o.Aliases...), o.Include...) {
			addSib(x)
		}
	}
	for _, e := range ed.Exclude {
		addSib(e)
	}
	return terms, other
}

// defaultEdition: the edition a base key means (the one named like the
// game: "World of Warcraft" is retail), or nil.
func defaultEdition(g *catalog.Game) *catalog.Edition {
	for i := range g.Editions {
		if g.Editions[i].Name == g.Name {
			return &g.Editions[i]
		}
	}
	return nil
}

// withoutAny: text with every (case-insensitive) occurrence of the phrases
// removed.
func withoutAny(text string, phrases []string) string {
	for _, p := range phrases {
		if p == "" {
			continue
		}
		if re := phraseRE(p); re != nil {
			text = re.ReplaceAllString(text, " ")
		}
	}
	return text
}

// markAny replaces every phrase (case-insensitive, longest first) with mark.
func markAny(text string, phrases []string, mark string) string {
	ps := append([]string(nil), phrases...)
	sort.SliceStable(ps, func(i, j int) bool { return len(ps[i]) > len(ps[j]) })
	for _, p := range ps {
		if p == "" {
			continue
		}
		if re := phraseRE(p); re != nil {
			text = re.ReplaceAllString(text, mark)
		}
	}
	return text
}

// firstMention: the word position of the first keyword the text names
// (-1 if none).
func firstMention(text string, keywords []string) int {
	t := " " + normWords(text) + " "
	best := -1
	for _, k := range keywords {
		if k = normWords(k); k == "" {
			continue
		}
		if i := strings.Index(t, " "+k+" "); i >= 0 && (best < 0 || i < best) {
			best = i
		}
	}
	return best
}

// tagPhrases marks this game's names "zzown" and its siblings' names
// "zzsibling" in one pass, longest name first, so a name inside a longer
// one never counts ("Slay the Spire" inside "Slay the Spire 2" is the
// sequel for Slay the Spire, and the game's own name for StS2).
func tagPhrases(text string, own, sib []string) string {
	type ph struct {
		p, mark string
	}
	var all []ph
	for _, o := range own {
		all = append(all, ph{o, " zzown "})
	}
	for _, x := range sib {
		all = append(all, ph{x, " zzsibling "})
	}
	sort.SliceStable(all, func(i, j int) bool { return len(all[i].p) > len(all[j].p) })
	for _, x := range all {
		if re := phraseRE(x.p); re != nil {
			text = re.ReplaceAllString(text, x.mark)
		}
	}
	return text
}

// phraseRE matches a phrase case-insensitively with any punctuation or
// spacing between its words ("WoW Forever" matches "WoW: Forever").
func phraseRE(p string) *regexp.Regexp {
	words := strings.Fields(p)
	if len(words) == 0 {
		return nil
	}
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	re, err := regexp.Compile(`(?i)` + strings.Join(words, `[\s:\-–—·,]+`))
	if err != nil {
		return nil
	}
	return re
}

// LeadsWithSibling: the headline names a sibling before this game, or only
// the sibling (the rule AboutAnotherGame applies to headlines; the quality
// gate uses the same one). Returns the sibling named, or "".
func LeadsWithSibling(title string, own, sib []string) string {
	if len(sib) == 0 || !MentionsAny(title, sib) {
		return ""
	}
	marked := tagPhrases(title, own, sib)
	ownAt := firstMention(marked, []string{"zzown"})
	sibAt := firstMention(marked, []string{"zzsibling"})
	if sibAt < 0 || (ownAt >= 0 && ownAt < sibAt) {
		return ""
	}
	for _, x := range sib {
		if MentionsAny(title, []string{x}) {
			return x
		}
	}
	return "a sibling"
}

// reInstallment: a series name followed by its number ("Diablo III",
// "The Elder Scrolls VI", "Path of Exile 2"), not a version ("3.27").
var reInstallment = regexp.MustCompile(`^(.*?)\s+(\d{1,2}|[IVX]{1,4})(?:$|[^.\d\w])`)

// OtherInstallment: a headline about another numbered game of the same
// series, by name ("Diablo V: Forging the Next Era" in Diablo III's news,
// "The Elder Scrolls VI: Official Name Reveal" in Oblivion's; v0.93.4 QA
// RC5). Only games whose own name carries a number are checked.
func OtherInstallment(title, game string) bool {
	m := reInstallment.FindStringSubmatch(game)
	if m == nil {
		return false
	}
	base, own := strings.TrimSpace(m[1]), m[2]
	if len(strings.Fields(base)) == 0 || len(base) < 4 {
		return false
	}
	re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(base) + `\s+(\d{1,2}|[IVX]{1,4})(?:$|[^.\d\w])`)
	for _, n := range re.FindAllStringSubmatch(title, -1) {
		if !strings.EqualFold(n[1], own) && romanOrNum(n[1]) != romanOrNum(own) {
			return true
		}
	}
	return false
}

// romanOrNum: "III" and "3" are the same installment.
func romanOrNum(s string) int {
	v := map[byte]int{'I': 1, 'V': 5, 'X': 10}
	s = strings.ToUpper(s)
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	t := 0
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && v[s[i]] < v[s[i+1]] {
			t -= v[s[i]]
		} else {
			t += v[s[i]]
		}
	}
	return t
}
