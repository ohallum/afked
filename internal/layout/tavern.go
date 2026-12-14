package layout

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"afked/internal/arcade"
	"afked/internal/art"
	"afked/internal/xp"
)

// The Tavern redesign (founder handoff "The Tavern UI/UX Redesign",
// 2026-12-14): one layout for every game's Side Quests, themed by
// arcade.Theme. In order:
//   - the header (artwork, title, tagline);
//   - Endless Adventure and today's quest (side by side when wide);
//   - the games, each with one Play button and an anchored mode picker;
//   - your progress, recent achievements and your records.
// The global header keeps the one XP bar; nothing here repeats it.

// Colours the handoff reserves: gold for quests and rewards, purple for
// AFKed's own actions.
const (
	rewardGold  Color = 0xE8BD58
	purpleLight Color = 0xA78BFA
)

// tavFont: the title's size (the handoff's 24–28 px page title).
var tavFont = Font{Size: 26, Line: 32, Weight: 800}

// tavBtn: a button. kind "primary" (purple), "gold" (quests and rewards)
// or "" (quiet). Returns its width.
func tavBtn(O *[]Op, H *[]Hit, m Measurer, st UIState, x, y float64, label, cmd, tip, kind string) float64 {
	T := Theme
	f := FontSmallB
	w := m.Width(label, f) + 28
	hov := st.Hover.Action == ActArcade && st.Hover.Index == hitIndex(cmd)
	fill, col, border := Mix(0xFFFFFF, T.CardBg, 0.06), T.Text, Color(0x2D2D3D)
	switch kind {
	case "primary":
		fill, col, border = TokBrandAfkPurple, 0xFFFFFF, TokBrandAfkPurple
		if hov {
			fill = Mix(0xFFFFFF, TokBrandAfkPurple, 0.14)
		}
	case "gold":
		fill, col, border = rewardGold, 0x1A1206, rewardGold
		if hov {
			fill = Mix(0xFFFFFF, rewardGold, 0.16)
		}
	default:
		if hov {
			fill, border = T.CardHover, purpleLight
		}
	}
	*O = append(*O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: 32, Radius: 10, Fill: fill, Border: border, HasBorder: true},
		Op{Kind: OpText, X: x + 14, Y: y + (32-lineH(f))/2, Text: label, Font: f, Color: col})
	*H = append(*H, Hit{X: x, Y: y, W: w, H: 32, Action: ActArcade, Index: hitIndex(cmd), URL: cmd, Key: true, Tip: tip})
	return w
}

// tavCard: a card surface (12 px corners, subtle border; a gold one for
// rewards, a purple one on hover).
func tavCard(O *[]Op, x, y, w, h float64, border Color) {
	*O = append(*O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: Theme.CardBg, Border: border, HasBorder: true})
}

// artOps: a bundled artwork filling a box, over a dark fallback (so a
// missing picture never leaves a hole).
func artOps(name string, x, y, w, h, r float64) []Op {
	return []Op{
		{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: r, Fill: 0x17121F},
		{Kind: OpImage, X: x, Y: y, W: w, H: h, Radius: r, Text: art.Key(name)},
	}
}

// Mode: one way to play a game (handoff §9: modes are choices inside a
// game, not separate games).
type Mode struct{ Label, Cmd, Desc string }

// GameModes: a game's modes, ranked first.
func GameModes(th arcade.Theme, g arcade.GameID) []Mode {
	if g == arcade.Fire {
		return []Mode{
			{"Ranked Gauntlet", "daily:fire", "Today's raid, the same for everyone."},
			{"Practice", "practice:fire", "Any encounter you've reached. Unranked."},
		}
	}
	out := []Mode{{"Ranked", "daily:" + string(g), "Today's run, the same for everyone."}}
	if arcade.BankOf(g).Quiz() {
		for _, f := range arcade.Flights {
			n := int(f.Seconds / 60)
			lbl := fmt.Sprintf("%d Minutes", n)
			if n == 1 {
				lbl = "1 Minute"
			}
			out = append(out, Mode{lbl, fmt.Sprintf("practice:%s:%.0f", g, f.Seconds), "Practice: answer until time runs out."})
		}
		return out
	}
	return append(out, Mode{"Practice", "practice:" + string(g), "A fresh run. Unranked."})
}

