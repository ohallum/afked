package sources

import "testing"

// A hashtag runs a game's name together (QA v0.94.5: "#escapefromtarkov").
func TestMentionsAnyReadsHashtags(t *testing.T) {
	if !MentionsAny("Not my best nade #escapefromtarkov", []string{"Escape from Tarkov"}) {
		t.Error("#escapefromtarkov names Escape from Tarkov")
	}
	if MentionsAny("Best newworld farming route", []string{"New"}) {
		t.Error("short names never match inside a hashtag")
	}
}
