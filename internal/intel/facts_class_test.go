package intel

import (
	"testing"

	"afked/internal/sources"
)

// Intelligence upgrade §14 / acceptance: visual improvements are never
// gameplay buffs; fixes are fixes; performance, QoL and content separate.
func TestUpdateClassification(t *testing.T) {
	cases := map[string]string{
		"Improved lighting and textures on Harbor":             "visual",
		"Fixed an issue where damage was reduced":              "fix",
		"Improved performance on low-end GPUs":                 "performance",
		"Added an option to hide the minimap":                  "qol",
		"Added a new map: Dunes":                               "content",
		"Warden shield health increased from 400 to 500":       "buff",
		"Sniper rifle headshot damage reduced from 180 to 150": "nerf",
		"Improved weapon skin visuals":                         "visual",
	}
	for h, want := range cases {
		f := extractFactsN([]sources.Item{{Highlights: []string{h}}}, 5)
		if len(f) != 1 || f[0].Kind != want {
			t.Errorf("%q: got %+v want %s", h, f, want)
		}
	}
}
