package briefing

import (
	"strings"
	"testing"
	"time"

	"afked/internal/intel"
	"afked/internal/sources"
	"afked/internal/store"
)

// QA v0.94.6-RC2: WoW Forever's card fell back to the Dec 15 hotfixes.
// Blizzard serves one living post (number 24315281) under a new slug each
// day, through two addresses (the site's list, without the notes, and the
// article, with them); old slugs now show today's notes. One post number
// is one post: its newest copy leads, with the notes, whichever copy the
// player has seen.
func TestOnePostNumberIsOnePost(t *testing.T) {
	d16 := now.Add(-15 * time.Hour)
	mk := func(id, u, title string, pub time.Time, hl ...string) sources.Item {
		return sources.Item{ID: id, URL: u, Title: title, Published: pub, Official: true, Kind: "official", Category: sources.CatPatch,
			Source: "Blizzard (World of Warcraft)", Publisher: "Blizzard", Highlights: hl}
	}
	items := []sources.Item{
		mk("site16", "https://worldofwarcraft.blizzard.com/news/24315281/wow-forever-hotfixes-december-16-2026", "WoW: Forever Hotfixes - December 16, 2026", d16.Add(896*time.Millisecond)),
		mk("art16", "https://news.blizzard.com/en-us/article/24315281/wow-forever-hotfixes-december-16-2026", "WoW: Forever Hotfixes - December 16, 2026", d16,
			"Druid: Lacerate weapon damage per stack increased to 20% (was 10%)", "Shaman: Stormstrike damage reduced to 100% weapon damage (was 150%)"),
		mk("site15", "https://worldofwarcraft.blizzard.com/news/24315281/wow-forever-hotfixes-december-15-2026", "WoW: Forever Hotfixes - December 15, 2026", d16.Add(-28*time.Hour)),
		mk("art15", "https://news.blizzard.com/en-us/article/24315281/wow-forever-hotfixes-december-15-2026", "WoW: Forever Hotfixes - December 15, 2026", d16.Add(-28*time.Hour),
			"Druid: Lacerate weapon damage per stack increased to 20% (was 10%)", "Paladin: Holy Shock healing increased by 100%"),
	}
	gs := &store.GameState{Shown: map[string]int64{"art16": now.Add(-2 * time.Hour).Unix()}, LastStart: now.Add(-48 * time.Hour), LastEnd: now.Add(-47 * time.Hour)}
	got := newestPerURL(items, gs.Shown)
	if len(got) != 1 || !strings.Contains(got[0].Title, "December 16") || len(got[0].Highlights) != 2 || got[0].ID != "art16" {
		t.Fatalf("one post, its newest copy with the notes, the seen ID: %+v", got)
	}
	b := Build(Input{GameKey: "bnet-wow@forever", GameName: "WoW Forever", Items: items, Settings: store.DefaultSettings(), Now: now, CachedAt: now, Game: gs})
	var all []string
	for _, s := range append(append([]Story{}, b.Stories...), b.Announced...) {
		all = append(all, s.Title)
	}
	if strings.Contains(strings.Join(all, "|"), "December 15") {
		t.Errorf("an old slug of the living post came back: %v", all)
	}
}

// QA v0.94.6-RC2: a GamesRadar+ story quoting forum posts became
// "▲ Mage Brambles / ▼ Mage Blizzard claims the WoW and The Wild King,
// who". A press story's sentences are not change subjects.
func TestPressQuotesAreNotChanges(t *testing.T) {
	f := func(kind, text string) intel.Fact { return intel.Fact{Kind: kind, Text: text} }
	got := ChangeSummary([]intel.Fact{
		f("nerf", `Blizzard claims the WoW: Forever patch "reduced the damage of Crushing Brambles by 10%" – Crushing Brambles being one of Nythus' powerful…`),
		f("nerf", "The Wild King, who was supposed to lose a whopping 60% of his health, has supposedly only lost 40%"),
		f("change", "A hard-hitting boss that is now even more hard-hitting, in fact"),
		f("change", "Over on the MMO's forums , one sums the situation up"),
	})
	if got != "" {
		t.Errorf("press quotes became a change summary: %q", got)
	}
	for _, s := range []string{"Blizzard claims the WoW", "The Wild King, who", "A hard-hitting boss that", "MMO's forums , one sums the situation up"} {
		if GoodSubject(s) {
			t.Errorf("%q is not a change's subject", s)
		}
	}
	for _, s := range []string{"Captain America", "Crushing Brambles", "Holy Shock", "The Barrow Deeps"} {
		if !GoodSubject(s) {
			t.Errorf("%q is a change's subject", s)
		}
	}
}
