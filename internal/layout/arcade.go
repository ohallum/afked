package layout

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"afked/internal/arcade"
	"afked/internal/briefing"
	"afked/internal/xp"
)

// AFK Arcade (founder handoff "AFK Arcade", 2026-12-13): the landing page
// (level, The Daily Sweat, the games, personal bests, recent unlocks), a
// game on screen, and the results. AFKed's own look: near-black, electric
// purple, no childish mobile-game styling; every picture here is drawn
// from shapes (no third-party art).

const (
	arcFire   Color = 0xFF4D2E
	arcWarn   Color = 0xFF9A3C
	arcPlayer Color = 0xA78BFA
)

var arcTitle = Font{Size: 22, Line: 28, Weight: 800}

func buildArcade(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, now time.Time) Layout {
	s := st.Arcade
	if s == nil {
		s = &ArcadeState{}
	}
	if s.Rec == nil {
		s.Rec = arcade.NewRecords()
	}
	if s.Screen == "play" {
		return arcadePlay(b, st, s, m, width, maxH, now)
	}
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 14
	th := arcade.ThemeByID(s.Theme)
	setArcAccent(th)
	title, tcol := th.Name, T.Text
	if th.ID != "" {
		title, tcol = strings.ToUpper(th.Name), Color(th.Accent) // the handoff's header: THE TAVERN
	}
	if s.Screen == "result" {
		title, tcol = th.GameName(s.Game), T.Text
	}
	switch s.Screen {
	case "raidpick":
		title, tcol = "Practice Arena", T.Text
	case "hero":
		title, tcol = "Your raider", T.Text
	case "camp":
		title, tcol = "Raid camp", T.Text
	}
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, title, arcTitle, inner-150), Font: arcTitle, Color: tcol})
	if th.Exit != "" && s.Screen != "result" {
		// Back to Azeroth: the game's briefing.
		bw := m.Width(th.Exit, FontSmallB) + 26
		arcBtn(&L.Header, &L.Hits, m, st, pad+inner-bw, y-2, th.Exit, "exit", "Back to your briefing", false)
	}
	y += 30
	sub := th.Tagline
	if s.Screen == "result" {
		dn := strings.TrimPrefix(strings.TrimPrefix(th.DailyName, "Today's "), "The ")
		sub = map[bool]string{true: "Ranked: today's " + strings.ToLower(dn), false: "Practice: doesn't count for rankings"}[s.Res.Daily]
		if s.Game == arcade.Fire && s.Res.Daily {
			sub = "Ranked Gauntlet: today's raid, the same for everyone"
		}
	}
	if s.Screen == "hero" || s.Screen == "camp" {
		sub = "Endless Adventure: gear, levels and upgrades carry over between runs"
	} else if s.Res.Raid != nil && s.Res.Raid.Adventure && s.Screen == "result" {
		sub = "Endless Adventure: back to your checkpoint, keep your loot"
	} else if s.Screen == "raidpick" {
		sub = th.GameName(arcade.Fire) + ": practise any encounter you've reached"
	} else if s.Screen == "result" && s.Res.Practice {
		sub = "Practice Arena: doesn't count for rankings"
	}
	L.Header = append(L.Header, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, sub, FontSmall, inner), Font: FontSmall, Color: T.Text2})
	y += lineH(FontSmall) + 12
	headerH := y
	var O []Op
	var H []Hit
	var h float64
	if s.Screen == "hero" {
		O, H, h = heroView(m, s, st, pad, inner)
	} else if s.Screen == "camp" && s.Fire != nil {
		O, H, h = campView(m, s, st, pad, inner)
	} else if s.Screen == "raidpick" {
		O, H, h = raidPick(m, s, st, pad, inner)
	} else if s.Screen == "result" {
		O, H, h = arcadeResult(m, s, st, pad, inner, now)
	} else {
		O, H, h = arcadeLanding(m, s, st, pad, inner, now, b.GameKey)
	}
	for i := range H {
		H[i].InContent = true
	}
	L.Content = O
	L.Hits = append(L.Hits, H...)
	L.ContentH = h + 12
	total := math.Min(maxH, headerH+L.ContentH+8)
	L.H, L.ViewY, L.ViewH = total, headerH, total-headerH
	L.MaxScroll = math.Max(0, L.ContentH-L.ViewH)
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

// arcBtn draws a button and its hit; returns its width.
func arcBtn(O *[]Op, H *[]Hit, m Measurer, st UIState, x, y float64, label, cmd, tip string, primary bool) float64 {
	T := Theme
	f := FontSmallB
	w := m.Width(label, f) + 26
	hov := st.Hover.Action == ActArcade && st.Hover.Index == hitIndex(cmd)
	fill, col := Mix(0xFFFFFF, T.CardBg, 0.06), T.Text
	if primary {
		fill, col = arcAccent, 0xFFFFFF
		if arcAccent != TokBrandAfkPurple {
			col = 0x1A1206 // dark text on gold
		}
		if hov {
			fill = Mix(0xFFFFFF, arcAccent, 0.14)
		}
	} else if hov {
		fill = T.CardHover
	}
	*O = append(*O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: 32, Radius: 16, Fill: fill, Border: T.Divider, HasBorder: !primary},
		Op{Kind: OpText, X: x + 13, Y: y + (32-lineH(f))/2, Text: label, Font: f, Color: col})
	*H = append(*H, Hit{X: x, Y: y, W: w, H: 32, Action: ActArcade, Index: hitIndex(cmd), URL: cmd, Key: true, Tip: tip})
	return w
}

// hitIndex: a stable number per command (hover styling).
func hitIndex(cmd string) int {
	h := 7
	for _, r := range cmd {
		h = h*31 + int(r)
	}
	if h < 0 {
		h = -h
	}
	return h % 1000003
}

// arcAccent: the Side Quests theme's accent (AFKed purple, or The
// Tavern's antique gold), set per build (the UI draws on one thread).
var arcAccent Color = TokBrandAfkPurple

func setArcAccent(th arcade.Theme) {
	arcAccent = TokBrandAfkPurple
	if th.Accent != 0 {
		arcAccent = Color(th.Accent)
	}
}

func arcCard(O *[]Op, x, y, w, h float64, accent bool) {
	T := Theme
	border := T.Divider
	fill := T.CardBg
	if accent {
		border = Mix(arcAccent, T.CardBg, 0.6)
		fill = Mix(arcAccent, T.CardBg, 0.08)
	}
	*O = append(*O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: h, Radius: 12, Fill: fill, Border: border, HasBorder: true})
}

