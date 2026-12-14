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
	yTop := y
	gear := buildlab.GearOf(s.Draft.Config)
	ench := buildlab.EnchantsOf(s.Draft.Config)
	// Whole sets: what top players wear, enchants included (founder,
	// 2026-12-12: "add BIS gear and enchants").
	if cl := buildlab.Classic(); cl != nil {
		if c := cl.Class(buildlab.ReadCAlloc(s.Draft.Config).Class); c != nil {
			if sets := buildlab.GearSets(c.Name); len(sets) > 0 {
				O = append(O, Op{Kind: OpText, X: x, Y: y, Text: "Wear a set", Font: FontSmallB, Color: T.Text2})
				y += lineH(FontSmallB) + 4
				cx := x
				for _, gs := range sets {
					lbl := gs.Label
					cw := m.Width(lbl, FontSmall) + 20
					if cx+cw > x+w {
						cx = x
						y += 28
					}
					O = append(O, Op{Kind: OpRoundRect, X: cx, Y: y, W: cw, H: 24, Radius: 12, Fill: Mix(0xFFFFFF, T.CardBg, 0.04), Border: T.Divider, HasBorder: true},
						Op{Kind: OpText, X: cx + 10, Y: y + (24-lineH(FontSmall))/2, Text: lbl, Font: FontSmall, Color: T.Text})
					H = append(H, Hit{X: cx, Y: y, W: cw, H: 24, Action: ActLab, URL: "gset:" + gs.ID, Key: true,
						Tip: fmt.Sprintf("Equip what top %s players wear (%d players), enchants included", gs.Spec, gs.Sample)})
					cx += cw + 6
				}
				y += 36
			}
		}
	}
	const sz = 40.0
	gap := 12.0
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
		if !ok && gear[slot] > 0 {
			name, col = buildlab.ItemName(gear[slot]), T.Text // in a set, not yet in the item file
		}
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
		// The whole name (founder, 2026-12-13: "need to be able to see all
		// … names of items"): two lines when it needs them, the enchant
		// below in green.
		names := Wrap(m, name, FontSmall, lw, 2)
		e := ench[slot]
		// The enchant whole too, on up to two lines (audit 2026-12-14 P2:
		// "Spell Power +6 and Armo…").
		var elines []string
		if e != "" {
			elines = Wrap(m, e, FontBadge, lw, 2)
		}
		total := float64(len(names))*lineH(FontSmall) + float64(len(elines))*lineH(FontBadge)
		ty := sy + (sz-total)/2
		for _, ln := range names {
			tx := lx
			if !labelRight {
				tx = sx - 8 - m.Width(ln, FontSmall)
			}
			O = append(O, Op{Kind: OpText, X: tx, Y: ty, Text: ln, Font: FontSmall, Color: col})
			ty += lineH(FontSmall)
		}
		for _, el := range elines {
			ex := lx
			if !labelRight {
				ex = sx - 8 - m.Width(el, FontBadge)
			}
			O = append(O, Op{Kind: OpText, X: ex, Y: ty, Text: el, Font: FontBadge, Color: 0x1EFF00})
			ty += lineH(FontBadge)
		}
		tipText := "Choose an item for " + slot
		H = append(H, Hit{X: sx, Y: sy, W: sz, H: sz, Action: ActLab, Index: slotHit(slot), URL: "gslot:" + slot, Key: true, Tip: tipText})
		if ok && st.Hover.Action == ActLab && st.Hover.Index == slotHit(slot) {
			tip = itemTooltip(m, it, ench[slot], sx+sz+8, sy, x+w)
		}
	}
	// An open slot's list takes the doll's place, so it's always in view
	// (tester, 2026-12-13: "item pickers open below the fold").
	h := y - yTop
	if s.GearSlot == "" {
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
		weaponsH := sz
		for i, sl := range buildlab.PaperDoll.Bottom {
			// One column per weapon, the icon centred over its name.
			cw := w / float64(len(buildlab.PaperDoll.Bottom))
			cx := x + cw*float64(i) + cw/2
			sx := cx - sz/2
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
			// The weapon's name under its icon, the enchant below (founder,
			// 2026-12-13: "weapons aren't showing on BIS"): an icon alone
			// read as an empty slot.
			name, col := sl, T.Text3
			if ok {
				name, col = it.Name, qualityColor(it.Quality)
			} else if gear[sl] > 0 {
				name, col = buildlab.ItemName(gear[sl]), T.Text // in a set, not yet in the item file
			}
			ty := by + sz + 6
			for _, ln := range Wrap(m, name, FontSmall, cw-8, 2) {
				O = append(O, Op{Kind: OpText, X: cx - m.Width(ln, FontSmall)/2, Y: ty, Text: ln, Font: FontSmall, Color: col})
				ty += lineH(FontSmall)
			}
			if e := ench[sl]; e != "" {
				for _, el := range Wrap(m, e, FontBadge, cw-8, 2) {
					O = append(O, Op{Kind: OpText, X: cx - m.Width(el, FontBadge)/2, Y: ty, Text: el, Font: FontBadge, Color: 0x1EFF00})
					ty += lineH(FontBadge)
				}
			}
			weaponsH = math.Max(weaponsH, ty-by)
			tipText := "Choose an item for " + sl
			if ok {
				tipText = it.Name
			}
			H = append(H, Hit{X: sx, Y: by, W: sz, H: sz, Action: ActLab, Index: slotHit(sl), URL: "gslot:" + sl, Key: true, Tip: tipText})
			if ok && st.Hover.Action == ActLab && st.Hover.Index == slotHit(sl) {
				tip = itemTooltip(m, it, ench[sl], sx+sz+8, by-60, x+w)
			}
		}
		h = (y - yTop) + colsH + 6 + weaponsH + 12
	}
	// The open slot's items, like the game's bag: icon, name in its
	// quality colour, item level, its stats.
	if s.GearSlot != "" {
		ly := yTop + h
		back := "← Back to your character"
		O = append(O, Op{Kind: OpText, X: x, Y: ly, Text: back, Font: FontSmallB, Color: T.AccentSoft})
		H = append(H, Hit{X: x, Y: ly - 4, W: m.Width(back, FontSmallB) + 8, H: 26, Action: ActLab, URL: "gslot:" + s.GearSlot, Key: true, Tip: "Close the item list"})
		ly += lineH(FontSmallB) + 10
		cur, hasCur := items.Item(gear[s.GearSlot])
		head := s.GearSlot + ": choose an item"
		if hasCur {
			head += " (compared with your " + cur.Name + ")"
		}
		O = append(O, Op{Kind: OpText, X: x, Y: ly, Text: trimTo(m, head, FontSmallB, w), Font: FontSmallB, Color: T.Text})
		ly += lineH(FontSmallB) + 6
		// Only what the class can wear (tester, 2026-12-13).
		className := ""
		if cd := buildlab.Classic(); cd != nil {
			if c := cd.Class(buildlab.ReadCAlloc(s.Draft.Config).Class); c != nil {
				className = c.Name
			}
		}
		var list []buildlab.Item
		for _, it := range items.ForSlot(s.GearSlot) {
			if buildlab.CanWear(className, s.GearSlot, it) {
				list = append(list, it)
			}
		}
		if len(list) == 0 {
			O = append(O, Op{Kind: OpText, X: x, Y: ly, Text: "No items for this slot in the data yet.", Font: FontSmall, Color: T.Text3})
			ly += lineH(FontSmall) + 6
		}
		for i, it := range list {
			if i == 20 {
				break
			}
			rh := 44.0
			fill := Mix(0x000000, T.CardBg, 0.3)
			if hasCur && it.ID == cur.ID {
				fill = Mix(TokBrandAfkPurple, T.CardBg, 0.25)
			}
			O = append(O, Op{Kind: OpRoundRect, X: x, Y: ly, W: w, H: rh, Radius: 4, Fill: fill})
			if st.img(it.Icon) {
				O = append(O, Op{Kind: OpImage, X: x + 5, Y: ly + 6, W: 32, H: 32, Radius: 2, Text: it.Icon})
			}
			nx := x + 44
			dw := w * 0.42
			O = append(O, Op{Kind: OpText, X: nx, Y: ly + 5, Text: trimTo(m, it.Name, FontSmall, w-nx+x-dw-8), Font: FontSmall, Color: qualityColor(it.Quality)})
			// Where it's from (founder, 2026-12-12): the journal's boss and
			// instance, else the item's Wowhead page.
			from := it.Source
			if from == "" {
				from = "Where it's from: Wowhead ↗"
				H = append(H, Hit{X: nx, Y: ly + 22, W: m.Width(from, FontBadge), H: 18, Action: ActOpen, URL: buildlab.WowheadItem(it.ID), Tip: "Open " + it.Name + " on Wowhead (drops, quests, vendors)"})
			}
			O = append(O, Op{Kind: OpText, X: nx, Y: ly + 24, Text: trimTo(m, fmt.Sprintf("ilvl %d · %s", it.Level, from), FontBadge, w-nx+x-dw-8), Font: FontBadge, Color: T.Text3})
			// Piece against piece: what it adds or loses against the item
			// you wear in this slot (founder: "be able to do pieces of gear").
			diffs := buildlab.CompareStats(items.GearStats(map[string]int{s.GearSlot: it.ID}), items.GearStats(map[string]int{s.GearSlot: gear[s.GearSlot]}))
			dx := x + w - dw
			dy := ly + 5
			shown := 0
			for _, d := range diffs {
				delta := d.A - d.B
				if delta == 0 || d.Mixed || shown == 4 { // different units: no honest difference
					continue
				}
				t := strings.TrimSpace(buildlab.FormatStat(delta, d.Unit)) + " " + shortStat(d.Label)
				if delta > 0 && !strings.HasPrefix(t, "+") {
					t = "+" + t
				}
				col := Color(0x86EFAC)
				if !better(d.A, d.B, d.Label) {
					col = 0xFCA5A5
				}
				tx := dx
				if shown%2 == 1 {
					tx = dx + dw/2
				}
				O = append(O, Op{Kind: OpText, X: tx, Y: dy, Text: trimTo(m, t, FontBadge, dw/2-6), Font: FontBadge, Color: col})
				if shown%2 == 1 {
					dy += lineH(FontBadge) + 2
				}
				shown++
			}
			if shown == 0 && hasCur && it.ID == cur.ID {
				O = append(O, Op{Kind: OpText, X: dx, Y: dy, Text: "Equipped", Font: FontBadge, Color: T.Text2})
			} else if shown == 0 && hasCur {
				O = append(O, Op{Kind: OpText, X: dx, Y: dy, Text: "Same stats", Font: FontBadge, Color: T.Text3})
			}
			H = append(H, Hit{X: x, Y: ly, W: w - dw, H: rh, Action: ActLab, URL: "gpick:" + strconv.Itoa(it.ID), Key: true, Tip: "Equip " + it.Name})
			ly += rh + 4
		}
		if gear[s.GearSlot] != 0 {
			O = append(O, Op{Kind: OpText, X: x, Y: ly + 2, Text: "Remove the item", Font: FontSmallB, Color: T.AccentSoft})
			H = append(H, Hit{X: x, Y: ly, W: 140, H: 24, Action: ActLab, URL: "gclear", Key: true, Tip: "Empty " + s.GearSlot})
			ly += 28
		}
		// Enchants top players put on this slot.
		if opts := buildlab.EnchantOptionsFor(className, s.GearSlot); len(opts) > 0 {
			ly += 4
			O = append(O, Op{Kind: OpText, X: x, Y: ly, Text: "Enchant", Font: FontSmallB, Color: T.Text})
			ly += lineH(FontSmallB) + 4
			cx := x
			for i, e := range append(opts, "") {
				if i == 9 {
					break
				}
				lbl, cmd := e, "genc:"+e
				if e == "" {
					lbl, cmd = "No enchant", "gencclear"
				}
				cw := m.Width(lbl, FontSmall) + 20
				if cx+cw > x+w {
					cx = x
					ly += 28
				}
				sel := ench[s.GearSlot] == e
				fill := Mix(0xFFFFFF, T.CardBg, 0.04)
				col := Color(0x1EFF00)
				if e == "" {
					col = T.Text2
				}
				if sel {
					fill = Mix(TokBrandAfkPurple, T.CardBg, 0.45)
				}
				O = append(O, Op{Kind: OpRoundRect, X: cx, Y: ly, W: cw, H: 24, Radius: 12, Fill: fill, Border: T.Divider, HasBorder: !sel},
					Op{Kind: OpText, X: cx + 10, Y: ly + (24-lineH(FontSmall))/2, Text: lbl, Font: FontSmall, Color: col})
				H = append(H, Hit{X: cx, Y: ly, W: cw, H: 24, Action: ActLab, URL: cmd, Key: true, Tip: map[bool]string{true: "Take the enchant off", false: "Enchant " + s.GearSlot + ": " + e}[e == ""]})
				cx += cw + 6
			}
			ly += 32
		}
		h = ly - yTop + 6
	}
	for i := range tip {
		tip[i].Float = 2 // kept inside the visible area (fitFloats)
	}
	return O, H, h, tip
}

