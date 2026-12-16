package sources

import (
	"testing"
	"time"
)

// wowSiteCards: two cards as worldofwarcraft.blizzard.com/en-us/news serves
// them (read on the founder's PC, Dec 16 2026): the title and date come
// first, the card's link is empty and closes the card.
const wowSiteCards = `<div class="List-item"><article class="NewsBlog"><div class="NewsBlog-content"><div class="Grid"><div class="Grid-col hide"><div class="NewsBlog-tile"><img class="NewsBlog-image" src="x" data-src="//bnetcmsus-a.akamaihd.net/cms/blog_thumbnail/mp/MPV7FNQ2MTKV1734139354943.jpg"/><div class="NewsBlog-loading"></div></div></div><div class="Grid-full"><div class="contain-large contain-left"><div class="NewsBlog-title">The Festive Feast of Winter Veil Fun Has Begun!</div><p class="NewsBlog-desc color-beige-medium font-size-xSmall">Chill and be merry with your gnomies during the Feast of Winter Veil.</p></div><div><div class="Pair"><div class="Pair-left"><div class="color-beige-dark font-size-xxSmall"><div class="NewsBlog-date LocalizedDateMount" data-props="{&quot;iso8601&quot;:&quot;2026-12-15T18:00:00.000Z&quot;,&quot;relative&quot;:true}">a day ago</div></div></div></div></div></div></div></div><a class="Link NewsBlog-link" href="/news/24315750/the-festive-feast-of-winter-veil-fun-has-begun"></a></article></div><div class="List-item"><article class="NewsBlog"><div class="NewsBlog-content"><div class="Grid"><div class="Grid-col hide"><div class="NewsBlog-tile"><img class="NewsBlog-image" src="x" data-src="//bnetcmsus-a.akamaihd.net/cms/blog_thumbnail/in/IN2CX6568GW61604015292093.jpg"/></div></div><div class="Grid-full"><div class="contain-large contain-left"><div class="NewsBlog-title">Eclipse and the Road Ahead for The Worldsoul Saga</div><p class="NewsBlog-desc">Executive Producer Ion Hazzikostas shares why.</p></div><div><div class="Pair"><div class="Pair-left"><div><div class="NewsBlog-date LocalizedDateMount" data-props="{&quot;iso8601&quot;:&quot;2026-12-14T18:00:00.000Z&quot;,&quot;relative&quot;:true}">2 days ago</div></div></div></div></div></div></div></div><a class="Link NewsBlog-link" href="/news/24317870/eclipse-and-the-road-ahead-for-the-worldsoul-saga"></a></article>`

// TestWoWSiteCards (QA v0.93.10 B135: "no article links matched"): the WoW
// site's empty card links take the card's own title and date.
func TestWoWSiteCards(t *testing.T) {
	fd := Feed{ID: "blizzard-wow-site", Name: "Blizzard (World of Warcraft)", URL: "https://worldofwarcraft.blizzard.com/en-us/news", LinkPattern: `^/(en-[a-z]{2}/)?news/[0-9]+`, Kind: "official"}
	items := ParsePageLinks(wowSiteCards, fd)
	if len(items) != 2 || items[0].Title != "The Festive Feast of Winter Veil Fun Has Begun!" || items[1].Title != "Eclipse and the Road Ahead for The Worldsoul Saga" {
		t.Fatalf("items %+v", items)
	}
	if want := time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC); !items[0].Published.Equal(want) || items[0].Undated {
		t.Errorf("date %v (undated %v)", items[0].Published, items[0].Undated)
	}
	if got := OGTitle(`<meta property="og:title" content="The Festive Feast of Winter Veil Fun Has Begun! - World of Warcraft">`); got != "The Festive Feast of Winter Veil Fun Has Begun!" {
		t.Errorf("og:title %q", got)
	}
}
