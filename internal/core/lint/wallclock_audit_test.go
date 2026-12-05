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
// elapsed wall-clock time (time.Since or time.Now().Sub, or a variable given
// one by `:=`, `=` or `var`) against a constant duration: one built of unit
// literals, time.Duration conversions, the package's own constants and its
// variables declared with a constant duration or from another such variable,
// whichever file declares it (which a test may set to another and put back),
// either of them read bare or, from an external test package, through the
// package's name; and the constants the function declares itself, and the
// variables and struct fields it sets only to constant durations
// (`cfg.Timeout = 2 * time.Second`), read in withLocalConsts. The bounds
// written before the audit are wallClockBaseline, by file and function; a new
// one, or one more in a listed function, fails here, and a listed one fixed
// fails here until the baseline drops it, so the list only shrinks.
//
// It does not read, and a reviewer must catch (dcn-2612022337510454):
//   - a constant or variable of another package (`took > other.Grace`);
//   - a bound held to a parameter, a function's result (a `slack(d)`), or a
//     struct field the function does not set itself (one set elsewhere, in a
//     helper or a fixture's constructor);
//   - a variable or field the function also gives anything but a constant
//     duration, a value put back through a function's parameter included, or
//     a package variable declared with anything else;
//   - an elapsed time taken any other way, such as end.Sub(start) of two
//     readings, which syntax does not tell from a fake clock's difference;
//   - a bound read off the CPU clock, which load does not inflate, by design;
//   - a fixed sleep used as a hand-off;
//   - a fixed budget a test waits out rather than measures: a select on
//     time.After(<constant>), or a poll loop until time.Now().Add(<constant>).

