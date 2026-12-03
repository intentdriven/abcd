package lint_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// A test that holds a measured wall-clock time to a constant fails on a runner
// slower than the machine the constant was written on: over sixty days of CI,
// half the failing runs were a wall-clock bound or a fixed budget running out
// (iss-2612022218392055). internal/testtiming is the one way a test judges how
// long something took, against a reference measured in the same run or the
// work a run must cut short. This audit holds every other test to it: it reads
// each test file under internal/ and cmd/ and finds every upper bound on an
// elapsed wall-clock time (time.Since, time.Now().Sub, or a variable assigned
// from one) that is a constant duration (unit literals, constants and
// time.Duration conversions of them, the constants and constant-valued
// variables declared inside the function included). The bounds written before
// the audit are wallClockBaseline, by file and function; a new one, or one more
// in a listed function, fails here, and a listed one fixed fails here until the
// baseline drops it, so the list only shrinks.
//
// It does not see a constant passed through a helper (a `slack(d)`), a bound
// read off the CPU clock, which load does not inflate, a fixed sleep used as a
// hand-off, or a fixed budget a test waits out rather than measures: a select
// on time.After(<constant>), or a poll loop until time.Now().Add(<constant>).
// Those stay a reviewer's to catch (dcn-2612022337510454 says why the last two
// are not audited).