// itemTooltip: the game's item tooltip: name in its quality colour, slot,
// armor, stats, equip effects in green, required level.
func itemTooltip(m Measurer, it buildlab.Item, enchant string, x, y, right float64) []Op {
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
	if enchant != "" {
		add("Enchanted: "+enchant, FontSmall, 0x1EFF00)
	}
	if it.Set != "" {
		add(it.Set, FontSmall, 0xFFD100)
	}
	if it.Source != "" {
		add("Drops from: "+it.Source, FontSmall, 0xFFD100)
	} else {
		add("Where it's from: click the slot, then the item's Wowhead link", FontBadge, 0x9D9D9D)
	}
	if it.Data != "" {
		add("Stats from Classic Era's item data; WoW Forever may differ.", FontBadge, 0x9D9D9D)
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

// shortStat: a stat's short name for tight rows ("Damage and healing done
// by magical spells and effects" → "Spell power").
func shortStat(l string) string {
	ll := strings.ToLower(l)
	switch {
	case strings.Contains(ll, "magical spells and effects"), strings.Contains(ll, "spell damage"):
		return "Spell power"
	case strings.Contains(ll, "critical strike"):
		return "Crit"
	case strings.HasPrefix(ll, "chance to hit") || strings.Contains(ll, " hit"):
		return "Hit"
	}
	if len(l) > 18 {
		return l[:18] + "…"
	}
	return l
}
