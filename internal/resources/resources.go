// Package resources is the AFKed Resources engine: a gaming toolkit
// tailored to whatever game is running (Resources handoff, 2026-12-10).
//
// Two layers, both local and free:
//
//  1. The bundled registry (registry.json): curated tools with stable IDs,
//     mapped to exact games and editions. Retail WoW tools never show for
//     Classic or WoW Forever; Path of Exile 1 and 2 stay separate.
//  2. Universal resources derived from the catalog for every game AFKed
//     detects, with no per-game design: official site, Steam community
//     hub and guides, SteamDB, PCGamingWiki, subreddits and verified
//     Discord servers.
//
// Nothing here fetches anything: links open in the browser only when the
// player clicks. URLs are validated (HTTPS, public host, no executables)
// before they can be shown.
package resources

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"afked/internal/catalog"
)

//go:embed registry.json
var registryJSON []byte

// status.json: written by cmd/resourcecheck in CI (link checks).
//
//go:embed status.json
var statusJSON []byte

// Categories, in display order.
var Categories = []string{"Official", "Databases", "Builds", "Performance", "Addons/Mods", "Guides", "Maps", "Economy", "Esports", "Community", "Progress", "Utilities"}

// Intents: what the player wants to do.
var Intents = []string{"improve build", "find gear", "make currency", "analyze gameplay", "customize UI", "find community", "explore map", "track progress", "learn game", "optimize performance", "tier sets"}

// Resource is one bookmarkable tool.
type Resource struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Desc        string   `json:"desc"`
	Categories  []string `json:"categories"`
	Intents     []string `json:"intents"`
	Credibility string   `json:"credibility"` // official | established | community
	Usefulness  float64  `json:"usefulness"`  // 0..1, curated
	Pricing     string   `json:"pricing"`     // free | freemium | paid | "" (unknown: not shown)
	Status      string   `json:"status"`      // seed | verified | unavailable | quarantined
	Checked     string   `json:"checked"`     // date of the last successful link check
	Evidence    string   `json:"evidence"`

	// Set when matched to a game.
	Compat string `json:"-"` // "exact" | "shared" | "universal"
	Auto   bool   `json:"-"` // derived from the catalog
	Note   string `json:"-"` // compatibility note ("All editions", "Classic only")
}

// Mapping attaches a resource to games.
type Mapping struct {
	Resource string   `json:"resource"`
	Games    []string `json:"games"`  // "game" or "game@edition"
	Shared   bool     `json:"shared"` // every edition of the listed base games
}

// Registry is the bundled data.
type Registry struct {
	Version   int        `json:"version"`
	Updated   string     `json:"updated"`
	Resources []Resource `json:"resources"`
	Mappings  []Mapping  `json:"mappings"`
	byID      map[string]Resource
	status    map[string]linkStatus
}

var (
	once sync.Once
	reg  *Registry
	regE error
)

type linkStatus struct {
	Checked  string
	Failures int
	Last     string
}

// gone: two failures in a row that say the page is gone (404/410, the
// host no longer exists, a broken certificate). A timeout or a 401/403
// from the link checker's datacenter IP says nothing about players
// (2026-12-15: callofduty.com timed out from CI and Call of Duty lost its
// patch-notes and blog tools).
func (s linkStatus) gone() bool {
	if s.Failures < 2 {
		return false
	}
	return !reTransient.MatchString(s.Last)
}

var reTransient = regexp.MustCompile(`(?i)deadline exceeded|timeout|timed out|connection reset|EOF|HTTP (401|403|429|5\d\d)\b|too many redirects`)

// Load returns the bundled registry (parsed once).
func Load() (*Registry, error) {
	once.Do(func() {
		var r Registry
		if err := json.Unmarshal(registryJSON, &r); err != nil {
			regE = err
			return
		}
		// Link-check results: verified with a date, or unavailable after
		// two failures in a row (one failure keeps last-known-good).
		var st map[string]linkStatus
		_ = json.Unmarshal(statusJSON, &st)
		r.status = st
		r.byID = map[string]Resource{}
		for i, x := range r.Resources {
			if s, ok := st[x.ID]; ok {
				switch {
				case s.gone():
					x.Status = "unavailable"
				case s.Checked != "":
					x.Status, x.Checked = "verified", s.Checked
				}
				r.Resources[i] = x
			}
			r.byID[x.ID] = x
		}
		reg = &r
	})
	return reg, regE
}

