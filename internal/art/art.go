// Package art holds AFKed's own bundled illustrations (The Tavern redesign,
// founder handoff 2026-12-14): original artwork made for AFKed, compressed
// JPEGs compiled into the app, decoded only when a screen shows them. No
// network, no runtime generation.
package art

import (
	"embed"
	"strings"
)

//go:embed *.jpg
var files embed.FS

// Prefix marks an artwork key in an image URL slot ("art:tavern-header").
const Prefix = "art:"

// Key: the image key for a bundled artwork name (without ".jpg").
func Key(name string) string { return Prefix + name }

// Bytes: the artwork's file for a key, nil when it isn't one of ours.
func Bytes(key string) []byte {
	if !strings.HasPrefix(key, Prefix) {
		return nil
	}
	b, err := files.ReadFile(strings.TrimPrefix(key, Prefix) + ".jpg")
	if err != nil {
		return nil
	}
	return b
}

// Names: every bundled artwork.
func Names() []string {
	es, _ := files.ReadDir(".")
	var out []string
	for _, e := range es {
		out = append(out, strings.TrimSuffix(e.Name(), ".jpg"))
	}
	return out
}
