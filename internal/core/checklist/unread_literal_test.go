package checklist_test

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// TestEveryResultWithNoListSaysWhetherOneWasRead: a front door tells a list
// never written from one not read by Result.Unread, whose zero value is the
// former. So every Result the sources build with FromNothing and a reason sets
// Unread, unless its reason is the never-written sentence. A literal with no
// reason is a stand-in for no read at all. This covers the answers no test can
// bring about, the session start's after a panic among them.
func TestEveryResultWithNoListSaysWhetherOneWasRead(t *testing.T) {
	fset := gotoken.NewFileSet()
	seen := map[string]int{}
	module, err := fsutil.ModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, top := range []string{filepath.Join(module, "internal"), filepath.Join(module, "cmd")} {
		err := filepath.WalkDir(top, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok || !isResultType(lit.Type, file.Name.Name) {
					return true
				}
				keys := map[string]ast.Expr{}
				for _, e := range lit.Elts {
					if kv, ok := e.(*ast.KeyValueExpr); ok {
						if key, ok := kv.Key.(*ast.Ident); ok {
							keys[key.Name] = kv.Value
						}
					}
				}
				if name(keys["Source"]) != "FromNothing" || keys["Reason"] == nil {
					return true
				}
				seen[file.Name.Name]++
				if name(keys["Unread"]) != "true" && text(keys["Reason"]) != neverWritten {
					t.Errorf("%s: a Result with no list and a reason does not set Unread", fset.Position(lit.Pos()))
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// The walk found nothing to judge where either package is not reached.
	if seen["checklist"] == 0 || seen["cli"] == 0 {
		t.Errorf("literals judged by package: %v", seen)
	}
}

// isResultType says typ names this package's Result, written in pkg.
func isResultType(typ ast.Expr, pkg string) bool {
	switch x := typ.(type) {
	case *ast.Ident:
		return pkg == "checklist" && x.Name == "Result"
	case *ast.SelectorExpr:
		return name(x.X) == "checklist" && x.Sel.Name == "Result"
	}
	return false
}

// name is the identifier e is, or the last part of the selector it is.
func name(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	}
	return ""
}

// text is the string literal e is, or "".
func text(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		return ""
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return ""
	}
	return s
}
