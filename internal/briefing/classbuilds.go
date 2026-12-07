package briefing

import (
	"encoding/json"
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
	Specs     []ClassBuild `json:"specs"`
}

// ClassBuild is one class/spec's most common build and gear.
type ClassBuild struct {
	Class    string     `json:"class"`
	Spec     string     `json:"spec"`
	Role     string     `json:"role"`
	Sample   int        `json:"sample"`
	Share    float64    `json:"share"`
	Points   int        `json:"points"`
	TopLog   string     `json:"topLog"`
	Gear     []SlotPick `json:"gear"`
	Enchants []SlotPick `json:"enchants"`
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
