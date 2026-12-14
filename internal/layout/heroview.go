package layout

import (
	"fmt"
	"math"
	"strings"

	"afked/internal/arcade"
)

// Endless Adventure on screen (Endless Raid spec §11–18): the landing card,
// the character screen (gear, stats, bag, compare, upgrades), the raid
// camp, loot in the arena and on the results.

func gearCol(r int) Color { return Color(arcade.GearColors[r]) }

// adventureCard: the landing's Endless Adventure card. Returns its height.
func adventureCard(m Measurer, s *ArcadeState, st UIState, O *[]Op, H *[]Hit, pad, y, w float64) float64 {
	T := Theme
	h := s.Rec.Hero
	ch := 112.0
	arcCard(O, pad, y, w, ch, true)
	*O = append(*O, gameGlyph(arcade.Fire, pad+16, y+14, 34)...)
	tx := pad + 62
	*O = append(*O, Op{Kind: OpText, X: tx, Y: y + 12, Text: "Endless Adventure", Font: FontTitle, Color: T.Text})
	sub := "Your own raider: bosses drop loot, gear makes you stronger, the raid never ends."
	if h != nil {
		sub = fmt.Sprintf("Level %d raider  ·  Tier %d checkpoint  ·  Item level %d  ·  %d/10 Legendaries", h.Level, h.Tier, h.ItemLevel(), len(h.Found))
	}
	*O = append(*O, Op{Kind: OpText, X: tx, Y: y + 36, Text: line1(m, sub, FontSmall, w-78), Font: FontSmall, Color: T.Text2})
	by := y + ch - 46
	bx := tx
	lbl := "Start adventure"
	if h != nil {
		lbl = fmt.Sprintf("Continue: Tier %d", h.Tier)
	}
	bx += arcBtn(O, H, m, st, bx, by, lbl, "adventure", "Pull from your checkpoint. Gear and levels carry over.", true) + 8
	cl := "Character"
	if h != nil {
		if n := h.NewCount(); n > 0 {
			cl = fmt.Sprintf("Character (%d new)", n)
		} else if h.Pending > 0 {
			cl = "Character (upgrade!)"
		}
	}
	arcBtn(O, H, m, st, bx, by, cl, "hero", "Your gear, stats and loot", false)
	return ch
}

// slotIcon: a simple original glyph per slot, framed in the item's rarity.
func slotIcon(slot int, x, y, sz float64, it *arcade.Gear) []Op {
	T := Theme
	c := T.Text3
	border := Mix(0xFFFFFF, T.CardBg, 0.15)
	if it != nil {
		c = gearCol(it.Rarity)
		border = c
	}
	O := []Op{{Kind: OpRoundRect, X: x, Y: y, W: sz, H: sz, Radius: 6, Fill: 0x15121E, Border: border, HasBorder: true}}
	cx, cy, u := x+sz/2, y+sz/2, sz/10
	switch slot {
	case arcade.SlotHead:
		O = append(O, Op{Kind: OpRoundRect, X: cx - 3*u, Y: cy - 3*u, W: 6 * u, H: 6 * u, Radius: 3 * u, Fill: c}, Op{Kind: OpRoundRect, X: cx - 2*u, Y: cy, W: 4 * u, H: u, Fill: 0x15121E})
	case arcade.SlotChest:
		O = append(O, Op{Kind: OpRoundRect, X: cx - 3*u, Y: cy - 3*u, W: 6 * u, H: 6.5 * u, Radius: u, Fill: c}, Op{Kind: OpRoundRect, X: cx - 0.5*u, Y: cy - 3*u, W: u, H: 6.5 * u, Fill: 0x15121E})
	case arcade.SlotGloves:
		O = append(O, Op{Kind: OpRoundRect, X: cx - 2.5*u, Y: cy - 1*u, W: 5 * u, H: 4 * u, Radius: u, Fill: c})
		for i := 0; i < 4; i++ {
			O = append(O, Op{Kind: OpRoundRect, X: cx - 2.5*u + float64(i)*1.3*u, Y: cy - 3.5*u, W: u, H: 3 * u, Radius: 0.5 * u, Fill: c})
		}
	case arcade.SlotBoots:
		O = append(O, Op{Kind: OpRoundRect, X: cx - 2*u, Y: cy - 3.5*u, W: 3 * u, H: 6 * u, Radius: u, Fill: c}, Op{Kind: OpRoundRect, X: cx - 2*u, Y: cy + 1*u, W: 5 * u, H: 2 * u, Radius: u, Fill: c})
	case arcade.SlotRing:
		O = append(O, ring(cx, cy+0.5*u, 2.6*u, c, 1.3*u, 0), disc(cx, cy-2.6*u, 1.1*u, 0xFFFFFF, 0))
	case arcade.SlotTrinket:
		O = append(O, Op{Kind: OpStroke, Pts: []float64{cx, cy - 3.5*u, cx + 2.8*u, cy, cx, cy + 3.5*u, cx - 2.8*u, cy, cx, cy - 3.5*u}, Color: c, W: 1.6 * u})
	}
	if it != nil && it.Rarity == arcade.Legendary {
		O = append(O, Op{Kind: OpRoundRect, X: x - 2, Y: y - 2, W: sz + 4, H: sz + 4, Radius: 7, Fill: gearCol(arcade.Legendary), Alpha: 0.15, Border: gearCol(arcade.Legendary), HasBorder: true})
	}
	return O
}

