package briefing

// Meta Intelligence V2 (docs/spec/meta-intelligence-v2.html): one model
// serves the Overview ("Top picks right now") and the Meta tab (build
// cards, movers, statistics). Everything is derived from data AFKed already
// holds and verifies — extracted builds, official patch facts, permitted
// statistics — and every pick carries its evidence type so popularity,
// expert opinion and official change are never confused (§06).

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
)

// Evidence types (§06 qualitative labels).
const (
	EvOfficial    = "official"    // the developer's own recommendation or change
	EvExpert      = "expert"      // specialist site / guide author
	EvCommunity   = "community"   // community observation
	EvStatistical = "statistical" // measured from match data (method shown)
)

// EvidenceLabel is the label shown on a pick.
func EvidenceLabel(kind string) string {
	switch kind {
	case EvOfficial:
		return "Official"
	case EvExpert:
		return "Expert pick"
	case EvCommunity:
		return "Community favorite"
	case EvStatistical:
		return "By the numbers"
	}
	return ""
}

// Pick is one top pick: a complete build when a source published one, or a
// statistical leader with its sample, never an invented tier.
type Pick struct {
	Name      string
	UseCase   string // "Long range", "Mid lane", ... when the source says so
	Why       string // one sentence in AFKed's words
	Evidence  string // Ev* constant
	Source    string
	URL       string
	Published time.Time
	Story     int // StoryAt index (-1: none)
	Slots     []sources.Slot
	Metric    string // statistical picks: "53.1% win rate"
	Sample    string // "41,200 matches"
	Trend     int    // +1 buffed / rising, -1 nerfed / falling
	Image     string // permitted asset URL when known (rights-checked source)
}

// Mover is an official balance change from the latest patch.
type Mover struct {
	Subject string
	Change  string // "+25%" or "1150 → 1275"
	Kind    string // buff | nerf
	Text    string // the change line
}

// StatPick is one row of permitted statistical meta (e.g. OpenDota).
type StatPick struct {
	Name, Role, Image string
	WinRate           float64 // 0-100
	Matches           int
	PickRate          float64 // 0-100, of matches in the bracket
	Trend             int     // +1 / -1 vs the previous snapshot, 0 unknown
}

// MetaStats is a permitted statistics snapshot with its method (§06:
// preserve methodology, bracket and window).
type MetaStats struct {
	Source  string // "OpenDota"
	URL     string // attribution link
	Bracket string // "Immortal" ...
	Window  string // "recent public matches"
	Fetched time.Time
	Picks   []StatPick
}

// MetaBrief is the shared Overview/Meta model.
type MetaBrief struct {
	Picks   []Pick // ranked; the Overview shows the first 3
	Rising  []Mover
	Falling []Mover
	Patch   string // latest patch title (validation context)
	Checked time.Time
	Stats   *MetaStats
	// Unchanged: nothing meaningful changed since the last session (§06:
	// "If no meaningful changes, say so").
	Unchanged bool
}

var reUseCase = regexp.MustCompile(`(?i)\b(long[- ]range|close[- ]range|mid[- ]range|sniper|smg|assault rifle|shotgun|marksman|lmg|battle rifle|resurgence|ranked|solo|duo|quads?|pvp|pve|raid|mythic\+?|m\+|dungeons?|top lane|jungle|mid lane|bot lane|support|healer|tank|dps)\b`)

// reRangeWord: range words that belong on the use-case line, not the name
// (weapon classes like "SMG" stay in the name).
var reRangeWord = regexp.MustCompile(`(?i)\b(long|close|mid)[- ]range\b`)

// useCase reads a use case the source itself states (title or slots).
func useCase(s Story) string {
	if m := reUseCase.FindString(s.Title); m != "" {
		return strings.Title(strings.ToLower(strings.ReplaceAll(m, "-", " ")))
	}
	return ""
}

func evidenceOf(s Story) string {
	switch {
	case s.Official || s.Role == "official" || s.Role == "dev":
		return EvOfficial
	case s.Role == "community" || strings.HasPrefix(s.Source, "r/"):
		return EvCommunity
	}
	return EvExpert
}

func whyLine(s Story) string {
	for _, f := range s.Facts {
		if f.Kind == "buff" || f.Kind == "nerf" || f.Kind == "change" {
			if t := strings.TrimSpace(f.Text); t != "" && !weakLine(t) {
				return sources.Truncate(t, 110)
			}
		}
	}
	if sm := strings.TrimSpace(s.Summary); sm != "" && !weakLine(sm) {
		if i := strings.IndexAny(sm, ".!?"); i > 20 && i < 140 {
			sm = sm[:i+1]
		}
		return sources.Truncate(sm, 110)
	}
	return ""
}

