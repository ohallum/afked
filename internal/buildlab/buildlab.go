// Package buildlab is AFKed Build Lab (founder handoff "Build Lab",
// 2026-12-12; ADR-0023): interactive, local tools for experimenting with
// builds, loadouts and calculations, a universal My Builds library, and
// four ways to share an exact build (code, link, file, image). Pure Go, no
// I/O here: the app stores the library, the overlay draws the editor.
//
// Data integrity: tools only use permitted data or numbers the player
// enters. Nothing here invents talent trees, stats or recommendations.
package buildlab

import (
	"bytes"
	"compress/flate"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Schema: the build record version.
const Schema = 1

// Status of a build.
const (
	Incomplete   = "incomplete"
	Valid        = "valid"
	Incompatible = "incompatible"
)

// Source: attribution for a build that came from somewhere (a creator, a
// friend, a recommendation). Never implies endorsement or verified
// identity.
type Source struct {
	Kind      string `json:"kind"`              // creator | shared | recommended
	Creator   string `json:"creator,omitempty"` // as published
	URL       string `json:"url,omitempty"`     // original post (https only)
	Published string `json:"published,omitempty"`
	Patch     string `json:"patch,omitempty"`
	Purpose   string `json:"purpose,omitempty"` // leveling, raid, ranked…
}

// Build is one saved configuration.
type Build struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Game        string          `json:"game"`
	GameName    string          `json:"gameName,omitempty"`
	Edition     string          `json:"edition,omitempty"`
	Mode        string          `json:"mode,omitempty"`
	Tool        string          `json:"tool"`
	Schema      int             `json:"schema"`
	DataVersion string          `json:"dataVersion,omitempty"`
	Config      Config          `json:"config"`
	Tags        []string        `json:"tags,omitempty"`
	Notes       string          `json:"notes,omitempty"` // never shared
	Favorite    bool            `json:"favorite,omitempty"`
	Created     time.Time       `json:"created"`
	Updated     time.Time       `json:"updated"`
	Source      *Source         `json:"source,omitempty"`
	Status      string          `json:"status"`
	Prior       []Config        `json:"prior,omitempty"` // recoverable earlier versions (newest first, max 5)
	Imported    bool            `json:"imported,omitempty"`
	Customized  bool            `json:"customized,omitempty"`
	Extra       json.RawMessage `json:"extra,omitempty"`
}

// Config: a tool's configuration as named values (field id -> value).
// Lists use "slot.N" keys; tools define their own fields.
type Config map[string]string

// Clone copies a config.
func (c Config) Clone() Config {
	out := Config{}
	for k, v := range c {
		out[k] = v
	}
	return out
}

