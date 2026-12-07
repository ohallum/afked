package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSteamProfile(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "config", "avatarcache"), 0o755)
	os.WriteFile(filepath.Join(dir, "config", "loginusers.vdf"), []byte(`"users"
{
	"76561190000000001" { "AccountName" "old" "PersonaName" "Oldie" "MostRecent" "0" "Timestamp" "1700000000" }
	"76561190000000002" { "AccountName" "acct" "PersonaName" "AFK Hero" "MostRecent" "1" "Timestamp" "1760000000" }
}`), 0o644)
	os.WriteFile(filepath.Join(dir, "config", "avatarcache", "76561190000000002.png"), []byte("png"), 0o644)
	p := SteamProfile(dir)
	if p.Name != "AFK Hero" || p.Avatar == "" {
		t.Fatalf("%+v", p)
	}
	if SteamProfile("").Name != "" {
		t.Fatal("no steam: empty profile")
	}
}