// wallClockBaseline is how many wall-clock bounds each function held when the
// audit came in, after the census's ten worst were moved to testtiming. Each
// is a candidate for testtiming too, most of them a generous bound on a call a
// short context ends; none may be added.
var wallClockBaseline = map[string]int{
	"cmd/precheck-audits/main_test.go TestAFailingAuditRunStopsTheWholeRun":                                 1,
	"internal/adapter/openaiapi/client_test.go TestATimeoutIsRefused":                                       1,
	"internal/adapter/openaiapi/local_test.go TestTheProbeIsBounded":                                        1,
	"internal/adapter/openaiapi/models_test.go TestListModelsBoundsTimeAndSize":                             1,
	"internal/adapter/openaiapi/routing_test.go TestTheGenerationRecordIsWaitedForWithinItsBound":           1,
	"internal/core/ahoy/readme_derive_test.go TestHeadingTextStaysLinear":                                   1,
	"internal/core/autonomy/owedread_test.go TestBehindInMergeQueueRepository":                              1,
	"internal/core/autonomy/owedread_test.go TestForgeListingDeadline":                                      1,
	"internal/core/autonomy/owedread_test.go TestReadOwedHonoursDeadline":                                   1,
	"internal/core/autonomy/session_tracked_test.go TestACreatedBranchStoreTheDeadlineEndsIsMarkedCutShort": 1,
	"internal/core/autonomy/session_tracked_test.go TestAReservationsReadTheDeadlineEndsIsMarkedCutShort":   1,
	"internal/core/cite/fetch_test.go TestCheckTimesOutAsAnOutcome":                                         1,
	"internal/core/claim/generatedcache_test.go TestAKeptReadWithNoContextIsBounded":                        1,
	"internal/core/claim/spotcheck_push_test.go TestPushHonoursCallerContext":                               1,
	"internal/core/claim/status_pushers_test.go TestEachForgeLookupEndsAtTheBudget":                         1,
	"internal/core/claim/viewctx_test.go TestABoundTipReadOnItsOwnStopsAHungGit":                            1,
	"internal/core/claim/viewctx_test.go TestATipReadItsDeadlineEndsIsNoObjectTooBig":                       1,
	"internal/core/claim/viewctx_test.go TestViewContextStopsAHungGitOnEveryRoute":                          1,
	"internal/core/dogfood/dogfood_routes_test.go TestResolveNeverReadsTheNetwork":                          1,
	"internal/core/findings/list_test.go TestACancelledCallDoesNotWaitForTheLock":                           1,
	"internal/core/findings/list_test.go TestAPutWaitsNoLongerThanItsCaller":                                1,
	"internal/core/findings/list_test.go TestTheLockWaitIsBounded":                                          1,
	"internal/core/github/activity_test.go TestPushersEndsAtItsCallersDeadline":                             1,
	"internal/core/guard/landing_test.go TestAGitAliasReadThatDoesNotAnswerIsRefusedWithinItsBudget":        1,
	"internal/core/implement/loop/lanehooks_test.go TestALaneCheckoutHasItsOwnBound":                        1,
	"internal/core/implement/loop/pickgit_deadline_test.go TestALaneResetStoppedAtItsBoundIsNamedAsAReset":  1,
	"internal/core/implement/loop/pickgit_deadline_test.go assertStopped":                                   1,
	"internal/core/implement/loop/sync_stall_test.go TestASyncMergeStoppedAtItsDeadlineIsUndone":            1,
	"internal/core/landing/gate_test.go TestAPreflightPastItsBoundIsKilledWithItsGroup":                     1,
	"internal/core/landing/receipt_context_test.go TestTheReceiptReadEndsAtItsDeadlineWhileGitHangs":        1,
	"internal/core/machineload/read_context_darwin_test.go TestReadContextEndingStopsPS":                    1,
	"internal/core/matrix/hiddenrun_test.go TestATestRunPastItsDeadlineIsUnexaminedNeverFailed":             1,
	"internal/core/matrix/scrub_test.go TestTheScrubIsLinearOnAdversarialText":                              1,
	"internal/core/runner/exec_test.go TestExecNamesTheStageThatFailed":                                     1,
	"internal/core/runner/proc_held_test.go TestAStageThatLeavesAProcessHoldingItsOutputIsMarked":           1,
	"internal/core/spotcheck/store_test.go writeCutOff":                                                     1,
	"internal/core/sweep/liveness_test.go TestTheLsofProbeFailsClosed":                                      1,
	"internal/core/sweep/liveness_test.go TestTheLsofProbeFailsClosedOnAChildHoldingItsOutput":              1,
	"internal/core/tools/runargv_regroup_test.go TestRunArgvBoundHoldsAgainstAReGroupedDescendant":          1,
	"internal/core/tools/tools_test.go TestRunArgvKillsItsOwnGroupOnTimeout":                                1,
	"internal/gitutil/net_ssh_test.go TestTheSSHCommandsReadEndsWithItsContext":                             1,
	"internal/gitutil/waitdelay_test.go TestRootCommitContextEndsAtItsDeadlineWhileTheOutputStaysOpen":      1,
	"internal/procgroup/run_test.go TestRunToEOFDrainsAndReportsAWriterThatFails":                           1,
	"internal/procgroup/run_test.go TestRunToEOFEndsAtTheContextWhileAPipeIsHeld":                           1,
	"internal/procgroup/run_test.go TestRunToEOFStopsACommandThatHangs":                                     1,
	"internal/surface/cli/ahoy_worktree_test.go TestAhoyWorktreeAddStopsACheckoutPastItsBound":              1,
	"internal/surface/cli/drain_drive_update_test.go TestTheRehearsalRunsTheCandidateReadOnlyWithABound":    1,
	"internal/surface/cli/hook_stop_test.go TestHookStopBudgetFailsOpen":                                    1,
	"internal/surface/cli/status_hook_test.go TestThePromptHookReturnsInsideItsSecond":                      2,
	"internal/surface/session/server_bounds_test.go TestAClosedConnectionStopsItsReplay":                    1,
	"internal/surface/session/server_bounds_test.go TestAReplayHasATimeBound":                               1,
}

// timeUnits are the time package's duration constants.
var timeUnits = map[string]bool{"Nanosecond": true, "Microsecond": true, "Millisecond": true, "Second": true, "Minute": true, "Hour": true}

// wallClockBounds returns the wall-clock bounds in the test files of the
// package directory dir, as "<rel>/<file> <func>" keys with their counts.
func wallClockBounds(t *testing.T, dir, rel string) map[string]int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	consts := map[string]bool{}
	var tests []*ast.File
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.CONST {
				for _, s := range g.Specs {
					for _, n := range s.(*ast.ValueSpec).Names {
						consts[n.Name] = true
					}
				}
			}
		}
		if strings.HasSuffix(e.Name(), "_test.go") {
			tests, names = append(tests, f), append(names, e.Name())
		}
	}
	hits := map[string]int{}
	for i, f := range tests {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if n := len(boundsIn(fn.Body, consts)); n > 0 {
				hits[rel+"/"+names[i]+" "+fn.Name.Name] += n
			}
		}
	}
	return hits
}