// modeLabel: the label of a mode command ("2 Minutes").
func modeLabel(th arcade.Theme, g arcade.GameID, cmd string) string {
	for _, md := range GameModes(th, g) {
		if md.Cmd == cmd {
			return md.Label
		}
	}
	return ""
}

// tavernLanding: the Side Quests home. inTab: drawn inside a game's
// briefing (The Tavern tab), where the page's own exit isn't needed.
func tavernLanding(m Measurer, s *ArcadeState, st UIState, pad, w float64, now time.Time, gameKey string, inTab bool) ([]Op, []Hit, float64) {
	T := Theme
	th := arcade.ThemeByID(s.Theme)
	var O []Op
	var H []Hit
	y := 0.0
	day := arcade.Day(now)
	sw := arcade.SweatForTheme(th, day)
	done := s.Rec.QuestDoneToday(th.ID, now)
	wide := w >= 860 // side by side only when the quest card gets room

	// 1. The header: artwork, title, tagline, and the ways out.
	hh := 108.0
	if w >= 700 {
		hh = 124
	}
	O = append(O, artOps(th.Header(), pad, y, w, hh, 12)...)
	icon := tankardIcon
	if th.Icon != "tankard" {
		icon = controllerIcon
	}
	O = append(O, icon(pad+34, y+hh/2, rewardGold)...)
	tx := pad + 66
	ty := y + hh/2 - (tavFont.Line+lineH(FontBody))/2
	O = append(O, Op{Kind: OpText, X: tx + 1, Y: ty + 2, Text: th.Name, Font: tavFont, Color: 0x000000}, // a soft shadow keeps it legible on the art
		Op{Kind: OpText, X: tx, Y: ty, Text: th.Name, Font: tavFont, Color: 0xF3E3B5},
		Op{Kind: OpText, X: tx, Y: ty + tavFont.Line, Text: line1(m, th.Tagline, FontBody, w-150), Font: FontBody, Color: 0xE6DCCB})
	var links []struct{ label, cmd, tip string }
	if th.Exit != "" && !inTab {
		links = append(links, struct{ label, cmd, tip string }{th.Exit, "exit", "Back to your briefing"})
	}
	if th.ID != "" {
		links = append(links, struct{ label, cmd, tip string }{"All Side Quests ›", "theme:", "Every Side Quests game"})
	} else if t := arcade.ThemeFor(gameKey); t.ID != "" {
		links = append(links, struct{ label, cmd, tip string }{t.Name + " ›", "theme:" + t.ID, t.Tagline})
	}
	// Top right beside the title when there's room, else the bottom
	// right of the artwork, below the title's line.
	need := 0.0
	for _, l := range links {
		need += m.Width(l.label, FontSmallB) + 36
	}
	ly := y + 12
	if pad+w-12-need < tx+m.Width(th.Name, tavFont)+12 {
		ly = y + hh - 44
	}
	bx := pad + w - 12
	for _, l := range links {
		lw := m.Width(l.label, FontSmallB) + 28
		bx -= lw
		if bx < pad+12 {
			break
		}
		tavBtn(&O, &H, m, st, bx, ly, l.label, l.cmd, l.tip, "")
		bx -= 8
	}
	y += hh + 16

	// 2. Endless Adventure and today's quest.
	featured := th.Has(arcade.Fire)
	quest := sw.Game != ""
	fw, qw := w, w
	if featured && quest && wide {
		fw = math.Floor(w * 0.6)
		qw = w - fw - 16
	}
	rowH := 0.0
	if featured {
		fh := featuredCard(m, s, st, &O, &H, pad, y, fw, now)
		rowH = fh
		if !(quest && wide) {
			y += fh + 16
			rowH = 0
		}
	}
	if quest {
		qx := pad
		if featured && wide {
			qx = pad + fw + 16
		}
		qh := questCard(m, s, st, &O, &H, th, sw, done, qx, y, qw, rowH, now)
		y += math.Max(rowH, qh) + 20
	} else if rowH > 0 {
		y += rowH + 20
	}
	if s.Notice != "" {
		for _, ln := range Wrap(m, s.Notice, FontSmallB, w, 2) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmallB, Color: T.Warning})
			y += lineH(FontSmallB)
		}
		y += 10
	}

	// 3. The games; progress beside them when there's room.
	side := 0.0
	if w >= 900 {
		side = 300
	}
	gw := w
	if side > 0 {
		gw = w - side - 20
	}
	top := y
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: th.GamesTitle(), Font: Font{Size: 17, Line: 24, Weight: 700}, Color: T.Text})
	if th.GameIntro != "" {
		O = append(O, Op{Kind: OpText, X: pad + m.Width(th.GamesTitle(), Font{Size: 17, Line: 24, Weight: 700}) + 12, Y: y + 5, Text: line1(m, th.GameIntro, FontSmall, gw-200), Font: FontSmall, Color: T.Text2})
	}
	y += 34
	var pop []Op
	var popH []Hit
	gy := gamesGrid(m, s, st, &O, &H, &pop, &popH, th, pad, y, gw)
	y = gy
	// 4. Progress, achievements and records.
	if side > 0 {
		sy := progressColumn(m, s, st, &O, &H, th, pad+gw+20, top, side, now)
		y = math.Max(y, sy)
	} else {
		y = progressColumn(m, s, st, &O, &H, th, pad, y+4, w, now)
	}

	// Controls for Don't Stand in the Fire.
	if th.Has(arcade.Fire) {
		y += 4
		mode, label := "Don't Stand in the Fire: move with WASD or the arrow keys, hold Space to attack the boss.", "Steer with the mouse"
		if s.Rec.Mouse {
			mode, label = "Don't Stand in the Fire: hold the left mouse button to steer, Space to attack the boss.", "Keyboard only"
		}
		lines := Wrap(m, mode, FontSmall, w-m.Width(label, FontSmallB)-50, 2)
		for i, ln := range lines {
			O = append(O, Op{Kind: OpText, X: pad, Y: y + 8 + float64(i)*lineH(FontSmall) - float64(len(lines)-1)*lineH(FontSmall)/2, Text: ln, Font: FontSmall, Color: T.Text2})
		}
		tavBtn(&O, &H, m, st, pad+w-m.Width(label, FontSmallB)-28, y, label, "mouse", "How you move in Don't Stand in the Fire", "")
		y += 44
	}

	// The mode picker draws on top and takes clicks first; a click
	// anywhere else closes it.
	if len(pop) > 0 {
		O = append(O, pop...)
		H = append(append(popH, Hit{X: pad - 400, Y: -1000, W: w + 800, H: y + 4000, Action: ActArcade, Index: hitIndex("modesclose"), URL: "modesclose"}), H...)
		// The page reaches past the picker, so its last mode can be
		// scrolled to and clicked (founder, 2026-12-14: Loremaster's
		// "3 Minutes" under the bottom row couldn't be clicked).
		for _, o := range pop {
			y = math.Max(y, o.Y+o.H+16)
		}
	}
	return O, H, y
}

