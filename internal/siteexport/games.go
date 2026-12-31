package siteexport

// Game pages: one per catalogued game, generated from data AFKed already
// holds and verifies (catalog blurb, tags, the sources AFKed checks, the
// CI-verified top Discord servers). They answer high-intent searches
// ("<game> patch notes", "<game> update", "<game> discord server") with
// genuine, useful facts, and appear automatically for every game added to
// the catalog. Nothing is copied from sources; nothing is invented.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"afked/internal/catalog"
)

type chrome struct {
	style, open, header, footer string
}

var (
	reStyle  = regexp.MustCompile(`(?s)<style>.*?</style>`)
	reOpen   = regexp.MustCompile(`<div data-site-version="[^"]*"[^>]*>`)
	reHeader = regexp.MustCompile(`(?s)<header.*?</header>`)
	reFooter = regexp.MustCompile(`(?s)<footer.*?</footer>`)
)

// chromeFrom takes the shared header, footer and styles from an exported
// canvas page, so generated pages always match the designed site.
func chromeFrom(page string) chrome {
	// The download page's own style block (links, handoff), not the shared
	// font block that comes first: game pages had default blue, underlined
	// links since the fonts were self-hosted (found in the R3 review).
	style := ""
	for _, st := range reStyle.FindAllString(page, -1) {
		if strings.Contains(st, "a{color:") {
			style = st
		}
	}
	return chrome{style, reOpen.FindString(page), reHeader.FindString(page), reFooter.FindString(page)}
}

func (c chrome) page(m Meta, main string) string {
	var o strings.Builder
	o.WriteString(m.head())
	o.WriteString(fontsHead)
	o.WriteString(c.style + "\n")
	o.WriteString(`<style>.afk-g a.afk-row:hover{border-color:#6944CC !important}.afk-g table{border-collapse:collapse;width:100%}.afk-g td,.afk-g th{padding:12px 10px;border-bottom:1px solid #2E2A44;text-align:left}.afk-g th{font-family:'JetBrains Mono',monospace;font-size:12px;color:#8E8EA3;font-weight:500}@media (max-width:600px){.afk-g h1{font-size:34px !important;letter-spacing:-1px !important}.afk-g .afk-hide-sm{display:none}}@media (max-width:767px){.dn{display:none}}</style>` + "\n")
	if strings.Contains(main, `class="mbar"`) {
		o.WriteString(mobileBarCSS + "\n")
	}
	o.WriteString("</head>\n<body>\n")
	o.WriteString(c.open + "\n" + c.header + "\n" + main + "\n" + c.footer + "\n</div>\n")
	if strings.Contains(main, "data-afk-copy") || strings.Contains(main, "data-afk-share") {
		o.WriteString(handoffScript)
	}
	o.WriteString("</body>\n</html>\n")
	return o.String()
}

// Slug is a game's URL segment ("Baldur's Gate 3" -> "baldurs-gate-3").
func Slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r == '\'' || r == '’':
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func esc(s string) string { return htmlEscape(s) }

func fmtMembers(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%dK", n/1000)
	}
	return fmt.Sprint(n)
}

// sourcesFor lists, in plain words, what AFKed checks for a game. It reads
// the same catalog fields the app's source adapters use.
func sourcesFor(cat *catalog.Catalog, g *catalog.Game) []string {
	var out []string
	if g.SteamAppID > 0 {
		out = append(out, "Official news and patch notes from Steam")
	}
	seen := map[string]bool{}
	var sites []string
	for _, f := range g.Feeds {
		if f.Name != "" && !seen[f.Name] {
			seen[f.Name] = true
			sites = append(sites, f.Name)
		}
	}
	if len(sites) > 0 {
		out = append(out, "Game sites: "+strings.Join(sites, ", "))
	}
	if !g.SkipNewsSites && len(cat.NewsSites) > 0 {
		var ns []string
		for _, f := range cat.NewsSites {
			if !seen[f.Name] {
				seen[f.Name] = true
				ns = append(ns, f.Name)
			}
		}
		if len(ns) > 4 {
			ns = append(ns[:4], "more")
		}
		out = append(out, "Gaming news: "+strings.Join(ns, ", ")+" (only stories about "+g.Name+")")
	}
	if len(g.YouTube) > 0 {
		out = append(out, "The official YouTube channel")
	}
	if n := len(g.Creators); n > 0 {
		if n == 1 {
			out = append(out, "Videos from a creator who covers "+g.Name)
		} else {
			out = append(out, fmt.Sprintf("The most-watched videos from %d creators who cover %s", n, g.Name))
		}
	}
	return out
}

