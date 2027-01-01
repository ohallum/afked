package main

import (
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/sources"
)

// R27 (QA v0.95.0-RC1): GTA VI's old Watch entry stayed in the kit's
// top-videos.json after the job stopped searching it. A game not out on
// PC leaves the published file; every other entry stays.
func TestPublishedFileDropsGamesNotOnPC(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	file := sources.TopVideoFile{
		"rockstar-gta6":    {Updated: now},
		"steam-271590":     {Updated: now},
		"bnet-wow@forever": {Updated: now},
		"epic-fortnite":    {Updated: now},
	}
	dropNotOnPC(cat, file)
	if _, ok := file["rockstar-gta6"]; ok {
		t.Error("GTA VI (not out on PC) is still in the published file")
	}
	for _, k := range []string{"steam-271590", "bnet-wow@forever", "epic-fortnite"} {
		if _, ok := file[k]; !ok {
			t.Errorf("%s left the published file", k)
		}
	}
}

// R29 (QA v0.95.1-RC1): the published file keeps no cheat video, old
// entries included; the rest stay.
func TestPublishedFileDropsCheatVideos(t *testing.T) {
	now := time.Now()
	file := sources.TopVideoFile{
		"steam-1938090": {Updated: now, Videos: []sources.TopVideo{
			{ID: "a", Title: "[2027] Black Ops 7 Cheats | Black Ops 7 Hack | Call of Duty Cheats | Full Setup Guide", Channel: "Rangel Siquice Junior"},
			{ID: "b", Title: "MW4 WARZONE: New #1 META LOADOUT AFTER MAJOR UPDATE!", Channel: "WhosImmortal"},
		}},
		"steam-252490": {Updated: now, Videos: []sources.TopVideo{{ID: "c", Title: "I Used THE BEST RUST CHEAT to DOMINATE RUST CLANS..", Channel: "niko"}}},
		"mojang-minecraft": {Updated: now, Videos: []sources.TopVideo{{ID: "d", Title: "I Cheated With SANTA CLAUS in Minecraft Build Battle", Channel: "Teddy and Freddy"},
			{ID: "g", Title: "HungerCraft Update 3.7, Minecraft Vore Digestion Mod for 1.20.1", Channel: "AugustJB"}}},
		"steam-489830": {Updated: now, Videos: []sources.TopVideo{{ID: "h", Title: "SKYRIM GARUDA NSFW MODLISTS GAMEPLAY CINEMATIC COMBAT | BOTTLED SHADERS | DLSS 5", Channel: "Luthiendeon"},
			{ID: "i", Title: "The Best Skyrim Modlist Just Got a Huge Update", Channel: "SethSaidThat Mods"}}},
	}
	dropUnsafe(file)
	if v := file["steam-1938090"].Videos; len(v) != 1 || v[0].ID != "b" {
		t.Errorf("Call of Duty kept %+v", v)
	}
	if len(file["steam-252490"].Videos) != 0 {
		t.Error("Rust kept a cheat video")
	}
	if len(file["mojang-minecraft"].Videos) != 1 {
		t.Errorf("Minecraft: want only its Build Battle comedy video, got %+v", file["mojang-minecraft"].Videos)
	}
	if v := file["steam-489830"].Videos; len(v) != 1 || v[0].ID != "i" {
		t.Errorf("Skyrim kept %+v (R30: no adult videos)", v)
	}
	if got := finish([]sources.TopVideo{{ID: "e", Title: "BEST Rainbow Six Siege Cronus Zen Script Full Setup"}, {ID: "f", Title: "Siege ranked tips"}}); len(got) != 1 || got[0].ID != "f" {
		t.Errorf("a new search kept a cheat video: %+v", got)
	}
}

// QA v0.95.2-RC5: the shipped file kept Apex Legends Mobile, Rust Console
// and BGMI videos. They leave the file, not only the app's page.
func TestPublishedFileDropsOtherEditions(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	file := sources.TopVideoFile{
		"steam-1172470": {Updated: now, Videos: []sources.TopVideo{{ID: "a", Title: "APEX LEGENDS MOBILE IS BACK!?"}, {ID: "b", Title: "The BEST Legends For Season 31 Ranked Tier List.. (Apex Legends)"}}},
		"steam-252490":  {Updated: now, Videos: []sources.TopVideo{{ID: "c", Title: "Rust Console Edition: Best Base 2026"}, {ID: "d", Title: "Rust: The Best Solo Base"}}},
		"steam-578080":  {Updated: now, Videos: []sources.TopVideo{{ID: "e", Title: "PUBG Mobile I BGMI Live"}, {ID: "f", Title: "PUBG Update 40.1 Guide"}}},
	}
	dropOtherEditions(cat, file)
	for k, want := range map[string]string{"steam-1172470": "b", "steam-252490": "d", "steam-578080": "f"} {
		if v := file[k].Videos; len(v) != 1 || v[0].ID != want {
			t.Errorf("%s: kept %v, want only %s", k, v, want)
		}
	}
}
