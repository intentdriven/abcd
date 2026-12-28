// Command precheck-audits runs, in every package `make precheck` does not
// already cover, the tests that audit the committed tree, so that they fail
// before a preflight is queued, or early in one, rather than most of an hour
// into it (iss-2611061656036069, iss-2610230048490215). Gated, precheck takes
// about half an hour on an idle machine (dcn-2612132142279984), so a drive lane
// runs make precheck-gates and its own packages' narrow tests instead. There is
// no list of tests to keep: a new audit is chosen by what it does.
//
// A test is an audit here by testreuse.Audits: it reaches the repository tree
// from its package directory, in its own body, in a same-package helper it names
// or in a package-level value, and not only through a helper that starts a process.
// A literal naming an ancestor directory ("../../..") handed to a helper counts,
// so a test whose helper runs go list there is chosen (the drive's git table in
// internal/core/implement/loop).
//
// What it cannot see: a tree reached through a helper in another package, other
// than fsutil.ModuleRoot, and a climb assembled at run time. The command and
// site packages stay on the name pattern in the Makefile (PRECHECK_AUDIT_TESTS),
// where hundreds of tests reach the root and a whole selection would not be
// minutes. TestPrecheckRunsEveryAuditNamedTest (coverageGaps) checks the whole
// of precheck's choice with a wider detector of its own.
//
// It runs no go test outside the load gate (iss-2612131723222298): each of its
// two forms below starts its tests as narrow runs, and a run with neither is
// refused. It exits with go test's own failure, and 2 when it cannot read a
// test file, is given something that is not a package path, or finds nothing at
// all, which would mean the detector stopped working rather than that there are
// no audits.
//
// Beside a command, for make preflight (iss-2611232155447855):
//
//	go run ./cmd/precheck-audits -whole '<packages>' -named '<packages>' -run '<pattern>' -- <command>...
//
// runs precheck's three test lines (the whole packages in full, the named
// packages' tests the pattern matches, and the audits chosen everywhere else) as
// narrow runs, each a go test of at most machineload.MaxNarrowPackages packages
// through `abcd implement load --wait --narrow`, while the command runs (the
// whole run's gate and its stages). It is beside the whole run's wait, not
// before it, because a make preflight that has no waiter queued beneath it is a
// running preflight to every other run's first gate (machineload's queue), so
// audits run ahead of the wait would hold every other preflight back for as
// long as they took. One audit run waits or runs at a time, so the account's
// other narrow places stay free for a drive lane's short check. The first audit
// run whose go test fails stops the command and every other run, each through
// the process group it leads (interrupted first, as Ctrl-C at a terminal does,
// so go test removes its work directory, and killed only after the grace), and
// the exit is that run's, so make mints no receipt. An audit run that ends
// without go test's own verdict (the gate timed out, refused at the disk floor
// or an unusable setting, or could not start) says so with the gate's reason,
// and the remaining audits stop while the command goes on to decide. Each group's leader is this binary (lead),
// which kills its group once this process is gone, so a kill of make's own
// group (abcd land's bound, a drive's lane) leaves no run behind. When the command ends first, its verdict is
// the exit and the audit runs still going stop: its unit and race stages run
// every one of these tests. An effective GOFLAGS, under which the narrow gate
// admits no run, moves onto each run's command line when every flag in it is one a narrow run
// may carry (make preflight exports -trimpath); otherwise the command runs alone
// and says so.
//
// Gated, for make precheck (iss-2612131723222298):
//
//	go run ./cmd/precheck-audits -gated -whole '<packages>' -named '<packages>' -run '<pattern>' -long '<packages>'
//
// runs precheck's own test lines as the same narrow runs, one at a time, each
// waiting at the narrow gate and never behind a whole preflight, with no command
// beside them. The third line's choice is wider than preflight's: beside the
// audits, the golden tests of every package the change since the default branch
// touches (goldens.go, iss-2612052312590004), and every test of each such package
// outside the lists and those -long names, the packages whose tests take minutes
// (iss-2612052215167256). The first run whose go test fails stops precheck with
// that run's exit, and so does a run the gate ends without go test's verdict (it
// timed out, refused at the disk floor or an unusable setting, or could not
// start): precheck fails naming the gate rather than skip a test line. So does an
// effective GOFLAGS no narrow run may carry. And
//
//	go run ./cmd/precheck-audits -gated -- go test <flags> <packages>
//
// runs one go test the same way, refusing one the narrow gate would not read as
// narrow: precheck's tagged eval lanes, through the Makefile's PRECHECK_GATE.
//
// It is developer tooling, never part of a release.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/testreuse"
)

// timeout is the budget of precheck's other test lines.
const timeout = "20m"