// wallClockBaseline is how many wall-clock bounds each function held when the
// audit came in, after the census's ten worst were moved to testtiming. Each
// is a candidate for testtiming too, most of them a generous bound on a call a
// short context ends; none may be added.
var wallClockBaseline = map[string]int{
	"cmd/precheck-audits/main_test.go TestAFailingAuditRunStopsTheWholeRun":                                     1,
	"internal/adapter/openaiapi/client_test.go TestATimeoutIsRefused":                                           1,
	"internal/adapter/openaiapi/local_test.go TestTheProbeIsBounded":                                            1,
	"internal/adapter/openaiapi/models_test.go TestListModelsBoundsTimeAndSize":                                 1,
	"internal/adapter/openaiapi/routing_test.go TestTheGenerationRecordIsWaitedForWithinItsBound":               1,
	"internal/core/ahoy/readme_derive_test.go TestHeadingTextStaysLinear":                                       1,
	"internal/core/autonomy/owedread_test.go TestBehindInMergeQueueRepository":                                  1,
	"internal/core/autonomy/owedread_test.go TestForgeListingDeadline":                                          1,
	"internal/core/autonomy/owedread_test.go TestReadOwedHonoursDeadline":                                       1,
	"internal/core/autonomy/session_tracked_test.go TestACreatedBranchStoreTheDeadlineEndsIsMarkedCutShort":     1,
	"internal/core/autonomy/session_tracked_test.go TestAReservationsReadTheDeadlineEndsIsMarkedCutShort":       1,
	"internal/core/cite/fetch_test.go TestCheckTimesOutAsAnOutcome":                                             1,
	"internal/core/claim/generatedcache_test.go TestAKeptReadWithNoContextIsBounded":                            1,
	"internal/core/claim/remote_test.go TestTheSpotcheckFetchEndsAtItsBound":                                    1,
	"internal/core/claim/spotcheck_push_test.go TestPushHonoursCallerContext":                                   1,
	"internal/core/claim/status_pushers_test.go TestEachForgeLookupEndsAtTheBudget":                             1,
	"internal/core/claim/viewctx_test.go TestABoundTipReadOnItsOwnStopsAHungGit":                                1,
	"internal/core/claim/viewctx_test.go TestATipReadItsDeadlineEndsIsNoObjectTooBig":                           1,
	"internal/core/claim/viewctx_test.go TestViewContextStopsAHungGitOnEveryRoute":                              1,
	"internal/core/dogfood/dogfood_routes_test.go TestResolveNeverReadsTheNetwork":                              1,
	"internal/core/findings/list_test.go TestACancelledCallDoesNotWaitForTheLock":                               1,
	"internal/core/findings/list_test.go TestAPutWaitsNoLongerThanItsCaller":                                    1,
	"internal/core/findings/list_test.go TestTheLockWaitIsBounded":                                              1,
	"internal/core/github/activity_test.go TestPushersEndsAtItsCallersDeadline":                                 1,
	"internal/core/guard/landing_test.go TestAGitAliasReadThatDoesNotAnswerIsRefusedWithinItsBudget":            1,
	"internal/core/implement/loop/lanehooks_test.go TestALaneCheckoutHasItsOwnBound":                            1,
	"internal/core/implement/loop/pickgit_deadline_test.go TestALaneResetStoppedAtItsBoundIsNamedAsAReset":      1,
	"internal/core/implement/loop/pickgit_deadline_test.go assertStopped":                                       1,
	"internal/core/implement/loop/remoteid_bounded_test.go TestAComparisonSlowOnEveryReadEndsAtItsOverallBound": 1,
	"internal/core/implement/loop/renewruns_test.go TestTheWaiterPassesOverARunWhoseLockIsHeld":                 1,
	"internal/core/implement/loop/sync_stall_test.go TestASyncMergeStoppedAtItsDeadlineIsUndone":                1,
	"internal/core/landing/gate_test.go TestAPreflightPastItsBoundIsKilledWithItsGroup":                         1,
	"internal/core/landing/receipt_context_test.go TestTheReceiptReadEndsAtItsDeadlineWhileGitHangs":            1,
	"internal/core/machineload/read_context_darwin_test.go TestReadContextEndingStopsPS":                        1,
	"internal/core/matrix/hiddenrun_test.go TestATestRunPastItsDeadlineIsUnexaminedNeverFailed":                 1,
	"internal/core/matrix/scrub_test.go TestTheScrubIsLinearOnAdversarialText":                                  1,
	"internal/core/runner/exec_test.go TestExecNamesTheStageThatFailed":                                         1,
	"internal/core/runner/proc_held_test.go TestAStageThatLeavesAProcessHoldingItsOutputIsMarked":               1,
	"internal/core/spotcheck/store_test.go writeCutOff":                                                         1,
	"internal/core/sweep/liveness_test.go TestTheLsofProbeFailsClosed":                                          1,
	"internal/core/sweep/liveness_test.go TestTheLsofProbeFailsClosedOnAChildHoldingItsOutput":                  1,
	"internal/core/tools/runargv_regroup_test.go TestRunArgvBoundHoldsAgainstAReGroupedDescendant":              1,
	"internal/core/tools/tools_test.go TestRunArgvKillsItsOwnGroupOnTimeout":                                    1,
	"internal/gitutil/bounded_unix_test.go TestAStoppedCommitLeavesNoChildGitStartsAfterTheSnapshot":            1,
	"internal/gitutil/net_ssh_test.go TestTheSSHCommandsReadEndsWithItsContext":                                 1,
	"internal/gitutil/waitdelay_test.go TestRootCommitContextEndsAtItsDeadlineWhileTheOutputStaysOpen":          1,
	"internal/procgroup/run_test.go TestRunToEOFDrainsAndReportsAWriterThatFails":                               1,
	"internal/procgroup/run_test.go TestRunToEOFEndsAtTheContextWhileAPipeIsHeld":                               1,
	"internal/procgroup/run_test.go TestRunToEOFStopsACommandThatHangs":                                         1,
	"internal/surface/cli/ahoy_worktree_test.go TestAhoyWorktreeAddStopsACheckoutPastItsBound":                  1,
	"internal/surface/cli/drain_drive_update_test.go TestTheRehearsalRunsTheCandidateReadOnlyWithABound":        1,
	"internal/surface/cli/hook_stop_test.go TestHookStopBudgetFailsOpen":                                        1,
	"internal/surface/cli/status_hook_test.go TestThePromptHookReturnsInsideItsSecond":                          2,
	"internal/surface/session/server_bounds_test.go TestAClosedConnectionStopsItsReplay":                        1,
	"internal/surface/session/server_bounds_test.go TestAReplayHasATimeBound":                                   1,
}

