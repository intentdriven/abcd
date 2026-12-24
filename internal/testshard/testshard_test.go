package testshard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// selfTestEnv runs this package's own binary as a package that opts in, its
// probes recording under the directory it names which process ran them.
const selfTestEnv = "ABCD_TESTSHARD_SELFTEST"

// failEnv makes the failing probe fail.
const failEnv = "ABCD_TESTSHARD_FAIL"

// endEnv makes the failing probe end its process before m.Run returns: "fail"
// with status 1 and a log broken off in the middle of a line, "pass" with status
// 0 and an empty log, as a test that replaces its process.
const endEnv = "ABCD_TESTSHARD_END"

func TestMain(m *testing.M) {
	if os.Getenv(selfTestEnv) != "" {
		if code, ok := ShardBy(probeWeights); ok {
			os.Exit(code)
		}
	}
	// A part run below appends its count to the job summary the runner names, and
	// each self-test inherits this process's environment: without this, every CI
	// job that tests this package would show the self-tests' counts as its own.
	// The one test that reads the summary names a file of its own.
	_ = os.Unsetenv("GITHUB_STEP_SUMMARY")
	os.Exit(m.Run())
}

// probeWeights are the weights the self-test deals by: one probe six times the
// others, so the deal by weight is not the round-robin one.
var probeWeights = Weights{Seconds: map[string]float64{"TestProbeA": 6}, Default: 1}

// probes are the tests the self-test deals out.
var probes = []string{"TestProbeA", "TestProbeB", "TestProbeC", "TestProbeD", "TestProbeE", "TestProbeFail"}

// probe records, in self-test mode, that this process ran the test.
func probe(t *testing.T) {
	dir := os.Getenv(selfTestEnv)
	if dir == "" {
		return
	}
	// O_EXCL: a test dealt to two shards fails the second time it runs.
	f, err := os.OpenFile(filepath.Join(dir, t.Name()), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		t.Fatalf("%s ran twice: %v", t.Name(), err)
	}
	_, err = f.WriteString(strconv.Itoa(os.Getpid()))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatal(err)
	}
	if t.Name() != "TestProbeFail" {
		return
	}
	if os.Getenv(failEnv) != "" {
		t.Fatal("the probe was asked to fail")
	}
	switch os.Getenv(endEnv) {
	case "fail":
		// A name longer than the log's buffer leaves its line broken off at the exit.
		_ = os.Getenv(strings.Repeat("N", 10_000))
		os.Exit(1)
	case "pass":
		t.Fatal(syscall.Exec(os.Args[0], []string{os.Args[0], "-test.list=^$"}, os.Environ()))
	}
}

func TestProbeA(t *testing.T)    { probe(t) }
func TestProbeB(t *testing.T)    { probe(t) }
func TestProbeC(t *testing.T)    { probe(t) }
func TestProbeD(t *testing.T)    { probe(t) }
func TestProbeE(t *testing.T)    { probe(t) }
func TestProbeFail(t *testing.T) { probe(t) }

// selfTest runs this binary as a package that opts in, over three shards,
// with go test's own flags and env, and returns its output, its exit code, the
// pid each test ran in, and the test log go test would read, failing t when a
// shard's own log is left behind.
func selfTest(t *testing.T, env ...string) (string, int, map[string]string, string) {
	t.Helper()
	dir := t.TempDir()
	logfile := filepath.Join(t.TempDir(), "testlog.txt")
	cmd := exec.Command(os.Args[0], "-test.paniconexit0", "-test.timeout=2m0s", "-test.testlogfile="+logfile)
	cmd.Env = append(os.Environ(), selfTestEnv+"="+dir, ShardsEnv+"=3", PartEnv+"=")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	ran := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		pid, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		ran[e.Name()] = string(pid)
	}
	if left, _ := filepath.Glob(logfile + ".shard*"); len(left) != 0 {
		t.Errorf("shard logs left behind: %v", left)
	}
	log, _ := os.ReadFile(logfile)
	return string(out), code, ran, string(log)
}