// selection is what one run hands to go test.
type selection struct {
	names    []string
	packages []string
	// byPackage is each selected package's audit tests.
	byPackage map[string][]string
	// whole holds each selected package whose every test is chosen, so a run
	// of it needs no -run and packs with the packages run in full (linesPlan).
	whole map[string]bool
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == leadFlag {
		os.Exit(lead(os.Args[2:]))
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// leadFlag starts this binary as the leader of one run's process group
// (lead), the first argument alone; nothing else spells it.
const leadFlag = "-lead-run-group"

// lead runs argv, after a `--`, as the child of a process that leads its own
// group (the runner started it so), and kills that whole group, itself
// included, once its standard input ends: the runner holds the only write end,
// so that is the runner gone, whatever stopped it. A make preflight stopped by
// a kill of its own process group (abcd land's bound, a drive's lane) kills
// the runner with it but not the groups the runner's runs lead, which would
// otherwise outlive it. It exits with argv's exit as exitCode reads it, and
// refuses (2) when it does not lead its group, since a kill of the group it is
// in would then reach the runner's.
func lead(args []string) int {
	if len(args) < 2 || args[0] != "--" {
		fmt.Fprintln(os.Stderr, "precheck-audits: "+leadFlag+" takes -- and a command")
		return 2
	}
	if syscall.Getpgrp() != os.Getpid() {
		fmt.Fprintln(os.Stderr, "precheck-audits: "+leadFlag+" does not lead its process group, so it runs nothing")
		return 2
	}
	// An interrupt of the group is for argv, which handles it; this process
	// waits for argv's exit, so the runner's grace stays argv's. A handled
	// signal, unlike an ignored one, is reset for argv when it starts.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGINT, syscall.SIGTERM)
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		_ = syscall.Kill(0, syscall.SIGKILL)
	}()
	cmd := exec.Command(args[1], args[2:]...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return exitCode(cmd.Run())
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fset := flag.NewFlagSet("precheck-audits", flag.ContinueOnError)
	fset.SetOutput(stderr)
	whole := fset.String("whole", "", "beside a command or gated: the packages precheck runs in full")
	named := fset.String("named", "", "beside a command or gated: the packages precheck runs the -run pattern's tests of")
	pattern := fset.String("run", "", "beside a command or gated: the pattern of the named packages' audit tests")
	long := fset.String("long", "", "gated: the packages whose tests take minutes, never run whole for a change")
	gate := fset.Bool("gated", false, "run precheck's lines, or the one go test after --, at the narrow load gate, one run at a time")
	if err := fset.Parse(args); err != nil {
		return 2
	}
	rest := fset.Args()
	dash := slices.Contains(args, "--")
	if *gate {
		return runGated(ctx, dash, rest, *whole, *named, *pattern, *long, stdout, stderr)
	}
	if dash {
		if *long != "" {
			fmt.Fprintln(stderr, "precheck-audits: -long is for a gated run, not beside a command")
			return 2
		}
		if len(rest) == 0 {
			fmt.Fprintln(stderr, "precheck-audits: nothing to run after --")
			return 2
		}
		plan, err := preflightPlan(".", strings.Fields(*whole), strings.Fields(*named), *pattern)
		if err != nil {
			fmt.Fprintf(stderr, "precheck-audits: %v\n", err)
			return 2
		}
		return beside(ctx, plan, rest, stdout, stderr, besideOptions{})
	}
	// A run of go test outside the narrow gate is what iss-2612131723222298
	// removed, so there is no ungated way to run precheck's lines.
	fmt.Fprintln(stderr, "precheck-audits: run with -gated, or beside a command after --; every test it starts waits at the narrow load gate")
	return 2
}

// runGated is the -gated mode: precheck's lines from the lists, or the one go
// test after --, each at the narrow gate (gated).
func runGated(ctx context.Context, dash bool, rest []string, whole, named, pattern, long string, stdout, stderr io.Writer) int {
	var plan []auditRun
	if dash {
		if whole != "" || named != "" || pattern != "" || long != "" {
			fmt.Fprintln(stderr, "precheck-audits: -gated -- takes one go test and no lists")
			return 2
		}
		r, err := verbatimRun(rest)
		if err != nil {
			fmt.Fprintf(stderr, "precheck-audits: %v\n", err)
			return 2
		}
		plan = []auditRun{r}
	} else {
		if len(rest) > 0 {
			fmt.Fprintf(stderr, "precheck-audits: -gated takes its packages through -whole, -named and -long, not %q\n", rest)
			return 2
		}
		p, note, err := precheckPlan(".", strings.Fields(whole), strings.Fields(named), pattern, strings.Fields(long))
		if err != nil {
			fmt.Fprintf(stderr, "precheck-audits: %v\n", err)
			return 2
		}
		if note != "" {
			fmt.Fprintln(stderr, "precheck-audits: "+note)
		}
		plan = p
	}
	return gated(ctx, plan, stdout, besideOptions{})
}

// testFiles maps each package directory under root's internal and cmd trees,
// outside testdata, to its test files.
func testFiles(root string) (map[string][]string, error) {
	dirs := map[string][]string{}
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && d.Name() == "testdata":
				return filepath.SkipDir
			case !d.IsDir() && strings.HasSuffix(path, "_test.go"):
				dirs[filepath.Dir(path)] = append(dirs[filepath.Dir(path)], path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return dirs, nil
}

// packagePath is dir's package as go test names it from root: ./internal/x.
func packagePath(root, dir string) (string, error) {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return "", err
	}
	return "./" + filepath.ToSlash(rel), nil
}

// selectAudits walks root's internal and cmd trees and returns the audit tests
// of every package outside skip, names and packages both sorted.
func selectAudits(root string, skip []string) (selection, error) {
	dirs, err := testFiles(root)
	if err != nil {
		return selection{}, err
	}
	got := selection{byPackage: map[string][]string{}}
	for dir, files := range dirs {
		pkg, err := packagePath(root, dir)
		if err != nil {
			return selection{}, err
		}
		if slices.Contains(skip, pkg) {
			continue
		}
		names, err := testreuse.Audits(files)
		if err != nil {
			return selection{}, fmt.Errorf("%s: %w", pkg, err)
		}
		if len(names) > 0 {
			got.names = append(got.names, names...)
			got.packages = append(got.packages, pkg)
			got.byPackage[pkg] = names
		}
	}
	slices.Sort(got.names)
	got.names = slices.Compact(got.names)
	slices.Sort(got.packages)
	return got, nil
}

// auditRun is one go test of the plan: a -run pattern, or none, over at most
// machineload.MaxNarrowPackages packages.
type auditRun struct {
	run      string
	packages []string
	// flags are the effective GOFLAGS, moved onto the command line (narrowed).
	flags []string
	// args, when set, are go test's words after `test` as they were handed
	// (verbatimRun), in place of precheck's -timeout, run and packages.
	args []string
	// sequence is the token of the gated sequence the run is one of (gated),
	// none beside a command.
	sequence string
}

// goTest is the run's go test command, its program first, with precheck's own
// -timeout. A run of precheck's first or second line carries that line's own
// flags, so a result precheck left in go's test cache can replay, unless the
// package's tests read an environment the two set differently (preflight's
// ABCD_TEST_SHARDS); a run of the third line names only its own packages'
// audits, where precheck's single run names them all, so it reruns.
func (r auditRun) goTest() []string {
	cmd := append([]string{"go", "test"}, r.flags...)
	if r.args != nil {
		return append(cmd, r.args...)
	}
	cmd = append(cmd, "-timeout", timeout)
	if r.run != "" {
		cmd = append(cmd, "-run", r.run)
	}
	return append(cmd, r.packages...)
}

// preflightPlan is precheck's three test lines in narrow runs: whole's
// packages in full, named's with pattern, and the audits selectAudits chooses
// everywhere else, each run's -run naming its own packages' audits alone.
// Every run is one the narrow gate reads as narrow, or the plan is refused.
func preflightPlan(root string, whole, named []string, pattern string) ([]auditRun, error) {
	return linesPlan(root, whole, named, pattern, func(skip []string) (selection, error) { return selectAudits(root, skip) })
}

// precheckPlan is make precheck's own lines in narrow runs: preflightPlan's,
// with the third line's choice widened to the golden tests and the whole quick
// packages a change touches (precheckSelection), long naming the packages never
// run whole, and a note when the change could not be read.
func precheckPlan(root string, whole, named []string, pattern string, long []string) ([]auditRun, string, error) {
	for _, pkg := range long {
		if !strings.HasPrefix(pkg, "./") {
			return nil, "", fmt.Errorf("%q is not a package path starting ./", pkg)
		}
	}
	var note string
	plan, err := linesPlan(root, whole, named, pattern, func(skip []string) (selection, error) {
		got, n, err := precheckSelection(root, skip, long)
		note = n
		return got, err
	})
	return plan, note, err
}

// verbatimRun is the one go test argv names as a run, refused unless the narrow
// gate reads it as narrow: one it did not would wait as a whole run, behind
// every preflight, or run outside the gate.
func verbatimRun(argv []string) (auditRun, error) {
	if len(argv) < 3 || argv[0] != "go" || argv[1] != "test" {
		return auditRun{}, fmt.Errorf("-gated -- takes a go test, not %q", argv)
	}
	r := auditRun{args: slices.Clone(argv[2:])}
	if !machineload.IsNarrowCommand(r.goTest()) {
		return auditRun{}, fmt.Errorf("the run %v is not one the narrow gate reads as narrow, so it would wait behind whole preflights", r.goTest())
	}
	return r, nil
}

// linesPlan is precheck's three lines in narrow runs, the third line's
// packages and their tests chosen by choose from everything outside the first
// two lines' packages. Every run is one the narrow gate reads as narrow, or the
// plan is refused.
func linesPlan(root string, whole, named []string, pattern string, choose func(skip []string) (selection, error)) ([]auditRun, error) {
	if len(whole) == 0 || len(named) == 0 || pattern == "" {
		return nil, errors.New("-whole, -named and -run are each required")
	}
	if _, err := regexp.Compile(pattern); err != nil {
		return nil, fmt.Errorf("-run is not a pattern go test takes: %w", err)
	}
	for _, pkg := range append(slices.Clone(whole), named...) {
		if !strings.HasPrefix(pkg, "./") {
			return nil, fmt.Errorf("%q is not a package path starting ./", pkg)
		}
	}
	got, err := choose(append(slices.Clone(whole), named...))
	if err == nil && len(got.names) == 0 {
		err = errors.New("found no audit test at all, so the detector has stopped working")
	}
	if err != nil {
		return nil, err
	}
	// A chosen package whose every test runs is run in full beside the whole
	// packages, packed with them up to the narrow bound; a -run of names, or the
	// pattern, would choose tests of the packages it was packed with, so each
	// kind of run packs only with its own kind (dcn-2612131919188280).
	full := slices.Clone(whole)
	var byName []string
	for _, pkg := range got.packages {
		if got.whole[pkg] {
			full = append(full, pkg)
		} else {
			byName = append(byName, pkg)
		}
	}
	var plan []auditRun
	for _, group := range chunk(full) {
		plan = append(plan, auditRun{packages: group})
	}
	for _, group := range chunk(named) {
		plan = append(plan, auditRun{run: pattern, packages: group})
	}
	for _, group := range chunk(byName) {
		var names []string
		for _, pkg := range group {
			names = append(names, got.byPackage[pkg]...)
		}
		slices.Sort(names)
		plan = append(plan, auditRun{run: "^(" + strings.Join(slices.Compact(names), "|") + ")$", packages: group})
	}
	for _, r := range plan {
		if !machineload.IsNarrowCommand(r.goTest()) {
			return nil, fmt.Errorf("the run %v is not one the narrow gate reads as narrow", r.goTest())
		}
	}
	return plan, nil
}

// chunk splits packages into groups of at most machineload.MaxNarrowPackages.
func chunk(packages []string) [][]string {
	var out [][]string
	for len(packages) > 0 {
		n := min(len(packages), machineload.MaxNarrowPackages)
		out = append(out, packages[:n])
		packages = packages[n:]
	}
	return out
}

// workers is how many audit runs wait or run at once: one, so the audits hold
// at most one of the account's narrow places and a drive lane's two-minute
// narrow check is not queued behind them, wherever the account has two or
// more. Little is lost, since the gate holds an account's narrow openings
// WaitNarrowSettle apart in any case.
const workers = 1

// grace is how long a stopped run has between its interrupt and its kill.
const grace = 5 * time.Second

// failed is go test's own verdict of a failure: a failed test, or a package
// that failed to build, panicked or timed out. A run that ends non-zero without
// one did not get to go test's verdict: the gate refused it or could not start it.
var failed = regexp.MustCompile(`(?m)^(--- FAIL: |FAIL$|FAIL\s)`)

// opened is the gate's line saying how a run's wait ended.
var opened = regexp.MustCompile(`(?m)^[a-z]+ gate open[^\n]*`)

// protection is a line of the gate's about its write protection: that a run has
// none, or less than it asked for. A passing run's output is dropped, and such a
// line is not: it is all that says so.
var protection = regexp.MustCompile(`(?mi)^abcd implement load --wait: [^\n]*protect[^\n]*`)

// besideOptions are what a test replaces: how an audit run and the go flags
// probe are started.
type besideOptions struct {
	// gate is the command an audit run starts, its program first.
	gate func(r auditRun) []string
	// goFlags reads the effective GOFLAGS under env.
	goFlags func(env []string) (string, error)
	// self is the binary that leads each run (lead): this one.
	self string
	// env is the environment every run starts from: this process's.
	env []string
}

// gateCommand waits for the run at the narrow gate, through the checkout's own
// abcd, for as long as make preflight's whole run may wait. The run starts with
// GOFLAGS empty, so the go run that builds that abcd takes the moved flags on
// its own command line, as make preflight's every other Go step does.
func gateCommand(r auditRun) []string {
	argv := append([]string{"go", "run"}, buildFlags(r.flags)...)
	argv = append(argv, "./cmd/abcd", "implement", "load", "--wait", "--narrow", "--timeout", "12h")
	if r.sequence != "" {
		argv = append(argv, "--narrow-sequence="+r.sequence)
	}
	return append(append(argv, "--"), r.goTest()...)
}

// buildFlags are the moved flags go run takes as well as go test: a test-only
// flag such as -count=1 stops go run before it builds, which would leave every
// early audit unrun.
func buildFlags(flags []string) []string {
	var out []string
	for _, f := range flags {
		if name, _, _ := strings.Cut(f, "="); name == "-trimpath" || name == "-v" {
			out = append(out, f)
		}
	}
	return out
}

// effectiveGoFlags is go env GOFLAGS under env, with go found as the gate
// finds it.
func effectiveGoFlags(env []string) (string, error) {
	wd, _ := os.Getwd()
	goBin, err := tools.LookPath("go", wd)
	if err != nil {
		return "", err
	}
	cmd := exec.Command(goBin, "env", "GOFLAGS")
	cmd.Env = env
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// withGoFlags is env with GOFLAGS set to flags, whatever it held.
func withGoFlags(env []string, flags string) []string {
	out := slices.DeleteFunc(slices.Clone(env), func(kv string) bool { return strings.HasPrefix(kv, "GOFLAGS=") })
	return append(out, "GOFLAGS="+flags)
}

// narrowed is plan with the effective GOFLAGS of env moved onto each run's
// command line, or why no run can be narrow. The narrow gate refuses a run under
// any effective GOFLAGS, since its words are what every reader of the process
// table judges (machineload.IsNarrowCommand), so the flags go into the words and
// each run starts with GOFLAGS empty: make preflight exports -trimpath, which a
// narrow run may carry. A flag the narrow rule does not admit (-race, -tags, -p
// and the rest), and GOFLAGS that stay set with the variable empty (go env -w),
// leave no run narrow.
func narrowed(plan []auditRun, env []string, goFlags func([]string) (string, error)) ([]auditRun, string) {
	flags, err := goFlags(env)
	if err != nil {
		return nil, "go env GOFLAGS could not be read (" + err.Error() + ")"
	}
	fields := strings.Fields(flags)
	if len(fields) == 0 {
		return plan, ""
	}
	if left, err := goFlags(withGoFlags(env, "")); err != nil || left != "" {
		return nil, fmt.Sprintf("GOFLAGS stays %q with the variable empty (go env -w), so it cannot move onto the command line", left)
	}
	out := make([]auditRun, len(plan))
	for i, r := range plan {
		r.flags = fields
		if !machineload.IsNarrowCommand(r.goTest()) {
			return nil, fmt.Sprintf("the effective GOFLAGS %q holds a flag no narrow run may carry", flags)
		}
		out[i] = r
	}
	return out, ""
}

// event is one started process ending: an audit run (index into the plan) or
// the command (index -1).
type event struct {
	index int
	code  int
	out   []byte
}

// beside runs plan's audit runs while command runs, and returns the exit the
// first failure or the command's end decides (the package comment).
func beside(ctx context.Context, plan []auditRun, command []string, stdout, stderr io.Writer, o besideOptions) int {
	if o.gate == nil {
		o.gate = gateCommand
	}
	if o.goFlags == nil {
		o.goFlags = effectiveGoFlags
	}
	if o.env == nil {
		o.env = os.Environ()
	}
	if o.self == "" {
		self, err := os.Executable()
		if err != nil {
			fmt.Fprintf(stderr, "precheck-audits: cannot name its own binary to lead the runs: %v\n", err)
			return 2
		}
		o.self = self
	}
	// Deferred in this order, so every run still going is stopped (cancel, which
	// interrupts the group it leads, then kills it) before the wait that reaps it.
	var wg sync.WaitGroup
	defer wg.Wait()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	events := make(chan event, len(plan)+1)

	// Each run is argv beneath a leader of its own group (lead), which this
	// process stops through the group's handle (procgroup.Bound) and which
	// stops the group itself when this process goes, its standard input this
	// process's alone.
	start := func(index int, argv []string, out io.Writer) error {
		cmd := exec.CommandContext(ctx, o.self, append([]string{leadFlag, "--"}, argv...)...)
		procgroup.Bound(cmd, grace)
		// Stopped as Ctrl-C stops a foreground group, so each go test removes
		// its work directory; the kill follows after the grace (WaitDelay,
		// then KillLeft).
		cmd.Cancel = func() error {
			if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT); !errors.Is(err, syscall.ESRCH) {
				return err
			}
			return os.ErrProcessDone
		}
		// An audit run's GOFLAGS are on its command line (narrowed).
		cmd.Env = withGoFlags(withoutClock(o.env), "")
		var buf bytes.Buffer
		if out == nil {
			cmd.Stdout, cmd.Stderr = &buf, &buf
		} else {
			cmd.Stdout, cmd.Stderr = out, stderr
			cmd.Env = o.env
		}
		watch, held, err := os.Pipe()
		if err != nil {
			return err
		}
		cmd.Stdin = watch
		err = cmd.Start()
		_ = watch.Close()
		if err != nil {
			_ = held.Close()
			return err
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			code := exitCode(cmd.Wait())
			procgroup.KillLeft(cmd)
			_ = held.Close()
			events <- event{index: index, code: code, out: buf.Bytes()}
		}()
		return nil
	}

	plan, why := narrowed(plan, o.env, o.goFlags)
	if why != "" {
		fmt.Fprintf(stdout, "precheck-audits: %s, so no audit run is narrow; the preflight runs without its early audits\n", why)
	}
	if err := start(-1, command, stdout); err != nil {
		fmt.Fprintf(stderr, "precheck-audits: the command could not be started: %v\n", err)
		return 127
	}
	fmt.Fprintf(stdout, "precheck-audits: %d audit runs beside the whole run, %d at a time; the first whose tests fail stops the preflight\n", len(plan), workers)

	next, running, passed := 0, 0, 0
	// noticed holds each of the gate's protection lines already printed, so
	// that one which every run says is said once.
	noticed := map[string]bool{}
	launch := func() {
		for running < workers && next < len(plan) {
			if err := start(next, o.gate(plan[next]), nil); err != nil {
				events <- event{index: next, code: 127, out: []byte(err.Error() + "\n")}
			}
			next++
			running++
		}
	}
	launch()
	for {
		var e event
		select {
		case e = <-events:
		case <-ctx.Done():
		}
		// Only an interrupt ends the context while this loop runs, and a run it
		// killed can end before the loop sees it, so it is asked after either.
		if ctx.Err() != nil {
			// The deferred cancel and wait stop and reap every run.
			fmt.Fprintln(stderr, "precheck-audits: interrupted; stopping the preflight and its audit runs")
			return 130
		}
		if e.index < 0 {
			if left := len(plan) - passed; left > 0 && e.code == 0 {
				fmt.Fprintf(stdout, "precheck-audits: the whole run passed with %d audit runs not finished; its stages ran their tests, so they stop\n", left)
			}
			return e.code
		}
		running--
		r := plan[e.index]
		if e.code != 0 && failed.Match(e.out) {
			_, _ = stdout.Write(e.out)
			fmt.Fprintf(stdout, "precheck-audits: FAILED: %s; stopping the preflight, which mints no receipt\n", strings.Join(r.goTest(), " "))
			return e.code
		}
		if e.code != 0 {
			// The gate's refusal is no verdict on the tree, so the whole run,
			// already admitted, is not stopped for it. Its words are quoted:
			// a drive reads a gate's closing line at the start of a line as
			// the preflight's own gate giving up, and this run is not that.
			quote(stdout, e.out)
			fmt.Fprintf(stdout, "precheck-audits: could not run %s: it ended (exit %d) without go test's verdict, for the reason above; the remaining audit runs stop and the whole run decides\n", strings.Join(r.packages, " "), e.code)
			next = len(plan)
			continue
		}
		passed++
		fmt.Fprintf(stdout, "precheck-audits: passed %d of %d: %s\n", passed, len(plan), strings.Join(r.packages, " "))
		if line := opened.Find(e.out); line != nil {
			fmt.Fprintf(stdout, "precheck-audits:   %s\n", line)
		}
		for _, line := range protection.FindAll(e.out, -1) {
			if !noticed[string(line)] {
				noticed[string(line)] = true
				fmt.Fprintf(stdout, "precheck-audits:   %s\n", line)
			}
		}
		if passed == len(plan) {
			fmt.Fprintln(stdout, "precheck-audits: every audit run passed; the preflight goes on")
		}
		launch()
	}
}

// quote writes a run's output with each line under this program's name.
func quote(w io.Writer, out []byte) {
	for line := range strings.Lines(string(out)) {
		fmt.Fprintf(w, "precheck-audits:   %s\n", strings.TrimSuffix(line, "\n"))
	}
}

// gated runs plan's runs one at a time, each through the narrow gate (o.gate),
// its output streamed to out, and returns 0 when every run passed. The first
// run that fails, by go test's verdict or by ending without one (the gate timed
// out or refused, or the run could not start), is the exit, and the runs after
// it do not start: precheck fails naming the gate rather than skip a test line
// (iss-2612131723222298). A GOFLAGS no narrow run may carry refuses the whole
// plan, since every run would otherwise wait as a whole run.
func gated(ctx context.Context, plan []auditRun, out io.Writer, o besideOptions) int {
	if o.gate == nil {
		o.gate = gateCommand
	}
	if o.goFlags == nil {
		o.goFlags = effectiveGoFlags
	}
	if o.env == nil {
		o.env = os.Environ()
	}
	plan, why := narrowed(plan, o.env, o.goFlags)
	if why != "" {
		fmt.Fprintf(out, "precheck-audits: FAILED: %s, so no run can wait at the narrow load gate, and none runs outside it\n", why)
		return 2
	}
	// One token for this sequence: the gate lets each run past the settle hold
	// the run before it took, and no other caller's, while the load, memory and
	// the narrow limit still decide every admission (dcn-2612131919188280), and
	// the sequence stands aside for overdue whole runs for five minutes in all
	// (dcn-2612132002106797). make precheck draws it once for its three
	// commands, the eval lanes' and its lines', so one precheck is one sequence.
	sequence, err := sequenceFor(o.env)
	if err != nil {
		fmt.Fprintf(out, "precheck-audits: FAILED: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "precheck-audits: %d runs at the narrow load gate, %d at a time; the first that fails or that the gate does not run stops precheck\n", len(plan), workers)
	for i, r := range plan {
		r.sequence = sequence
		argv := o.gate(r)
		var buf lockedBuffer
		w := io.MultiWriter(out, &buf)
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		// Its GOFLAGS are on its command line (narrowed).
		cmd.Env = withGoFlags(withoutClock(o.env), "")
		cmd.Stdout, cmd.Stderr = w, w
		cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
		cmd.WaitDelay = grace
		code := exitCode(cmd.Run())
		if ctx.Err() != nil {
			fmt.Fprintln(out, "precheck-audits: interrupted; precheck stops")
			return 130
		}
		line := strings.Join(r.goTest(), " ")
		if code != 0 && failed.MatchString(buf.String()) {
			fmt.Fprintf(out, "precheck-audits: FAILED: %s\n", line)
			return code
		}
		if code != 0 {
			fmt.Fprintf(out, "precheck-audits: FAILED: the narrow load gate did not run %s: it ended (exit %d) without go test's verdict, for the reason above; precheck fails rather than skip a test line\n", line, code)
			return code
		}
		fmt.Fprintf(out, "precheck-audits: passed %d of %d: %s\n", i+1, len(plan), line)
	}
	return 0
}

// precheckSequenceEnv names the token make precheck draws once and exports to
// each of its gated commands (the Makefile's ABCD_PRECHECK_SEQUENCE line).
const precheckSequenceEnv = "ABCD_PRECHECK_SEQUENCE"

// sequenceShape is the token's shape, the one implement load --narrow-sequence
// takes.
var sequenceShape = regexp.MustCompile(`^[0-9a-f]{16,64}$`)

// sequenceFor is the gated sequence's token: make's, from env, when it set one,
// so every command of one precheck shares it, or a fresh one when the variable
// is absent. A set token not of the gate's shape is an error, never quietly
// replaced, and so is a set but empty one: make exports the variable whatever
// its draw printed, so empty is a draw that failed.
func sequenceFor(env []string) (string, error) {
	token, set := "", false
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, precheckSequenceEnv+"="); ok {
			token, set = v, true
		}
	}
	if set && token == "" {
		return "", fmt.Errorf("%s is set but empty: make's draw of the precheck's sequence printed nothing, so no run can share it", precheckSequenceEnv)
	}
	if !set {
		t, err := sequenceToken()
		if err != nil {
			return "", fmt.Errorf("no sequence token could be drawn: %v", err)
		}
		return t, nil
	}
	if !sequenceShape.MatchString(token) {
		return "", fmt.Errorf("%s is %q, not 16 to 64 lowercase hex digits, so no run can share the precheck's sequence", precheckSequenceEnv, token)
	}
	return token, nil
}

// sequenceToken is a fresh random token for one gated sequence, the shape
// abcd implement load --narrow-sequence takes.
func sequenceToken() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// lockedBuffer is a buffer the run's two output streams may write at once.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// withoutClock is env without make preflight's clock, which no test reads and
// which would change go's test cache key with every run (internal/testreuse
// strips it the same way).
func withoutClock(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		return strings.HasPrefix(kv, testreuse.ClockEnv+"=")
	})
}

