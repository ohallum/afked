package intel

import (
	"regexp"
	"strings"
	"time"
	"unicode"
)

var (
	reMaintenance = regexp.MustCompile(`(?i)\b(maintenance|downtime|restart(s|ed)?|realms? (offline|down|restart)|servers? (offline|down)|hotfix(es)? (tonight|today)|rolling restart)\b`)
	reTonight     = regexp.MustCompile(`(?i)\b(tonight|today|this (evening|morning|afternoon)|in (a few|\d+) hours?)\b`)
	// Still worth knowing after the downtime: a problem players live with.
	reOngoing = regexp.MustCompile(`(?i)\b(bug(ged)?|exploit|crash(es|ing)?|broken|disabled|known issues?|rollback|rolled back|lost (progress|items)|compensation|workaround|still (down|offline|affected)|ban(s|ned)?)\b`)
)

// StaleNotice (founder, 2026-12-10): "Heads up announcement says
// maintenance tonight, but the maintenance has already passed, not
// relevant info anymore unless the critical issue is a gameplay issue or
// something players should know about." A maintenance or downtime notice
// is stale once its window has passed: its end time, or 18 hours after a
// "tonight / today" notice, or 30 hours after any other. Notices that
// describe an ongoing gameplay problem stay.
func StaleNotice(title, body string, published, ends, now time.Time) bool {
	text := title + " " + body
	if !reMaintenance.MatchString(text) || reOngoing.MatchString(title) {
		return false
	}
	if !ends.IsZero() {
		return ends.Before(now)
	}
	if published.IsZero() {
		return false
	}
	limit := 30 * time.Hour
	if reTonight.MatchString(text) {
		limit = 18 * time.Hour
	}
	return now.Sub(published) > limit
}

var reSubstance = regexp.MustCompile(`(?i)\b(patch|update|hotfix|trailer|cinematic|reveal(ed)?|announce(d|ment)?|launch(es|ed)?|release(s|d)?|season|event|raid|dungeon|class(es)?|race|expansion|preview|overview|guide|developer|dev|interview|roadmap|changes?|gameplay|feature|beta|ptr|rewards?|story|zone|map|mode|skin|collab|tier|build|spec|talents?|boss|quest|profession|now live|coming|first look|deep dive)\b`)

// LowContextTitle (founder, 2026-12-10, "Ditto, we were thinking about
// playing WoW: Forever while writing this caption 😂"): a caption that
// doesn't say what the video is about. Such videos stay in Watch but don't
// take a slot in the 30-second catch-up.
func LowContextTitle(title string) bool {
	var b strings.Builder
	for _, r := range title {
		if r < 0x2000 || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsPunct(r) || unicode.IsSpace(r) {
			b.WriteRune(r) // drop emoji and symbols
		}
	}
	t := strings.TrimSpace(b.String())
	return len(strings.Fields(t)) < 3 || !reSubstance.MatchString(t)
}
