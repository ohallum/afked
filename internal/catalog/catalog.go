// Package catalog holds the curated list of known games, the exe names used
// to recognise them when no launcher library is readable, and the mapping
// from a game to its approved content sources.
//
// The catalog ships embedded in the binary so the app works offline on first
// run. A later milestone adds signed updates fetched from a static file host
// (see docs/adr/0004-catalog-updates.md); there is no server-side component.
package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed catalog.json
var embedded []byte

// Game is one curated catalog entry.
type Game struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	SteamAppID int      `json:"steamAppID,omitempty"`
	Exe        []string `json:"exe,omitempty"`
	Aliases    []string `json:"aliases,omitempty"`
}

// Catalog is the parsed catalog with lookup indexes.
type Catalog struct {
	Version           int      `json:"version"`
	Updated           string   `json:"updated"`
	IgnoreSteamAppIDs []int    `json:"ignoreSteamAppIDs"`
	IgnoreExeNames    []string `json:"ignoreExeNames"`
	DisabledSources   []string `json:"disabledSources"`        // kill switch, shipped with catalog updates
	IgnoreSteamDirs   []string `json:"ignoreSteamInstallDirs"` // Steam tool folders (never games)
	Games             []Game   `json:"games"`

	byExe      map[string]*Game
	byName     map[string]*Game
	bySteam    map[int]*Game
	ignoreExe  map[string]bool
	ignoreApps map[int]bool
}

// Load parses the embedded catalog.
func Load() (*Catalog, error) { return Parse(embedded) }

// Parse parses catalog JSON and builds indexes.
func Parse(data []byte) (*Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	c.byExe = map[string]*Game{}
	c.byName = map[string]*Game{}
	c.bySteam = map[int]*Game{}
	c.ignoreExe = map[string]bool{}
	c.ignoreApps = map[int]bool{}
	for i := range c.Games {
		g := &c.Games[i]
		if g.ID == "" || g.Name == "" {
			return nil, fmt.Errorf("catalog: entry %d missing id or name", i)
		}
		for _, e := range g.Exe {
			c.byExe[strings.ToLower(e)] = g
		}
		if g.SteamAppID != 0 {
			c.bySteam[g.SteamAppID] = g
		}
		c.byName[normName(g.Name)] = g
		for _, a := range g.Aliases {
			c.byName[normName(a)] = g
		}
	}
	for _, e := range c.IgnoreExeNames {
		c.ignoreExe[strings.ToLower(e)] = true
	}
	for _, id := range c.IgnoreSteamAppIDs {
		c.ignoreApps[id] = true
	}
	return &c, nil
}

// ByExe returns the catalog game for an exe file name (case-insensitive).
func (c *Catalog) ByExe(exe string) *Game { return c.byExe[strings.ToLower(exe)] }

// BySteamAppID returns the curated entry for a Steam app, if any.
func (c *Catalog) BySteamAppID(id int) *Game { return c.bySteam[id] }

// ByName finds a game by display name, ignoring case, spacing, punctuation
// and trademark symbols.
func (c *Catalog) ByName(name string) *Game { return c.byName[normName(name)] }

func normName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// IgnoredSteamDir reports whether a steamapps/common folder name is a known
// Steam tool (Wallpaper Engine, SteamVR, runtimes, Proton…).
func (c *Catalog) IgnoredSteamDir(dir string) bool {
	for _, d := range c.IgnoreSteamDirs {
		if strings.EqualFold(d, dir) {
			return true
		}
	}
	return false
}

// SourceDisabled reports whether a content source is switched off.
func (c *Catalog) SourceDisabled(id string) bool {
	for _, s := range c.DisabledSources {
		if s == id {
			return true
		}
	}
	return false
}

// IgnoredExe reports whether an exe is a known launcher/helper, never a game.
func (c *Catalog) IgnoredExe(exe string) bool { return c.ignoreExe[strings.ToLower(exe)] }

// IgnoredSteamApp reports whether a Steam app ID is a tool/runtime, never a game.
func (c *Catalog) IgnoredSteamApp(id int) bool { return c.ignoreApps[id] }