// gearLines: an item's stats (and, against what's worn, the difference).
func gearLines(it, worn *arcade.Gear) []struct {
	t string
	c Color
} {
	T := Theme
	var out []struct {
		t string
		c Color
	}
	add := func(t string, c Color) {
		out = append(out, struct {
			t string
			c Color
		}{t, c})
	}
	for _, k := range arcade.StatOrder {
		v := it.Stat(k)
		if v == 0 {
			continue
		}
		t := arcade.FormatStat(k, v)
		c := T.Text
		if worn != nil || it != worn {
			d := v - worn.Stat(k)
			switch {
			case worn == it:
			case d > 0.0001:
				t += "  ▲"
				c = 0x4ADE80
			case d < -0.0001:
				t += "  ▼"
				c = 0xF87171
			}
		}
		add(t, c)
	}
	if worn != nil && worn != it {
		for _, k := range arcade.StatOrder {
			if it.Stat(k) == 0 && worn.Stat(k) != 0 {
				add("Loses "+arcade.FormatStat(k, worn.Stat(k)), 0xF87171)
			}
		}
	}
	if l := arcade.LegendaryByID(it.Legendary); l != nil {
		add(l.Effect, gearCol(arcade.Legendary))
	}
	return out
}

// heroView: the character screen (spec §15). Never during a fight.
func heroView(m Measurer, s *ArcadeState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	h := s.Rec.Hero
	var O []Op
	var H []Hit
	y := 0.0
	if h == nil {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Start an adventure to make your raider.", Font: FontHeadline, Color: T.Text})
		arcBtn(&O, &H, m, st, pad, y+40, "Start adventure", "adventure", "", true)
		return O, H, y + 90
	}
	// Level (the raid character's own, not your AFKed level, spec §17).
	arcCard(&O, pad, y, w, 72, true)
	lv := fmt.Sprintf("Level %d raider", h.Level)
	O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 10, Text: lv, Font: FontTitle, Color: T.Text})
	right := fmt.Sprintf("Item level %d  ·  Tier %d checkpoint", h.ItemLevel(), h.Tier)
	O = append(O, Op{Kind: OpText, X: pad + w - 16 - m.Width(right, FontSmall), Y: y + 13, Text: right, Font: FontSmall, Color: T.Text2})
	bw := w - 32
	need := arcade.XPNeed(h.Level)
	O = append(O, Op{Kind: OpRoundRect, X: pad + 16, Y: y + 40, W: bw, H: 8, Radius: 4, Fill: Mix(0xFFFFFF, T.CardBg, 0.08)},
		Op{Kind: OpRoundRect, X: pad + 16, Y: y + 40, W: math.Max(8, bw*float64(h.XP)/float64(need)), H: 8, Radius: 4, Fill: 0xFDE68A},
		Op{Kind: OpText, X: pad + 16, Y: y + 51, Text: fmt.Sprintf("%d / %d character XP  ·  separate from your AFKed level", h.XP, need), Font: FontBadge, Color: T.Text2})
	y += 84
	// An upgrade to choose (spec §11).
	if h.Pending > 0 && len(h.Offer) > 0 {
		y += upgradePick(m, h, st, &O, &H, pad, y, w)
	}
	// Equipped.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Equipped", Font: FontHeadline, Color: T.Text})
	y += lineH(FontHeadline) + 6
	for i := 0; i < arcade.Slots; i++ {
		it := h.Equip[i]
		O = append(O, slotIcon(i, pad, y, 38, it)...)
		name, sub, col := "Empty", arcade.SlotNames[i], T.Text3
		if it != nil {
			name, col = it.Name, gearCol(it.Rarity)
			var bits []string
			for _, l := range gearLines(it, it) {
				bits = append(bits, l.t)
			}
			sub = fmt.Sprintf("%s · ilvl %d · %s", arcade.SlotNames[i], it.ILvl, strings.Join(bits, ", "))
		}
		O = append(O, Op{Kind: OpText, X: pad + 48, Y: y + 1, Text: line1(m, name, FontSmallB, w-48), Font: FontSmallB, Color: col},
			Op{Kind: OpText, X: pad + 48, Y: y + 19, Text: line1(m, sub, FontSmall, w-48), Font: FontSmall, Color: T.Text2})
		y += 46
	}
	y += 6
	// Stats.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Stats", Font: FontHeadline, Color: T.Text})
	y += lineH(FontHeadline) + 4
	stats := []string{fmt.Sprintf("%.0f Max health", h.MaxHP())}
	for _, k := range arcade.StatOrder[1:] {
		if v := h.Stat(k); v > 0.0005 {
			stats = append(stats, strings.TrimPrefix(arcade.FormatStat(k, v), "+"))
		}
	}
	for _, u := range arcade.Upgrades {
		if n := h.Rank(u.ID); n > 0 {
			stats = append(stats, fmt.Sprintf("%s %d", u.Name, n))
		}
	}
	for i := range arcade.Legendaries {
		if l := arcade.Legendaries[i]; h.Has(l.ID) {
			stats = append(stats, l.Name)
		}
	}
	cx := pad
	for _, t := range stats {
		cw := m.Width(t, FontSmallB) + 18
		if cx+cw > pad+w {
			cx, y = pad, y+30
		}
		O = append(O, Op{Kind: OpRoundRect, X: cx, Y: y, W: cw, H: 24, Radius: 12, Fill: Mix(0xFFFFFF, T.CardBg, 0.06)},
			Op{Kind: OpText, X: cx + 9, Y: y + 3, Text: t, Font: FontSmallB, Color: T.Text})
		cx += cw + 6
	}
	y += 38
	// The bag (spec §15): newest first, upgrades marked, compare inline.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: fmt.Sprintf("Bag (%d/%d)", len(h.Bag), arcade.BagMax), Font: FontHeadline, Color: T.Text})
	tl := "Upgrade tips: on"
	if h.NoTips {
		tl = "Upgrade tips: off"
	}
	tw := arcBtnW(m, tl)
	arcBtn(&O, &H, m, st, pad+w-tw, y-4, tl, "tips", "Show which items beat what you're wearing", false)
	if !h.NoTips {
		qe := "Equip all upgrades"
		arcBtn(&O, &H, m, st, pad+w-tw-8-arcBtnW(m, qe), y-4, qe, "quickequip", "Wear every recommended upgrade", false)
	}
	y += lineH(FontHeadline) + 12
	if len(h.Bag) == 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Empty. Bosses drop loot; clearing a tier always does.", Font: FontSmall, Color: T.Text2})
		y += 30
	}
	for _, it := range h.SortedBag() {
		worn := h.Equip[it.Slot]
		lines := gearLines(it, worn)
		nl := 0
		for _, l := range lines {
			nl += len(Wrap(m, l.t, FontSmall, w-70, 2))
		}
		ch := 54 + float64(nl)*lineH(FontSmall) + 42
		up := !h.NoTips && h.Better(it)
		arcCard(&O, pad, y, w, ch, up)
		if it.Rarity == arcade.Legendary {
			O = append(O, Op{Kind: OpRoundRect, X: pad, Y: y, W: w, H: ch, Radius: 10, Fill: gearCol(arcade.Legendary), Alpha: 0.07, Border: gearCol(arcade.Legendary), HasBorder: true})
		}
		O = append(O, slotIcon(it.Slot, pad+12, y+12, 34, it)...)
		nx := pad + 56
		name := it.Name
		if it.Fav {
			name = "★ " + name
		}
		O = append(O, Op{Kind: OpText, X: nx, Y: y + 8, Text: line1(m, name, FontSmallB, w-70), Font: FontSmallB, Color: gearCol(it.Rarity)})
		tag := fmt.Sprintf("%s %s · item level %d", arcade.GearRarity[it.Rarity], arcade.SlotNames[it.Slot], it.ILvl)
		if it.New {
			tag += " · NEW"
		}
		if up {
			tag += " · UPGRADE"
		}
		O = append(O, Op{Kind: OpText, X: nx, Y: y + 26, Text: line1(m, tag, FontSmall, w-70), Font: FontSmall, Color: T.Text2})
		ly := y + 44
		for _, l := range lines {
			for _, ln := range Wrap(m, l.t, FontSmall, w-70, 2) {
				O = append(O, Op{Kind: OpText, X: nx, Y: ly, Text: ln, Font: FontSmall, Color: l.c})
				ly += lineH(FontSmall)
			}
		}
		bx := pad + w - 12
		btns := []struct{ l, c, tip string }{{"Equip", "equip:" + it.ID, "Wear it (what you have on goes to the bag)"}}
		fav := "★"
		if it.Fav {
			fav = "☆"
		}
		btns = append(btns, struct{ l, c, tip string }{fav, "fav:" + it.ID, "Favourite: never salvaged"})
		if !it.Fav {
			btns = append(btns, struct{ l, c, tip string }{fmt.Sprintf("Salvage +%d", arcade.SalvageXP(it)), "salvage:" + it.ID, "Break it down for character XP"})
		}
		for i := len(btns) - 1; i >= 0; i-- {
			bw := arcBtnW(m, btns[i].l)
			bx -= bw
			arcBtn(&O, &H, m, st, bx, y+ch-40, btns[i].l, btns[i].c, btns[i].tip, i == 0 && up)
			bx -= 6
		}
		y += ch + 8
	}
	y += 6
	back, bc := "Back to Side Quests", "home"
	if s.HeroBack == "camp" {
		back, bc = "Back to camp", "camp"
	} else if s.HeroBack == "result" {
		back, bc = "Back", "heroback"
	}
	arcBtn(&O, &H, m, st, pad, y, back, bc, "", false)
	return O, H, y + 44
}

