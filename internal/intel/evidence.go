package intel

import (
	"regexp"
	"strings"
	"unicode"

	"afked/internal/sources"
)

// Evidence is one supporting or contradicting piece for a story
// (Collective Intelligence, v3 §3). Text is the source's own words.
type Evidence struct {
	Kind   string // official | report | discussion | video | limitation | contradiction
	Text   string
	Source string
	URL    string
	Votes  int // upvotes or views behind it, when the source gives them
}

var (
	reLimit  = regexp.MustCompile(`(?i)\b(but|however|only works|only if|doesn't work|does not work|not worth|unless|downside|limited to|keep in mind|caveat|patched|nerfed|requires|need(s)? to)\b`)
	reContra = regexp.MustCompile(`(?i)\b(not true|wrong|debunk(ed)?|myth|actually (isn't|is not|doesn't)|misleading|false|fake|placebo|no difference)\b`)
	reBroken = regexp.MustCompile(`(?i)\b(no longer works?|patched( out)?|hotfixed|fixed the exploit|exploit (fixed|patched)|(has been |was |been )?removed from|disabled|bugged (quest|mission|achievement|challenge)s?|(quest|mission|achievement|challenge)s? (is |are )?(bugged|broken)|broken (quest|mission|achievement|challenge)s?|reverted|doesn't work anymore|stopped working|nerfed into the ground)\b`)
	reRising = regexp.MustCompile(`(?i)\b(rising|underrated|sleeper|overlooked|new meta|climbing|now meta|broken|op|best|strongest|dominat\w*|meta)\b`)
	reFarm   = regexp.MustCompile(`(?i)\b(farm(ing)?|fast(est)?|xp|gold|currency|efficient|route|level(ing)?|unlock|free|camo|grind)\b`)
)

// IsBrokenTitle: a report that something no longer works or was patched.
func IsBrokenTitle(t string) bool { return reBroken.MatchString(t) }

// IsRising: language of a rising pick or strong option.
func IsRising(t string) bool { return reRising.MatchString(t) }

// IsFarm: progression / farming opportunity language.
func IsFarm(t string) bool { return reFarm.MatchString(t) }

func evidenceKind(it sources.Item) string {
	switch roleOf(it) {
	case "official", "dev":
		return "official"
	case "community":
		return "discussion"
	case "creator":
		return "video"
	}
	if it.Kind == "video" {
		return "video"
	}
	return "report"
}

// buildEvidence: every report in the cluster, plus limitations and
// contradictions raised in the community's top comments.
func buildEvidence(c []sources.Item) []Evidence {
	var ev []Evidence
	for _, it := range c {
		votes := it.Engagement
		if it.Views > 0 {
			votes = it.Views
		}
		k := evidenceKind(it)
		if reContra.MatchString(it.Title) {
			k = "contradiction"
		}
		ev = append(ev, Evidence{Kind: k, Text: it.Title, Source: it.Source, URL: it.URL, Votes: votes})
		for _, t := range it.TLDR {
			switch {
			case reContra.MatchString(t):
				ev = append(ev, Evidence{Kind: "contradiction", Text: t, Source: it.Source + " comments", URL: it.URL, Votes: it.TLDRVotes})
			case reLimit.MatchString(t):
				ev = append(ev, Evidence{Kind: "limitation", Text: t, Source: it.Source + " comments", URL: it.URL, Votes: it.TLDRVotes})
			}
		}
	}
	return ev
}

// KeyTerms are a title's distinctive subjects: names with digits ("feng
// 82", "kar98k", "ak-47") and proper nouns ("arcane shot"). Used to link and
// merge reports about the same subject that headline clustering missed.
func KeyTerms(title string, ignore map[string]bool) []string {
	var out []string
	words := strings.FieldsFunc(title, func(r rune) bool { return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '.') })
	isProper := func(w string) bool { return len(w) > 0 && unicode.IsUpper([]rune(w)[0]) }
	for i, w := range words {
		w = strings.Trim(w, ".-")
		lw := strings.ToLower(w)
		if len(lw) < 2 || stop[lw] || ignore[lw] {
			continue
		}
		hasDigit := strings.IndexFunc(w, unicode.IsDigit) >= 0
		hasLetter := strings.IndexFunc(w, unicode.IsLetter) >= 0
		switch {
		case hasDigit && hasLetter && len(lw) >= 3: // kar98k, mp5, ak-47
			out = append(out, lw)
		case hasDigit && i > 0 && isProper(words[i-1]) && !commonWord[strings.ToLower(words[i-1])] && !ignore[strings.ToLower(words[i-1])]:
			out = append(out, strings.ToLower(words[i-1])+" "+lw) // feng 82
		case !hasDigit && isProper(w) && i > 0 && len(lw) >= 4 && !commonWord[lw] && i+1 < len(words) && isProper(words[i+1]) && !commonWord[strings.ToLower(words[i+1])]:
			out = append(out, lw+" "+strings.ToLower(words[i+1])) // arcane shot
		}
	}
	return out
}

var commonWord = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`best loadout loadouts build builds guide guides meta tier list season reloaded update patch notes new top
	how why what when this that warzone multiplayer ranked players player community reddit video videos watch live now still
	weapon weapons class classes change changes nerf nerfs buff buffs free event events reward rewards chapter mode modes`) {
		commonWord[w] = true
	}
}
