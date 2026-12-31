package gitutil_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// takesTheLook marks a place whose function calls RefuseHeldLane, HeldLane or
// LazyFetchGuard before it starts anything, and keeps the folder the look
// answers with, which is where it starts it.
const takesTheLook = ""

// placesThatStartGit is every place in abcd that starts git, or a program that
// runs git for it, without this package's runners: each takes the same look,
// or says why it never runs in a lane a fenced launch holds.
var placesThatStartGit = map[string]string{
	"cmd/ci-macos-standin.ghOnce":               "runs only as a step of the release workflow on the forge's runner, where gh reads one address of the forge's API, given in full, so it reads no repository",
	"cmd/precheck-audits.gitText":               takesTheLook,
	"cmd/record-slug-rename.gitMove":            takesTheLook,
	"cmd/record-slug-rename.gitStage":           takesTheLook,
	"internal/adapter/gitleaks.run":             "runs the scanner in a temporary folder it has just made, over a copy of one text, in no repository",
	"internal/adapter/scanner.configListing":    takesTheLook,
	"internal/core/ahoy.runGit":                 takesTheLook,
	"internal/core/claim.personalGitContext":    takesTheLook,
	"internal/core/dogfood.export":              takesTheLook,
	"internal/core/dogfood.hasCommit":           takesTheLook,
	"internal/core/dogfood.lsRemoteGit":         "asks a remote from a folder of the dogfood store, with git's search stopped at the folder above, so it reads no repository",
	"internal/core/github.runContext":           takesTheLook,
	"internal/core/identity.WriteLocal":         takesTheLook,
	"internal/core/identity.gitConfig":          takesTheLook,
	"internal/core/identity.gitConfigScope":     takesTheLook,
	"internal/core/identity.listIdentityConfig": takesTheLook,
	"internal/core/identity.stampedIdentity":    takesTheLook,
	"internal/core/lab.checkHooks":              "reads the settings of a lab's own snapshot, a clone in the lab store, which no launch is given as its worktree",
	"internal/core/landing.gh":                  takesTheLook,
	"internal/core/landing.makePreflight":       takesTheLook,
	"internal/core/launch.checkIgnoredStrict":   takesTheLook,
	"internal/core/launch/reland.runScript":     takesTheLook,
	"internal/core/matrix.checkIgnore":          takesTheLook,
	"internal/core/matrix.gitRawEnvCtx":         takesTheLook,
	"internal/core/matrix.reviewGit":            takesTheLook,
	"internal/core/runner.readStageGit":         takesTheLook,
	"internal/core/runner.run":                  "starts the agent's harness, which the fence itself holds: a git the agent runs is the launch's own",
	"internal/core/runner.start":                "starts abcd's own waiter for a fenced launch, in an answer folder outside every checkout: what git the waiter runs, it runs through this package's runners, in the checkout abcd runs in",
	"internal/core/source.corpusGit":            "runs in the sources corpus, a repository of its own that is refused inside any other checkout",
	"internal/core/spotcheck.storeGit":          takesTheLook,
	"internal/core/writewall.settingsGit":       "reads one settings file given by --file, has git expand one path value handed to it with -c, and asks where its system settings file is, all from the filesystem root with no inherited repository variable, so it reads no repository",
	"internal/surface/cli.runHost":              takesTheLook,
	"internal/testreuse.gitOutput":              takesTheLook,
	"internal/testreuse.treeNotCommit":          takesTheLook,
}

// gitEnvironments are this package's helpers that build git's environment and
// pins. A function that starts a program and uses one starts git, or a program
// it expects to run git.
var gitEnvironments = []string{"IsolatedEnv", "ScrubbedEnv", "ExecPins", "AsStoredEnv", "NetEnviron", "LazyFetchGuard"}

// programsThatRunGit are named beside a start of a program that runs git in
// the folder it is started in.
var programsThatRunGit = []string{`"git"`, `"gh"`}

