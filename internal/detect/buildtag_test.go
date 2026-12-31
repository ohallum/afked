package detect

import "testing"

// QA v0.95.2-RC3: four builds of one game ("Faraway-v0.0.6l-RC3-WindowsClient",
// "Faraway-WindowsClient-v0.0.6f", …) were listed as four games with their
// raw folder names. A build's version, release candidate and client tags
// aren't the game's name.
func TestBuildTagsAreNotTheName(t *testing.T) {
	for in, want := range map[string]string{
		"Faraway-v0 0 6l-RC3-WindowsClient": "Faraway",
		"Faraway-WindowsClient-v0 0 6f":     "Faraway",
		"Faraway-v0.0.6o-RC2-WindowsClient": "Faraway",
		"Halo Infinite - Insider":           "Halo Infinite",
		"Hades II":                          "Hades II",
		"Fallout 4":                         "Fallout 4",
		"Counter-Strike 2":                  "Counter-Strike 2",
	} {
		if got := BaseGameName(in); got != want {
			t.Errorf("BaseGameName(%q) = %q, want %q", in, got, want)
		}
	}
	if got := GuessName(`C:\Games\Faraway-v0.0.6l-RC3-WindowsClient\Faraway.exe`); got != "Faraway" {
		t.Errorf("GuessName = %q", got)
	}
}
