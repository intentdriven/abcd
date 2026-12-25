package abcdhome

// The stand-in home of a go test typed past the load gate, and what no
// stand-in HOME moves (iss-2612232316506102).

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const standInPath = "/a-test-must-set-its-own-HOME"

// plainEnv is the environment of a terminal whose HOME is home: none of what a
// gate or a stand-in puts there.
func plainEnv(home string) []string {
	drop := []string{"HOME", "GOCACHE", "GOMODCACHE", "GOPATH", "GOENV", "XDG_CACHE_HOME",
		PersonHomeEnv, StageHomeEnv, "ABCD_TEST_HOME", "ABCD_LOAD_CHECK_HOME", "ABCD_TEST_PROBE"}
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(drop, name) && !strings.HasPrefix(name, "GIT_CONFIG_") {
			env = append(env, kv)
		}
	}
	return append(env, "HOME="+home)
}

// plainProbe starts the probe with a plain go test under HOME home, in its
// print mode, which only reads.
func plainProbe(t *testing.T, home string, more ...string) (out string, goFolders map[string]string) {
	t.Helper()
	env := append(plainEnv(home), more...)
	ask := exec.Command("go", "env", "-json", "GOCACHE", "GOMODCACHE", "GOPATH", "GOENV")
	ask.Env = env
	raw, err := ask.Output()
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &goFolders); err != nil {
		t.Fatal(err)
	}
	run := exec.Command("go", "test", "-trimpath", "-count=1", "-run", "^TestStandInProbe$", "-v", ".")
	run.Env = append(env, "ABCD_TEST_PROBE=print")
	got, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("%v:\n%s", err, got)
	}
	return string(got), goFolders
}

// accountsHome is the home the account database names for whoever runs this.
func accountsHome(t *testing.T) string {
	t.Helper()
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	return u.HomeDir
}