// featuredCard: Endless Adventure, the flagship. Returns its height.
func featuredCard(m Measurer, s *ArcadeState, st UIState, O *[]Op, H *[]Hit, x, y, w float64, now time.Time) float64 {
	T := Theme
	h := 204.0
	hero := s.Rec.Hero
	hov := st.Hover.Action == ActArcade && st.Hover.Index == hitIndex("adventure")
	border := Color(0x2D2D3D)
	if hov {
		border = purpleLight
	}
	*O = append(*O, artOps("adventure", x, y, w, h, 12)...)
	*O = append(*O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: 0, Alpha: 0.001, Border: border, HasBorder: true})
	tx, tw := x+16, w-32
	if w >= 520 {
		tx = x + w*0.42
		tw = x + w - 16 - tx
	} else {
		// Narrow: the text sits on a shade over the art.
		*O = append(*O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: 0x0B0714, Alpha: 0.55})
	}
	ty := y + 16
	*O = append(*O, Op{Kind: OpText, X: tx, Y: ty, Text: "Featured", Font: FontSmallB, Color: purpleLight})
	ty += lineH(FontSmallB) + 2
	tf := Font{Size: 22, Line: 28, Weight: 800}
	*O = append(*O, Op{Kind: OpText, X: tx, Y: ty, Text: line1(m, "Endless Adventure", tf, tw), Font: tf, Color: 0xFFFFFF})
	ty += tf.Line + 4
	for _, ln := range Wrap(m, "Battle bosses. Collect loot. Get stronger. The adventure never ends.", FontSmall, tw, 2) {
		*O = append(*O, Op{Kind: OpText, X: tx, Y: ty, Text: ln, Font: FontSmall, Color: 0xDDD6EA})
		ty += lineH(FontSmall)
	}
	ty += 8
	if hero != nil {
		// The character, as saved (never invented).
		facts := fmt.Sprintf("Level %d raider  ·  Furthest: Tier %d", hero.Level, max(hero.BestTier, hero.Tier))
		if il := hero.ItemLevel(); il > 0 {
			facts = fmt.Sprintf("Level %d raider  ·  Item level %d  ·  Furthest: Tier %d", hero.Level, il, max(hero.BestTier, hero.Tier))
		}
		*O = append(*O, Op{Kind: OpText, X: tx, Y: ty, Text: line1(m, facts, FontSmallB, tw), Font: FontSmallB, Color: 0xF3E3B5})
	} else {
		cx := tx
		for _, f := range []string{"Persistent progression", "Loot and gear", "Boss encounters"} {
			fwid := m.Width(f, FontBadge) + 14
			if cx+fwid > tx+tw {
				break
			}
			*O = append(*O, disc(cx+3, ty+lineH(FontBadge)/2, 3, purpleLight, 0),
				Op{Kind: OpText, X: cx + 10, Y: ty, Text: f, Font: FontBadge, Color: 0xDDD6EA})
			cx += fwid + 10
		}
	}
	by := y + h - 48
	lbl := "Start Adventure"
	if hero != nil {
		lbl = "Continue Adventure"
	}
	bw := tavBtn(O, H, m, st, tx, by, lbl, "adventure", "Pick up from your checkpoint. Gear and levels carry over.", "primary")
	if hero != nil {
		cl := "My Character"
		if n := hero.NewCount(); n > 0 {
			cl = fmt.Sprintf("My Character (%d new)", n)
		} else if hero.Pending > 0 {
			cl = "My Character (upgrade!)"
		}
		if tx+bw+10+m.Width(cl, FontSmallB)+28 <= x+w-12 {
			tavBtn(O, H, m, st, tx+bw+10, by, cl, "hero", "Your gear, stats and loot", "")
		}
	}
	// The art is the way in too.
	*H = append(*H, Hit{X: x, Y: y, W: w, H: h - 56, Action: ActArcade, Index: hitIndex("adventure"), URL: "adventure", Tip: lbl})
	_ = T
	return h
}

