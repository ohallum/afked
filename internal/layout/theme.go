// Package layout computes the overlay's display list — every rectangle,
// badge and line of text with its position — independent of any OS. The
// Windows painter (internal/overlay) and the SVG preview renderer
// (cmd/afked-preview) both draw this same list, so the design can be reviewed
// and tested on any machine.
package layout

import "afked/internal/sources"

// Color is 0xRRGGBB.
type Color uint32

// RGB splits a color.
func (c Color) RGB() (r, g, b uint8) { return uint8(c >> 16), uint8(c >> 8), uint8(c) }

// Mix blends c over bg with alpha a (0..1). Used for tinted badge fills so
// no per-pixel alpha is needed when painting.
func Mix(c, bg Color, a float64) Color {
	r1, g1, b1 := c.RGB()
	r2, g2, b2 := bg.RGB()
	m := func(x, y uint8) uint32 { return uint32(float64(x)*a + float64(y)*(1-a) + 0.5) }
	return Color(m(r1, r2)<<16 | m(g1, g2)<<8 | m(b1, b2))
}

// Theme: premium dark with restrained electric-purple accents
// (docs/spec/brand-afked.md §9). Provisional until the approved overlay reference from
// the master handoff is supplied; all values live here so a re-skin is a
// one-file change.
var Theme = struct {
	PanelBg, PanelBorder, CardBg, CardHover, CardHighlight Color
	Accent, AccentHover, AccentSoft                        Color
	Text, Text2, Text3, Divider                            Color
	Radius, CardRadius, Pad, Gap                           float64
	Font                                                   string
}{
	PanelBg:       0x0D0D12,
	PanelBorder:   0x2A2440,
	CardBg:        0x16161F,
	CardHover:     0x1D1C29,
	CardHighlight: 0x1A1630,
	Accent:        0x8B5CF6,
	AccentHover:   0x9D74F8,
	AccentSoft:    0xB79CFF,
	Text:          0xF4F4F8,
	Text2:         0xA6A6B4,
	Text3:         0x6E6E7E,
	Divider:       0x222230,
	Radius:        16,
	CardRadius:    10,
	Pad:           16,
	Gap:           10,
	Font:          "Segoe UI",
}

// BadgeColor is the category's badge text colour.
func BadgeColor(c sources.Category) Color {
	switch c {
	case sources.CatMaintenance:
		return 0xF5B544
	case sources.CatPatch:
		return 0xB79CFF
	case sources.CatEvent:
		return 0x3DD6E8
	case sources.CatUpdate:
		return 0x6EA8FF
	case sources.CatSale:
		return 0x45D19A
	case sources.CatSponsored:
		return 0xD2B46A
	default:
		return 0xA6A6B4
	}
}

// Font sizes/weights (logical px at 100% scale).
var (
	FontWordmark = Font{Size: 17, Weight: 700}
	FontGame     = Font{Size: 21, Weight: 700}
	FontHeadline = Font{Size: 13, Weight: 600}
	FontSubtitle = Font{Size: 13.5, Weight: 400}
	FontMeta     = Font{Size: 12, Weight: 400}
	FontBadge    = Font{Size: 10, Weight: 700, Tracking: 0.6}
	FontTitle    = Font{Size: 14.5, Weight: 600}
	FontBody     = Font{Size: 12.5, Weight: 400}
	FontSmall    = Font{Size: 11.5, Weight: 400}
	FontSmallB   = Font{Size: 11.5, Weight: 600}
	FontButton   = Font{Size: 14, Weight: 700}
	FontClose    = Font{Size: 18, Weight: 400}
)
