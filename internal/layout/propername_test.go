package layout

import "testing"

// QA v0.94.9-RC1/RC2: "Los Santos" made a GTA VI guide count as Spanish.
// A place or name led by an article stays English on every game (GTA,
// Call of Duty zombies, Borderlands); real Spanish, Portuguese and German
// titles still count as another language.
func TestPlaceNamesAreNotAnotherLanguage(t *testing.T) {
	for _, c := range []struct {
		title string
		want  bool
	}{
		{"GTA 6 - All 24 Los Santos Panic Card Locations (Collectibles Guide)", false},
		{"Las Venturas Casino Heist Guide", false},
		{"Der Eisendrache Easter Egg Guide (Solo)", false},
		{"El Dorado Legendary Weapon Farm", false},
		{"Los mejores builds para la temporada", true},
		{"LOS MEJORES BUILDS PARA SUBIR", true},
		{"Como subir de rango rápido", true},
		{"Das beste Loadout nach dem Patch", true},
	} {
		if got := otherLanguage(c.title); got != c.want {
			t.Errorf("%q: other language = %v, want %v", c.title, got, c.want)
		}
	}
}