// Hash: the canonical identity of a configuration (sorted keys, trimmed
// values), used for XP idempotency and "same build" detection.
func (c Config) Hash(tool, game string) string {
	keys := make([]string, 0, len(c))
	for k, v := range c {
		if strings.TrimSpace(v) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s", tool, game)
	for _, k := range keys {
		fmt.Fprintf(h, "|%s=%s", k, strings.TrimSpace(c[k]))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// ---- Sharing ---------------------------------------------------------------

// Payload: exactly what a share carries. Personal notes, local paths,
// timestamps of edits and account data are never included.
type Payload struct {
	V       int      `json:"v"`
	Name    string   `json:"n"`
	Game    string   `json:"g"`
	Edition string   `json:"e,omitempty"`
	Mode    string   `json:"m,omitempty"`
	Tool    string   `json:"t"`
	Data    string   `json:"d,omitempty"` // data version
	Config  Config   `json:"c"`
	Tags    []string `json:"tg,omitempty"`
	Source  *Source  `json:"s,omitempty"`
}

// CodePrefix marks an AFKed build code (version 1).
const CodePrefix = "AFK1-"

// ShareBase: the static page that decodes a link in the browser.
const ShareBase = "https://afked.ai/build/#"

// Limits for untrusted input.
const (
	MaxCode      = 6000     // characters in a code or link fragment
	MaxInflated  = 64 << 10 // bytes after decompression
	MaxFieldLen  = 200      // characters per config value
	MaxFields    = 200      // config entries (a full talent build is ~100)
	MaxNameLen   = 60
	MaxFileBytes = 256 << 10 // .afkedbuild file
)

// PayloadOf: the shareable part of a build.
func PayloadOf(b Build) Payload {
	p := Payload{V: 1, Name: b.Name, Game: b.Game, Edition: b.Edition, Mode: b.Mode, Tool: b.Tool, Data: b.DataVersion, Config: b.Config.Clone(), Tags: b.Tags}
	if b.Source != nil {
		s := *b.Source
		p.Source = &s
	}
	return p
}

// Encode: a compact, versioned code (deflate + base64url).
func Encode(p Payload) (string, error) {
	j, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	w, _ := flate.NewWriter(&buf, flate.BestCompression)
	w.Write(j)
	w.Close()
	code := CodePrefix + base64.RawURLEncoding.EncodeToString(buf.Bytes())
	if len(code) > MaxCode {
		return "", errors.New("this build is too big for a code; share it as a file")
	}
	return code, nil
}

// Link: the self-contained share link (payload in the fragment, never
// sent to a server).
func Link(p Payload) (string, error) {
	c, err := Encode(p)
	if err != nil {
		return "", err
	}
	return ShareBase + c, nil
}

// Decode: a code, or a link containing one. Untrusted: size, inflation,
// schema, identifiers, lengths and URLs are all checked.
func Decode(s string) (Payload, error) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, CodePrefix); i >= 0 {
		s = s[i:]
		if j := strings.IndexAny(s, " \t\r\n\"'<>)"); j > 0 {
			s = s[:j] // a code pasted inside a message
		}
	}
	if !strings.HasPrefix(s, CodePrefix) {
		return Payload{}, errors.New("that isn't an AFKed build code")
	}
	if len(s) > MaxCode {
		return Payload{}, errors.New("code too long")
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s[len(CodePrefix):], "= \r\n\t"))
	if err != nil {
		return Payload{}, errors.New("the code is damaged (copy it again)")
	}
	r := flate.NewReader(bytes.NewReader(raw))
	j, err := io.ReadAll(io.LimitReader(r, MaxInflated+1))
	if err != nil {
		return Payload{}, errors.New("the code is damaged (copy it again)")
	}
	if len(j) > MaxInflated {
		return Payload{}, errors.New("code too large")
	}
	var p Payload
	if err := json.Unmarshal(j, &p); err != nil {
		return Payload{}, errors.New("the code is damaged (copy it again)")
	}
	return p, Check(p)
}

// Check validates an untrusted payload.
func Check(p Payload) error {
	if p.V != 1 {
		return fmt.Errorf("made with a newer AFKed (build format %d); update AFKed to open it", p.V)
	}
	if !idOK(p.Game) || !idOK(p.Tool) {
		return errors.New("unknown game or tool in this build")
	}
	if _, ok := Tools[p.Tool]; !ok {
		return fmt.Errorf("this AFKed doesn't have the %q tool yet", p.Tool)
	}
	if utf8.RuneCountInString(p.Name) > MaxNameLen {
		return errors.New("build name too long")
	}
	if len(p.Config) > MaxFields {
		return errors.New("too many fields")
	}
	for k, v := range p.Config {
		if !keyOK(k) || utf8.RuneCountInString(v) > MaxFieldLen || strings.ContainsAny(v, "\x00\x1b") {
			return errors.New("a field in this build isn't valid")
		}
	}
	if len(p.Tags) > 8 {
		return errors.New("too many tags")
	}
	if s := p.Source; s != nil {
		if s.URL != "" && !strings.HasPrefix(s.URL, "https://") {
			return errors.New("the build's source link isn't https")
		}
		if len(s.Creator) > 60 || len(s.URL) > 300 || len(s.Purpose) > 40 || len(s.Patch) > 30 || len(s.Published) > 30 {
			return errors.New("the build's source details are too long")
		}
	}
	return nil
}

// keyOK: a config key. Like an ID, plus inner spaces: CoD's slots are
// "gs.Rear Grip" and "gs.Fire Mods" (audit 2026-12-14 v0.81.1 P0-1: a
// build with a rear grip was refused on import).
func keyOK(s string) bool {
	return s == strings.TrimSpace(s) && !strings.Contains(s, "  ") && idOK(strings.ReplaceAll(s, " ", "_"))
}

func idOK(s string) bool {
	if s == "" || len(s) > 80 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.@:", r)) {
			return false
		}
	}
	return true
}

