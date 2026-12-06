// Package layout computes the overlay's display list — every rectangle,
// badge and line of text with its position — independent of any OS. The
// Windows painter (internal/overlay) and the SVG preview renderer
// (cmd/afked-preview) both draw this same list, so the design can be
// reviewed and tested on any machine.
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

// Theme maps the shared design tokens (design-tokens/tokens.json, master
// handoff §04) onto overlay roles. Change tokens there, not here.
var Theme = struct {
	PanelBg, PanelBorder, CardBg, CardHover, CardHighlight Color
	Accent, AccentHover, AccentSoft                        Color
	Text, Text2, Text3, Divider                            Color
	Success, Warning, Danger                               Color
	Radius, CardRadius, ButtonRadius, Pad, Gap             float64
	Font                                                   string
}{
	PanelBg:       TokCanvas,
	PanelBorder:   TokBorder,
	CardBg:        TokSurface,
	CardHover:     TokRaised,
	CardHighlight: Mix(TokAccent, TokSurface, 0.07),
	Accent:        TokAction, // filled CTA
	AccentHover:   Mix(0xFFFFFF, TokAction, 0.12),
	AccentSoft:    TokAccent, // links, highlights
	Text:          TokText,
	Text2:         TokMuted,
	Text3:         TokMuted,
	Divider:       TokBorder,
	Success:       TokSuccess,
	Warning:       TokWarning,
	Danger:        TokDanger,
	Radius:        TokRadiusPanel,
	CardRadius:    TokRadiusCard,
	ButtonRadius:  TokRadiusButton,
	Pad:           TokOverlayInset,
	Gap:           2 * TokSpaceBase,
	Font:          TokFontDesktop,
}

// BadgeColor is the category's badge text colour.
func BadgeColor(c sources.Category) Color {
	switch c {
	case sources.CatMaintenance:
		return TokCatMaintenance
	case sources.CatPatch:
		return TokCatPatch
	case sources.CatEvent:
		return TokCatEvent
	case sources.CatUpdate:
		return TokCatUpdate
	case sources.CatSale:
		return TokCatSale
	case sources.CatSponsored:
		return TokCatSponsored
	case sources.CatMeta:
		return TokCatPatch
	case sources.CatGuide, sources.CatVideo:
		return TokCatEvent
	default:
		return TokCatNews
	}
}

// Type roles, from the token type scale (master handoff §04).
var (
	FontWordmark = Font{Size: 18, Line: 24, Weight: 800}
	FontGame     = TokTypeOverlayTitle                   // 20/26
	FontHeadline = Font{Size: 14, Line: 20, Weight: 600} // body, semibold
	FontSubtitle = TokTypeBody                           // 14/20
	FontMeta     = TokTypeMeta                           // 12/16
	FontBadge    = TokTypeLabel                          // 11/16
	FontTitle    = TokTypeCardTitle                      // 15/21
	FontBody     = TokTypeBody                           // 14/20
	FontSmall    = TokTypeMeta                           // 12/16
	FontSmallB   = Font{Size: 12, Line: 16, Weight: 600}
	FontButton   = Font{Size: 15, Line: 21, Weight: 700}
	FontClose    = Font{Size: 20, Line: 26, Weight: 400}
)
