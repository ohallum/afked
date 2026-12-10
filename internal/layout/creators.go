package layout

import (
	"fmt"
	"strings"
	"time"

	"afked/internal/briefing"
)

// creatorsPage: this game's top creators (founder, 2026-12-10), ranked by
// views of their videos about the game this month. Every link opens the
// creator's own page in the browser.
func creatorsPage(b briefing.Briefing, st UIState, m Measurer, w float64, now time.Time) ([]Op, []Hit, float64) {
	T := Theme
	var ops []Op
	var hits []Hit
	y := 2.0
	ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: "Top creators for " + briefing.ShortName(b.GameName), Font: FontTitle, Color: T.Text})
	y += lineH(FontTitle) + 2
	days := b.CreatorDays
	if days == 0 {
		days = 30
	}
	for _, ln := range Wrap(m, fmt.Sprintf("Ranked by views of their videos about this game in the last %d days. Links open their pages.", days), FontSmall, w-4, 3) {
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y, Text: ln, Font: FontSmall, Color: T.Text2})
		y += lineH(FontSmall)
	}
	y += 12
	all := ops
	for k, c := range b.Creators {
		ops = nil
		top := y
		ip := 12.0
		av := 36.0
		ini := strings.ToUpper(string([]rune(c.Name)[0]))
		ops = append(ops, Op{Kind: OpRoundRect, X: ip, Y: y + ip, W: av, H: av, Radius: 8, Fill: Mix(TokBrandAfkPurple, T.CardBg, 0.22)},
			Op{Kind: OpText, X: ip + (av-m.Width(ini, FontTitle))/2, Y: y + ip + (av-lineH(FontTitle))/2, Text: ini, Font: FontTitle, Color: T.Text})
		// Wide: link buttons on the right of the same row (compact list).
		chipsW := 0.0
		for _, l := range c.Links {
			chipsW += m.Width(l[0], FontSmallB) + 22 + 8
		}
		inline := w >= 600 && chipsW < w*0.45
		tx := ip + av + 12
		nm := fmt.Sprintf("%d. %s", k+1, c.Name)
		ops = append(ops, Op{Kind: OpText, X: tx, Y: y + ip, Text: nm, Font: FontHeadline, Color: T.Text})
		// Star: favorite this creator everywhere (global favorites).
		if c.Key != "" {
			sops, sh := starButton(tx+m.Width(nm, FontHeadline)+4, y+ip-3, favSet(st)[c.Key], c.Key, c.Name, -1)
			ops = append(ops, sops...)
			hits = append(hits, sh)
		}
		stat := count(c.Videos, "video", "videos") + " this month"
		if b.CreatorDays == 90 {
			stat = count(c.Videos, "video", "videos") + " in 90 days"
		}
		if c.Views > 0 {
			stat += " · " + compact(c.Views) + " views"
		}
		if !c.Latest.IsZero() {
			stat += " · latest " + briefing.Ago(c.Latest, now)
		}
		statW := w - tx - ip
		if inline {
			statW -= chipsW
		}
		ops = append(ops, Op{Kind: OpText, X: tx, Y: y + ip + lineH(FontHeadline), Text: line1(m, stat, FontSmall, statW), Font: FontSmall, Color: T.Text2})
		cy := y + ip + lineH(FontHeadline) + lineH(FontSmall) + 8
		// Link chips: inline on the right when wide, else wrapping below.
		cx := tx
		if inline {
			cx = w - ip - chipsW + 8
			cy = y + ip + (av-26)/2
		}
		for j, l := range c.Links {
			lw := m.Width(l[0], FontSmallB) + 22
			if cx+lw > w-ip && cx > tx {
				cx = tx
				cy += 30
			}
			fill := Mix(TokBrandAfkPurple, T.CardBg, 0.14)
			ops = append(ops, Op{Kind: OpRoundRect, X: cx, Y: cy, W: lw, H: 26, Radius: 13, Fill: fill},
				Op{Kind: OpText, X: cx + 11, Y: cy + (26-lineH(FontSmallB))/2, Text: l[0], Font: FontSmallB, Color: T.Text})
			hits = append(hits, Hit{X: cx, Y: cy, W: lw, H: 26, Action: ActOpen, Index: -1000 - k*10 - j, URL: l[1], Key: true, Tip: c.Name + " on " + l[0]})
			cx += lw + 8
		}
		cy += 26
		if inline {
			cy = y + ip + av
		}
		if c.Index >= 0 {
			if s, ok := b.StoryAt(c.Index); ok {
				ln := "Latest: " + s.Title
				for _, t := range Wrap(m, ln, FontSmall, w-tx-ip, 2) {
					ops = append(ops, Op{Kind: OpText, X: tx, Y: cy + 8, Text: t, Font: FontSmall, Color: T.AccentSoft})
					cy += lineH(FontSmall)
				}
				hits = append(hits, Hit{X: tx, Y: cy - lineH(FontSmall)*2 + 4, W: w - tx - ip, H: lineH(FontSmall)*2 + 4, Action: ActOpen, Index: c.Index, Key: true, Tip: "Watch on YouTube"})
				cy += 8
			}
		}
		h := cy - top + ip
		all = append(all, Op{Kind: OpRoundRect, X: 0, Y: top, W: w, H: h, Radius: T.CardRadius, Fill: T.CardBg})
		all = append(all, ops...)
		y = top + h + 10
	}
	ops = all
	if hasPending(b.Creators) {
		note := "More social links are added as AFKed verifies them."
		ops = append(ops, Op{Kind: OpText, X: 2, Y: y + 2, Text: note, Font: FontSmall, Color: T.Text3})
		y += lineH(FontSmall) + 8
	}
	return ops, hits, y
}

func hasPending(cs []briefing.Creator) bool {
	for _, c := range cs {
		if c.Pending {
			return true
		}
	}
	return false
}