// FileOf: a portable .afkedbuild file (documented JSON; schema below).
func FileOf(b Build) ([]byte, error) {
	f := struct {
		Format  string  `json:"format"` // "afkedbuild"
		Version int     `json:"version"`
		Build   Payload `json:"build"`
	}{"afkedbuild", 1, PayloadOf(b)}
	return json.MarshalIndent(f, "", "  ")
}

// ReadFile: an untrusted .afkedbuild file.
func ReadFile(data []byte) (Payload, error) {
	if len(data) > MaxFileBytes {
		return Payload{}, errors.New("file too large")
	}
	var f struct {
		Format  string  `json:"format"`
		Version int     `json:"version"`
		Build   Payload `json:"build"`
	}
	if err := json.Unmarshal(data, &f); err != nil || f.Format != "afkedbuild" {
		return Payload{}, errors.New("that isn't an AFKed build file")
	}
	if f.Version != 1 {
		return Payload{}, fmt.Errorf("made with a newer AFKed (file version %d)", f.Version)
	}
	return f.Build, Check(f.Build)
}

// ---- Library -----------------------------------------------------------------

// Library: every saved build, across every game.
type Library struct {
	Version int     `json:"version"`
	Builds  []Build `json:"builds"`
	// Tools used per game (first use pays XP once).
	Used map[string]bool `json:"used,omitempty"`
}

// NewID: a stable local ID.
func NewID(now time.Time, salt string) string {
	var r [8]byte
	_, _ = rand.Read(r[:])
	h := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%x", now.UnixNano(), salt, r)))
	return "b" + hex.EncodeToString(h[:6])
}

// Find a build by ID.
func (l *Library) Find(id string) (int, *Build) {
	for i := range l.Builds {
		if l.Builds[i].ID == id {
			return i, &l.Builds[i]
		}
	}
	return -1, nil
}

// Save inserts or updates a build; an update keeps the previous
// configuration as a recoverable version.
func (l *Library) Save(b Build, now time.Time) Build {
	t, ok := Tools[b.Tool]
	if ok {
		b.Status, _ = t.Validate(b.Game, b.Config)
		b.DataVersion = t.DataVersion
	}
	b.Schema = Schema
	b.Updated = now
	b.Config = b.Config.Clone() // the library owns its copy
	if _, old := l.Find(b.ID); old != nil {
		if old.Config.Hash(old.Tool, old.Game) != b.Config.Hash(b.Tool, b.Game) {
			b.Prior = append([]Config{old.Config.Clone()}, old.Prior...)
			if len(b.Prior) > 5 {
				b.Prior = b.Prior[:5]
			}
			if old.Imported {
				b.Customized = true
			}
		}
		b.Created = old.Created
		*old = b
		b.Config = b.Config.Clone()
		return b
	}
	if b.ID == "" {
		b.ID = NewID(now, b.Name+b.Game)
	}
	if b.Created.IsZero() {
		b.Created = now
	}
	l.Builds = append([]Build{b}, l.Builds...)
	b.Config = b.Config.Clone()
	return b
}

// Duplicate a build as a new personal copy.
func (l *Library) Duplicate(id string, now time.Time) (Build, bool) {
	_, b := l.Find(id)
	if b == nil {
		return Build{}, false
	}
	c := *b
	c.ID = NewID(now, b.ID)
	c.Name = trimName(b.Name + " (copy)")
	c.Created, c.Prior, c.Favorite = now, nil, false
	return l.Save(c, now), true
}

// Delete a build (the caller confirms first).
func (l *Library) Delete(id string) bool {
	i, b := l.Find(id)
	if b == nil {
		return false
	}
	l.Builds = append(l.Builds[:i], l.Builds[i+1:]...)
	return true
}

// Import a shared payload as a NEW build (never overwrites a saved one).
func (l *Library) Import(p Payload, gameName string, now time.Time) (Build, error) {
	if err := Check(p); err != nil {
		return Build{}, err
	}
	b := Build{Name: trimName(p.Name), Game: p.Game, GameName: gameName, Edition: p.Edition, Mode: p.Mode, Tool: p.Tool, Config: p.Config.Clone(), Tags: p.Tags, Source: p.Source, Imported: true}
	if b.Name == "" {
		b.Name = "Shared build"
	}
	b.Name = l.freeName(b.Name) // never two builds with one name (audit 2026-12-14 P2)
	if b.Source == nil {
		b.Source = &Source{Kind: "shared"}
	}
	if t := Tools[p.Tool]; t != nil && p.Data != "" && p.Data != t.DataVersion {
		b.Tags = append(b.Tags, "data "+p.Data)
	}
	return l.Save(b, now), nil
}