// exitCode is a finished process's exit: its own code, 128 plus a signal that
// stopped it, and 1 for anything else that is not success.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if code := exit.ExitCode(); code > 0 {
			return code
		}
		if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal())
		}
	}
	return 1
}

// isAuditName reports whether a test's name says it holds every case of
// something to a rule: TestNo<Word> or TestEvery<Word>.
func isAuditName(name string) bool {
	for _, prefix := range []string{"TestNo", "TestEvery"} {
		if rest, ok := strings.CutPrefix(name, prefix); ok && rest != "" && rest[0] >= 'A' && rest[0] <= 'Z' {
			return true
		}
	}
	return false
}

// notAudits are the tests coverageGaps would name that are not audits of the
// committed tree, each with what it does instead. A key is package and name.
var notAudits = map[string]string{
	"./internal/core/implement/loop.TestEveryLaunchedWriterIsAWriter":        "checks in a fixture run that each model a runner was started on counts as a writer of the lane",
	"./internal/core/implement/loop.TestNoOtherModelHandsBack":               "hands back a lane of a fixture run whose class map holds only the writer's model",
	"./internal/core/landing.TestEveryWorktreesReceiptIsRead":                "reads the receipts of worktrees it adds to a fixture repository",
	"./internal/core/mode.TestEveryMarkerClearRemovesTheSessionFile":         "clears a question marker in a fixture checkout and checks its session file goes with it",
	"./internal/testreuse.TestNoListMeansNoReuse":                            "runs the check against a fixture repository with no list",
	"./internal/surface/cli.TestEveryExperimentScreenIsDrawnAsApproved":      "draws the experiment's screens in a repository of its own, against their stored pictures",
	"./internal/surface/cli.TestEveryExperimentScreenIsDrawnNarrowAndPlain":  "draws the same screens in a narrow window, without colour and without Unicode",
	"./internal/surface/cli.TestEveryWayOutOfTheStartScreenClearsItsLabAway": "leaves the Start screen each way it can be left, in a repository of its own",
}

