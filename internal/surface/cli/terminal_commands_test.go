package cli

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// terminalWritersPending names, one "command<TAB>file.go func" a line, each
// command a summary names whose writer is not yet held to the summary's
// promise, with the function that holds its run. It only shrinks.
const terminalWritersPending = "testdata/terminal-writers-pending.txt"

// terminalWriterCommands maps each command a summary names (its Run line, a
// fact's or warning's Sub, or an ahoy gap's fix) to the writer that prints
// its text, held to the summary's promise with every function it passes its
// stream to. A bare command whose text is its summary maps to writeSummary.
var terminalWriterCommands = map[string]string{
	"abcd ahoy":                   "summary_frame.go writeSummary",
	"abcd ahoy --list":            "cli.go renderAhoyList",
	"abcd capture list --skipped": "capture_summary.go writeSkippedRecords",
	"abcd capture owed":           "capture_owed.go runOwedList",
	"abcd decide":                 "decide.go listDecisions",
	"abcd decide --list":          "decide.go listDecisions",
	"abcd drain --dry-run":        "summary_frame.go writeSummary",
	"abcd identity render":        "identity.go renderProposal",
	"abcd implement status":       "build.go newImplementStatusCommand",
	"abcd inbox":                  "report.go newInboxCommand",
	"abcd launch --dry-run":       "summary_frame.go writeSummary",
	"abcd launch reland":          "launch_reland.go relandList",
	"abcd lint docs":              "cli.go newLintDocsCommand",
	"abcd peers":                  "summary_frame.go writeSummary",
	"abcd peers --list":           "peers_summary.go renderPeersList",
	"abcd peers --show":           "peers_summary.go renderPeersShow",
	"abcd rules":                  "cli.go newRulesCommand",
	"abcd status":                 "summary_frame.go writeSummary",
	"abcd status --list":          "status.go renderStatus",
	"abcd sweep --show":           "sweep_summary.go renderSweepShow",
	"abcd update --check":         "update.go newUpdateCommand",
}

// terminalWriterCommandsExempt are the commands a summary names whose text
// holds nothing from a repository or a remote, each with its reason.
var terminalWriterCommandsExempt = map[string]string{
	"abcd guard check --command": "a verdict in abcd's own words on the command line the person gives it",
	"abcd history capture":       "the person's own transcript store, on this machine",
	"abcd history drain":         "the person's own transcript store, on this machine",
	"abcd history list":          "the person's own transcript store, on this machine",
	"abcd history staged":        "the person's own transcript store, on this machine",
}

// summaryCommandWord is one word of a command a summary names.
var summaryCommandWord = regexp.MustCompile(`^([a-z][a-z-]*|--[a-z][a-z-]*|[A-Z]+)$`)

// summaryNamedCommands is every command the summary code names, keyed by
// the command's path and the flag that follows it (when it has that flag),
// each with the file that names it: the Command and Sub of package cli's
// summary files and bare group states, and every FixHint of package ahoy.
func summaryNamedCommands(t *testing.T, root *cobra.Command) map[string]string {
	t.Helper()
	out := map[string]string{}
	consts := map[string]string{}
	funcs := map[string]*ast.FuncDecl{}
	type source struct {
		glob string
		keys map[string]bool
		only func(string) bool
	}
	sources := []source{
		{"*.go", map[string]bool{"Command": true, "Sub": true}, terminalWriterKeyEnforcedByFile},
		{filepath.Join("..", "..", "core", "ahoy", "*.go"), map[string]bool{"FixHint": true}, func(string) bool { return true }},
	}
	fset := token.NewFileSet()
	parsed := map[string]*ast.File{}
	for _, src := range sources {
		files, err := filepath.Glob(src.glob)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			af, err := parser.ParseFile(fset, f, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			parsed[f] = af
			if src.glob != "*.go" {
				continue
			}
			for _, d := range af.Decls {
				switch v := d.(type) {
				case *ast.FuncDecl:
					if v.Recv == nil {
						funcs[v.Name.Name] = v
					}
				case *ast.GenDecl:
					for _, s := range v.Specs {
						vs, ok := s.(*ast.ValueSpec)
						if !ok || v.Tok != token.CONST {
							continue
						}
						for i, n := range vs.Names {
							if i < len(vs.Values) {
								if bl, ok := vs.Values[i].(*ast.BasicLit); ok && bl.Kind == token.STRING {
									consts[n.Name], _ = strconv.Unquote(bl.Value)
								}
							}
						}
					}
				}
			}
		}
	}
	name := func(s, where string) {
		for i := strings.Index(s, "abcd "); i >= 0; {
			rest := s[i+len("abcd "):]
			var words, path []string
			for _, w := range strings.Fields(rest) {
				w = strings.TrimRight(w, ",.;:)`'\"")
				if !summaryCommandWord.MatchString(w) {
					break
				}
				words = append(words, w)
			}
			for _, w := range words {
				if strings.HasPrefix(w, "--") {
					break
				}
				path = append(path, w)
			}
			if c, args, err := root.Find(path); err == nil && c != root {
				key := c.CommandPath()
				for _, w := range words[len(path)-len(args):] {
					if strings.HasPrefix(w, "--") {
						if c.Flags().Lookup(w[2:]) != nil {
							key += " " + w
						}
						break
					}
				}
				out[key] = where
			}
			j := strings.Index(rest, "abcd ")
			if j < 0 {
				break
			}
			i += len("abcd ") + j
		}
	}
	var values func(e ast.Node, where string, depth int)
	values = func(e ast.Node, where string, depth int) {
		ast.Inspect(e, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.BasicLit:
				if v.Kind == token.STRING {
					s, _ := strconv.Unquote(v.Value)
					name(s, where)
				}
			case *ast.Ident:
				if s, ok := consts[v.Name]; ok {
					name(s, where)
				}
			case *ast.CallExpr:
				if id, ok := v.Fun.(*ast.Ident); ok && funcs[id.Name] != nil && depth < 2 {
					values(funcs[id.Name].Body, where, depth+1)
				}
			}
			return true
		})
	}
	var paths []string
	for f := range parsed {
		paths = append(paths, f)
	}
	sort.Strings(paths)
	for _, src := range sources {
		for _, f := range paths {
			if ok, _ := filepath.Match(src.glob, f); !ok || !src.only(filepath.Base(f)) {
				continue
			}
			where := filepath.Base(f)
			ast.Inspect(parsed[f], func(n ast.Node) bool {
				switch v := n.(type) {
				case *ast.KeyValueExpr:
					if k, ok := v.Key.(*ast.Ident); ok && src.keys[k.Name] {
						values(v.Value, where, 0)
					}
				case *ast.AssignStmt:
					for i, l := range v.Lhs {
						if s, ok := l.(*ast.SelectorExpr); ok && src.keys[s.Sel.Name] && i < len(v.Rhs) {
							values(v.Rhs[i], where, 0)
						}
					}
				}
				return true
			})
		}
	}
	return out
}

