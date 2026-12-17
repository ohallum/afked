package sources

import (
	"testing"
	"time"
)

// The three official news pages added 2026-12-16 (founder: "Try those
// please - we don't want to violate api but need to get them"), each from
// its real HTML read on the founder's PC.

func TestUbisoftSiegeList(t *testing.T) {
	page := `<a class="updatesFeed__item" data-ccm-m="buttonMaster" href="/en-us/game/rainbow-six/siege/news-updates/1nbdKLg2LMwkBmEtiWcQMr/y11s41-patch-notes"><div class="updatesFeed__item__wrapper"><div class="updatesFeed__item__wrapper__media"><img src="x.jpg" alt="" loading="lazy"/></div><div class="updatesFeed__item__wrapper__content"><span class="date"><span class="date__separator"></span><span class="date__month">12</span><span class="date__separator">/</span><span class="date__day">15</span><span class="date__separator">/</span><span class="date__year">2026</span><span class="date__separator"></span></span><h2 class="updatesFeed__item__wrapper__content__title" data-innertext="Y11S4.1 PATCH NOTES">Y11S4.1 PATCH NOTES</h2><p class="updatesFeed__item__wrapper__content__abstract">See the upcoming changes to Rainbow Six Siege with the release of Y11S4.1!</p><div class="btn btn-primary"><span>Read More</span></div></div></div></a>`
	fd := Feed{ID: "ubisoft-r6-news", Name: "Ubisoft (Rainbow Six Siege)", URL: "https://www.ubisoft.com/en-us/game/rainbow-six/siege/news-updates", LinkPattern: `^/en-us/game/rainbow-six/siege/news-updates/[A-Za-z0-9]{10,}/[a-z0-9-]+$`, Kind: "official", TitlesOnly: true}
	items := ParsePageLinks(page, fd)
	if len(items) != 1 || items[0].Title != "Y11S4.1 PATCH NOTES" || items[0].Published.In(central).Format("2006-01-02") != "2026-12-15" || items[0].Undated {
		t.Fatalf("%+v", items)
	}
}

func TestRocketLeagueList(t *testing.T) {
	page := `<div><span><span>Dec 14, 2026</span></span><a data-fnui-part="card-overlay" href="/news/rocket-league-s25-patch-notes-v280" data-discover="true"><h3><span>Rocket League S25 Patch Notes <span>v2.80<span><div aria-hidden="true"><svg viewBox="0 0 32 32"><path d="M1"></path></svg></div></span></span></span></h3></a></div><a href="/news/tag/patch-notes"><span>Patch Notes</span></a>`
	fd := Feed{ID: "psyonix-rl-news", Name: "Rocket League (Psyonix)", URL: "https://www.rocketleague.com/en/news", LinkPattern: `^/(en/)?news/[a-z0-9]+(-[a-z0-9]+)+$`, Kind: "official"}
	items := ParsePageLinks(page, fd)
	if len(items) != 1 || items[0].Title != "Rocket League S25 Patch Notes v2.80" || items[0].Published.In(central).Format("2006-01-02") != "2026-12-14" {
		t.Fatalf("%+v", items)
	}
	it := Item{Undated: true}
	EnrichFromArticle(&it, `\"publicationDate\",\"2026-12-14\",\"slug\"`)
	if it.Undated || it.Published.Format("2006-01-02") != "2026-12-14" {
		t.Errorf("article date %v", it.Published)
	}
}

func TestPUBGNewsData(t *testing.T) {
	page := `__NUXT__=(function(a,b,c){return {news:{posts:[{createdAt:"2026-11-23 07:31:40",identifier:h,postId:11419,labels:[e,f],category:c,manualPeriodYn:g,manualPeriodType:p,displayStartTime:"2026-12-01 06:00:00",postContentId:31071,lang:i,inputType:j,title:"Patch Notes - Update 44.2",landingType:k,summary:" Introducing Update 44.2: Discover all the latest features and improvements!",images:[{key:l,imageUrl:"https:\u002F\u002Fx.jpg"}],totalViewCnt:569679},{createdAt:"2026-10-26 09:24:55",identifier:h,postId:11338,labels:[e,f],category:c,title:"Patch Notes - Update 44.1",summary:"Update 44.1"}]}}}(1,2,3))`
	fd := Feed{ID: "krafton-pubg-news", Name: "PUBG: BATTLEGROUNDS", URL: "https://www.pubg.com/en/news", PostPath: "/en/news/", Kind: "official"}
	items := ParsePagePosts(page, fd)
	if len(items) != 2 || items[0].Title != "Patch Notes - Update 44.2" || items[0].URL != "https://www.pubg.com/en/news/11419" || items[0].Published.Before(time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("%+v", items)
	}
}

// central: the founder's time zone (QA v0.94.3: Siege's Dec 15 card read
// Dec 14 there, a date-only value parsed as midnight UTC). A fixed -6h
// zone, so the test needs no tzdata.
var central = time.FixedZone("CST", -6*3600)