func gameTitle(name string) string {
	for _, t := range []string{name + " Patch Notes and Updates | AFKed", name + " Updates | AFKed"} {
		if len(t) <= 65 {
			return t
		}
	}
	return name + " | AFKed"
}

func gameDesc(g *catalog.Game, servers int) string {
	d := "Get your game time back. " + g.Name + " patch notes and updates, when you launch the game. Free for Windows."
	if servers > 0 {
		alt := d + fmt.Sprintf(" Plus the top %s Discord servers.", g.Name)
		if len(alt) <= 160 {
			d = alt
		}
	}
	if len(d) > 160 {
		d = g.Name + " patch notes and updates when you launch the game. Free for Windows."
	}
	return d
}

func related(cat *catalog.Catalog, g *catalog.Game, n int) []*catalog.Game {
	type sc struct {
		g *catalog.Game
		s int
	}
	tags := map[string]bool{}
	for _, t := range g.Tags {
		tags[t] = true
	}
	var cands []sc
	for i := range cat.Games {
		o := &cat.Games[i]
		if o.ID == g.ID || Slug(o.Name) == Slug(g.Name) || !o.OnPC() {
			continue
		}
		s := 0
		for _, t := range o.Tags {
			if tags[t] {
				s++
			}
		}
		if s > 0 {
			cands = append(cands, sc{o, s})
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].s != cands[j].s {
			return cands[i].s > cands[j].s
		}
		return cands[i].g.Name < cands[j].g.Name
	})
	var out []*catalog.Game
	for _, c := range cands {
		if len(out) == n {
			break
		}
		out = append(out, c.g)
	}
	return out
}

const (
	sMain  = `style="max-width: 1000px; margin: 0 auto; padding: 48px 32px 0"`
	sCrumb = `style="margin: 0; font-family: 'JetBrains Mono', monospace; font-size: 13px; color: #8E8EA3"`
	sH1    = `style="margin: 18px 0 0; font-family: 'Space Grotesk', Inter, sans-serif; font-size: clamp(34px, 5vw, 56px); line-height: 1.02; letter-spacing: -2px; color: #F5F5FA"`
	sLead  = `style="margin: 18px 0 0; font-size: 18px; line-height: 1.6; color: #B9B9CC; max-width: 760px"`
	sH2    = `style="margin: 56px 0 14px; font-family: 'Space Grotesk', Inter, sans-serif; font-size: 28px; letter-spacing: -0.5px; color: #F5F5FA"`
	sP     = `style="margin: 0; font-size: 16px; line-height: 1.6; color: #B9B9CC"`
	sTag   = `style="border: 1px solid #3A3456; border-radius: 999px; padding: 4px 11px; font-family: 'JetBrains Mono', monospace; font-size: 12px; color: #C4B5FD"`
	sBtn   = `style="display: inline-flex; align-items: center; gap: 10px; margin-top: 26px; background: #6944CC; color: #FFFFFF; font-weight: 700; font-size: 17px; padding: 0 26px; height: 54px; border-radius: 8px"`
	sMuted = `style="margin: 10px 0 0; font-size: 15px; color: #8E8EA3"`
	sCard  = `style="display: block; background: #13121C; border: 1px solid #2E2A44; border-radius: 6px; padding: 16px 18px; color: #F5F5FA"`
)

