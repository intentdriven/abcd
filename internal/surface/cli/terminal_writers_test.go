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

// terminalWritersBaseline holds the writers outside the enforced set that
// already print a termsafe value straight to a stream, keyed by file and
// enclosing function with how many such calls each makes. It only shrinks.
const terminalWritersBaseline = "testdata/terminal-writers-baseline.txt"

// terminalWritersNamed are the writers outside the summary files that carry
// or point to the summary's promise that only its Run line opens with the Run
// word: the --show and --list writers a summary names as the next command,
// and the listings of other people's text from origin (implement status,
// status --list). The history listings are not here: they print the person's
// own transcript store, not text from a repository or a remote.
var terminalWritersNamed = []string{
	"build.go newImplementStatusCommand",
	"cli.go renderAhoyList",
	"decide.go listDecisions",
	"launch_deep.go renderDeepSmoke",
	"launch_deep.go renderParity",
	"peers.go renderReservations",
	"peers.go renderWorktreePeers",
	"ship.go renderCut",
	"ship.go renderEntries",
	"ship.go renderPageSet",
	"status.go routerStatus",
}

// terminalWritersEnforced reports whether key, "file.go func", is one of the
// writers that carry or point to the summary's promise: every summary file,
// the record view, the bare group states and terminalWritersNamed.
func terminalWritersEnforced(key string) bool {
	file, _, _ := strings.Cut(key, " ")
	switch {
	case strings.HasSuffix(file, "_summary.go"), file == "barestate.go", file == "record_open.go":
		return true
	}
	for _, k := range terminalWritersNamed {
		if k == key {
			return true
		}
	}
	return false
}

// terminalWriterArgsAllowed are the arguments an enforced writer may print
// that are neither a literal nor prepared text, keyed "file.go func: expr",
// each with the reason it holds no text from a record or a remote.
var terminalWriterArgsAllowed = map[string]string{
	"build.go newImplementStatusCommand: st.NextEligibleAt.UTC().Format(\"2006-01-02T15:04:05Z07:00\")": "a time abcd formats",
	"build.go newImplementStatusCommand: e.At.Format(\"2006-01-02T15:04:05Z\")":                         "a time abcd formats",
	"drain_summary.go renderDrainShow: l":                                                               "a line summary.Render drew",
	"launch_deep.go renderParity: p.Added":                                                              "a count",
	"launch_deep.go renderParity: p.Changed":                                                            "a count",
	"launch_deep.go renderParity: p.Removed":                                                            "a count",
	"launch_deep.go renderParity: p.Unchanged":                                                          "a count",
	"launch_deep.go renderDeepSmoke: d.Checked":                                                         "a count",
	"launch_deep.go renderDeepSmoke: verdict":                                                           "abcd's own words or a count",
	"launch_summary.go renderLaunchList: rep.Scan.HardFails":                                            "a count",
	"launch_summary.go renderLaunchList: rep.WouldPublish":                                              "a yes or no",
	"peers.go renderWorktreePeers: countOf(out.Live, \"live peer\")":                                    "a count and abcd's own noun",
	"peers.go renderWorktreePeers: countOf(out.IDs, \"record\")":                                        "a count and abcd's own noun",
	"peers.go renderWorktreePeers: skippedNote(out.Skipped)":                                            "counts and abcd's own skip reasons",
	"peers.go renderWorktreePeers: name":                                                                "a field, or abcd's own words",
	"peers.go renderReservations: ageText(*out.View.AgeSeconds)":                                        "an age abcd words from a count of seconds",
	"peers.go renderReservations: line":                                                                 "fields and abcd's own words, composed above",
	"peers.go renderReservations: strings.Join(parts, \", \")":                                          "fields and counts, composed above",
	"peers.go renderReservations: c.Live":                                                               "a count",
	"peers.go renderReservations: c.Limit":                                                              "a count",
	"peers.go renderReservations: h.More":                                                               "a count",
	"peers_summary.go renderPeersShow: l":                                                               "a line summary.Render drew",
	"ship.go renderCut: verb":                                                                           "the command's own name, from its caller",
	"ship.go renderCut: base":                                                                           "a field, or abcd's own words",
	"ship.go renderCut: strings.Repeat(\" \", len(line)-len(text))":                                     "blanks the render lays as a refusal line's own indent",
	"ship.go renderCut: m.Line":                                                                         "a line number",
	"ship.go renderPageSet: release.PageFile":                                                           "a constant path",
	"ship.go renderEntries: label":                                                                      "abcd's own word, from its caller",
	"ship.go renderEntries: note":                                                                       "abcd's own words",
	"sweep_summary.go renderSweepShow: l":                                                               "a line summary.Render or shortRows drew",
}

