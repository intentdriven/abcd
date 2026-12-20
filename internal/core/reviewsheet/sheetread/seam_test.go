package sheetread

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestTheReaderReachesTheForgeOnlyThroughTheLandingsPackage holds CI runs and
// merge times to one door: this package starts no process and opens no
// connection of its own, and calls none of the forge client's runners; the
// forge call it holds is the type the landings reads take.
func TestTheReaderReachesTheForgeOnlyThroughTheLandingsPackage(t *testing.T) {
	banned := map[string]bool{"os/exec": true, "net/http": true, "net": true}
	runners := map[string]bool{"GH": true, "GHContext": true, "GHAnswer": true, "GHAnswerContext": true}
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	reads := 0
	for _, pkg := range pkgs {
		for name, file := range pkg.Files {
			for _, imp := range file.Imports {
				if banned[strings.Trim(imp.Path.Value, `"`)] {
					t.Errorf("%s imports %s", name, imp.Path.Value)
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "landings" && (sel.Sel.Name == "ReadCIRuns" || sel.Sel.Name == "ReadPullRequests") {
						reads++
					}
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "landing" && runners[sel.Sel.Name] {
						t.Errorf("%s calls landing.%s: the forge is reached through the landings reads alone", name, sel.Sel.Name)
					}
				}
				return true
			})
		}
	}
	if reads < 3 {
		t.Fatalf("found %d calls of the landings reads; the walk found too few", reads)
	}
}
