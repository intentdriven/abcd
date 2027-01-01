package dashboard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// adr-2610032150581128 admits abcd's listeners: the dashboard; the brief
// session's relay, by its amendment of 2026-10-14; and four that only try a
// sandbox, on this computer alone and for the length of the trial, by its
// amendments of 2026-12-30 and 2026-12-31. The scanner below holds the tree to them, in the
// shape of the home resolver's TestOnlyTheHomeResolverNamesTheHome: it parses
// every non-test Go file under internal/ and cmd/ (testdata skipped) and
// reports every call that opens a listener. Besides the test doubles of
// listenerTestDoubles, only the packages of listenerPackages and the files of
// probeListeners may make one.

// listenerFuncs are the package functions that open a listener, by import
// path: a call through any import name of the package is judged.
var listenerFuncs = map[string][]string{
	"net":                   {"Listen", "ListenTCP", "ListenUDP", "ListenUnix", "ListenUnixgram", "ListenPacket", "ListenIP", "ListenMulticastUDP", "FileListener", "FilePacketConn", "ListenConfig"},
	"crypto/tls":            {"Listen", "NewListener"},
	"net/http":              {"ListenAndServe", "ListenAndServeTLS", "Serve", "ServeTLS"},
	"net/http/httptest":     {"NewServer", "NewTLSServer", "NewUnstartedServer"},
	"net/http/fcgi":         {"Serve"},
	"syscall":               {"Listen", "Bind"},
	"golang.org/x/sys/unix": {"Listen", "Bind"},
}

// listenerMethods are method names that open a listener whatever value they
// are called on: (*net.ListenConfig).Listen, (*http.Server).ListenAndServe.
var listenerMethods = []string{"Listen", "ListenPacket", "ListenAndServe", "ListenAndServeTLS", "ServeTLS"}

// listenerPackages are the packages allowed to open a listener, each with the
// record that admits it.
var listenerPackages = map[string]string{
	"internal/surface/dashboard": "adr-2610032150581128",
	"internal/surface/session":   "adr-2610032150581128, as amended 2026-10-14",
}

// allowedListenerPackage reports the allowed package rel (a slash-separated
// file path) is a file of, if any: the package's own directory exactly, never
// a subpackage below it, which is a package of its own with no record
// admitting it.
func allowedListenerPackage(rel string) (string, bool) {
	dir := path.Dir(rel)
	if _, ok := listenerPackages[dir]; ok {
		return dir, true
	}
	return "", false
}

// listenerTestDoubles are non-test files outside the package that open a
// listener for tests alone, each with its reason; the test also proves no
// non-test file imports their package, so none reaches the binary.
var listenerTestDoubles = map[string]string{
	"internal/adapter/hosting/cloudflare/cloudflaretest/fake.go": "the Cloudflare API fake the hosting adapter's tests serve with httptest; imported by tests only",
	"internal/adapter/repoprompt/mcptest/mcptest.go":             "the MCP server fake the RepoPrompt reviewer route's tests (the adapter's, the loop's, the CLI's) serve with httptest on the loopback address; imported by tests only",
}

// probeListeners are the non-test files outside the two packages that open a
// listener to try a sandbox against, each with why it may. Nothing off this
// computer can reach it and it is closed when the trial ends: the test holds
// each file to one listener, spelled as heldToThisComputer reads it.
var probeListeners = map[string]string{
	"internal/core/runner/codex_answer.go": "the Codex probe, run by hand, answers one launch itself with a request the sandbox must refuse: on loopback, closed when that launch ends",
	"internal/core/runner/codex_probe.go":  "the Codex probe counts whether a sandboxed command connects: on loopback, closed when the probe returns",
	"internal/core/writewall/confine.go":   "the confinement's own check proves a connection is refused: on loopback, closed when the check returns",
	"internal/core/fence/srt/trial.go":     "the fence's own check tries a connection the fence must refuse: on loopback, closed when the check returns",
}

