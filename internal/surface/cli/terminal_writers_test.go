package cli

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// terminalWritersBaseline holds the writers that already print a termsafe
// value straight to a stream, keyed by file and enclosing function with how
// many such calls each makes. It only shrinks.
const terminalWritersBaseline = "testdata/terminal-writers-baseline.txt"

// terminalWritersAllowed are the functions whose termsafe values go to a
// stream that is not drawn on a terminal (JSON, a file), each with its
// reason. None does today.
var terminalWritersAllowed = map[string]string{}

// terminalWritersEnforced reports whether key, "file.go func", is one of the
// writers that carry or point to the summary's promise that only its Run
// line opens with the Run word: every summary file, the record view, the
// bare group states, and the --show and --list writers a summary names as
// the next command. None of them may print a termsafe value without
// summary.Whole or summary.AtMargin, baseline or not.
func terminalWritersEnforced(key string) bool {
	file, _, _ := strings.Cut(key, " ")
	if strings.HasSuffix(file, "_summary.go") {
		return true
	}
	switch file {
	case "barestate.go", "record_open.go":
		return true
	}
	switch key {
	case "cli.go renderAhoyList", "peers.go renderWorktreePeers", "peers.go renderReservations",
		"decide.go listDecisions", "ship.go renderCut", "ship.go renderEntries", "ship.go renderPageSet",
		"launch_deep.go renderParity", "launch_deep.go renderDeepSmoke":
		return true
	}
	return false
}

// terminalWriterCalls counts, per "file.go func", the fmt.Fprint* and
// io.WriteString calls in package cli's own files that pass a termsafe call
// straight as an argument (one count a call), not wrapped in summary.Whole or
// summary.AtMargin.
func terminalWriterCalls(t *testing.T) map[string]int {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	calls := map[string]int{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range af.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			fn := fd.Name.Name
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				var b strings.Builder
				if err := printer.Fprint(&b, fset, fd.Recv.List[0].Type); err != nil {
					t.Fatal(err)
				}
				fn = strings.TrimPrefix(b.String(), "*") + "." + fn
			}
			ast.Inspect(fd, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				pkg, name := selectorCall(c)
				writes := pkg == "fmt" && strings.HasPrefix(name, "Fprint") || pkg == "io" && name == "WriteString"
				if !writes || len(c.Args) < 2 {
					return true
				}
				for _, a := range c.Args[1:] {
					if inner, ok := a.(*ast.CallExpr); ok {
						if p, _ := selectorCall(inner); p == "termsafe" {
							calls[f+" "+fn]++
							break
						}
					}
				}
				return true
			})
		}
	}
	return calls
}

// selectorCall is the package and name of a call of the form pkg.Name(...).
func selectorCall(c *ast.CallExpr) (string, string) {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	id, ok := s.X.(*ast.Ident)
	if !ok {
		return "", ""
	}
	return id.Name, s.Sel.Name
}

// TestTerminalWritersDrawWholeTextThroughTheSummary: a writer in package cli
// that prints a termsafe value straight to a stream draws it whole with
// termsafe alone. The writers that carry or point to the summary's promise
// never do; every other one is in the frozen baseline, so no new one is
// added, and the baseline names only writers that still do, as often as
// they do.
func TestTerminalWritersDrawWholeTextThroughTheSummary(t *testing.T) {
	calls := terminalWriterCalls(t)
	baseline := map[string]int{}
	f, err := os.Open(terminalWritersBaseline)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndex(line, " ")
		n, err := strconv.Atoi(line[i+1:])
		if i < 0 || err != nil {
			t.Fatalf("%s: %q is not \"file.go func count\"", terminalWritersBaseline, line)
		}
		baseline[line[:i]] = n
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range calls {
		keys = append(keys, k)
	}
	for k := range baseline {
		if _, ok := calls[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		got, want := calls[k], baseline[k]
		_, allowed := terminalWritersAllowed[k]
		switch {
		case allowed:
		case terminalWritersEnforced(k) && got > 0:
			t.Errorf("%s prints %d termsafe value(s) straight to a stream; wrap each in summary.Whole (or summary.AtMargin at the margin)", k, got)
		case terminalWritersEnforced(k) && want > 0:
			t.Errorf("%s is a summary writer and cannot be in %s; delete its line", k, terminalWritersBaseline)
		case got > want:
			t.Errorf("%s prints %d termsafe value(s) straight to a stream, %d more than %s allows; wrap the new one(s) in summary.Whole", k, got, got-want, terminalWritersBaseline)
		case got == 0 && want > 0:
			t.Errorf("%s no longer prints a termsafe value straight to a stream; delete its line in %s", k, terminalWritersBaseline)
		case got < want:
			t.Errorf("%s now prints %d termsafe value(s) straight to a stream, not %d; lower its line in %s to %d", k, got, want, terminalWritersBaseline, got)
		}
	}
}
