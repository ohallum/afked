package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSignedUpdates: only a manifest signed with AFKed's key, for a build
// on AFKed's own releases page, whose download matches its checksum, is
// accepted; versions compare numerically.
func TestSignedUpdates(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	exe := []byte("MZ new build")
	sum := sha256.Sum256(exe)
	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/update.json":
			m := Manifest{Version: "0.52.0", URL: "https://github.com/ohallum/afked/releases/download/v0.52.0/AFKed.exe", SHA256: hex.EncodeToString(sum[:])}
			Sign(&m, priv)
			json.NewEncoder(w).Encode(m)
		case "/AFKed.exe":
			w.Write(exe)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL
	m, err := Fetch(context.Background(), srv.Client(), srvURL+"/update.json", hex.EncodeToString(pub))
	if err != nil || m.Version != "0.52.0" {
		t.Fatalf("signed manifest: %v", err)
	}
	other, _, _ := ed25519.GenerateKey(nil)
	if _, err := Fetch(context.Background(), srv.Client(), srvURL+"/update.json", hex.EncodeToString(other)); err == nil {
		t.Fatal("a manifest signed with another key must be refused")
	}
	if _, err := Fetch(context.Background(), srv.Client(), srvURL+"/update.json", ""); err == nil {
		t.Fatal("no key built in: updates stay off")
	}
	tampered := m
	tampered.URL = "https://evil.example/AFKed.exe"
	if tampered.Verify(hex.EncodeToString(pub)) == nil {
		t.Fatal("changing the download address breaks the signature")
	}
	dl := m
	dl.URL = srvURL + "/AFKed.exe" // test server stands in for GitHub
	dest := filepath.Join(t.TempDir(), "AFKed.update.exe")
	if err := Download(context.Background(), srv.Client(), dl, dest); err != nil {
		t.Fatalf("download: %v", err)
	}
	dl.SHA256 = strings.Repeat("0", 64)
	if Download(context.Background(), srv.Client(), dl, dest) == nil {
		t.Fatal("a checksum mismatch must be refused")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("a bad download is deleted")
	}
	if !Newer("0.52.0", "0.51.9-dev") || Newer("0.51.0", "0.51.0") || !Newer("1.0.0", "0.99.9") || Newer("0.9.0", "0.10.0") {
		t.Fatal("version compare")
	}
}