func arcadeLanding(m Measurer, s *ArcadeState, st UIState, pad, w float64, now time.Time, gameKey string) ([]Op, []Hit, float64) {
	T := Theme
	th := arcade.ThemeByID(s.Theme)
	setArcAccent(th)
	var O []Op
	var H []Hit
	y := 0.0
	day := arcade.Day(now)
	sw := arcade.SweatForTheme(th, day)
	done := s.Rec.QuestDoneToday(th.ID, now)
	paid, cap := 0, xp.Arcade.Cap
	if st.XP != nil {
		paid, cap = st.XP.ArcadeSummary(now)
	}
	xpLeft := max(cap-paid, 0)
	if !done && sw.Game != "" {
		xpLeft += xp.Arcade.Sweat
	}
	if th.ID != "" {
		// The theme's welcome (The Tavern handoff §4): a line, then the
		// streak, today's quest, a personal best and the XP to earn, with a
		// restrained hearth glow.
		hh := 92.0
		arcCard(&O, pad, y, w, hh, true)
		flick := 0.0
		if !st.ReduceMotion {
			flick = 0.03 * math.Sin(float64(now.UnixMilli()%6283)/1000*2)
		}
		for k, r := range []float64{90, 64, 40} {
			O = append(O, disc(pad+w-40, y+hh+6, r, Color(th.Accent2), 0.05+0.03*float64(k)+flick))
		}
		O = append(O, Op{Kind: OpRoundRect, X: pad + w - 140, Y: y + hh, W: 140, H: 30, Fill: T.PanelBg}) // the glow stays in the card
		O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 14, Text: line1(m, arcade.Line(th.Welcome, now.YearDay()), FontHeadline, w-32), Font: FontHeadline, Color: T.Text})
		best := 0
		for _, g := range th.Games {
			if g == arcade.Flight {
				best = s.Rec.Rec(g).Best
			}
		}
		stats := []string{fmt.Sprintf("Streak %d", s.Rec.QuestStreak(th.ID, now))}
		if done {
			stats = append(stats, "Quest complete")
		} else if sw.Game != "" {
			stats = append(stats, "Quest available")
		}
		if best > 0 {
			stats = append(stats, "Best "+arcade.Pretty(arcade.Flight, best))
		}
		stats = append(stats, fmt.Sprintf("%d XP to earn today", xpLeft))
		cx := pad + 16
		for _, t := range stats {
			cw := m.Width(t, FontSmallB) + 20
			if cx+cw > pad+w-16 {
				break
			}
			O = append(O, Op{Kind: OpRoundRect, X: cx, Y: y + 48, W: cw, H: 26, Radius: 13, Fill: Mix(Color(th.Accent), T.CardBg, 0.12), Border: Mix(Color(th.Accent), T.CardBg, 0.4), HasBorder: true},
				Op{Kind: OpText, X: cx + 10, Y: y + 48 + (26-lineH(FontSmallB))/2, Text: t, Font: FontSmallB, Color: Color(th.Accent2)})
			cx += cw + 8
		}
		y += hh + 14
	}
	// Level and XP (the one AFKed level, unchanged).
	if st.XP != nil && st.XP.Enabled {
		x := *st.XP
		need := xp.Need(x.Level)
		arcCard(&O, pad, y, w, 74, false)
		lv := fmt.Sprintf("Level %d", x.Level)
		O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 12, Text: lv, Font: FontTitle, Color: T.Text},
			Op{Kind: OpText, X: pad + 24 + m.Width(lv, FontTitle), Y: y + 14, Text: xp.RankAt(x.Level).Name, Font: FontSmall, Color: T.Text2})
		right := fmt.Sprintf("Side Quests XP today %d / %d", paid, cap)
		O = append(O, Op{Kind: OpText, X: pad + w - 16 - m.Width(right, FontSmall), Y: y + 14, Text: right, Font: FontSmall, Color: T.Text2})
		bw := w - 32
		frac := 0.0
		if need > 0 {
			frac = math.Min(1, float64(x.Cycle)/float64(need))
		}
		O = append(O, Op{Kind: OpRoundRect, X: pad + 16, Y: y + 42, W: bw, H: 8, Radius: 4, Fill: Mix(0xFFFFFF, T.CardBg, 0.08)},
			Op{Kind: OpRoundRect, X: pad + 16, Y: y + 42, W: math.Max(8, bw*frac), H: 8, Radius: 4, Fill: TokBrandAfkPurple})
		nx := fmt.Sprintf("%s / %s XP", commaInt(x.Cycle), commaInt(need))
		O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 54, Text: nx, Font: FontBadge, Color: T.Text2})
		y += 74 + 12
	}
	// The daily (The Daily Sweat, Today's Tavern Quest).
	if sw.Game != "" {
		ch := 132.0
		arcCard(&O, pad, y, w, ch, true)
		O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 12, Text: th.DailyName, Font: FontTitle, Color: T.Text})
		left := arcade.LeftText(now)
		O = append(O, Op{Kind: OpText, X: pad + w - 16 - m.Width(left, FontSmall), Y: y + 14, Text: left, Font: FontSmall, Color: T.Text2})
		O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 38, Text: line1(m, th.GameName(sw.Game)+": "+sw.Goal, FontHeadline, w-32), Font: FontHeadline, Color: arcAccent})
		meta := []string{"+100 XP", "Ranked: the same for everyone"}
		if b := s.Rec.Rec(sw.Game).DailyBest[day]; b > 0 {
			meta = append(meta, "Your best today "+arcade.Pretty(sw.Game, b))
		}
		if k := s.Rec.QuestStreak(th.ID, now); k > 0 {
			meta = append(meta, fmt.Sprintf("Streak %d %s", k, map[bool]string{true: "day", false: "days"}[k == 1]))
		}
		O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 62, Text: line1(m, strings.Join(meta, "  ·  "), FontSmall, w-32), Font: FontSmall, Color: T.Text2})
		if done {
			O = append(O, Op{Kind: OpText, X: pad + 16, Y: y + 92, Text: "Done for today. A new one comes at midnight UTC.", Font: FontSmallB, Color: T.Success})
		} else {
			bw := arcBtn(&O, &H, m, st, pad+16, y+86, "Play today's run", "daily:"+string(sw.Game), "Ranked: the day's challenge, the same run for everyone", true)
			O = append(O, Op{Kind: OpText, X: pad + 30 + bw, Y: y + 94, Text: line1(m, th.DailyNew, FontSmall, w-bw-50), Font: FontSmall, Color: T.Text2})
		}
		y += ch + 16
	}
	if s.Notice != "" {
		for _, ln := range Wrap(m, s.Notice, FontSmallB, w, 2) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmallB, Color: T.Warning})
			y += lineH(FontSmallB)
		}
		y += 8
	}
	// The games.
	cols := 1
	if w >= 640 {
		cols = 2
	}
	gw := (w - float64(cols-1)*12) / float64(cols)
	gh := 150.0
	for i, id := range th.Games {
		g := arcade.InfoOf(id)
		col := i % cols
		if col == 0 && i > 0 {
			y += gh + 12
		}
		gx := pad + float64(col)*(gw+12)
		arcCard(&O, gx, y, gw, gh, false)
		O = append(O, gameGlyph(g.ID, gx+16, y+14, 34)...)
		tx := gx + 62
		O = append(O, Op{Kind: OpText, X: tx, Y: y + 12, Text: line1(m, th.GameName(id), FontTitle, gw-78), Font: FontTitle, Color: T.Text},
			Op{Kind: OpText, X: tx, Y: y + 34, Text: line1(m, th.GameLine(id), FontSmall, gw-78), Font: FontSmall, Color: T.Text2})
		r := s.Rec.Rec(g.ID)
		best := "No record yet"
		if r.Best > 0 && r.Rules == arcade.RulesFor(g.ID) {
			best = "Best " + arcade.Pretty(g.ID, r.Best)
		}
		meta := best + "  ·  " + g.Duration
		if r.Answered > 0 {
			meta += fmt.Sprintf("  ·  %.0f%% right", 100*float64(r.Correct)/float64(r.Answered))
		} else if g.ID == arcade.NPC || g.ID == arcade.Flight {
			if b := arcade.BankOf(g.ID); b != nil {
				meta += "  ·  " + b.Edition
			}
		}
		O = append(O, Op{Kind: OpText, X: tx, Y: y + 62, Text: line1(m, meta, FontSmall, gw-78), Font: FontSmall, Color: T.Text2})
		by := y + gh - 46
		if (g.ID == arcade.NPC || g.ID == arcade.Flight) && !arcade.Playable(g.ID) {
			O = append(O, Op{Kind: OpText, X: tx, Y: by + 8, Text: line1(m, "Its questions are being checked. Coming soon.", FontSmallB, gw-78), Font: FontSmallB, Color: T.Text3})
			continue
		}
		bx := tx
		rk, pk := "Ranked", "A fresh run that doesn't count for rankings"
		if g.ID == arcade.Fire {
			rk, pk = "Ranked Gauntlet", "Practice Arena: any encounter you've reached"
		}
		bx += arcBtn(&O, &H, m, st, bx, by, rk, "daily:"+string(g.ID), "Today's raid: the same for everyone, your best counts", true) + 8
		if arcade.BankOf(g.ID).Quiz() {
			// Pick the flight you're on: questions until you land.
			for _, f := range arcade.Flights {
				lbl := fmt.Sprintf("%.0f min", f.Seconds/60)
				bx += arcBtn(&O, &H, m, st, bx, by, lbl, fmt.Sprintf("practice:%s:%.0f", g.ID, f.Seconds), "Practice on a "+strings.ToLower(f.Name)+": questions until you land", false) + 6
			}
			continue
		}
		arcBtn(&O, &H, m, st, bx, by, "Practice", "practice:"+string(g.ID), pk, false)
	}
	y += gh + 12
	if th.Has(arcade.Fire) {
		y += adventureCard(m, s, st, &O, &H, pad, y, w) + 20
	} else {
		y += 8
	}
	// Hall of Legends: your records (global rankings need the score server).
	if th.BoardName != "" {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: th.BoardName, Font: FontTitle, Color: arcAccent})
		y += lineH(FontTitle) + 6
		for _, id := range th.Games {
			r := s.Rec.Rec(id)
			v := "No record yet"
			if r.Best > 0 {
				v = arcade.Pretty(id, r.Best)
				if r.Answered > 0 {
					v += fmt.Sprintf("  ·  %.0f%% accuracy", 100*float64(r.Correct)/float64(r.Answered))
				}
			}
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: th.GameName(id), Font: FontSmall, Color: T.Text2},
				Op{Kind: OpText, X: pad + w - m.Width(v, FontSmallB), Y: y, Text: v, Font: FontSmallB, Color: T.Text})
			y += lineH(FontSmall) + 6
		}
		for _, ln := range Wrap(m, "Your personal bests. Daily, weekly and all-time rankings open once ranked scores can be checked on AFKed's server.", FontSmall, w, 2) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text3})
			y += lineH(FontSmall)
		}
		y += 16
	}
	// The other Side Quests stay one tap away.
	if th.ID != "" {
		arcBtn(&O, &H, m, st, pad, y, "All Side Quests ›", "theme:", "Every Side Quests game", false)
		y += 46
	} else if t := arcade.ThemeFor(gameKey); t.ID != "" {
		arcBtn(&O, &H, m, st, pad, y, t.Name+" ›", "theme:"+t.ID, t.Tagline, true)
		y += 46
	}
	// Recently unlocked.
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Recently unlocked", Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 6
	type un struct {
		name string
		at   int64
	}
	var got []un
	total, have := 0, 0
	if st.XP != nil {
		for _, a := range xp.ArcadeAchievements() {
			total++
			if t, ok := st.XP.Unlocked[a.ID]; ok {
				have++
				got = append(got, un{a.Name, t})
			}
		}
	}
	sort.Slice(got, func(i, j int) bool { return got[i].at > got[j].at })
	if len(got) == 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Your first Side Quests achievement is one game away.", Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 4
	}
	for i, g := range got {
		if i == 4 {
			break
		}
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "✓ " + g.name, Font: FontSmallB, Color: T.Text})
		y += lineH(FontSmallB) + 4
	}
	if total > 0 {
		O = append(O, Op{Kind: OpText, X: pad, Y: y + 2, Text: fmt.Sprintf("%d of %d Side Quests achievements · see them all in Your Journey", have, total), Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 8
	}
	// Controls.
	y += 10
	mode := "Don't Stand in the Fire: move with WASD or the arrow keys"
	label := "Steer with the mouse instead"
	if s.Rec.Mouse {
		mode, label = "Don't Stand in the Fire: hold the left mouse button to steer (keys work too)", "Use the keyboard only"
	}
	for _, ln := range Wrap(m, mode, FontSmall, w, 2) {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	arcBtn(&O, &H, m, st, pad, y+6, label, "mouse", "How you move in Don't Stand in the Fire", false)
	y += 46
	return O, H, y
}

func commaInt(n int) string { return strings.TrimSuffix(arcade.Pretty(arcade.Loot, n), " gold") }

// arcadePlay: a run on screen. Everything is in the header (no scrolling)
// so the pointer maps straight onto the arena.
func arcadePlay(b briefing.Briefing, st UIState, s *ArcadeState, m Measurer, width, maxH float64, now time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	y += 12
	var O []Op
	var H []Hit
	th := arcade.ThemeByID(s.Theme)
	setArcAccent(th)
	O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, th.GameName(s.Game), FontTitle, inner-190), Font: FontTitle, Color: T.Text})
	qx := pad + inner
	qx -= m.Width("Quit", FontSmallB) + 26
	arcBtn(&O, &H, m, st, qx, y-4, "Quit", "quit", "Leave this run (nothing is recorded)", false)
	pl := "Pause"
	if s.Paused {
		pl = "Resume"
	}
	qx -= m.Width(pl, FontSmallB) + 26 + 8
	arcBtn(&O, &H, m, st, qx, y-4, pl, "pause", "Esc", false)
	y += 32
	if s.Fire != nil {
		ho, hh := raidHUD(m, s, pad, y, inner, st.ReduceMotion)
		O = append(O, ho...)
		y += hh + 4
	} else {
		hud := arcadeHUD(s)
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, hud, FontSmallB, inner), Font: FontSmallB, Color: TokAccent})
		y += lineH(FontSmallB) + 10
	}
	avail := math.Max(200, maxH-y-16)
	var ah float64
	var game []Op // the arena and what's in it, drawn under the header
	switch {
	case s.Trivia != nil:
		var to []Op
		var th []Hit
		to, th, ah = triviaView(m, s, st, pad, y, inner, avail)
		O, H = append(O, to...), append(H, th...)
		s.Arena = [4]float64{}
	case s.Loot != nil:
		aw := inner
		if aw > avail/8.9*arcade.BagW {
			aw = avail / 8.9 * arcade.BagW
		}
		a := [4]float64{pad + (inner-aw)/2, y, aw, math.Min(avail, aw/arcade.BagW*8.9)}
		s.Arena = a
		lo, lh := lootView(m, s, st, a)
		O = append(O, lo...)
		H = append(H, lh...)
		ah = a[3]
	default:
		side := math.Min(inner, avail)
		a := [4]float64{pad + (inner-side)/2, y, side, side}
		s.Arena = a
		if s.Fire != nil {
			game = append(game, raidView(m, s, a, st.ReduceMotion)...)
			game = append(game, raidLootView(m, s.Fire, a, st.ReduceMotion)...)
		} else {
			game = append(game, aimView(m, s, a)...)
		}
		// Mask anything drawn past the arena (beams, rings) with the panel;
		// the header, title and HUD are drawn over the mask.
		game = append(game, arenaMask(a, width, maxH)...)
		ah = side
	}
	L.Arcade = s.Arena
	total := math.Min(maxH, y+ah+16)
	// Ready / paused veils.
	if s.Ready > 0 && (s.Trivia == nil || s.Trivia.Quiz) {
		a := s.Arena
		if s.Trivia != nil {
			a = [4]float64{pad, y, inner, math.Max(160, ah)}
		}
		word := "Ready…"
		if s.Ready < 0.5 {
			word = "Go!"
		}
		f := Font{Size: 34, Line: 40, Weight: 800}
		O = append(O, Op{Kind: OpRoundRect, X: a[0], Y: a[1], W: a[2], H: a[3], Radius: 10, Fill: 0x000000, Alpha: 0.45},
			Op{Kind: OpText, X: a[0] + (a[2]-m.Width(word, f))/2, Y: a[1] + a[3]/2 - 20, Text: word, Font: f, Color: 0xFFFFFF})
		hint := arcadeHint(s)
		O = append(O, Op{Kind: OpText, X: a[0] + (a[2]-m.Width(hint, FontSmall))/2, Y: a[1] + a[3]/2 + 26, Text: line1(m, hint, FontSmall, a[2]-20), Font: FontSmall, Color: 0xE5E5F0})
	}
	if s.Paused {
		f := Font{Size: 28, Line: 34, Weight: 800}
		O = append(O, Op{Kind: OpRoundRect, X: 1, Y: y - 4, W: width - 2, H: total - y, Fill: 0x000000, Alpha: 0.55},
			Op{Kind: OpText, X: (width - m.Width("Paused", f)) / 2, Y: y + 60, Text: "Paused", Font: f, Color: 0xFFFFFF})
		bx := (width - 220) / 2
		bx += arcBtn(&O, &H, m, st, bx, y+108, "Resume", "pause", "Esc", true) + 10
		arcBtn(&O, &H, m, st, bx, y+108, "Quit run", "quit", "Leave this run (nothing is recorded)", false)
	}
	L.Header = append(append(game, L.Header...), O...)
	L.Hits = append(H, L.Hits...)
	L.H, L.ViewY, L.ViewH = total, total, 0
	L.Panel = []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: width, H: total, Radius: T.Radius, Fill: T.PanelBg, Border: T.PanelBorder, HasBorder: true}}
	return L
}