// SafeURL: only public HTTPS pages, never local or private networks,
// credentials in URLs, or direct downloads of programs.
func SafeURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" {
		return fmt.Errorf("not https: %s", raw)
	}
	if u.User != nil {
		return fmt.Errorf("credentials in URL: %s", raw)
	}
	h := strings.ToLower(u.Hostname())
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".internal") || !strings.Contains(h, ".") {
		return fmt.Errorf("not a public host: %s", raw)
	}
	if ip := net.ParseIP(h); ip != nil {
		return fmt.Errorf("IP address host: %s", raw)
	}
	p := strings.ToLower(u.Path)
	for _, ext := range []string{".exe", ".msi", ".bat", ".cmd", ".ps1", ".scr", ".dll", ".zip", ".rar", ".7z"} {
		if strings.HasSuffix(p, ext) {
			return fmt.Errorf("direct download: %s", raw)
		}
	}
	return nil
}

// Validate checks the whole registry (used by tests and CI).
func (r *Registry) Validate(cat *catalog.Catalog) []string {
	var probs []string
	cats, ints := set(Categories), set(Intents)
	seenURL := map[string]string{}
	for _, x := range r.Resources {
		if x.ID == "" || x.Name == "" || x.Desc == "" {
			probs = append(probs, "incomplete resource: "+x.ID)
		}
		if err := SafeURL(x.URL); err != nil {
			probs = append(probs, x.ID+": "+err.Error())
		}
		if o, ok := seenURL[canonical(x.URL)]; ok {
			probs = append(probs, x.ID+": same URL as "+o)
		}
		seenURL[canonical(x.URL)] = x.ID
		for _, c := range x.Categories {
			if !cats[c] {
				probs = append(probs, x.ID+": unknown category "+c)
			}
		}
		for _, i := range x.Intents {
			if !ints[i] {
				probs = append(probs, x.ID+": unknown intent "+i)
			}
		}
		if len(x.Desc) > 110 {
			probs = append(probs, x.ID+": description over 110 characters")
		}
	}
	mapped := map[string]bool{}
	for _, m := range r.Mappings {
		if _, ok := r.byID[m.Resource]; !ok {
			probs = append(probs, "mapping to unknown resource "+m.Resource)
		}
		mapped[m.Resource] = true
		for _, g := range m.Games {
			base, ed := catalog.SplitKey(g)
			cg := cat.LookupKey(base)
			if cg == nil {
				probs = append(probs, m.Resource+": unknown game "+g)
				continue
			}
			if ed != "" && cg.Edition(ed) == nil {
				probs = append(probs, m.Resource+": unknown edition "+g)
			}
		}
	}
	for _, x := range r.Resources {
		if !mapped[x.ID] {
			probs = append(probs, x.ID+": not mapped to any game")
		}
	}
	return probs
}

