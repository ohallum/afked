package winapi

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// B136: every Go pointer handed to Windows is converted inside the call
// (proc.Call(uintptr(unsafe.Pointer(&x)))). Only there does Go move the
// value to the heap and keep it alive until the call returns; converted
// anywhere else (a helper, a variable) it can stay on a stack that a
// callback moves, or be collected mid-call. Checked in every package that
// calls Windows.
func TestPointersConvertedInsideTheCall(t *testing.T) {
	var files []string
	for _, dir := range []string{".", "../overlay", "../tray", "../../cmd/afked"} {
		fs, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		files = append(files, fs...)
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			defer func() { stack = append(stack, n) }()
			ce, ok := n.(*ast.CallExpr)
			if !ok || !isUintptrOfPointer(ce) {
				return true
			}
			parent, _ := stack[len(stack)-1].(*ast.CallExpr)
			if parent != nil && isSyscallCall(parent) {
				return true
			}
			// Allowed: a map key (the provider registry keeps the value).
			src := fset.Position(ce.Pos())
			if _, isIdx := stack[len(stack)-1].(*ast.IndexExpr); isIdx {
				return true
			}
			if as, ok := stack[len(stack)-1].(*ast.AssignStmt); ok && len(as.Lhs) == 1 {
				if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name == "this" {
					return true // SelfTestName: the receiver stays referenced
				}
			}
			t.Errorf("%s: pointer converted outside a Windows call", src)
			return true
		})
	}
}

func isUintptrOfPointer(ce *ast.CallExpr) bool {
	id, ok := ce.Fun.(*ast.Ident)
	if !ok || id.Name != "uintptr" || len(ce.Args) != 1 {
		return false
	}
	in, ok := ce.Args[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := in.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Pointer"
}

func isSyscallCall(ce *ast.CallExpr) bool {
	sel, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	switch sel.Sel.Name {
	case "Call", "SyscallN", "Syscall", "Syscall6", "Syscall9", "Syscall12", "Syscall15":
		return true
	}
	return false
}