// writerCallName is the package (or receiver) and name of a call.
func writerCallName(c *ast.CallExpr) (string, string) {
	switch fun := c.Fun.(type) {
	case *ast.SelectorExpr:
		if id, ok := fun.X.(*ast.Ident); ok {
			return id.Name, fun.Sel.Name
		}
		return "?", fun.Sel.Name
	case *ast.Ident:
		return "", fun.Name
	}
	return "?", "?"
}

// writtenArgs is the arguments c writes to a stream when c is a write call:
// fmt.Fprint* (past the writer), fmt.Print*, io.WriteString (past the
// writer), and a Print, Println, Printf, Write, WriteString, WriteRune or
// WriteByte method (a command's, a writer's, a bufio or strings writer's).
func writtenArgs(c *ast.CallExpr) []ast.Expr {
	x, n := writerCallName(c)
	switch {
	case x == "fmt" && strings.HasPrefix(n, "Fprint"), x == "io" && n == "WriteString":
		if len(c.Args) > 0 {
			return c.Args[1:]
		}
	case x == "fmt" && strings.HasPrefix(n, "Print"):
		return c.Args
	case x != "fmt" && x != "":
		switch n {
		case "Print", "Println", "Printf", "Write", "WriteString", "WriteRune", "WriteByte":
			return c.Args
		}
	}
	return nil
}

// writtenParts walks e into the parts a write prints: through parentheses,
// binary expressions, a byte-slice conversion and the arguments of a
// fmt.Sprint* call, stopping at text prepared by summary.Whole,
// summary.AtMargin or wholeField.
func writtenParts(e ast.Expr, visit func(ast.Expr)) {
	switch v := e.(type) {
	case *ast.ParenExpr:
		writtenParts(v.X, visit)
		return
	case *ast.BinaryExpr:
		writtenParts(v.X, visit)
		writtenParts(v.Y, visit)
		return
	case *ast.CallExpr:
		x, n := writerCallName(v)
		if x == "summary" && (n == "Whole" || n == "AtMargin") || x == "" && n == "wholeField" {
			return
		}
		if x == "fmt" && strings.HasPrefix(n, "Sprint") {
			for _, a := range v.Args {
				writtenParts(a, visit)
			}
			return
		}
		if _, ok := v.Fun.(*ast.ArrayType); ok && len(v.Args) == 1 {
			writtenParts(v.Args[0], visit)
			return
		}
	}
	visit(e)
}

// terminalWriterScan is package cli's own files read once: per "file.go
// func", the write calls that print a termsafe value as one of their parts
// (one count a call), the parts an enforced writer prints that are neither a
// literal, a length nor prepared text, and every function that exists.
type terminalWriterScan struct {
	termsafe map[string]int
	raw      map[string][]string
	funcs    map[string]bool
}

