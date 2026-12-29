package intel

import "regexp"

// R29 (QA v0.95.1-RC1, founder 2026-12-29: "a trust-and-safety failure that
// must not ship"): AFKed never points a player at cheats. Call of Duty's
// Meta tab listed "[2027] Black Ops 7 Cheats | Black Ops 7 Hack | Call of
// Duty Cheats | Full Setup Guide"; Rust's Watch "I Used THE BEST RUST
// CHEAT to DOMINATE RUST CLANS"; Rainbow Six Siege's "BEST Rainbow Six
// Siege Cronus Zen Script". The rule runs on every item of every game, in
// the app and in the video job.

// reCheatTool: names of cheat software and devices. Always blocked, even
// next to anti-cheat words ("bypass the anti-cheat" sells a cheat).
var reCheatTool = regexp.MustCompile(`(?i)\b(aim ?bots?|aim ?lock|wall ?hacks?|trigger ?bots?|spoofers?|hwid|injectors?|dll inject\w*|cheat (clients?|menus?|loaders?|engine|tables?|downloads?|setup|tools?|mods?|providers?|software)|hack (clients?|menus?|tools?|showcase|download)|hacked clients?|mod menus?|cronus( zen)?|zen scripts?|strike ?pack|xim (apex|matrix|4)|recoil (scripts?|macros?)|no[- ]recoil (scripts?|macros?)|undetected|bypass(es|ing)? (the )?anti[- ]?cheat|free (cheats|hacks)|unlock all (tool|cheat|hack)|rage ?hack\w*|radar hacks?|esp (hacks?|cheats?)|(hacks?|cheats?) esp)\b`)

// reCheatWord: "cheat"/"cheats", "hack"/"hacks". Blocked unless the
// headline is news about fighting cheaters, a built-in cheat code, a
// cheat sheet, a life hack or hack-and-slash. "Cheated" and "cheating"
// don't match: "I Cheated With //HELP in Minecraft Build Battle" is a
// comedy video, and "cheating epidemic" is news.
var reCheatWord = regexp.MustCompile(`(?i)\b(cheats?|hacks?)\b`)

var reCheatOK = regexp.MustCompile(`(?i)\b(anti[- ]?cheats?|ban(s|ned|ning)?|ban ?waves?|cheaters?|ricochet|vac|vanguard|easy ?anti|battleye|crack(s|ing)? down|crackdown|lawsuits?|sue[sd]?|illegal|piracy|wipe[sd]? out|takedowns?|take down|detect(s|ed|ion)?|report(s|ed|ing)?|cheat ?codes?|cheat ?sheets?|life ?hacks?|hack[- ](and|n|&)[- ]slash|hack ?n ?slash)\b`)

// reFigurative: words that name no cheat. Hashtags ("#aimbot" on a
// creator's Warzone clips), a player called a "human aimbot", "pretending
// to cheat" (a comedy video) and a quoted "Hack" (a strategy nickname).
var reFigurative = regexp.MustCompile(`(?i)#\w+|\bhuman aim ?bots?\b|\blike an? aim ?bot\b|\bpretend(s|ed|ing)? to cheat\b|["“”'‘’](cheats?|hacks?)["“”'‘’]`)

// CheatPromo: the item promotes cheats, hacks or cheat devices. Its title
// and its channel or source name are checked.
func CheatPromo(title, channel string) bool {
	for _, s := range []string{title, channel} {
		s = reFigurative.ReplaceAllString(s, " ")
		if s == "" {
			continue
		}
		if reCheatTool.MatchString(s) {
			return true
		}
		if reCheatWord.MatchString(s) && !reCheatOK.MatchString(s) {
			return true
		}
	}
	return false
}
