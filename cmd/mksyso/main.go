// mksyso writes a COFF resource object (.syso) embedding the AFKed icon so
// AFKed.exe shows the brand icon in Explorer, the taskbar and Settings › Apps.
// The Go linker picks up *_windows_amd64.syso files in the main package.
//
//	go run ./cmd/mksyso brand/icons/app/afked.ico cmd/afked/rsrc_windows_amd64.syso
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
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

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: mksyso <icon.ico> <out.syso>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	icons, err := readICO(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[2], build(icons), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func le(w *bytes.Buffer, v ...any) {
	for _, x := range v {
		binary.Write(w, binary.LittleEndian, x)
	}
}

// build lays out the .rsrc section:
//
//	root dir → {RT_ICON(3), RT_GROUP_ICON(14)}
//	RT_ICON dir → id 1..n → lang dir → data entry
//	RT_GROUP_ICON dir → id 1 → lang dir → data entry
//	data entries, then the icon images and the group directory.
//
// Data entries hold RVAs, so each gets an IMAGE_REL_AMD64_ADDR32NB
// relocation against the section symbol.
func build(icons []icoEntry) []byte {
	const lang = 0x0409
	n := len(icons)
	dir := func(ids int) int { return 16 + 8*ids }
	// Offsets within the section.
	rootOff := 0
	iconTypeOff := rootOff + dir(2)
	groupTypeOff := iconTypeOff + dir(n)
	iconLangOff := groupTypeOff + dir(1) // n lang dirs, one entry each
	groupLangOff := iconLangOff + n*dir(1)
	dataEntOff := groupLangOff + dir(1) // n+1 data entries
	dataOff := dataEntOff + 16*(n+1)

	var sec bytes.Buffer
	hdr := func(ids int) { le(&sec, uint32(0), uint32(0), uint16(0), uint16(0), uint16(0), uint16(ids)) }
	const sub = 0x80000000
	// Root.
	hdr(2)
	le(&sec, uint32(3), uint32(sub|iconTypeOff), uint32(14), uint32(sub|groupTypeOff))
	// RT_ICON ids.
	hdr(n)
	for i := 0; i < n; i++ {
		le(&sec, uint32(i+1), uint32(sub|(iconLangOff+i*dir(1))))
	}
	// RT_GROUP_ICON id 1.
	hdr(1)
	le(&sec, uint32(1), uint32(sub|groupLangOff))
	// Language dirs.
	for i := 0; i < n; i++ {
		hdr(1)
		le(&sec, uint32(lang), uint32(dataEntOff+16*i))
	}
	hdr(1)
	le(&sec, uint32(lang), uint32(dataEntOff+16*n))

	// Payloads (8-byte aligned).
	var payload bytes.Buffer
	var offs, sizes []int
	align := func() {
		for (dataOff+payload.Len())%8 != 0 {
			payload.WriteByte(0)
		}
	}
	for _, ic := range icons {
		align()
		offs = append(offs, dataOff+payload.Len())
		sizes = append(sizes, len(ic.data))
		payload.Write(ic.data)
	}
	align()
	var grp bytes.Buffer
	le(&grp, uint16(0), uint16(1), uint16(n))
	for i, ic := range icons {
		le(&grp, ic.w, ic.h, ic.colors, ic.reserved, ic.planes, ic.bits, uint32(len(ic.data)), uint16(i+1))
	}
	offs = append(offs, dataOff+payload.Len())
	sizes = append(sizes, grp.Len())
	payload.Write(grp.Bytes())

	// Data entries (OffsetToData is relocated to an RVA).
	for i := range offs {
		le(&sec, uint32(offs[i]), uint32(sizes[i]), uint32(0), uint32(0))
	}
	if sec.Len() != dataOff {
		panic(fmt.Sprintf("layout mismatch: %d != %d", sec.Len(), dataOff))
	}
	sec.Write(payload.Bytes())

	// COFF object: header, one section, raw data, relocations, symbols, strings.
	nrel := n + 1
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
