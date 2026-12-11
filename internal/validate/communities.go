package validate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

// CommunityCheck is one catalog Discord invite checked against Discord's
// public invite lookup. It runs once per CI run (~25 requests), never on
// players' PCs (Founder Cost Mandate §6: fetch once).
type CommunityCheck struct {
	Game, URL, Guild string
	Members          int
	Official         bool // Discord marks the server VERIFIED or PARTNERED
	Err              string
}

// VerifyCommunities checks every catalog community invite.
func VerifyCommunities(ctx context.Context, cat *catalog.Catalog) []CommunityCheck {
	client := sources.PoliteClient(10 * time.Second)
	seen := map[string]*CommunityCheck{}
	var out []CommunityCheck
	for _, g := range cat.Games {
		for _, c := range g.Communities {
			code := sources.DiscordCode(c.URL)
			if code == "" {
				continue
			}
			if prev, ok := seen[code]; ok {
				r := *prev
				r.Game = g.Name
				out = append(out, r)
				continue
			}
			r := CommunityCheck{Game: g.Name, URL: c.URL}
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://discord.com/api/v10/invites/"+code+"?with_counts=true", nil)
			req.Header.Set("User-Agent", "AFKed-catalog-check (+https://afked.ai)")
			resp, err := client.Do(req)
			if err != nil {
				r.Err = err.Error()
			} else {
				var inv struct {
					Guild struct {
						Name     string   `json:"name"`
						Features []string `json:"features"`
					} `json:"guild"`
					Members int `json:"approximate_member_count"`
				}
				if resp.StatusCode != http.StatusOK {
					r.Err = fmt.Sprintf("HTTP %d", resp.StatusCode)
				} else if err := json.NewDecoder(resp.Body).Decode(&inv); err != nil {
					r.Err = err.Error()
				}
				resp.Body.Close()
				r.Guild, r.Members = inv.Guild.Name, inv.Members
				for _, f := range inv.Guild.Features {
					if f == "VERIFIED" || f == "PARTNERED" {
						r.Official = true
					}
				}
				// A subreddit's partnered server is not the game's official one.
				if strings.HasPrefix(r.Guild, "/r/") || strings.HasPrefix(strings.ToLower(r.Guild), "r/") {
					r.Official = false
				}
			}
			seen[code] = &r
			out = append(out, r)
			time.Sleep(400 * time.Millisecond) // gentle
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Game < out[j].Game })
	return out
}

// CommunitiesMarkdown renders the verification table.
func CommunitiesMarkdown(rs []CommunityCheck) string {
	var b strings.Builder
	b.WriteString("## Discord community verification\n\n| Game | Invite | Server | Members | Official (Discord-verified/partnered) |\n|---|---|---|---|---|\n")
	for _, r := range rs {
		status := "✅"
		switch {
		case r.Err != "":
			status = "⚠️ " + r.Err
		case !r.Official:
			status = "✗ not verified: not shown"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %s |\n", r.Game, r.URL, r.Guild, r.Members, status)
	}
	return b.String()
}

// invite looks one Discord invite up (public endpoint, CI only).
func invite(ctx context.Context, client *http.Client, code string) (guild string, members int, official bool, err error) {
	for attempt := 0; attempt < 3; attempt++ {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://discord.com/api/v10/invites/"+code+"?with_counts=true", nil)
		req.Header.Set("User-Agent", "AFKed-catalog-check (+https://afked.ai)")
		resp, e := client.Do(req)
		if e != nil {
			return "", 0, false, e
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()
			time.Sleep(3 * time.Second)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return "", 0, false, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		var inv struct {
			Guild struct {
				Name     string   `json:"name"`
				Features []string `json:"features"`
			} `json:"guild"`
			Members int `json:"approximate_member_count"`
		}
		e = json.NewDecoder(resp.Body).Decode(&inv)
		resp.Body.Close()
		if e != nil {
			return "", 0, false, e
		}
		for _, f := range inv.Guild.Features {
			if f == "VERIFIED" || f == "PARTNERED" {
				official = true
			}
		}
		if strings.HasPrefix(inv.Guild.Name, "/r/") || strings.HasPrefix(strings.ToLower(inv.Guild.Name), "r/") {
			official = false
		}
		return inv.Guild.Name, inv.Members, official, nil
	}
	return "", 0, false, fmt.Errorf("rate limited")
}

// MinCommunityMembers is the smallest server listed.
const MinCommunityMembers = 1000

// MaxCommunities: the most verified servers kept per game.
const MaxCommunities = 20

// TopCommunities checks every candidate invite (discord_candidates.json plus
// the catalog's own) and returns, per game key, up to 20 real servers about
// that game, most members first (founder, 2026-12-07: "top 5-10";
// 2026-12-11: "top 20 discord communities for wow… and for other games").
func TopCommunities(ctx context.Context, cat *catalog.Catalog, now time.Time) (map[string][]catalog.Community, []string) {
	cands, err := catalog.DiscordCandidates()
	if err != nil {
		return nil, []string{err.Error()}
	}
	for i := range cat.Games {
		g := &cat.Games[i]
		for _, c := range g.Communities {
			if code := sources.DiscordCode(c.URL); code != "" {
				cands[g.ID] = append(cands[g.ID], catalog.DiscordCandidate{Code: code})
			}
		}
	}
	client := sources.PoliteClient(10 * time.Second)
	type res struct {
		guild   string
		members int
		off     bool
		err     error
	}
	cache := map[string]res{}
	var log []string
	out := map[string][]catalog.Community{}
	keys := make([]string, 0, len(cands))
	for k := range cands {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		g := cat.LookupKey(key)
		if g == nil {
			log = append(log, key+": not in catalog")
			continue
		}
		terms := []string{strings.ToLower(g.Name)}
		for _, k := range g.Keywords {
			terms = append(terms, strings.ToLower(k))
		}
		if ed := g.EditionOf(key); ed != nil {
			terms = append(terms, strings.ToLower(ed.Name))
		}
		seenGuild := map[string]bool{}
		var list []catalog.Community
		for _, c := range cands[key] {
			code := strings.ToLower(c.Code)
			r, ok := cache[code]
			if !ok {
				gname, mem, off, e := invite(ctx, client, c.Code)
				r = res{gname, mem, off, e}
				cache[code] = r
				time.Sleep(350 * time.Millisecond) // gentle
			}
			if r.err != nil {
				log = append(log, fmt.Sprintf("%s discord.gg/%s: %v", key, c.Code, r.err))
				continue
			}
			name := strings.ToLower(r.guild)
			match := false
			if c.Expect != "" {
				match = strings.Contains(name, strings.ToLower(c.Expect))
			} else {
				for _, t := range terms {
					if t != "" && strings.Contains(name, t) {
						match = true
					}
				}
			}
			if !match || r.members < MinCommunityMembers || seenGuild[name] {
				log = append(log, fmt.Sprintf("%s discord.gg/%s: skipped (%q, %d members)", key, c.Code, r.guild, r.members))
				continue
			}
			seenGuild[name] = true
			list = append(list, catalog.Community{Name: r.guild, URL: "https://discord.gg/" + c.Code, Verified: now.Format("2006-01-02"), Members: r.members, Official: r.off})
		}
		sort.SliceStable(list, func(i, j int) bool { return list[i].Members > list[j].Members })
		if len(list) > MaxCommunities {
			list = list[:MaxCommunities]
		}
		if len(list) > 0 {
			out[key] = list
		}
		log = append(log, fmt.Sprintf("%s: %d servers", key, len(list)))
	}
	return out, log
}