// upgradePick: the three level-up choices. Returns the height used.
func upgradePick(m Measurer, h *arcade.Hero, st UIState, O *[]Op, H *[]Hit, pad, y, w float64) float64 {
	T := Theme
	head := "Choose an upgrade"
	if h.Pending > 1 {
		head += fmt.Sprintf(" (%d to choose)", h.Pending)
	}
	*O = append(*O, Op{Kind: OpText, X: pad, Y: y, Text: head, Font: FontHeadline, Color: 0xFDE68A})
	y0 := y
	y += lineH(FontHeadline) + 6
	for _, id := range h.Offer {
		u := arcade.UpgradeByID(id)
		if u == nil {
			continue
		}
		desc := Wrap(m, u.Desc, FontSmall, w-130, 2)
		cardH := 34 + float64(len(desc))*lineH(FontSmall)
		arcCard(O, pad, y, w, cardH, false)
		nm := u.Name
		if r := h.Rank(id); r > 0 {
			nm += fmt.Sprintf(" (rank %d → %d)", r, r+1)
		}
		*O = append(*O, Op{Kind: OpText, X: pad + 14, Y: y + 7, Text: nm, Font: FontSmallB, Color: T.Text})
		for i, ln := range desc {
			*O = append(*O, Op{Kind: OpText, X: pad + 14, Y: y + 26 + float64(i)*lineH(FontSmall), Text: ln, Font: FontSmall, Color: T.Text2})
		}
		arcBtn(O, H, m, st, pad+w-12-arcBtnW(m, "Choose"), y+(cardH-32)/2, "Choose", "upgrade:"+id, u.Desc, true)
		y += cardH + 6
	}
	return y - y0 + 8
}