func gamePages(cat *catalog.Catalog, c chrome) map[string][]byte {
	out := map[string][]byte{}
	latest := loadLatest()
	type entry struct {
		g    *catalog.Game
		slug string
	}
	var all []entry
	seen := map[string]bool{}
	for i := range cat.Games {
		g := &cat.Games[i]
		s := Slug(g.Name)
		if s == "" || seen[s] || !g.OnPC() { // R27: no page for a game not out on PC
			continue
		}
		seen[s] = true
		all = append(all, entry{g, s})
	}
	sort.Slice(all, func(i, j int) bool { return strings.ToLower(all[i].g.Name) < strings.ToLower(all[j].g.Name) })

	for _, e := range all {
		g := e.g
		route := "/games/" + e.slug + "/"
		servers := cat.CommunitiesFor(g.ID)
		var m strings.Builder
		fmt.Fprintf(&m, "<main class=\"afk-g\" %s>\n", sMain)
		fmt.Fprintf(&m, "<nav aria-label=\"Breadcrumb\"><p %s><a href=\"/\">AFKed</a> / <a href=\"/games/\">Games</a> / %s</p></nav>\n", sCrumb, esc(g.Name))
		fmt.Fprintf(&m, "<h1 %s>Your %s time is for gaming.</h1>\n", sH1, esc(g.Name))
		if g.Blurb != "" {
			fmt.Fprintf(&m, "<p %s>%s</p>\n", sMuted, esc(g.Blurb))
		}
		fmt.Fprintf(&m, "<p %s>Gaming shouldn't require homework. Launch %s and AFKed automatically shows what you missed.</p>\n", sLead, esc(g.Name))
		fmt.Fprintf(&m, "<p %s>Patch notes, meta changes and updates, when available for your game.</p>\n", sP)
		m.WriteString(ctaBlock(true))
		m.WriteString(mobileBar)
		if lu, ok := latest[g.ID]; ok {
			// SEO #15: the latest official update, AFKed's own condensed
			// facts (≤3, ≤200 chars), dated, credited and linked.
			fmt.Fprintf(&m, "<section aria-label=\"Latest update\" style=\"margin-top: 28px; border: 1px solid #2E2A44; border-radius: 10px; padding: 20px 22px; max-width: 760px\">\n<p style=\"margin: 0; font-family: 'JetBrains Mono', monospace; font-size: 12px; color: #A78BFA\">LATEST UPDATE · <time datetime=\"%s\">%s</time></p>\n<h2 style=\"margin: 8px 0 0; font-size: 20px; line-height: 1.3\">%s</h2>\n",
				lu.Date.Format("2006-01-02"), strings.ToUpper(lu.Date.Format("Jan 2, 2006")), esc(lu.Title))
			if len(lu.Facts) > 0 {
				m.WriteString("<ul style=\"margin: 12px 0 0; padding-left: 20px; font-size: 16px; line-height: 1.7; color: #E4E4EE\">\n")
				for _, f := range lu.Facts {
					fmt.Fprintf(&m, "<li>%s</li>\n", esc(f))
				}
				m.WriteString("</ul>\n")
			}
			fmt.Fprintf(&m, "<p style=\"margin: 12px 0 0; font-size: 14px; color: #8E8EA3\">Source: <a href=\"%s\" rel=\"noopener\">%s</a>. Full notes there.</p>\n</section>\n", attr(lu.URL), esc(lu.Source))
		}
		if len(g.Tags) > 0 {
			m.WriteString(`<div style="margin-top: 18px; display: flex; flex-wrap: wrap; gap: 8px">`)
			for _, t := range g.Tags {
				fmt.Fprintf(&m, "<span %s>%s</span>", sTag, esc(strings.ToUpper(t)))
			}
			m.WriteString("</div>\n")
		}

		fmt.Fprintf(&m, "<h2 %s>Where the %s briefing comes from</h2>\n", sH2, esc(g.Name))
		fmt.Fprintf(&m, "<p %s>AFKed checks these sources on your PC and credits the original.</p>\n<ul style=\"margin: 14px 0 0; padding-left: 20px; font-size: 16px; line-height: 1.9; color: #E4E4EE\">\n", sP)
		for _, s := range sourcesFor(cat, g) {
			fmt.Fprintf(&m, "<li>%s</li>\n", esc(s))
		}
		m.WriteString("</ul>\n")
		if len(g.Editions) > 0 {
			var names []string
			for _, ed := range g.Editions {
				names = append(names, ed.Name)
			}
			fmt.Fprintf(&m, "<p %s><br>AFKed keeps a separate briefing for each edition: %s.</p>\n", sP, esc(strings.Join(names, ", ")))
		}

		if len(servers) > 0 {
			checked := ""
			for _, s := range servers {
				if s.Verified > checked {
					checked = s.Verified
				}
			}
			fmt.Fprintf(&m, "<h2 %s>Top %s Discord servers</h2>\n", sH2, esc(g.Name))
			fmt.Fprintf(&m, "<p %s>Ranked by members. Checked %s with Discord's public invite lookup; member counts are approximate. &ldquo;Official&rdquo; means Discord marks the server verified or partnered.</p>\n", sP, checked)
			m.WriteString("<div style=\"overflow-x: auto; margin-top: 12px\"><table>\n<thead><tr><th>#</th><th>Server</th><th>Members</th><th class=\"afk-hide-sm\">Status</th><th></th></tr></thead>\n<tbody>\n")
			for i, s := range servers {
				st := "Community"
				if s.Official {
					st = "Official"
				}
				fmt.Fprintf(&m, "<tr><td style=\"color: #8E8EA3\">%d</td><td style=\"color: #F5F5FA; font-weight: 600\">%s</td><td>%s</td><td class=\"afk-hide-sm\">%s</td><td><a href=\"%s\" rel=\"nofollow noopener\" target=\"_blank\">Join</a></td></tr>\n",
					i+1, esc(s.Name), fmtMembers(s.Members), st, esc(s.URL))
			}
			m.WriteString("</tbody></table></div>\n")
			fmt.Fprintf(&m, "<p %s><br>Find community links for %s in AFKed's Discover tab.</p>\n", sP, esc(g.Name))
		}

		if rel := related(cat, g, 6); len(rel) > 0 {
			fmt.Fprintf(&m, "<h2 %s>More games like %s</h2>\n<div style=\"display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 12px\">\n", sH2, esc(g.Name))
			for _, o := range rel {
				fmt.Fprintf(&m, "<a class=\"afk-row\" href=\"/games/%s/\" %s><b>%s</b><br><span style=\"font-size: 14px; color: #8E8EA3\">%s</span></a>\n", Slug(o.Name), sCard, esc(o.Name), esc(o.Blurb))
			}
			m.WriteString("</div>\n")
		}
		fmt.Fprintf(&m, "<h2 %s>Playing something else?</h2>\n<p %s>AFKed can also brief you on other games it matches to their Steam announcements. Tested with Steam, Epic Games and the EA app. <a href=\"/games/\">See all games</a>.</p>\n", sH2, sP)
		m.WriteString("</main>\n")

		meta := Meta{Route: route, Title: gameTitle(g.Name), Desc: gameDesc(g, len(servers)), Image: gameOGImage(Slug(g.Name)),
			JSONLD: []any{
				breadcrumbLD([2]string{"AFKed", "/"}, [2]string{"Games", "/games/"}, [2]string{g.Name, route}),
				map[string]any{"@context": "https://schema.org", "@type": "WebPage", "name": gameTitle(g.Name), "url": Origin + route,
					"about":    map[string]any{"@type": "VideoGame", "name": g.Name, "gamePlatform": "PC"},
					"isPartOf": map[string]any{"@id": Origin + "/#website"}},
			}}
		out[strings.TrimPrefix(route, "/")+"index.html"] = []byte(c.page(meta, m.String()))
	}

	// Hub.
	var m strings.Builder
	fmt.Fprintf(&m, "<main class=\"afk-g\" %s>\n", strings.Replace(sMain, "1000px", "1200px", 1))
	fmt.Fprintf(&m, "<nav aria-label=\"Breadcrumb\"><p %s><a href=\"/\">AFKed</a> / Games</p></nav>\n", sCrumb)
	fmt.Fprintf(&m, "<h1 %s>Your games moved on. We kept up.</h1>\n", sH1)
	fmt.Fprintf(&m, "<p %s><b style=\"color: #F5F5FA\">Pick your game. AFKed catches you up when you launch it.</b> Tested with Steam, Epic Games and the EA app.</p>\n", sLead)
	m.WriteString(ctaBlock(false))
	m.WriteString(mobileBar)
	m.WriteString("<div style=\"margin-top: 44px; display: grid; grid-template-columns: repeat(auto-fill, minmax(270px, 1fr)); gap: 12px\">\n")
	for _, e := range all {
		fmt.Fprintf(&m, "<a class=\"afk-row\" href=\"/games/%s/\" %s><b>%s</b><br><span style=\"font-size: 14px; color: #8E8EA3\">%s</span></a>\n", e.slug, sCard, esc(e.g.Name), esc(e.g.Blurb))
	}
	m.WriteString("</div>\n</main>\n")
	var items []any
	for i, e := range all {
		items = append(items, map[string]any{"@type": "ListItem", "position": i + 1, "url": Origin + "/games/" + e.slug + "/", "name": e.g.Name})
	}
	hub := Meta{Route: "/games/", Title: "Your PC Games, Caught Up When You Launch | AFKed",
		Desc: fmt.Sprintf("Get your game time back. AFKed catches you up when you launch a PC game. Find your game among %d games, with patch notes and updates.", len(all)),
		JSONLD: []any{breadcrumbLD([2]string{"AFKed", "/"}, [2]string{"Games", "/games/"}),
			map[string]any{"@context": "https://schema.org", "@type": "ItemList", "name": "Games with dedicated AFKed source lists", "itemListElement": items}}}
	out["games/index.html"] = []byte(c.page(hub, m.String()))
	return out
}

