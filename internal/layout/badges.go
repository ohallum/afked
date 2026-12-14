package layout

import "strings"

// Achievement badges (The Tavern redesign §11): original glyphs, one per
// achievement, on a coloured medallion. Paths are absolute M/L/C/Z in a
// 24-unit box (what both renderers draw).

var badgeGlyphs = map[string]string{
	"bag":       "M8 3 L16 3 L14 7 C19 9 21 14 20 18 C19 21 16 22 12 22 C8 22 5 21 4 18 C3 14 5 9 10 7 Z",
	"trophy":    "M6 3 L18 3 L18 8 C18 12 15 14 13 14.6 L13 17 L16 17 L16 20 L8 20 L8 17 L11 17 L11 14.6 C9 14 6 12 6 8 Z M3 4 L6 4 L6 6 L4.5 6 C4.5 8 5 9.5 6.5 10.5 L6 12 C3.5 10.6 3 8 3 4 Z M21 4 L18 4 L18 6 L19.5 6 C19.5 8 19 9.5 17.5 10.5 L18 12 C20.5 10.6 21 8 21 4 Z",
	"crown":     "M3 18 L4 7 L8.5 11 L12 4 L15.5 11 L20 7 L21 18 Z M3 19.5 L21 19.5 L21 21.5 L3 21.5 Z",
	"flame":     "M12 2 C14 6 18 8 18 14 C18 18.5 15 22 12 22 C9 22 6 18.5 6 14 C6 11 8 9 9 7 C9.5 9 10.5 10 11.5 10 C11 7 11 4 12 2 Z",
	"skull":     "M12 3 C17 3 20 6.5 20 11 C20 13.5 19 15 17 16 L17 20 L14.5 20 L14.5 18 L13 18 L13 20 L11 20 L11 18 L9.5 18 L9.5 20 L7 20 L7 16 C5 15 4 13.5 4 11 C4 6.5 7 3 12 3 Z",
	"sword":     "M17 3 L21 3 L21 7 L11 17 L13 19 L11.5 20.5 L9.5 18.5 L6 22 L2 22 L2 18 L5.5 14.5 L3.5 12.5 L5 11 L7 13 Z",
	"shield":    "M12 2 L20 5 L20 11 C20 16 16.5 20 12 22 C7.5 20 4 16 4 11 L4 5 Z",
	"star":      "M12 2 L14.9 8.3 L21.5 9 L16.5 13.5 L18 20 L12 16.6 L6 20 L7.5 13.5 L2.5 9 L9.1 8.3 Z",
	"gem":       "M7 4 L17 4 L21 9 L12 21 L3 9 Z",
	"potion":    "M10 2 L14 2 L14 7 C18 8.5 20 11.5 20 15 C20 19 16.5 22 12 22 C7.5 22 4 19 4 15 C4 11.5 6 8.5 10 7 Z",
	"note":      "M9 18 C9 20 7.5 21 6 21 C4.5 21 3.5 20 3.5 18.8 C3.5 17.4 5 16.5 6.5 16.5 C7.1 16.5 7.6 16.6 8 16.8 L8 4 L20 2 L20 15 C20 17 18.5 18 17 18 C15.5 18 14.5 17 14.5 15.8 C14.5 14.4 16 13.5 17.5 13.5 C18.1 13.5 18.6 13.6 19 13.8 L19 6 L9 7.6 Z",
	"book":      "M3 5 C6 4 9 4.5 11.5 6 L11.5 20 C9 18.5 6 18 3 19 Z M12.5 6 C15 4.5 18 4 21 5 L21 19 C18 18 15 18.5 12.5 20 Z",
	"hourglass": "M6 2 L18 2 L18 4 C18 8 14 10 13.5 12 C14 14 18 16 18 20 L18 22 L6 22 L6 20 C6 16 10 14 10.5 12 C10 10 6 8 6 4 Z",
	"leaf":      "M5 21 C5 11 11 4 21 3 C20 13 13 19 5 21 Z",
	"egg":       "M12 2 C16 2 19 9 19 14 C19 19 16 22 12 22 C8 22 5 19 5 14 C5 9 8 2 12 2 Z",
	"heart":     "M12 21 C7 17 2 13.5 2 8.5 C2 5.5 4.3 3 7.2 3 C9.2 3 11 4.2 12 6 C13 4.2 14.8 3 16.8 3 C19.7 3 22 5.5 22 8.5 C22 13.5 17 17 12 21 Z",
	"chevrons":  "M4 8 L12 4 L20 8 L20 11 L12 7 L4 11 Z M4 14 L12 10 L20 14 L20 17 L12 13 L4 17 Z",
	"target":    "M12 2 C17.5 2 22 6.5 22 12 C22 17.5 17.5 22 12 22 C6.5 22 2 17.5 2 12 C2 6.5 6.5 2 12 2 Z M12 6 C8.7 6 6 8.7 6 12 C6 15.3 8.7 18 12 18 C15.3 18 18 15.3 18 12 C18 8.7 15.3 6 12 6 Z M12 9 C13.7 9 15 10.3 15 12 C15 13.7 13.7 15 12 15 C10.3 15 9 13.7 9 12 C9 10.3 10.3 9 12 9 Z",
	"crosshair": "M11 2 L13 2 L13 8 L11 8 Z M11 16 L13 16 L13 22 L11 22 Z M2 11 L8 11 L8 13 L2 13 Z M16 11 L22 11 L22 13 L16 13 Z M12 10 C13.1 10 14 10.9 14 12 C14 13.1 13.1 14 12 14 C10.9 14 10 13.1 10 12 C10 10.9 10.9 10 12 10 Z",
	"coin":      "M12 3 C17 3 21 7 21 12 C21 17 17 21 12 21 C7 21 3 17 3 12 C3 7 7 3 12 3 Z",
	"moon":      "M15 3 C10 4 7 8 7 12.5 C7 17.5 11 21 16 21 C17.5 21 19 20.6 20 20 C14 20 10 16 10 11.5 C10 8 12 5 15 3 Z",
	"tankard":   "M5 6 L15 6 L15 21 L5 21 Z M15 9 L18 9 C19.7 9 21 10.3 21 12 L21 14 C21 15.7 19.7 17 18 17 L15 17 L15 15 L18 15 C18.6 15 19 14.6 19 14 L19 12 C19 11.4 18.6 11 18 11 L15 11 Z M4 3 C5 2 7 2 8 3 C9 2 11 2 12 3 C13 2 15.5 2 16 4 L16 6 L4 6 Z",
}