// heldToThisComputer counts the listeners f opens as
// net.Listen("tcp", "127.0.0.1:0") and closes by a defer in the same function.
// Nothing inside a function literal is read: a defer there runs when the
// literal returns, if it is ever called, so the listener can stay open. One
// opened inside a literal is therefore refused too.
func heldToThisComputer(f *ast.File) int {
	held := 0
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		open := map[string]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.AssignStmt:
				if id, ok := s.Lhs[0].(*ast.Ident); ok && len(s.Rhs) == 1 && types.ExprString(s.Rhs[0]) == `net.Listen("tcp", "127.0.0.1:0")` {
					open[id.Name] = true
				}
			case *ast.DeferStmt:
				if sel, ok := s.Call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Close" {
					if id, ok := sel.X.(*ast.Ident); ok && open[id.Name] {
						delete(open, id.Name)
						held++
					}
				}
			}
			return true
		})
	}
	return held
}

func TestProbeListenerCheckIsArmed(t *testing.T) {
	for _, c := range []struct {
		body string
		want int
	}{
		{`l, _ := net.Listen("tcp", "127.0.0.1:0"); defer l.Close()`, 1},
		{`l, _ := net.Listen("tcp", ":0"); defer l.Close()`, 0},
		{`l, _ := net.Listen("tcp", "0.0.0.0:0"); defer l.Close()`, 0},
		{`l, _ := net.Listen("tcp", "127.0.0.1:0"); _ = l`, 0},
		{`l, _ := net.Listen("tcp", "127.0.0.1:0"); go func() { defer l.Close() }()`, 0},
		{`func() { l, _ := net.Listen("tcp", "127.0.0.1:0"); defer l.Close() }()`, 0},
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package x\nfunc f() { "+c.body+" }", parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if got := heldToThisComputer(f); got != c.want {
			t.Errorf("heldToThisComputer(%s) = %d, want %d", c.body, got, c.want)
		}
	}
}

// listenerCall is one finding.
type listenerCall struct {
	line int
	call string
}

// listenerCalls reports every call in f that opens a listener.
func listenerCalls(fset *token.FileSet, f *ast.File) []listenerCall {
	names := map[string]string{}
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		names[name] = path
	}
	var out []listenerCall
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Obj == nil {
			if path, ok := names[id.Name]; ok {
				for _, fn := range listenerFuncs[path] {
					if sel.Sel.Name == fn {
						out = append(out, listenerCall{line: fset.Position(sel.Pos()).Line, call: path + "." + fn})
						return true
					}
				}
				return true
			}
		}
		for _, m := range listenerMethods {
			if sel.Sel.Name == m {
				out = append(out, listenerCall{line: fset.Position(sel.Pos()).Line, call: "." + m})
			}
		}
		return true
	})
	return out
}

