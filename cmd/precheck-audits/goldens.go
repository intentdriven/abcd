package main

// goldens.go chooses, for every package a change touches, the tests that
// compare against committed testdata (goldens and snapshots), so a lane's
// precheck meets a deliberate change of rendered text in seconds rather than
// at the full preflight (iss-2612052312590004). They are fast, and the lane's
// own gated run names only the tests it changed. Of a touched package whose
// tests take seconds, every test is chosen (iss-2612052215167256): a package is
// quick unless the run was handed it, to run another way, or -long names it.
//
// A golden test here is a test whose body, or a function of its package it
// calls by name (one hop), names a path under testdata: a string literal
// "testdata" or one starting "testdata/". A package is touched when a Go file
// of it, or a file under its testdata, differs between the merge base with
// origin's default branch and the working tree, or is new and untracked. With
// no default branch to diff against, none is chosen, and the run says so.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// goldenTests names the golden tests in one package's test files.
func goldenTests(files []string) ([]string, error) {
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	var order []string
	for _, f := range files {
		file, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			funcs[fn.Name.Name] = fn
			order = append(order, fn.Name.Name)
		}
	}
	var out []string
	for _, name := range order {
		fn := funcs[name]
		if !isTestFunc(fn) {
			continue
		}
		if namesTestdata(fn.Body) {
			out = append(out, name)
			continue
		}
		hop := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && !hop {
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name != name {
					if h, ok := funcs[id.Name]; ok && namesTestdata(h.Body) {
						hop = true
					}
				}
			}
			return !hop
		})
		if hop {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// isTestFunc reports whether fn is a go test function: TestX(t *testing.T).
func isTestFunc(fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	if !strings.HasPrefix(name, "Test") || name == "TestMain" {
		return false
	}
	if rest := name[len("Test"):]; rest != "" && rest[0] >= 'a' && rest[0] <= 'z' {
		return false
	}
	ps := fn.Type.Params.List
	if len(ps) != 1 {
		return false
	}
	star, ok := ps[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "T"
}

// namesTestdata reports whether body holds a string literal naming testdata.
func namesTestdata(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if v, err := strconv.Unquote(lit.Value); err == nil && (v == "testdata" || strings.HasPrefix(v, "testdata/")) {
				found = true
			}
		}
		return !found
	})
	return found
}

// changedPackages is each package directory of dirs (testFiles's map) that a
// change since the merge base with origin's default branch touches, and a note
// saying why none could be read, "" when they could.
func changedPackages(root string, dirs map[string][]string) ([]string, string) {
	def := gitutil.DefaultRef(root)
	if def == "" {
		return nil, "no default branch to diff against, so no golden test was chosen"
	}
	base, err := gitText(root, "merge-base", "HEAD", def)
	if err != nil {
		return nil, "no merge base with " + def + ", so no golden test was chosen"
	}
	changed, err := gitText(root, "diff", "--name-only", "-z", base)
	if err != nil {
		return nil, "the change since " + def + " cannot be read, so no golden test was chosen"
	}
	untracked, _ := gitText(root, "ls-files", "--others", "--exclude-standard", "-z")
	seen := map[string]bool{}
	var out []string
	for _, p := range strings.Split(changed+"\x00"+untracked, "\x00") {
		dir := ""
		switch {
		case strings.Contains(p, "/testdata/"):
			dir = p[:strings.Index(p, "/testdata/")]
		case strings.HasSuffix(p, ".go"):
			dir = filepath.ToSlash(filepath.Dir(p))
		default:
			continue
		}
		abs := filepath.Join(root, filepath.FromSlash(dir))
		if _, ok := dirs[abs]; ok && !seen[abs] {
			seen[abs] = true
			out = append(out, abs)
		}
	}
	slices.Sort(out)
	return out, ""
}

// gitText runs git in root and returns its output, trimmed.
func gitText(root string, args ...string) (string, error) {
	root, err := gitutil.RefuseHeldLane(root, args)
	if err != nil {
		return "", err
	}
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// selectGoldens is the golden tests of every package a change touches, and,
// of each touched package outside skip and long, every test, since a quick
// package's whole run costs seconds and a test of it that a lane's own gated
// run did not name fails there rather than an hour into a preflight
// (iss-2612052215167256). A note says when the change could not be read.
func selectGoldens(root string, skip, long []string) (selection, string, error) {
	dirs, err := testFiles(root)
	if err != nil {
		return selection{}, "", err
	}
	got := selection{byPackage: map[string][]string{}, whole: map[string]bool{}}
	pkgs, note := changedPackages(root, dirs)
	for _, dir := range pkgs {
		pkg, err := packagePath(root, dir)
		if err != nil {
			return selection{}, "", err
		}
		var names []string
		if slices.Contains(skip, pkg) || slices.Contains(long, pkg) {
			names, err = goldenTests(dirs[dir])
		} else {
			names, err = allTests(dirs[dir])
			got.whole[pkg] = true
		}
		if err != nil {
			return selection{}, "", err
		}
		if len(names) == 0 {
			continue
		}
		got.names = append(got.names, names...)
		got.packages = append(got.packages, pkg)
		got.byPackage[pkg] = names
	}
	slices.Sort(got.names)
	got.names = slices.Compact(got.names)
	return got, note, nil
}

// allTests names every go test function in one package's test files.
func allTests(files []string) ([]string, error) {
	fset := token.NewFileSet()
	var out []string
	for _, f := range files {
		file, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil && isTestFunc(fn) {
				out = append(out, fn.Name.Name)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// precheckSelection is what precheck's own run hands go test: the audits of
// every package outside skip, the golden tests of every changed package,
// skipped or not, and every test of a changed package outside skip and long,
// with a note when the change could not be read.
func precheckSelection(root string, skip, long []string) (selection, string, error) {
	audits, err := selectAudits(root, skip)
	if err != nil {
		return selection{}, "", err
	}
	goldens, note, err := selectGoldens(root, skip, long)
	if err != nil {
		return selection{}, "", err
	}
	for pkg, names := range goldens.byPackage {
		audits.byPackage[pkg] = slices.Compact(slices.Sorted(slices.Values(append(audits.byPackage[pkg], names...))))
		if !slices.Contains(audits.packages, pkg) {
			audits.packages = append(audits.packages, pkg)
		}
	}
	audits.names = slices.Compact(slices.Sorted(slices.Values(append(audits.names, goldens.names...))))
	slices.Sort(audits.packages)
	audits.whole = goldens.whole
	return audits, note, nil
}