// badgeFor: an achievement's glyph and colour.
func badgeFor(id string) (string, Color) {
	id = strings.TrimPrefix(strings.TrimPrefix(id, "ach:"), "arcade-")
	exact := map[string]string{
		"first-wipe": "skull", "floor-tank": "shield", "first-kill": "sword", "dancing-queen": "note",
		"whelp-wrangler": "egg", "potion-goblin": "potion", "full-clear": "trophy", "heroic-raider": "chevrons",
		"mythic-raider": "chevrons", "healer-optional": "heart", "immortal-raider": "shield", "certified-raid-sweat": "flame",
		"go-touch-grass": "leaf", "raid-god": "crown", "ascended": "star", "no-life": "moon", "legendary-loot": "gem",
		"collector": "gem", "geared-up": "sword", "not-terrible": "target", "locked-in": "target", "laser-beam": "crosshair",
		"built-different": "star", "not-aim-assist": "crosshair", "bag-enjoyer": "bag", "vendor-trash": "coin",
		"purple-addiction": "gem", "legendary-problem": "gem", "certified-loot-goblin": "crown", "queue-warrior": "hourglass",
		"loading-screen-legend": "hourglass", "professionally-afk": "moon", "hardcore-casual": "trophy",
	}
	g := exact[id]
	if g == "" {
		switch {
		case strings.Contains(id, "lore") || strings.Contains(id, "scholar") || strings.Contains(id, "sage"):
			g = "book"
		case strings.Contains(id, "tavern") || strings.Contains(id, "regular"):
			g = "tankard"
		default:
			g = "star"
		}
	}
	// A colour per achievement, from a small palette, so badges that share
	// a glyph still look different.
	pal := []Color{0xE8BD58, 0xA78BFA, 0x42C99A, 0xF0835A, 0x5AB0F0, 0xE86AA8, 0xC9D45A}
	h := 0
	for _, r := range id {
		h = h*31 + int(r)
	}
	if h < 0 {
		h = -h
	}
	return g, pal[h%len(pal)]
}

// AchievementBadge: the medallion centred at cx, cy, size across.
func AchievementBadge(id string, cx, cy, size float64) []Op {
	g, c := badgeFor(id)
	r := size / 2
	ops := []Op{
		{Kind: OpRoundRect, X: cx - r, Y: cy - r, W: size, H: size, Radius: r, Fill: Mix(c, 0x191925, 0.22), Border: Mix(c, 0x191925, 0.75), HasBorder: true},
	}
	gs := size * 0.56
	ops = append(ops, Op{Kind: OpPath, X: cx - gs/2, Y: cy - gs/2, W: gs / 24, Text: badgeGlyphs[g], Fill: c})
	return ops
}
