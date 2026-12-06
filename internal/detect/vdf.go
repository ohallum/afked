package detect

import (
	"errors"
	"strings"
)

// KV is a node in a Valve KeyValues (VDF) text document. A node is either a
// string value (Value) or an object (Children); keys are kept lower-cased for
// case-insensitive lookup, matching how Steam itself treats them.
type KV struct {
	Value    string
	Children map[string]*KV
	Order    []string // child keys in file order
}

// Get walks a path of keys (case-insensitive) and returns the node or nil.
func (k *KV) Get(path ...string) *KV {
	cur := k
	for _, p := range path {
		if cur == nil || cur.Children == nil {
			return nil
		}
		cur = cur.Children[strings.ToLower(p)]
	}
	return cur
}

// Str returns the string value at path, or "".
func (k *KV) Str(path ...string) string {
	if n := k.Get(path...); n != nil {
		return n.Value
	}
	return ""
}

// ParseVDF parses Valve's text KeyValues format (libraryfolders.vdf, *.acf).
// It is deliberately forgiving: comments, conditionals ([$WIN32]) and
// unquoted tokens are tolerated, since these files are written by Steam and
// we only read them.
func ParseVDF(src string) (*KV, error) {
	toks, err := tokenize(src)
	if err != nil {
		return nil, err
	}
	root := &KV{Children: map[string]*KV{}}
	stack := []*KV{root}
	var pendingKey *string
	for _, t := range toks {
		top := stack[len(stack)-1]
		switch {
		case t.kind == tokOpen:
			if pendingKey == nil {
				return nil, errors.New("vdf: '{' without key")
			}
			n := &KV{Children: map[string]*KV{}}
			addChild(top, *pendingKey, n)
			stack = append(stack, n)
			pendingKey = nil
		case t.kind == tokClose:
			if len(stack) == 1 {
				return nil, errors.New("vdf: unbalanced '}'")
			}
			stack = stack[:len(stack)-1]
			pendingKey = nil
		case t.kind == tokCond:
			// platform conditional like [$WIN32]; ignore
		default:
			if pendingKey == nil {
				s := t.text
				pendingKey = &s
			} else {
				addChild(top, *pendingKey, &KV{Value: t.text})
				pendingKey = nil
			}
		}
	}
	return root, nil
}

func addChild(parent *KV, key string, n *KV) {
	lk := strings.ToLower(key)
	if _, exists := parent.Children[lk]; !exists {
		parent.Order = append(parent.Order, lk)
	}
	parent.Children[lk] = n
}

type tokKind int

const (
	tokStr tokKind = iota
	tokOpen
	tokClose
	tokCond
)

type token struct {
	kind tokKind
	text string
}

func tokenize(s string) ([]token, error) {
	var out []token
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '{':
			out = append(out, token{kind: tokOpen})
			i++
		case c == '}':
			out = append(out, token{kind: tokClose})
			i++
		case c == '[':
			j := strings.IndexByte(s[i:], ']')
			if j < 0 {
				return nil, errors.New("vdf: unterminated conditional")
			}
			out = append(out, token{kind: tokCond})
			i += j + 1
		case c == '"':
			i++
			var b strings.Builder
			closed := false
			for i < len(s) {
				ch := s[i]
				if ch == '\\' && i+1 < len(s) {
					switch s[i+1] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					default:
						b.WriteByte(s[i+1])
					}
					i += 2
					continue
				}
				if ch == '"' {
					i++
					closed = true
					break
				}
				b.WriteByte(ch)
				i++
			}
			if !closed {
				return nil, errors.New("vdf: unterminated string")
			}
			out = append(out, token{kind: tokStr, text: b.String()})
		default:
			j := i
			for j < len(s) && !strings.ContainsRune(" \t\r\n{}\"", rune(s[j])) {
				j++
			}
			out = append(out, token{kind: tokStr, text: s[i:j]})
			i = j
		}
	}
	return out, nil
}