// TestEveryTestRunsOnceAcrossTheShards: with the shards asked for, every test
// of the package runs, each once, in more than one process, the run passes,
// and go test's test log is one log, naming the shard count and merged from
// every shard's, with no shard's own left behind (iss-2610251004378066).
func TestEveryTestRunsOnceAcrossTheShards(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	out, code, ran, log := selfTest(t)
	if code != 0 {
		t.Fatalf("exit %d; want 0:\n%s", code, out)
	}
	for _, p := range probes {
		if _, ok := ran[p]; !ok {
			t.Errorf("%s did not run:\n%s", p, out)
		}
	}
	pids := map[string]bool{}
	for _, pid := range ran {
		pids[pid] = true
	}
	if len(pids) != 3 {
		t.Errorf("the probes ran in %d processes; want the 3 shards asked for: %v", len(pids), ran)
	}
	if n := strings.Count(out, "=== testshard: shard "); n != 3 {
		t.Errorf("the output names %d shards; want 3:\n%s", n, out)
	}
	if !strings.HasPrefix(log, testlogMagic+"getenv "+ShardsEnv+"\n") || strings.Count(log, testlogMagic) != 1 || strings.Count(log, "\nchdir ") != 3 {
		t.Errorf("the test log is not one log of three shards:\n%s", log)
	}
}

// TestASkipReachesEveryShard: a -skip holds in every process, so the check's
// split of a package keeps the shards a long package needs, and no shard runs a
// test the -skip names.
func TestASkipReachesEveryShard(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.timeout=2m0s", "-test.skip=^TestProbeC$")
	cmd.Env = append(os.Environ(), selfTestEnv+"="+dir, ShardsEnv+"=3", PartEnv+"=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	if n := strings.Count(string(out), "=== testshard: shard "); n != 3 {
		t.Errorf("the output names %d shards; want 3:\n%s", n, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "TestProbeC")); !os.IsNotExist(err) {
		t.Errorf("a shard ran the test the -skip names: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "TestProbeA")); err != nil {
		t.Errorf("a test the -skip does not name did not run: %v", err)
	}
}

// runOnly runs this binary as a package that opts in, over three shards, with
// go test's own flags and a -run of pattern, its probes recording under dir.
func runOnly(t *testing.T, dir, pattern string, extra ...string) string {
	t.Helper()
	args := append([]string{"-test.paniconexit0", "-test.timeout=2m0s", "-test.run=" + pattern}, extra...)
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), selfTestEnv+"="+dir, ShardsEnv+"=3", PartEnv+"=", failEnv+"=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("-run %s: %v:\n%s", pattern, err, out)
	}
	return string(out)
}

// ranUnder are the probes recorded under dir and the processes they ran in.
func ranUnder(t *testing.T, dir string) ([]string, int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	pids := map[string]bool{}
	for _, e := range entries {
		pid, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, e.Name())
		pids[string(pid)] = true
	}
	return names, len(pids)
}

// TestARunIsDealtAcrossTheShards: the tests a -run names run each once, in as
// many processes as asked for, and no other test runs, a -skip still holding.
// The race stage runs its always-rerun tests by name, the longest run of all
// (iss-2612230009226782). A -run naming no test says so, as one process does.
func TestARunIsDealtAcrossTheShards(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	dir := t.TempDir()
	out := runOnly(t, dir, "^(TestProbeA|TestProbeB|TestProbeD|TestProbeE)$", "-test.skip=^TestProbeE$")
	names, procs := ranUnder(t, dir)
	if want := []string{"TestProbeA", "TestProbeB", "TestProbeD"}; !slices.Equal(names, want) {
		t.Errorf("ran %v; want %v:\n%s", names, want, out)
	}
	if procs != 3 || strings.Count(out, "=== testshard: shard ") != 3 {
		t.Errorf("the named tests ran in %d processes; want the 3 shards asked for:\n%s", procs, out)
	}
	dir = t.TempDir()
	out = runOnly(t, dir, "^TestNoSuchProbe$")
	if names, _ := ranUnder(t, dir); len(names) != 0 || !strings.Contains(out, "no tests to run") || strings.Contains(out, "=== testshard:") {
		t.Errorf("a -run naming no test ran %v and said:\n%s", names, out)
	}
}

