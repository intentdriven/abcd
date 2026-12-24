// Package testshard lets one package's tests run as several test processes, so
// a package too long for go test's per-binary -timeout as one process fits it
// as several (iss-2610251004378066).
//
// A package opts in from its TestMain, after any branch that re-executes the
// test binary as something else and before the set-up its tests need:
//
//	if code, ok := testshard.Shard(); ok {
//		os.Exit(code)
//	}
//
// Shard does nothing unless the environment asks for shards: ShardsEnv set to a
// count above one, and the package's tests run with nothing but the flags Run
// knows to be safe to repeat (-test.timeout, -test.count, -test.v,
// -test.short, -test.failfast, -test.skip, -test.paniconexit0, and go test's
// own -test.testlogfile, which each shard writes apart and Shard merges, so go
// test's cache reads the inputs of every shard), and a -test.run it can deal
// by. Then it lists the package's tests, keeps those the -test.run names (all
// of them with none), deals them into that many shares of about equal weight
// (by the Weights a package passes ShardBy; Shard passes none, which deals
// them round-robin), runs that many copies of its own binary at once, each over
// one share under -test.run and each with its own -test.timeout, and writes
// each copy's output whole, in order, once all have ended. The result is a
// failure when any copy failed. Any other flag (a profile, -json's test2json
// stream, a fuzz or bench run) runs the package as one process, as without the
// variable. Each shard runs the TestMain again, as a shard, and so makes the
// set-up its share needs.
//
// A -test.run is dealt by only when go test started the binary (it passes
// -test.paniconexit0) and the pattern names top-level tests alone: no "/" and
// no space. A test binary that a test of its own package starts again, naming
// a helper by -test.run, so stays the one process the test talks to, and a
// pattern naming subtests stays as it was written.
//
// PartEnv narrows a run to one part of the package's tests, for a package too
// long for one runner (iss-2612021244212147): set to i/k, Shard deals the
// package's test list (under a -test.run, the tests it names) into k parts, by the same deal it shares out its
// processes by, and runs only the i-th, as the processes ShardsEnv asks for, or
// as one. The k runs of a package, one per part, run each of its tests once
// between them. A part that is not i/k with 1 <= i <= k is refused, exit 2, before
// any test runs. Where Shard would run the package as one process anyway, for a
// flag it cannot repeat or a list it cannot read, the part runs the whole
// package: a part never runs fewer tests than it was dealt.
//
// make preflight exports the variable, and so do CI's race passes and its plain
// pass on an inert change (ci.yml), with the same count (iss-2610290720087336,
// iss-2610302058222905). The macOS suite's race step exports the part
// cmd/ci-shard gives its shard, and only a shard that holds the one package
// cmd/ci-shard splits, alone, has one.
// The merged test log names both variables, so go test's cache keys a sharded
// result to the shard count and the part, and never replays it for a run as one
// process, which could hide a test that passes only after another in the same
// process, or for another part.
package testshard

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// ShardsEnv is the number of test processes a package that opts in runs as.
const ShardsEnv = "ABCD_TEST_SHARDS"

// PartEnv is the part of a package's tests a run tests, as i/k: the i-th of k
// parts. Unset or empty, the run tests the whole package.
const PartEnv = "ABCD_TEST_PART"

// childEnv marks a process Shard started, which runs its share as one.
const childEnv = "ABCD_TEST_SHARD_CHILD"

// Shard runs the test binary's tests as several processes, or one part of
// them, when the environment asks (see the package comment), returning their
// exit code and true; otherwise it returns false and the caller runs its tests.
func Shard() (int, bool) { return ShardBy(Weights{}) }

// Weights are what a package's tests are expected to take, the measure Shard deals
// them by: each part and each process gets a share of about equal weight, rather
// than an equal count of tests, so one process holding several long tests does not
// outlast the others (iss-2612031237052170). They only balance the shares: a stale
// or missing weight costs minutes, never a test.
type Weights struct {
	// Seconds is a test's expected seconds, by its top-level name.
	Seconds map[string]float64
	// Default is the weight of a test Seconds does not name, or names at zero or
	// less; 1 when it is zero or less itself.
	Default float64
}

// of is name's weight, always above zero.
func (w Weights) of(name string) float64 {
	if s, ok := w.Seconds[name]; ok && s > 0 {
		return s
	}
	if w.Default > 0 {
		return w.Default
	}
	return 1
}

// ShardBy is Shard, dealing the tests by w. With no weights every test weighs the
// same, and the deal is Shard's round-robin.
func ShardBy(w Weights) (int, bool) {
	p, ok, err := planFor(os.Getenv, os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "testshard: %v\n", err)
		return 2, true
	}
	if !ok {
		return 0, false
	}
	return runShards(os.Args[0], os.Args[1:], p, w, os.Stdout, os.Stderr), true
}