func notFound(c chrome) string {
	m := Meta{Route: "/404.html", Title: "Page not found | AFKed", Desc: "This page doesn't exist. Head back to AFKed and get your game time back.", NoIndex: true}
	main := fmt.Sprintf("<main class=\"afk-g\" %s>\n<h1 %s>You were AFK. So was this page.</h1>\n<p %s>It doesn't exist or has moved.</p>\n<p %s><br><a href=\"/\">Home</a> · <a href=\"/games/\">Games</a> · <a href=\"/download/\">Download</a></p>\n</main>\n", sMain, sH1, sLead, sP)
	return c.page(m, main)
}

// gameOGImage: the game's own share card (scripts/site-graphics.py renders
// one per game listed in img/og/games.json), when it exists; else the
// site's default card (SEO tracker #13).
func gameOGImage(slug string) string {
	p := "/img/og/" + slug + ".png"
	if publicRoot != "" {
		if _, err := os.Stat(filepath.Join(publicRoot, filepath.FromSlash(strings.TrimPrefix(p, "/")))); err == nil {
			return p
		}
	}
	return ""
}

// ogGames lists the games that need a share card (read by site-graphics.py).
func ogGames(cat *catalog.Catalog) []byte {
	type row struct {
		Slug, Name string
	}
	var rows []row
	for _, g := range cat.Playable() {
		rows = append(rows, row{Slug(g.Name), g.Name})
	}
	b, _ := json.MarshalIndent(rows, "", " ")
	return append(b, '\n')
}

