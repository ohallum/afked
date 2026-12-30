// Package siteexport turns the marketing site's Design canvas source
// (site/marketing/project/*.dc.html) into plain static pages for hosting
// (site/public). One source, so the live site can't drift from the canvas.
// Stdlib only; no network.
package siteexport

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Pages maps each canvas artboard to its public path.
var Pages = map[string]string{
	"Main.dc.html":     "index.html",
	"Download.dc.html": "download/index.html",
	"Privacy.dc.html":  "privacy/index.html",
	"Terms.dc.html":    "terms/index.html",
	"Contact.dc.html":  "contact/index.html",
}

// Descriptions are the pages' search and social descriptions (50-160 chars,
// enforced by internal/sitecheck).
var Descriptions = map[string]string{
	"Main.dc.html":     "Get your game time back. AFKed is a free Windows app that shows what you missed when you launch your PC game: patch notes, meta changes and more.",
	"Download.dc.html": "Game time is for gaming. AFKed is a free Windows app that catches you up on your PC games when you launch them. Sign in with Discord.",
	"Privacy.dc.html":  "How AFKed handles your data: it runs on your PC, with no account, analytics or advertising.",
	"Terms.dc.html":    "The terms of service for AFKed, the free Windows app that briefs PC gamers on what changed when they launch a game.",
	"Contact.dc.html":  "Contact AFKed for support, partnerships or privacy questions. AFKed is a free Windows app that catches you up when you launch a game.",
}

// Titles override the canvas <title> for search where a keyword helps
// (the canvas keeps its own title).
var Titles = map[string]string{
	"Main.dc.html":     "Game time is for gaming. Not catching up. | AFKed",
	"Download.dc.html": "Download AFKed — Free for Windows",
}

// reSelf: absolute links to the live site written in the canvas (so they
// also work from the canvas) become site-relative.
var reCycle = regexp.MustCompile(`It cycles through real briefings for [^"]*\.`)

var reSelf = regexp.MustCompile(`href="https://afked\.ai(/[^"]*)"`)

var (
	reHelmet = regexp.MustCompile(`(?s)<helmet>(.*?)</helmet>`)
	reBody   = regexp.MustCompile(`(?s)</helmet>(.*?)</x-dc>`)
	reTitle  = regexp.MustCompile(`(?s)<title>(.*?)</title>`)
	reLines  = regexp.MustCompile(`(?s)const lines = \[(.*?)\];`)
	reGames  = regexp.MustCompile(`(?s)const GAMES = (\[.*?\]);`)
	reStr    = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
	reHole   = regexp.MustCompile(`\{\{\s*[A-Za-z_.$]+\s*\}\}`)
	reHref   = regexp.MustCompile(`href="([A-Za-z]+)\.dc\.html(#[^"]*)?"`)
	reBlob   = regexp.MustCompile(`/_blob/([0-9a-f]+)`)
)

type game struct {
	Name string `json:"name"`
	Img  string `json:"img"`
	Hud  string `json:"hud"`
}

// hudFor picks the made-up, wordless HUD the home page's game screen shows
// behind a hero game (founder, 2026-12-10: "for COD it's a radar and gun").
// Kinds: fps, moba, souls, horror, arpg, sport, mmo (default).
func hudFor(name string) string {
	n := strings.ToLower(name)
	for _, k := range []struct{ hud, words string }{
		{"moba", "league of legends|dota"},
		{"horror", "dead by daylight"},
		{"arpg", "path of exile|diablo|last epoch|torchlight"},
		{"souls", "elden ring|dark souls|monster hunter|lies of p|black myth"},
		{"sport", "rocket league|fc 2|nba 2k|forza|f1"},
		{"fps", "call of duty|counter-strike|valorant|apex|overwatch|pubg|rainbow six|destiny|the finals|marvel rivals|helldivers|warframe|battlefield|escape from tarkov|halo|fortnite|deadlock|team fortress|arc raiders|delta force"},
	} {
		for _, w := range strings.Split(k.words, "|") {
			if strings.Contains(n, w) {
				return k.hud
			}
		}
	}
	return "mmo"
}

func route(file string) string {
	p := Pages[file]
	if p == "" {
		return ""
	}
	return "/" + strings.TrimSuffix(p, "index.html")
}

// ExportSite renders every page. assets maps canvas upload ids to the
// public file paths that hold the same bytes (site/public/...).
func ExportSite(files map[string][]byte, assets map[string]string) (map[string][]byte, error) {
	out := map[string][]byte{}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		dst := Pages[n]
		if dst == "" {
			return nil, fmt.Errorf("siteexport: %s has no public path (add it to siteexport.Pages)", n)
		}
		b, err := exportPage(n, string(files[n]), assets)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		out[dst] = b
	}
	return out, nil
}

