package briefing

import (
	"regexp"
	"sort"
	"strings"
)

// wowAbilities: well-known World of Warcraft class abilities and talents
// (game facts: names only), so a change line that names one is labelled
// with the class it belongs to, not the class of the line above it
// (BACKLOG P0-1, 2026-12-14: Wowhead's tuning post lost its Hunter
// heading and "Arcane Shot" read as "Druid Arcane Shot"). Names shared by
// two classes (Nature's Swiftness) are left out: they decide nothing.
var wowAbilities = map[string][]string{
	"Warrior": {"Heroic Strike", "Mortal Strike", "Bloodthirst", "Whirlwind", "Execute", "Overpower", "Revenge", "Shield Slam", "Shield Block", "Sunder Armor",
		"Cleave", "Thunder Clap", "Demoralizing Shout", "Battle Shout", "Rend", "Hamstring", "Intercept", "Sweeping Strikes", "Recklessness", "Shield Wall",
		"Deep Wounds", "Flurry", "Death Wish", "Berserker Rage", "Pummel", "Shield Bash", "Concussion Blow", "Last Stand"},
	"Paladin": {"Holy Shock", "Holy Light", "Flash of Light", "Seal of Command", "Seal of Righteousness", "Seal of the Crusader", "Seal of Light", "Seal of Wisdom",
		"Consecration", "Blessing of Might", "Blessing of Kings", "Blessing of Wisdom", "Blessing of Sanctuary", "Divine Shield", "Lay on Hands", "Hammer of Wrath",
		"Holy Shield", "Exorcism", "Hammer of Justice", "Righteous Fury", "Retribution Aura", "Devotion Aura", "Divine Favor", "Repentance", "Oath of Light", "Light's Vigil"},
	"Hunter": {"Arcane Shot", "Aimed Shot", "Multi-Shot", "Serpent Sting", "Viper Sting", "Scorpid Sting", "Raptor Strike", "Mongoose Bite", "Wing Clip",
		"Freezing Trap", "Frost Trap", "Explosive Trap", "Immolation Trap", "Hunter's Mark", "Rapid Fire", "Volley", "Feign Death", "Bestial Wrath",
		"Trueshot Aura", "Aspect of the Hawk", "Aspect of the Cheetah", "Lone Wolf", "Summon Hawk", "Kill Command", "Improved Serpent Sting", "Concussive Shot", "Distracting Shot"},
	"Rogue": {"Sinister Strike", "Backstab", "Eviscerate", "Slice and Dice", "Ambush", "Garrote", "Rupture", "Kidney Shot", "Cheap Shot", "Gouge", "Blade Flurry",
		"Adrenaline Rush", "Hemorrhage", "Cold Blood", "Vanish", "Sprint", "Evasion", "Riposte", "Ghostly Strike", "Expose Armor", "Deadly Poison",
		"Instant Poison", "Crippling Poison", "Mutilate"},
	"Priest": {"Power Word: Shield", "Flash Heal", "Greater Heal", "Renew", "Prayer of Healing", "Holy Fire", "Smite", "Mind Blast", "Mind Flay",
		"Shadow Word: Pain", "Shadowform", "Vampiric Embrace", "Inner Fire", "Psychic Scream", "Power Infusion", "Holy Nova", "Penance", "Lightwell",
		"Spirit of Redemption", "Inner Focus", "Desperate Prayer"},
	"Shaman": {"Lightning Bolt", "Chain Lightning", "Earth Shock", "Flame Shock", "Frost Shock", "Stormstrike", "Windfury Weapon", "Rockbiter Weapon",
		"Flametongue Weapon", "Healing Wave", "Lesser Healing Wave", "Chain Heal", "Mana Tide Totem", "Windfury Totem", "Grace of Air Totem",
		"Strength of Earth Totem", "Searing Totem", "Earthbind Totem", "Elemental Mastery", "Maelstrom Weapon", "Lava Burst", "Earth Shield", "Ghost Wolf",
		"Elemental Fury", "Lightning Shield"},
	"Mage": {"Frostbolt", "Fireball", "Fire Blast", "Arcane Missiles", "Arcane Explosion", "Arcane Intellect", "Blizzard", "Flamestrike", "Frost Nova",
		"Cone of Cold", "Ice Barrier", "Ice Block", "Pyroblast", "Scorch", "Combustion", "Arcane Power", "Presence of Mind", "Evocation", "Polymorph",
		"Counterspell", "Mana Shield", "Ice Lance", "Living Bomb", "Ignite", "Winter's Chill", "Arcane Barrage", "Frost Armor", "Mage Armor"},
	"Warlock": {"Shadow Bolt", "Corruption", "Curse of Agony", "Curse of Doom", "Curse of the Elements", "Curse of Shadow", "Immolate", "Searing Pain",
		"Soul Fire", "Drain Life", "Drain Soul", "Life Tap", "Howl of Terror", "Death Coil", "Siphon Life", "Shadowburn", "Conflagrate",
		"Demonic Sacrifice", "Soul Link", "Felguard", "Succubus", "Voidwalker", "Hellfire", "Rain of Fire", "Health Funnel", "Unstable Affliction", "Dark Pact", "Nightfall"},
	"Druid": {"Moonfire", "Starfire", "Insect Swarm", "Hurricane", "Entangling Roots", "Rejuvenation", "Regrowth", "Healing Touch", "Tranquility",
		"Swiftmend", "Innervate", "Mark of the Wild", "Thorns", "Bear Form", "Cat Form", "Moonkin Form", "Maul", "Swipe", "Mangle", "Lacerate", "Shred",
		"Rake", "Ferocious Bite", "Faerie Fire", "Barkskin", "Natural Reaction", "Omen of Clarity", "Leader of the Pack", "Lifebloom", "Wild Growth"},
}

type abilityEntry struct {
	re    *regexp.Regexp
	name  string
	class string
}

// abilityIndex: every name, longest first ("Arcane Shot" before "Arcane").
var abilityIndex = func() []abilityEntry {
	var out []abilityEntry
	for c, ns := range wowAbilities {
		for _, n := range ns {
			out = append(out, abilityEntry{regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(n) + `\b`), n, c})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i].name) != len(out[j].name) {
			return len(out[i].name) > len(out[j].name)
		}
		return out[i].name < out[j].name
	})
	return out
}()

// AbilityClass: the class whose ability or talent a line names ("" for
// none). The longest name found decides.
func AbilityClass(text string) string {
	if !strings.ContainsAny(text, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz") {
		return ""
	}
	for _, a := range abilityIndex {
		if a.re.MatchString(text) {
			return a.class
		}
	}
	return ""
}