// coverageGaps names, as package.name, each test precheck does not run whose
// name says it is an audit (isAuditName) and whose reach touches the
// repository tree by testreuse.ReachesTree, which is wider than the selection's
// detector: it follows helpers that start a process and counts any literal
// naming an ancestor directory. Precheck runs a test when its package is in
// whole, when its package is in named and pattern matches its name, or when
// selectAudits chooses it; notAudits names the rest that are not audits. An
// entry of exempt that names no test the detector finds is named too, so the
// list cannot outlive what it excuses.
//
// What it cannot see: an audit whose name does not start TestNo or TestEvery,
// unless the selection chooses it anyway, and a tree reached in a way neither
// detector reads (a helper in another package, a path built at run time).
func coverageGaps(root string, whole, named []string, pattern string, exempt map[string]string) ([]string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	dirs, err := testFiles(root)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	var gaps []string
	for dir, files := range dirs {
		pkg, err := packagePath(root, dir)
		if err != nil {
			return nil, err
		}
		if slices.Contains(whole, pkg) {
			continue
		}
		reaching, err := testreuse.ReachesTree(files)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pkg, err)
		}
		var chosen []string
		if !slices.Contains(named, pkg) {
			if chosen, err = testreuse.Audits(files); err != nil {
				return nil, fmt.Errorf("%s: %w", pkg, err)
			}
		}
		for _, name := range reaching {
			key := pkg + "." + name
			switch {
			case !isAuditName(name):
			case slices.Contains(named, pkg) && re.MatchString(name):
			case slices.Contains(chosen, name):
			case exempt[key] != "":
				used[key] = true
			default:
				gaps = append(gaps, key)
			}
		}
	}
	for key := range exempt {
		if !used[key] {
			gaps = append(gaps, key+" (named in notAudits, but no longer a test the detector finds outside precheck)")
		}
	}
	slices.Sort(gaps)
	return gaps, nil
}

