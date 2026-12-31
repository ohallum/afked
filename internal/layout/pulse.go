package layout

import (
	"math"
	"strconv"
	"strings"
	"time"

	"afked/internal/brand"
	"afked/internal/briefing"
	"afked/internal/pulse"
)

// PulseBanner: the feedback page's top line. True by construction: no
// invented statistics (CLAUDE.md: claim only what's real; founder asked
// for "7/10 gamers", 2026-12-14: AFKed has no such figure). A community
// project, in true words.
const PulseBanner = "AFKed is a community project: players' ideas shape every update. Add yours."

// PageFeedback is AFKed Pulse's "Make AFKed Better" page.
const PageFeedback = "feedback"

// PulseUI is the feedback page's state (kept while the overlay is open, so
// a draft survives leaving the page).
type PulseUI struct {
	Cat     int    // 1..len(pulse.Categories); 0 = none picked
	Text    string // what the player typed
	Diag    bool   // "Include technical details" (unchecked by default)
	Preview string // the exact JSON that would be sent (shown when Diag is ticked)
	Status  string // last error ("" = none)
	Sent    string // confirmation after sending ("" = composing)
	// SentNote: the line under the confirmation (whether it went out now
	// or waits on this PC until the feedback service can be reached).
	SentNote string
}

const pulseTip = "Help make AFKed better: shape its future"

// sparkle: a four-point star with a small companion (the Pulse mark).
func sparkle(cx, cy float64, c Color) []Op {
	star := func(x, y, r float64) []float64 {
		k := r * 0.28
		return []float64{x, y - r, x + k, y - k, x + r, y, x + k, y + k, x, y + r, x - k, y + k, x - r, y, x - k, y - k, x, y - r}
	}
	return []Op{
		{Kind: OpStroke, Pts: star(cx-1.2, cy+1, 6.6), Color: c, W: 1.7},
		{Kind: OpStroke, Pts: star(cx+5.6, cy-5.2, 2.6), Color: c, W: 1.4},
	}
}

// pulseButton draws "Help make AFKed better" ending at right edge rx: a pill
// with the label when there's room, else the icon alone. Returns the new
// right edge, or rx unchanged when even the icon doesn't fit.
func pulseButton(L *Layout, b briefing.Briefing, st UIState, m Measurer, rx, leftEnd, top float64, c Chrome) float64 {
	T := Theme
	// The partner line comes before the label: with a presenter in the
	// header, the label shows only if the partner still fits beside it.
	// Room is kept only for what's really there (founder, 2026-12-13: the
	// label shrank to an icon at standard width, beside nothing).
	reserve := 0.0
	if p := b.Presenter; p != nil && p.Header && p.Name != "" {
		reserve = presenterWidth(p, st, m, presenterHeaderH) + 2*14 + 1
	}
	if st.Unlocked { // the "Drag to move" hint comes first while unlocked
		reserve = math.Max(reserve, m.Width("Drag to move", FontSmallB)+34+2*c.Gap)
	}
	lbl := "Help make AFKed better"
	pw := m.Width(lbl, FontSmallB) + 38
	active := st.Page == PageFeedback
	hov := st.Hover.Action == ActPulse
	if rx-pw-c.Gap >= leftEnd+c.Gap+reserve {
		x := rx - pw - c.Gap
		h := 28.0
		y := top + (c.Hit-h)/2
		a := 0.14
		if hov || active {
			a = 0.26
		}
		L.Header = append(L.Header, Op{Kind: OpRoundRect, X: x, Y: y, W: pw, H: h, Radius: h / 2, Fill: Mix(TokBrandAfkPurple, T.PanelBg, a)})
		L.Header = append(L.Header, sparkle(x+16, y+h/2, TokBrandAfkPurple)...)
		L.Header = append(L.Header, Op{Kind: OpText, X: x + 29, Y: y + (h-lineH(FontSmallB))/2, Text: lbl, Font: FontSmallB, Color: T.Text})
		L.Hits = append(L.Hits, Hit{X: x, Y: top, W: pw, H: math.Max(c.Hit, 36), Action: ActPulse, Tip: "Help shape the future of AFKed", Key: true}) // the whole bar height is the target
		return x
	}
	if rx-(c.Hit+c.Gap) >= leftEnd+c.Gap {
		x := rx - c.Hit - c.Gap
		iconButton(&L.Header, &L.Hits, st, x, top, c, ActPulse, 0, pulseTip, active, func(cx, cy float64, _ Color) []Op {
			return sparkle(cx, cy, TokBrandAfkPurple)
		})
		return x
	}
	return rx
}