func set(xs []string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// canonical: scheme-less, lower-case host, no trailing slash, no "www.".
func canonical(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	return h + strings.TrimSuffix(u.EscapedPath(), "/") + "?" + u.RawQuery
}

// For returns every resource for a detected game key ("game" or
// "game@edition"): curated matches first, then universal ones, with
// duplicate URLs removed. Unknown edition (a game with editions detected
// without one): shared resources only.
func For(key string, cat *catalog.Catalog, communities []catalog.Community) []Resource {
	r, err := Load()
	if err != nil || cat == nil {
		return nil
	}
	base, ed := catalog.SplitKey(key)
	cg := cat.LookupKey(base)
	if cg == nil {
		return nil
	}
	hasEditions := len(cg.Editions) > 0
	var out []Resource
	seen := map[string]bool{}
	add := func(x Resource) {
		if SafeURL(x.URL) != nil || x.Status == "quarantined" {
			return
		}
		k := canonical(x.URL)
		if seen[k] {
			return
		}
		seen[k] = true
		out = append(out, x)
	}
	for _, m := range r.Mappings {
		x, ok := r.byID[m.Resource]
		if !ok {
			continue
		}
		for _, g := range m.Games {
			// Mappings name games by their saved keys (steam-3606480 for
			// Black Ops 7): resolve them to the hub title (v0.71 P0.2).
			g = cat.Canonical(g)
			gb, ge := catalog.SplitKey(g)
			if gb != cg.ID && gb != cat.KeyOf(cg) {
				continue
			}
			switch {
			case m.Shared && ge == "":
				x.Compat, x.Note = "shared", ""
				if hasEditions {
					x.Note = "All editions"
				}
			case ge != "" && ge == ed:
				x.Compat = "exact"
			case ge == "" && (!hasEditions || cg.Hub):
				x.Compat = "exact" // a hub's own tools serve every title
			default:
				continue // another edition, or an unknown edition
			}
			if ge != "" && hasEditions {
				x.Note = editionNote(cg, m.Games)
			}
			add(x)
			break
		}
	}
	// The game's intelligence profile names where its players look, by
	// topic (ADR-0021); those join the Toolkit, link-checked in CI.
	for _, x := range ProfileResources(cat.ProfileForKey(key)) {
		add(x)
	}
	hasOfficial := false
	for _, x := range out {
		hasOfficial = hasOfficial || has(x.Categories, "Official")
	}
	for _, x := range universal(cg, communities) {
		if hasOfficial && has(x.Categories, "Official") {
			continue // one official site is enough
		}
		add(x)
	}
	return out
}

// editionNote: which editions a mapping supports, in plain words
// ("Retail only", "Retail & Classic").
func editionNote(g *catalog.Game, games []string) string {
	var names []string
	for _, k := range games {
		b, e := catalog.SplitKey(k)
		if b != g.ID || e == "" {
			continue
		}
		n := e
		if ed := g.Edition(e); ed != nil && ed.Name != g.Name {
			n = strings.TrimPrefix(ed.Name, "WoW ")
		}
		names = append(names, strings.ToUpper(n[:1])+n[1:])
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0] + " only"
	}
	return strings.Join(names, " & ")
}

// universal: resources every game gets from data AFKed already holds and
// has verified (the catalog's own sources), never guessed URLs.
func universal(g *catalog.Game, comms []catalog.Community) []Resource {
	var out []Resource
	u := func(id, name, link, desc string, cats, intents []string, cred string, use float64) {
		out = append(out, Resource{ID: id, Name: name, URL: link, Desc: desc, Categories: cats, Intents: intents,
			Credibility: cred, Usefulness: use, Status: "verified", Evidence: "AFKed catalog source", Compat: "universal", Auto: true, Note: "All editions"})
	}
	// Official site: the catalog's official news page (already a source).
	for _, f := range g.Feeds {
		if f.Kind == "official" && f.Role == "official" && !strings.Contains(f.URL, "rss") && !strings.Contains(f.URL, "feed") {
			u("auto-official-"+f.ID, f.Name, f.URL, "Official news and announcements.", []string{"Official"}, []string{"learn game"}, "official", 0.7)
			break
		}
	}
	if id := g.SteamAppID; id > 0 {
		u("auto-steam-hub", "Steam Community hub", fmt.Sprintf("https://steamcommunity.com/app/%d", id), "Screenshots, discussions and player guides on Steam.", []string{"Community"}, []string{"find community"}, "official", 0.55)
		u("auto-steam-guides", "Steam Guides", fmt.Sprintf("https://steamcommunity.com/app/%d/guides/", id), "Player-written guides for this game on Steam.", []string{"Guides"}, []string{"learn game"}, "community", 0.65)
		u("auto-pcgw", "PCGamingWiki", fmt.Sprintf("https://www.pcgamingwiki.com/api/appid.php?appid=%d", id), "Fixes, settings and performance tweaks for PC.", []string{"Performance"}, []string{"optimize performance"}, "established", 0.75)
		u("auto-steamdb", "SteamDB", fmt.Sprintf("https://steamdb.info/app/%d/", id), "Update history, player counts and price history.", []string{"Databases", "Progress"}, []string{"learn game"}, "established", 0.5)
	}
	// Discord servers and subreddits live in the Community tab, not the
	// Toolkit (founder, 2026-12-10: "community and tool kit showing
	// discord too?"). The Toolkit is for tools.
	_ = comms
	return out
}

