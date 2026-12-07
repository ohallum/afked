package briefing

import (
	"net/url"
	"strings"

	"afked/internal/sources"
)

// Link is a game-specific external link generated locally.
type Link struct {
	Group string // "Subreddits", "Find on Reddit"
	Label string
	URL   string
}

// RedditLinks: Reddit as a zero-cost discovery destination (Founder Cost
// Mandate §9). Every link is built on the PC from the game's subreddits and
// name and opens in the browser. AFKed never requests, shows, counts or
// summarises Reddit content without an authorized agreement.
func RedditLinks(subs []string, game string) []Link {
	var out []Link
	for _, s := range subs {
		base := "https://www.reddit.com/r/" + url.PathEscape(s)
		out = append(out,
			Link{"Subreddits", "r/" + s + " · Hot", base + "/hot/"},
			Link{"Subreddits", "r/" + s + " · Top today", base + "/top/?t=day"},
			Link{"Subreddits", "r/" + s + " · Top this week", base + "/top/?t=week"},
		)
	}
	search := func(q string) string {
		if len(subs) > 0 {
			return "https://www.reddit.com/r/" + url.PathEscape(subs[0]) + "/search/?q=" + url.QueryEscape(q) + "&restrict_sr=1&sort=top&t=month"
		}
		return "https://www.reddit.com/search/?q=" + url.QueryEscape(game+" "+q) + "&sort=top&t=month"
	}
	for _, t := range []struct{ label, q string }{
		{"Meta & builds", "best build OR loadout OR meta OR tier list"},
		{"Settings & performance", "best settings OR fps OR sensitivity OR performance"},
		{"Farming & money", "farm OR farming OR money OR gold OR xp"},
		{"Tips & discoveries", "tips OR tip OR discovered OR hidden OR didn't know"},
		{"Bugs & known issues", "bug OR glitch OR broken OR crash OR known issue"},
		{"Memes & funny moments", "meme OR funny OR clip OR lol"},
	} {
		out = append(out, Link{"Find on Reddit", t.label, search(t.q)})
	}
	out = append(out, Link{"Find on Reddit", "Everything about " + ShortName(game) + " on Reddit",
		"https://www.reddit.com/search/?q=" + url.QueryEscape(game) + "&sort=top&t=week"})
	return out
}

// isRedditItem: content that came from Reddit (old caches, or a source
// switched back on by mistake) is never shown without authorization.
func isRedditItem(it sources.Item) bool {
	return it.PostID != "" || strings.HasPrefix(it.Source, "r/") || strings.Contains(it.URL, "reddit.com/")
}
