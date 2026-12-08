package sources

// SteamSearch resolves a game AFKed doesn't recognise (bought on EA, Xbox,
// GOG, a DRM-free copy…) to its Steam app, so it gets Steam News and store
// art like any Steam game. One request to Steam's public store search per
// unknown game, cached per game on this PC (store.GameState.SteamAppID /
// SteamChecked); never during gameplay polling. Only an exact name match
// is accepted: a wrong game is worse than no game.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

type SteamSearch struct {
	Client   *http.Client
	Endpoint string // default Steam store search
	Disabled func(id string) bool
}

// SteamApp is one store search result.
type SteamApp struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Search returns Steam store apps for a name.
func (s *SteamSearch) Search(ctx context.Context, term string) ([]SteamApp, error) {
	if s.Disabled != nil && s.Disabled("steamsearch") {
		return nil, fmt.Errorf("steamsearch disabled")
	}
	ep := s.Endpoint
	if ep == "" {
		ep = "https://store.steampowered.com/api/storesearch/"
	}
	u := ep + "?l=english&cc=US&term=" + url.QueryEscape(term)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AFKed (+https://afked.ai; game identity lookup)")
	c := s.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("steam store search: HTTP %d", resp.StatusCode)
	}
	var out struct {
		Items []SteamApp `json:"items"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&out); err != nil {
		return nil, err
	}
	var apps []SteamApp
	for _, a := range out.Items {
		if a.Type == "app" && a.ID > 0 {
			apps = append(apps, a)
		}
	}
	return apps, nil
}

// Resolve returns the Steam app whose name matches exactly (ignoring case,
// ™/®, punctuation and spacing), or nil.
func (s *SteamSearch) Resolve(ctx context.Context, name string) (*SteamApp, error) {
	apps, err := s.Search(ctx, name)
	if err != nil {
		return nil, err
	}
	return MatchSteamApp(name, apps), nil
}

// MatchSteamApp picks the exact-name match from search results.
func MatchSteamApp(name string, apps []SteamApp) *SteamApp {
	want := NormTitle(name)
	if want == "" {
		return nil
	}
	for i := range apps {
		if NormTitle(apps[i].Name) == want {
			return &apps[i]
		}
	}
	return nil
}

// NormTitle: lower case, no trademark signs or punctuation, single spaces.
func NormTitle(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r == '™' || r == '®' || r == '©':
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}
