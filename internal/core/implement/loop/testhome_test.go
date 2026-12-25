package loop

// testhome_test.go guards the home folder a test writes below. A test writes
// the person's settings files under HOME (a global git config, abcd's machine
// config), and HOME is the account's own folder until a fixture moves it, so
// every such write takes its folder from testHome.

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// processHome is HOME as the test process started: set before any test, and
// TestMain, runs.
var processHome = os.Getenv("HOME")

// testHome is HOME for a test that writes below it. It fails the test, before
// anything is written, unless HOME is a folder of the test's own (ownHome):
// call it after the fixture that moves HOME.
func testHome(t testing.TB) string {
	t.Helper()
	home := os.Getenv("HOME")
	if err := ownHome(home); err != nil {
		t.Fatalf("nothing is written below HOME: %v", err)
	}
	return home
}

// ownHome is why a test may not write below home, nil where it may: home is
// set, is not the folder the test process started with, and lies below the
// temporary folder, links resolved on both sides.
func ownHome(home string) error {
	if home == "" {
		return errors.New("HOME is empty")
	}
	info, err := os.Stat(home)
	if err != nil {
		return fmt.Errorf("HOME cannot be read: %w", err)
	}
	if was, err := os.Stat(processHome); err == nil && os.SameFile(info, was) {
		return errors.New("HOME is the one the test process started with")
	}
	real, err := filepath.EvalSymlinks(home)
	if err != nil {
		return fmt.Errorf("HOME cannot be resolved: %w", err)
	}
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return fmt.Errorf("the temporary folder cannot be resolved: %w", err)
	}
	rel, err := filepath.Rel(tmp, real)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return errors.New("HOME is not below the temporary folder")
	}
	return nil
}

// TestAHomeNoTestMayWriteBelowIsRefused: the folder the process started with,
// and one outside the temporary folder, a link to one included, are refused.
// Nothing is written below any of them.
func TestAHomeNoTestMayWriteBelowIsRefused(t *testing.T) {
	own, err := os.MkdirTemp("", "abcd-testhome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(own) })
	outward := filepath.Join(own, "outward")
	if err := os.Symlink(string(os.PathSeparator), outward); err != nil {
		t.Skip("no links here:", err)
	}
	for name, home := range map[string]string{
		"empty":                             "",
		"the process's own":                 processHome,
		"outside the temporary folder":      string(os.PathSeparator),
		"a link that leaves it":             outward,
		"the temporary folder itself":       os.TempDir(),
		"a folder that is not there at all": filepath.Join(own, "absent"),
	} {
		if err := ownHome(home); err == nil {
			t.Errorf("%s (%q) is taken for a test's own home", name, home)
		}
	}
	if err := ownHome(own); err != nil {
		t.Errorf("a folder below the temporary one is refused: %v", err)
	}
}

// homeReads are the places in the package's test files that read HOME without
// testHome, counted by file and function. Each only reads the path: nothing is
// written below it there.
var homeReads = map[string]int{
	"announce_test.go runHolderID":                                               1,
	"budget_test.go TestTheQuotaQueryHasADeadlineAndItsErrorIsHomeRedacted":      1,
	"drain_bundle_one_test.go bundleOneSnapshot":                                 1,
	"drain_unreadable_test.go TestAWorktreeOutsideHomeIsNamedByAPathAShellTakes": 1,
	"drivestate_test.go TestTheCheckoutBlocksKindAndCountReadWithoutTheSentence": 1,
	"drivestate_test.go TestTheDriveStateFileIsWholeAndVersioned":                1,
	"escalate_drive_test.go TestARunnerRoutesNoteIsMaskedWhenStored":             1,
	"fixtureworld_test.go TestACopiedWorldIsTheTestsOwn":                         1,
	"lane_test.go TestTheWorktreeStepMakesTheLaneWorktreeTheCallersAlone":        1,
	"lane_test.go TestTheWorktreeStepMakesTheStoreTheCallersAlone":               1,
	"lane_test.go TestTheWorktreeStepRefusesAPathThatCouldEscapeTheStore":        1,
	"receipt_refusal_echo_test.go TestReceiptRefusalsDoNotEchoThePayload":        2,
	"reservation_test.go asHomeOf":                                               1,
	"runner_pause_test.go TestTheStderrLineIsRedactedAndBounded":                 1,
	"terminal_longrun_test.go TestEvidenceHoldsNoSecretOrPath":                   1,
	// The guard's own two.
	"testhome_test.go processHome": 1,
	"testhome_test.go testHome":    1,
}

// TestEveryReadOfHomeInTheTestsIsKnown: os.Getenv("HOME"), os.LookupEnv of it
// and os.UserHomeDir occur in the package's test files only where homeReads
// says, so a new use fails here until somebody has looked at it: a write below
// HOME takes testHome, and a read is listed.
func TestEveryReadOfHomeInTheTestsIsKnown(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("the package's test files: %v %v", files, err)
	}
	found := map[string]int{}
	fset := token.NewFileSet()
	for _, name := range files {
		file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			where := name + " " + declName(decl)
			ast.Inspect(decl, func(n ast.Node) bool {
				if readsHome(n) {
					found[where]++
				}
				return true
			})
		}
	}
	if !maps.Equal(found, homeReads) {
		for where, n := range found {
			if homeReads[where] != n {
				t.Errorf("%s reads HOME %d time(s), and homeReads lists %d: a write below HOME takes testHome(t), and a read is listed", where, n, homeReads[where])
			}
		}
		for where := range homeReads {
			if found[where] == 0 {
				t.Errorf("%s is listed in homeReads and reads HOME no more", where)
			}
		}
	}
}

// declName is the function a top-level declaration declares, or the first name
// its var or const does.
func declName(decl ast.Decl) string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return d.Name.Name
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			if v, ok := spec.(*ast.ValueSpec); ok {
				return v.Names[0].Name
			}
		}
	}
	return "declaration"
}

// readsHome reports whether n reads the home folder: os.UserHomeDir, or
// os.Getenv or os.LookupEnv of "HOME".
func readsHome(n ast.Node) bool {
	inOS := func(e ast.Expr) (string, bool) {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			return "", false
		}
		x, ok := sel.X.(*ast.Ident)
		return sel.Sel.Name, ok && x.Name == "os"
	}
	switch v := n.(type) {
	case *ast.SelectorExpr:
		name, ok := inOS(v)
		return ok && name == "UserHomeDir"
	case *ast.CallExpr:
		name, ok := inOS(v.Fun)
		if !ok || (name != "Getenv" && name != "LookupEnv") || len(v.Args) != 1 {
			return false
		}
		lit, ok := v.Args[0].(*ast.BasicLit)
		return ok && lit.Value == `"HOME"`
	}
	return false
}