func arcadeHint(s *ArcadeState) string {
	switch {
	case s.Fire != nil:
		if s.Rec.Mouse {
			return "Hold the mouse button to steer · WASD works too · Esc pauses"
		}
		return "WASD or arrow keys · stay out of the orange · Esc pauses"
	case s.Aim != nil:
		return "Click the targets · misses cost 25 · 30 seconds"
	case s.Loot != nil:
		return "Drag loot into the bag · R or right-click rotates · 60 seconds"
	case s.Trivia != nil && s.Trivia.Quiz:
		return "Answer before each clock runs out · keys 1–4 · questions until you land"
	}
	return ""
}

func arcadeHUD(s *ArcadeState) string {
	switch {
	case s.Aim != nil:
		a := s.Aim
		return fmt.Sprintf("%.0f s left  ·  %s  ·  %.0f%% accuracy  ·  streak %d", math.Max(0, arcade.AimLength-a.T()), arcade.Pretty(arcade.Aim, a.Score), a.Accuracy(), a.Streak)
	case s.Loot != nil:
		l := s.Loot
		if s.Notice != "" {
			return s.Notice
		}
		return fmt.Sprintf("%.0f s left  ·  %s in the bag  ·  drag or click to move · R / right-click turns", math.Max(0, arcade.LootLength-l.T()), arcade.Pretty(arcade.Loot, l.Value()))
	case s.Trivia != nil && s.Trivia.Quiz:
		t := s.Trivia
		l := int(t.Left())
		when := fmt.Sprintf("Landing in %d:%02d", l/60, l%60)
		if t.Left() <= 0 {
			when = "Last question" // time's up: this one still counts
		}
		return fmt.Sprintf("%s  ·  %d pts  ·  %d right  ·  streak %d", when, t.Score, t.Result().Correct, t.Streak)
	case s.Trivia != nil:
		t := s.Trivia
		return fmt.Sprintf("Mystery %d of %d  ·  %d pts  ·  %.0f s", min(t.Cur+1, len(t.Qs)), len(t.Qs), t.Score, float64(t.Tick)*arcade.Tick)
	}
	return ""
}

func arenaMask(a [4]float64, width, maxH float64) []Op {
	f := Theme.PanelBg
	top, bot := 1.0, maxH-1
	return []Op{
		{Kind: OpRoundRect, X: 1, Y: top, W: a[0] - 1, H: bot - top, Fill: f},
		{Kind: OpRoundRect, X: a[0] + a[2], Y: top, W: width - 1 - a[0] - a[2], H: bot - top, Fill: f},
		{Kind: OpRoundRect, X: a[0], Y: top, W: a[2], H: a[1] - top, Fill: f},
		{Kind: OpRoundRect, X: a[0], Y: a[1] + a[3], W: a[2], H: bot - a[1] - a[3], Fill: f},
	}
}

// circle as a rounded rect.
func disc(x, y, r float64, c Color, alpha float64) Op {
	return Op{Kind: OpRoundRect, X: x - r, Y: y - r, W: 2 * r, H: 2 * r, Radius: r, Fill: c, Alpha: alpha}
}

func ring(x, y, r float64, c Color, w, alpha float64) Op {
	var pts []float64
	for i := 0; i <= 48; i++ {
		t := 2 * math.Pi * float64(i) / 48
		pts = append(pts, x+r*math.Cos(t), y+r*math.Sin(t))
	}
	return Op{Kind: OpStroke, Pts: pts, Color: c, W: w, Alpha: alpha}
}