// plan is how Shard runs a package: its part of parts of the tests (1 of 1 for
// all of them), as procs processes.
type plan struct {
	procs, part, parts int
}

// planFor reports how to run the package, and whether Shard runs it at all:
// only outside a shard, with only the flags safe to repeat in every process, and
// for a count above one or a part of the package. An error is a part that cannot
// be read, which is refused wherever it is set.
func planFor(getenv func(string) string, args []string) (plan, bool, error) {
	if getenv(childEnv) != "" {
		return plan{}, false, nil
	}
	part, parts, err := readPart(getenv(PartEnv))
	if err != nil {
		return plan{}, false, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(getenv(ShardsEnv)))
	if err != nil || n < 2 {
		n = 1
	}
	if n == 1 && parts == 1 {
		return plan{}, false, nil
	}
	for _, a := range args {
		if !repeatable(a) {
			return plan{}, false, nil
		}
	}
	if _, ok := selection(args); !ok {
		return plan{}, false, nil
	}
	return plan{procs: n, part: part, parts: parts}, true, nil
}

// partRe is a part as PartEnv carries it.
var partRe = regexp.MustCompile(`^([1-9][0-9]{0,3})/([1-9][0-9]{0,3})$`)

// readPart reads PartEnv's value: 1 of 1 for none, and an error for anything that
// is not i/k with 1 <= i <= k.
func readPart(v string) (int, int, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 1, 1, nil
	}
	m := partRe.FindStringSubmatch(v)
	if m == nil {
		return 0, 0, fmt.Errorf("%s is %q; want i/k, the i-th of k parts of the package's tests", PartEnv, v)
	}
	part, _ := strconv.Atoi(m[1])
	parts, _ := strconv.Atoi(m[2])
	if part > parts {
		return 0, 0, fmt.Errorf("%s is %q; part %d of %d does not exist", PartEnv, v, part, parts)
	}
	return part, parts, nil
}

// repeatable reports whether a test binary flag means the same in every
// shard, -test.run among them, which selection reads. -test.v=test2json is left
// out: -json reads one framed stream.
func repeatable(arg string) bool {
	name, value, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
	switch name {
	case "test.timeout", "test.count", "test.short", "test.failfast", "test.paniconexit0", "test.testlogfile", "test.skip", "test.run":
		return true
	case "test.v":
		return value != "test2json"
	}
	return false
}

// selection reads the -test.run of args, the last one given as the flag
// package reads it: nil when none names anything. ok is false for one Shard
// does not deal by (see the package comment), a pattern that is none included,
// which the one process then reports.
func selection(args []string) (*regexp.Regexp, bool) {
	pattern, goTest := "", false
	for _, a := range args {
		name, value, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		switch name {
		case "test.run":
			pattern = value
		case "test.paniconexit0":
			goTest = true
		}
	}
	if pattern == "" {
		return nil, true
	}
	if !goTest || strings.ContainsAny(pattern, "/ \t\n") {
		return nil, false
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, false
	}
	return re, true
}

// selected are the names a -test.run of re runs: the tests, examples and fuzz
// targets it matches, never a benchmark, which only -test.bench runs.
func selected(names []string, re *regexp.Regexp) []string {
	var out []string
	for _, name := range names {
		if !strings.HasPrefix(name, "Benchmark") && re.MatchString(name) {
			out = append(out, name)
		}
	}
	return out
}

// split deals names into at most n non-empty shares by w, the partition both a
// package's parts and a part's processes are dealt by: heaviest first, each to the
// share that weighs least so far (the first such share on a tie), equal weights
// in the listing's order. Every name lands in exactly one share, no share weighs
// more than the lightest by more than one test, each share keeps the listing's
// order, and the same names and weights always deal the same way. With every
// weight equal it is a round-robin deal.
func split(names []string, n int, w Weights) [][]string {
	if n > len(names) {
		n = len(names)
	}
	order := make([]int, len(names))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(w.of(names[b]), w.of(names[a])) })
	loads := make([]float64, n)
	owner := make([]int, len(names))
	for _, i := range order {
		lightest := 0
		for s := 1; s < n; s++ {
			if loads[s] < loads[lightest] {
				lightest = s
			}
		}
		owner[i] = lightest
		loads[lightest] += w.of(names[i])
	}
	shares := make([][]string, n)
	for i, name := range names {
		shares[owner[i]] = append(shares[owner[i]], name)
	}
	return shares
}

// deal splits names into at most n non-empty shares by w, each a -test.run
// pattern matching exactly its names.
func deal(names []string, n int, w Weights) []string {
	shares := split(names, n, w)
	patterns := make([]string, len(shares))
	for i, s := range shares {
		quoted := make([]string, len(s))
		for j, name := range s {
			quoted[j] = regexp.QuoteMeta(name)
		}
		patterns[i] = "^(" + strings.Join(quoted, "|") + ")$"
	}
	return patterns
}

