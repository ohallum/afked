// Package update keeps AFKed current without reinstalling (founder,
// 2026-12-11: "it needs to auto update"). A signed manifest names the
// newest build; AFKed downloads it in the background, checks its SHA-256
// and the Ed25519 signature against the public key built into the app, and
// swaps the .exe when the player isn't playing. Hosting is free (GitHub
// Releases); no account, no server.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// ManifestURL: the latest release's manifest.
const ManifestURL = "https://github.com/ohallum/afked/releases/latest/download/update.json"

// PublicKey verifies manifests (hex Ed25519). Empty: updates are off until
// the founder's one-time key setup (docs/UPDATES.md).
var PublicKey = ""

// Manifest describes one release build.
type Manifest struct {
	Version string `json:"version"` // "0.52.0"
	URL     string `json:"url"`     // the .exe
	SHA256  string `json:"sha256"`  // hex of the .exe
	Sig     string `json:"sig"`     // base64 Ed25519 over Signed()
	Notes   string `json:"notes,omitempty"`
}

// Signed is the exact text the signature covers.
func (m Manifest) Signed() []byte {
	return []byte("afked-update\n" + m.Version + "\n" + strings.ToLower(m.SHA256) + "\n" + m.URL)
}

// Verify checks the signature with a hex public key.
func (m Manifest) Verify(pubHex string) error {
	pub, err := hex.DecodeString(pubHex)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("no update key")
	}
	sig, err := base64.StdEncoding.DecodeString(m.Sig)
	if err != nil || !ed25519.Verify(pub, m.Signed(), sig) {
		return errors.New("bad update signature")
	}
	if !strings.HasPrefix(m.URL, "https://github.com/ohallum/afked/releases/download/") {
		return errors.New("update from an unexpected address")
	}
	return nil
}

// Sign makes a manifest's signature (the release workflow).
func Sign(m *Manifest, priv ed25519.PrivateKey) {
	m.Sig = base64.StdEncoding.EncodeToString(ed25519.Sign(priv, m.Signed()))
}

// Newer: version a is later than b ("0.52.0" > "0.51.3"; a "-dev" suffix
// is ignored).
func Newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parts(v string) [3]int {
	v = strings.TrimPrefix(strings.SplitN(v, "-", 2)[0], "v")
	var out [3]int
	for i, s := range strings.SplitN(v, ".", 3) {
		out[i], _ = strconv.Atoi(s)
	}
	return out
}

// Fetch reads and verifies the latest manifest.
func Fetch(ctx context.Context, c *http.Client, url, pubHex string) (Manifest, error) {
	var m Manifest
	if pubHex == "" {
		return m, errors.New("updates not set up")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return m, err
	}
	req.Header.Set("User-Agent", "AFKed updater")
	resp, err := c.Do(req)
	if err != nil {
		return m, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return m, fmt.Errorf("manifest: HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&m); err != nil {
		return m, err
	}
	return m, m.Verify(pubHex)
}

// Download saves the build to dest and checks its SHA-256 (removing it if
// it doesn't match).
func Download(ctx context.Context, c *http.Client, m Manifest, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "AFKed updater")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, 64<<20))
	f.Close()
	if err == nil && hex.EncodeToString(h.Sum(nil)) != strings.ToLower(m.SHA256) {
		err = errors.New("downloaded update doesn't match its checksum")
	}
	if err != nil {
		os.Remove(dest)
	}
	return err
}
