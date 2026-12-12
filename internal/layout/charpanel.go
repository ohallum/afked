package layout

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"afked/internal/buildlab"
)

// The WoW Forever character panel (founder, 2026-12-12: "the gear adder
// exactly like in the game, with the character panel"): equipment slots
// down both sides and the weapons along the bottom, as the game lays them
// out; click a slot for the items that fit it; hover an item for the
// game's tooltip. Items and stats come from Blizzard's Game Data API.

// qualityColor: the game's item quality colours.
func qualityColor(q string) Color {
	switch strings.ToUpper(q) {
	case "POOR":
		return 0x9D9D9D
	case "UNCOMMON":
		return 0x1EFF00
	case "RARE":
		return 0x0070DD
	case "EPIC":
		return 0xA335EE
	case "LEGENDARY":
		return 0xFF8000
	}
	return 0xFFFFFF
}

// charPanel draws the paper doll in a box of width w and returns its
// height. The item tooltip (hover) is returned separately, drawn last.
func charPanel(m Measurer, s *LabState, st UIState, x, y, w float64) ([]Op, []Hit, float64, []Op) {
	T := Theme
	var O, tip []Op
	var H []Hit
	items := buildlab.Items()
	if items == nil {
		O = append(O, Op{Kind: OpText, X: x, Y: y, Text: "Item data isn't available right now. It comes with the talent data; try again later.", Font: FontSmall, Color: T.Text2})
		return O, H, lineH(FontSmall) + 8, nil
	}
	gear := buildlab.GearOf(s.Draft.Config)
	const sz = 40.0
	gap := 8.0
	rowH := sz + gap
	slotBox := func(slot string, sx, sy float64, labelRight bool) {
		it, ok := items.Item(gear[slot])
		border := Mix(T.Text3, T.CardBg, 0.4)
		if ok {
			border = qualityColor(it.Quality)
		}
		if s.GearSlot == slot {
			border = 0xFFFFFF
		}
		O = append(O, Op{Kind: OpRoundRect, X: sx - 2, Y: sy - 2, W: sz + 4, H: sz + 4, Radius: 3, Fill: border},
			Op{Kind: OpRoundRect, X: sx, Y: sy, W: sz, H: sz, Radius: 2, Fill: Mix(0x000000, T.CardBg, 0.55)})
		name := slot
		col := T.Text3
		if ok {
			if st.img(it.Icon) {
				O = append(O, Op{Kind: OpImage, X: sx, Y: sy, W: sz, H: sz, Radius: 2, Text: it.Icon})
			}
			name, col = it.Name, qualityColor(it.Quality)
		}
		lw := math.Min(170, (w-2*sz-40)/2)
		lx := sx + sz + 8
		if !labelRight {
			lx = sx - 8 - lw
		}
		ln := trimTo(m, name, FontSmall, lw)
		tx := lx
		if !labelRight {
			tx = sx - 8 - m.Width(ln, FontSmall)
		}
		O = append(O, Op{Kind: OpText, X: tx, Y: sy + (sz-lineH(FontSmall))/2, Text: ln, Font: FontSmall, Color: col})
		tipText := "Choose an item for " + slot
		H = append(H, Hit{X: sx, Y: sy, W: sz, H: sz, Action: ActLab, Index: slotHit(slot), URL: "gslot:" + slot, Key: true, Tip: tipText})
		if ok && st.Hover.Action == ActLab && st.Hover.Index == slotHit(slot) {
			tip = itemTooltip(m, it, sx+sz+8, sy, x+w)
		}
	}
	// Left column, right column, weapons at the bottom (the game's layout).
	lx, rx := x, x+w-sz // slots at the edges, names facing the middle
	for i, sl := range buildlab.PaperDoll.Left {
		slotBox(sl, lx, y+float64(i)*rowH, true)
	}
	for i, sl := range buildlab.PaperDoll.Right {
		slotBox(sl, rx, y+float64(i)*rowH, false)
	}
	colsH := float64(max(len(buildlab.PaperDoll.Left), len(buildlab.PaperDoll.Right))) * rowH
	by := y + colsH + 6
	bw := float64(len(buildlab.PaperDoll.Bottom))*(sz+gap) - gap
	bx := x + (w-bw)/2
	for i, sl := range buildlab.PaperDoll.Bottom {
		sx := bx + float64(i)*(sz+gap)
		it, ok := items.Item(gear[sl])
		border := Mix(T.Text3, T.CardBg, 0.4)
		if ok {
			border = qualityColor(it.Quality)
		}
		if s.GearSlot == sl {
			border = 0xFFFFFF
		}
		O = append(O, Op{Kind: OpRoundRect, X: sx - 2, Y: by - 2, W: sz + 4, H: sz + 4, Radius: 3, Fill: border},
			Op{Kind: OpRoundRect, X: sx, Y: by, W: sz, H: sz, Radius: 2, Fill: Mix(0x000000, T.CardBg, 0.55)})
		if ok && st.img(it.Icon) {
			O = append(O, Op{Kind: OpImage, X: sx, Y: by, W: sz, H: sz, Radius: 2, Text: it.Icon})
		}
		H = append(H, Hit{X: sx, Y: by, W: sz, H: sz, Action: ActLab, Index: slotHit(sl), URL: "gslot:" + sl, Key: true, Tip: map[bool]string{true: it.Name, false: "Choose an item for " + sl}[ok]})
		if ok && st.Hover.Action == ActLab && st.Hover.Index == slotHit(sl) {
			tip = itemTooltip(m, it, sx+sz+8, by-60, x+w)
		}
	}
	h := colsH + 6 + sz + 12
	// The open slot's items, like the game's bag: icon, name in its
	// quality colour, item level, its stats.
	if s.GearSlot != "" {
		ly := y + h
		O = append(O, Op{Kind: OpText, X: x, Y: ly, Text: s.GearSlot + ": items top players use", Font: FontSmallB, Color: T.Text})
		ly += lineH(FontSmallB) + 6
		list := items.ForSlot(s.GearSlot)
		if len(list) == 0 {
			O = append(O, Op{Kind: OpText, X: x, Y: ly, Text: "No items for this slot in the data yet.", Font: FontSmall, Color: T.Text3})
			ly += lineH(FontSmall) + 6
		}
		for i, it := range list {
			if i == 12 {
				break
			}
			rh := 34.0
			O = append(O, Op{Kind: OpRoundRect, X: x, Y: ly, W: w, H: rh, Radius: 4, Fill: Mix(0x000000, T.CardBg, 0.3)})
			if st.img(it.Icon) {
				O = append(O, Op{Kind: OpImage, X: x + 4, Y: ly + 4, W: rh - 8, H: rh - 8, Radius: 2, Text: it.Icon})
			}
			var sts []string
			for _, stt := range it.Stats {
				sts = append(sts, fmt.Sprintf("+%d %s", stt.Value, stt.Name))
			}
			O = append(O, Op{Kind: OpText, X: x + rh + 4, Y: ly + (rh-lineH(FontSmall))/2, Text: trimTo(m, it.Name, FontSmall, w*0.45), Font: FontSmall, Color: qualityColor(it.Quality)},
				Op{Kind: OpText, X: x + w*0.5, Y: ly + (rh-lineH(FontBadge))/2, Text: trimTo(m, fmt.Sprintf("ilvl %d · %s", it.Level, strings.Join(sts, ", ")), FontBadge, w*0.5-8), Font: FontBadge, Color: T.Text2})
			H = append(H, Hit{X: x, Y: ly, W: w, H: rh, Action: ActLab, URL: "gpick:" + strconv.Itoa(it.ID), Key: true, Tip: "Equip " + it.Name})
			ly += rh + 4
		}
		if gear[s.GearSlot] != 0 {
			O = append(O, Op{Kind: OpText, X: x, Y: ly + 2, Text: "Remove the item", Font: FontSmallB, Color: T.AccentSoft})
			H = append(H, Hit{X: x, Y: ly, W: 140, H: 24, Action: ActLab, URL: "gclear", Key: true, Tip: "Empty " + s.GearSlot})
			ly += 28
		}
		h = ly - y + 6
	}
	return O, H, h, tip
}

