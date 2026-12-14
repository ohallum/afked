package layout

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// ApproxMeasurer estimates Segoe UI text widths from per-character advance
// factors. It is used for previews and tests on machines without Windows
// fonts; on Windows the real GDI measurer is used.
type ApproxMeasurer struct{}

func runeFactor(r rune) float64 {
	switch {
	case strings.ContainsRune("il.,:;'|!", r):
		return 0.26
	case strings.ContainsRune("fjtrI() []{}\"-", r):
		return 0.36
	case r == ' ':
		return 0.27
	case strings.ContainsRune("mwMW", r):
		return 0.86
	case r >= 'A' && r <= 'Z':
		return 0.64
	case r >= '0' && r <= '9':
		return 0.55
	case r == '×' || r == '→' || r == '…':
		return 0.8
	default:
		return 0.52
	}
}

// Width implements Measurer.
func (ApproxMeasurer) Width(s string, f Font) float64 {
	w := 0.0
	n := 0
	for _, r := range s {
		w += runeFactor(r)
		n++
	}
	bold := 1.0
	// Rasterised previews have only DejaVu Sans Bold for 600 and 700,
	// about 11% wider than regular (the CI captures showed tab badges
	// touching their labels at the old 1.03 / 1.06).
	if f.Weight >= 600 {
		bold = 1.11
	}
	// 1.14 calibrates to DejaVu Sans, the fallback font used when previews
	// are rasterised on Linux; it errs wide, so wrapping is conservative.
	return w*f.Size*bold*1.14 + float64(n)*f.Tracking
}

func hex(c Color) string { return fmt.Sprintf("#%06X", uint32(c)) }

// SVG renders a layout as a standalone SVG document (for previews, docs and
// visual regression checks). scroll is the content scroll offset.
func (L Layout) SVG(scroll float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f" font-family="'Segoe UI', Inter, 'DejaVu Sans', sans-serif">`, L.W, L.H, L.W, L.H)
	fmt.Fprintf(&b, `<defs><clipPath id="view"><rect x="0" y="%.1f" width="%.1f" height="%.1f"/></clipPath></defs>`, L.ViewY, L.W, L.ViewH)
	imgN := 0
	emit := func(op Op, dy float64) {
		switch op.Kind {
		case OpRoundRect:
			stroke := ""
			if op.HasBorder {
				stroke = fmt.Sprintf(` stroke="%s" stroke-width="1"`, hex(op.Border))
			}
			if op.Alpha > 0 && op.Alpha < 1 {
				stroke += fmt.Sprintf(` fill-opacity="%.2f"`, op.Alpha)
			}
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="%s"%s/>`, op.X+0.5, op.Y+dy+0.5, op.W-1, op.H-1, op.Radius, hex(op.Fill), stroke)
		case OpImage:
			imgN++
			id := fmt.Sprintf("im%d", imgN)
			fmt.Fprintf(&b, `<clipPath id="%s"><rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f"/></clipPath>`, id, op.X, op.Y+dy, op.W, op.H, op.Radius)
			uri := svgImage(op.Text)
			if op.Plate {
				// A site icon: nothing until it's cached (the letter shows),
				// then a light plate under it, as on Windows.
				if uri == "" {
					return
				}
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="%s"/>`, op.X-op.PlatePad, op.Y+dy-op.PlatePad, op.W+2*op.PlatePad, op.H+2*op.PlatePad, op.Radius, hex(op.Fill))
			}
			if uri != "" {
				par := "xMidYMid slice"
				if op.Contain {
					par = "xMinYMid meet"
					if op.Center {
						par = "xMidYMid meet"
					}
				}
				fmt.Fprintf(&b, `<image clip-path="url(#%s)" x="%.1f" y="%.1f" width="%.1f" height="%.1f" preserveAspectRatio="%s" href="%s"/>`, id, op.X, op.Y+dy, op.W, op.H, par, uri)
			} else {
				fmt.Fprintf(&b, `<rect clip-path="url(#%s)" x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#3a3550"/>`, id, op.X, op.Y+dy, op.W, op.H)
			}
		case OpStroke:
			var pts []string
			for i := 0; i+1 < len(op.Pts); i += 2 {
				pts = append(pts, fmt.Sprintf("%.1f,%.1f", op.X+op.Pts[i], op.Y+op.Pts[i+1]+dy))
			}
			a := op.Alpha
			if a <= 0 {
				a = 1
			}
			fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-opacity="%.2f" stroke-width="%.1f" stroke-linecap="round" stroke-linejoin="round"/>`, strings.Join(pts, " "), hex(op.Color), a, op.W)
		case OpPath:
			op2 := ""
			if op.Alpha > 0 && op.Alpha < 1 {
				op2 = fmt.Sprintf(` fill-opacity="%.2f"`, op.Alpha)
			}
			fmt.Fprintf(&b, `<path transform="translate(%.2f %.2f) scale(%.4f)" fill="%s"%s d="%s"/>`, op.X, op.Y+dy, op.W, hex(op.Fill), op2, op.Text)
		case OpCheck:
			fmt.Fprintf(&b, `<polyline points="%.1f,%.1f %.1f,%.1f %.1f,%.1f" fill="none" stroke="%s" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>`,
				op.X, op.Y+dy+op.H*0.55, op.X+op.W*0.38, op.Y+dy+op.H, op.X+op.W, op.Y+dy, hex(op.Color))
		case OpLine:
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`, op.X, op.Y+dy, op.W, math.Max(1, op.H), hex(op.Fill)) // vertical dividers use H, like the Windows renderer
		case OpText:
			ls := ""
			if op.Font.Tracking > 0 {
				ls = fmt.Sprintf(` letter-spacing="%.1f"`, op.Font.Tracking)
			}
			// SVG text is baseline-anchored; layout is top-anchored.
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="%.1f" font-weight="%d" fill="%s"%s>%s</text>`,
				op.X, op.Y+dy+op.Font.Size*1.02, op.Font.Size, op.Font.Weight, hex(op.Color), ls, html.EscapeString(op.Text))
		}
	}
	for _, op := range L.Panel {
		emit(op, 0)
	}
	for _, op := range L.Header {
		emit(op, 0)
	}
	b.WriteString(`<g clip-path="url(#view)">`)
	for _, op := range L.Content {
		emit(op, L.ViewY-scroll)
	}
	b.WriteString(`</g>`)
	if L.BarH > 0 {
		bar := "#4A4A5E"
		if L.Light {
			bar = "#B4B4C4"
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="3" height="%.1f" rx="1.5" fill="%s"/>`, L.ScrollbarX, L.ScrollbarY, L.BarH, bar)
	}
	for _, op := range L.Footer {
		emit(op, 0)
	}
	for _, op := range L.Top {
		emit(op, 0)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// SVGImage resolves an image URL to a data: URI for SVG previews (nil or ""
// draws a placeholder).
var SVGImage func(url string) string

func svgImage(u string) string {
	if SVGImage == nil {
		return ""
	}
	return SVGImage(u)
}