// questCard: today's quest, in gold. Returns its height (minH: the row's).
func questCard(m Measurer, s *ArcadeState, st UIState, O *[]Op, H *[]Hit, th arcade.Theme, sw arcade.Sweat, done bool, x, y, w, minH float64, now time.Time) float64 {
	T := Theme
	// Height from what it holds: heading, game, goal, reward, best, button.
	aw0 := math.Min(120, w*0.32)
	goalN := float64(len(Wrap(m, sw.Goal, FontSmall, w-aw0-40, 2)))
	need := 14 + lineH(FontSmallB) + 6 + 26 + goalN*lineH(FontSmall) + 8 + lineH(FontSmallB) + 2 + 10 + 32 + 16
	if s.Rec.Rec(sw.Game).DailyBest[arcade.Day(now)] > 0 {
		need += lineH(FontBadge)
	}
	h := math.Max(minH, math.Max(need, aw0*0.8+24))
	*O = append(*O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: Mix(rewardGold, T.CardBg, 0.05), Border: Mix(rewardGold, T.CardBg, 0.55), HasBorder: true})
	// The reward chest, to the right.
	aw := aw0
	*O = append(*O, Op{Kind: OpImage, X: x + w - aw - 12, Y: y + h - aw*0.8 - 12, W: aw, H: aw * 0.8, Radius: 10, Text: art.Key("quest-chest")})
	tw := w - aw - 40
	ty := y + 14
	*O = append(*O, Op{Kind: OpText, X: x + 16, Y: ty, Text: line1(m, th.DailyName, FontSmallB, tw), Font: FontSmallB, Color: rewardGold})
	left := arcade.LeftText(now)
	if done {
		left = "Next quest in " + strings.TrimSuffix(left, " left")
	}
	*O = append(*O, Op{Kind: OpText, X: x + w - 14 - m.Width(left, FontBadge), Y: ty + 1, Text: left, Font: FontBadge, Color: T.Text2})
	ty += lineH(FontSmallB) + 6
	tf := Font{Size: 18, Line: 24, Weight: 700}
	*O = append(*O, Op{Kind: OpText, X: x + 16, Y: ty, Text: line1(m, th.GameName(sw.Game), tf, tw), Font: tf, Color: T.Text})
	ty += tf.Line + 2
	for _, ln := range Wrap(m, sw.Goal, FontSmall, tw, 2) {
		*O = append(*O, Op{Kind: OpText, X: x + 16, Y: ty, Text: ln, Font: FontSmall, Color: T.Text2})
		ty += lineH(FontSmall)
	}
	ty += 8
	if done {
		*O = append(*O, Op{Kind: OpText, X: x + 16, Y: ty, Text: "Quest complete  ·  +100 XP earned", Font: FontSmallB, Color: T.Success})
		return h
	}
	*O = append(*O, Op{Kind: OpText, X: x + 16, Y: ty, Text: "Reward: +100 XP", Font: FontSmallB, Color: rewardGold})
	ty += lineH(FontSmallB) + 2
	lbl := "Play Challenge"
	if b := s.Rec.Rec(sw.Game).DailyBest[arcade.Day(now)]; b > 0 {
		*O = append(*O, Op{Kind: OpText, X: x + 16, Y: ty, Text: line1(m, "Your best today: "+arcade.Pretty(sw.Game, b), FontBadge, tw), Font: FontBadge, Color: T.Text2})
		lbl = "Continue Challenge"
	}
	tavBtn(O, H, m, st, x+16, y+h-48, lbl, "daily:"+string(sw.Game), "Ranked: the same run for everyone today", "gold")
	return h
}

