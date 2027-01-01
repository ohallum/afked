package sources

import "testing"

// QA v0.95.2-RC4/RC5: GTA V's excerpt ended "…while the event runs from
// December 30 to…" in both builds (RC5's test even asked for it). Prose
// ends at its last full sentence, or is cut back past a dangling word
// before the "…"; whole sentences without a full stop and patch change
// lines are never touched.
func TestEndCleanly(t *testing.T) {
	for in, want := range map[string]string{
		"This update brings plenty of seasonal-themed content throughout Los Santos and Blaine County while the event runs from December 30 to":  "This update brings plenty of seasonal-themed content throughout Los Santos and Blaine County while the event runs from December 30…",
		"This update brings plenty of seasonal-themed content throughout Los Santos and Blaine County while the event runs from December 30 to…": "This update brings plenty of seasonal-themed content throughout Los Santos and Blaine County while the event runs from December 30…",
		"Despite GTA 6 having usurped GTA Online's role as the latest entry in the series, Rockstar is still delivering updates to its online…":  "Despite GTA 6 having usurped GTA Online's role as the latest entry in the series, Rockstar is still delivering updates to its online…",
		"Snow is back in Los Santos for the holidays. This update brings plenty of seasonal-themed content while the event runs from":            "Snow is back in Los Santos for the holidays.",
		"The Infinite Hours event on Jan. 2 will take place across two separate windows":                                                         "The Infinite Hours event on Jan. 2 will take place across two separate windows",
		"Horadric Items, Horadric Affixes: Now: +7-10% Vulnerable Damage":                                                                        "Horadric Items, Horadric Affixes: Now: +7-10% Vulnerable Damage",
		"Both parts of the event end January 31 at 4 p.m":                                                                                        "Both parts of the event end January 31 at 4 p.m.",
		"Double XP Day goes live on Dec":                                     "Double XP Day goes live…",
		"The servers will be down from 02 : OO : OO (UTC) to 06 : 00 (UTC).": "The servers will be down from 02:00:00 (UTC) to 06:00 (UTC).",
		"The cabin is now back in the lobby for every player.":               "The cabin is now back in the lobby for every player.",
		"Each Frozen variant keeps its base Sprite's ability while adding an extra perk that improves your chances of pulling Legendary loot from…": "Each Frozen variant keeps its base Sprite's ability while adding an extra perk that improves your chances of pulling Legendary loot…",
	} {
		if got := EndCleanly(in); got != want {
			t.Errorf("EndCleanly(%q)\n got %q\nwant %q", in, got, want)
		}
	}
	if got := TidyDots(FixClock("Available From: January 1st, 2027, at 02 : 00 : 00 (UTC). .")); got != "Available From: January 1st, 2027, at 02:00:00 (UTC). " && got != "Available From: January 1st, 2027, at 02:00:00 (UTC)." {
		t.Errorf("Marvel Rivals time: got %q", got)
	}
}