// runShards lists bin's tests, keeps those args' -test.run names and then p's
// part of them, runs p.procs copies of it at once over a share each, and writes
// their output in order once every copy has ended.
func runShards(bin string, args []string, p plan, w Weights, stdout, stderr io.Writer) int {
	env := append(os.Environ(), childEnv+"=1")
	list := exec.Command(bin, "-test.list", ".")
	list.Env = env
	out, err := list.Output()
	if err != nil {
		fmt.Fprintf(stderr, "testshard: listing the tests failed (%v); running all of them as one process\n", err)
		return single(bin, args, env, stdout, stderr)
	}
	var names []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "ok ") {
			names = append(names, l)
		}
	}
	if len(names) == 0 {
		return single(bin, args, env, stdout, stderr)
	}
	total := len(names)
	if re, _ := selection(args); re != nil {
		// A whole package none of whose tests is named runs as written, so go
		// test says there was nothing to run.
		if names = selected(names, re); len(names) == 0 && p.parts == 1 {
			return single(bin, args, env, stdout, stderr)
		}
	}
	label := ""
	if p.parts > 1 {
		label = fmt.Sprintf("part %d of %d, ", p.part, p.parts)
		all := names
		names = nil
		if shares := split(all, p.parts, w); p.part <= len(shares) {
			names = shares[p.part-1]
		}
		count := fmt.Sprintf("testshard: part %d of %d: %d of the package's %d tests\n", p.part, p.parts, len(names), total)
		fmt.Fprint(stdout, count)
		// go test drops a passing package's output, stderr included, so the
		// count also goes to the runner's job summary, where a green shard shows it.
		if f := os.Getenv("GITHUB_STEP_SUMMARY"); f != "" {
			if sf, err := os.OpenFile(f, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600); err == nil {
				_, _ = sf.WriteString(count)
				_ = sf.Close()
			}
		}
	}
	patterns := deal(names, p.procs, w)
	logfile, rest := testlogArg(args)

	cmds := make([]*exec.Cmd, len(patterns))
	outs := make([]bytes.Buffer, len(patterns))
	for i, pattern := range patterns {
		// After any -test.run of the caller's, so this one stands: it names
		// only tests the caller's named.
		a := append(append([]string{}, rest...), "-test.run="+pattern)
		if logfile != "" {
			a = append(a, "-test.testlogfile="+shardLog(logfile, i))
		}
		c := exec.Command(bin, a...)
		c.Env = env
		c.Stdout, c.Stderr = &outs[i], &outs[i]
		cmds[i] = c
	}
	// A signal to this process, go test's own timeout among them, reaches
	// every shard, which then dumps its goroutines as one process would.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer signal.Stop(sig)
	codes := make([]int, len(cmds))
	var wg sync.WaitGroup
	for i, c := range cmds {
		if err := c.Start(); err != nil {
			fmt.Fprintf(&outs[i], "testshard: shard %d did not start: %v\n", i+1, err)
			codes[i] = 1
			continue
		}
		wg.Add(1)
		go func(i int, c *exec.Cmd) {
			defer wg.Done()
			codes[i] = exitCode(c.Wait())
		}(i, c)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	for waiting := true; waiting; {
		select {
		case s := <-sig:
			for _, c := range cmds {
				if c.Process != nil {
					_ = c.Process.Signal(s)
				}
			}
		case <-done:
			waiting = false
		}
	}

	if logfile != "" {
		// go test stores no failure, so only a run whose every shard passed
		// needs the joined log.
		if !slices.ContainsFunc(codes, func(c int) bool { return c != 0 }) {
			if err := mergeLogs(logfile, len(cmds)); err != nil {
				fmt.Fprintf(stderr, "testshard: %v\n", err)
			}
		}
		// The shards' own logs are full size, so they go now, whatever the run
		// came to, not when go test removes its work folder.
		for i := range cmds {
			_ = os.Remove(shardLog(logfile, i))
		}
	}
	code := 0
	var failed []string
	for i := range cmds {
		fmt.Fprintf(stdout, "=== testshard: %sshard %d of %d\n", label, i+1, len(cmds))
		_, _ = stdout.Write(outs[i].Bytes())
		if codes[i] != 0 {
			code = 1
			failed = append(failed, strconv.Itoa(i+1))
		}
	}
	if code != 0 {
		fmt.Fprintf(stdout, "testshard: %sshard %s of %d failed\n", label, strings.Join(failed, ", "), len(cmds))
	}
	return code
}

// testlogArg splits go test's -test.testlogfile out of args, returning its
// file and the rest.
func testlogArg(args []string) (string, []string) {
	var file string
	var rest []string
	for _, a := range args {
		if v, ok := strings.CutPrefix(strings.TrimLeft(a, "-"), "test.testlogfile="); ok {
			file = v
			continue
		}
		rest = append(rest, a)
	}
	return file, rest
}

