package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
	"testing"
)

// TestAutoRefreshOnlyTheGameYouAreIn (founder, 2026-12-11: "it should
// only auto refresh the one game you are in, never all the games at
// once"). Fetching happens in exactly three places, each for one game:
// the launch (the game that started), the in-play check (the running game)
// and refreshNow (the game the player opened or refreshed). Nothing loops
// over games to fetch them.
func TestAutoRefreshOnlyTheGameYouAreIn(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "app.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var callers []string
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		found := false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "refresh" {
					found = true
				}
			}
			return true
		})
		if found {
			callers = append(callers, fd.Name.Name)
		}
	}
	sort.Strings(callers)
	if got := strings.Join(callers, ","); got != "onStart,refreshNow,sessionRefresh" {
		t.Fatalf("games are fetched from %s; only the launch, the running game's check and the player's own refresh may fetch", got)
	}
}
