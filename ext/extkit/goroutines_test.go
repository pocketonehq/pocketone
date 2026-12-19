package extkit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoBareGoroutines checks every go statement in ext/ (tests aside) is guarded against panics. On a multisite host
// every instance shares one process, and a panic nothing recovers on its own goroutine ends the process: Go has no
// handler above the goroutine. So a goroutine starts with extkit.Go (per-app work), routine.FireAndForget (the rest),
// or a go func() whose first statement defers a recover (extkit.Recover, or a func that calls recover()).
func TestNoBareGoroutines(t *testing.T) {
	root := ".."
	fset := token.NewFileSet()
	var bad []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || n == "testdata" || (strings.HasPrefix(n, ".") && path != root) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			g, ok := n.(*ast.GoStmt)
			if !ok {
				return true
			}
			if !guarded(g) {
				bad = append(bad, fset.Position(g.Pos()).String())
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bad {
		t.Errorf("%s: unguarded goroutine: use extkit.Go, routine.FireAndForget, or defer a recover first", b)
	}
}

// guarded: go func() { defer <recover>; ... }().
func guarded(g *ast.GoStmt) bool {
	lit, ok := g.Call.Fun.(*ast.FuncLit)
	if !ok || len(lit.Body.List) == 0 {
		return false
	}
	for _, st := range lit.Body.List {
		d, ok := st.(*ast.DeferStmt)
		if !ok {
			return false // the recover must come before any other statement (other defers may come first)
		}
		if recovers(d.Call) {
			return true
		}
	}
	return false
}

func recovers(call *ast.CallExpr) bool {
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr: // extkit.Recover(...)
		return fn.Sel.Name == "Recover"
	case *ast.Ident: // Recover(...) inside extkit
		return fn.Name == "Recover"
	case *ast.FuncLit:
		found := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "recover" {
					found = true
				}
			}
			return !found
		})
		return found
	}
	return false
}