func aimView(m Measurer, s *ArcadeState, a [4]float64) []Op {
	T := Theme
	g := s.Aim
	t := g.T()
	S := a[2]
	O := []Op{{Kind: OpRoundRect, X: a[0], Y: a[1], W: S, H: S, Radius: 10, Fill: 0x0D0B14, Border: Mix(TokBrandAfkPurple, T.CardBg, 0.4), HasBorder: true}}
	for _, tg := range g.Targets {
		x, y := tg.At(t)
		cx, cy, r := a[0]+x*S, a[1]+y*S, tg.R*S
		life := math.Max(0, math.Min(1, (tg.Expire-t)/(tg.Expire-tg.Born)))
		O = append(O, disc(cx, cy, r, TokBrandAfkPurple, 0), disc(cx, cy, r*0.66, 0x0D0B14, 0), disc(cx, cy, r*0.36, 0xFFFFFF, 0),
			ring(cx, cy, r+4, 0xFFFFFF, 2, 0.15+0.6*life))
	}
	if g.FlashT >= 0 && t-g.FlashT < 0.35 {
		fx, fy := a[0]+g.FlashX*S, a[1]+g.FlashY*S
		if g.FlashHit {
			O = append(O, Op{Kind: OpText, X: fx + 8, Y: fy - 22, Text: "+" + fmt.Sprint(arcade.AimHit), Font: FontSmallB, Color: T.Success})
		} else {
			O = append(O, Op{Kind: OpStroke, Pts: []float64{fx - 6, fy - 6, fx + 6, fy + 6}, Color: T.Danger, W: 2}, Op{Kind: OpStroke, Pts: []float64{fx - 6, fy + 6, fx + 6, fy - 6}, Color: T.Danger, W: 2})
		}
	}
	return O
}

func lootView(m Measurer, s *ArcadeState, st UIState, a [4]float64) ([]Op, []Hit) {
	T := Theme
	l := s.Loot
	g := LootGeomFor(a)
	var O []Op
	var H []Hit
	// The bag.
	O = append(O, Op{Kind: OpRoundRect, X: g.Bag[0] - 6, Y: g.Bag[1] - 6, W: g.Bag[2] + 12, H: g.Bag[3] + 12, Radius: 12, Fill: 0x0D0B14, Border: Mix(TokBrandAfkPurple, T.CardBg, 0.4), HasBorder: true})
	for y := 0; y < arcade.BagH; y++ {
		for x := 0; x < arcade.BagW; x++ {
			O = append(O, Op{Kind: OpRoundRect, X: g.Bag[0] + float64(x)*g.C + 2, Y: g.Bag[1] + float64(y)*g.C + 2, W: g.C - 4, H: g.C - 4, Radius: 5, Fill: 0x17141F})
		}
	}
	for j, p := range l.Bag {
		if s.Drag != nil && s.Drag.From == "bag" && s.Drag.Idx == j {
			continue
		}
		O = append(O, itemOps(m, p.Item, g.Bag[0]+float64(p.CX)*g.C, g.Bag[1]+float64(p.CY)*g.C, g.C, 1)...)
	}
	// The pile: three drops.
	for i, r := range g.Offers {
		O = append(O, Op{Kind: OpRoundRect, X: r[0], Y: r[1], W: r[2], H: r[3], Radius: 10, Fill: T.CardBg, Border: T.Divider, HasBorder: true})
		it := l.Offers[i]
		if it == nil || (s.Drag != nil && s.Drag.From == "offer" && s.Drag.Idx == i) {
			continue
		}
		iw, ih := float64(it.W)*g.OC, float64(it.H)*g.OC
		O = append(O, itemOps(m, *it, r[0]+(r[2]-iw)/2, r[1]+6+(g.OC*3-ih)/2, g.OC, 1)...)
		nm := trimTo(m, it.Name, FontBadge, r[2]-52)
		O = append(O, Op{Kind: OpText, X: r[0] + 6, Y: r[1] + r[3] - 20, Text: nm, Font: FontBadge, Color: Color(arcade.RarityColors[it.Rarity])})
		px := r[0] + r[2] - 40
		hov := st.Hover.Action == ActArcade && st.Hover.Index == hitIndex(fmt.Sprintf("skip:%d", i))
		pc := T.Text2
		if hov {
			pc = T.Text
		}
		O = append(O, Op{Kind: OpText, X: px, Y: r[1] + r[3] - 20, Text: "Pass", Font: FontSmallB, Color: pc})
		pr := lootPassRect(r)
		H = append(H, Hit{X: pr[0], Y: pr[1], W: pr[2], H: pr[3], Action: ActArcade, Index: hitIndex(fmt.Sprintf("skip:%d", i)), URL: fmt.Sprintf("skip:%d", i), Tip: "Pass on this one; the next drop takes its place"})
	}
	// Throw-away strip.
	tr := g.Trash
	hot := s.Drag != nil && s.Drag.From == "bag"
	tf := Mix(0xFFFFFF, T.CardBg, 0.03)
	if hot {
		tf = Mix(T.Danger, T.CardBg, 0.25)
	}
	O = append(O, Op{Kind: OpRoundRect, X: tr[0], Y: tr[1], W: tr[2], H: tr[3], Radius: 8, Fill: tf, Border: T.Divider, HasBorder: true})
	tt := "Drag a bag item here to throw it away"
	O = append(O, Op{Kind: OpText, X: tr[0] + (tr[2]-m.Width(tt, FontSmall))/2, Y: tr[1] + (tr[3]-lineH(FontSmall))/2, Text: tt, Font: FontSmall, Color: T.Text2})
	// The item in hand.
	if d := s.Drag; d != nil {
		var it arcade.Item
		if d.From == "offer" {
			it = *l.Offers[d.Idx]
		} else {
			it = l.Bag[d.Idx].Item
		}
		if d.Rot {
			it.W, it.H = it.H, it.W
		}
		x0, y0 := s.MX-d.DX, s.MY-d.DY
		cx := int((x0-g.Bag[0])/g.C + 0.5)
		cy := int((y0-g.Bag[1])/g.C + 0.5)
		skip := -1
		if d.From == "bag" {
			skip = d.Idx
		}
		if l.Fits(it.W, it.H, cx, cy, skip) {
			O = append(O, Op{Kind: OpRoundRect, X: g.Bag[0] + float64(cx)*g.C, Y: g.Bag[1] + float64(cy)*g.C, W: float64(it.W) * g.C, H: float64(it.H) * g.C, Radius: 6, Fill: T.Success, Alpha: 0.25})
		}
		O = append(O, itemOps(m, it, x0, y0, g.C, 0.9)...)
	}
	return O, H
}

// itemOps draws a loot item: its rarity frame, an original glyph and its value.
func itemOps(m Measurer, it arcade.Item, x, y, c, alpha float64) []Op {
	rc := Color(arcade.RarityColors[it.Rarity])
	w, h := float64(it.W)*c, float64(it.H)*c
	O := []Op{{Kind: OpRoundRect, X: x + 2, Y: y + 2, W: w - 4, H: h - 4, Radius: 6, Fill: Mix(rc, 0x0D0B14, 0.18), Border: rc, HasBorder: true}}
	gs := math.Min(w, h) * 0.55
	O = append(O, lootGlyph(it.Icon, x+w/2, y+h/2-(func() float64 {
		if h >= 2*c {
			return 6
		}
		return 2
	}()), gs, rc)...)
	v := fmt.Sprint(it.Value)
	f := FontBadge
	if c >= 40 {
		O = append(O, Op{Kind: OpText, X: x + w - 6 - m.Width(v, f), Y: y + h - 4 - lineH(f), Text: v, Font: f, Color: 0xF5D547})
	}
	return O
}