// PulseLines splits typed text into display lines (paragraphs wrapped).
func PulseLines(m Measurer, s string, f Font, w float64) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		if strings.TrimSpace(para) == "" {
			out = append(out, "")
			continue
		}
		out = append(out, Wrap(m, para, f, w, 1000)...)
	}
	return out
}

func buildFeedback(b briefing.Briefing, st UIState, m Measurer, width, maxH float64, _ time.Time) Layout {
	T := Theme
	L := Layout{W: width}
	pad := T.Pad + 4
	inner := width - 2*pad
	y := headerBar(&L, b, st, m, width)
	L.Header = append(L.Header, Op{Kind: OpLine, X: 0, Y: y, W: width, H: 1, Fill: T.Divider})
	headerH := y + 1
	p := st.Pulse

	cy := 18.0
	text := func(s string, f Font, col Color, x, w float64, max int) {
		for _, ln := range Wrap(m, s, f, w, max) {
			L.Content = append(L.Content, Op{Kind: OpText, X: x, Y: cy, Text: ln, Font: f, Color: col})
			cy += lineH(f)
		}
	}
	// A banner at the top (founder, 2026-12-14). It states what's true:
	// AFKed counts no submissions, so it claims no share of players.
	{
		bl := Wrap(m, PulseBanner, FontSmallB, inner-28, 2)
		bh := float64(len(bl))*lineH(FontSmallB) + 20
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: bh, Radius: T.CardRadius, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.22), Border: Mix(TokBrandAfkPurple, T.CardBg, 0.6), HasBorder: true})
		ty := cy + 10
		for _, ln := range bl {
			L.Content = append(L.Content, Op{Kind: OpText, X: pad + 14, Y: ty, Text: ln, Font: FontSmallB, Color: T.Text})
			ty += lineH(FontSmallB)
		}
		cy += bh + 16
	}
	hf := Font{Size: 20, Line: 26, Weight: 700}
	L.Content = append(L.Content, sparkle(pad+10, cy+13, TokBrandAfkPurple)...)
	L.Content = append(L.Content, Op{Kind: OpText, X: pad + 26, Y: cy, Text: "Help us level up.", Font: hf, Color: T.Text})
	cy += lineH(hf) + 4
	text("Got an idea, found a bug, or wish AFKed did something better? Tell us.", FontBody, T.Text2, pad, inner, 3)
	cy += 6
	// The company line, in its secondary treatment (founder, 2026-12-11).
	text(brand.Tagline, FontSmallB, T.AccentSoft, pad, inner, 2)
	cy += 16

	if p.Sent != "" {
		// Confirmation (the page closes by itself shortly after).
		h := 86.0
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: h, Radius: T.CardRadius, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.12)})
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad + 18, Y: cy + 22, W: 24, H: 24, Radius: 12, Fill: T.Success},
			Op{Kind: OpCheck, X: pad + 24, Y: cy + 30, W: 12, H: 8, Color: 0xFFFFFF})
		L.Content = append(L.Content, Op{Kind: OpText, X: pad + 56, Y: cy + 18, Text: line1(m, p.Sent, FontHeadline, inner-72), Font: FontHeadline, Color: T.Text})
		L.Content = append(L.Content, Op{Kind: OpText, X: pad + 56, Y: cy + 42, Text: line1(m, p.SentNote, FontSmall, inner-72), Font: FontSmall, Color: T.Text2})
		cy += h + 12
		return finishTextPage(L, st, headerH, cy, width, maxH)
	}

	// Category chips (wrap onto a second row when narrow).
	cx := pad
	chipH := 32.0
	for i, k := range pulse.Categories {
		cw := m.Width(k.Label, FontSmallB) + 26
		if cx > pad && cx+cw > pad+inner {
			cx = pad
			cy += chipH + 8
		}
		sel := p.Cat == i+1
		fill, col := T.CardBg, T.Text2
		switch {
		case sel:
			fill, col = Mix(TokBrandAfkPurple, T.PanelBg, 0.30), T.Text
		case st.Hover.Action == ActPulseCat && st.Hover.Index == i+1:
			fill = T.CardHover
		}
		op := Op{Kind: OpRoundRect, X: cx, Y: cy, W: cw, H: chipH, Radius: chipH / 2, Fill: fill}
		if sel {
			op.Border, op.HasBorder = TokBrandAfkPurple, true
		}
		L.Content = append(L.Content, op, Op{Kind: OpText, X: cx + 13, Y: cy + (chipH-lineH(FontSmallB))/2, Text: k.Label, Font: FontSmallB, Color: col})
		L.Hits = append(L.Hits, Hit{X: cx, Y: cy, W: cw, H: chipH, Action: ActPulseCat, Index: i + 1, InContent: true, Key: true, Tip: k.Label})
		cx += cw + 8
	}
	cy += chipH + 14

	// The text box: grows with the text (6 to 10 lines), showing the end
	// while typing.
	f := FontBody
	lines := PulseLines(m, p.Text, f, inner-28)
	vis := len(lines)
	if vis < 6 {
		vis = 6
	}
	if vis > 10 {
		vis = 10
	}
	bh := float64(vis)*lineH(f) + 24
	border := T.Divider
	if st.SearchFocus {
		border = TokBrandAfkPurple
	}
	L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: bh, Radius: 10, Fill: T.CardBg, Border: border, HasBorder: true})
	if p.Text == "" {
		L.Content = append(L.Content, Op{Kind: OpText, X: pad + 14, Y: cy + 12, Text: "What would make AFKed better for you?", Font: f, Color: T.Text3})
		if st.SearchFocus {
			L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad + 14, Y: cy + 14, W: 1.5, H: lineH(f) - 4, Fill: TokBrandAfkPurple})
		}
	} else {
		shown := lines
		starts := lineStarts(p.Text, lines)
		if len(shown) > vis {
			shown = shown[len(shown)-vis:]
			starts = starts[len(starts)-vis:]
		}
		L.Content = append(L.Content, editLines(m, p.Text, shown, starts, pad+14, cy+12, f, st.Sel, st.SearchFocus, T.CardBg)...)
	}
	L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: inner, H: bh, Action: ActPulseText, InContent: true, Tip: "Type your feedback"})
	cy += bh + 6
	n := len([]rune(p.Text))
	cnt := strconv.Itoa(n) + " / " + strconv.Itoa(pulse.MaxTextRunes)
	L.Content = append(L.Content, Op{Kind: OpText, X: pad + inner - m.Width(cnt, FontSmall), Y: cy, Text: cnt, Font: FontSmall, Color: T.Text3})
	cy += lineH(FontSmall) + 10

	// Technical details: unchecked by default; ticking shows exactly what
	// would be sent.
	box := 18.0
	bf := T.CardBg
	if p.Diag {
		bf = TokBrandAfkPurple
	}
	L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy + 1, W: box, H: box, Radius: 5, Fill: bf, Border: T.Divider, HasBorder: !p.Diag})
	if p.Diag {
		L.Content = append(L.Content, Op{Kind: OpCheck, X: pad + 4, Y: cy + 6, W: box - 8, H: box - 10, Color: 0xFFFFFF})
	}
	dl := "Include technical details to help fix problems"
	L.Content = append(L.Content, Op{Kind: OpText, X: pad + box + 10, Y: cy + 2, Text: Wrap(m, dl, FontSmallB, inner-box-10, 1)[0], Font: FontSmallB, Color: T.Text})
	L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: inner, H: box + 4, Action: ActPulseDiag, InContent: true, Key: true, Tip: "Show and attach technical details"})
	cy += box + 8
	if p.Diag && p.Preview != "" {
		text("This is exactly what will be sent with your feedback. The install ID is random and can be reset in Settings.", FontSmall, T.Text2, pad, inner, 3)
		cy += 6
		pf := Font{Size: 11, Line: 15, Weight: 400}
		pl := strings.Split(p.Preview, "\n")
		ph := float64(len(pl))*lineH(pf) + 20
		L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: ph, Radius: 8, Fill: Mix(0x000000, T.CardBg, 0.25)})
		for k, ln := range pl {
			ind := len(ln) - len(strings.TrimLeft(ln, " "))
			body := strings.TrimLeft(ln, " ")
			ix := pad + 12 + float64(ind)*m.Width("n", pf)
			if body != "" {
				body = Wrap(m, body, pf, pad+inner-12-ix, 1)[0]
			}
			L.Content = append(L.Content, Op{Kind: OpText, X: ix, Y: cy + 10 + float64(k)*lineH(pf), Text: body, Font: pf, Color: T.Text2})
		}
		cy += ph + 8
	}
	cy += 6

	if p.Status != "" {
		text(p.Status, FontSmallB, T.Warning, pad, inner, 2)
		cy += 8
	}

	// Send.
	ready := p.Cat > 0 && len([]rune(strings.TrimSpace(p.Text))) >= pulse.MinTextRunes
	sh := 44.0
	sf := T.Accent
	if st.Hover.Action == ActPulseSend && ready {
		sf = T.AccentHover
	}
	op := Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: sh, Radius: T.ButtonRadius, Fill: sf}
	if !ready {
		op.Alpha = 0.4
	}
	lbl := "Send Feedback"
	L.Content = append(L.Content, op, Op{Kind: OpText, X: pad + (inner-m.Width(lbl, FontButton))/2, Y: cy + (sh-lineH(FontButton))/2, Text: lbl, Font: FontButton, Color: 0xFFFFFF})
	tip := "Send Feedback"
	if !ready {
		tip = "Pick a type and write a few words first"
	}
	L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: inner, H: sh, Action: ActPulseSend, InContent: true, Key: true, Tip: tip})
	cy += sh + 10
	// v0.95.2: the founder reads every email. Opens the player's own email
	// app with the text typed here; nothing is sent until they send it.
	ml := "Email the founder"
	mf := Mix(actionPurple, T.CardBg, 0.22)
	if st.Hover.Action == ActPulseMail {
		mf = Mix(actionPurple, T.CardBg, 0.4)
	}
	L.Content = append(L.Content, Op{Kind: OpRoundRect, X: pad, Y: cy, W: inner, H: sh, Radius: T.ButtonRadius, Fill: mf, Border: actionPurple, HasBorder: true},
		Op{Kind: OpText, X: pad + (inner-m.Width(ml, FontButton))/2, Y: cy + (sh-lineH(FontButton))/2, Text: ml, Font: FontButton, Color: T.Text})
	L.Hits = append(L.Hits, Hit{X: pad, Y: cy, W: inner, H: sh, Action: ActPulseMail, InContent: true, Key: true, Tip: "Opens your email app with your message to the founder. Nothing is sent until you press send."})
	cy += sh + 6
	text("Opens your email app with your message to the founder. Nothing is sent until you press send. No email app? Write to feedback@afked.ai.", FontSmall, T.Text3, pad, inner, 3)
	cy += 6
	foot := "No account needed. No personal information required."
	L.Content = append(L.Content, Op{Kind: OpText, X: pad + (inner-m.Width(foot, FontSmall))/2, Y: cy, Text: foot, Font: FontSmall, Color: T.Text3})
	cy += lineH(FontSmall) + 6
	L.Content = append(L.Content, Op{Kind: OpText, X: pad + (inner-m.Width(brand.Tagline, FontSmallB))/2, Y: cy, Text: brand.Tagline, Font: FontSmallB, Color: TokBrandAfkPurple})
	cy += lineH(FontSmallB) + 8
	return finishTextPage(L, st, headerH, cy, width, maxH)
}

// line1 is the first wrapped line of s ("" for empty text; Wrap returns no
// lines then).
func line1(m Measurer, s string, f Font, w float64) string {
	if ls := Wrap(m, s, f, w, 1); len(ls) > 0 {
		return ls[0]
	}
	return ""
}