// campView: the raid camp between Adventure tiers (spec §16). Simple on
// purpose: a reward, an upgrade if one's due, and Continue.
func campView(m Measurer, s *ArcadeState, st UIState, pad, w float64) ([]Op, []Hit, float64) {
	T := Theme
	f, h := s.Fire, s.Rec.Hero
	var O []Op
	var H []Hit
	y := 0.0
	big := Font{Size: 30, Line: 36, Weight: 800}
	arcCard(&O, pad, y, w, 196, true)
	O = append(O, Op{Kind: OpText, X: pad + 18, Y: y + 14, Text: "RAID CLEARED", Font: big, Color: 0x34D399},
		Op{Kind: OpText, X: pad + 18, Y: y + 54, Text: "20/20 ENCOUNTERS SURVIVED", Font: FontHeadline, Color: T.Text},
		Op{Kind: OpText, X: pad + 18, Y: y + 82, Text: fmt.Sprintf("NEXT TIER UNLOCKED: Tier %d, %s", f.Tier+1, arcade.TierName(f.Tier+1)), Font: FontSmallB, Color: 0xFDE68A})
	ly := y + 106
	for _, t := range []string{"New boss abilities available.", "Incoming damage increased.", "Enemy pressure increased."} {
		O = append(O, Op{Kind: OpText, X: pad + 18, Y: ly, Text: "• " + t, Font: FontSmall, Color: T.Text2})
		ly += lineH(FontSmall)
	}
	O = append(O, Op{Kind: OpText, X: pad + 18, Y: ly + 6, Text: "“You thought that was hard?”", Font: FontSmallB, Color: T.Text})
	y += 208
	// The tier's loot.
	var got []*arcade.Gear
	for _, g := range f.Looted {
		if g.Tier == f.Tier {
			got = append(got, g)
		}
	}
	if len(got) > 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Loot this tier", Font: FontHeadline, Color: T.Text})
		y += lineH(FontHeadline) + 6
		for _, g := range got {
			O = append(O, slotIcon(g.Slot, pad, y, 30, g)...)
			O = append(O, Op{Kind: OpText, X: pad + 40, Y: y + 1, Text: line1(m, g.Name, FontSmallB, w-40), Font: FontSmallB, Color: gearCol(g.Rarity)},
				Op{Kind: OpText, X: pad + 40, Y: y + 17, Text: line1(m, fmt.Sprintf("%s %s · ilvl %d", arcade.GearRarity[g.Rarity], arcade.SlotNames[g.Slot], g.ILvl), FontBadge, w-40), Font: FontBadge, Color: T.Text2})
			y += 38
		}
		y += 4
	}
	if h != nil && h.Pending > 0 && len(h.Offer) > 0 {
		y += upgradePick(m, h, st, &O, &H, pad, y, w)
	}
	hp := fmt.Sprintf("Health %.0f / %.0f  ·  Level %d raider  ·  Item level %d", f.HP, f.MaxHP, h.Level, h.ItemLevel())
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, hp, FontSmall, w), Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 12
	bx := pad
	bx += arcBtn(&O, &H, m, st, bx, y, fmt.Sprintf("Continue to Tier %d", f.Tier+1), "continue", "Pull the next tier", true) + 8
	cl := "Character"
	if n := h.NewCount(); n > 0 {
		cl = fmt.Sprintf("Character (%d new)", n)
	}
	bx += arcBtn(&O, &H, m, st, bx, y, cl, "hero", "Equip your loot before the next tier", false) + 8
	if bx+190 > pad+w {
		bx, y = pad, y+40
	}
	arcBtn(&O, &H, m, st, bx, y, "Save and return", "home", "Your checkpoint is saved: Continue picks up at this tier", false)
	return O, H, y + 44
}

