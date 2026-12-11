// mksyso writes a COFF resource object (.syso) for AFKed.exe: the brand
// icon (Explorer, taskbar, Settings › Apps), the version details Windows
// shows in Properties › Details (publisher, description, version), and an
// application manifest (runs as the signed-in user; never asks for admin).
// Unsigned programs without version details or a manifest look anonymous
// to antivirus heuristics (founder, 2026-12-11: a firewall flagged AFKed).
// The Go linker picks up *_windows_amd64.syso files in the main package.
//
//	go run ./cmd/mksyso brand/icons/app/afked.ico cmd/afked/rsrc_windows_amd64.syso
//
// The version comes from cmd/afked/main_windows.go (const version), so the
// file is reproducible from the repo; the release gate checks it's current.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"unicode/utf16"
)

type icoEntry struct {
	w, h, colors, reserved uint8
	planes, bits           uint16
	data                   []byte
}

func readICO(b []byte) ([]icoEntry, error) {
	if len(b) < 6 || binary.LittleEndian.Uint16(b[2:]) != 1 {
		return nil, fmt.Errorf("not an .ico")
	}
	n := int(binary.LittleEndian.Uint16(b[4:]))
	var out []icoEntry
	for i := 0; i < n; i++ {
		d := b[6+16*i:]
		size := binary.LittleEndian.Uint32(d[8:])
		off := binary.LittleEndian.Uint32(d[12:])
		if int(off+size) > len(b) {
			return nil, fmt.Errorf("entry %d out of range", i)
		}
		out = append(out, icoEntry{d[0], d[1], d[2], d[3], binary.LittleEndian.Uint16(d[4:]), binary.LittleEndian.Uint16(d[6:]), b[off : off+size]})
	}
	return out, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: mksyso <icon.ico> <out.syso>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail(err)
	}
	icons, err := readICO(raw)
	if err != nil {
		fail(err)
	}
	src, err := os.ReadFile("cmd/afked/main_windows.go")
	if err != nil {
		fail(err)
	}
	ver, err := appVersion(string(src))
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(os.Args[2], Build(icons, ver), 0o644); err != nil {
		fail(err)
	}
}

var reVersion = regexp.MustCompile(`(?m)^\s*version\s*=\s*"(\d+)\.(\d+)\.(\d+)`)

// appVersion: AFKed's version from main_windows.go ("0.61.1-dev" → 0.61.1.0).
func appVersion(src string) ([4]uint16, error) {
	m := reVersion.FindStringSubmatch(src)
	if m == nil {
		return [4]uint16{}, fmt.Errorf("no version constant in cmd/afked/main_windows.go")
	}
	var v [4]uint16
	for i := 0; i < 3; i++ {
		n, _ := strconv.Atoi(m[i+1])
		v[i] = uint16(n)
	}
	return v, nil
}

// Resource types.
const (
	rtIcon      = 3
	rtGroupIcon = 14
	rtVersion   = 16
	rtManifest  = 24
)

type resource struct {
	typ, id uint32
	data    []byte
}

// Manifest: run as the signed-in user (no elevation, no installer
// detection). Nothing else: DPI and the rest stay as the code sets them.
const Manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="AFKed.AFKed" version="1.0.0.0" processorArchitecture="amd64"/>
  <description>AFKed: catch up on your games before you play</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