// gamesGrid: the game cards. The mode picker for an open card goes to
// pop/popH (drawn last, on top). Returns the y below the grid.
func gamesGrid(m Measurer, s *ArcadeState, st UIState, O *[]Op, H *[]Hit, pop *[]Op, popH *[]Hit, th arcade.Theme, x, y, w float64) float64 {
	T := Theme
	cols := 1
	switch {
	case w >= 760:
		cols = 3
	case w >= 560:
		cols = 2
	}
	if len(th.Games) < cols {
		cols = max(len(th.Games), 1)
	}
	cw := (w - float64(cols-1)*14) / float64(cols)
	artH := math.Min(math.Round(cw*0.38), 130)
	ch := artH + 150
	for i, g := range th.Games {
		cx := x + float64(i%cols)*(cw+14)
		cy := y + float64(i/cols)*(ch+14)
		cmd := "modes:" + string(g)
		hov := st.Hover.Action == ActArcade && (st.Hover.Index == hitIndex(cmd) || st.Hover.Index == hitIndex("card:"+string(g)))
		border := Color(0x2D2D3D)
		if hov || s.ModeFor == g {
			border = purpleLight
		}
		tavCard(O, cx, cy, cw, ch, border)
		*O = append(*O, artOps(th.GameArt(g), cx+1, cy+1, cw-2, artH, 11)...)
		*O = append(*O, gameGlyph(g, cx+12, cy+artH-14, 28)...)
		ty := cy + artH + 22
		*O = append(*O, Op{Kind: OpText, X: cx + 14, Y: ty, Text: line1(m, th.GameName(g), FontTitle, cw-28), Font: FontTitle, Color: T.Text})
		ty += lineH(FontTitle) + 2
		for _, ln := range Wrap(m, th.GameLine(g), FontSmall, cw-28, 2) {
			*O = append(*O, Op{Kind: OpText, X: cx + 14, Y: ty, Text: ln, Font: FontSmall, Color: T.Text2})
			ty += lineH(FontSmall)
		}
		r := s.Rec.Rec(g)
		meta := arcade.InfoOf(g).Duration
		if g == arcade.Flight {
			meta = "1–3 minutes"
		}
		if r.Best > 0 && r.Rules == arcade.RulesFor(g) {
			meta += "  ·  Best " + arcade.Pretty(g, r.Best)
		}
		if last := s.Rec.LastMode[g]; last != "" && modeLabel(th, g, last) != "" {
			meta += "  ·  Quick Play: " + modeLabel(th, g, last)
		}
		*O = append(*O, Op{Kind: OpText, X: cx + 14, Y: cy + ch - 70, Text: line1(m, meta, FontBadge, cw-28), Font: FontBadge, Color: T.Text3})
		by := cy + ch - 46
		if (g == arcade.NPC || g == arcade.Flight) && !arcade.Playable(g) {
			*O = append(*O, Op{Kind: OpText, X: cx + 14, Y: by + 8, Text: line1(m, "Its questions are being checked. Coming soon.", FontSmallB, cw-28), Font: FontSmallB, Color: T.Text3})
			continue
		}
		bx := cx + 14
		anchorY := by + 36
		if last := s.Rec.LastMode[g]; last != "" && modeLabel(th, g, last) != "" {
			// Quick Play: one click with the mode you chose last time.
			bw := tavBtn(O, H, m, st, bx, by, "Quick Play", "mode:"+last, "Play "+modeLabel(th, g, last)+", like last time", "primary")
			tavBtn(O, H, m, st, bx+bw+8, by, "Modes", cmd, "Choose a mode", "")
		} else {
			tavBtn(O, H, m, st, bx, by, th.PlayLabel(g), cmd, "Choose a mode", "primary")
		}
		// The card itself opens the modes too.
		*H = append(*H, Hit{X: cx, Y: cy, W: cw, H: ch - 54, Action: ActArcade, Index: hitIndex("card:" + string(g)), URL: cmd, Tip: th.PlayLabel(g)})
		if s.ModeFor == g {
			modePicker(m, st, pop, popH, th, g, bx, anchorY, math.Min(320, math.Max(cw-28, 280)))
		}
	}
	rows := (len(th.Games) + cols - 1) / cols
	return y + float64(rows)*(ch+14) + 6
}