// raidLootView draws loot on the arena floor: a beam in its rarity colour
// (a wide pulsing orange one for a Legendary, spec §14).
func raidLootView(m Measurer, f *arcade.RaidRun, a [4]float64, reduce bool) []Op {
	var O []Op
	S := a[2]
	t := f.T()
	for _, d := range f.Drops {
		c := gearCol(d.Gear.Rarity)
		x, y := a[0]+d.X*S, a[1]+d.Y*S
		bw := 10.0
		al := 0.35
		if d.Gear.Rarity == arcade.Legendary {
			bw = 22
			if !reduce {
				al = 0.3 + 0.2*math.Abs(math.Sin(t*4))
			}
		}
		O = append(O, Op{Kind: OpRoundRect, X: x - bw/2, Y: a[1], W: bw, H: y - a[1], Fill: c, Alpha: al},
			Op{Kind: OpRoundRect, X: x - 9, Y: y - 7, W: 18, H: 14, Radius: 4, Fill: 0x8B5A2B, Border: c, HasBorder: true})
	}
	if f.ToastT > 0 && f.Toast != "" {
		ft := FontSmallB
		if strings.HasPrefix(f.Toast, "LEGENDARY") {
			ft = FontHeadline
		}
		tw := math.Min(S-24, m.Width(f.Toast, ft)+24)
		ty := a[1] + S - 44
		O = append(O, Op{Kind: OpRoundRect, X: a[0] + (S-tw)/2, Y: ty, W: tw, H: lineH(ft) + 12, Radius: 8, Fill: 0x000000, Alpha: 0.7, Border: Color(f.ToastCol), HasBorder: true},
			Op{Kind: OpText, X: a[0] + (S-tw)/2 + 12, Y: ty + 6, Text: line1(m, f.Toast, ft, tw-24), Font: ft, Color: Color(f.ToastCol)})
	}
	return O
}

// arcBtnW: an arcBtn's width.
func arcBtnW(m Measurer, label string) float64 { return m.Width(label, FontSmallB) + 26 }