// TestThePartsDealARunsTestsBetweenThem: under a -run the parts of a package
// run the tests it names once between them, and no other.
func TestThePartsDealARunsTestsBetweenThem(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	// One directory for both parts: a probe both ran fails the second time it
	// writes its record.
	dir := t.TempDir()
	for _, part := range []string{"1/2", "2/2"} {
		cmd := exec.Command(os.Args[0], "-test.paniconexit0", "-test.timeout=2m0s", "-test.run=^(TestProbeA|TestProbeC)$")
		cmd.Env = append(os.Environ(), selfTestEnv+"="+dir, ShardsEnv+"=3", PartEnv+"="+part, failEnv+"=")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("part %s: %v:\n%s", part, err, out)
		} else if !strings.Contains(string(out), "1 of the package's ") {
			t.Errorf("part %s does not hold one of the two named tests:\n%s", part, out)
		}
	}
	if names, _ := ranUnder(t, dir); !slices.Equal(names, []string{"TestProbeA", "TestProbeC"}) {
		t.Errorf("the parts ran %v; want the two tests the -run names", names)
	}
}

// TestAFailingShardFailsTheRun: one test failing in one shard fails the run,
// and its failure is in the output.
func TestAFailingShardFailsTheRun(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	out, code, ran, _ := selfTest(t, failEnv+"=1")
	if code == 0 {
		t.Fatalf("exit 0 with a failing test; want a failure:\n%s", out)
	}
	if !strings.Contains(out, "--- FAIL: TestProbeFail") || !regexp.MustCompile(`testshard: shard \d of 3 failed`).MatchString(out) {
		t.Errorf("the output does not carry the failure and name its shard:\n%s", out)
	}
	if len(ran) != len(probes) {
		t.Errorf("ran %d probes; want every one, the failure stopping only its own: %v", len(ran), ran)
	}
}

// TestAFailedRunSaysNothingOfTheLog: go test stores no failure, so a run with a
// failed shard joins no log and prints no line about one, though the shard's own
// broke off, as a panic leaves it.
func TestAFailedRunSaysNothingOfTheLog(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	out, code, _, log := selfTest(t, endEnv+"=fail")
	if code == 0 {
		t.Fatalf("exit 0 with a shard that exited 1:\n%s", out)
	}
	if strings.Contains(out, "test log") || log != "" {
		t.Errorf("a failed run joined a log of %d bytes and said:\n%s", len(log), out)
	}
}

// TestAShardThatEndsEarlyLeavesNoJoinedLog: a shard that ends with status 0
// before m.Run returns passes and logs nothing, so no log is joined, and go test
// cannot store a result that misses what that shard read.
func TestAShardThatEndsEarlyLeavesNoJoinedLog(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	out, code, _, log := selfTest(t, endEnv+"=pass")
	if code != 0 {
		t.Fatalf("exit %d; want 0:\n%s", code, out)
	}
	if log != "" || !strings.Contains(out, "the test log was not merged") {
		t.Errorf("a shard that logged nothing left a joined log of %d bytes:\n%s", len(log), out)
	}
}

