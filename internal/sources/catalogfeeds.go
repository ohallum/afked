package sources

import (
	"fmt"
	"net/url"

	"afked/internal/catalog"
)

// CatalogFeeds builds a game's feed list from the catalog: game-specific
// sites, the game's subreddits (top of the week), official YouTube channels
// and general gaming news sites filtered to the game's name.
func CatalogFeeds(cat *catalog.Catalog) func(gameKey string) []Feed {
	return func(gameKey string) []Feed {
		g := cat.LookupKey(gameKey)
		if g == nil {
			return nil
		}
		var out []Feed
		for _, f := range g.Feeds {
			out = append(out, Feed{ID: f.ID, Name: f.Name, URL: f.URL, Kind: f.Kind})
		}
		for _, sub := range g.Subreddits {
			out = append(out, Feed{
				ID: "reddit", Name: "r/" + sub, Kind: "community", Max: 8,
				URL: fmt.Sprintf("https://www.reddit.com/r/%s/top/.rss?t=week&limit=15", url.PathEscape(sub)),
			})
		}
		for _, user := range g.YouTube {
			out = append(out, Feed{
				ID: "youtube", Name: "YouTube · " + user, Kind: "video", Max: 4,
				URL: "https://www.youtube.com/feeds/videos.xml?user=" + url.QueryEscape(user),
			})
		}
		kw := g.Keywords
		if len(kw) == 0 {
			kw = append([]string{g.Name}, g.Aliases...)
		}
		for _, s := range cat.NewsSites {
			out = append(out, Feed{ID: s.ID, Name: s.Name, URL: s.URL, Kind: s.Kind, Keywords: kw, Max: 5})
		}
		return out
	}
}
