package sources

import (
	"afked/internal/personality"
	"fmt"
	"net/url"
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
			if ed == nil {
				return
			}
			for i := range out {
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
			out = append(out, Feed{ID: f.ID, Name: f.Name, URL: f.URL, Kind: f.Kind, Role: f.Role, Max: f.Max, LinkPattern: f.LinkPattern})
		}
		for _, sub := range g.Subreddits {
			out = append(out, Feed{
				ID: "reddit", Name: "r/" + sub, Kind: "community", Role: "community", Max: 15, Subreddit: sub,
				URL: fmt.Sprintf("https://www.reddit.com/r/%s/top/.rss?t=week&limit=25", url.PathEscape(sub)),
			})
		}
		for _, user := range g.YouTube {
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
			terms := append(append(append([]string{g.Name}, g.Aliases...), g.Keywords...), personality.Default().Terms(g.Name)...)
			other := otherGames(cat, g, terms)
			for _, h := range g.Creators {
				out = append(out, Feed{
					ID: "youtube-creator", Name: "YouTube · @" + strings.TrimPrefix(h, "@"), Kind: "video", Role: "creator", Max: 6,
					Handle: h, Relevant: terms, OffTopic: other,
				})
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

// otherGames: names of other catalog games, to spot a creator's video about
// a different game (a GTA video in a Call of Duty briefing). Short or
// overlapping names are skipped ("Rust" is also a Call of Duty map).
func otherGames(cat *catalog.Catalog, g *catalog.Game, terms []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, o := range cat.Games {
		if o.ID == g.ID {
			continue
		}
		for _, n := range append([]string{o.Name}, o.Aliases...) {
			ln := strings.ToLower(strings.TrimSpace(n))
			if len(ln) < 5 || seen[ln] {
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
	}
	return out
}