// itemTooltip: the game's item tooltip: name in its quality colour, slot,
// armor, stats, equip effects in green, required level.
func itemTooltip(m Measurer, it buildlab.Item, x, y, right float64) []Op {
	const w = 280.0
	type ln struct {
		t string
		f Font
		c Color
	}
	var lines []ln
	add := func(t string, f Font, c Color) {
		for _, l := range Wrap(m, t, f, w-20, 6) {
			lines = append(lines, ln{l, f, c})
		}
	}
	add(it.Name, FontBodyB(), qualityColor(it.Quality))
	if it.Slot != "" {
		add(it.Slot, FontSmall, 0xFFFFFF)
	}
	if it.Armor > 0 {
		add(fmt.Sprintf("%d Armor", it.Armor), FontSmall, 0xFFFFFF)
	}
	for _, s := range it.Stats {
		add(fmt.Sprintf("+%d %s", s.Value, s.Name), FontSmall, 0xFFFFFF)
	}
	if it.ReqLevel > 0 {
		add(fmt.Sprintf("Requires Level %d", it.ReqLevel), FontSmall, 0xFFFFFF)
	}
	for _, e := range it.Equips {
		if !strings.HasPrefix(e, "Equip:") && !strings.HasPrefix(e, "Use:") && !strings.HasPrefix(e, "Chance on hit:") {
			e = "Equip: " + e
		}
		add(e, FontSmall, 0x1EFF00)
	}
	if it.Set != "" {
		add(it.Set, FontSmall, 0xFFD100)
	}
	h := 16.0
	for _, l := range lines {
		h += lineH(l.f)
	}
	x = math.Min(x, right-w)
	O := []Op{{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 4, Fill: 0x0A0E1C, Border: 0x8C8C8C, HasBorder: true}}
	ty := y + 8
	for _, l := range lines {
		O = append(O, Op{Kind: OpText, X: x + 10, Y: ty, Text: l.t, Font: l.f, Color: l.c})
		ty += lineH(l.f)
	}
	return O
}

// slotHit: a slot's hover identity (well clear of talent node IDs' use).
func slotHit(slot string) int {
	all := append(append(append([]string{}, buildlab.PaperDoll.Left...), buildlab.PaperDoll.Right...), buildlab.PaperDoll.Bottom...)
	for i, s := range all {
		if s == slot {
			return -20000 - i
		}
	}
	return -29999
}