// boundsIn returns each comparison in body of an elapsed wall-clock time with a
// constant duration, the constants body declares for itself among them
// (withLocalConsts).
func boundsIn(body *ast.BlockStmt, consts map[string]bool) []*ast.BinaryExpr {
	consts = withLocalConsts(body, consts)
	elapsed := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && len(a.Lhs) == len(a.Rhs) {
			for i, r := range a.Rhs {
				if id, ok := a.Lhs[i].(*ast.Ident); ok && isElapsed(r, nil) {
					elapsed[id.Name] = true
				}
			}
		}
		return true
	})
	// Only an upper bound: a slow runner lengthens what is measured, so a
	// lower one (`took < d`) it can never fail.
	var out []*ast.BinaryExpr
	ast.Inspect(body, func(n ast.Node) bool {
		b, ok := n.(*ast.BinaryExpr)
		if !ok {
			return true
		}
		over := (b.Op == token.GTR || b.Op == token.GEQ) && isElapsed(b.X, elapsed) && isConstDuration(b.Y, consts)
		under := (b.Op == token.LSS || b.Op == token.LEQ) && isElapsed(b.Y, elapsed) && isConstDuration(b.X, consts)
		if over || under {
			out = append(out, b)
		}
		return true
	})
	return out
}

// withLocalConsts is consts and the names body holds constant itself: each name
// a const declaration in it declares, and each variable whose every assignment
// in it, `:=`, `=` or `var`, is a constant duration, read in the order they are
// written so that one built from another counts. A bound held to a constant
// declared inside its function is the same bound as one declared beside it, and
// moving the constant in must not take it off the baseline. A variable also
// assigned anything else, stepped, or ranged over is not constant.
func withLocalConsts(body *ast.BlockStmt, consts map[string]bool) map[string]bool {
	all := make(map[string]bool, len(consts))
	for k := range consts {
		all[k] = true
	}
	declared, varied := map[string]bool{}, map[string]bool{}
	assign := func(e ast.Expr, rhs ast.Expr) {
		id, ok := e.(*ast.Ident)
		if !ok || id.Name == "_" {
			return
		}
		if rhs != nil && isConstDuration(rhs, all) {
			all[id.Name] = true
		} else {
			varied[id.Name] = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.GenDecl:
			for _, spec := range s.Specs {
				v, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range v.Names {
					switch {
					case s.Tok == token.CONST:
						all[name.Name], declared[name.Name] = true, true
					case len(v.Values) == len(v.Names):
						assign(name, v.Values[i])
					default:
						assign(name, nil)
					}
				}
			}
		case *ast.AssignStmt:
			for i, l := range s.Lhs {
				if (s.Tok == token.DEFINE || s.Tok == token.ASSIGN) && len(s.Lhs) == len(s.Rhs) {
					assign(l, s.Rhs[i])
				} else {
					assign(l, nil)
				}
			}
		case *ast.IncDecStmt:
			assign(s.X, nil)
		case *ast.RangeStmt:
			if s.Key != nil {
				assign(s.Key, nil)
			}
			if s.Value != nil {
				assign(s.Value, nil)
			}
		}
		return true
	})
	for name := range varied {
		if !declared[name] {
			delete(all, name)
		}
	}
	return all
}

// isElapsed reports whether e is a wall-clock time since a moment: a call of
// time.Since, time.Now().Sub, or a name in vars assigned from one.
func isElapsed(e ast.Expr, vars map[string]bool) bool {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return isElapsed(x.X, vars)
	case *ast.Ident:
		return vars[x.Name]
	case *ast.CallExpr:
		sel, ok := x.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		if isPkgSel(sel, "time", "Since") {
			return true
		}
		if now, ok := sel.X.(*ast.CallExpr); ok && sel.Sel.Name == "Sub" {
			if s, ok := now.Fun.(*ast.SelectorExpr); ok && isPkgSel(s, "time", "Now") {
				return true
			}
		}
	}
	return false
}

// isConstDuration reports whether e is a constant duration: built of numeric
// literals, the time package's units, the package's own constants and
// time.Duration conversions, with at least one unit or constant in it.
func isConstDuration(e ast.Expr, consts map[string]bool) bool {
	ok, named := true, false
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if isPkgSel(x, "time", "") && timeUnits[x.Sel.Name] {
				named = true
			} else if !isPkgSel(x, "time", "Duration") {
				ok = false
			}
			return false
		case *ast.CallExpr:
			if s, isSel := x.Fun.(*ast.SelectorExpr); !isSel || !isPkgSel(s, "time", "Duration") {
				ok = false
				return false
			}
		case *ast.Ident:
			if !consts[x.Name] {
				ok = false
			}
			named = true
		}
		return ok
	})
	return ok && named
}