// lootGlyph: simple, original icons (strokes only).
func lootGlyph(kind string, cx, cy, s float64, c Color) []Op {
	r := s / 2
	st := func(pts ...float64) Op { return Op{Kind: OpStroke, Pts: pts, Color: c, W: math.Max(1.5, s/12)} }
	switch kind {
	case "blade":
		return []Op{st(cx-r, cy+r, cx+r, cy-r), st(cx-r*0.55, cy-0.05*r, cx+0.05*r, cy+r*0.55), st(cx-r, cy+r, cx-r*0.7, cy+r*0.7)}
	case "potion":
		return []Op{ring(cx, cy+r*0.25, r*0.65, c, math.Max(1.5, s/12), 0), st(cx-r*0.2, cy-r*0.4, cx-r*0.2, cy-r), st(cx+r*0.2, cy-r*0.4, cx+r*0.2, cy-r)}
	case "gem":
		return []Op{st(cx, cy-r, cx+r, cy-r*0.2, cx, cy+r, cx-r, cy-r*0.2, cx, cy-r), st(cx-r, cy-r*0.2, cx+r, cy-r*0.2)}
	case "purse":
		return []Op{ring(cx, cy+r*0.2, r*0.7, c, math.Max(1.5, s/12), 0), st(cx-r*0.35, cy-r*0.7, cx, cy-r*0.45, cx+r*0.35, cy-r*0.7)}
	case "scroll":
		return []Op{st(cx-r*0.7, cy-r, cx+r*0.7, cy-r, cx+r*0.7, cy+r, cx-r*0.7, cy+r, cx-r*0.7, cy-r), st(cx-r*0.4, cy-r*0.4, cx+r*0.4, cy-r*0.4), st(cx-r*0.4, cy, cx+r*0.4, cy), st(cx-r*0.4, cy+r*0.4, cx+r*0.2, cy+r*0.4)}
	case "ring":
		return []Op{ring(cx, cy+r*0.15, r*0.6, c, math.Max(2, s/9), 0), st(cx-r*0.25, cy-r*0.65, cx, cy-r, cx+r*0.25, cy-r*0.65)}
	case "helm":
		var pts []float64
		for i := 0; i <= 16; i++ {
			a := math.Pi + math.Pi*float64(i)/16
			pts = append(pts, cx+r*math.Cos(a), cy+r*0.2+r*math.Sin(a))
		}
		return []Op{st(pts...), st(cx-r, cy+r*0.2, cx+r, cy+r*0.2), st(cx, cy-r*0.4, cx, cy+r*0.7)}
	case "boot":
		return []Op{st(cx-r*0.4, cy-r, cx-r*0.4, cy+r*0.6, cx+r, cy+r*0.6, cx+r, cy+r*0.2, cx+r*0.1, cy+r*0.1, cx+r*0.1, cy-r)}
	case "relic":
		return []Op{st(cx, cy-r, cx+r, cy+r*0.8, cx-r, cy+r*0.8, cx, cy-r), disc(cx, cy+r*0.25, r*0.18, c, 0)}
	}
	// shroom
	var pts []float64
	for i := 0; i <= 16; i++ {
		a := math.Pi + math.Pi*float64(i)/16
		pts = append(pts, cx+r*math.Cos(a), cy+r*0.6*math.Sin(a))
	}
	return []Op{st(append(pts, cx-r, cy)...), st(cx-r*0.25, cy, cx-r*0.25, cy+r, cx+r*0.25, cy+r, cx+r*0.25, cy)}
}

// gameGlyph: each game's own mark for its card.
func gameGlyph(g arcade.GameID, x, y, s float64) []Op {
	c := TokBrandAfkPurple
	O := []Op{{Kind: OpRoundRect, X: x, Y: y, W: s, H: s, Radius: 9, Fill: Mix(c, 0x0D0B14, 0.18), Border: Mix(c, 0x0D0B14, 0.6), HasBorder: true}}
	cx, cy, r := x+s/2, y+s/2, s*0.3
	switch g {
	case arcade.Fire:
		O = append(O, disc(cx, cy+r*0.25, r*0.75, arcFire, 0), disc(cx, cy+r*0.45, r*0.4, 0xFFC857, 0),
			Op{Kind: OpStroke, Pts: []float64{cx - r*0.6, cy, cx - r*0.2, cy - r, cx + r*0.1, cy - r*0.2, cx + r*0.5, cy - r*0.8, cx + r*0.7, cy}, Color: arcFire, W: 2.5})
	case arcade.Aim:
		O = append(O, ring(cx, cy, r, 0xFFFFFF, 2, 0), ring(cx, cy, r*0.45, c, 2, 0),
			Op{Kind: OpStroke, Pts: []float64{cx - r*1.3, cy, cx - r*0.6, cy}, Color: 0xFFFFFF, W: 2}, Op{Kind: OpStroke, Pts: []float64{cx + r*0.6, cy, cx + r*1.3, cy}, Color: 0xFFFFFF, W: 2},
			Op{Kind: OpStroke, Pts: []float64{cx, cy - r*1.3, cx, cy - r*0.6}, Color: 0xFFFFFF, W: 2}, Op{Kind: OpStroke, Pts: []float64{cx, cy + r*0.6, cx, cy + r*1.3}, Color: 0xFFFFFF, W: 2})
	case arcade.Loot:
		O = append(O, lootGlyph("purse", cx, cy, s*0.62, 0xFF8000)...)
	case arcade.NPC:
		// A mystery silhouette (original, no character art).
		O = append(O, disc(cx, cy-r*0.45, r*0.45, 0xC9C3E0, 0), Op{Kind: OpRoundRect, X: cx - r*0.8, Y: cy + r*0.1, W: r * 1.6, H: r * 0.95, Radius: r * 0.5, Fill: 0xC9C3E0},
			Op{Kind: OpText, X: cx - 4, Y: cy - r*0.85, Text: "?", Font: FontSmallB, Color: 0x0D0B14})
	case arcade.Flight:
		// A wing over a dotted route (original).
		O = append(O, Op{Kind: OpStroke, Pts: []float64{cx - r*1.1, cy + r*0.8, cx - r*0.4, cy + r*0.2, cx + r*0.3, cy + r*0.5, cx + r*1.1, cy - r*0.2}, Color: 0x22D3EE, W: 1.6, Alpha: 0.7},
			Op{Kind: OpStroke, Pts: []float64{cx - r, cy - r*0.2, cx, cy - r*0.9, cx + r, cy - r*0.2, cx, cy - r*0.45, cx - r, cy - r*0.2}, Color: 0xFFFFFF, W: 2})
	}
	return O
}

// tankardIcon: The Tavern's sidebar mark, a tankard (strokes, original).
func tankardIcon(cx, cy float64, c Color) []Op {
	return []Op{
		{Kind: OpStroke, Pts: []float64{cx - 7, cy - 5, cx - 6, cy + 7, cx + 4, cy + 7, cx + 5, cy - 5}, Color: c, W: 1.6},
		{Kind: OpStroke, Pts: []float64{cx + 5, cy - 2, cx + 9, cy - 2, cx + 9, cy + 4, cx + 4.5, cy + 4}, Color: c, W: 1.6},
		{Kind: OpStroke, Pts: []float64{cx - 8, cy - 5, cx - 5, cy - 8, cx - 1, cy - 6, cx + 3, cy - 8, cx + 6, cy - 5}, Color: c, W: 1.6},
		{Kind: OpStroke, Pts: []float64{cx - 3, cy - 1, cx - 3, cy + 4}, Color: c, W: 1.2},
		{Kind: OpStroke, Pts: []float64{cx + 1, cy - 1, cx + 1, cy + 4}, Color: c, W: 1.2},
	}
}

// controllerIcon: the Side Quests mark, a game controller (strokes).
func controllerIcon(cx, cy float64, c Color) []Op {
	var pts []float64
	// Body: a rounded capsule with grips.
	pts = append(pts, cx-9, cy-3, cx-5, cy-5, cx+5, cy-5, cx+9, cy-3, cx+10, cy+4, cx+7, cy+6, cx+4, cy+2, cx-4, cy+2, cx-7, cy+6, cx-10, cy+4, cx-9, cy-3)
	return []Op{
		{Kind: OpStroke, Pts: pts, Color: c, W: 1.6},
		{Kind: OpStroke, Pts: []float64{cx - 6, cy - 1.5, cx - 2.5, cy - 1.5}, Color: c, W: 1.6},
		{Kind: OpStroke, Pts: []float64{cx - 4.25, cy - 3.2, cx - 4.25, cy + 0.2}, Color: c, W: 1.6},
		disc(cx+3.5, cy-2.3, 1.1, c, 0), disc(cx+6, cy-0.6, 1.1, c, 0),
	}
}

