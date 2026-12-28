package main

import (
	"strings"
	"testing"
	"time"

	"afked/internal/catalog"
	"afked/internal/layout"
	"afked/internal/sources"
)

// QA v0.94.9-RC1: GTA V Watch led with Hindi and Bangla roleplay videos
// whose titles are English words. The job reads what the uploader declared
// (audio language, metadata language) and wrote (description, tags), on
// every game: GTA V, Minecraft, Fortnite, VALORANT and Free Fire-style
// channels alike. English videos stay.
func TestForeignVideoByMetadataNotTitle(t *testing.T) {
	cases := []struct {
		name, audio, lang, desc string
		tags                    []string
		want                    bool
	}{
		{"GTA V Hindi audio", "hi", "", "Sheru bhai new mansion", nil, true},
		{"GTA V Bangla tags only", "", "", "Franklin and Shinchan", []string{"bangla gameplay", "gta 5"}, true},
		{"Minecraft Bengali script description", "", "", "আজকের ভিডিওতে আমরা মাইনক্রাফটে নতুন বাড়ি বানাবো", nil, true},
		{"Fortnite Portuguese audio", "pt-BR", "pt", "Nova temporada", nil, true},
		{"VALORANT Russian description", "", "", "Новый агент и изменения баланса в патче", nil, true},
		{"English audio wins over other metadata", "en-US", "hi", "", nil, false},
		{"English, nothing declared", "", "", "Every change in Patch 11.2 explained, with timestamps.", []string{"valorant", "patch notes"}, false},
		{"English with one accented name", "", "en", "Pokémon fans: the café map is back", nil, false},
		{"No language declared, words decide", "zxx", "", "Weekly bonuses and discounts", nil, false},
	}
	for _, c := range cases {
		if got := foreignVideo(c.audio, c.lang, c.desc, c.tags); got != c.want {
			t.Errorf("%s: foreignVideo = %v, want %v", c.name, got, c.want)
		}
	}
}

// QA v0.94.9-RC1: a Hindi video that declared no language and wrote an
// English description: its title's Hindi words decide, as in the app.
func TestHindiInLatinScriptTitle(t *testing.T) {
	for _, c := range []struct {
		title string
		want  bool
	}{
		{"GTA 5 MOD Update In Sheru Bhai Life Simulator", true},
		{"Franklin Ne Kya Kiya GTA 5 Mein", true},
		{"BEST SOLO Ways to Make MILLIONS NOW in GTA Online!", false},
		{"Christmas GTA Online Weekly Update is HERE!", false},
		{"Minecraft End Update Explained", false},
	} {
		if got := layout.OtherLanguageTitle(c.title); got != c.want {
			t.Errorf("%q: other language = %v, want %v", c.title, got, c.want)
		}
	}
}

// R26 in the job: GTA V's BG Fox Gaming daily series and Tarkov's Pestily
// streams leave one episode each, so the file counts what Watch shows.
func TestJobKeepsOneEpisodePerSeries(t *testing.T) {
	d := func(n int) time.Time { return time.Date(2026, 12, n, 12, 0, 0, 0, time.UTC) }
	in := []sources.TopVideo{
		{ID: "a", Channel: "BG Fox Gaming", Title: "GTA Online: Street Dealers, Gun Van & Shipwreck Locations (December 20th 2026) - Ultimate Guide!", Published: d(20)},
		{ID: "b", Channel: "BG Fox Gaming", Title: "GTA Online: Street Dealers, Gun Van & Shipwreck Locations (December 23rd 2026) - Ultimate Guide!", Published: d(23)},
		{ID: "c", Channel: "Pestily", Title: "LVL 0-18 | SEASON 2 START LIVE AND GAMING!", Published: d(27)},
		{ID: "e", Channel: "Pestily", Title: "LVL 28+ | DAY 2 | SEASON 2 START LIVE AND GAMING!", Published: d(28)},
		{ID: "f", Channel: "Pestily", Title: "First Raid with Schizo Perk - Full Raid - Escape from Tarkov", Published: d(26)},
		{ID: "g", Channel: "Somebody", Title: "Minecraft Copper Golem Guide", Published: d(26)},
	}
	var ids []string
	for _, v := range oneEpisodeEach(in) {
		ids = append(ids, v.ID)
	}
	if got := strings.Join(ids, ","); got != "b,e,f,g" {
		t.Errorf("kept %s, want b,e,f,g", got)
	}
}

// QA v0.94.9-RC2: GTA V was searched only as "gta 5"; the catalog's
// "gta online" went unsearched. Every search name a game has gets a query
// ("gta v" is "gta 5" again and doesn't).
func TestQueriesUseEverySearchName(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	g := cat.LookupKey("steam-271590")
	var qs []string
	for _, q := range queries(cat, g) {
		qs = append(qs, q.Q)
	}
	all := strings.Join(qs, " ¦ ")
	if !strings.Contains(all, "gta online guide") {
		t.Errorf("GTA V's queries never search \"gta online\": %s", all)
	}
	if strings.Contains(all, "gta v guide") {
		t.Errorf("\"gta v\" searched beside \"gta 5\": %s", all)
	}
}
