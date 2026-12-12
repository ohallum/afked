package briefing

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ClassBuilds: the most common builds per class/spec among top players of
// one exact game edition (Warcraft Logs via AFKed's weekly job; published
// as afked.ai/data/wow-builds.json). Statistical evidence: sample sizes and
// shares are shown; nothing is ranked by opinion.
type ClassBuilds struct {
	Edition   string       `json:"edition"`
	Source    string       `json:"source"`
	SourceURL string       `json:"sourceUrl"`
	Window    string       `json:"window"`
	Generated time.Time    `json:"generated"`
	Fights    int          `json:"fights"`
	Players   int          `json:"players,omitempty"`
	Specs     []ClassBuild `json:"specs"`
	// Thin: specs seen in logs with too few players for a build yet.
	Thin []ThinSpec `json:"thin,omitempty"`
}

// ThinSpec is a spec logged by fewer players than the publishing minimum.
type ThinSpec struct {
	Class  string `json:"class"`
	Spec   string `json:"spec"`
	Sample int    `json:"sample"`
}

// MinClassSample mirrors the weekly job: players needed before a build is published.
const MinClassSample = 8

// ClassicClasses are the classes of WoW Classic-era editions (Forever).
var ClassicClasses = []string{"Druid", "Hunter", "Mage", "Paladin", "Priest", "Rogue", "Shaman", "Warlock", "Warrior"}

// Missing returns what to tell the player about classes without a build:
// thin specs ("Frost Mage (5)") and classes with no logged players at all.
func (cb *ClassBuilds) Missing() (thin, none []string) {
	seen := map[string]bool{}
	for _, s := range cb.Specs {
		seen[s.Class] = true
	}
	for _, t := range cb.Thin {
		seen[t.Class] = true
		thin = append(thin, fmt.Sprintf("%s %s (%d)", t.Spec, t.Class, t.Sample))
	}
	for _, c := range ClassicClasses {
		if !seen[c] {
			none = append(none, c)
		}
	}
	return thin, none
}

// ClassBuild is one class/spec's most common build and gear.
type ClassBuild struct {
	Class  string  `json:"class"`
	Spec   string  `json:"spec"`
	Role   string  `json:"role"`
	Sample int     `json:"sample"`
	Share  float64 `json:"share"`
	Points int     `json:"points"`
	TopLog string  `json:"topLog"`
	// Talents: the build's talents as Blizzard numbers them (talent ID →
	// rank), for the talent calculator's comparison.
	Talents  []TalentPick `json:"talents,omitempty"`
	Gear     []SlotPick   `json:"gear"`
	Enchants []SlotPick   `json:"enchants"`
}

// SlotPick: the most used item or enchant in a slot, with its share.
type SlotPick struct {
	Slot  string  `json:"slot"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
}

// ClassBuildsFor picks an exact edition's builds from the published file
// (keyed by catalog key, e.g. "bnet-wow@forever"). No fallback to another
// edition: Forever never shows Retail builds (§05).
func ClassBuildsFor(file []byte, key string) *ClassBuilds {
	// Warcraft Logs data belongs to World of Warcraft only (founder).
	if len(file) == 0 || !strings.HasPrefix(key, "bnet-wow") {
		return nil
	}
	var all map[string]ClassBuilds
	if json.Unmarshal(file, &all) != nil {
		return nil
	}
	cb, ok := all[key]
	if !ok || len(cb.Specs) == 0 {
		return nil
	}
	return &cb
}

// BrandLogoFor picks a game's official logo from afked.ai/brand/index.json
// (exact key only: an edition never borrows another edition's logo).
func BrandLogoFor(index []byte, key string) string {
	if len(index) == 0 {
		return ""
	}
	var m map[string]struct {
		File string `json:"file"`
	}
	if json.Unmarshal(index, &m) != nil {
		return ""
	}
	if e, ok := m[key]; ok && strings.HasPrefix(e.File, "/brand/") {
		return "https://afked.ai" + e.File
	}
	return ""
}

// TalentPick is one talent of a published build.
type TalentPick struct {
	ID   int `json:"id"`
	Rank int `json:"rank"`
}