func triviaView(m Measurer, s *ArcadeState, st UIState, x, y, w, avail float64) ([]Op, []Hit, float64) {
	T := Theme
	t := s.Trivia
	var O []Op
	var H []Hit
	y0 := y
	if t.Cur >= len(t.Qs) {
		return O, H, 0
	}
	q := t.Qs[t.Cur]
	kind := "NPC"
	if b := arcade.BankOf(t.Game); b != nil {
		kind = b.Kind
	}
	if t.Quiz {
		// The flight: how far to landing, and this question's clock.
		frac := 0.0
		if t.Length > 0 {
			frac = math.Min(1, t.T()/t.Length)
		}
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y + 8, W: w, H: 6, Radius: 3, Fill: Mix(0xFFFFFF, T.CardBg, 0.1)},
			Op{Kind: OpRoundRect, X: x, Y: y + 8, W: math.Max(6, w*frac), H: 6, Radius: 3, Fill: 0x22D3EE})
		O = append(O, gameGlyph(arcade.Flight, x+w*frac-14, y-3, 28)...)
		y += 32
		// Score, streak, right: big tiles.
		right := 0
		for _, r := range t.Right {
			if r {
				right++
			}
		}
		tiles := []struct {
			v, l string
			c    Color
		}{{fmt.Sprint(t.Score), "points", arcAccent}, {fmt.Sprint(t.Streak), "streak", 0xFB923C}, {fmt.Sprint(right), "right", T.Success}}
		tw := (w - 20) / 3
		tf := Font{Size: 26, Line: 30, Weight: 800}
		for i, tl := range tiles {
			tx := x + float64(i)*(tw+10)
			arcCard(&O, tx, y, tw, 58, false)
			vc, vf, lbl, lc := tl.c, tf, tl.l, T.Text2
			if since := t.SinceAnswer(); since >= 0 && since < 1.6 && t.Right[t.Cur] && i < 2 {
				// The tile that just went up pops (and a streak calls itself out).
				if !st.ReduceMotion && since < 0.35 {
					sz := 26 + 10*math.Sin(since/0.35*math.Pi)
					vf = Font{Size: sz, Line: 30, Weight: 800}
				}
				if i == 1 && t.Streak >= 2 {
					lbl, lc = "streak!", 0xFB923C
					if t.Streak >= 10 {
						lbl = "unstoppable!"
					} else if t.Streak >= 5 {
						lbl = "on fire!"
					}
				}
				O = append(O, Op{Kind: OpRoundRect, X: tx, Y: y, W: tw, H: 58, Radius: 10, Fill: vc, Alpha: 0.1 * (1 - since/1.6), Border: vc, HasBorder: true})
			}
			O = append(O, Op{Kind: OpText, X: tx + 14, Y: y + 6, Text: tl.v, Font: vf, Color: vc},
				Op{Kind: OpText, X: tx + 14, Y: y + 36, Text: lbl, Font: FontSmallB, Color: lc})
			if i == 1 && t.Streak >= 3 {
				O = append(O, flameOps(tx+tw-28, y+14, 18, t.T(), st.ReduceMotion)...)
			}
		}
		y += 70
		ql := t.QLeft() / arcade.QuizPerQuestion
		qc := Color(TokBrandAfkPurple)
		if ql < 0.3 {
			qc = T.Danger
		}
		if t.Done[t.Cur] {
			ql = 0
		}
		O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: 8, Radius: 4, Fill: Mix(0xFFFFFF, T.CardBg, 0.08)},
			Op{Kind: OpRoundRect, X: x, Y: y, W: math.Max(8, w*ql), H: 8, Radius: 4, Fill: qc})
		y += 20
		O = append(O, Op{Kind: OpText, X: x, Y: y, Text: fmt.Sprintf("Question %d  ·  %s", t.Asked, q.Difficulty), Font: FontSmallB, Color: T.Text2})
		y += lineH(FontSmallB) + 8
		// The question, large: it gets about a third of the room.
		qf := Font{Size: 22, Line: 30, Weight: 700}
		lines := Wrap(m, q.Prompt, qf, w-40, 6)
		ch := math.Max(float64(len(lines))*lineH(qf)+40, math.Min(avail*0.26, 220))
		qFill := Color(0)
		if since := t.SinceAnswer(); since >= 0 && since < 0.6 && !st.ReduceMotion {
			if t.Right[t.Cur] {
				qFill = T.Success
			} else {
				qFill = T.Danger
			}
		}
		arcCard(&O, x, y, w, ch, true)
		if qFill != 0 {
			O = append(O, Op{Kind: OpRoundRect, X: x, Y: y, W: w, H: ch, Radius: 10, Fill: qFill, Alpha: 0.18 * (1 - t.SinceAnswer()/0.6)})
		}
		ly := y + (ch-float64(len(lines))*lineH(qf))/2
		for _, ln := range lines {
			O = append(O, Op{Kind: OpText, X: x + 20, Y: ly, Text: ln, Font: qf, Color: T.Text})
			ly += lineH(qf)
		}
		y += ch + 14
	} else {
		// Progress dots.
		for i := range t.Qs {
			c := Mix(0xFFFFFF, T.CardBg, 0.12)
			switch {
			case t.Done[i] && t.Right[i]:
				c = T.Success
			case t.Done[i]:
				c = T.Danger
			case i == t.Cur:
				c = TokBrandAfkPurple
			}
			O = append(O, disc(x+7+float64(i)*20, y+7, 6, c, 0))
		}
		y += 26
		O = append(O, gameGlyph(t.Game, x, y, 40)...)
		O = append(O, Op{Kind: OpText, X: x + 54, Y: y + 2, Text: "Mystery " + kind, Font: FontTitle, Color: T.Text},
			Op{Kind: OpText, X: x + 54, Y: y + 22, Text: q.Difficulty + "  ·  " + fmt.Sprintf("worth %d now", arcade.TriviaPoints[t.Clues[t.Cur]]), Font: FontSmall, Color: T.Text2})
		y += 56
		shown := t.Clues[t.Cur]
		if t.Done[t.Cur] {
			shown = 3 // after the answer: where they are and who they are
		}
		for i := 0; i < 3; i++ {
			var ch float64
			if i < shown {
				lines := Wrap(m, q.Clues[i], FontHeadline, w-110, 3)
				ch = float64(len(lines))*lineH(FontHeadline) + 20
				arcCard(&O, x, y, w, ch, i == t.Clues[t.Cur]-1)
				O = append(O, Op{Kind: OpText, X: x + 14, Y: y + 10, Text: fmt.Sprintf("Clue %d", i+1), Font: FontSmallB, Color: TokAccent})
				ly := y + 10
				for _, ln := range lines {
					O = append(O, Op{Kind: OpText, X: x + 80, Y: ly, Text: ln, Font: FontHeadline, Color: T.Text})
					ly += lineH(FontHeadline)
				}
			} else {
				ch = 40
				arcCard(&O, x, y, w, ch, false)
				O = append(O, Op{Kind: OpText, X: x + 14, Y: y + 12, Text: fmt.Sprintf("Clue %d", i+1), Font: FontSmallB, Color: T.Text3},
					Op{Kind: OpText, X: x + 80, Y: y + 12, Text: "Hidden", Font: FontSmall, Color: T.Text3})
			}
			y += ch + 8
		}
		y += 4
	}
	// The choices: in a quiz, big full-width answers that fill the room;
	// otherwise two by two (one column when narrow).
	cols := 2
	if w < 420 || t.Quiz {
		cols = 1
	}
	cw := (w - float64(cols-1)*10) / float64(cols)
	done := t.Done[t.Cur]
	bh, gap := 50.0, 58.0
	af := FontHeadline
	if t.Quiz {
		n := float64(len(t.Opts[t.Cur]))
		bh = math.Max(56, math.Min(84, (avail-(y-y0)-110)/n-10))
		gap = bh + 10
		af = Font{Size: 18, Line: 24, Weight: 600}
	}
	since := t.SinceAnswer()
	var burst []Op
	for i, opt := range t.Opts[t.Cur] {
		cx := x + float64(i%cols)*(cw+10)
		cy := y + float64(i/cols)*gap
		if done && i == t.Picked[t.Cur] && !t.Right[t.Cur] && since >= 0 && since < 0.45 && !st.ReduceMotion {
			cx += 7 * math.Sin(since*55) * (1 - since/0.45) // a wrong answer shakes
		}
		fill, border, col := T.CardBg, T.Divider, T.Text
		cmd := fmt.Sprintf("pick:%d", i)
		hov := st.Hover.Action == ActArcade && st.Hover.Index == hitIndex(cmd)
		switch {
		case done && opt == q.Answer:
			fill, border = Mix(T.Success, T.CardBg, 0.22), T.Success
		case done && i == t.Picked[t.Cur], t.Tried(i):
			fill, border, col = Mix(T.Danger, T.CardBg, 0.2), T.Danger, T.Text2
		case hov && !done:
			fill, border = T.CardHover, TokBrandAfkPurple
		}
		won := done && opt == q.Answer && t.Right[t.Cur]
		if won && since >= 0 && since < 1.4 && !st.ReduceMotion {
			// The right answer celebrates: a glow that rings outward.
			for k := 0; k < 2; k++ {
				p := math.Mod(since*1.3+float64(k)*0.5, 1)
				g := 4 + 16*p
				burst = append(burst, Op{Kind: OpRoundRect, X: cx - g, Y: cy - g, W: cw + 2*g, H: bh + 2*g, Radius: 10 + g, Fill: T.Success, Alpha: 0.01, Border: T.Success, HasBorder: true})
				burst = append(burst, Op{Kind: OpRoundRect, X: cx - g, Y: cy - g, W: cw + 2*g, H: bh + 2*g, Radius: 10 + g, Fill: T.Success, Alpha: 0.12 * (1 - p)})
			}
		}
		O = append(O, Op{Kind: OpRoundRect, X: cx, Y: cy, W: cw, H: bh, Radius: 12, Fill: fill, Border: border, HasBorder: true},
			Op{Kind: OpRoundRect, X: cx + 12, Y: cy + (bh-28)/2, W: 28, H: 28, Radius: 7, Fill: Mix(0xFFFFFF, T.CardBg, 0.08)},
			Op{Kind: OpText, X: cx + 21, Y: cy + (bh-lineH(FontSmallB))/2, Text: fmt.Sprint(i + 1), Font: FontSmallB, Color: T.Text2})
		lines := Wrap(m, opt, af, cw-64, 2)
		ly := cy + (bh-float64(len(lines))*lineH(af))/2
		for _, ln := range lines {
			O = append(O, Op{Kind: OpText, X: cx + 52, Y: ly, Text: ln, Font: af, Color: col})
			ly += lineH(af)
		}
		if won {
			O = append(O, Op{Kind: OpText, X: cx + cw - 34, Y: cy + (bh-lineH(af))/2, Text: "✓", Font: af, Color: T.Success})
			if since >= 0 && since < 1.6 {
				burst = append(burst, triviaCelebrate(m, cx, cy, cw, bh, since, t.Gain, st.ReduceMotion)...)
			}
		}
		if !done && !t.Tried(i) {
			H = append(H, Hit{X: cx, Y: cy, W: cw, H: bh, Action: ActArcade, Index: hitIndex(cmd), URL: cmd, Key: true, Tip: "Key " + fmt.Sprint(i+1)})
		}
	}
	O = append(O, burst...) // …and the celebration on top
	y += float64((len(t.Opts[t.Cur])+cols-1)/cols)*gap + 6
	if !t.Quiz {
		if !done {
			bx := x
			if t.Clues[t.Cur] < 3 {
				bx += arcBtn(&O, &H, m, st, bx, y, fmt.Sprintf("Next clue (worth %d)", arcade.TriviaPoints[t.Clues[t.Cur]+1]), "reveal", "Show another clue", false) + 8
			}
			arcBtn(&O, &H, m, st, bx, y, "Give up", "giveup", "See the answer, no points", false)
			y += 42
			if t.Daily {
				O = append(O, Op{Kind: OpText, X: x, Y: y, Text: "Today's challenge: one answer per " + kind + ".", Font: FontSmall, Color: T.Text2})
				y += lineH(FontSmall) + 4
			}
		} else {
			lbl := "Next " + kind + " ›"
			if t.Finished() {
				lbl = "See your score ›"
			}
			arcBtn(&O, &H, m, st, x, y, lbl, "next", "Enter", true)
			y += 44
		}
	}
	if t.Notice != "" {
		c := T.Text2
		if strings.HasPrefix(t.Notice, "Correct") {
			c = T.Success
		}
		// The theme's line for a right or wrong answer (sparing humor).
		th := arcade.ThemeByID(s.Theme)
		if done {
			lines := th.Wrong
			if t.Right[t.Cur] {
				lines = th.Right
			}
			if l := arcade.Line(lines, t.Asked+t.Cur); l != "" {
				O = append(O, Op{Kind: OpText, X: x, Y: y, Text: line1(m, l, FontSmallB, w), Font: FontSmallB, Color: arcAccent})
				y += lineH(FontSmallB) + 2
			}
		}
		O = append(O, Op{Kind: OpText, X: x, Y: y, Text: line1(m, t.Notice, FontSmallB, w), Font: FontSmallB, Color: c})
		y += lineH(FontSmallB) + 6
	}
	if done && q.Explanation != "" {
		for _, ln := range Wrap(m, q.Explanation, FontSmall, w, 3) {
			O = append(O, Op{Kind: OpText, X: x, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall)
		}
		y += 6
	}
	if t.Quiz && done && t.Reveal > 0 {
		arcBtn(&O, &H, m, st, x, y, "Next ›", "next", "Enter", false)
		y += 42
	}
	return O, H, y - y0
}