// modePicker: the anchored panel listing a game's modes.
func modePicker(m Measurer, st UIState, O *[]Op, H *[]Hit, th arcade.Theme, g arcade.GameID, x, y, w float64) {
	T := Theme
	ms := GameModes(th, g)
	rh := 46.0
	h := 38 + rh*float64(len(ms)) + 6
	*O = append(*O, Op{Kind: OpRoundRect, X: x + 2, Y: y + 4, W: w, H: h, Radius: 12, Fill: 0x000000, Alpha: 0.35}, // shadow
		Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: 0x222231, Border: purpleLight, HasBorder: true},
		Op{Kind: OpText, X: x + 14, Y: y + 12, Text: line1(m, th.GameName(g)+": choose a mode", FontSmallB, w-28), Font: FontSmallB, Color: T.Text2})
	*H = append(*H, Hit{X: x, Y: y, W: w, H: h, Action: ActArcade, Index: hitIndex("modesnone"), URL: "modesnone"})
	ry := y + 36
	for _, md := range ms {
		c := "mode:" + md.Cmd
		hov := st.Hover.Action == ActArcade && st.Hover.Index == hitIndex(c)
		if hov {
			*O = append(*O, Op{Kind: OpRoundRect, X: x + 6, Y: ry, W: w - 12, H: rh - 4, Radius: 8, Fill: Mix(TokBrandAfkPurple, 0x222231, 0.25)})
		}
		*O = append(*O, Op{Kind: OpText, X: x + 16, Y: ry + 5, Text: md.Label, Font: FontSmallB, Color: T.Text},
			Op{Kind: OpText, X: x + 16, Y: ry + 5 + lineH(FontSmallB), Text: line1(m, md.Desc, FontBadge, w-32), Font: FontBadge, Color: T.Text2})
		*H = append([]Hit{{X: x + 6, Y: ry, W: w - 12, H: rh - 4, Action: ActArcade, Index: hitIndex(c), URL: c, Key: true, Tip: md.Desc}}, *H...)
		ry += rh
	}
}

