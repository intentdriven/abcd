package gittest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A fresh home gets a telemetry child from the go command, which may write there
// while the test removes it (iss-2609092116378524). The September repair left
// no check, and a new test brought the fault back, so this audit reads every
// test file under internal/ and cmd/ and refuses a function that gives a
// temporary folder as HOME and then starts a real go without GoTelemetryOff.
//
// A real go is exec.Command or exec.CommandContext of "go", or of what
// exec.LookPath("go") answered in the same function, and a call handed that
// answer. A temporary folder is what t.TempDir or os.MkdirTemp answers, a
// filepath.Join of one, or a variable given either in the function. It is HOME
// through t.Setenv or os.Setenv, or an environment entry "HOME=" + folder. The
// switch is a call of GoTelemetryOff, or of abcdhome's noTelemetry (that
// package's tests cannot import this one), written after the home is given and
// before the go starts. Env does not count: it switches off only the first home
// of a test.
//
// A go counts where it runs: at Run, Output, CombinedOutput or Start of the
// command variable, so an environment set on the command after it is built is
// read; a command never run there, at the line that last set its Env.
//
// It reads one function at a time, in the order written, and so does not catch:
//   - a second temporary home given in one function after the switch for the
//     first, since only the first home a function gives is read;
//   - a home given in one function and a go started in another (a fixture that
//     moves HOME, such as the drive world's);
//   - a go a script, a shell line or the code under test starts, the go named
//     only inside a string among them;
//   - a home held in a struct field, or answered by a helper;
//   - an environment built by a helper (`plainEnv(home)`).
func TestNoTestHandsAGoATemporaryHomeWithTelemetryOn(t *testing.T) {
	root := filepath.Join("..", "..")
	covered := 0
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, "_test.go") {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			found, ok := goHomeFindings(t, filepath.ToSlash(rel), src)
			covered += ok
			for _, f := range found {
				t.Error(f)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// The helper's own test and the stand-in environment's both do what is
	// read for, with the switch; finding neither means the reading broke.
	if covered < 2 {
		t.Fatalf("found %d functions that give a go a temporary home and switch telemetry off; the audit is reading nothing", covered)
	}
}

// goHomeFindings reads one test file: a finding for each function that starts a
// go under a temporary HOME with telemetry on, and how many do so with the
// switch in place.
func goHomeFindings(t *testing.T, name string, src []byte) (findings []string, covered int) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		home, starts, offs := goHomeUses(fn.Body)
		if !home.IsValid() {
			continue
		}
		safe := false
		for _, start := range starts {
			if start < home {
				continue
			}
			if slices.ContainsFunc(offs, func(off *ast.CallExpr) bool { return off.End() > home && off.Pos() < start }) {
				safe = true
				continue
			}
			findings = append(findings, name+":"+strconv.Itoa(fset.Position(start).Line)+": "+fn.Name.Name+
				" starts a go under the temporary HOME given at line "+strconv.Itoa(fset.Position(home).Line)+
				" with telemetry on; call gittest.GoTelemetryOff(t, env) before it, with the environment that go gets")
			safe = false
			break
		}
		if safe {
			covered++
		}
	}
	return findings, covered
}