// Prefs are the player's local signals (favorites and recent opens).
type Prefs struct {
	Favorites map[string]bool
	Pinned    map[string]bool // on the minimized icon (founder, 2026-12-11)
	// AllEditions: pinned for every edition this resource serves; Share:
	// the editions' family name when that option exists ("WoW").
	AllEditions map[string]bool
	Share       map[string]string
	Opened      map[string]time.Time
}

// Score: exact compatibility 35%, usefulness 25%, credibility 20%,
// maintenance 10%, local preference 10% (handoff §05). Incompatible and
// blocked resources never reach here.
func Score(x Resource, p Prefs, now time.Time) float64 {
	compat := map[string]float64{"exact": 1, "shared": 0.75, "universal": 0.6}[x.Compat]
	cred := map[string]float64{"official": 1, "established": 0.8, "community": 0.6}[x.Credibility]
	maint := 0.6 // seeded, not yet link-checked
	switch {
	case x.Status == "unavailable":
		maint = 0
	case x.Auto:
		maint = 0.9
	case x.Checked != "":
		if t, err := time.Parse("2006-01-02", x.Checked); err == nil && now.Sub(t) < 60*24*time.Hour {
			maint = 1
		} else {
			maint = 0.7
		}
	}
	pref := 0.0
	if p.Favorites[x.ID] {
		pref = 1
	} else if t, ok := p.Opened[x.ID]; ok && now.Sub(t) < 30*24*time.Hour {
		pref = 0.6
	}
	return 35*compat + 25*x.Usefulness + 20*cred + 10*maint + 10*pref
}