// progressColumn: Your Progress, Recently Unlocked and the records.
// Returns the y below it.
func progressColumn(m Measurer, s *ArcadeState, st UIState, O *[]Op, H *[]Hit, th arcade.Theme, x, y, w float64, now time.Time) float64 {
	T := Theme
	head := Font{Size: 16, Line: 22, Weight: 700}
	// Your Progress.
	type un struct {
		a  xp.Achievement
		at int64
	}
	var got []un
	total := 0
	if st.XP != nil {
		for _, a := range xp.ArcadeAchievements() {
			total++
			if t, ok := st.XP.Unlocked[a.ID]; ok {
				got = append(got, un{a, t})
			}
		}
	}
	paid, cap := 0, xp.Arcade.Cap
	if st.XP != nil {
		paid, cap = st.XP.ArcadeSummary(now)
	}
	streak := s.Rec.QuestStreak(th.ID, now)
	rows := 2
	if streak > 0 {
		rows++
	}
	ph := 46 + float64(rows)*34 + 4
	tavCard(O, x, y, w, ph, 0x2D2D3D)
	*O = append(*O, Op{Kind: OpText, X: x + 14, Y: y + 12, Text: "Your Progress", Font: head, Color: T.Text})
	vp := "View progress ›"
	vw := m.Width(vp, FontSmallB)
	hov := st.Hover.Action == ActJourney && st.Hover.Index == -1
	col := purpleLight
	if hov {
		col = 0xFFFFFF
	}
	*O = append(*O, Op{Kind: OpText, X: x + w - 14 - vw, Y: y + 15, Text: vp, Font: FontSmallB, Color: col})
	*H = append(*H, Hit{X: x + w - 18 - vw, Y: y + 8, W: vw + 8, H: 28, Action: ActJourney, Index: -1, Key: true, Tip: "Your Journey: every achievement and reward"})
	ry := y + 46
	row := func(label, value string, frac float64, tip string) {
		*O = append(*O, Op{Kind: OpText, X: x + 14, Y: ry, Text: label, Font: FontSmall, Color: T.Text2},
			Op{Kind: OpText, X: x + w - 14 - m.Width(value, FontSmallB), Y: ry, Text: value, Font: FontSmallB, Color: T.Text})
		if frac >= 0 {
			bw := w - 28
			*O = append(*O, Op{Kind: OpRoundRect, X: x + 14, Y: ry + 20, W: bw, H: 4, Radius: 2, Fill: Mix(0xFFFFFF, T.CardBg, 0.08)},
				Op{Kind: OpRoundRect, X: x + 14, Y: ry + 20, W: math.Max(4, bw*math.Min(1, frac)), H: 4, Radius: 2, Fill: TokBrandAfkPurple})
		}
		if tip != "" {
			*H = append(*H, Hit{X: x + 8, Y: ry - 4, W: w - 16, H: 30, Tip: tip})
		}
		ry += 34
	}
	frac := 0.0
	if total > 0 {
		frac = float64(len(got)) / float64(total)
	}
	row("Achievements", fmt.Sprintf("%d / %d", len(got), total), frac, "")
	row("Side Quests XP today", fmt.Sprintf("%d / %d XP", paid, cap), float64(paid)/math.Max(1, float64(cap)), fmt.Sprintf("Side Quests pay up to %d XP a day; today's quest pays +100 on top.", cap))
	if streak > 0 {
		row(strings.TrimPrefix(th.DailyName, "Today's ")+" streak", fmt.Sprintf("%d %s", streak, map[bool]string{true: "day", false: "days"}[streak == 1]), -1, "Days in a row you've completed the daily quest")
	}
	y += ph + 14

	// Recently Unlocked: the four newest, as badges.
	sort.Slice(got, func(i, j int) bool { return got[i].at > got[j].at })
	rh := 150.0
	if len(got) == 0 {
		rh = 76
	}
	tavCard(O, x, y, w, rh, 0x2D2D3D)
	*O = append(*O, Op{Kind: OpText, X: x + 14, Y: y + 12, Text: "Recently Unlocked", Font: head, Color: T.Text})
	if total > 0 {
		va := "View all ›"
		vw := m.Width(va, FontSmallB)
		*O = append(*O, Op{Kind: OpText, X: x + w - 14 - vw, Y: y + 15, Text: va, Font: FontSmallB, Color: purpleLight})
		*H = append(*H, Hit{X: x + w - 18 - vw, Y: y + 8, W: vw + 8, H: 28, Action: ActJourney, Index: 10 + 2, Key: true, Tip: "Every achievement"})
	}
	if len(got) == 0 {
		*O = append(*O, Op{Kind: OpText, X: x + 14, Y: y + 44, Text: line1(m, "Your first achievement is one game away.", FontSmall, w-28), Font: FontSmall, Color: T.Text2})
	} else {
		n := min(4, len(got))
		bwid := (w - 28) / 4
		for i := 0; i < n; i++ {
			g := got[i]
			bx := x + 14 + float64(i)*bwid
			cx := bx + bwid/2
			*O = append(*O, AchievementBadge(g.a.ID, cx, y+70, 46)...)
			ny := y + 100
			for _, ln := range Wrap(m, g.a.Name, FontBadge, bwid-6, 2) {
				*O = append(*O, Op{Kind: OpText, X: cx - m.Width(ln, FontBadge)/2, Y: ny, Text: ln, Font: FontBadge, Color: T.Text})
				ny += lineH(FontBadge) - 1
			}
			tip := g.a.Desc
			if g.at > 0 {
				tip += "  ·  Unlocked " + time.Unix(g.at, 0).UTC().Format("Jan 2")
			}
			*H = append(*H, Hit{X: bx, Y: y + 44, W: bwid, H: rh - 48, Tip: tip})
		}
	}
	y += rh + 14

	// Hall of Legends: real personal records; rankings when verified.
	name := th.BoardName
	if name == "" {
		name = "Your records"
	}
	recs := 0
	for _, g := range th.Games {
		if r := s.Rec.Rec(g); r.Best > 0 {
			recs++
		}
	}
	lh := 46 + float64(len(th.Games))*24 + lineH(FontBadge) + 12
	if len(Wrap(m, "Leaderboards open once scores can be verified.", FontBadge, w-28, 2)) > 1 {
		lh += lineH(FontBadge)
	}
	tavCard(O, x, y, w, lh, 0x2D2D3D)
	*O = append(*O, Op{Kind: OpText, X: x + 14, Y: y + 12, Text: name, Font: head, Color: T.Text})
	ry = y + 44
	for _, g := range th.Games {
		r := s.Rec.Rec(g)
		v := "No record yet"
		vc := T.Text3
		if r.Best > 0 {
			v, vc = "Best "+arcade.Pretty(g, r.Best), rewardGold
			if r.Answered > 0 {
				v += fmt.Sprintf("  ·  %.0f%%", 100*float64(r.Correct)/float64(r.Answered))
			}
		} else if r.PrevBest > 0 {
			// The best before a rules change (audit v0.86: "No record yet"
			// over a 59,205), shown as such until a new one.
			v, vc = "Best "+arcade.Pretty(g, r.PrevBest)+" (earlier rules)", T.Text2
		}
		*O = append(*O, Op{Kind: OpText, X: x + 14, Y: ry, Text: line1(m, th.GameName(g), FontSmall, w*0.55), Font: FontSmall, Color: T.Text2},
			Op{Kind: OpText, X: x + w - 14 - m.Width(v, FontSmallB), Y: ry, Text: v, Font: FontSmallB, Color: vc})
		ry += 24
	}
	foot := Wrap(m, "Leaderboards open once scores can be verified.", FontBadge, w-28, 2)
	for i, ln := range foot {
		*O = append(*O, Op{Kind: OpText, X: x + 14, Y: ry + 2 + float64(i)*lineH(FontBadge), Text: ln, Font: FontBadge, Color: T.Text3})
	}
	_ = recs
	return y + lh + float64(len(foot)-1)*lineH(FontBadge) + 14
}

// ModeMenuBottom: the bottom of the open mode picker in content
// coordinates (0 when none is open), so the overlay can scroll it into
// view when it opens.
func ModeMenuBottom(L Layout) float64 {
	b := 0.0
	for _, h := range L.Hits {
		if h.InContent && h.Action == ActArcade && strings.HasPrefix(h.URL, "mode:") {
			b = math.Max(b, h.Y+h.H)
		}
	}
	return b
}