// sourceFiles parses every non-test Go file under internal/ and cmd/.
func sourceFiles(t *testing.T, fset *token.FileSet, root string) map[string]*ast.File {
	t.Helper()
	files := map[string]*ast.File{}
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			files[filepath.ToSlash(rel)] = f
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func TestOnlyTheDashboardOpensAListener(t *testing.T) {
	root := repoRoot(t)
	fset := token.NewFileSet()
	files := sourceFiles(t, fset, root)
	if len(files) < 500 {
		t.Fatalf("the scan read %d files; it is not looking at the tree", len(files))
	}
	var bad []string
	judged := map[string]int{}
	for rel, f := range files {
		calls := listenerCalls(fset, f)
		if pkg, ok := allowedListenerPackage(rel); ok {
			judged[pkg] += len(calls)
			continue
		}
		if _, ok := listenerTestDoubles[rel]; ok {
			continue
		}
		if _, ok := probeListeners[rel]; ok && len(calls) == 1 && heldToThisComputer(f) == 1 {
			continue
		}
		for _, c := range calls {
			bad = append(bad, fmt.Sprintf("%s:%d: %s", rel, c.line, c.call))
		}
	}
	for pkg := range listenerPackages {
		if judged[pkg] == 0 {
			t.Fatalf("the scan found no listener in %s; it is not looking at the calls", pkg)
		}
	}
	for rel, why := range probeListeners {
		if f := files[rel]; f == nil || len(listenerCalls(fset, f)) == 0 {
			t.Errorf("%s is listed as a probe's listener and opens none (%s)", rel, why)
		}
	}
	sort.Strings(bad)
	for _, b := range bad {
		t.Errorf("%s opens a listener outside the dashboard, the session relay and the four sandbox trials: no other is admitted (adr-2610032150581128 and its amendments of 2026-10-14, 2026-12-30 and 2026-12-31)", b)
	}
	// A test double's package reaches the binary only through an import from
	// a non-test file; there must be none.
	for double := range listenerTestDoubles {
		pkg := "github.com/intentdriven/abcd/" + filepath.ToSlash(filepath.Dir(double))
		for rel, f := range files {
			if filepath.ToSlash(filepath.Dir(rel)) == filepath.Dir(double) {
				continue
			}
			for _, imp := range f.Imports {
				if p, _ := strconv.Unquote(imp.Path.Value); p == pkg {
					t.Errorf("%s imports the listener test double %s: it would reach the binary", rel, pkg)
				}
			}
		}
	}
}

func TestListenerScannerIsArmed(t *testing.T) {
	for _, c := range []struct {
		src  string
		want int
	}{
		{`import "net"; func f() { net.Listen("tcp", ":0") }`, 1},
		{`import n "net"; func f() { n.ListenTCP("tcp", nil) }`, 1},
		{`import "net"; func f() { var lc net.ListenConfig; lc.Listen(nil, "tcp", ":0") }`, 2},
		{`import "net"; func f() { net.FileListener(nil) }`, 1},
		{`import "net/http"; func f() { http.ListenAndServe(":0", nil) }`, 1},
		{`import "net/http"; func f() { s := &http.Server{}; s.ListenAndServe() }`, 1},
		{`import "net/http"; func f() { http.Serve(nil, nil) }`, 1},
		{`import "crypto/tls"; func f() { tls.Listen("tcp", ":0", nil) }`, 1},
		{`import "net/http/httptest"; func f() { httptest.NewServer(nil) }`, 1},
		{`import "syscall"; func f() { syscall.Bind(0, nil) }`, 1},
		{`import "golang.org/x/sys/unix"; func f() { unix.Listen(0, 1) }`, 1},
		{`import "net"; func f() { net.Dial("tcp", "192.0.2.1:80") }`, 0},
		{`import "net/http"; func f() { http.Get("http://example.com") }`, 0},
		{`func f() { var x struct{ Listening bool }; _ = x.Listening }`, 0},
	} {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "x.go", "package x\n"+c.src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if got := len(listenerCalls(fset, f)); got != c.want {
			t.Errorf("%s: %d listener calls, want %d", c.src, got, c.want)
		}
	}
}

// TestAllowedListenerPackagesAreExact: an allowed package is admitted as its
// own directory, never its subpackages, so a listener added under
// internal/surface/session/web would fail the gate (security review 2,
// item 11c).
func TestAllowedListenerPackagesAreExact(t *testing.T) {
	for rel, want := range map[string]bool{
		"internal/surface/session/server.go":       true,
		"internal/surface/session/listen.go":       true,
		"internal/surface/dashboard/server.go":     true,
		"internal/surface/session/web/web.go":      false,
		"internal/surface/session/web/x/serve.go":  false,
		"internal/surface/dashboard/sub/listen.go": false,
		"internal/surface/sessionx/listen.go":      false,
	} {
		if _, got := allowedListenerPackage(rel); got != want {
			t.Errorf("allowedListenerPackage(%q) = %v, want %v", rel, got, want)
		}
	}
}