// goHomeUses is, for one function body, where it first gives a temporary folder
// as HOME, where it starts a real go, and its calls that switch telemetry off.
func goHomeUses(body *ast.BlockStmt) (home token.Pos, starts []token.Pos, offs []*ast.CallExpr) {
	temps, gos := map[string]bool{}, map[string]bool{}
	// cmds are the variables holding a go command not yet seen to run, each with
	// where it was built or its Env last set; bound are the exec calls they took.
	cmds, ran := map[string]token.Pos{}, map[string]bool{}
	bound := map[*ast.CallExpr]bool{}
	given := func(at token.Pos) {
		if !home.IsValid() || at < home {
			home = at
		}
	}
	isGo := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return isString(e, "go") || ok && gos[id.Name]
	}
	goCommand := func(call *ast.CallExpr) bool {
		switch calleeName(call) {
		case "exec.Command":
			return len(call.Args) > 0 && isGo(call.Args[0])
		case "exec.CommandContext":
			return len(call.Args) > 1 && isGo(call.Args[1])
		}
		return false
	}
	// dropped lets go of a variable given something else: a go command in it
	// that never ran counts where it stood.
	dropped := func(name string) {
		if at, ok := cmds[name]; ok && !ran[name] {
			starts = append(starts, at)
		}
		delete(cmds, name)
		delete(ran, name)
	}
	assign := func(lhs []ast.Expr, rhs []ast.Expr, end token.Pos) {
		for _, l := range lhs {
			if sel, ok := l.(*ast.SelectorExpr); ok && sel.Sel.Name == "Env" {
				if x, ok := sel.X.(*ast.Ident); ok {
					if _, held := cmds[x.Name]; held {
						cmds[x.Name] = end
					}
				}
			}
		}
		for i, r := range rhs {
			// `dir, err := os.MkdirTemp(…)`: the first name takes the answer.
			id, ok := lhs[i].(*ast.Ident)
			if !ok {
				continue
			}
			if isTempFolder(r, temps) {
				temps[id.Name] = true
			}
			call, ok := r.(*ast.CallExpr)
			if ok && calleeName(call) == "exec.LookPath" && len(call.Args) == 1 && isString(call.Args[0], "go") {
				gos[id.Name] = true
			}
			dropped(id.Name)
			if ok && goCommand(call) {
				cmds[id.Name] = call.Pos()
				bound[call] = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			assign(n.Lhs, n.Rhs, n.End())
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(n.Names))
			for i, id := range n.Names {
				names[i] = id
			}
			assign(names, n.Values, n.End())
		case *ast.BinaryExpr:
			if n.Op == token.ADD && isString(n.X, "HOME=") && isTempFolder(n.Y, temps) {
				given(n.Pos())
			}
		case *ast.CallExpr:
			callee := calleeName(n)
			pkg, last, dotted := strings.Cut(callee, ".")
			if !dotted {
				pkg, last = "", callee
			}
			_, held := cmds[pkg]
			switch {
			case last == "Setenv" && len(n.Args) == 2 && isString(n.Args[0], "HOME") && isTempFolder(n.Args[1], temps):
				given(n.Pos())
			case last == "GoTelemetryOff" || last == "noTelemetry":
				offs = append(offs, n)
			case held && slices.Contains([]string{"Run", "Output", "CombinedOutput", "Start"}, last):
				starts = append(starts, n.Pos())
				ran[pkg] = true
			case goCommand(n):
				if !bound[n] {
					starts = append(starts, n.End())
				}
			// Reading the path, or saying it, starts nothing.
			case slices.Contains([]string{"exec", "strings", "filepath", "os", "fmt", "errors", "slices", "t"}, pkg):
			case pkg == "" && (last == "append" || last == "len"):
			default:
				if slices.ContainsFunc(n.Args, func(a ast.Expr) bool {
					id, ok := a.(*ast.Ident)
					return ok && gos[id.Name]
				}) {
					starts = append(starts, n.End())
				}
			}
		}
		return true
	})
	for name := range cmds {
		dropped(name)
	}
	slices.Sort(starts)
	return home, starts, offs
}

// calleeName is the name a call is written by: f, or x.f.
func calleeName(call *ast.CallExpr) string {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			return x.Name + "." + f.Sel.Name
		}
		return "." + f.Sel.Name
	}
	return ""
}

// isString reports whether e is the string literal want.
func isString(e ast.Expr, want string) bool {
	lit, ok := e.(*ast.BasicLit)
	return ok && lit.Value == strconv.Quote(want)
}

// isTempFolder reports whether e names a temporary folder: a variable in temps,
// t.TempDir(), os.MkdirTemp(…), or a filepath.Join that starts at one.
func isTempFolder(e ast.Expr, temps map[string]bool) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return temps[e.Name]
	case *ast.CallExpr:
		switch name := calleeName(e); {
		case strings.HasSuffix(name, ".TempDir") && name != "os.TempDir", name == "os.MkdirTemp":
			return true
		case name == "filepath.Join" && len(e.Args) > 0:
			return isTempFolder(e.Args[0], temps)
		}
	}
	return false
}

