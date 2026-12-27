package checklist_test

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// changesAName is the functions that can create, replace, move or remove what a
// name holds, by the name a file would call them under.
func changesAName(name string) bool {
	switch name {
	case "Rename", "Remove", "RemoveAll", "Link", "Symlink", "Mkdir", "MkdirAll", "MkdirTemp",
		"Create", "CreateTemp", "CreateExclusive", "CreateExclusiveIn", "OpenFile", "WriteFile",
		"Truncate", "Chmod", "Chown", "Lchown", "Chtimes", "linkIn":
		return true
	}
	return strings.HasPrefix(name, "WriteFileAtomic")
}

// pastTheGate is where the package may name one of those outside gate.go, by
// file and declaration, and why. The lock file is made by the lock itself.
var pastTheGate = map[string]string{
	"store.go removeTorn":      "clears temporary files abcd left",
	"store.go openKept":        "opens a file to read it",
	"tracked.go probeSameName": "asks the volume how it compares names, with files of its own",
}

// TestEveryChangeOfANameGoesThroughTheGate fails where a source file here
// renames, removes or creates on its own: those go through gate.go, whose
// operations each take the content or the file the caller counts on.
func TestEveryChangeOfANameGoesThroughTheGate(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	fset := gotoken.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || file == "gate.go" {
			continue
		}
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			where := file + " " + declName(decl)
			ast.Inspect(decl, func(n ast.Node) bool {
				var name string
				switch n := n.(type) {
				case *ast.SelectorExpr:
					name = n.Sel.Name
				case *ast.CallExpr:
					if id, ok := n.Fun.(*ast.Ident); ok {
						name = id.Name
					}
				}
				switch {
				case !changesAName(name):
				case pastTheGate[where] != "":
					used[where] = true
				default:
					t.Errorf("%s: %s is named outside gate.go; a change of a name passes the gate",
						fset.Position(n.Pos()), name)
				}
				return true
			})
		}
	}
	for _, where := range slices.Sorted(maps.Keys(pastTheGate)) {
		if !used[where] {
			t.Errorf("%s (%s) no longer changes a name: take it off the list", where, pastTheGate[where])
		}
	}
}

// declName is what a top declaration is called: a function's name, or the
// first name a var, const or type gives.
func declName(decl ast.Decl) string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return d.Name.Name
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.ValueSpec:
				return s.Names[0].Name
			case *ast.TypeSpec:
				return s.Name.Name
			}
		}
	}
	return ""
}