// freeName: name, or "name (imported)", "name (imported 2)"… when taken.
func (l *Library) freeName(name string) string {
	taken := map[string]bool{}
	for _, b := range l.Builds {
		taken[strings.ToLower(b.Name)] = true
	}
	if !taken[strings.ToLower(name)] {
		return name
	}
	if r := []rune(name); len(r) > MaxNameLen-16 {
		name = string(r[:MaxNameLen-16]) // room for the suffix
	}
	for i := 1; ; i++ {
		n := name + " (imported)"
		if i > 1 {
			n = fmt.Sprintf("%s (imported %d)", name, i)
		}
		if !taken[strings.ToLower(n)] {
			return n
		}
	}
}

func trimName(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > MaxNameLen {
		r = r[:MaxNameLen]
	}
	return string(r)
}

// Filter: search text over name, game, tool and tags; game "" = all.
func (l *Library) Filter(q, game string, favOnly bool) []Build {
	q = strings.ToLower(strings.TrimSpace(q))
	var out []Build
	for _, b := range l.Builds {
		if game != "" && b.Game != game {
			continue
		}
		if favOnly && !b.Favorite {
			continue
		}
		if q != "" {
			hay := strings.ToLower(b.Name + " " + b.GameName + " " + b.Tool + " " + strings.Join(b.Tags, " ") + " " + b.Mode)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, b)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Favorite != out[j].Favorite {
			return out[i].Favorite
		}
		return out[i].Updated.After(out[j].Updated)
	})
	return out
}

// Diff: one difference between two builds.
type Diff struct {
	Field, Label, A, B string
}

// Compare two builds field by field (same tool), plus computed results.
func Compare(a, b Build) []Diff {
	var out []Diff
	t := Tools[a.Tool]
	if t == nil || a.Tool != b.Tool {
		return []Diff{{Field: "tool", Label: "Tool", A: a.Tool, B: b.Tool}}
	}
	for _, f := range t.Fields(a.Game, a.Config) {
		va, vb := a.Config[f.ID], b.Config[f.ID]
		if strings.TrimSpace(va) != strings.TrimSpace(vb) {
			out = append(out, Diff{Field: f.ID, Label: f.Label, A: show(va), B: show(vb)})
		}
	}
	if a.Tool == ForeverTalentToolID {
		// WoW Forever builds differ in their talents, not only their class
		// and points (audit 2026-12-14 P2: compare showed Class/Points only).
		if d := Classic(); d != nil {
			na, nb := d.TalentNames(ReadCAlloc(a.Config)), d.TalentNames(ReadCAlloc(b.Config))
			onlyA, onlyB := minus(na, nb), minus(nb, na)
			if len(onlyA)+len(onlyB) > 0 {
				out = append(out, Diff{Field: "talents", Label: "Different talents", A: show(strings.Join(onlyA, ", ")), B: show(strings.Join(onlyB, ", "))})
			}
		}
	}
	if a.Tool == RetailToolID {
		if d := Retail(); d != nil {
			na, nb := d.TalentNames(ReadAlloc(a.Config)), d.TalentNames(ReadAlloc(b.Config))
			onlyA, onlyB := minus(na, nb), minus(nb, na)
			if len(onlyA)+len(onlyB) > 0 {
				out = append(out, Diff{Field: "talents", Label: "Different talents", A: show(strings.Join(onlyA, ", ")), B: show(strings.Join(onlyB, ", "))})
			}
		}
	}
	ra, rb := t.Results(a.Game, a.Config), t.Results(b.Game, b.Config)
	for i := range ra {
		if i < len(rb) && ra[i].Value != rb[i].Value {
			out = append(out, Diff{Field: "result:" + ra[i].Label, Label: ra[i].Label, A: ra[i].Value, B: rb[i].Value})
		}
	}
	return out
}

func show(v string) string {
	if strings.TrimSpace(v) == "" {
		return "—"
	}
	return v
}

// minus: items of a not in b.
func minus(a, b []string) []string {
	in := map[string]bool{}
	for _, x := range b {
		in[x] = true
	}
	var out []string
	for _, x := range a {
		if !in[x] {
			out = append(out, x)
		}
	}
	return out
}
