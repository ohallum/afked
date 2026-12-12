package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// The $0 static edge (v0.71 PR-6c, ADR 0029; founder decision 2026-12-12).
// A scheduled GitHub Actions job (cmd/afkedge) reads every catalog source
// once and publishes one JSON file per game to Cloudflare Pages; the app
// can read that file instead of every publisher. 100,000 players then cost
// the publishers one read per run, not 100,000.
//
// The app reads the edge only when it is switched on (Settings flag; off
// until the edge has run for a week and the founder has added the DNS
// record). Any edge failure, or a file older than EdgeMaxAge, falls back
// to the direct sources, so the edge can only add, never break.

// EdgeBase: where the edge lives (api.afked.ai once its DNS record exists).
const EdgeBase = "https://afked-api.pages.dev/v1"

// EdgeMaxAge: an edge file older than this is not used (the job runs every
// 2 hours; Cloudflare Pages' free plan allows 500 deploys a month).
const EdgeMaxAge = 5 * time.Hour

// EdgeGame is one game's file: /v1/games/<key>.json.
type EdgeGame struct {
	Key         string    `json:"key"`
	GeneratedAt time.Time `json:"generatedAt"`
	TTLSeconds  int       `json:"ttlSeconds"`
	Sources     int       `json:"sources"` // feeds read for it
	Items       []Item    `json:"items"`
}

// EdgeManifest: /v1/manifest.json, every game's etag and time.
type EdgeManifest struct {
	GeneratedAt time.Time                `json:"generatedAt"`
	Games       map[string]EdgeGameEntry `json:"games"`
}

// EdgeGameEntry is a manifest row.
type EdgeGameEntry struct {
	ETag        string    `json:"etag"`
	GeneratedAt time.Time `json:"generatedAt"`
	Items       int       `json:"items"`
}

// EdgeFetcher reads a game's edge file with a conditional GET.
type EdgeFetcher struct {
	Base      string // default EdgeBase
	Client    *http.Client
	UserAgent string
	Now       func() time.Time

	mu    sync.Mutex
	etag  map[string]string
	cache map[string]EdgeGame
}

// NewEdgeFetcher returns a fetcher for the edge.
func NewEdgeFetcher(userAgent string) *EdgeFetcher {
	return &EdgeFetcher{Base: EdgeBase, Client: &http.Client{Timeout: 15 * time.Second}, UserAgent: userAgent}
}

// Name implements Fetcher.
func (e *EdgeFetcher) Name() string { return "AFKed edge" }

// Covers implements the registry's coverage check: every game key.
func (e *EdgeFetcher) Covers(gameKey string, _ int) bool { return gameKey != "" }

// Fetch returns the game's items from the edge, or an error (the caller
// then reads the sources directly).
func (e *EdgeFetcher) Fetch(ctx context.Context, gameKey string, _ int) ([]Item, error) {
	now := time.Now()
	if e.Now != nil {
		now = e.Now()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.Base+"/games/"+url.PathEscape(gameKey)+".json", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", e.UserAgent)
	e.mu.Lock()
	if t := e.etag[gameKey]; t != "" {
		req.Header.Set("If-None-Match", t)
	}
	e.mu.Unlock()
	resp, err := e.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		e.mu.Lock()
		g, ok := e.cache[gameKey]
		e.mu.Unlock()
		if ok && now.Sub(g.GeneratedAt) <= EdgeMaxAge {
			return g.Items, nil
		}
		return nil, fmt.Errorf("edge: %s not modified but stale or not cached", gameKey)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("edge: %s: HTTP %d", gameKey, resp.StatusCode)
	}
	var g EdgeGame
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 8<<20)).Decode(&g); err != nil {
		return nil, fmt.Errorf("edge: %s: %w", gameKey, err)
	}
	if g.Key != gameKey || now.Sub(g.GeneratedAt) > EdgeMaxAge || len(g.Items) == 0 {
		return nil, fmt.Errorf("edge: %s is stale, empty or for another game", gameKey)
	}
	e.mu.Lock()
	if e.etag == nil {
		e.etag, e.cache = map[string]string{}, map[string]EdgeGame{}
	}
	e.etag[gameKey], e.cache[gameKey] = resp.Header.Get("ETag"), g
	e.mu.Unlock()
	return g.Items, nil
}
