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

// R30 (QA v0.95.1-RC2, founder 2026-12-30: "the first video on
// Minecraft's Mods tab is a vore fetish mod. I would not show that to a
// player"): no adult, sexual or fetish content on any game. Minecraft's
// "HungerCraft Update 3.7, Minecraft Vore Digestion Mod for 1.20.1";
// Skyrim's "SKYRIM GARUDA NSFW MODLISTS GAMEPLAY CINEMATIC COMBAT". "Naked"
// isn't here: an Elden Ring naked run is a no-armor challenge.
var reAdult = regexp.MustCompile(`(?i)\b(nsfw|vore|hentai|porn\w*|nudes?|nudity|sex|sexy|sexual\w*|fetish\w*|r34|rule ?34|lewd|erotic\w*|xxx|onlyfans|only fans|loverslab|lovers ?lab|ahegao|futa(nari)?|thicc|waifu (mods?|body|bodies)|body ?slide|bikini (mods?|armou?r)|strip ?club|strippers?|strip poker|giantess|yiff\w*|boobs?|booty|lingerie|adult (mods?|content|modlists?|version))\b|\b18\s?\+`)

// AdultContent: the item is adult, sexual or fetish content. Its title and
// its channel or source name are checked.
func AdultContent(title, channel string) bool {
	return reAdult.MatchString(title) || reAdult.MatchString(channel)
}

// Unsafe: why an item must never be shown to a player ("" when it may):
// it promotes cheats (R29) or is adult content (R30). One gate for every
// surface: the briefing, every tab, Watch, and the video job's file.
func Unsafe(title, channel string) string {
	switch {
	case CheatPromo(title, channel):
		return "promotes cheats"
	case AdultContent(title, channel):
		return "adult content"
	}
	return ""
}