// TestShardsOnlyForTheWholePackage: a count of one or less, a shard's own
// process, a profile, -json's stream and a -run that cannot be dealt by (one
// naming subtests, one that is no pattern, one of a test binary no go test
// started) each run the package as one process. A part narrows the package even with no count,
// and only where the processes could run: anywhere else the whole package runs,
// so a part never runs fewer tests than it was dealt.
func TestShardsOnlyForTheWholePackage(t *testing.T) {
	env := func(kv ...string) func(string) string {
		return func(k string) string {
			for i := 0; i+1 < len(kv); i += 2 {
				if kv[i] == k {
					return kv[i+1]
				}
			}
			return ""
		}
	}
	goTest := []string{"-test.paniconexit0", "-test.timeout=40m0s", "-test.testlogfile=/x/testlog.txt"}
	whole := plan{}
	for _, c := range []struct {
		name   string
		getenv func(string) string
		args   []string
		want   plan
	}{
		{"asked for three", env(ShardsEnv, "3"), goTest, plan{procs: 3, part: 1, parts: 1}},
		{"verbose", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.v=true", "-test.count=1"), plan{procs: 3, part: 1, parts: 1}},
		{"unset", env(), goTest, whole},
		{"one", env(ShardsEnv, "1"), goTest, whole},
		{"not a number", env(ShardsEnv, "many"), goTest, whole},
		{"a shard's own process", env(ShardsEnv, "3", childEnv, "1"), goTest, whole},
		{"a -skip", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.skip=^TestX$"), plan{procs: 3, part: 1, parts: 1}},
		{"a -run of names", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.run=^(TestX|TestY)$"), plan{procs: 3, part: 1, parts: 1}},
		{"a -run naming subtests", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.run=TestX/sub"), whole},
		{"a -run that is no pattern", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.run=("), whole},
		{"a -run with a space", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.run=Test X"), whole},
		{"a helper the binary starts again", env(ShardsEnv, "3"), []string{"-test.run=^TestX$", "-test.count=1"}, whole},
		{"a profile", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.coverprofile=c.out"), whole},
		{"-json", env(ShardsEnv, "3"), append(slices.Clone(goTest), "-test.v=test2json"), whole},
		{"a part of three processes", env(ShardsEnv, "3", PartEnv, "2/3"), goTest, plan{procs: 3, part: 2, parts: 3}},
		{"a part with no count", env(PartEnv, "3/3"), goTest, plan{procs: 1, part: 3, parts: 3}},
		{"a part padded with space", env(ShardsEnv, "3", PartEnv, " 1/2\n"), goTest, plan{procs: 3, part: 1, parts: 2}},
		{"an empty part", env(ShardsEnv, "3", PartEnv, ""), goTest, plan{procs: 3, part: 1, parts: 1}},
		{"the one part of one", env(PartEnv, "1/1"), goTest, whole},
		{"a part in a shard's own process", env(ShardsEnv, "3", PartEnv, "2/3", childEnv, "1"), goTest, whole},
		{"a part under a -run of names", env(ShardsEnv, "3", PartEnv, "2/3"), append(slices.Clone(goTest), "-test.run=^TestX$"), plan{procs: 3, part: 2, parts: 3}},
		{"a part under a -run naming subtests", env(ShardsEnv, "3", PartEnv, "2/3"), append(slices.Clone(goTest), "-test.run=TestX/sub"), whole},
	} {
		p, ok, err := planFor(c.getenv, c.args)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !ok {
			p = whole
		}
		if p != c.want {
			t.Errorf("%s: plan %+v; want %+v", c.name, p, c.want)
		}
	}
}

// TestAPartThatCannotBeReadIsRefused: a part is the i-th of k, 1 <= i <= k, and
// anything else is refused, never read as the whole package or as nothing: a
// typo in a workflow would otherwise test what nobody asked for, with no word said.
func TestAPartThatCannotBeReadIsRefused(t *testing.T) {
	for _, bad := range []string{"0/3", "4/3", "3", "a/b", "1/0", "-1/3", "1/3/2", "1 / 3", "2/", "/3"} {
		getenv := func(k string) string {
			if k == PartEnv {
				return bad
			}
			return ""
		}
		if _, _, err := planFor(getenv, nil); err == nil || !strings.Contains(err.Error(), PartEnv) {
			t.Errorf("%s=%q: err %v; want a refusal naming %s", PartEnv, bad, err, PartEnv)
		}
	}
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	// Run as a package that opts in, the refusal fails the run before any test.
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.timeout=2m0s")
	cmd.Env = append(os.Environ(), selfTestEnv+"="+dir, ShardsEnv+"=3", PartEnv+"=4/3")
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 2 {
		t.Errorf("exit %v with %s=4/3; want 2:\n%s", err, PartEnv, out)
	}
	if !strings.Contains(string(out), PartEnv) {
		t.Errorf("the refusal does not name %s:\n%s", PartEnv, out)
	}
	if ran, _ := os.ReadDir(dir); len(ran) != 0 {
		t.Errorf("%d probes ran under a part that cannot be read", len(ran))
	}
}

// listed is this package's test list, as runShards reads it.
func listed(t *testing.T) []string {
	t.Helper()
	list := exec.Command(os.Args[0], "-test.list", ".")
	list.Env = append(os.Environ(), selfTestEnv+"=")
	out, err := list.Output()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "ok ") {
			names = append(names, l)
		}
	}
	return names
}

// partRun runs this binary as a package that opts in, as part of parts over procs
// processes, its probes recording under dir, and returns its output, exit code and
// the test log go test would read.
func partRun(t *testing.T, dir string, part, parts, procs int, fail bool) (string, int, string) {
	t.Helper()
	logfile := filepath.Join(t.TempDir(), "testlog.txt")
	cmd := exec.Command(os.Args[0], "-test.paniconexit0", "-test.timeout=2m0s", "-test.testlogfile="+logfile)
	cmd.Env = append(os.Environ(), selfTestEnv+"="+dir, ShardsEnv+"="+strconv.Itoa(procs),
		PartEnv+"="+strconv.Itoa(part)+"/"+strconv.Itoa(parts), failEnv+"=")
	if fail {
		cmd.Env = append(cmd.Env, failEnv+"=1")
	}
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	if left, _ := filepath.Glob(logfile + ".shard*"); len(left) != 0 {
		t.Errorf("shard logs left behind: %v", left)
	}
	log, _ := os.ReadFile(logfile)
	return string(out), code, string(log)
}

// TestThePartsRunEveryTestOnceBetweenThem: the parts of a package, each run on its
// own as a macOS shard runs one (cmd/ci-shard), run every test of the package once
// between them, and each runs exactly its share of the package's test list dealt
// by the package's weights, the partition the processes are dealt by. A part still
// runs as the processes asked for, and its test log names the part, so go test's
// cache never replays a part's result for the whole package.
func TestThePartsRunEveryTestOnceBetweenThem(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	names := listed(t)
	const parts = 3
	shares := split(names, parts, probeWeights)
	share := map[string]int{}
	for i, s := range shares {
		for _, name := range s {
			share[name] = i
		}
	}
	moved := false
	for i, name := range names {
		if slices.Contains(probes, name) && share[name] != i%parts {
			moved = true
		}
	}
	if !moved {
		t.Fatalf("the probes' weights deal them as round-robin does, so this test could not tell the two apart: %q", shares)
	}
	// One directory for all three: a probe that two parts both ran fails the second
	// time it writes its record.
	dir := t.TempDir()
	seen := map[string]bool{}
	for part := 1; part <= parts; part++ {
		before, _ := os.ReadDir(dir)
		out, code, log := partRun(t, dir, part, parts, 2, false)
		if code != 0 {
			t.Fatalf("part %d of %d: exit %d:\n%s", part, parts, code, out)
		}
		after, _ := os.ReadDir(dir)
		ran := map[string]bool{}
		for _, e := range after {
			if !slices.ContainsFunc(before, func(b os.DirEntry) bool { return b.Name() == e.Name() }) {
				ran[e.Name()] = true
			}
		}
		for _, name := range names {
			want := share[name] == part-1
			if !slices.Contains(probes, name) {
				continue
			}
			if ran[name] != want {
				t.Errorf("part %d of %d: %s ran=%v; want %v, its share of the listing by weight", part, parts, name, ran[name], want)
			}
			if ran[name] {
				seen[name] = true
			}
		}
		if n := strings.Count(out, fmt.Sprintf("=== testshard: part %d of %d, shard ", part, parts)); n != 2 {
			t.Errorf("part %d of %d: the output names %d of its processes; want the 2 asked for, each with its part:\n%s",
				part, parts, n, out)
		}
		if !strings.Contains(log, "\ngetenv "+PartEnv+"\n") {
			t.Errorf("part %d of %d: the test log does not name %s, so go test's cache could replay it for the whole package:\n%s",
				part, parts, PartEnv, log)
		}
	}
	for _, p := range probes {
		if !seen[p] {
			t.Errorf("%s ran in no part", p)
		}
	}
}

// TestAFailureInAPartFailsItsRun: a test failing in a part fails that part's run,
// named, as it does a whole package's.
func TestAFailureInAPartFailsItsRun(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	failed := false
	for part := 1; part <= 2; part++ {
		out, code, _ := partRun(t, t.TempDir(), part, 2, 3, true)
		if !strings.Contains(out, "TestProbeFail") {
			if code != 0 {
				t.Errorf("part %d of 2 holds no failing probe and exited %d:\n%s", part, code, out)
			}
			continue
		}
		failed = true
		if code == 0 || !strings.Contains(out, "--- FAIL: TestProbeFail") {
			t.Errorf("part %d of 2 holds the failing probe and exited %d:\n%s", part, code, out)
		}
	}
	if !failed {
		t.Error("no part ran the failing probe")
	}
}

// TestDealMatchesEachNameInExactlyOneShare: every name is matched by exactly
// one share's pattern, and by none as a prefix of a longer name.
func TestDealMatchesEachNameInExactlyOneShare(t *testing.T) {
	names := []string{"TestA", "TestAB", "TestB", "TestC.x", "ExampleA", "FuzzA", "TestD"}
	pats := deal(names, 3, Weights{Seconds: map[string]float64{"TestB": 5}})
	if len(pats) != 3 {
		t.Fatalf("%d shares; want 3", len(pats))
	}
	for _, name := range append(slices.Clone(names), "TestABC", "TestCxx") {
		matched := 0
		for _, p := range pats {
			if regexp.MustCompile(p).MatchString(name) {
				matched++
			}
		}
		want := 1
		if !slices.Contains(names, name) {
			want = 0
		}
		if matched != want {
			t.Errorf("%s is matched by %d shares; want %d (%q)", name, matched, want, pats)
		}
	}
	if got := deal([]string{"TestA"}, 4, Weights{}); len(got) != 1 {
		t.Errorf("one name over four shares made %d shares; want 1", len(got))
	}
}

// TestAPartsTestCountReachesTheJobSummary: go test drops a passing package's
// output, stdout and stderr alike, unless it runs with -v, so the count of tests a
// part ran is also appended to the job summary file the runner names, where a
// green shard still shows it.
func TestAPartsTestCountReachesTheJobSummary(t *testing.T) {
	if os.Getenv(selfTestEnv) != "" {
		return
	}
	summary := filepath.Join(t.TempDir(), "summary.md")
	cmd := exec.Command(os.Args[0], "-test.paniconexit0", "-test.timeout=2m0s")
	cmd.Env = append(os.Environ(), selfTestEnv+"="+t.TempDir(), ShardsEnv+"=2", PartEnv+"=2/3",
		failEnv+"=", "GITHUB_STEP_SUMMARY="+summary)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("part run failed: %v\n%s", err, out)
	}
	// Part 2 of 3 holds the second share of the deal the part run makes, by the
	// weights TestMain hands it.
	names := listed(t)
	share := len(split(names, 3, probeWeights)[1])
	want := fmt.Sprintf("testshard: part 2 of 3: %d of the package's %d tests\n", share, len(names))
	if got, _ := os.ReadFile(summary); string(got) != want {
		t.Errorf("the job summary holds %q; want exactly %q", got, want)
	}
}

// TestADealByWeightBalancesTheShares: each name lands in exactly one share, the
// heaviest shares carry about the same weight (no share heavier than the lightest
// by more than one test's weight, the most a deal of whole tests can promise), the
// same names deal the same way every time, each share keeps the listing's order,
// and with no weights the deal is round-robin, as it was.
func TestADealByWeightBalancesTheShares(t *testing.T) {
	names := []string{"TestA", "TestB", "TestC", "TestD", "TestE", "TestF", "TestG", "TestH", "TestI", "TestJ"}
	// Round-robin would put the three heavy tests in one share.
	w := Weights{Seconds: map[string]float64{"TestA": 9, "TestB": 1, "TestD": 8, "TestG": 7}, Default: 2}
	shares := split(names, 3, w)
	if len(shares) != 3 {
		t.Fatalf("%d shares; want 3", len(shares))
	}
	seen := map[string]int{}
	var loads []float64
	heaviest := 0.0
	for _, s := range shares {
		if len(s) == 0 {
			t.Errorf("an empty share: %q", shares)
		}
		load := 0.0
		for i, name := range s {
			seen[name]++
			load += w.of(name)
			heaviest = max(heaviest, w.of(name))
			if i > 0 && slices.Index(names, s[i-1]) > slices.Index(names, name) {
				t.Errorf("a share out of the listing's order: %q", s)
			}
		}
		loads = append(loads, load)
	}
	for _, name := range names {
		if seen[name] != 1 {
			t.Errorf("%s is in %d shares; want 1: %q", name, seen[name], shares)
		}
	}
	if spread := slices.Max(loads) - slices.Min(loads); spread > heaviest {
		t.Errorf("the shares weigh %v, %v apart; want at most one test's %v: %q", loads, spread, heaviest, shares)
	}
	if again := split(names, 3, w); !slices.EqualFunc(again, shares, slices.Equal) {
		t.Errorf("the same names dealt %q, then %q", shares, again)
	}
	robin := split(names, 3, Weights{})
	for i, name := range names {
		if !slices.Contains(robin[i%3], name) {
			t.Errorf("with no weights %s is not in share %d, its round-robin place: %q", name, i%3+1, robin)
		}
	}
}

// joinedHead opens every joined log, before the first part's chdir.
const joinedHead = testlogMagic + "getenv " + ShardsEnv + "\ngetenv " + PartEnv + "\n"

// shardLogs writes logs as the test logs of a package's shards and returns the
// file the joined log goes to.
func shardLogs(t *testing.T, logs ...string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "testlog.txt")
	for i, log := range logs {
		if err := os.WriteFile(shardLog(file, i), []byte(log), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return file
}

// join joins the logs of n shards into file and returns the joined log, "" when
// there is none, with mergeLogs' error. It fails t when anything but the joined
// log and the shards' own, which are its caller's to remove, is left.
func join(t *testing.T, file string, n int) (string, error) {
	t.Helper()
	merr := mergeLogs(file, n)
	left, err := os.ReadDir(filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		if e.Name() != filepath.Base(file) && !strings.HasPrefix(e.Name(), filepath.Base(file)+".shard") {
			t.Errorf("%s is left beside the joined log", e.Name())
		}
	}
	log, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(log), merr
}

// TestTheJoinedLogKeepsEachLineOncePerFolder: a line comes out once, where it
// first came, until a chdir, after which a relative name means another file and
// every line is new again. Every chdir stays, and each part starts with one back
// to the package's folder, so no part is read from where the one before it
// ended.
func TestTheJoinedLogKeepsEachLineOncePerFolder(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	first := testlogMagic +
		"stat a\nstat a\nopen a\nstat a\nopen a\ngetenv HOME\ngetenv HOME\n" +
		"chdir /elsewhere\nstat a\nopen a\ngetenv HOME\nstat a\n" +
		"chdir /elsewhere\nstat a\n"
	second := testlogMagic + "stat a\ngetenv HOME\nstat a\n"
	got, err := join(t, shardLogs(t, first, second), 2)
	if err != nil {
		t.Fatal(err)
	}
	want := joinedHead +
		"chdir " + dir + "\nstat a\nopen a\ngetenv HOME\n" +
		"chdir /elsewhere\nstat a\nopen a\ngetenv HOME\n" +
		"chdir /elsewhere\nstat a\n" +
		"chdir " + dir + "\nstat a\ngetenv HOME\n"
	if got != want {
		t.Errorf("the joined log is\n%s\nwant\n%s", got, want)
	}
}

// TestTheJoinedLogGrowsWithTheLinesThatDiffer: however often each part repeats
// its lines, the joined log holds its head and, for each part, one chdir and
// each different line.
func TestTheJoinedLogGrowsWithTheLinesThatDiffer(t *testing.T) {
	const parts, different, repeats = 3, 40, 200
	var b strings.Builder
	b.WriteString(testlogMagic)
	for range repeats {
		for i := range different {
			fmt.Fprintf(&b, "stat /x/%d\n", i)
		}
	}
	got, err := join(t, shardLogs(t, b.String(), b.String(), b.String()), parts)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Count(joinedHead, "\n") + parts*(1+different)
	if n := strings.Count(got, "\n"); n != want {
		t.Errorf("the joined log has %d lines; want %d, the lines that differ", n, want)
	}
}

// TestALongLineIsJoinedWhole: a line longer than any read buffer comes out
// whole, once, and is told from one that differs only in its last byte.
func TestALongLineIsJoinedWhole(t *testing.T) {
	stem := "stat /" + strings.Repeat("n", 200_000)
	got, err := join(t, shardLogs(t, testlogMagic+stem+"a\n"+stem+"a\n"+stem+"b\nstat z\n"), 1)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if want := joinedHead + "chdir " + dir + "\n" + stem + "a\n" + stem + "b\nstat z\n"; got != want {
		t.Errorf("the joined log has %d bytes and %d lines; want %d and %d",
			len(got), strings.Count(got, "\n"), len(want), strings.Count(want, "\n"))
	}
}

// TestAPartWithoutAWholeLogLeavesNoJoinedLog: a shard's log that is missing,
// empty, without its header, broken off in the middle of a line or unreadable
// leaves no joined log, so go test stores no result that misses an input.
func TestAPartWithoutAWholeLogLeavesNoJoinedLog(t *testing.T) {
	whole := testlogMagic + "stat a\n"
	for name, file := range map[string]func() string{
		"is missing":    func() string { return shardLogs(t, whole) },
		"is empty":      func() string { return shardLogs(t, whole, "") },
		"has no header": func() string { return shardLogs(t, whole, "stat b\n") },
		"breaks off": func() string {
			return shardLogs(t, testlogMagic+"stat a\nstat /bro", whole)
		},
		"cannot be read": func() string {
			file := shardLogs(t, whole)
			if err := os.Mkdir(shardLog(file, 1), 0o700); err != nil {
				t.Fatal(err)
			}
			return file
		},
	} {
		got, err := join(t, file(), 2)
		if err == nil {
			t.Errorf("a log that %s: no error", name)
		}
		if got != "" {
			t.Errorf("a log that %s left a joined log:\n%s", name, got)
		}
	}
}