</assembly>
`

// Build: the .syso for these icons and version.
func Build(icons []icoEntry, ver [4]uint16) []byte {
	var res []resource
	for i, ic := range icons {
		res = append(res, resource{rtIcon, uint32(i + 1), ic.data})
	}
	var grp bytes.Buffer
	le(&grp, uint16(0), uint16(1), uint16(len(icons)))
	for i, ic := range icons {
		le(&grp, ic.w, ic.h, ic.colors, ic.reserved, ic.planes, ic.bits, uint32(len(ic.data)), uint16(i+1))
	}
	res = append(res, resource{rtGroupIcon, 1, grp.Bytes()})
	res = append(res, resource{rtVersion, 1, VersionInfo(ver)})
	res = append(res, resource{rtManifest, 1, []byte(Manifest)})
	return coff(res)
}

// VersionStrings: what Windows shows in Properties › Details.
func VersionStrings(ver [4]uint16) [][2]string {
	v := fmt.Sprintf("%d.%d.%d", ver[0], ver[1], ver[2])
	return [][2]string{
		{"CompanyName", "AFKed"},
		{"FileDescription", "AFKed - game briefings while you were AFK"},
		{"FileVersion", v},
		{"InternalName", "AFKed"},
		{"LegalCopyright", "Copyright (c) AFKed. All rights reserved."},
		{"OriginalFilename", "AFKed.exe"},
		{"ProductName", "AFKed"},
		{"ProductVersion", v},
	}
}

// VersionInfo builds a VS_VERSIONINFO block (US English, Unicode).
func VersionInfo(ver [4]uint16) []byte {
	pad := func(b *bytes.Buffer) {
		for b.Len()%4 != 0 {
			b.WriteByte(0)
		}
	}
	wstr := func(b *bytes.Buffer, s string) {
		for _, u := range utf16.Encode([]rune(s)) {
			le(b, u)
		}
		le(b, uint16(0))
	}
	// node writes one block: wLength, wValueLength, wType, szKey, padding,
	// value, padding, children. valueLen is in the unit Windows expects
	// (words for text, bytes for binary).
	var node func(key string, value []byte, valueLen uint16, text bool, children ...[]byte) []byte
	node = func(key string, value []byte, valueLen uint16, text bool, children ...[]byte) []byte {
		var b bytes.Buffer
		le(&b, uint16(0), valueLen, map[bool]uint16{true: 1, false: 0}[text])
		wstr(&b, key)
		pad(&b)
		b.Write(value)
		for _, c := range children {
			pad(&b)
			b.Write(c)
		}
		out := b.Bytes()
		binary.LittleEndian.PutUint16(out, uint16(len(out)))
		return out
	}
	var strs [][]byte
	for _, kv := range VersionStrings(ver) {
		var v bytes.Buffer
		wstr(&v, kv[1])
		strs = append(strs, node(kv[0], v.Bytes(), uint16(len(utf16.Encode([]rune(kv[1])))+1), true))
	}
	table := node("040904B0", nil, 0, true, strs...)
	sfi := node("StringFileInfo", nil, 0, true, table)
	var tr bytes.Buffer
	le(&tr, uint16(0x0409), uint16(0x04B0))
	vfi := node("VarFileInfo", nil, 0, true, node("Translation", tr.Bytes(), 4, false))
	var fixed bytes.Buffer
	ms := uint32(ver[0])<<16 | uint32(ver[1])
	ls := uint32(ver[2])<<16 | uint32(ver[3])
	le(&fixed, uint32(0xFEEF04BD), uint32(0x00010000), ms, ls, ms, ls,
		uint32(0x3F), uint32(0), // flags mask, flags
		uint32(0x00040004), // VOS_NT_WINDOWS32
		uint32(1),          // VFT_APP
		uint32(0), uint32(0), uint32(0))
	return node("VS_VERSION_INFO", fixed.Bytes(), uint16(fixed.Len()), false, sfi, vfi)
}

func le(w *bytes.Buffer, v ...any) {
	for _, x := range v {
		binary.Write(w, binary.LittleEndian, x)
	}
}

// coff lays out the .rsrc section as a three-level directory (type → id →
// language), entries sorted by id as Windows requires, then the data
// entries and the payloads. Data entries hold RVAs, so each gets an
// IMAGE_REL_AMD64_ADDR32NB relocation against the section symbol.
func coff(res []resource) []byte {
	const lang = 0x0409
	const sub = 0x80000000
	sort.SliceStable(res, func(i, j int) bool {
		if res[i].typ != res[j].typ {
			return res[i].typ < res[j].typ
		}
		return res[i].id < res[j].id
	})
	var types []uint32
	byType := map[uint32][]int{}
	for i, r := range res {
		if len(byType[r.typ]) == 0 {
			types = append(types, r.typ)
		}
		byType[r.typ] = append(byType[r.typ], i)
	}
	dir := func(ids int) int { return 16 + 8*ids }
	// Offsets: root, then each type's id dir, then one lang dir per
	// resource, then data entries, then payloads.
	off := dir(len(types))
	typeOff := map[uint32]int{}
	for _, t := range types {
		typeOff[t] = off
		off += dir(len(byType[t]))
	}
	langOff := make([]int, len(res))
	for i := range res {
		langOff[i] = off
		off += dir(1)
	}
	dataEntOff := off
	dataOff := dataEntOff + 16*len(res)

	var sec bytes.Buffer
	hdr := func(ids int) { le(&sec, uint32(0), uint32(0), uint16(0), uint16(0), uint16(0), uint16(ids)) }
	hdr(len(types))
	for _, t := range types {
		le(&sec, t, uint32(sub|typeOff[t]))
	}
	for _, t := range types {
		hdr(len(byType[t]))
		for _, i := range byType[t] {
			le(&sec, res[i].id, uint32(sub|langOff[i]))
		}
	}
	for i := range res {
		hdr(1)
		le(&sec, uint32(lang), uint32(dataEntOff+16*i))
	}
	var payload bytes.Buffer
	offs := make([]int, len(res))
	for i, r := range res {
		for (dataOff+payload.Len())%8 != 0 {
			payload.WriteByte(0)
		}
		offs[i] = dataOff + payload.Len()
		payload.Write(r.data)
	}
	for i, r := range res {
		le(&sec, uint32(offs[i]), uint32(len(r.data)), uint32(0), uint32(0))
	}
	if sec.Len() != dataOff {
		panic(fmt.Sprintf("layout mismatch: %d != %d", sec.Len(), dataOff))
	}
	sec.Write(payload.Bytes())

	nrel := len(res)
	rawOff := 20 + 40
	relOff := rawOff + sec.Len()
	symOff := relOff + 10*nrel
	var f bytes.Buffer
	le(&f, uint16(0x8664), uint16(1), uint32(0), uint32(symOff), uint32(1), uint16(0), uint16(0))
	name := [8]byte{'.', 'r', 's', 'r', 'c'}
	le(&f, name, uint32(0), uint32(0), uint32(sec.Len()), uint32(rawOff), uint32(relOff), uint32(0), uint16(nrel), uint16(0), uint32(0x40000040))
	f.Write(sec.Bytes())
	for i := 0; i < nrel; i++ {
		le(&f, uint32(dataEntOff+16*i), uint32(0), uint16(3)) // ADDR32NB vs symbol 0
	}
	le(&f, name, uint32(0), int16(1), uint16(0), uint8(3), uint8(0)) // .rsrc section symbol
	le(&f, uint32(4))                                                // empty string table
	return f.Bytes()
}
