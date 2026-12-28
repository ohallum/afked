package main

import (
	"testing"

	"afked/internal/layout"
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
