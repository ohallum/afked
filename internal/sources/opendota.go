package sources

// OpenDota (Dota 2) — permitted statistical meta source for Meta V2.
// Free public API, no key: about 2,000 calls/day and 60/minute per caller.
// AFKed calls /api/heroStats at most twice a day per PC (TTL 12 h), from the
// player's own PC, cached on disk; the launch never waits for it (the
// cached snapshot is shown and refreshed in the background). Attribution
// and a link to OpenDota on every statistic. Terms review: docs/SOURCE-
// VALIDATION.md (re-review before any paid sponsorship goes live).

import (
	"afked/internal/safe"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// HeroStat is one hero's aggregate public-match results in one bracket set.
type HeroStat struct {
	Name     string
	Roles    []string
	WinRate  float64 // percent
	Matches  int
	PickRate float64 // percent of hero picks in the bracket
}

// OpenDotaSnapshot is a cached heroStats summary.
type OpenDotaSnapshot struct {
	Fetched time.Time  `json:"fetched"`
	Bracket string     `json:"bracket"`
	Heroes  []HeroStat `json:"heroes"`
}

// OpenDotaMinMatches: heroes with fewer matches in the bracket are not
// ranked (§06: insufficient samples).
const OpenDotaMinMatches = 2000

// ParseHeroStats ranks heroes by win rate in Divine and Immortal public
// matches (rank tiers 7 and 8), with a minimum sample.
func ParseHeroStats(data []byte) ([]HeroStat, error) {
	var raw []map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("opendota heroStats: %w", err)
	}
	num := func(m map[string]any, k string) float64 {
		if v, ok := m[k].(float64); ok {
			return v
		}
		return 0
	}
	var out []HeroStat
	total := 0.0
	for _, h := range raw {
		total += num(h, "7_pick") + num(h, "8_pick")
	}
	for _, h := range raw {
		picks := num(h, "7_pick") + num(h, "8_pick")
		wins := num(h, "7_win") + num(h, "8_win")
		name, _ := h["localized_name"].(string)
		if name == "" || picks < OpenDotaMinMatches {
			continue
		}
		var roles []string
		if rs, ok := h["roles"].([]any); ok {
			for _, r := range rs {
				if s, ok := r.(string); ok {
					roles = append(roles, s)
				}
			}
		}
		hs := HeroStat{Name: name, Roles: roles, WinRate: 100 * wins / picks, Matches: int(picks)}
		if total > 0 {
			hs.PickRate = 100 * picks / total
		}
		out = append(out, hs)
	}
	if len(out) == 0 {
		return nil, errors.New("opendota heroStats: no hero with enough matches")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].WinRate > out[j].WinRate })
	return out, nil
}

// OpenDota serves the cached snapshot and refreshes it in the background.
type OpenDota struct {
	Path     string // on-disk cache (JSON)
	Client   *http.Client
	Now      func() time.Time
	Disabled func(id string) bool // catalog kill switch

	mu         sync.Mutex
	snap       *OpenDotaSnapshot
	loaded     bool
	refreshing bool
	failedAt   time.Time
}

// OpenDotaURL is the attribution link shown with every statistic.
const OpenDotaURL = "https://www.opendota.com/heroes"

const openDotaAPI = "https://api.opendota.com/api/heroStats"

// Snapshot returns the cached data (nil when none yet) and starts a
// background refresh when it is older than the registry TTL.
func (o *OpenDota) Snapshot() *OpenDotaSnapshot {
	if o.Disabled != nil && o.Disabled("opendota") {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.loaded {
		o.loaded = true
		if b, err := os.ReadFile(o.Path); err == nil {
			var s OpenDotaSnapshot
			if json.Unmarshal(b, &s) == nil && len(s.Heroes) > 0 {
				o.snap = &s
			}
		}
	}
	now := o.now()
	ttl := Registry["opendota"].TTL
	stale := o.snap == nil || now.Sub(o.snap.Fetched) > ttl
	if stale && !o.refreshing && now.Sub(o.failedAt) > time.Hour {
		o.refreshing = true
		safe.Go("o.refresh", func() { o.refresh() })
	}
	return o.snap
}

func (o *OpenDota) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o *OpenDota) refresh() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s, err := o.fetch(ctx)
	o.mu.Lock()
	defer o.mu.Unlock()
	o.refreshing = false
	if err != nil {
		o.failedAt = o.now()
		return
	}
	o.snap = s
	if b, err := json.Marshal(s); err == nil && o.Path != "" {
		_ = os.WriteFile(o.Path, b, 0o644)
	}
}

func (o *OpenDota) fetch(ctx context.Context) (*OpenDotaSnapshot, error) {
	c := o.Client
	if c == nil {
		c = PoliteClient(15 * time.Second)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, openDotaAPI, nil)
	req.Header.Set("Accept", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("opendota: HTTP %d", resp.StatusCode)
	}
	var buf strings.Builder
	if _, err := ioCopyLimit(&buf, resp, 4<<20); err != nil {
		return nil, err
	}
	hs, err := ParseHeroStats([]byte(buf.String()))
	if err != nil {
		return nil, err
	}
	return &OpenDotaSnapshot{Fetched: o.now(), Bracket: "Divine & Immortal", Heroes: hs}, nil
}

func ioCopyLimit(dst *strings.Builder, resp *http.Response, max int64) (int64, error) {
	n, err := io.Copy(dst, io.LimitReader(resp.Body, max))
	return n, err
}
