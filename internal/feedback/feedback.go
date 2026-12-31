// Package feedback builds the feedback email AFKed opens in the player's
// own email app (v0.95.2 scope; founder, 2026-12-28: a plain mailto, no
// backend, no form service). AFKed can't know whether the email is sent,
// so nothing here or in the app ever says "sent".
package feedback

import (
	"net/url"
	"strings"
)

// Address receives every feedback and game request (forwarded to the
// founder; live since 2026-12-27).
const Address = "feedback@afked.ai"

// Mailto: a mailto link with the subject and a body that ends with the app
// version, so the founder knows which build it came from.
func Mailto(subject, body, version string) string {
	body = strings.TrimSpace(body)
	if version != "" {
		if body != "" {
			body += "\n\n"
		}
		body += "AFKed " + version
	}
	// The version in the subject too (QA v0.95.2-RC1 asked to see it in the
	// draft without scrolling).
	if version != "" {
		subject += " (AFKed " + version + ")"
	}
	q := "subject=" + esc(subject)
	if body != "" {
		q += "&body=" + esc(body)
	}
	return "mailto:" + Address + "?" + q
}

// RequestGame: the "Request a game" email for what the player searched.
func RequestGame(query, version string) string {
	q := strings.TrimSpace(query)
	return Mailto("Request a game: "+q, "Please add "+q+" to AFKed.", version)
}

// esc: RFC 6068 wants %20 for spaces, not "+" (url.QueryEscape's form):
// some email apps show the plus signs.
func esc(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