// TestEveryPlaceThatStartsGitOutsideThePackageIsListed: placesThatStartGit
// names exactly the functions that start git without this package's runners,
// and each that says it takes the look does.
//
// A function counts where it starts a program and names git or gh, or uses a
// helper that builds git's environment, its own package's wrappers of one
// included. A script that runs git, started with an environment of its own and
// no such name beside it, is not seen.
func TestEveryPlaceThatStartsGitOutsideThePackageIsListed(t *testing.T) {
	found := map[string]bool{} // place -> takes the look
	root := filepath.Join("..", "..")
	byDir := map[string][]*ast.File{}
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if rel == "internal/gitutil" || rel == "internal/gittest" || d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
			if err != nil {
				return err
			}
			byDir[path.Dir(rel)] = append(byDir[path.Dir(rel)], f)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for dir, files := range byDir {
		for name, looks := range gitStarters(files) {
			found[dir+"."+name] = looks
		}
	}
	for _, place := range slices.Sorted(maps.Keys(found)) {
		reason, listed := placesThatStartGit[place]
		switch {
		case !listed:
			t.Errorf("%s starts git without this package's runners: take the look (RefuseHeldLane) and list it, or list why it never runs in a held lane", place)
		case reason == takesTheLook && !found[place]:
			t.Errorf("%s is listed as taking the look and does not", place)
		case reason != takesTheLook && found[place]:
			t.Errorf("%s takes the look, and is listed with a reason it need not", place)
		}
	}
	for _, place := range slices.Sorted(maps.Keys(placesThatStartGit)) {
		if _, ok := found[place]; !ok {
			t.Errorf("%s is listed and starts no git", place)
		}
	}
}

// placeUse is what one function, or one package variable's initialiser, uses.
type placeUse struct {
	starts, git, env, looks bool
	calls                   []string
}

// gitStarters are the functions of one package that start git, each with
// whether it takes the look.
func gitStarters(files []*ast.File) map[string]bool {
	uses := map[string]*placeUse{}
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Body != nil {
					uses[d.Name.Name] = usesOf(uses[d.Name.Name], d.Body)
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if v, ok := s.(*ast.ValueSpec); ok {
						for i, value := range v.Values {
							uses[v.Names[min(i, len(v.Names)-1)].Name] = usesOf(nil, value)
						}
					}
				}
			}
		}
	}
	// A wrapper that builds an environment and starts nothing gives it to
	// whoever calls it.
	var env func(name string, seen map[string]bool) bool
	env = func(name string, seen map[string]bool) bool {
		u := uses[name]
		if u == nil || seen[name] {
			return false
		}
		seen[name] = true
		return u.env || slices.ContainsFunc(u.calls, func(c string) bool {
			callee := uses[c]
			return callee != nil && !callee.starts && env(c, seen)
		})
	}
	out := map[string]bool{}
	for name, u := range uses {
		if u.starts && (u.git || env(name, map[string]bool{})) {
			out[name] = u.looks
		}
	}
	return out
}

func usesOf(u *placeUse, body ast.Node) *placeUse {
	if u == nil {
		u = &placeUse{}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if folder, ok := n.Lhs[0].(*ast.Ident); ok && folder.Name != "_" && len(n.Rhs) == 1 && isLook(n.Rhs[0]) {
				u.looks = true
			}
		case *ast.BasicLit:
			u.git = u.git || slices.Contains(programsThatRunGit, n.Value)
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok {
				u.starts = u.starts || id.Name == "Exec"
				u.calls = append(u.calls, id.Name)
			}
		case *ast.SelectorExpr:
			pkg, _ := n.X.(*ast.Ident)
			if pkg == nil {
				break
			}
			switch pkg.Name + "." + n.Sel.Name {
			case "exec.Command", "exec.CommandContext", "runner.Exec":
				u.starts = true
			}
			u.env = u.env || pkg.Name == "gitutil" && slices.Contains(gitEnvironments, n.Sel.Name)
		}
		return true
	})
	return u
}

// isLook reports whether e calls the look.
func isLook(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "gitutil" && slices.Contains([]string{"RefuseHeldLane", "HeldLane", "LazyFetchGuard"}, sel.Sel.Name)
}