func arcadeResult(m Measurer, s *ArcadeState, st UIState, pad, w float64, now time.Time) ([]Op, []Hit, float64) {
	T := Theme
	r := s.Res
	var O []Op
	var H []Hit
	y := 0.0
	arcCard(&O, pad, y, w, 120, true)
	big := Font{Size: 36, Line: 42, Weight: 800}
	sc := arcade.Pretty(r.Game, r.Score)
	if r.Game == arcade.Fire {
		sc = "YOU WIPED." // spec §24
	}
	O = append(O, Op{Kind: OpText, X: pad + 18, Y: y + 16, Text: sc, Font: big, Color: map[bool]Color{true: 0xEF4444, false: T.Text}[r.Game == arcade.Fire]})
	line := ""
	switch {
	case s.Out.NewBest:
		line = "New personal best!"
	case s.Out.PrevBest > 0:
		line = "Personal best " + arcade.Pretty(r.Game, max(s.Out.PrevBest, r.Score))
	default:
		line = "Your first record"
	}
	if th := arcade.ThemeByID(s.Theme); th.ID != "" {
		// The theme's words for the run: perfect, or complete.
		if r.Hits > 0 && r.Correct == r.Hits && (r.Game == arcade.NPC || r.Game == arcade.Flight) {
			line = arcade.Line(th.Perfect, r.Score) + "  " + line
		} else {
			line = arcade.Line(th.Complete, r.Score) + "  " + line
		}
	}
	if r.Game == arcade.Fire {
		line = s.Death
		if r.Practice {
			line = "Practice: " + s.Death
		}
	}
	O = append(O, Op{Kind: OpText, X: pad + 18, Y: y + 64, Text: line1(m, line, FontHeadline, w-36), Font: FontHeadline, Color: map[bool]Color{true: T.Success, false: T.Text2}[s.Out.NewBest]})
	extra := ""
	switch r.Game {
	case arcade.Aim:
		extra = arcade.AimTierNames[r.Tier]
	case arcade.Loot:
		extra = arcade.LootTierNames[r.Tier]
	case arcade.Fire:
		if f := r.Raid; f != nil && f.Adventure {
			extra = fmt.Sprintf("%s  ·  %s  ·  Level %d raider", arcade.Pretty(arcade.Fire, r.Score), arcade.TierName(f.Tier), f.Level)
		} else if f := r.Raid; f != nil && !r.Practice {
			extra = fmt.Sprintf("%s  ·  %s", arcade.Pretty(arcade.Fire, r.Score), arcade.TierName(f.Tier))
			if s.Out.NewBest {
				extra += "  ·  New personal best!"
			} else if s.Out.PrevBest > 0 {
				extra += "  ·  Best " + arcade.Pretty(arcade.Fire, max(s.Out.PrevBest, r.Score))
			}
		}
	}
	if extra != "" {
		O = append(O, Op{Kind: OpText, X: pad + 18, Y: y + 88, Text: extra, Font: FontSmallB, Color: TokAccent})
	}
	if s.XP > 0 {
		xt := fmt.Sprintf("+%d XP", s.XP)
		O = append(O, Op{Kind: OpText, X: pad + w - 18 - m.Width(xt, FontTitle), Y: y + 18, Text: xt, Font: FontTitle, Color: TokAccent})
	}
	if s.XPNote != "" {
		O = append(O, Op{Kind: OpText, X: pad + w - 18 - m.Width(s.XPNote, FontBadge), Y: y + 44, Text: s.XPNote, Font: FontBadge, Color: T.Text2})
	}
	y += 132
	// Statistics.
	var rows [][2]string
	switch r.Game {
	case arcade.Fire:
		if f := r.Raid; f != nil {
			rows = [][2]string{{"Raid tier reached", fmt.Sprintf("%d, %s", f.Tier, arcade.TierName(f.Tier))}, {"Encounters completed", fmt.Sprint(f.Cleared)},
				{"Cause of death", CauseName(f.Cause)}, {"Survival time", fmt.Sprintf("%d:%02d", int(r.Seconds)/60, int(r.Seconds)%60)},
				{"Damage taken", fmt.Sprintf("%.0f", f.Damage)}, {"Healing received", fmt.Sprintf("%.0f", f.Healed)}, {"Potions collected", fmt.Sprint(f.Potions)},
				{"Flawless encounters", fmt.Sprint(f.Flawless)}}
			if f.Adventure {
				rows = append(rows, [2]string{"Character level", fmt.Sprintf("%d (+%d character XP)", f.Level, f.XP)}, [2]string{"Loot this run", fmt.Sprint(len(f.Loot))},
					[2]string{"Legendaries found", fmt.Sprintf("%d/10", f.Legendary)})
			}
		}
	case arcade.Aim:
		rows = [][2]string{{"Targets hit", fmt.Sprint(r.Hits)}, {"Targets missed", fmt.Sprint(r.Rarities["expired"])}, {"Missed clicks", fmt.Sprint(r.Misses)},
			{"Accuracy", fmt.Sprintf("%.0f%%", r.Accuracy)}, {"Average reaction", fmt.Sprintf("%d ms", r.ReactAvg)}, {"Fastest reaction", fmt.Sprintf("%d ms", r.ReactBest)}, {"Best streak", fmt.Sprint(r.Streak)}}
	case arcade.Loot:
		rows = [][2]string{{"Items in the bag", fmt.Sprint(r.ItemsHeld)}}
		for i := len(arcade.Rarities) - 1; i >= 0; i-- {
			if n := r.Rarities[arcade.Rarities[i]]; n > 0 {
				rows = append(rows, [2]string{arcade.Rarities[i], fmt.Sprint(n)})
			}
		}
	case arcade.Flight:
		rows = [][2]string{{"Right", fmt.Sprintf("%d of %d", r.Correct, r.Hits)}, {"Best streak", fmt.Sprint(r.Streak)}, {"Flight", fmt.Sprintf("%.0f s", r.Seconds)}}
	default:
		rows = [][2]string{{"Named", fmt.Sprintf("%d of %d", r.Correct, arcade.TriviaPerRun)}, {"On the first clue", fmt.Sprint(r.FirstClue)}, {"Time", fmt.Sprintf("%.1f s", r.Seconds)}}
	}
	for _, rw := range rows {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: rw[0], Font: FontSmall, Color: T.Text2},
			Op{Kind: OpText, X: pad + w - m.Width(rw[1], FontSmallB), Y: y, Text: rw[1], Font: FontSmallB, Color: T.Text})
		y += lineH(FontSmall) + 6
	}
	y += 6
	if s.Out.SweatDone {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: fmt.Sprintf("%s: done. Streak %d.", arcade.ThemeByID(s.Theme).DailyName, s.Out.SweatStreak), Font: FontSmallB, Color: T.Success})
		y += lineH(FontSmallB) + 6
	} else if r.Daily {
		th := arcade.ThemeByID(s.Theme)
		if sw := arcade.SweatForTheme(th, arcade.Day(now)); sw.Game == r.Game && !s.Rec.QuestDoneToday(th.ID, now) {
			O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: th.DailyName + ": " + sw.Goal + ". Not yet.", Font: FontSmall, Color: T.Text2})
			y += lineH(FontSmall) + 6
		}
	}
	for _, u := range s.Unlocks {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "Unlocked: " + u, Font: FontSmallB, Color: TokAccent})
		y += lineH(FontSmallB) + 6
	}
	if st.XP == nil || !st.XP.Enabled {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: "AFKed XP is off, so this run earned no XP.", Font: FontSmall, Color: T.Text3})
		y += lineH(FontSmall) + 6
	}
	y += 8
	bx := pad
	again := "Play again"
	if r.Daily && (r.Game == arcade.NPC || r.Game == arcade.Flight) {
		again = "Practice"
	}
	cmd := "again"
	if again == "Practice" {
		cmd = "practice:" + string(r.Game)
	}
	if r.Game == arcade.Fire {
		again = "Pull Again" // spec §24
	}
	if f := r.Raid; f != nil && f.Adventure && s.Rec.Hero != nil {
		// Adventure: wipe, gear up, pull again from the checkpoint.
		bx += arcBtn(&O, &H, m, st, bx, y, fmt.Sprintf("Back to Tier %d", s.Rec.Hero.Tier), "adventure", "Pull again from your checkpoint", true) + 8
		cl := "Character"
		if n := s.Rec.Hero.NewCount(); n > 0 {
			cl = fmt.Sprintf("Character (%d new)", n)
		}
		bx += arcBtn(&O, &H, m, st, bx, y, cl, "hero", "Equip your loot", false) + 8
		if bx+150 > pad+w {
			bx, y = pad, y+40
		}
	} else {
		bx += arcBtn(&O, &H, m, st, bx, y, again, cmd, "Another run", true) + 8
	}
	if f := r.Raid; f != nil && !r.Practice && !f.Adventure {
		pc := "raidpick"
		if s.Rec.RaidUnlocked(f.Enc, f.Tier) {
			pc = fmt.Sprintf("raid:%d:%d", f.Enc, f.Tier)
		}
		bx += arcBtn(&O, &H, m, st, bx, y, "Practice Mechanic", pc, "Practise the encounter that got you", false) + 8
		if bx+150 > pad+w {
			bx, y = pad, y+40
		}
	}
	share := "Copy result"
	if s.Copied {
		share = "Copied ✓"
	}
	bx += arcBtn(&O, &H, m, st, bx, y, share, "copy", "Copy your score to paste anywhere", false) + 8
	if bx+150 > pad+w {
		bx, y = pad, y+40
	}
	bx += arcBtn(&O, &H, m, st, bx, y, "Save score card", "card", "Save a picture of your score", false) + 8
	if bx+150 > pad+w {
		bx, y = pad, y+40
	}
	th := arcade.ThemeByID(s.Theme)
	arcBtn(&O, &H, m, st, bx, y, "Back to "+th.Name, "home", th.Name, false)
	y += 44
	if s.Saved != "" {
		O = append(O, Op{Kind: OpText, X: pad, Y: y, Text: line1(m, s.Saved, FontSmall, w), Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall) + 4
	}
	return O, H, y
}