// MetaFor builds the shared model from a briefing.
func MetaFor(b Briefing) MetaBrief {
	mb := MetaBrief{Checked: b.CachedAt, Stats: b.MetaStats}
	if b.LatestPatch != nil {
		mb.Patch = b.LatestPatch.Title
		for _, f := range b.LatestPatch.Facts {
			if f.Kind != "buff" && f.Kind != "nerf" {
				continue
			}
			c := intel.Quantify(f)
			if c.Subject == "" || !c.Numeric {
				continue
			}
			mv := Mover{Subject: c.Subject, Kind: c.Kind, Text: f.Text, Change: c.PctLabel()}
			if mv.Change == "" {
				mv.Change = c.Values()
			}
			if c.Kind == "buff" && len(mb.Rising) < 5 {
				mb.Rising = append(mb.Rising, mv)
			} else if c.Kind == "nerf" && len(mb.Falling) < 5 {
				mb.Falling = append(mb.Falling, mv)
			}
		}
	}
	// Builds the sources actually published, freshest and strongest first.
	type cand struct {
		p     Pick
		score float64
	}
	var cs []cand
	seen := map[string]bool{}
	add := func(s Story, idx int) {
		if len(s.Loadout) < 3 {
			return
		}
		name := sources.LoadoutName(s.Title)
		if name == "" {
			name = sources.Truncate(s.Title, 48)
		}
		name = cleanPickName(name)
		key := strings.ToLower(name)
		if seen[key] {
			return
		}
		seen[key] = true
		p := Pick{Name: name, UseCase: useCase(s), Why: whyLine(s), Evidence: evidenceOf(s), Source: firstNonEmptyS(s.Publisher, s.Source),
			URL: s.URL, Published: s.Published, Story: idx, Slots: s.Loadout}
		sc := s.Score
		if s.Earlier || s.Older {
			sc -= 1000 // still useful, but behind anything new
		}
		cs = append(cs, cand{p, sc})
	}
	for i, s := range b.Stories {
		add(s, i)
	}
	for k, s := range b.Library[intel.Meta] {
		add(s, len(b.Stories)+k)
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].score > cs[j].score })
	for _, c := range cs {
		mb.Picks = append(mb.Picks, c.p)
	}
	// Statistical leaders (permitted source, method shown).
	if st := b.MetaStats; st != nil {
		for _, sp := range st.Picks {
			if len(mb.Picks) >= 8 {
				break
			}
			mb.Picks = append(mb.Picks, Pick{Name: sp.Name, UseCase: sp.Role, Evidence: EvStatistical, Source: st.Source, URL: st.URL,
				Published: st.Fetched, Story: -1, Metric: fmt.Sprintf("%.1f%% win rate", sp.WinRate),
				Sample: fmt.Sprintf("%s matches · %s", thousands(sp.Matches), st.Bracket), Trend: sp.Trend, Image: sp.Image})
		}
	}
	// No published builds or statistics: no picks. The patch movers carry
	// the official changes; a buff is never presented as a pick (§06).
	mb.Unchanged = !b.LatestPatchNew && b.NewsCount() == 0
	return mb
}

func thousands(n int) string {
	s := fmt.Sprint(n)
	var o []byte
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			o = append(o, ',')
		}
		o = append(o, s[i])
	}
	return string(o)
}

// BuildText is a build as plain text for "Copy build".
func BuildText(p Pick) string {
	var sb strings.Builder
	sb.WriteString(p.Name)
	if p.UseCase != "" {
		sb.WriteString(" (" + p.UseCase + ")")
	}
	sb.WriteString("\n")
	for _, s := range p.Slots {
		sb.WriteString(s.Name + ": " + s.Value + "\n")
	}
	if p.Source != "" {
		sb.WriteString("Source: " + p.Source)
		if p.URL != "" {
			sb.WriteString(" " + p.URL)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// cleanPickName drops the use case from a build name ("long-range Vanta AR"
// -> "Vanta AR"; the use case has its own line) and capitalises it.
func cleanPickName(n string) string {
	n = strings.TrimSpace(reRangeWord.ReplaceAllString(n, ""))
	n = strings.Trim(n, " -–:")
	if n == "" {
		return n
	}
	r := []rune(n)
	if r[0] >= 'a' && r[0] <= 'z' {
		r[0] -= 'a' - 'A'
	}
	return string(r)
}
