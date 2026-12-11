package layout

import (
	"afked/internal/brand"
	"math"
	"time"

	"afked/internal/briefing"
)

// SettingRow is one line of the in-overlay Settings page. Rows come from
// the app (the same command handlers as the tray menu), so the page and the
// tray never disagree.
type SettingRow struct {
	Group   string
	Label   string
	Desc    string
	Note    string // e.g. "Alt+Shift+A is taken by another app — using Ctrl+Shift+A"
	Toggle  bool   // on/off switch (Cmd toggles)
	On      bool
	Cmd     int // command for a toggle or a single action ("Open data folder")
	Choices []SettingChoice
	// Disabled: shown greyed out with its saved value, not clickable
	// (e.g. the notification sound while notifications are off).
	Disabled bool
}

// SettingChoice is one option of a multiple-choice row.
type SettingChoice struct {
	Label string
	Cmd   int
	On    bool
}

// buildSettings renders the Settings page (drawer › Settings, header gear).
func buildSettings(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	_ = now
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 16
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Settings", Font: Font{Size: 22, Line: 28, Weight: 700}, Color: T.Text})
	y += 30
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: "Saved on this PC. Your games are never touched.", Font: FontSmall, Color: T.Text2})
	headerH := y + 28
	cy := 4.0
	// Founder (2026-12-10): "make it more streamlined, seems a little
	// busy". Groups in a fixed order, each group one card with thin
	// dividers between its rows; Advanced (rare, destructive) collapsed.
	order := []string{"General", "Notifications", "Briefings", "Appearance", "Privacy & data", "Advanced"}
	byGroup := map[string][]SettingRow{}
	for _, r := range st.Settings {
		if byGroup[r.Group] == nil {
			found := false
			for _, g := range order {
				found = found || g == r.Group
			}
			if !found {
				order = append(order[:len(order)-1], r.Group, "Advanced")
			}
		}
		byGroup[r.Group] = append(byGroup[r.Group], r)
	}
	rowH := func(r SettingRow) (float64, []string, []string, []string) {
		textW := inner - 32
		if r.Toggle {
			textW -= 56
		}
		lines := Wrap(m, r.Label, FontSmallB, textW, 2)
		desc := Wrap(m, r.Desc, FontSmall, textW, 2)
		note := Wrap(m, r.Note, FontSmall, textW, 2)
		h := 14 + float64(len(lines))*lineH(FontSmallB) + float64(len(desc)+len(note))*lineH(FontSmall) + 14
		if len(r.Choices) > 0 {
			h += chipRows(m, r.Choices, inner-32)*36 + 2
		}
		return h, lines, desc, note
	}
	for _, g := range order {
		rows := byGroup[g]
		if len(rows) == 0 {
			continue
		}
		open := g != "Advanced" || st.SettingsAdvanced
		hd := g
		if g == "Advanced" {
			hd = "Advanced ›"
			if open {
				hd = "Advanced ⌄"
			}
		}
		L.Content = append(L.Content, Op{Kind: OpText, X: pad + 2, Y: cy + 6, Text: hd, Font: FontSmallB, Color: T.Text2})
		if g == "Advanced" {
			hw := m.Width(hd, FontSmallB) + 16
			L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: hw, H: 28, Action: ActSettingsAdvanced, InContent: true, Key: true, Tip: map[bool]string{true: "Hide advanced settings", false: "Show advanced settings"}[open]})
		}
		cy += 30
		if !open {
			continue
		}
		total := 0.0
		for _, r := range rows {
			h, _, _, _ := rowH(r)
			total += h
		}
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: total, Radius: T.CardRadius, Fill: T.CardBg})
		for k, r := range rows {
			h, lines, desc, note := rowH(r)
			if k > 0 {
				L.Content = append(L.Content, Op{Kind: OpLine, X: pad + 16, Y: cy, W: inner - 32, H: 1, Fill: T.Divider})
			}
			if st.Hover.Action == ActCommand && st.Hover.Index == r.Cmd && r.Cmd != 0 && len(r.Choices) == 0 {
				L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad + 2, Y: cy + 2, W: inner - 4, H: h - 4, Radius: T.CardRadius - 2, Fill: T.CardHover})
			}
			ty := cy + 14
			for _, ln := range lines {
				L.Content = append(L.Content, Op{Kind: OpText, X: pad + 16, Y: ty, Text: ln, Font: FontSmallB, Color: T.Text})
				ty += lineH(FontSmallB)
			}
			for _, ln := range desc {
				L.Content = append(L.Content, Op{Kind: OpText, X: pad + 16, Y: ty, Text: ln, Font: FontSmall, Color: T.Text2})
				ty += lineH(FontSmall)
			}
			for _, ln := range note {
				L.Content = append(L.Content, Op{Kind: OpText, X: pad + 16, Y: ty, Text: ln, Font: FontSmall, Color: T.Warning})
				ty += lineH(FontSmall)
			}
			if r.Toggle {
				sx, sy := pad+inner-16-44, cy+(h-24)/2
				bg, knob := T.Divider, T.Text2
				kx := sx + 3
				if r.On {
					bg, knob, kx = actionPurple, 0xFFFFFF, sx+44-21
				}
				if r.Disabled {
					bg, knob = Mix(bg, T.CardBg, 0.6), Mix(knob, T.CardBg, 0.5)
				}
				L.Content = append(L.Content,
					Op{Kind: OpRoundRect, X: sx, Y: sy, W: 44, H: 24, Radius: 12, Fill: bg},
					Op{Kind: OpRoundRect, X: kx, Y: sy + 3, W: 18, H: 18, Radius: 9, Fill: knob})
			} else if r.Cmd != 0 && len(r.Choices) == 0 {
				L.Content = append(L.Content, Op{Kind: OpText, X: pad + inner - 26, Y: cy + (h-lineH(FontBody))/2, Text: "›", Font: FontBody, Color: T.Text2})
			}
			if r.Cmd != 0 && len(r.Choices) == 0 && !r.Disabled {
				L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: inner, H: h, Action: ActCommand, Index: r.Cmd, InContent: true})
			}
			if len(r.Choices) > 0 {
				cx, cyy := pad+16, ty+6
				for _, c := range r.Choices {
					cw := m.Width(c.Label, FontSmallB) + 24
					if cx+cw > pad+inner-16 {
						cx, cyy = pad+16, cyy+36
					}
					f, col := T.PanelBg, T.Text2
					switch {
					case c.On:
						f, col = actionPurple, 0xFFFFFF
					case st.Hover.Action == ActCommand && st.Hover.Index == c.Cmd:
						f, col = T.CardHover, T.Text
					}
					L.Content = append(L.Content, Op{Kind: OpRoundRect, X: cx, Y: cyy, W: cw, H: 30, Radius: 8, Fill: f},
						Op{Kind: OpText, X: cx + 12, Y: cyy + (30-lineH(FontSmallB))/2, Text: c.Label, Font: FontSmallB, Color: col})
					L.Hits = append(L.Hits, Hit{X: cx, Y: cyy, W: cw, H: 30, Action: ActCommand, Index: c.Cmd, InContent: true})
					cx += cw + 8
				}
			}
			cy += h
		}
		cy += 18
	}
	if len(st.Settings) == 0 {
		for _, ln := range Wrap(m, "Settings are available from the AFKed icon in the notification area.", FontSmall, inner, 3) {
			L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy + 8, Text: ln, Font: FontSmall, Color: T.Text2})
			cy += lineH(FontSmall)
		}
		cy += 24
	}
	// App information: the company tagline, quietly at the end.
	cy += 10
	L.Content = append(L.Content, Op{Kind: OpText, X: pad, Y: cy, Text: brand.Name + ". " + brand.Slogan, Font: FontSmallB, Color: T.Text2},
		Op{Kind: OpText, X: pad, Y: cy + lineH(FontSmallB) + 2, Text: brand.Tagline, Font: FontSmall, Color: TokBrandAfkPurple})
	cy += lineH(FontSmallB) + lineH(FontSmall) + 8
	L.ContentH = cy + 12
	total := math.Min(maxH, headerH+L.ContentH+8)
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	if L.MaxScroll > 0 && L.ViewH > 0 {
		L.BarH = maxf(24, L.ViewH*L.ViewH/L.ContentH)
		L.ScrollbarY = L.ViewY + (L.ViewH-L.BarH)*(clamp(st.Scroll, 0, L.MaxScroll)/L.MaxScroll)
		L.ScrollbarX = width - 7
	}
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	_ = b
	return L
}

func chipRows(m Measurer, cs []SettingChoice, w float64) float64 {
	rows, x := 1.0, 0.0
	for _, c := range cs {
		cw := m.Width(c.Label, FontSmallB) + 24
		if x+cw > w && x > 0 {
			rows++
			x = 0
		}
		x += cw + 8
	}
	return rows
}
