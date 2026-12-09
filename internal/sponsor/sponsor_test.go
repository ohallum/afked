package sponsor

import (
	"testing"
	"time"
)

var now = time.Date(2026, 12, 9, 12, 0, 0, 0, time.Local)

// fixture: a fictional partner set (real partner configs stay private).
const fixture = `{"enabled": true, "sponsors": [
 {"id": "partner", "name": "Example Partner", "website": "https://example.com", "type": "presenting_partner", "scope": "global",
  "placements": {"loading": true, "brief_header": true, "closing": true}, "priority": 10, "preview_only": true, "enabled": true},
 {"id": "fps", "name": "Example FPS Sponsor", "type": "game_sponsor", "scope": "game", "games": ["steam-1938090"], "placements": {"card": true}, "preview_only": true},
 {"id": "hw", "name": "Example Hardware", "type": "hardware_sponsor", "scope": "global", "placements": {"card": true}, "preview_only": true}]}`

func preview(t *testing.T) Config {
	c, err := Parse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestPublicBuildHasNoSponsors: unapproved partnership branding must never
// reach public builds (directive §12). Without the sponsorpreview tag the
// compiled-in config is empty and off.
func TestPublicBuildHasNoSponsors(t *testing.T) {
	if PreviewBuild() {
		t.Skip("private preview build")
	}
	c := Builtin()
	if c.Enabled || len(c.Sponsors) != 0 {
		t.Fatalf("public build must ship no sponsors: %+v", c)
	}
	if c.Presenting("steam-1938090", nil, now, true) != nil {
		t.Fatal("no presenting partner in a public build, even in preview mode")
	}
}

func TestPreviewOnlyNeedsPreviewMode(t *testing.T) {
	c := preview(t)
	if c.Presenting("bnet-wow", nil, now, false) != nil {
		t.Fatal("preview_only sponsor shown outside preview mode")
	}
	s := c.Presenting("bnet-wow", nil, now, true)
	if s == nil || s.ID != "partner" || !s.Has(PlaceHeader) || !s.Has(PlaceLoading) || !s.Has(PlaceClosing) {
		t.Fatalf("the partner presents every game in preview: %+v", s)
	}
	if s.ClosingText() != "AFKed × Example Partner" || s.LabelText() != "Presented by" {
		t.Fatal("copy")
	}
	c.Enabled = false
	if c.Presenting("bnet-wow", nil, now, true) != nil {
		t.Fatal("global switch must turn sponsorship off instantly")
	}
}

// TestInventoryStaysIndependent: a game sponsor or hardware sponsor never
// replaces the presenting partner (directive §7), and the most specific
// presenting scope wins where several exist.
func TestInventoryStaysIndependent(t *testing.T) {
	c := preview(t)
	for i := range c.Sponsors {
		c.Sponsors[i].Enabled = true
	}
	if s := c.Presenting("steam-1938090", []string{"shooter"}, now, true); s == nil || s.ID != "partner" {
		t.Fatalf("other inventory must not take the presenting slot: %+v", s)
	}
	c.Sponsors = append(c.Sponsors,
		Sponsor{ID: "fps", Name: "FPS Partner", Type: TypePresenting, Scope: "category", Categories: []string{"shooter"}, Enabled: true, Preview: true},
		Sponsor{ID: "cod", Name: "COD Partner", Type: TypePresenting, Scope: "game", Games: []string{"steam-1938090"}, Enabled: true, Preview: true})
	if s := c.Presenting("steam-1938090", []string{"shooter"}, now, true); s.ID != "cod" {
		t.Fatalf("game scope beats category and global: %s", s.ID)
	}
	if s := c.Presenting("steam-730", []string{"shooter"}, now, true); s.ID != "fps" {
		t.Fatalf("category beats global: %s", s.ID)
	}
	if s := c.Presenting("bnet-wow", []string{"mmo"}, now, true); s.ID != "partner" {
		t.Fatalf("global otherwise: %s", s.ID)
	}
}

func TestDates(t *testing.T) {
	s := Sponsor{Name: "X", Enabled: true, Start: "2026-12-10", End: "2026-12-31"}
	if s.Active(now, false) {
		t.Fatal("before start")
	}
	if !s.Active(now.AddDate(0, 0, 1), false) || !s.Active(time.Date(2026, 12, 31, 23, 0, 0, 0, time.Local), false) {
		t.Fatal("inside window (end inclusive)")
	}
	if s.Active(time.Date(2027, 1, 1, 0, 0, 1, 0, time.Local), false) {
		t.Fatal("after end")
	}
}