func scanTerminalWriters(t *testing.T) terminalWriterScan {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	sc := terminalWriterScan{termsafe: map[string]int{}, raw: map[string][]string{}, funcs: map[string]bool{}}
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
			key := f + " " + fn
			sc.funcs[key] = true
			enforced := terminalWritersEnforced(key)
			ast.Inspect(fd, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				viaTermsafe := false
				for _, a := range writtenArgs(c) {
					writtenParts(a, func(e ast.Expr) {
						switch v := e.(type) {
						case *ast.BasicLit:
							return
						case *ast.CallExpr:
							x, n := writerCallName(v)
							if x == "termsafe" {
								viaTermsafe = true
							}
							if x == "" && (n == "len" || n == "cap") {
								return
							}
						}
						if enforced {
							var b strings.Builder
							if err := printer.Fprint(&b, fset, e); err != nil {
								t.Fatal(err)
							}
							sc.raw[key] = append(sc.raw[key], b.String())
						}
					})
				}
				if viaTermsafe {
					sc.termsafe[key]++
				}
				return true
			})
		}
	}
	return sc
}

// TestTerminalWritersDrawWholeTextThroughTheSummary: the writers that carry
// or point to the summary's promise print only literals, lengths, text
// prepared by summary.Whole, summary.AtMargin or wholeField, and the parts
// terminalWriterArgsAllowed names with their reasons. Every other writer in
// package cli that prints a termsafe value straight to a stream is in the
// frozen baseline, so no new one is added, and the baseline names only
// writers that still do, as often as they do.
func TestTerminalWritersDrawWholeTextThroughTheSummary(t *testing.T) {
	sc := scanTerminalWriters(t)
	for _, k := range terminalWritersNamed {
		if !sc.funcs[k] {
			t.Errorf("%s is named as a writer to hold to the summary's promise, but no such function exists", k)
		}
	}
	used := map[string]bool{}
	var enforcedKeys []string
	for k := range sc.raw {
		enforcedKeys = append(enforcedKeys, k)
	}
	sort.Strings(enforcedKeys)
	for _, k := range enforcedKeys {
		for _, part := range sc.raw[k] {
			if _, ok := terminalWriterArgsAllowed[k+": "+part]; ok {
				used[k+": "+part] = true
				continue
			}
			t.Errorf("%s prints %s, which is neither a literal nor prepared text; write it through wholeField (or summary.Whole or summary.AtMargin), or name it in terminalWriterArgsAllowed with its reason", k, part)
		}
	}
	for k := range terminalWriterArgsAllowed {
		if !used[k] {
			t.Errorf("terminalWriterArgsAllowed names %s, which no enforced writer prints any more; delete it", k)
		}
	}
	baseline := map[string]int{}
	f, err := os.Open(terminalWritersBaseline)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndex(line, " ")
		if i < 0 {
			t.Fatalf("%s: %q is not \"file.go func count\"", terminalWritersBaseline, line)
		}
		n, err := strconv.Atoi(line[i+1:])
		if err != nil {
			t.Fatalf("%s: %q is not \"file.go func count\"", terminalWritersBaseline, line)
		}
		baseline[line[:i]] = n
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range sc.termsafe {
		keys = append(keys, k)
	}
	for k := range baseline {
		if _, ok := sc.termsafe[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		got, want := sc.termsafe[k], baseline[k]
		switch {
		case terminalWritersEnforced(k) && want > 0:
			t.Errorf("%s holds to the summary's promise and cannot be in %s; delete its line", k, terminalWritersBaseline)
		case terminalWritersEnforced(k):
			// Reported above, part by part.
		case got > want:
			t.Errorf("%s prints %d termsafe value(s) straight to a stream, %d more than %s allows; write the new one(s) through summary.Whole", k, got, got-want, terminalWritersBaseline)
		case got == 0 && want > 0:
			t.Errorf("%s no longer prints a termsafe value straight to a stream; delete its line in %s", k, terminalWritersBaseline)
		case got < want:
			t.Errorf("%s now prints %d termsafe value(s) straight to a stream, not %d; lower its line in %s to %d", k, got, want, terminalWritersBaseline, got)
		}
	}
}
