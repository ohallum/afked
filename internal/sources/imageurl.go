package sources

import (
	"html"
	"regexp"
	"strings"
)

var (
	reImgTag   = regexp.MustCompile(`(?i)<img[^>]+src=["']([^"']+)["']`)
	reBBImg    = regexp.MustCompile(`(?i)\[img\]\s*([^\[\s]+)\s*\[/img\]`)
	reBadImage = regexp.MustCompile(`(?i)(pixel|tracking|spacer|blank|1x1|gravatar|avatar|emoji|/icons?/|logo|feedburner|\.svg(\?|$)|\.webp(\?|$)|\.avif(\?|$))`)
)

// SteamClanImage is the base URL Steam uses for {STEAM_CLAN_IMAGE}.
const SteamClanImage = "https://clan.akamai.steamstatic.com/images"

// FirstImage finds the first usable image URL in HTML/BBCode content.
func FirstImage(content string) string {
	for _, re := range []*regexp.Regexp{reBBImg, reImgTag} {
		for _, m := range re.FindAllStringSubmatch(content, 6) {
			if u := CleanImageURL(m[1]); u != "" {
				return u
			}
		}
	}
	return ""
}

// CleanImageURL normalises an image URL; "" when unusable.
func CleanImageURL(u string) string {
	u = strings.TrimSpace(html.UnescapeString(u))
	u = strings.Replace(u, "{STEAM_CLAN_IMAGE}", SteamClanImage, 1)
	if strings.HasPrefix(u, "//") {
		u = "https:" + u
	}
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return ""
	}
	if reBadImage.MatchString(u) {
		return ""
	}
	return u
}

// SteamLogo is a Steam game's official logo (transparent PNG).
func SteamLogo(appID int) string {
	if appID == 0 {
		return ""
	}
	return "https://cdn.akamai.steamstatic.com/steam/apps/" + itoa(appID) + "/logo.png"
}

// SteamHero is a Steam game's wide library art (banner background).
func SteamHero(appID int) string {
	if appID == 0 {
		return ""
	}
	return "https://cdn.akamai.steamstatic.com/steam/apps/" + itoa(appID) + "/library_hero.jpg"
}

// SteamHeader is a Steam game's header art (460×215).
func SteamHeader(appID int) string {
	if appID == 0 {
		return ""
	}
	return "https://cdn.akamai.steamstatic.com/steam/apps/" + itoa(appID) + "/header.jpg"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
