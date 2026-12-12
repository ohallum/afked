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
	t := strings.TrimSpace(line)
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
)
