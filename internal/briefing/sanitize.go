package briefing

import (
	"regexp"
	"strings"
)

// Sanitize is the one output pass every surface's lines go through
// (tester audit 2026-12-12, rule 4: Catch Up, cards, the story view,
// quotes, creator picks). It strips scraps and reports whether anything
// worth showing is left: timestamps ("At 9:05 in", "01:02:06", ISO
// dates), leftover labels ("ADJUSTMENTS:", "Blizzard News World of
// Warcraft ."), stray ". .", and cut-off fragments ("…" mid-sentence).
func Sanitize(line string) (string, bool) {
	t := FixTypos(strings.TrimSpace(line))
	// A change with its subject lost ("→ Reduced the stamina…") or a name
	// cut out of the sentence ("has been released for . This patch aims to
	// bring support the , …") says nothing (tester P0, 2026-12-13).
	if reBareArrow.MatchString(t) || reLostNoun.MatchString(t) {
		return "", false
	}
	t = reChapterTime.ReplaceAllString(t, "")
	t = reKindLabel.ReplaceAllString(t, "")
	t = reReportedBy.ReplaceAllString(t, "")
	t = reTimeAt.ReplaceAllString(t, "")
	t = reISOStamp.ReplaceAllString(t, "")
	t = reClock.ReplaceAllString(t, " ")
	t = reFeedLabel.ReplaceAllString(t, "")
	t = reDotDot.ReplaceAllString(t, ".")
	t = strings.TrimSpace(reSpaces.ReplaceAllString(t, " "))
	t = strings.TrimLeft(t, ".·-–— ")
	if t == "" || len([]rune(t)) < 6 || (len(reWord.FindAllString(t, -1)) < 3 && !strings.ContainsAny(t, "0123456789→%")) {
		return "", false // nothing left, or a bare heading ("Game Updates")
	}
	if i := strings.Index(t, "…"); i >= 0 && i < len(t)-len("…") && !strings.Contains(t[i:], "(") {
		return "", false // a fragment cut mid-sentence, then more text
	}
	return t, true
}

var (
	reTimeAt    = regexp.MustCompile(`(?i)\bat \d{1,2}:\d{2}(:\d{2})? in\s*["“]?[^"”]*["”]?:?\s*`)
	reISOStamp  = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d(:\d\d(\.\d+)?)?Z?\.?`)
	reClock     = regexp.MustCompile(`(^|\s)\d{1,2}:\d{2}:\d{2}(\s|$)`)
	reFeedLabel = regexp.MustCompile(`(?i)^(blizzard news (world of warcraft|overwatch|diablo)\s*\.?|adjustments:|reported by \d+ sources:[^.]*\.?)\s*`)
	reDotDot    = regexp.MustCompile(`\s*\.\s+\.`)
	reSpaces    = regexp.MustCompile(`\s{2,}`)
	// Tester P1, 2026-12-13 (one sanitizer on every surface).
	reBareArrow   = regexp.MustCompile(`^(→|->|⇒|➔)`)
	reLostNoun    = regexp.MustCompile(`(?i)\b(for|the|of|on|to|in|with|support|from|at|by|and)\s+[.,;]`)
	reChapterTime = regexp.MustCompile(`^\d{1,2}:\d{2}(:\d{2})?\s+`)                          // "6:52 STORM PROTECTION"
	reKindLabel   = regexp.MustCompile(`(?i)^(buffed|nerfed|buff|nerf|changed|fixed)\s*:\s*`) // a raw "Nerfed:" prefix
	reReportedBy  = regexp.MustCompile(`(?i)\s*reported by \d+ sources:?\s*`)
)

// cleanStories runs every story's shown text through the one sanitizer:
// highlights (dropped when nothing's left), change lines, the summary,
// and the headline's known typos. In place.
func cleanStories(ss []Story) {
	for i := range ss {
		s := &ss[i]
		s.Title = FixTypos(s.Title)
		var hl []string
		for _, h := range s.Highlights {
			if t, ok := Sanitize(h); ok {
				hl = append(hl, t)
			}
		}
		s.Highlights = hl
		for k := range s.Facts {
			if t, ok := Sanitize(s.Facts[k].Text); ok {
				s.Facts[k].Text = t
			}
		}
		if s.Summary != "" {
			if t, ok := Sanitize(s.Summary); ok {
				s.Summary = t
			} else {
				s.Summary = ""
			}
		}
	}
}

// FixTypos corrects source typos AFKed has seen in official notes
// (audit 2026-12-14: "Crpyto's drone"). Whole words, case kept.
func FixTypos(t string) string {
	if !reTypo.MatchString(t) {
		return t
	}
	return reTypo.ReplaceAllStringFunc(t, func(w string) string {
		if r, ok := typos[strings.ToLower(w)]; ok {
			if w[0] >= 'A' && w[0] <= 'Z' {
				return strings.ToUpper(r[:1]) + r[1:]
			}
			return r
		}
		return w
	})
}

var typos = map[string]string{"crpyto": "crypto", "wraith's'": "wraith's", "valkryie": "valkyrie", "bloodhoud": "bloodhound", "pathfidner": "pathfinder", "caustic's's": "caustic's", "teh": "the", "dmaage": "damage", "damge": "damage"}

var reTypo = func() *regexp.Regexp {
	var ws []string
	for k := range typos {
		ws = append(ws, regexp.QuoteMeta(k))
	}
	return regexp.MustCompile(`(?i)\b(` + strings.Join(ws, "|") + `)\b`)
}()
