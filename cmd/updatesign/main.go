// updatesign signs AFKed's update manifest in the release workflow, and
// makes the signing key once (on the founder's own PC):
//
//	go run ./cmd/updatesign -genkey            # once: key pair (see docs/UPDATES.md)
//	UPDATE_SIGNING_KEY=… go run ./cmd/updatesign -version 0.52.0 -file dist/AFKed.exe -url https://… > update.json
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"afked/internal/update"
)

func main() {
	genkey := flag.Bool("genkey", false, "make a new signing key pair")
	version := flag.String("version", "", "release version")
	file := flag.String("file", "", "the built AFKed.exe")
	url := flag.String("url", "", "its download address")
	notes := flag.String("notes", "", "one-line release notes")
	flag.Parse()
	if *genkey {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			fail(err)
		}
		fmt.Fprintln(os.Stderr, "PRIVATE key: paste into GitHub › Settings › Secrets › Actions as UPDATE_SIGNING_KEY. Never share it or commit it.")
		fmt.Println(hex.EncodeToString(priv.Seed()))
		fmt.Fprintln(os.Stderr, "PUBLIC key (safe to share): send it to Claude to build into AFKed:")
		fmt.Fprintln(os.Stderr, hex.EncodeToString(pub))
		return
	}
	seed, err := hex.DecodeString(os.Getenv("UPDATE_SIGNING_KEY"))
	if err != nil || len(seed) != ed25519.SeedSize {
		fail(fmt.Errorf("UPDATE_SIGNING_KEY missing or malformed"))
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		fail(err)
	}
	sum := sha256.Sum256(data)
	m := update.Manifest{Version: *version, URL: *url, SHA256: hex.EncodeToString(sum[:]), Notes: *notes}
	update.Sign(&m, ed25519.NewKeyFromSeed(seed))
	if update.PublicKey != "" {
		if err := m.Verify(update.PublicKey); err != nil {
			fail(fmt.Errorf("the secret doesn't match the key built into AFKed: %v", err))
		}
	}
	json.NewEncoder(os.Stdout).Encode(m)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "updatesign:", err)
	os.Exit(1)
}
