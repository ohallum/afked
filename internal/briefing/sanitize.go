package briefing

import (
	"regexp"
	"strings"
	"time"

	"afked/internal/sources"
)

// Sanitize is the one output pass every surface's lines go through
// (tester audit 2026-12-12, rule 4: Catch Up, cards, the story view,
// quotes, creator picks). It strips scraps and reports whether anything
// worth showing is left: timestamps ("At 9:05 in", "01:02:06", ISO
// dates), leftover labels ("ADJUSTMENTS:", "Blizzard News World of
// Warcraft ."), stray ". .", and cut-off fragments ("…" mid-sentence).
func Sanitize(line string) (string, bool) {
	t := sources.FixClock(FixTypos(strings.TrimSpace(line)))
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
	t = stripClocks(t)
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
	reDotDot    = regexp.MustCompile(`[\s\x{a0}]*\.[\s\x{a0}]+\.`)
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
		s.Title = DateVersion(FixTypos(s.Title))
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

// stripClocks drops video timestamps ("01:02:06") but keeps a time of day
// ("at 02:00:00 (UTC)", QA v0.95.2-RC6: Marvel Rivals read "at (UTC). .").
func stripClocks(t string) string {
	out, last := strings.Builder{}, 0
	for _, m := range reClock.FindAllStringIndex(t, -1) {
		before := strings.ToLower(strings.TrimSpace(t[:m[0]]))
		after := strings.TrimSpace(t[m[1]:])
		if strings.HasSuffix(before, " at") || before == "at" || reZoneNext.MatchString(after) {
			continue
		}
		out.WriteString(t[last:m[0]])
		out.WriteString(" ")
		last = m[1]
	}
	out.WriteString(t[last:])
	return out.String()
}

var reZoneNext = regexp.MustCompile(`^\(?(UTC|GMT|PT|PST|PDT|ET|EST|EDT|CET|CEST|BST|JST|KST|AEDT|server time)\b`)

// DateVersion: a version number that is a date reads as the date
// ("Marvel Rivals Version 20261231 Patch Notes" → "Marvel Rivals Dec 31,
// 2026 Patch Notes", QA v0.95.2-RC5..RC7). Only real calendar dates.
func DateVersion(t string) string {
	return reDateVersion.ReplaceAllStringFunc(t, func(m string) string {
		p := reDateVersion.FindStringSubmatch(m)
		d, err := time.Parse("20060102", p[1])
		if err != nil || d.Year() < 2015 || d.Year() > 2099 {
			return m
		}
		return d.Format("Jan 2, 2006")
	})
}

var reDateVersion = regexp.MustCompile(`(?i)\bversion\s+(20\d{6})\b`)