// Rank sorts by Score (stable, deterministic).
func Rank(xs []Resource, p Prefs, now time.Time) []Resource {
	out := append([]Resource(nil), xs...)
	sort.SliceStable(out, func(i, j int) bool {
		si, sj := Score(out[i], p, now), Score(out[j], p, now)
		if si != sj {
			return si > sj
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Essentials: up to 8 genuinely useful tools (not a forced minimum):
// curated, compatible, available, and not just a community link.
func Essentials(ranked []Resource, p Prefs, now time.Time) []Resource {
	var out []Resource
	for _, x := range ranked {
		if len(out) == 8 {
			break
		}
		if x.Status == "unavailable" || (x.Auto && !has(x.Categories, "Performance")) || x.Usefulness < 0.7 {
			continue
		}
		out = append(out, x)
	}
	return out
}

func has(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// Match: category and intent filters plus a search over name,
// description, categories and intents. Empty filters match everything.
func Match(x Resource, category, intent, query string) bool {
	if category != "" && !has(x.Categories, category) {
		return false
	}
	if intent != "" && !has(x.Intents, intent) {
		return false
	}
	if q := strings.ToLower(strings.TrimSpace(query)); q != "" {
		hay := strings.ToLower(x.Name + " " + x.Desc + " " + strings.Join(x.Categories, " ") + " " + strings.Join(x.Intents, " ") + " " + x.URL)
		for _, w := range strings.Fields(q) {
			if !strings.Contains(hay, w) {
				return false
			}
		}
	}
	return true
}

// ProfileID: the Toolkit/link-check ID of a profile source.
func ProfileID(link string) string { return "profile:" + canonical(link) }

// ProfileResources: a game profile's trusted sources as Toolkit entries.
func ProfileResources(p *catalog.IntelProfile) []Resource {
	if p == nil {
		return nil
	}
	reg, _ := Load()
	var out []Resource
	for _, s := range p.Sources {
		cats, ints, desc := map[string]bool{}, map[string]bool{}, []string{}
		for _, id := range s.Topics {
			t, ok := p.Topic(id)
			if !ok {
				continue
			}
			desc = append(desc, t.Label)
			switch t.Kind {
			case "loadout", "build", "deck", "setup":
				cats["Builds"], ints["improve build"] = true, true
			case "farm", "economy":
				cats["Economy"], ints["make currency"] = true, true
			case "map", "base", "creations":
				cats["Maps"], ints["explore map"] = true, true
			case "mods":
				cats["Addons/Mods"], ints["customize UI"] = true, true
			case "esports":
				cats["Esports"], ints["find community"] = true, true
			case "patch", "event":
				if s.Kind == "official" {
					cats["Official"] = true
				}
				ints["learn game"] = true
			case "meta":
				cats["Builds"], ints["improve build"] = true, true
			default:
				cats["Guides"], ints["learn game"] = true, true
			}
		}
		switch s.Kind {
		case "database", "stats", "wiki":
			cats["Databases"] = true
		case "community", "creator":
			cats["Community"] = true
		}
		cred := map[string]string{"official": "official", "community": "community", "creator": "community"}[s.Kind]
		if cred == "" {
			cred = "established"
		}
		d := strings.Join(desc, ", ")
		if len(d) > 100 {
			d = d[:97] + "..."
		}
		x := Resource{ID: ProfileID(s.URL), Name: s.Name, URL: s.URL, Desc: "Where players look for " + strings.ToLower(d) + ".",
			Credibility: cred, Usefulness: 0.7, Status: "seed", Evidence: "AFKed game profile", Compat: "exact", Auto: true}
		for _, c := range Categories {
			if cats[c] {
				x.Categories = append(x.Categories, c)
			}
		}
		for _, i := range Intents {
			if ints[i] {
				x.Intents = append(x.Intents, i)
			}
		}
		if reg != nil {
			if st, ok := reg.status[x.ID]; ok {
				switch {
				case st.gone():
					continue // twice gone: not shown
				case st.Checked != "":
					x.Status, x.Checked = "verified", st.Checked
				}
			}
		}
		out = append(out, x)
	}
	return out
}

// MappedKeys: the canonical game keys a registry resource is mapped to
// (v0.71 P0.5). A shared mapping covers the base game and every edition.
// Nil for resources outside the registry (universal and profile links,
// which are built per game).
func MappedKeys(id string, cat *catalog.Catalog) []string {
	r, err := Load()
	if err != nil || cat == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(k string) {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for _, m := range r.Mappings {
		if m.Resource != id {
			continue
		}
		for _, g := range m.Games {
			g = cat.Canonical(g)
			add(g)
			if b, e := catalog.SplitKey(g); e == "" && m.Shared {
				if cg := cat.LookupKey(b); cg != nil {
					for _, ed := range cg.Editions {
						add(cat.Canonical(b + "@" + ed.ID))
					}
				}
			}
		}
	}
	return out
}

// ServesKey: whether a pinned or starred resource may show on this game
// (P0.5: no cross-family pins). Registry resources must be mapped to the
// key (or its hub); anything else was saved from this game's own Toolkit.
func ServesKey(id, key string, cat *catalog.Catalog) bool {
	keys := MappedKeys(id, cat)
	if len(keys) == 0 {
		return true
	}
	base, _ := catalog.SplitKey(key)
	for _, k := range keys {
		if k == key || k == base {
			return true
		}
	}
	return false
}

// EditionKeys: the editions of key's game that this resource serves, when
// it serves more than one (the "Pin for all WoW editions" option). Nil
// when the game has no editions or the resource serves only this one.
func EditionKeys(id, key string, cat *catalog.Catalog) []string {
	if cat == nil {
		return nil
	}
	base, ed := catalog.SplitKey(key)
	cg := cat.LookupKey(base)
	if cg == nil || len(cg.Editions) < 2 || ed == "" {
		return nil
	}
	var out []string
	for _, e := range cg.Editions {
		k := cat.Canonical(base + "@" + e.ID)
		for _, x := range For(k, cat, nil) {
			if x.ID == id {
				out = append(out, k)
				break
			}
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// ByID: a registry resource by its ID.
func ByID(id string) (Resource, bool) {
	r, err := Load()
	if err != nil {
		return Resource{}, false
	}
	x, ok := r.byID[id]
	return x, ok
}

// ShortFamily: how players name a game family ("World of Warcraft" →
// "WoW", "Call of Duty" → "CoD"); short names stay as they are.
func ShortFamily(name string) string {
	w := strings.Fields(name)
	if len(w) < 3 {
		return name
	}
	var b strings.Builder
	for _, x := range w {
		b.WriteRune([]rune(x)[0]) // "of" keeps its case: WoW, CoD
	}
	return b.String()
}
