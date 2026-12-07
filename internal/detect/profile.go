package detect

import (
	"os"
	"path/filepath"
	"strings"
)

// Profile is the player's identity as their launcher already shows it,
// read locally (no account, nothing sent anywhere).
type Profile struct {
	Name   string // Steam persona name ("" = unknown)
	Avatar string // file:// URL of the cached Steam avatar ("" = none)
}

// SteamProfile reads the most recent Steam user from the Steam client's
// loginusers.vdf and its cached avatar. Steam client files only; no game
// files. steamPath may be "".
func SteamProfile(steamPath string) Profile {
	if steamPath == "" {
		return Profile{}
	}
	data, err := os.ReadFile(filepath.Join(steamPath, "config", "loginusers.vdf"))
	if err != nil {
		return Profile{}
	}
	kv, err := ParseVDF(string(data))
	if err != nil {
		return Profile{}
	}
	users := kv.Get("users")
	if users == nil {
		return Profile{}
	}
	var best, bestID string
	var bestTS string
	for _, id := range users.Order {
		u := users.Children[id]
		if u == nil {
			continue
		}
		if u.Str("mostrecent") == "1" {
			best, bestID = u.Str("personaname"), id
			break
		}
		if ts := u.Str("timestamp"); ts > bestTS { // same width: string compare is fine
			best, bestID, bestTS = u.Str("personaname"), id, ts
		}
	}
	p := Profile{Name: strings.TrimSpace(best)}
	if bestID != "" {
		av := filepath.Join(steamPath, "config", "avatarcache", bestID+".png")
		if _, err := os.Stat(av); err == nil {
			p.Avatar = "file:///" + filepath.ToSlash(av)
		}
	}
	return p
}