// runHolder is "file.go func" for the package function whose body holds
// c's run, as sc names it, or "" when c has none.
func runHolder(c *cobra.Command, sc terminalWriterScan) string {
	var fn any
	switch {
	case c.RunE != nil:
		fn = c.RunE
	case c.Run != nil:
		fn = c.Run
	default:
		return ""
	}
	f := runtime.FuncForPC(reflect.ValueOf(fn).Pointer())
	if f == nil {
		return ""
	}
	name := f.Name()
	name = name[strings.LastIndex(name, "/")+1:]
	name = strings.TrimPrefix(name, "cli.")
	name, _, _ = strings.Cut(name, ".func")
	for k := range sc.funcs {
		if _, fn, _ := strings.Cut(k, " "); fn == name {
			return k
		}
	}
	return name
}

// TestSummaryNamedCommandsWriteThroughTheSummary: every command the summary
// code names maps to a writer held to the summary's promise, which the
// function holding its run is held to as well or passes its stream to, to an
// exemption
// with its reason, or to its line in the frozen pending list, which names the
// function that holds its run, unless that function is itself held to the
// promise; a command no summary names any more is in none of them.
func TestSummaryNamedCommandsWriteThroughTheSummary(t *testing.T) {
	root := NewRootCommand()
	named := summaryNamedCommands(t, root)
	sc := scanTerminalWriters(t)
	enforced := sc.enforced(terminalWriterRoots())
	pending := map[string]string{}
	f, err := os.Open(terminalWritersPending)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		line := lines.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cmd, holder, ok := strings.Cut(line, "\t")
		if !ok {
			t.Fatalf("%s: %q is not \"command<TAB>file.go func\"", terminalWritersPending, line)
		}
		pending[cmd] = holder
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	var cmds []string
	for c := range named {
		cmds = append(cmds, c)
	}
	sort.Strings(cmds)
	for _, cmd := range cmds {
		w, isWriter := terminalWriterCommands[cmd]
		_, isExempt := terminalWriterCommandsExempt[cmd]
		holder, isPending := pending[cmd]
		switch {
		case isWriter && (isExempt || isPending), isExempt && isPending:
			t.Errorf("%s (named in %s) is in more than one of terminalWriterCommands, terminalWriterCommandsExempt and %s", cmd, named[cmd], terminalWritersPending)
		case isWriter:
			if _, ok := enforced[w]; !ok {
				t.Errorf("%s (named in %s) maps to %s, which is not held to the summary's promise", cmd, named[cmd], w)
			}
			c, _, _ := root.Find(strings.Fields(strings.TrimPrefix(strings.Split(cmd, " --")[0], "abcd ")))
			holder := runHolder(c, sc)
			if _, ok := enforced[holder]; !ok && !sc.reaches(holder, w) {
				t.Errorf("%s (named in %s) maps to %s, but %s, which holds its run, neither is held to the summary's promise nor passes its stream to %s", cmd, named[cmd], w, holder, w)
			}
		case isExempt:
		case isPending:
			c, _, _ := root.Find(strings.Fields(strings.TrimPrefix(strings.Split(cmd, " --")[0], "abcd ")))
			if got := runHolder(c, sc); holder != got {
				t.Errorf("%s: %s holds its run in %s, not %s", terminalWritersPending, cmd, got, holder)
			}
		default:
			c, _, _ := root.Find(strings.Fields(strings.TrimPrefix(strings.Split(cmd, " --")[0], "abcd ")))
			if _, ok := enforced[runHolder(c, sc)]; ok {
				continue
			}
			t.Errorf("%s names %s, whose writer is not held to the summary's promise; map it in terminalWriterCommands to a writer, or exempt it with its reason (the pending list only shrinks): %s\t%s", named[cmd], cmd, cmd, runHolder(c, sc))
		}
	}
	for _, m := range []map[string]string{terminalWriterCommands, terminalWriterCommandsExempt, pending} {
		for cmd := range m {
			if _, ok := named[cmd]; !ok {
				t.Errorf("%s is listed, but no summary names it any more; delete it", cmd)
			}
		}
	}
}
