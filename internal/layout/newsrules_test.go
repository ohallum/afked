package layout

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"afked/internal/sources"
	"afked/internal/store"
)

// TestNewsRulesEverySurface (audit 2026-12-14 rules 4, 5 and 9; P0-5,
// P1-9): patch notes from several games, as the audit found them, render
// on every tab with no "Buffed:"/"Nerfed:" prefix, no chapter timestamps,
// no source typos, and no balance line that names nothing; the catch-up
// carries the numbers What's New has.
func TestNewsRulesEverySurface(t *testing.T) {
	cases := []struct {
		key, name string
		items     []sources.Item
		want      []string // in the catch-up
		never     []string // on any tab
	}{
		{"riot-lol", "League of Legends", []sources.Item{
			item("lol", "League of Legends Patch 26.24 Notes", "League of Legends", sources.CatPatch, 5*24*time.Hour,
				"Patch 26.24 balance changes.",
				"Akshan: Damage increased from 8 to 12", "Kai'Sa: Damage reduced from 40 to 35", "Wall Damage reduced from 140 to 120", "Maximum Damage reduced from 220 to 200")},
			[]string{"Akshan", "→ 12"}, []string{"Wall Damage 140", "Maximum Damage 220"}},
		{"steam-1172470", "Apex Legends", []sources.Item{
			item("apex", "Apex Legends Mid-Season Patch Notes", "Apex Legends", sources.CatPatch, 2*24*time.Hour,
				"Balance updates.",
				"Wingman: Damage increased from 45 to 50", "Time to deploy and enter Crpyto's drone increased from 0.3s to 0.6s", "fog density reduced from 2 to 1")},
			[]string{"Wingman"}, []string{"Crpyto"}},
		{"steam-2507950", "Delta Force", []sources.Item{
			item("df", "Delta Force Patch Notes: Season Update", "Delta Force", sources.CatPatch, 3*24*time.Hour,
				"Vehicle and weapon balance.",
				"The vehicle's Secondary Weapon damage increased from 100 to 120", "M4A1: Recoil reduced from 10 to 8", "Deep Space Chrome Barrel: Damage reduced from 30 to 25")},
			[]string{"M4A1"}, []string{"The vehicle's Secondary Weapon damage"}},
		{"bnet-overwatch2", "Overwatch 2", []sources.Item{
			{ID: "ow", Title: "Overwatch - EVERY HUDSON ABILITY | Full Breakdown Guide & Tips", URL: "https://www.youtube.com/watch?v=x", Source: "Creator", Kind: "video", Role: "creator", Category: sources.CatGuide,
				Published: catchNow.Add(-24 * time.Hour), Views: 50000, Highlights: []string{"6:52 STORM PROTECTION [Minor Perk 1]", "7:03 WIRETAP [Minor Perk 2]", "7:51 KNOCKOUT [Major Perk 2]"}}},
			nil, []string{"7:03", "6:52", "7:51"}},
	}
	reTime := regexp.MustCompile(`(^|\s|•)\d{1,2}:\d{2}\s+[A-Z]`)
	for _, c := range cases {
		b := intelBrief(t, c.key, c.name, store.IntelPrefs{}, c.items...)
		var all strings.Builder
		for _, tab := range GameTabs(b) {
			all.WriteString(texts(Build(b, UIState{Tab: tab.ID}, ApproxMeasurer{}, 560, 1e5, catchNow)))
		}
		tx := all.String()
		for _, bad := range append([]string{"Buffed:", "Nerfed:"}, c.never...) {
			if strings.Contains(tx, bad) {
				t.Errorf("%s shows %q", c.name, bad)
			}
		}
		if reTime.MatchString(tx) {
			t.Errorf("%s shows a chapter timestamp: %q", c.name, reTime.FindString(tx))
		}
		cu := texts(Build(b, UIState{}, ApproxMeasurer{}, 560, 1e5, catchNow))
		for _, w := range c.want {
			if !strings.Contains(cu, w) {
				t.Errorf("%s catch-up lacks %q:\n%s", c.name, w, cu)
			}
		}
	}
}
