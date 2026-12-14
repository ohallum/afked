package layout

import (
	"fmt"

	"afked/internal/buildlab"
)

// labGear: WoW Forever gear progression. Class and spec, then Pre-raid
// BiS / BiS / PvP BiS; each slot's most-worn item with how many of the
// players wear it, linked to Wowhead. Honest when a list doesn't exist.
func labGear(m Measurer, s *LabState, st UIState, pad, y, w float64) ([]Op, []Hit, float64) {
	T := Theme
	var O []Op
	var H []Hit
	c := s.Draft.Config
	chip := func(x, y float64, label, cmd string, sel bool) float64 {
		tw := m.Width(label, FontSmall) + 20
		fill, col := Mix(0xFFFFFF, T.CardBg, 0.04), T.Text2
		if sel {
			fill, col = Mix(TokBrandAfkPurple, T.CardBg, 0.45), T.Text
		}
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: tw, H: 26, Radius: 13, Fill: fill, Border: T.Divider, HasBorder: !sel},
			Op{Kind: OpText, X: x + 10, Y: y + (26-lineH(FontSmall))/2, Text: label, Font: FontSmall, Color: col})
		H = append(H, Hit{X: x, Y: y, W: tw, H: 26, Action: ActLab, URL: cmd, Key: true, Tip: label})
		return tw
	}
	row := func(items [][2]string, sel func(string) bool) {
		x := pad
		for _, it := range items {
			tw := m.Width(it[0], FontSmall) + 20
			if x+tw > pad+w {
				x = pad
				y += 32
			}
			x += chip(x, y, it[0], it[1], sel(it[1])) + 6
		}
		y += 36
	}
	classes := buildlab.GearClasses()
	if len(classes) == 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Gear lists haven't loaded yet. They come with AFKed's daily data update.", Font: FontSmall, Color: T.Text2})
		return O, H, y + 30
	}
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Class and spec", Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 6
	if c["class"] != "" && s.GearClass == "" {
		x := pad
		x += chip(x, y, buildlab.SpecName(c["spec"])+" "+c["class"], "gearclass:"+c["class"], true) + 8
		O = append(O, Op{Kind: OpText, X: x, Y: y + 5, Text: "Tap to change", Font: FontBadge, Color: T.Text3})
		y += 36
	} else {
		var items [][2]string
		for _, cl := range classes {
			items = append(items, [2]string{cl, "gearclass:" + cl})
		}
		row(items, func(cmd string) bool { return cmd == "gearclass:"+s.GearClass })
		if s.GearClass != "" {
			items = nil
			for _, sp := range buildlab.GearSpecs(s.GearClass) {
				lbl := buildlab.SpecName(sp)
				if !buildlab.GearHas(s.GearClass, sp) {
					lbl += " (no list yet)"
				}
				items = append(items, [2]string{lbl, "gearspec:" + sp})
			}
			row(items, func(string) bool { return false })
		}
	}
	if c["class"] == "" {
		return O, H, y
	}
	phase := c["phase"]
	if phase == "" {
		phase = "preraid"
	}
	var tabs [][2]string
	for _, p := range buildlab.GearPhases {
		tabs = append(tabs, [2]string{p.Label, "gearphase:" + p.ID})
	}
	row(tabs, func(cmd string) bool { return cmd == "gearphase:"+phase })
	// The list.
	if phase == "pvp" {
		lines := []string{
			"Warcraft Logs doesn't record PvP, so AFKed has no PvP list it can stand behind.",
			"Search Wowhead's WoW Forever database for this spec's PvP gear instead.",
		}
		for _, ln := range lines {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall) + 2
		}
		y += 8
		lbl := "Find " + buildlab.SpecName(c["spec"]) + " " + c["class"] + " PvP gear on Wowhead ↗"
		lw := m.Width(lbl, FontSmallB) + 24
		O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y, W: lw, H: 32, Radius: 16, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.5)},
			Op{Kind: OpText, X: pad + 12, Y: y + (32-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: T.Text})
		H = append(H, Hit{X: pad, Y: y, W: lw, H: 32, Action: ActOpen, Index: -1, URL: buildlab.PvPSearchURL(c["class"], c["spec"]), Key: true, Tip: lbl})
		return O, H, y + 46
	}
	gs := buildlab.GearFor(phase, c["class"], c["spec"])
	blk := buildlab.Gear(phase)
	if gs == nil {
		msg := "Not enough logged players with this spec yet. The list appears once 3 top players are logged."
		if blk == nil && phase == "raid" {
			msg = "Raids opened on December 9: the first raid lists arrive with AFKed's next weekly update."
		}
		for _, p := range buildlab.GearPhases {
			if p.ID != phase && (blk != nil || phase != "raid") && buildlab.GearFor(p.ID, c["class"], c["spec"]) != nil {
				msg = "No list in this phase yet. This spec has a list under " + p.Label + "."
				break
			}
		}
		for _, ln := range Wrap(m, msg, FontSmall, w, 3) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall) + 2
		}
		return O, H, y + 10
	}
	note := fmt.Sprintf("Most worn by %d top players · %s", gs.Sample, blk.Window)
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: trimTo(m, note, FontSmall, w), Font: FontSmall, Color: T.Text3})
	y += lineH(FontSmall) + 8
	ench := map[string]string{}
	for _, e := range gs.Enchant {
		ench[e.Slot] = e.Name
	}
	slotW := 90.0
	for i, g := range gs.Gear {
		rh := 34.0
		if ench[g.Slot] != "" {
			rh = 48
		}
		if i%2 == 0 {
			O = append(O, Op{Kind: OpRoundRect, X: pad - 6, Y: y - 4, W: w + 12, H: rh, Radius: 8, Fill: Mix(0xFFFFFF, T.CardBg, 0.03)})
		}
		O = append(O, Op{Kind: OpText, X: pad, Y: y + 4, Text: g.Slot, Font: FontSmall, Color: T.Text3})
		share := fmt.Sprintf("%.0f%%", g.Share)
		sw := m.Width(share, FontSmall)
		nm := trimTo(m, g.Name+" ↗", FontSmallB, w-slotW-sw-20)
		O = append(O, Op{Kind: OpText, X: pad + slotW, Y: y + 4, Text: nm, Font: FontSmallB, Color: T.AccentSoft},
			Op{Kind: OpText, X: pad + w - sw, Y: y + 4, Text: share, Font: FontSmall, Color: T.Text2})
		if g.ID > 0 {
			H = append(H, Hit{X: pad + slotW, Y: y, W: m.Width(nm, FontSmallB), H: 26, Action: ActOpen, Index: -1, URL: buildlab.ItemURL(g.ID), Key: true,
				Tip: fmt.Sprintf("%s: worn by %.0f%% of these players. Open on Wowhead", g.Name, g.Share)})
		}
		if e := ench[g.Slot]; e != "" {
			O = append(O, Op{Kind: OpText, X: pad + slotW, Y: y + 24, Text: trimTo(m, "Enchant: "+e, FontBadge, w-slotW), Font: FontBadge, Color: T.Text3})
		}
		y += rh
	}
	y += 6
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: trimTo(m, "Percent: share of these players wearing the item in that slot. Data: Warcraft Logs. Item pages: Wowhead.", FontBadge, w), Font: FontBadge, Color: T.Text3})
	return O, H, y + lineH(FontBadge) + 10
}