func exportPage(name, s string, assets map[string]string) ([]byte, error) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	h := reHelmet.FindStringSubmatch(s)
	b := reBody.FindStringSubmatch(s)
	t := reTitle.FindStringSubmatch(s)
	if h == nil || b == nil || t == nil {
		return nil, fmt.Errorf("helmet, body or title not found")
	}
	body := b[1]
	var missing error
	mapAsset := func(x string) string {
		return reBlob.ReplaceAllStringFunc(x, func(m string) string {
			id := reBlob.FindStringSubmatch(m)[1]
			if p, ok := assets[id]; ok {
				return "/" + p
			}
			missing = fmt.Errorf("upload %s has no public copy (site/marketing/assets.json)", id)
			return m
		})
	}
	var lines []string
	if m := reLines.FindStringSubmatch(s); m != nil {
		for _, q := range reStr.FindAllStringSubmatch(m[1], -1) {
			lines = append(lines, q[1])
		}
	}
	var games []game
	if m := reGames.FindStringSubmatch(s); m != nil {
		if err := json.Unmarshal([]byte(m[1]), &games); err != nil {
			return nil, fmt.Errorf("GAMES: %w", err)
		}
		for i := range games {
			games[i].Img = webpOf(mapAsset(games[i].Img))
		}
		// The hero shows what changed: site/public/img/hero.json, picked in CI
		// by scripts/hero-changes.sh (games with an official patch card).
		if hb, err := os.ReadFile(filepath.Join(publicRoot, "img/hero.json")); err == nil {
			var hg []game
			if json.Unmarshal(hb, &hg) == nil && len(hg) > 0 {
				for i := range hg {
					hg[i].Img = webpOf(hg[i].Img)
				}
				games = hg
				var names []string
				for _, g := range hg {
					names = append(names, g.Name)
				}
				body = reCycle.ReplaceAllString(body, "It cycles through what changed in the latest patches for "+htmlEscape(strings.Join(names, ", "))+".")
			}
		}
	}
	if len(lines) > 0 {
		body = strings.Replace(body, `">{{line}}<`, `" id="afk-line">`+htmlEscape(lines[0])+`<`, 1)
	}
	for i := range games {
		if games[i].Hud == "" {
			games[i].Hud = hudFor(games[i].Name)
		}
	}
	if len(games) > 0 {
		body = strings.Replace(body, `data-hud="{{game.hud}}"`, `data-hud="`+games[0].Hud+`"`, -1)
		body = strings.Replace(body, `src="{{game.img}}"`, `id="afk-game-img" src="`+games[0].Img+`"`, 1)
		body = strings.Replace(body, `">{{game.name}}<`, `" data-afk-game>`+htmlEscape(games[0].Name)+`<`, -1)
	}
	if hole := reHole.FindString(body); hole != "" {
		return nil, fmt.Errorf("unhandled template hole %s", hole)
	}
	body = reHref.ReplaceAllStringFunc(body, func(m string) string {
		sm := reHref.FindStringSubmatch(m)
		r := route(sm[1] + ".dc.html")
		if r == "" {
			return m
		}
		return `href="` + r + sm[2] + `"`
	})
	body = mapAsset(body)
	if missing != nil {
		return nil, missing
	}
	body = reSelf.ReplaceAllString(body, `href="$1"`)
	body = tuneImages(body)
	r := route(name)
	title := t[1]
	if v := Titles[name]; v != "" {
		title = v
	}
	meta := Meta{Route: r, Title: title, Desc: Descriptions[name]}
	version := ""
	if m := reVersion.FindStringSubmatch(body); m != nil {
		version = m[1]
	}
	switch name {
	case "Main.dc.html":
		meta.JSONLD = []any{orgLD(), websiteLD(), appLD(version)}
		if f := faqLD(body); f != nil {
			meta.JSONLD = append(meta.JSONLD, f)
		}
	case "Download.dc.html":
		meta.JSONLD = []any{appLD(version), breadcrumbLD([2]string{"AFKed", "/"}, [2]string{"Download", r})}
	default:
		crumb := map[string]string{"Privacy.dc.html": "Privacy", "Terms.dc.html": "Terms", "Contact.dc.html": "Contact"}[name]
		if crumb == "" {
			crumb = title
		}
		meta.JSONLD = []any{breadcrumbLD([2]string{"AFKed", "/"}, [2]string{crumb, r})}
	}
	var o strings.Builder
	o.WriteString(meta.head())
	h1 := strings.TrimSpace(h[1])
	h1 = regexp.MustCompile(`<link rel="preconnect"[^>]*>\s*|<link href="https://fonts\.googleapis\.com[^>]*>\s*`).ReplaceAllString(h1, "")
	o.WriteString(fontsHead)
	if name == "Main.dc.html" {
		// The home page's headline is its largest paint (Lighthouse LCP,
		// marketing R1): load its font with the body font.
		o.WriteString("<link rel=\"preload\" href=\"/fonts/archivo.woff2\" as=\"font\" type=\"font/woff2\" crossorigin>\n")
	}
	h[1] = h1
	o.WriteString(strings.TrimSpace(h[1]))
	o.WriteString("\n</head>\n<body>\n")
	o.WriteString(strings.TrimSpace(body))
	o.WriteString("\n")
	if len(lines) > 1 || len(games) > 1 {
		lj, _ := json.Marshal(lines)
		gj, _ := json.Marshal(games)
		fmt.Fprintf(&o, "<script>(function(){var l=%s,g=%s,i=0,k=0;if(matchMedia('(prefers-reduced-motion: reduce)').matches)return;var e=document.getElementById('afk-line');if(e&&l.length>1)setInterval(function(){i=(i+1)%%l.length;e.textContent=l[i]},2400);var im=document.getElementById('afk-game-img');if(im&&g.length>1)setInterval(function(){k=(k+1)%%g.length;im.src=g[k].img;document.querySelectorAll('[data-afk-game]').forEach(function(n){n.textContent=g[k].name});document.querySelectorAll('[data-hud]').forEach(function(n){n.setAttribute('data-hud',g[k].hud)})},12000)})();</script>\n", lj, gj)
	}
	if strings.Contains(body, "data-afk-copy") || strings.Contains(body, "data-afk-share") {
		o.WriteString(handoffScript)
	}
	o.WriteString("</body>\n</html>\n")
	return []byte(o.String()), nil
}

func htmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// Load reads the canvas pages (project/*.dc.html listed in Pages) and the
// upload map (assets.json: canvas upload id -> public file path).
func Load(root string) (map[string][]byte, map[string]string, error) {
	files := map[string][]byte{}
	for n := range Pages {
		b, err := os.ReadFile(filepath.Join(root, "project", n))
		if err != nil {
			return nil, nil, err
		}
		files[n] = b
	}
	assets := map[string]string{}
	if b, err := os.ReadFile(filepath.Join(root, "assets.json")); err == nil {
		if err := json.Unmarshal(b, &assets); err != nil {
			return nil, nil, fmt.Errorf("assets.json: %w", err)
		}
	}
	return files, assets, nil
}

// handoffScript: the phone visitor's way to AFKed, a Windows app (site
// repositioning, 2026-12-28): copy the link, or share it with the phone's
// own share sheet (an email to themselves where there is none). Nothing is
// sent anywhere by the page; no tracking. A menu picture opens full size
// only on phones ("Tap to zoom"); on a desktop a click stays on the page
// (Head of Marketing R2).
const handoffScript = `<script>(function(){function done(b,t){var o=b.textContent;b.textContent=t;setTimeout(function(){b.textContent=o},2200)}document.querySelectorAll('[data-afk-copy]').forEach(function(b){b.addEventListener('click',function(){var u=b.getAttribute('data-afk-copy');if(navigator.clipboard){navigator.clipboard.writeText(u).then(function(){done(b,'Copied!')},function(){done(b,u)})}else{done(b,u)}})});document.querySelectorAll('[data-afk-share]').forEach(function(b){b.addEventListener('click',function(){var u=b.getAttribute('data-afk-share'),t='Game time is for gaming. AFKed catches you up when you launch a PC game.';if(navigator.share){navigator.share({title:'AFKed',text:t,url:u}).catch(function(){})}else{location.href='mailto:?subject='+encodeURIComponent('AFKed for my PC')+'&body='+encodeURIComponent(t+' '+u)}})});var big=matchMedia('(min-width:768px)'),zs=document.querySelectorAll('a.zoom');function z(){zs.forEach(function(a){if(big.matches){a.setAttribute('tabindex','-1');a.setAttribute('aria-hidden','true')}else{a.removeAttribute('tabindex');a.removeAttribute('aria-hidden')}})}zs.forEach(function(a){a.addEventListener('click',function(e){if(big.matches)e.preventDefault()})});z();if(big.addEventListener)big.addEventListener('change',z);function fb(){var d=document.querySelector('#feedback details');if(d&&location.hash==='#feedback')d.open=true}fb();addEventListener('hashchange',fb)})();</script>
`