// isPkgSel reports whether sel is pkg.name, or pkg.anything when name is "".
func isPkgSel(sel *ast.SelectorExpr, pkg, name string) bool {
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg && (name == "" || sel.Sel.Name == name)
}

// TestTheWallClockAuditReadsEachShape: the scan finds an upper bound on
// time.Since itself, on a variable taken from it and on time.Now().Sub,
// against a unit literal, a constant and a conversion, written either way
// round, and against a constant or a constant-valued variable the function
// declares itself; and it passes a bound held through a helper, one read off
// another clock, one against a measured value, one against a variable that
// is also given a measured value, and a lower bound.
func TestTheWallClockAuditReadsEachShape(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x_test.go"), []byte(wallClockShapes), 0o600); err != nil {
		t.Fatal(err)
	}
	got := wallClockBounds(t, dir, "x")
	want := map[string]int{"x/x_test.go TestFlagged": 4, "x/x_test.go TestFlaggedLocally": 3}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("the scan found %v, want %v", got, want)
	}
}

// wallClockShapes is TestTheWallClockAuditReadsEachShape's package: each shape
// the audit flags, and each it passes.
const wallClockShapes = `package x

import (
	"testing"
	"time"
)

const budget = 2 * time.Second

func TestFlagged(t *testing.T) {
	start := time.Now()
	if time.Since(start) > 5*time.Second {
	}
	took := time.Since(start)
	if took > budget {
	}
	if time.Now().Sub(start) >= time.Duration(3)*time.Second {
	}
	if 300*time.Millisecond < took {
	}
}

func TestFlaggedLocally(t *testing.T) {
	const ceiling = time.Second
	twice := 2 * ceiling
	var stall = time.Minute
	start := time.Now()
	took := time.Since(start)
	if took >= ceiling {
	}
	if took > twice {
	}
	if stall/2 < time.Since(start) {
	}
}

func TestPassed(t *testing.T) {
	start := time.Now()
	took := time.Since(start)
	reference := time.Since(start)
	if took > 2*reference {
	}
	cpu := clock() - 0
	if cpu > 5*time.Second {
	}
	if took > limit(reference) {
	}
	if took < 5*time.Second {
	}
	if 300*time.Millisecond > time.Since(start) {
	}
	allowed := 2 * time.Second
	if reference > allowed {
		allowed = 2 * reference
	}
	if took > allowed {
	}
}

func clock() time.Duration { return 0 }
func limit(d time.Duration) time.Duration { return d }
`

// TestNoNewWallClockBound: no test outside internal/testtiming holds a
// wall-clock time to a constant beyond the bounds wallClockBaseline lists, and
// each listed one is still there.
func TestNoNewWallClockBound(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	got := map[string]int{}
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				return nil
			}
			if name := d.Name(); name == "testdata" || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if rel == "internal/testtiming" {
				return filepath.SkipDir
			}
			for k, n := range wallClockBounds(t, path, rel) {
				got[k] = n
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	keys := map[string]bool{}
	for k := range got {
		keys[k] = true
	}
	for k := range wallClockBaseline {
		keys[k] = true
	}
	var added, dropped []string
	for k := range keys {
		switch n, was := got[k], wallClockBaseline[k]; {
		case n > was:
			added = append(added, fmt.Sprintf("%s: %d wall-clock bound(s), %d listed", k, n, was))
		case n < was:
			dropped = append(dropped, fmt.Sprintf("%q: %d,", k, n))
		}
	}
	sort.Strings(added)
	sort.Strings(dropped)
	if len(added) > 0 {
		t.Errorf("a test holds a wall-clock time to a constant, which a slow runner fails (iss-2612022218392055); "+
			"judge it through internal/testtiming (a Bound on a reference measured beside it, CutShort against the work it ends, "+
			"Await for a sign rather than a sleep):\n  %s", strings.Join(added, "\n  "))
	}
	if len(dropped) > 0 {
		t.Errorf("wallClockBaseline lists more bounds than these functions hold; set each to what is left (0 removes it):\n  %s",
			strings.Join(dropped, "\n  "))
	}
}
