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