// noTelemetry keeps the go command from starting a telemetry program of its
// own under the config folder config, which would write as it is removed.
func noTelemetry(t *testing.T, config string) {
	t.Helper()
	dir := filepath.Join(config, "go", "telemetry")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mode"), []byte("off"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAPlainGoTestRunsUnderTheStandInHome: started with the account's own
// HOME, the test finds the stand-in, Go's folders where the real home had them
// and none of the XDG folders that lead back.
func TestAPlainGoTestRunsUnderTheStandInHome(t *testing.T) {
	account := accountsHome(t)
	config := t.TempDir()
	noTelemetry(t, config)
	out, folders := plainProbe(t, account, "XDG_CONFIG_HOME="+config,
		"XDG_DATA_HOME="+t.TempDir(), "XDG_STATE_HOME="+t.TempDir(),
		"XDG_BIN_HOME="+t.TempDir(), "GIT_CONFIG_GLOBAL="+filepath.Join(t.TempDir(), "own"),
		"CLAUDE_CONFIG_DIR="+t.TempDir(), "GH_CONFIG_DIR="+t.TempDir())
	for _, want := range []string{
		"XDG_CONFIG_HOME unset",
		"XDG_DATA_HOME unset",
		"XDG_STATE_HOME unset",
		"XDG_BIN_HOME unset",
		"GIT_CONFIG_GLOBAL unset",
		"CLAUDE_CONFIG_DIR unset",
		"GH_CONFIG_DIR unset",
		"HOME=" + standInPath,
		"MachineHome=" + standInPath + " err=false",
		"GOCACHE=" + folders["GOCACHE"],
		"GOMODCACHE=" + folders["GOMODCACHE"],
		"GOPATH=" + folders["GOPATH"],
		"GOENV=" + folders["GOENV"],
		"ABCD_LOAD_CHECK_HOME=" + account,
	} {
		if !strings.Contains(out, "PROBE "+want+"\n") {
			t.Errorf("the probe did not say %q:\n%s", want, out)
		}
	}
}

// TestAPlainGoTestKeepsAHomeThatIsNotTheAccounts: a HOME a test or a walled
// stage chose stands.
func TestAPlainGoTestKeepsAHomeThatIsNotTheAccounts(t *testing.T) {
	home := t.TempDir()
	// The go command makes its cache and module folders under this home, and
	// the module cache it writes is read-only, so the three are kept outside it.
	cache := exec.Command("go", "env", "GOCACHE", "GOMODCACHE", "GOPATH")
	raw, err := cache.Output()
	if err != nil {
		t.Fatal(err)
	}
	folders := strings.Split(strings.TrimSpace(string(raw)), "\n")
	// The go command's telemetry starts a program of its own under a fresh home,
	// which would write into it as the folder is removed.
	for _, config := range []string{"Library/Application Support", ".config"} {
		noTelemetry(t, filepath.Join(home, filepath.FromSlash(config)))
	}
	run := exec.Command("go", "test", "-trimpath", "-count=1", "-run", "^TestStandInProbe$", "-v", ".")
	run.Env = append(plainEnv(home), "ABCD_TEST_PROBE=print",
		"GOCACHE="+folders[0], "GOMODCACHE="+folders[1], "GOPATH="+folders[2])
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	if !strings.Contains(string(out), "PROBE HOME="+home+"\n") {
		t.Errorf("the test's HOME is not the one it was started with:\n%s", out)
	}
}

// TestMachineHomeRefusesTheAccountsHomeUnderATest: the two names a walled
// stage sets would lead a test back to the person's home, whatever HOME holds.
func TestMachineHomeRefusesTheAccountsHomeUnderATest(t *testing.T) {
	stage, account := t.TempDir(), accountsHome(t)
	t.Setenv("HOME", stage)
	t.Setenv(StageHomeEnv, stage)
	t.Setenv(PersonHomeEnv, account)
	got, err := MachineHome()
	if err == nil || got != stage {
		t.Fatalf("MachineHome = %q, %v; want an error and the process's own %q", got, err, stage)
	}
}

// homeAsks are the places file asks for the person's home folder:
// os.UserHomeDir, os.UserConfigDir, HOME read from the environment, and an
// account record's HomeDir.
func homeAsks(fset *token.FileSet, file *ast.File) []string {
	var found []string
	ast.Inspect(file, func(n ast.Node) bool {
		var what string
		switch n := n.(type) {
		case *ast.SelectorExpr:
			x, _ := n.X.(*ast.Ident)
			switch {
			case x != nil && x.Name == "os" && (n.Sel.Name == "UserHomeDir" || n.Sel.Name == "UserConfigDir"):
				what = "os." + n.Sel.Name
			case n.Sel.Name == "HomeDir":
				what = ".HomeDir"
			}
		case *ast.CallExpr:
			fun, _ := n.Fun.(*ast.SelectorExpr)
			if fun == nil || len(n.Args) != 1 || (fun.Sel.Name != "Getenv" && fun.Sel.Name != "LookupEnv") {
				return true
			}
			if lit, ok := n.Args[0].(*ast.BasicLit); ok && lit.Value == strconv.Quote("HOME") {
				what = fun.Sel.Name + `("HOME")`
			}
		}
		if what != "" {
			p := fset.Position(n.Pos())
			found = append(found, p.Filename+":"+strconv.Itoa(p.Line)+" "+what)
		}
		return true
	})
	return found
}

// TestPackagesThatDoNotLinkAbcdhomeAskForNoHome: the stand-in of a plain go
// test is set by this package's init, so it does not reach a test binary that
// links no abcdhome. This lists those packages and holds that neither they nor
// what they import from this module asks for the home folder. A program one of
// their tests starts, git among them, is outside what this can see.
func TestPackagesThatDoNotLinkAbcdhomeAskForNoHome(t *testing.T) {
	const module, this = "github.com/intentdriven/abcd", "github.com/intentdriven/abcd/internal/abcdhome"
	root := filepath.Join("..", "..")
	ctxt := build.Default
	ctxt.BuildTags = []string{"smoke", "coldreading"}
	pkgs := map[string]*build.Package{}
	err := filepath.WalkDir(root, func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if name := d.Name(); dir != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata") {
			return filepath.SkipDir
		}
		p, err := ctxt.ImportDir(dir, 0)
		var none *build.NoGoError
		if errors.As(err, &none) {
			return nil
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			return err
		}
		pkgs[module+"/"+filepath.ToSlash(rel)] = p
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// reached is every module package the named imports bring into a binary.
	var reach func(seen map[string]bool, imports []string)
	reach = func(seen map[string]bool, imports []string) {
		for _, path := range imports {
			if p := pkgs[path]; p != nil && !seen[path] {
				seen[path] = true
				reach(seen, p.Imports)
			}
		}
	}
	var unlinked []string
	scan := map[string]bool{}
	for path, p := range pkgs {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
			continue
		}
		seen := map[string]bool{}
		reach(seen, append(append([]string{path}, p.TestImports...), p.XTestImports...))
		if seen[this] {
			continue
		}
		unlinked = append(unlinked, strings.TrimPrefix(path, module+"/"))
		for dep := range seen {
			scan[dep] = true
		}
	}
	slices.Sort(unlinked)
	t.Logf("%d test packages link no abcdhome: %s", len(unlinked), strings.Join(unlinked, " "))
	if len(unlinked) == 0 || slices.Contains(unlinked, "internal/surface/cli") {
		t.Fatalf("the list is not to be believed: %v", unlinked)
	}
	fset := token.NewFileSet()
	for path := range scan {
		p := pkgs[path]
		for _, name := range append(append(append([]string{}, p.GoFiles...), p.TestGoFiles...), p.XTestGoFiles...) {
			file, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, ask := range homeAsks(fset, file) {
				t.Errorf("%s: asks for the home folder in a test binary the stand-in does not reach; import internal/abcdhome in its tests, or do not ask", ask)
			}
		}
	}
	planted, err := parser.ParseFile(fset, "planted.go", `package p
import ("os"; "os/user")
func f() {
	os.UserHomeDir(); os.UserConfigDir(); os.Getenv("HOME"); os.LookupEnv("HOME")
	u, _ := user.Current(); _ = u.HomeDir
}`, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := homeAsks(fset, planted); len(got) != 5 {
		t.Errorf("the finder sees %d of the five ways to ask: %v", len(got), got)
	}
}