// ArcadeCardOps: the score card picture (handoff §13): game, score,
// level, title, the AFKed logo and the web address. No rank until global
// leaderboards exist.
func ArcadeCardOps(m Measurer, s *ArcadeState, x xp.State, w, h float64) []Op {
	T := Theme
	r := s.Res
	O := []Op{{Kind: OpRoundRect, X: 0, Y: 0, W: w, H: h, Fill: 0x0B0B12},
		{Kind: OpRoundRect, X: 10, Y: 10, W: w - 20, H: h - 20, Radius: 16, Fill: Mix(TokBrandAfkPurple, 0x0B0B12, 0.1), Border: Mix(TokBrandAfkPurple, 0x0B0B12, 0.6), HasBorder: true}}
	O = append(O, gameGlyph(r.Game, 30, 30, 48)...)
	O = append(O, Op{Kind: OpText, X: 92, Y: 30, Text: arcade.InfoOf(r.Game).Name, Font: FontTitle, Color: T.Text},
		Op{Kind: OpText, X: 92, Y: 54, Text: arcade.ThemeByID(s.Theme).Name + map[bool]string{true: " · ranked daily", false: ""}[r.Daily], Font: FontSmall, Color: T.Text2})
	big := Font{Size: 44, Line: 52, Weight: 800}
	O = append(O, Op{Kind: OpText, X: 30, Y: 100, Text: arcade.Pretty(r.Game, r.Score), Font: big, Color: 0xFFFFFF})
	who := fmt.Sprintf("Level %d", x.Level)
	if t, ok := xp.RewardByID(x.EquippedIn("title")); ok {
		who += " · " + t.Name
	}
	O = append(O, Op{Kind: OpText, X: 30, Y: 162, Text: who, Font: FontHeadline, Color: TokAccent})
	if s.Out.NewBest {
		O = append(O, Op{Kind: OpText, X: 30, Y: 186, Text: "New personal best", Font: FontSmallB, Color: T.Success})
	}
	wmScale := 22 / (WordmarkBottom - WordmarkTop)
	wy := h - 34 - WordmarkTop*wmScale - 8
	O = append(O,
		Op{Kind: OpPath, X: 30, Y: wy, W: wmScale, Text: WordmarkAfk, Fill: TokBrandAfkPurple},
		Op{Kind: OpPath, X: 30, Y: wy, W: wmScale, Text: WordmarkEd, Fill: TokBrandCloudWhite},
		Op{Kind: OpPath, X: 30, Y: wy, W: wmScale, Text: WordmarkDot, Fill: TokBrandAfkPurple})
	site := "Beat my score at AFKed.ai"
	O = append(O, Op{Kind: OpText, X: w - 30 - m.Width(site, FontSmallB), Y: h - 44, Text: site, Font: FontSmallB, Color: T.Text2})
	return O
}

// triviaCelebrate: a right answer's moment (founder, 2026-12-13: "create
// animations when I get something right"): sparks burst from the answer,
// the points float up, and a streak calls itself out. Reduced motion
// keeps a still version.
func triviaCelebrate(m Measurer, x, y, w, h, t float64, gain int, reduce bool) []Op {
	var O []Op
	cx, cy := x+w*0.5, y+h*0.5
	cols := []Color{0xFDE68A, 0x4ADE80, 0xFBBF24, 0xA78BFA, 0xFFFFFF}
	if !reduce {
		for i := 0; i < 26; i++ {
			ang := float64(i)*2.399 + 0.3
			sp := 110 + 90*math.Mod(float64(i)*0.618, 1)
			px := cx + math.Cos(ang)*sp*t*1.4
			py := cy + math.Sin(ang)*sp*t*0.9 + 140*t*t // a little gravity
			a := 1 - t/1.6
			if a <= 0 {
				continue
			}
			r := 2.5 + 2*math.Mod(float64(i)*0.37, 1)
			O = append(O, disc(px, py, r, cols[i%len(cols)], a))
		}
	}
	if gain > 0 {
		// The points rise out of the answer.
		pf := Font{Size: 24, Line: 28, Weight: 800}
		txt := fmt.Sprintf("+%d", gain)
		rise, a := 0.0, 1.0
		if !reduce {
			rise = 30 * math.Min(1, t/0.8)
			a = math.Max(0, 1-math.Max(0, t-0.9)/0.7)
		}
		if a > 0.05 {
			tx := x + w - m.Width(txt, pf) - 52
			O = append(O, Op{Kind: OpText, X: tx, Y: y + (h-lineH(pf))/2 - rise, Text: txt, Font: pf, Color: Mix(0xFDE68A, 0x000000, a)})
		}
	}
	return O
}

// flameOps: a small original flame (a hot streak).
func flameOps(x, y, s, t float64, reduce bool) []Op {
	f := 0.0
	if !reduce {
		f = 0.12 * math.Sin(t*9)
	}
	return []Op{
		{Kind: OpPath, X: x, Y: y, W: s, Text: "M0.5 0 C0.75 0.3 1 0.45 0.9 0.75 C0.8 1 0.2 1 0.1 0.75 C0 0.5 0.3 0.35 0.5 0", Fill: 0xF97316},
		{Kind: OpPath, X: x + s*0.25, Y: y + s*(0.35+f), W: s * 0.5, Text: "M0.5 0 C0.75 0.3 1 0.45 0.9 0.75 C0.8 1 0.2 1 0.1 0.75 C0 0.5 0.3 0.35 0.5 0", Fill: 0xFDE68A},
	}
}

// ArcadeXPNote: when today's Side Quests cap is reached, the results say
// where the XP shown came from, so "+25 XP" beside "300 / 300" isn't a
// contradiction (audit 2026-12-14 P2).
func ArcadeXPNote(r xp.Result) string {
	if r.Reason != "Arcade daily cap" || r.XP+r.Bonus <= 0 {
		return ""
	}
	return "Today's Side Quests XP is maxed: this is from achievements and daily quests"
}
