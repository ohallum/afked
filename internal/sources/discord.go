package sources

import (
	"regexp"
	"strings"
)

// reDiscordInvite matches Discord invite links in source text/HTML.
var reDiscordInvite = regexp.MustCompile(`(?i)(?:https?://)?(?:www\.)?(?:discord\.gg|discord(?:app)?\.com/invite)/([A-Za-z0-9-]{2,32})`)

// DiscordInvites returns the Discord invite links a source itself
// published, normalised to https://discord.gg/<code> (no requests made).
func DiscordInvites(raw string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range reDiscordInvite.FindAllStringSubmatch(raw, -1) {
		code := m[1]
		if strings.EqualFold(code, "invite") || seen[strings.ToLower(code)] {
			continue
		}
		seen[strings.ToLower(code)] = true
		out = append(out, "https://discord.gg/"+code)
		if len(out) == 3 {
			break
		}
	}
	return out
}

// DiscordCode returns the invite code of a discord.gg link ("" if none).
func DiscordCode(u string) string {
	if m := reDiscordInvite.FindStringSubmatch(u); m != nil {
		return m[1]
	}
	return ""
}