// treeReaders are the functions of the command package that read the whole
// command tree: a test that calls one, itself or through a function of its
// package it names, audits that tree.
var treeReaders = []string{"allCommands", "CommandFacts"}

// treeAuditGaps names, as package.name, each test of the named packages that
// the pattern does not match although it is an audit of the command tree or of
// a set against its source: a test whose name says one thing is the other
// (Test...AreThe...), or one that reads the whole command tree (treeReaders).
// Neither reaches the repository tree, so coverageGaps cannot see them; both
// shapes lost preflights after a clean precheck (iss-2612052215167256).
func treeAuditGaps(root string, named []string, pattern string) ([]string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	var gaps []string
	for _, pkg := range named {
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(pkg, "./")))
		files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
		if err != nil {
			return nil, err
		}
		names, err := treeAudits(files)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pkg, err)
		}
		for _, name := range names {
			if !re.MatchString(name) {
				gaps = append(gaps, pkg+"."+name)
			}
		}
	}
	slices.Sort(gaps)
	return gaps, nil
}

// treeAudits names the tests in one package's test files that treeAuditGaps
// holds to the pattern.
func treeAudits(files []string) ([]string, error) {
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	for _, f := range files {
		file, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
				funcs[fn.Name.Name] = fn
			}
		}
	}
	callsReader := func(body *ast.BlockStmt) bool {
		found := false
		ast.Inspect(body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := call.Fun.(*ast.Ident); ok && slices.Contains(treeReaders, id.Name) {
					found = true
				}
			}
			return !found
		})
		return found
	}
	var out []string
	for name, fn := range funcs {
		if !isTestFunc(fn) {
			continue
		}
		if namesASetAgainstItsSource(name) || callsReader(fn.Body) {
			out = append(out, name)
			continue
		}
		hop := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && !hop {
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name != name {
					if h, ok := funcs[id.Name]; ok && callsReader(h.Body) {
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
	return out, nil
}

// namesASetAgainstItsSource reports whether a test's name says one set is
// another: Test<...>AreThe<Word>, as TestEnumFlagAnnotationsAreTheReadersSlices.
func namesASetAgainstItsSource(name string) bool {
	i := strings.Index(name, "AreThe")
	return i > len("Test") && i+len("AreThe") < len(name)
}
