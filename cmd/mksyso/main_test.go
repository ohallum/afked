package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"unicode/utf16"
)

// Founder (2026-12-11): a firewall flagged AFKed. AFKed.exe carries full
// version details (publisher, description, version) and a manifest
// (asInvoker), like any legitimate Windows program, and the committed
// resource file always matches the app's current version.
func TestResourceIsCurrentAndComplete(t *testing.T) {
	raw, err := os.ReadFile("../../brand/icons/app/afked.ico")
	if err != nil {
		t.Fatal(err)
	}
	icons, err := readICO(raw)
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("../afked/main_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	ver, err := appVersion(string(src))
	if err != nil {
		t.Fatal(err)
	}
	want := Build(icons, ver)
	got, err := os.ReadFile("../afked/rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("cmd/afked/rsrc_windows_amd64.syso is stale: go run ./cmd/mksyso brand/icons/app/afked.ico cmd/afked/rsrc_windows_amd64.syso")
	}
	u16 := func(s string) []byte {
		var b bytes.Buffer
		for _, u := range utf16.Encode([]rune(s)) {
			b.WriteByte(byte(u))
			b.WriteByte(byte(u >> 8))
		}
		return b.Bytes()
	}
	for _, kv := range VersionStrings(ver) {
		if !bytes.Contains(got, u16(kv[0])) || !bytes.Contains(got, u16(kv[1])) {
			t.Fatalf("version detail %s missing", kv[0])
		}
	}
	if !bytes.Contains(got, []byte(`level="asInvoker"`)) || !strings.Contains(Manifest, "uiAccess=\"false\"") {
		t.Fatal("manifest must run as the signed-in user, never elevated")
	}
}