// The audit's cases: what it refuses, and what it passes.
func TestTheTemporaryHomeAuditsCases(t *testing.T) {
	const head = "package p\nfunc TestX(t *testing.T) {\n"
	for name, c := range map[string]struct {
		body    string
		refused bool
	}{
		"an environment entry, a go by name": {`home := t.TempDir()
			c := exec.Command("go", "env"); c.Env = []string{"HOME=" + home}`, true},
		"the looked-up go handed on": {`goBin, err := exec.LookPath("go")
			home, cache := t.TempDir(), t.TempDir()
			env := []string{"HOME=" + home, "XDG_CACHE_HOME=" + cache}
			testEnv(env, goBin)`, true},
		"Setenv, then a go": {`home := filepath.Join(t.TempDir(), "h")
			t.Setenv("HOME", home)
			exec.CommandContext(ctx, "go", "build")`, true},
		"a made folder": {`dir, err := os.MkdirTemp("", "h")
			os.Setenv("HOME", dir)
			exec.Command("go", "version")`, true},
		"gittest.Env is no switch": {`t.Setenv("HOME", t.TempDir())
			gittest.Env(t)
			exec.Command("go", "version")`, true},
		"the switch before another home": {`gittest.GoTelemetryOff(t, os.Environ())
			t.Setenv("HOME", t.TempDir())
			exec.Command("go", "version")`, true},
		"the environment set after the command is built": {`dir := t.TempDir()
			cmd := exec.Command("go", "test")
			cmd.Env = append(os.Environ(), "HOME="+dir)
			out, err := cmd.CombinedOutput()`, true},
		"HOME moved after the command is built": {`cmd := exec.Command("go", "test")
			t.Setenv("HOME", t.TempDir())
			cmd.Run()`, true},
		"a command built here and run elsewhere": {`home := t.TempDir()
			cmd := exec.Command("go", "env")
			cmd.Env = []string{"HOME=" + home}
			run(cmd)`, true},
		"an environment written in the call": {`goBin, _ := exec.LookPath("go")
			testEnv([]string{"HOME=" + t.TempDir()}, goBin)`, true},
		"switched off between Env and Run": {`cmd := exec.Command("go", "env")
			cmd.Env = []string{"HOME=" + t.TempDir()}
			gittest.GoTelemetryOff(t, cmd.Env)
			cmd.Run()`, false},
		"the variable given another program": {`cmd := exec.Command("go", "env")
			cmd.Run()
			t.Setenv("HOME", t.TempDir())
			cmd = exec.Command("git", "init")
			cmd.Run()`, false},
		"switched off": {`home := t.TempDir()
			env := []string{"HOME=" + home}
			gittest.GoTelemetryOff(t, env)
			c := exec.Command("go", "env"); c.Env = env`, false},
		"the go asked before the home moves": {`exec.Command("go", "env", "GOCACHE")
			t.Setenv("HOME", t.TempDir())`, false},
		"a stand-in go": {`home := t.TempDir()
			c := exec.Command(filepath.Join(home, "go")); c.Env = []string{"HOME=" + home}`, false},
		"the go only looked for": {`p, _ := exec.LookPath("go")
			strings.HasPrefix(p, "/usr/")
			run([]string{"HOME=" + t.TempDir()})`, false},
		"a home that is not temporary": {`t.Setenv("HOME", "/h")
			exec.Command("go", "version")`, false},
	} {
		found, _ := goHomeFindings(t, "x_test.go", []byte(head+c.body+"\n}\n"))
		if refused := len(found) > 0; refused != c.refused {
			t.Errorf("%s: refused %v, want %v: %v", name, refused, c.refused, found)
		}
	}
	found, _ := goHomeFindings(t, "x_test.go", []byte(head+"t.Setenv(\"HOME\", t.TempDir())\nexec.Command(\"go\")\n}\n"))
	if len(found) != 1 || !strings.HasPrefix(found[0], "x_test.go:4: TestX ") || !strings.Contains(found[0], "gittest.GoTelemetryOff") {
		t.Errorf("a finding does not name the file, the line, the function and the helper: %q", found)
	}
}
