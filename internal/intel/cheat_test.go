package intel

import "testing"

// R29 (QA v0.95.1-RC1): no cheat promotion on any game, real titles from
// QA's caches and the video job's file. Comedy, anti-cheat news and
// figurative words stay.
func TestCheatPromo(t *testing.T) {
	block := [][2]string{
		{"[2027] Black Ops 7 Cheats | Black Ops 7 Hack | Call of Duty Cheats | Full Setup Guide", "Rangel Siquice Junior"},
		{"Rust Cheats – I Explained How The BEST RUST CHEATS Work In 2026...", "Hito"},
		{"I Used THE BEST RUST CHEAT to DOMINATE RUST CLANS.. (Rust Cheats 2026)", "niko"},
		{"BEST Rainbow Six Siege Cronus Zen Script Full Setup & Guide (2027)", "Panda Lethal ZEN"},
		{"Dark Souls 3 Updated Cheat Client", "x"},
		{"Left 4 Dead 2 - Updated Cheat Client 2026", "x"},
		{"K Cheats Latest Update | EU4 Cheat Mod.", "Kapustiack"},
		{"The Elder Scrolls Online Hack Showcase 2026 – Auto Farm / Speed Hack / Auto Quest", "Cherry Cheat's"},
		{"BEST AMONG MOD MENU! SICKO MOD MENU ANDROID VERSION", "ModdedSus"},
		{"Valorant aimbot + triggerbot undetected (free download)", "x"},
		{"CS2 Wallhack ESP config 2026", "x"},
		{"Apex Legends HWID spoofer – unban yourself", "x"},
		{"Warzone no recoil script for XIM", "x"},
		{"How to bypass the anti-cheat in Fortnite", "x"},
		{"Fortnite cheat injector working December", "x"},
	}
	keep := [][2]string{
		{"I Cheated With SANTA CLAUS in Minecraft Build Battle", "Teddy and Freddy"},
		{"Fortnite Hide & Seek, but I CHEATED", "SypherPK"},
		{"Pretending to Cheat in Rainbow Six Siege", "Evan Braddock"},
		{"Genshin Impact devs wipe out 1 million illegal cheats and piracy links", "Dexerto"},
		{"Anti-Cheat Enforcement Update - 12/16/2026", "Steam News"},
		{"Battlefield 6 - Anticheat Metrics - October", "Steam News"},
		{"Valorant team disqualified for cheating after knocking out Masters champion Derke", "Dexerto"},
		{"TGLTN vs Cheaters... (PUBG)", "TGLTN"},
		{"BEATING A CONSOLE RECOIL CHEATER (COPPER TO CHAMP)", "VarsityGaming"},
		{"The Rise Of Valorant's Human Aimbot: PRX Primmie", "Joe McCloskey"},
		{"Controller players are horrible!! #mw4 #callofduty #warzone #aimbot #metaloadout", "Metaphor"},
		{`TFT 19.1 : Tôi Dùng Illaoi "Hack" Hơn 130 Vàng Với Lối Chơi Này`, "Bingo TFT"},
		{"GTA 5 cheat codes for every vehicle", "x"},
		{"Tier list cheat sheet for Season 9", "x"},
		{"Diablo IV is the best hack and slash of 2026", "x"},
		{"Activision bans 50,000 Warzone cheats accounts", "x"},
		{"The Division 2 | This Build Feels Like Cheating!", "Patrick Wolf"},
	}
	for _, c := range block {
		if !CheatPromo(c[0], c[1]) {
			t.Errorf("not blocked: %q (%s)", c[0], c[1])
		}
	}
	for _, c := range keep {
		if CheatPromo(c[0], c[1]) {
			t.Errorf("blocked but isn't a cheat: %q (%s)", c[0], c[1])
		}
	}
}