// shardLog is the test log shard i writes, beside go test's own.
func shardLog(file string, i int) string { return file + ".shard" + strconv.Itoa(i+1) }

// testlogMagic opens every test log (testing/internal/testdeps, read by
// cmd/go/internal/test).
const testlogMagic = "# test log\n"

// mergeLogs writes the n shards' test logs into file as one log: ShardsEnv
// and PartEnv first, which no shard logs since each reads them before its tests
// start, then each shard's inputs after a chdir back to the package directory
// every shard started in, so the relative paths in each resolve as they did.
// Between one chdir and the next each line is written once, where it first came.
// It leaves the shards' own logs for its caller to remove.
//
// It is for a run whose every shard passed. Such a shard wrote its log whole,
// under its header, as m.Run returned. A log that is missing, empty, without its
// header, broken off in the middle of a line or unreadable says a shard ended
// some other way: it is an error, and leaves no joined log, so go test stores no
// result that misses an input. The one exception: a shard that ends with status 0
// before m.Run returned, its log cut exactly at a line's end, still looks whole,
// a limit a package run as one process has too. A passing run that prints this
// error is safe: its result is not stored, and the package only runs again next
// time.
//
// Go test logs every file and variable a test looks at, each time it looks, and
// goes through the log line by line when it stores a result and before it
// reuses one, keeping the whole log in its build cache. A long package's lines
// are nearly all repeats. A repeat names no input the first did not: go test
// reads each line by itself but for the folder the last chdir named.
func mergeLogs(file string, n int) (err error) {
	// The joined log takes file's name only once it is whole.
	whole := file + ".joining"
	defer func() {
		_ = os.Remove(whole)
		if err != nil {
			err = fmt.Errorf("the test log was not merged: %w", err)
		}
	}()
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(whole, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	// The writer keeps its first error, which Flush returns.
	j := joinedLog{w: bufio.NewWriter(out), seen: map[string]struct{}{}}
	j.add([]byte(testlogMagic))
	j.add([]byte("getenv " + ShardsEnv + "\n"))
	j.add([]byte("getenv " + PartEnv + "\n"))
	for i := 0; i < n && err == nil; i++ {
		err = j.addShard(shardLog(file, i), dir)
	}
	if err := cmp.Or(err, j.w.Flush(), out.Close()); err != nil {
		return err
	}
	return os.Rename(whole, file)
}

// joinedLog writes a test log, each line once between one chdir and the next.
type joinedLog struct {
	w *bufio.Writer
	// seen holds the lines written since the last chdir, whole.
	seen map[string]struct{}
}

// add writes line, which ends in a newline, unless it was written since the
// last chdir. A chdir is always written, and every line after it is new: a
// relative name then means another file.
func (j *joinedLog) add(line []byte) {
	if bytes.HasPrefix(line, []byte("chdir ")) {
		// A new map: clearing one costs its size, at every chdir.
		j.seen = map[string]struct{}{}
	} else {
		// Looking a line up allocates nothing, so a repeat costs no memory.
		if _, ok := j.seen[string(line)]; ok {
			return
		}
		j.seen[string(line)] = struct{}{}
	}
	_, _ = j.w.Write(line)
}

// addShard adds the lines of the shard's log name, of any length, after a chdir
// to dir. The log must be there, open with testlogMagic and end in a newline:
// joined to the next part, a last line cut short and that part's chdir would
// read as one.
func (j *joinedLog) addShard(name, dir string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	j.add([]byte("chdir " + dir + "\n"))
	r := bufio.NewReaderSize(f, 1<<16)
	var long []byte // the start of a line longer than r's buffer
	header := false // whether the first line, the log's header, has been read
	for {
		line, err := r.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = append(long, line...)
			continue
		}
		if len(long) > 0 {
			long = append(long, line...)
			line, long = long, long[:0]
		}
		if err == io.EOF {
			switch {
			case len(line) > 0:
				return fmt.Errorf("%s breaks off in the middle of a line", name)
			case !header:
				return fmt.Errorf("%s is empty", name)
			}
			return nil
		}
		if err != nil {
			return err
		}
		if header {
			j.add(line)
		} else if string(line) != testlogMagic {
			return fmt.Errorf("%s does not open with the test log's header", name)
		}
		header = true
	}
}

// single runs bin's tests as one process.
func single(bin string, args, env []string, stdout, stderr io.Writer) int {
	c := exec.Command(bin, args...)
	c.Env = env
	c.Stdout, c.Stderr = stdout, stderr
	return exitCode(c.Run())
}

// exitCode is a finished process's exit status: 0 for none, 1 for an error
// that carries no status.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() > 0 {
		return ee.ExitCode()
	}
	return 1
}