// timeUnits are the time package's duration constants.
var timeUnits = map[string]bool{"Nanosecond": true, "Microsecond": true, "Millisecond": true, "Second": true, "Minute": true, "Hour": true}

// wallClockBounds returns the wall-clock bounds in the test files of the
// package directory dir, as "<rel>/<file> <func>" keys with their counts.
//
// The package's constants count, and so does each package variable declared
// with a constant duration or from another such variable, in whichever file,
// which a test function may set to another and put back (withLocalConsts drops
// it from a function that gives it anything else). An external test package
// reads both through the package's name, so
// `<package>.<Name>` counts for each of them declared in the package itself,
// its export_test files included.
func wallClockBounds(t *testing.T, dir, rel string) map[string]int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files, tests []*ast.File
	var names []string
	own, ownInTests := "", ""
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
		switch pkg := f.Name.Name; {
		case !strings.HasSuffix(e.Name(), "_test.go"):
			own = pkg
		case !strings.HasSuffix(pkg, "_test"):
			ownInTests = pkg
		}
		if strings.HasSuffix(e.Name(), "_test.go") {
			tests, names = append(tests, f), append(names, e.Name())
		}
	}
	if own == "" {
		own = ownInTests
	}
	consts := map[string]bool{}
	declare := func(f *ast.File, name string) {
		consts[name] = true
		if f.Name.Name == own {
			consts[own+"."+name] = true
		}
	}
	for _, f := range files {
		for _, s := range topSpecs(f, token.CONST) {
			for _, n := range s.Names {
				declare(f, n.Name)
			}
		}
	}
	// A variable may be declared from one a later file declares, so the pass
	// repeats until it declares nothing new: what it finds does not hang on
	// the order of the file names.
	for grew := true; grew; {
		grew = false
		for _, f := range files {
			for _, s := range topSpecs(f, token.VAR) {
				for i, n := range s.Names {
					if !consts[n.Name] && len(s.Values) == len(s.Names) && isConstDuration(s.Values[i], consts) {
						declare(f, n.Name)
						grew = true
					}
				}
			}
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

// topSpecs returns f's top-level declarations made with tok, const or var.
func topSpecs(f *ast.File, tok token.Token) []*ast.ValueSpec {
	var out []*ast.ValueSpec
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == tok {
			for _, s := range g.Specs {
				out = append(out, s.(*ast.ValueSpec))
			}
		}
	}
	return out
}

// boundsIn returns each comparison in body of an elapsed wall-clock time with a
// constant duration, the constants body declares for itself among them
// (withLocalConsts).
func boundsIn(body *ast.BlockStmt, consts map[string]bool) []*ast.BinaryExpr {
	consts = withLocalConsts(body, consts)
	elapsed := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.AssignStmt:
			if len(s.Lhs) == len(s.Rhs) {
				for i, r := range s.Rhs {
					if id, ok := s.Lhs[i].(*ast.Ident); ok && isElapsed(r, nil) {
						elapsed[id.Name] = true
					}
				}
			}
		case *ast.ValueSpec:
			if len(s.Names) == len(s.Values) {
				for i, r := range s.Values {
					if isElapsed(r, nil) {
						elapsed[s.Names[i].Name] = true
					}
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
// a const declaration in it declares, and each variable, its own or the
// package's, and each struct field it sets (`cfg.Timeout`), whose every
// assignment in it keeps it a constant duration, read in the order they are
// written so that one built from another counts. A `:=`,
// `=` or `var` of a constant duration keeps it so, as does a `var` with no
// value (the zero duration) and a step by a constant (`limit *= 5`, `n++`);
// so does putting back a value saved from it while it was constant. A bound
// held to a constant declared inside its function is the same bound as one
// declared beside it, and moving the constant in must not take it off the
// baseline. A variable also given anything else, a value put back through a
// function's parameter included, or ranged over, is not constant.
func withLocalConsts(body *ast.BlockStmt, consts map[string]bool) map[string]bool {
	all := make(map[string]bool, len(consts))
	for k := range consts {
		all[k] = true
	}
	declared, varied := map[string]bool{}, map[string]bool{}
	assign := func(e ast.Expr, rhs ast.Expr) {
		name := valueName(e)
		if name == "" || name == "_" {
			return
		}
		if rhs != nil && isConstDuration(rhs, all) {
			all[name] = true
		} else {
			varied[name] = true
		}
	}
	step := func(e ast.Expr, by ast.Expr) {
		if name := valueName(e); name != "" && (by == nil || !isConstExpr(by, all)) {
			varied[name] = true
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
					case len(v.Values) == 0:
						all[name.Name] = true
					case len(v.Values) == len(v.Names):
						assign(name, v.Values[i])
					default:
						assign(name, nil)
					}
				}
			}
		case *ast.AssignStmt:
			for i, l := range s.Lhs {
				switch {
				case (s.Tok == token.DEFINE || s.Tok == token.ASSIGN) && len(s.Lhs) == len(s.Rhs):
					assign(l, s.Rhs[i])
				case s.Tok != token.DEFINE && s.Tok != token.ASSIGN && len(s.Rhs) == 1:
					step(l, s.Rhs[0])
				default:
					assign(l, nil)
				}
			}
		case *ast.IncDecStmt:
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

// valueName is the name an assignment to e sets: an identifier, or `<x>.<Name>`
// for a selector on one, a value an external test package sets through the
// package's name or a field of a local struct (`cfg.Timeout`); "" for anything
// else.
func valueName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			return id.Name + "." + x.Sel.Name
		}
	}
	return ""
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
// literals, the time package's units, the names in consts (the package's own
// constants and constant-valued variables, bare or through the package's
// name, and the function's) and time.Duration conversions, with at least one
// unit or name in it.
func isConstDuration(e ast.Expr, consts map[string]bool) bool {
	ok, named := constParts(e, consts)
	return ok && named
}

// isConstExpr reports whether e is constant as isConstDuration reads it, a
// bare number included, as a step (`*= 5`) may be.
func isConstExpr(e ast.Expr, consts map[string]bool) bool {
	ok, _ := constParts(e, consts)
	return ok
}

// constParts reports whether e is built only of what isConstDuration accepts,
// and whether a unit or a name is among it.
func constParts(e ast.Expr, consts map[string]bool) (ok, named bool) {
	ok = true
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if isPkgSel(x, "time", "") && timeUnits[x.Sel.Name] {
				named = true
			} else if consts[valueName(x)] {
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
	return ok, named
}

// isPkgSel reports whether sel is pkg.name, or pkg.anything when name is "".
func isPkgSel(sel *ast.SelectorExpr, pkg, name string) bool {
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg && (name == "" || sel.Sel.Name == name)
}

// TestTheWallClockAuditReadsEachShape: the scan finds an upper bound on
// time.Since itself, on a variable taken from it by `:=` or `var` and on
// time.Now().Sub, written either way round, against a unit literal, a
// constant and a conversion; against a constant the function declares, a
// variable or a struct field it gives only constant durations, stepped by a
// constant or declared with no value first; against a package variable
// declared with a constant duration, set to another and put back, or declared
// from one a later file declares; and, from an external test package, against
// the package's constant or such a variable through the package's name. It
// passes a bound held through a helper, one read off another clock, one
// against a measured value, a variable also given a measured value or put
// back through a parameter, a field set elsewhere, a package variable no
// syntax shows constant, another package's constant, and a lower bound
// (wallClockFixture).
func TestTheWallClockAuditReadsEachShape(t *testing.T) {
	got := wallClockBounds(t, wallClockFixtureDir(t), "x")
	if fmt.Sprint(got) != fmt.Sprint(wallClockFixtureWant) {
		t.Fatalf("the scan found %v, want %v", got, wallClockFixtureWant)
	}
}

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