// latestUpdate mirrors validate.LatestUpdate (site/marketing/latest.json,
// built weekly by .github/workflows/site-latest.yml).
type latestUpdate struct {
	Game, Title, Source, URL string
	Date                     time.Time
	Facts                    []string
}

// latestFile is where the weekly job writes; set by Build.
var latestFile string

func loadLatest() map[string]latestUpdate {
	out := map[string]latestUpdate{}
	if latestFile == "" {
		return out
	}
	b, err := os.ReadFile(latestFile)
	if err != nil {
		return out
	}
	_ = json.Unmarshal(b, &out)
	return out
}

// PreLaunch: the download isn't public yet (signed installer pending,
// HOLD C in the R3 brief). Every body download CTA says so; turn it off
// at launch and the "Coming soon" lines go together.
const PreLaunch = true

// ctaBlock: the one body download CTA (R3, 2026-12-30). Game pages also
// show the three trust facts under it.
func ctaBlock(trust bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<a href=\"/download/\" %s>Download AFKed — Free</a>\n", sBtn)
	if trust {
		fmt.Fprintf(&b, "<p %s>100%% free · No account required · Never changes your games</p>\n", sMuted)
	}
	if PreLaunch {
		fmt.Fprintf(&b, "<p %s>Coming soon for Windows.</p>\n", strings.Replace(sMuted, "margin: 10px", "margin: 4px", 1))
	}
	return b.String()
}

// mobileBar: the phones-only fixed bar (R3 mobile pass, 2026-12-30) with the
// two save-the-link actions, shared by the homepage and every game page.
// /download/ leaves it out: that page is built around the same actions.
// The page body gets bottom padding so the bar never covers content.
const mobileBar = `<div class="mbar" role="region" aria-label="Save AFKed for your PC"><div class="acts"><button type="button" data-afk-copy="https://afked.ai/">Copy AFKed link</button><button type="button" data-afk-share="https://afked.ai/">Send it to my PC</button></div></div>
`

const mobileBarCSS = `<style>.mbar{display:none}@media (max-width:767px){.mbar{display:block;position:fixed;left:0;right:0;bottom:0;z-index:50;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:rgba(17,17,24,.96);box-shadow:0 -1px 0 #343444;-webkit-backdrop-filter:blur(8px);backdrop-filter:blur(8px)}.mbar .acts{display:grid;grid-template-columns:1fr 1fr;gap:8px}.mbar button{min-height:44px;padding:0 8px;border:0;border-radius:8px;background:#2C2C3B;color:#F5F5FA;font:600 15px Inter,sans-serif;white-space:nowrap;cursor:pointer}.mbar button[data-afk-copy]{background:#6944CC}.mbar button:focus-visible{outline:2px solid #A98BFF;outline-offset:2px}body{padding-bottom:calc(72px + env(safe-area-inset-bottom))}}</style>`
