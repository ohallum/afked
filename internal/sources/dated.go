package sources

import (
	"regexp"
	"strings"
)

// reDatedMonth: a month name followed by a day ("December 17", "Dec. 8th").
var reDatedMonth = regexp.MustCompile(`(?i)\b(jan(uary)?|feb(ruary)?|mar(ch)?|apr(il)?|may|june?|july?|aug(ust)?|sep(t(ember)?)?|oct(ober)?|nov(ember)?|dec(ember)?)\.? \d{1,2}(st|nd|rd|th)?\b`)

// ExtractDated keeps an official post's lines that carry a date, whole,
// up to 8 lines of at most 220 characters: list items and sentences
// ("December 17–23: Snow returns…"). Coming up reads them for a stated
// start; nothing is inferred from them.
func ExtractDated(raw string) []string {
	if raw == "" {
		return nil
	}
	raw = reScripts.ReplaceAllString(raw, " ")
	var out []string
	seen := map[string]bool{}
	for _, p := range reListSplit.Split(raw, -1) {
		for _, sent := range strings.Split(reSentence.ReplaceAllString(reHTMLBlockBreak(p), "$1\x00$2"), "\x00") {
			line := strings.TrimSpace(CleanText(sent))
			if line == "" || !reDatedMonth.MatchString(line) || seen[line] {
				continue
			}
			seen[line] = true
			out = append(out, Truncate(line, 220))
			if len(out) == 8 {
				return out
			}
		}
	}
	return out
}
