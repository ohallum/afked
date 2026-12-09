// Package sponsor is AFKed's local sponsorship engine (founder directive, 2026-12-09). Sponsors come from a local JSON
// config bundled into the build; nothing is fetched, nothing is reported.
//
// Inventory is kept separate on purpose: one presenting partner (global,
// or per game/category) never consumes the other placements (game,
// hardware, launch, creator, publisher sponsors), which are modelled here
// but have no active placement yet.
//
// Unapproved partnerships are preview_only: they show only when AFKed runs
// in preview mode, and public builds don't even contain their config
// (sponsors_preview.go is behind the "sponsorpreview" build tag).
package sponsor

import (
	"encoding/json"
	"strings"
	"time"
)

// Placements a sponsor can occupy.
const (
	PlaceLoading = "loading"      // "Presented by" under the loading animation
	PlaceHeader  = "brief_header" // "Presented by" in the persistent header
	PlaceClosing = "closing"      // "AFKed × <name>" in Time to Play
	PlaceCard    = "card"         // the labelled sponsored story card (not active)
	PlaceTab     = "partners_tab" // a "Partners" tab after More: about + links
)

// Types: independent commercial inventory.
const (
	TypePresenting = "presenting_partner"
	TypeGame       = "game_sponsor"
	TypeHardware   = "hardware_sponsor"
	TypeLaunch     = "launch_sponsor"
	TypeCreator    = "creator_sponsor"
	TypePublisher  = "publisher_sponsor"
)

// Sponsor is one configured sponsorship.
type Sponsor struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Website string `json:"website"`
	Label   string `json:"label"`   // "Presented by"
	Closing string `json:"closing"` // closing line (default: "AFKed × <name>")
	Logo    string `json:"logo"`    // bundled monochrome logo ("embedded:<file>"), optional
	// LogoAspect: the logo's width / height (default 3.6).
	LogoAspect float64 `json:"logo_aspect,omitempty"`
	// About and Links fill the Partners tab.
	About string `json:"about,omitempty"`
	Links []struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	} `json:"links,omitempty"`
	Type string `json:"type"`
	// Scope: global | game | category. Games: catalog keys; Categories:
	// catalog tags ("shooter", "mmo").
	Scope      string          `json:"scope"`
	Games      []string        `json:"games,omitempty"`
	Categories []string        `json:"categories,omitempty"`
	Placements map[string]bool `json:"placements"`
	Start      string          `json:"start,omitempty"` // YYYY-MM-DD, inclusive
	End        string          `json:"end,omitempty"`   // YYYY-MM-DD, inclusive
	Priority   int             `json:"priority"`
	Preview    bool            `json:"preview_only"`
	Enabled    bool            `json:"enabled"`
}

// Config is the whole sponsorship setup.
type Config struct {
	Enabled  bool      `json:"enabled"` // global kill switch
	Sponsors []Sponsor `json:"sponsors"`
}

// Parse reads a config.
func Parse(b []byte) (Config, error) {
	var c Config
	err := json.Unmarshal(b, &c)
	return c, err
}

func day(s string, end bool) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	if end {
		t = t.AddDate(0, 0, 1)
	}
	return t, true
}

// Active: switched on, inside its dates, and (if preview-only) in preview.
func (s Sponsor) Active(now time.Time, preview bool) bool {
	if !s.Enabled || s.Name == "" || (s.Preview && !preview) {
		return false
	}
	if t, ok := day(s.Start, false); ok && now.Before(t) {
		return false
	}
	if t, ok := day(s.End, true); ok && !now.Before(t) {
		return false
	}
	return true
}

// specificity: game (2) beats category (1) beats global (0); -1 = no match.
func (s Sponsor) specificity(game string, tags []string) int {
	switch s.Scope {
	case "game":
		for _, g := range s.Games {
			if strings.EqualFold(g, game) {
				return 2
			}
		}
	case "category":
		for _, c := range s.Categories {
			for _, t := range tags {
				if strings.EqualFold(c, t) {
					return 1
				}
			}
		}
	case "global", "":
		return 0
	}
	return -1
}

// Presenting returns the presenting partner for a game, or nil. The most
// specific scope wins, then priority, then config order.
func (c Config) Presenting(game string, tags []string, now time.Time, preview bool) *Sponsor {
	if !c.Enabled {
		return nil
	}
	var best *Sponsor
	bs, bp := -1, 0
	for i := range c.Sponsors {
		s := &c.Sponsors[i]
		if s.Type != TypePresenting || !s.Active(now, preview) {
			continue
		}
		sp := s.specificity(game, tags)
		if sp < 0 {
			continue
		}
		if best == nil || sp > bs || (sp == bs && s.Priority > bp) {
			best, bs, bp = s, sp, s.Priority
		}
	}
	return best
}

// Has reports whether the sponsor uses a placement.
func (s *Sponsor) Has(place string) bool { return s != nil && s.Placements[place] }

// ClosingText is the closing animation's line.
func (s *Sponsor) ClosingText() string {
	if s == nil {
		return ""
	}
	if s.Closing != "" {
		return s.Closing
	}
	return "AFKed × " + s.Name
}

// LabelText is the supporting label ("Presented by").
func (s *Sponsor) LabelText() string {
	if s == nil || s.Label == "" {
		return "Presented by"
	}
	return s.Label
}
