package testreuse

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// world is one repository with an origin, its fixture packages, and the home
// that holds its check directory. Its tests run real go test under the person's
// own build cache, so the standard library compiles once.
type world struct {
	t      *testing.T
	repo   string
	home   string
	origin string
}

// goCaches are the build cache, module cache and path the test binary started
// with, read before any test moves HOME.
var goCaches []string

func init() {
	out, err := exec.Command("go", "env", "GOCACHE", "GOMODCACHE", "GOPATH").Output()
	if err != nil {
		return
	}
	vals := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(vals) == 3 {
		goCaches = []string{"GOCACHE=" + vals[0], "GOMODCACHE=" + vals[1], "GOPATH=" + vals[2]}
	}
}

const fixtureGoMod = "module example.com/fixture\n\ngo 1.21\n"

// Each package's test states what it reads, so an edit decides its result.
const (
	readsTest = `package reads
import (
	"os"
	"testing"
)
func TestReadsATrackedFile(t *testing.T) {
	raw, err := os.ReadFile("data.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "good\n" {
		t.Fatalf("data.txt is %q", raw)
	}
}
`
	pureTest = `package pure
import "testing"
func TestNothingAtAll(t *testing.T) { t.Log("TOKEN") }
`
	// The file is read by bash, so the test cache never sees it; nothing
	// declares this test, and the classifier finds it.
	subprocessTest = `package subprocess
import (
	"os/exec"
	"strings"
	"testing"
)
func TestReadsThroughASubprocess(t *testing.T) {
	out, err := exec.Command("bash", "-c", "cat data.txt").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != "good" {
		t.Fatalf("data.txt is %q", out)
	}
}
func TestStaysReusable(t *testing.T) { t.Log("TOKEN") }
`
)

func newWorld(t *testing.T) *world {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go unavailable")
	}
	// A fixture's git runs under a home of its own, and go test must keep the
	// person's build cache and toolchain, not a cold one under that home.
	gittest.Env(t)
	for _, kv := range goCaches {
		name, value, _ := strings.Cut(kv, "=")
		t.Setenv(name, value)
	}
	base := t.TempDir()
	// macOS's temp directory is reached through a symlink, and git and go
	// report the resolved path.
	base, err := filepath.EvalSymlinks(base)
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, repo: filepath.Join(base, "repo"), home: filepath.Join(base, "home"), origin: filepath.Join(base, "origin.git")}
	if err := os.MkdirAll(w.repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(w.home, 0o755); err != nil {
		t.Fatal(err)
	}
	gittest.InitBare(t, w.origin)
	runGit(t, w.repo, "init", "-q", "-b", "main")
	runGit(t, w.repo, "remote", "add", "origin", w.origin)

	script, err := os.ReadFile(filepath.Join("..", "..", "scripts", "preflight-receipt.sh"))
	if err != nil {
		t.Fatal(err)
	}
	w.write("go.mod", fixtureGoMod)
	w.write("scripts/preflight-receipt.sh", string(script))
	w.write(".gitignore", ".abcd/.work.local/\n")
	w.write(ListPath, "# nothing declared yet\n")
	w.write("reads/reads_test.go", readsTest)
	w.write("reads/data.txt", "good\n")
	// A token in each binary keeps this run's results apart from every earlier
	// run's in the person's build cache: under -trimpath a package that reads
	// nothing has one result wherever it sits, which is the point of the check.
	token := t.Name() + strconv.FormatInt(time.Now().UnixNano(), 10)
	w.write("pure/pure_test.go", strings.ReplaceAll(pureTest, "TOKEN", token))
	w.write("subprocess/subprocess_test.go", strings.ReplaceAll(subprocessTest, "TOKEN", token))
	w.write("subprocess/data.txt", "good\n")
	runGit(t, w.repo, "add", "-A")
	runGit(t, w.repo, "commit", "-q", "-m", "the fixture")
	runGit(t, w.repo, "push", "-q", "origin", "main")
	runGit(t, w.repo, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	return w
}

func (w *world) write(rel, body string) {
	w.t.Helper()
	writeFile(w.t, filepath.Join(w.repo, rel), body, 0o644)
}

func (w *world) commit(msg string) {
	w.t.Helper()
	runGit(w.t, w.repo, "add", "-A")
	runGit(w.t, w.repo, "commit", "-q", "-m", msg)
}

// worktree adds a fresh linked worktree at the commit in rev.
func (w *world) worktree(name, rev string) string {
	w.t.Helper()
	path := filepath.Join(filepath.Dir(w.repo), name)
	runGit(w.t, w.repo, "worktree", "add", "-q", "--detach", path, rev)
	return path
}

// result is one stage's run.
type result struct {
	code int
	out  string
	err  string
}

func (r result) String() string { return r.out + r.err }

// ran reports whether a package executed tests on this run, not replayed them.
func (r result) ran(pkg string) bool {
	return regexp.MustCompile(`(?m)^ok\s+example\.com/fixture/` + pkg + `\s+[0-9.]+s`).MatchString(r.out)
}

func (r result) cached(pkg string) bool {
	return regexp.MustCompile(`(?m)^ok\s+example\.com/fixture/` + pkg + `\s+\(cached\)`).MatchString(r.out)
}

func (w *world) stage(dir string, mod func(*Config), args ...string) result {
	w.t.Helper()
	var out, errb bytes.Buffer
	cfg := Config{
		Stage: "unit", Args: args, Worktree: dir, Home: w.home,
		Stdout: &out, Stderr: &errb, LockWait: time.Minute, Uid: os.Geteuid(),
	}
	if mod != nil {
		mod(&cfg)
	}
	code := Run(context.Background(), cfg)
	return result{code, out.String(), errb.String()}
}

var allPackages = []string{"-timeout", "5m", "./..."}

// TestAFreshWorktreeReusesWhatAnotherWorktreeChecked: criterion 1. The same
// commit checked in a second, fresh worktree replays every result whose inputs
// are unchanged, a test that opens a tracked file among them, and the report
// counts them. The test a subprocess reads for runs again in both.
func TestAFreshWorktreeReusesWhatAnotherWorktreeChecked(t *testing.T) {
	w := newWorld(t)
	first := w.stage(w.repo, nil, allPackages...)
	if first.code != 0 {
		t.Fatalf("the first check failed: %s", first)
	}
	if !first.ran("reads") || !first.ran("pure") {
		t.Fatalf("the first check should run its packages:\n%s", first)
	}

	second := w.stage(w.worktree("fresh", "HEAD"), nil, allPackages...)
	if second.code != 0 {
		t.Fatalf("the second check failed: %s", second)
	}
	for _, pkg := range []string{"reads", "pure"} {
		if !second.cached(pkg) {
			t.Errorf("%s was not reused in a fresh worktree:\n%s", pkg, second)
		}
	}
	if !second.ran("subprocess") {
		t.Errorf("the test that reads through a subprocess was reused:\n%s", second)
	}
	if !strings.Contains(second.out, "reused 3 of 3 packages (2 with no test run, 1 with only their always-rerun tests run)") {
		t.Errorf("the report does not count the reuse:\n%s", second)
	}
	if !strings.Contains(second.out, "TestReadsThroughASubprocess") || !strings.Contains(second.out, "undeclared") {
		t.Errorf("the report does not say why the undeclared test ran:\n%s", second)
	}
}

// TestAResultDoesNotHangOnTheWorktreesDirectory: a test that reads the working
// directory's variable has its value in go test's key, and go hashes the value
// it was started with, not the one it gave the test. Started from the worktree,
// every such package misses in another worktree: on this repository, most of what
// links the guard, the CLI's 670 seconds among them.
func TestAResultDoesNotHangOnTheWorktreesDirectory(t *testing.T) {
	w := newWorld(t)
	w.write("readspwd/readspwd_test.go", `package readspwd
import (
	"os"
	"testing"
)
func TestReadsTheDirectoryVariables(t *testing.T) {
	t.Log(os.Getenv("PWD"), os.Getenv("OLDPWD"))
}
`)
	w.commit("a test that reads the working directory's variables")
	t.Setenv("OLDPWD", "/first")
	t.Setenv("PWD", w.repo)
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 || !r.ran("readspwd") {
		t.Fatalf("the first check: %s", r)
	}
	second := w.worktree("fresh", "HEAD")
	t.Setenv("OLDPWD", "/second")
	t.Setenv("PWD", second)
	r := w.stage(second, nil, allPackages...)
	if !r.cached("readspwd") {
		t.Errorf("a test reading PWD and OLDPWD missed in another worktree:\n%s", r)
	}
}

// TestASameSizeEditFailsTheTestThatReadsIt: the hazard itself. A same-size edit
// to a file a test opens, amended into the commit or committed after it, within
// the same second by every date git records, must not replay the pass: the test
// reruns and fails. Everything else stays reused. The commit under the edit is
// not the root commit, whose amendment would name another check directory.
func TestASameSizeEditFailsTheTestThatReadsIt(t *testing.T) {
	for _, how := range []string{"amended", "committed"} {
		t.Run(how, func(t *testing.T) {
			const second = "2026-11-05T00:00:00+0000"
			t.Setenv("GIT_AUTHOR_DATE", second)
			t.Setenv("GIT_COMMITTER_DATE", second)
			w := newWorld(t)
			w.write("unrelated.txt", "x\n")
			w.commit("not the root commit")
			root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
			if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
				t.Fatalf("the first check failed: %s", r)
			}
			w.write("reads/data.txt", "evil\n")
			runGit(t, w.repo, "add", "-A")
			if how == "amended" {
				runGit(t, w.repo, "commit", "-q", "--amend", "--no-edit")
			} else {
				runGit(t, w.repo, "commit", "-q", "-m", "a same-size edit")
			}
			if now := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD"); now != root {
				t.Fatalf("the root commit moved, so this is another check directory: %s to %s", root, now)
			}

			r := w.stage(w.repo, nil, allPackages...)
			if r.code == 0 {
				t.Fatalf("a same-size edit to the file a test reads replayed its pass:\n%s", r)
			}
			if !strings.Contains(r.out, "data.txt is") {
				t.Errorf("the failure is not the test's:\n%s", r)
			}
			if !r.cached("pure") {
				t.Errorf("an unrelated package was not reused:\n%s", r)
			}
		})
	}
}

// TestAnEditReachingATestOnlyThroughASubprocessFailsIt: the classifier's half of
// fail-closed. Nothing declares this test and the cache cannot see its input, and
// its pass must not stand in for it when that input changes.
func TestAnEditReachingATestOnlyThroughASubprocessFailsIt(t *testing.T) {
	w := newWorld(t)
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the first check failed: %s", r)
	}
	w.write("subprocess/data.txt", "evil\n")
	w.commit("an input only a subprocess reads")
	r := w.stage(w.repo, nil, allPackages...)
	if r.code == 0 {
		t.Fatalf("an edit a subprocess reads replayed the pass:\n%s", r)
	}
	if !strings.Contains(r.out, "--- FAIL: TestReadsThroughASubprocess") {
		t.Errorf("the failure is not the test's:\n%s", r)
	}
}

// TestADeclaredPackageAlwaysReruns: a package on the default branch's list runs
// on every check even with nothing changed, whatever the classifier finds.
func TestADeclaredPackageAlwaysReruns(t *testing.T) {
	w := newWorld(t)
	w.write(ListPath, "pure # read from the machine by a program its source does not spell\n")
	w.commit("declare a package")
	runGit(t, w.repo, "push", "-q", "origin", "main")
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the first check failed: %s", r)
	}
	r := w.stage(w.repo, nil, allPackages...)
	if !r.ran("pure") {
		t.Errorf("a declared package was reused:\n%s", r)
	}
	if !r.cached("reads") {
		t.Errorf("an undeclared package was not reused:\n%s", r)
	}
	if !strings.Contains(r.out, "on the always-rerun list: read from the machine") {
		t.Errorf("the report does not say why it ran:\n%s", r)
	}
}

// TestAChangeCannotTakeItsTestOffTheList: the change's own copy of the list does
// not count, and the check reads the default branch's.
func TestAChangeCannotTakeItsTestOffTheList(t *testing.T) {
	w := newWorld(t)
	w.write(ListPath, "pure # read from the machine by a program its source does not spell\n")
	w.commit("declare a package")
	runGit(t, w.repo, "push", "-q", "origin", "main")
	runGit(t, w.repo, "checkout", "-q", "-b", "change")
	w.write(ListPath, "# nothing here\n")
	w.commit("take it off")
	w.stage(w.repo, nil, allPackages...)
	if r := w.stage(w.repo, nil, allPackages...); !r.ran("pure") {
		t.Errorf("a change took its own package off the list:\n%s", r)
	}
}

// TestNoListMeansNoReuse: a default branch with no list, or one that does not
// read, reuses nothing and says why.
func TestNoListMeansNoReuse(t *testing.T) {
	w := newWorld(t)
	runGit(t, w.repo, "rm", "-q", ListPath)
	w.commit("no list")
	runGit(t, w.repo, "push", "-q", "origin", "main")
	w.stage(w.repo, nil, allPackages...)
	r := w.stage(w.repo, nil, allPackages...)
	if r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	if !r.ran("pure") || !r.ran("reads") {
		t.Errorf("a repository with no list reused a result:\n%s", r)
	}
	if !strings.Contains(r.out, "reuses nothing") || !strings.Contains(r.out, ListPath) {
		t.Errorf("the report does not say why nothing was reused:\n%s", r)
	}
	if _, err := os.Stat(abcdhome.Path(w.home, "tests")); !os.IsNotExist(err) {
		t.Errorf("a check that reuses nothing made the check directory: %v", err)
	}
}

// TestAnUncommittedEditIsWhatGetsTested: the check directory holds the commit,
// so a tree with edits runs where they are, and an edit that breaks a test fails
// the stage rather than passing on the commit's copy.
func TestAnUncommittedEditIsWhatGetsTested(t *testing.T) {
	w := newWorld(t)
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the first check failed: %s", r)
	}
	w.write("reads/data.txt", "evil\n")
	r := w.stage(w.repo, nil, allPackages...)
	if r.code == 0 {
		t.Fatalf("an edit in the working tree passed on the commit's copy:\n%s", r)
	}
	if !strings.Contains(r.out, "differs from HEAD") {
		t.Errorf("the report does not say why nothing was reused:\n%s", r)
	}
}

// TestAReleaseCutReusesNothing: criterion 2's second half.
func TestAReleaseCutReusesNothing(t *testing.T) {
	w := newWorld(t)
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the first check failed: %s", r)
	}
	r := w.stage(w.repo, func(c *Config) { c.Fresh = true }, allPackages...)
	if r.code != 0 {
		t.Fatalf("the cut's check failed: %s", r)
	}
	for _, pkg := range []string{"reads", "pure", "subprocess"} {
		if !r.ran(pkg) {
			t.Errorf("a release cut did not run %s:\n%s", pkg, r)
		}
	}
	if !strings.Contains(r.out, "reused 0 of 3 packages") {
		t.Errorf("the report misstates a cut:\n%s", r)
	}
}

// TestARaceStageReusesOnlyRaceResults: a race build is another binary, so the
// unit stage's results do not serve it, and its own do.
func TestARaceStageReusesOnlyRaceResults(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("no race detector here")
	}
	w := newWorld(t)
	race := []string{"-race", "-timeout", "5m", "./..."}
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the unit stage failed: %s", r)
	}
	first := w.stage(w.repo, func(c *Config) { c.Stage = "race" }, race...)
	if first.code != 0 {
		t.Fatalf("the race stage failed: %s", first)
	}
	if !first.ran("pure") || !first.ran("reads") {
		t.Errorf("the race stage replayed the unit stage's results:\n%s", first)
	}
	second := w.stage(w.worktree("fresh", "HEAD"), func(c *Config) { c.Stage = "race" }, race...)
	if !second.cached("pure") || !second.cached("reads") {
		t.Errorf("a second race stage did not reuse the first's results:\n%s", second)
	}
	if !second.ran("subprocess") {
		t.Errorf("an always-rerun test was reused under the race detector:\n%s", second)
	}
}

// TestAFixedTimeoutKeepsAResultReusableUnderLoad: go test's cache key holds the
// timeout, and a stage's own moves with the load. A result reused at one must be
// reused at the other.
func TestAFixedTimeoutKeepsAResultReusableUnderLoad(t *testing.T) {
	w := newWorld(t)
	fixed := func(c *Config) { c.CachedTimeout = "20m" }
	if r := w.stage(w.repo, fixed, "-timeout", "5m", "./..."); r.code != 0 {
		t.Fatalf("the first check failed: %s", r)
	}
	r := w.stage(w.repo, fixed, "-timeout", "10m", "./...")
	if !r.cached("pure") {
		t.Errorf("a doubled budget under load lost the reuse:\n%s", r)
	}
}

// TestAProtectedRunTakesOverNoPassMadeWithoutProtection: go test's cache holds
// nothing of whether a test ran under a write refusal, so a run its proof
// recorded as proven, or partly so, reuses only what a run recorded the same
// passed.
func TestAProtectedRunTakesOverNoPassMadeWithoutProtection(t *testing.T) {
	w := newWorld(t)
	head := runGit(t, w.repo, "rev-parse", "HEAD")
	const record = ".abcd/.work.local/preflight-protection/1-2"
	for _, run := range []struct {
		name, state string
		reused      bool
	}{
		{"unprotected", "", false},
		{"unprotected again", "unprotected", true},
		{"the first proven run", "proven", false},
		{"the next proven run", "proven", true},
		{"the first partly proven run", "partial", false},
		{"the next partly proven run", "partial", true},
	} {
		if run.state != "" {
			w.write(record, "commit "+head+"\nprotection "+run.state+"\n")
		}
		r := w.stage(w.repo, func(c *Config) { c.ProofRecord, c.CachedTimeout = record, "20m" }, allPackages...)
		if r.code != 0 {
			t.Fatalf("%s: %s", run.name, r)
		}
		if r.cached("pure") != run.reused {
			t.Errorf("%s: reused = %v, want %v:\n%s", run.name, r.cached("pure"), run.reused, r)
		}
	}
}

// TestASecondCheckWaitsOrRefuses: one check at a time. A second waits for the
// lock, and past its bound refuses with exit 3 having run nothing.
func TestASecondCheckWaitsOrRefuses(t *testing.T) {
	w := newWorld(t)
	root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
	dir, err := checkDir(w.home, root, os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, lockName)
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan error)
	go func() {
		done <- fsutil.WithFileLock(lock, time.Minute, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	noteHolder(dir, "/the/other/checkout")

	refused := w.stage(w.repo, func(c *Config) { c.LockWait = 100 * time.Millisecond }, allPackages...)
	if refused.code != ExitBusy {
		t.Errorf("a check past its wait exited %d, want %d:\n%s", refused.code, ExitBusy, refused)
	}
	if !strings.Contains(refused.err, "/the/other/checkout") {
		t.Errorf("the refusal does not name who holds the directory:\n%s", refused)
	}
	if _, err := os.Stat(filepath.Join(dir, treeDirName)); !os.IsNotExist(err) {
		t.Errorf("a refused check touched the tree: %v", err)
	}
	if strings.Contains(refused.out, "ok  \t") {
		t.Errorf("a refused check ran tests:\n%s", refused)
	}

	got := w.stageWaiting(t, nil, allPackages...)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	waited := <-got
	if waited.code != 0 {
		t.Fatalf("the waiting check failed: %s", waited)
	}
	if !strings.Contains(waited.out, "waiting for another check") || !waited.ran("pure") {
		t.Errorf("the second check did not wait and then run:\n%s", waited)
	}
}

// TestAnotherAccountsDirectoryIsRefused: two accounts share this machine, each
// keeps its own, and a directory this account does not own or that anyone else
// can write is not used. The check still runs, reusing nothing.
func TestAnotherAccountsDirectoryIsRefused(t *testing.T) {
	w := newWorld(t)
	r := w.stage(w.repo, func(c *Config) { c.Uid = os.Geteuid() + 1 }, allPackages...)
	if r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	if !strings.Contains(r.out, "belongs to another account") || !r.ran("pure") {
		t.Errorf("a directory of another account was used:\n%s", r)
	}

	dir, err := checkDir(w.home, "abc", os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := checkDir(w.home, "abc", os.Geteuid()); err == nil || !strings.Contains(err.Error(), "written by another account") {
		t.Errorf("a directory anyone can write: %v", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), dir); err != nil {
		t.Fatal(err)
	}
	if _, err := checkDir(w.home, "abc", os.Geteuid()); err == nil {
		t.Error("a symlinked check directory was taken")
	}
}

// TestACrashedCheckRecovers: a check killed part way leaves a directory the next
// check repairs, and what it reuses afterwards is still right.
func TestACrashedCheckRecovers(t *testing.T) {
	w := newWorld(t)
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the first check failed: %s", r)
	}
	root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
	dir := abcdhome.Path(w.home, "tests", root)
	tree := filepath.Join(dir, treeDirName)
	writeFile(t, filepath.Join(tree, "reads", "data.txt"), "evil\n", 0o644)
	writeFile(t, filepath.Join(tree, "stray_test.go"), "package nothing\n", 0o644)
	writeFile(t, filepath.Join(dir, ".abcd-tmp-1"), "cut", 0o600)
	writeFile(t, filepath.Join(dir, "unknown.json"), "{", 0o600)

	r := w.stage(w.repo, nil, allPackages...)
	if r.code != 0 {
		t.Fatalf("the check did not recover: %s", r)
	}
	if !r.cached("reads") || !r.cached("pure") {
		t.Errorf("a repaired directory lost the reuse:\n%s", r)
	}
	if raw, _ := os.ReadFile(filepath.Join(tree, "reads", "data.txt")); string(raw) != "good\n" {
		t.Errorf("the tree was not repaired: %q", raw)
	}
}

// TestAStageWithATestThatRewritesATrackedFileFails: what the stage checked must
// be the commit from start to end, as a test that rewrites a tracked file in a
// worktree leaves that tree dirty and mints no receipt.
func TestAStageWithATestThatRewritesATrackedFileFails(t *testing.T) {
	w := newWorld(t)
	w.write("rewrites/rewrites_test.go", `package rewrites
import (
	"os"
	"testing"
)
func TestRewrites(t *testing.T) {
	if err := os.WriteFile("data.txt", []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
`)
	w.write("rewrites/data.txt", "good\n")
	w.commit("a test that rewrites its input")
	r := w.stage(w.repo, nil, allPackages...)
	if r.code == 0 || !strings.Contains(r.out, "rewrites/data.txt") {
		t.Errorf("a stage whose test rewrote a tracked file passed:\n%s", r)
	}
}

// TestAStageNamesWhatATestLeftInTheTree: a file a test leaves in the check
// directory moves the time of the directory that holds it, so every test that
// walks the tree hashes that time and never replays. The stage still passes, and
// it names the file, so the loss of reuse has a cause anyone can read.
func TestAStageNamesWhatATestLeftInTheTree(t *testing.T) {
	w := newWorld(t)
	w.write("leaves/leaves_test.go", `package leaves
import (
	"os"
	"testing"
)
func TestLeaves(t *testing.T) {
	if err := os.WriteFile("left-behind.lock", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
`)
	w.commit("a test that leaves a file")
	r := w.stage(w.repo, nil, allPackages...)
	if r.code != 0 {
		t.Fatalf("the stage failed: %s", r)
	}
	if !strings.Contains(r.out, "leaves/left-behind.lock") {
		t.Errorf("the report does not name what the test left:\n%s", r)
	}
}

// TestAGoWorkAboveTheTreeChangesNothing: go looks above the module for a go.work,
// and a test can write one there. A reused line asks for none.
func TestAGoWorkAboveTheTreeChangesNothing(t *testing.T) {
	w := newWorld(t)
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the first check failed: %s", r)
	}
	writeFile(t, abcdhome.Path(w.home, "tests", "go.work"), "this is not a go.work\n", 0o644)
	r := w.stage(w.repo, nil, allPackages...)
	if r.code != 0 || !r.cached("pure") || strings.Contains(r.out, "reuses nothing") {
		t.Errorf("a go.work above the tree reached the check:\n%s", r)
	}
}

// TestTheHolderNoteIsNotWrittenThroughALink: the note of who holds the lock goes
// to the file of that name and to nothing else.
func TestTheHolderNoteIsNotWrittenThroughALink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "elsewhere")
	writeFile(t, target, "kept\n", 0o644)
	if err := os.Symlink(target, filepath.Join(dir, holderName)); err != nil {
		t.Fatal(err)
	}
	noteHolder(dir, "/a/checkout")
	if raw, _ := os.ReadFile(target); string(raw) != "kept\n" {
		t.Errorf("the note went through the link: %q", raw)
	}
	if got := holder(dir); strings.Contains(got, "kept") {
		t.Errorf("the note read through the link: %q", got)
	}
}

// TestCancellingEndsTheWait: a check waiting for another stops when it is told to,
// having run nothing, rather than holding its caller for the rest of the bound.
func TestCancellingEndsTheWait(t *testing.T) {
	w := newWorld(t)
	root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
	dir, err := checkDir(w.home, root, os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan error)
	go func() {
		done <- fsutil.WithFileLock(filepath.Join(dir, lockName), time.Minute, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	defer func() {
		close(release)
		<-done
	}()
	ctx, cancel := context.WithCancel(context.Background())
	var out, errb bytes.Buffer
	waiting := make(chan struct{})
	ended := make(chan int, 1)
	go func() {
		ended <- Run(ctx, Config{Stage: "unit", Args: allPackages, Worktree: w.repo, Home: w.home,
			Stdout: &onLine{w: &out, line: waitingLine, seen: waiting}, Stderr: &errb, LockWait: time.Hour, Uid: os.Geteuid()})
	}()
	// The cancel comes once the check is waiting, not after a fixed time it
	// may still be making its git calls in.
	select {
	case <-waiting:
	case code := <-ended:
		t.Fatalf("the check never waited for the held lock: exit %d\n%s%s", code, out.String(), errb.String())
	case <-time.After(testtiming.Patience(t)):
		t.Fatal("the check never reached the held lock")
	}
	cancel()
	select {
	case code := <-ended:
		if code != ExitBusy {
			t.Errorf("a cancelled wait exited %d, want %d", code, ExitBusy)
		}
		if strings.Contains(out.String(), "ok  \t") {
			t.Errorf("a cancelled wait ran tests:\n%s", out.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the wait outlived its cancellation")
	}
}

// holdLock holds the check directory's lock until the returned function is called.
func holdLock(t *testing.T, lock string) (release func()) {
	t.Helper()
	held, stop, done := make(chan struct{}), make(chan struct{}), make(chan error)
	go func() {
		done <- fsutil.WithFileLock(lock, time.Minute, func() error {
			close(held)
			<-stop
			return nil
		})
	}()
	<-held
	return func() {
		close(stop)
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

// waitingLine is what a stage says once it finds the check directory's lock held.
const waitingLine = "check-tests: waiting for another check"

// stageWaiting starts a stage of the world with mod, while a test holds the
// lock, and returns once the stage says it is waiting for it, with the channel
// its result comes on. A test then releases the lock knowing the stage waited:
// a fixed sleep of a second and a half before the release left a stage still
// making its git calls on a slow runner to find the lock free, wait for
// nothing and fail what the test asked of a wait, as clock_test.go's lock test
// did before it waited for this line (iss-2612022218392055).
func (w *world) stageWaiting(t *testing.T, mod func(*Config), args ...string) <-chan result {
	t.Helper()
	waiting := make(chan struct{})
	got := make(chan result, 1)
	go func() {
		got <- w.stage(w.repo, func(c *Config) {
			if mod != nil {
				mod(c)
			}
			c.Stdout = &onLine{w: c.Stdout, line: waitingLine, seen: waiting}
		}, args...)
	}()
	select {
	case <-waiting:
		return got
	case r := <-got:
		t.Fatalf("the stage never waited for the held lock: %s", r)
	case <-time.After(testtiming.Patience(t)):
		t.Fatal("the stage never reached the held lock")
	}
	return nil
}

// TestAWaitTakesTheBudgetAgain: -p and -timeout are derived before a wait that can
// last hours, so what follows one takes them afresh. No wait, no hook.
func TestAWaitTakesTheBudgetAgain(t *testing.T) {
	w := newWorld(t)
	calls := 0
	hook := func(c *Config) {
		c.AfterWait = func() (string, string, error) {
			calls++
			return "3", "7m", nil
		}
	}
	if r := w.stage(w.repo, hook, allPackages...); r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	if calls != 0 {
		t.Fatalf("a check that waited for nothing took the budget again %d times", calls)
	}
	root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
	dir, err := checkDir(w.home, root, os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, lockName)
	release := holdLock(t, lock)
	got := w.stageWaiting(t, hook, allPackages...)
	release()
	if r := <-got; r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	if calls != 1 {
		t.Errorf("a wait took the budget again %d times", calls)
	}

	// A hook that refuses stops the stage.
	release = holdLock(t, lock)
	refusing := func(c *Config) {
		c.AfterWait = func() (string, string, error) { return "", "", errors.New("no budget") }
	}
	got = w.stageWaiting(t, refusing, allPackages...)
	release()
	r := <-got
	if r.code == 0 || !strings.Contains(r.String(), "no budget") || strings.Contains(r.out, "ok  \t") {
		t.Errorf("a refusing hook did not stop the stage:\n%s", r)
	}
}

// TestARaceStageThatWaitedGoesBackThroughItsGateWithoutTheLock: another race stage
// can start during a wait, so a race stage passes its gate again, and that gate can
// wait for hours, so it does so holding nothing: every other stage of the repository
// stays free to run. Losing the lock meanwhile means the gate again. A stage that
// waited for nothing, and a unit stage, ask nothing of the gate.
func TestARaceStageThatWaitedGoesBackThroughItsGateWithoutTheLock(t *testing.T) {
	w := newWorld(t)
	race := []string{"-race", "-timeout", "5m", "./..."}
	root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
	dir, err := checkDir(w.home, root, os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, lockName)
	calls := 0
	lockFree := true
	hook := func(c *Config) {
		c.Stage = "race"
		c.RaceGate = func() error {
			calls++
			if err := fsutil.WithFileLock(lock, 200*time.Millisecond, func() error { return nil }); err != nil {
				lockFree = false
			}
			return nil
		}
	}
	if r := w.stage(w.repo, hook, race...); r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	if calls != 0 {
		t.Fatalf("a stage that waited for nothing went back through the gate %d times", calls)
	}

	release := holdLock(t, lock)
	got := w.stageWaiting(t, hook, race...)
	release()
	if r := <-got; r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	if calls != 1 {
		t.Errorf("a race stage's wait went through the gate %d times", calls)
	}
	if !lockFree {
		t.Error("the stage held the lock across the gate")
	}

	calls = 0
	release = holdLock(t, lock)
	got = w.stageWaiting(t, func(c *Config) { hook(c); c.Stage = "unit" }, allPackages...)
	release()
	if r := <-got; r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	if calls != 0 {
		t.Errorf("a unit stage went through the race gate %d times", calls)
	}

	// A gate that refuses stops the stage, having run nothing.
	release = holdLock(t, lock)
	refusing := func(c *Config) {
		c.RaceGate = func() error { return errors.New("the gate stayed shut") }
	}
	got = w.stageWaiting(t, refusing, race...)
	release()
	r := <-got
	if r.code == 0 || !strings.Contains(r.String(), "the gate stayed shut") || strings.Contains(r.out, "ok  \t") {
		t.Errorf("a refusing gate did not stop the stage:\n%s", r)
	}
}

// TestAStageSaysEachWaitForTheDirectoryBeginsAndEnds: a drive leaves a stage's
// wait for the directory out of its bound on the preflight, reading the line
// that begins the wait and the line that ends it. A race stage that loses the
// directory again while at its gate begins a second wait, and says so.
func TestAStageSaysEachWaitForTheDirectoryBeginsAndEnds(t *testing.T) {
	w := newWorld(t)
	root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
	dir, err := checkDir(w.home, root, os.Geteuid())
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, lockName)
	const begins, ends = "check-tests: waiting for another check", "check-tests: no longer waiting for the check directory"

	// While the stage is at its gate the directory is taken again, and freed
	// once the stage says it waits a second time.
	again := make(chan struct{})
	var release func()
	release = holdLock(t, lock)
	said := &saidTwice{line: begins, second: again}
	gates := 0
	var freed sync.WaitGroup
	got := w.stageWaiting(t, func(c *Config) {
		c.Stage = "race"
		c.Stdout = said.tee(c.Stdout)
		c.RaceGate = func() error {
			gates++
			if gates > 1 {
				return nil
			}
			second := holdLock(t, lock)
			freed.Add(1)
			go func() {
				defer freed.Done()
				select {
				case <-again:
				case <-time.After(30 * time.Second): // so a stage that says no second wait fails here, not at the test timeout
				}
				second()
			}()
			return nil
		}
	}, "-race", "-timeout", "5m", "./...")
	release()
	r := <-got
	freed.Wait()
	if r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}

	var turns []string
	for line := range strings.Lines(r.out) {
		switch {
		case strings.HasPrefix(line, begins):
			turns = append(turns, "begins")
		case strings.HasPrefix(line, ends):
			turns = append(turns, "ends")
		case strings.HasPrefix(line, "check-tests: race stage from "):
			turns = append(turns, "runs")
		}
	}
	if want := "begins ends begins ends runs"; strings.Join(turns, " ") != want {
		t.Fatalf("the stage said %q, want %q:\n%s", strings.Join(turns, " "), want, r)
	}
}

// saidTwice closes second at the second write that holds line.
type saidTwice struct {
	mu     sync.Mutex
	line   string
	n      int
	second chan struct{}
}

func (s *saidTwice) tee(w io.Writer) io.Writer {
	return writerFunc(func(p []byte) (int, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		n, err := w.Write(p)
		if bytes.Contains(p, []byte(s.line)) {
			if s.n++; s.n == 2 {
				close(s.second)
			}
		}
		return n, err
	})
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// TestTheLockIsReleasedBeforeTheRerunLines: the rerun lines run in the worktree and
// touch nothing of the check directory, so another check need not wait for them.
func TestTheLockIsReleasedBeforeTheRerunLines(t *testing.T) {
	w := newWorld(t)
	root := runGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD")
	lock := filepath.Join(abcdhome.Path(w.home, "tests", root), lockName)
	t.Setenv("FIXTURE_LOCK", lock)
	w.write("holds/holds_test.go", `package holds
import (
	"os"
	"os/exec"
	"syscall"
	"testing"
)
func TestTheLockIsFree(t *testing.T) {
	_ = exec.Command("bash", "-c", "true").Run()
	f, err := os.OpenFile(os.Getenv("FIXTURE_LOCK"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatalf("the check held its lock through the rerun lines: %v", err)
	}
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}
`)
	w.commit("a test that tries the lock")
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Errorf("%s", r)
	}
}

// TestADirtyRunNamesNoTree: tests that read a working tree's edits vouch for no
// commit's tree, so their report says so and the receipt cannot name one.
func TestADirtyRunNamesNoTree(t *testing.T) {
	w := newWorld(t)
	w.write("pure/edited.txt", "an edit\n")
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	head := runGit(t, w.repo, "rev-parse", "HEAD")
	matches, err := filepath.Glob(filepath.Join(w.repo, ".abcd", ".work.local", "preflight-reuse", head, "unit-*"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("reports: %v, %v", matches, err)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	tree := runGit(t, w.repo, "rev-parse", "HEAD^{tree}")
	if strings.Contains(string(raw), tree) || !strings.Contains(string(raw), "tree none\n") || !strings.Contains(string(raw), "mode dirty\n") {
		t.Errorf("a dirty run's report names a tree:\n%s", raw)
	}
}

// TestAListLineThatResolvesToNothingReusesNothing: a renamed package leaves the list
// naming nothing, which would be its tests quietly reused.
func TestAListLineThatResolvesToNothingReusesNothing(t *testing.T) {
	for name, line := range map[string]string{
		"a package": "renamed # a subprocess reads it\n",
		"a test":    "pure TestRenamed # a subprocess reads it\n",
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.write(ListPath, line)
			w.commit("a stale line")
			runGit(t, w.repo, "push", "-q", "origin", "main")
			w.stage(w.repo, nil, allPackages...)
			r := w.stage(w.repo, nil, allPackages...)
			if r.code != 0 {
				t.Fatalf("the check failed: %s", r)
			}
			if !r.ran("pure") || !r.ran("reads") || !strings.Contains(r.out, "reuses nothing") {
				t.Errorf("a line naming nothing left reuse on:\n%s", r)
			}
			if !strings.Contains(r.out, "merging origin's default branch") {
				t.Errorf("the stage does not say what clears it on a branch behind the default:\n%s", r)
			}
		})
	}
}

// TestAReleaseCutSaysSoInItsReport: the receipt reads the mode, so a cut's run is
// told from one that fell back and from one that reused.
func TestAReleaseCutSaysSoInItsReport(t *testing.T) {
	w := newWorld(t)
	if r := w.stage(w.repo, func(c *Config) { c.Fresh = true }, allPackages...); r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	head := runGit(t, w.repo, "rev-parse", "HEAD")
	matches, _ := filepath.Glob(filepath.Join(w.repo, ".abcd", ".work.local", "preflight-reuse", head, "unit-*"))
	if len(matches) != 1 {
		t.Fatalf("reports: %v", matches)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "mode cut\n") {
		t.Errorf("a release cut's report:\n%s", raw)
	}
}

// TestATestAskingGitAboutTheRepositoryGetsNoAnswer: the check directory has no
// .git, and git may not walk above it, even when the home is itself a repository,
// so a test reading the repository through git cannot pass on state the cache
// cannot see. Written so the classifier finds nothing: git named outright, asked
// a question the classifier does not read as reaching the repository.
func TestATestAskingGitAboutTheRepositoryGetsNoAnswer(t *testing.T) {
	w := newWorld(t)
	runGit(t, w.home, "init", "-q")
	w.write("asks/asks_test.go", `package asks
import (
	"os/exec"
	"testing"
)
func TestAsks(t *testing.T) {
	if out, err := exec.Command("git", "status").CombinedOutput(); err != nil {
		t.Fatalf("no answer: %s", out)
	}
}
`)
	w.commit("a test that asks git")
	r := w.stage(w.repo, nil, allPackages...)
	if r.code == 0 {
		t.Fatalf("a test asking git about the repository passed in the check directory:\n%s", r)
	}
	if !strings.Contains(r.out, "no answer") || !strings.Contains(r.out, "not a git repository") {
		t.Errorf("the failure is not git's refusal:\n%s", r)
	}
}

// TestARecipeFlagTheCheckDoesNotKnowIsRefused: a flag it does not read could
// change what is being checked.
func TestARecipeFlagTheCheckDoesNotKnowIsRefused(t *testing.T) {
	for _, args := range [][]string{
		{"-count=2", "./..."},
		{"-v", "./..."},
		{"-p"},
		{"-timeout", "5m"},
	} {
		var out, errb bytes.Buffer
		code := Run(context.Background(), Config{Stage: "unit", Args: args, Worktree: t.TempDir(), Stdout: &out, Stderr: &errb})
		if code != ExitUsage {
			t.Errorf("%v exited %d, want %d: %s", args, code, ExitUsage, errb.String())
		}
	}
}

// TestAStageRecordsItsTreeAndCounts: the receipt reads this, so a reused result
// counts for that exact tree.
func TestAStageRecordsItsTreeAndCounts(t *testing.T) {
	w := newWorld(t)
	if r := w.stage(w.repo, nil, allPackages...); r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	r := w.stage(w.worktree("fresh", "HEAD"), nil, allPackages...)
	if r.code != 0 {
		t.Fatalf("the check failed: %s", r)
	}
	head := runGit(t, w.repo, "rev-parse", "HEAD")
	tree := runGit(t, w.repo, "rev-parse", "HEAD^{tree}")
	matches, err := filepath.Glob(filepath.Join(filepath.Dir(w.repo), "fresh", ".abcd", ".work.local", "preflight-reuse", head, "unit-*"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("reports: %v, %v", matches, err)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"commit " + head, "tree " + tree, "stage unit", "mode reuse", "reused 3", "packages 3", "result pass"} {
		if !strings.Contains(string(raw), want+"\n") {
			t.Errorf("the report lacks %q:\n%s", want, raw)
		}
	}
}

// TestTheTallyCountsWhatGoTestSaid: a replayed result, one that ran, a failure,
// and the half of a split package with nothing to run.
func TestTheTallyCountsWhatGoTestSaid(t *testing.T) {
	var tally Tally
	for _, l := range []string{
		"ok  \tm/cached\t(cached)",
		"ok  \tm/ran\t1.234s",
		"FAIL\tm/failed\t0.1s",
		"FAIL\tm/broken [build failed]",
		"ok  \tm/split\t(cached)",
		"ok  \tm/split\t0.5s",
		"ok  \tm/onlyrerun\t(cached) [no tests to run]",
		"ok  \tm/onlyrerun\t0.5s",
		"ok  \tm/nomatch\t0.1s [no tests to run]",
		"?   \tm/none\t[no test files]",
		"--- FAIL: TestX (0.00s)",
		"FAIL",
		"some output",
	} {
		tally.Line(l)
	}
	c := tally.Counts()
	if c.Packages != 6 || c.Reused != 2 || c.Whole != 1 {
		t.Errorf("counted %+v", c)
	}
	if strings.Join(c.Ran, " ") != "m/broken m/failed m/onlyrerun m/ran m/split" {
		t.Errorf("ran: %v", c.Ran)
	}
}

// TestAStageWithAReplacedHeadChecksTheStoredTree: a refs/replace/* ref standing
// a commit with another tree in for HEAD changes neither the tree a stage checks
// nor the one its report names: both are HEAD as stored, which the worktree
// holds, so the stage reuses rather than reading the worktree as edited.
func TestAStageWithAReplacedHeadChecksTheStoredTree(t *testing.T) {
	w := newWorld(t)
	head := runGit(t, w.repo, "rev-parse", "HEAD")
	tree := runGit(t, w.repo, "rev-parse", "HEAD^{tree}")
	replaceHead(t, w.repo, "reads/data.txt", "bad\n")

	r := w.stage(w.repo, nil, allPackages...)
	if r.code != 0 {
		t.Fatalf("the check of the stored tree failed: %s", r)
	}
	matches, err := filepath.Glob(filepath.Join(w.repo, ".abcd", ".work.local", "preflight-reuse", head, "unit-*"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("reports: %v, %v\n%s", matches, err, r)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"commit " + head, "tree " + tree, "mode reuse", "result pass"} {
		if !strings.Contains(string(raw), want+"\n") {
			t.Errorf("the report lacks %q:\n%s\n%s", want, raw, r)
		}
	}
}

// receiptScript runs the committed scripts/preflight-receipt.sh in dir.
func receiptScript(t *testing.T, dir string, args ...string) string {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "preflight-receipt.sh"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir, cmd.Env = dir, gittest.Env(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("preflight-receipt.sh %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// TestAReceiptReadsTheCommitAsStored: the receipt names a commit, so the
// script reads that commit as stored, whatever refs/replace/* ref or altered
// commit-graph file claims another tree for it. A worktree holding HEAD as
// stored is clean, and a receipt is minted when both stages checked the stored
// tree; a worktree holding the other tree is not HEAD, and nothing a stage
// reported on that tree mints a receipt for HEAD.
func TestAReceiptReadsTheCommitAsStored(t *testing.T) {
	for _, how := range []struct {
		name  string
		claim func(t *testing.T, dir string) (other string) // a tree-ish read as the other tree
	}{
		{"a replace ref", func(t *testing.T, dir string) string { return replaceHead(t, dir, "a.txt", "the replacement\n") }},
		{"a commit-graph", func(t *testing.T, dir string) string { return forgeGraphHead(t, dir, "a.txt", "the replacement\n") }},
	} {
		for _, c := range []struct {
			name     string
			checkout bool // the worktree and index hold the other tree
			state    string
			minted   bool
		}{
			{"the worktree holds HEAD as stored", false, "clean", true},
			{"the worktree holds the other tree", true, "dirty", false},
		} {
			t.Run(how.name+"/"+c.name, func(t *testing.T) {
				r := newGitRepo(t)
				r.write(".gitignore", ".abcd/.work.local/\n")
				r.write("a.txt", "stored\n")
				head := r.commit("one")
				tested := r.git("rev-parse", head+"^{tree}")
				other := how.claim(t, r.root)
				if c.checkout {
					r.git("read-tree", "--reset", "-u", other)
					tested = r.git("rev-parse", other+"^{tree}")
				}
				for _, stage := range []string{"unit", "race"} {
					body := "commit " + head + "\ntree " + tested + "\nstage " + stage + "\nmode reuse\nreused 1\npackages 1\nresult pass\n"
					writeFile(t, filepath.Join(r.root, ".abcd", ".work.local", "preflight-reuse", head, stage+"-aaaaaaaaaaaa"), body, 0o644)
				}

				began := receiptScript(t, r.root, "state")
				if began != head+" "+c.state {
					t.Errorf("state = %q, want %q", began, head+" "+c.state)
				}
				out := receiptScript(t, r.root, "mint", began)
				_, err := os.Stat(filepath.Join(r.root, ".abcd", ".work.local", "preflight-receipts", head))
				if minted := err == nil; minted != c.minted {
					t.Errorf("a receipt minted = %v, want %v:\n%s", minted, c.minted, out)
				}
			})
		}
	}
}

// TestAStageWithAnObjectThatDoesNotHashToItsIDNamesNoTree: a blob of HEAD whose
// object file holds other content fails the sync, and the stage falls back to a
// fresh run in the worktree. git checked the worktree out from that object
// store, so the run vouches for no tree: its report names none, and no receipt
// can be minted from it.
func TestAStageWithAnObjectThatDoesNotHashToItsIDNamesNoTree(t *testing.T) {
	w := newWorld(t)
	head := runGit(t, w.repo, "rev-parse", "HEAD")
	swapLooseBlob(t, w.repo, runGit(t, w.repo, "rev-parse", "HEAD:reads/data.txt"), "bad\n")

	r := w.stage(w.repo, nil, allPackages...)
	if r.code != 0 || !strings.Contains(r.out, "reuses nothing") || !strings.Contains(r.out, "does not hash to its name") {
		t.Fatalf("the stage did not fall back to a fresh run, saying why:\n%s", r)
	}
	matches, err := filepath.Glob(filepath.Join(w.repo, ".abcd", ".work.local", "preflight-reuse", head, "unit-*"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("reports: %v, %v\n%s", matches, err, r)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tree none", "mode fallback"} {
		if !strings.Contains(string(raw), want+"\n") {
			t.Errorf("the report lacks %q:\n%s", want, raw)
		}
	}
}

// splitPlan is a plan that splits m/split: its cacheable part reused where
// nothing changed, and TestAlways rerun on every check.
func splitPlan() *Plan {
	return &Plan{Split: []PackageRoute{{Path: "m/split", Tests: map[string]string{"TestAlways": "on the always-rerun list: it reads the clock"}}}}
}

// TestASplitPackagesReasonSaysItsCacheablePartReran (iss-2611202032159749's
// reporting half): a split package whose cacheable part reran, its result not
// replayed, says so in its reason, rather than reading as a package that only
// ran its always-rerun tests.
func TestASplitPackagesReasonSaysItsCacheablePartReran(t *testing.T) {
	var tally Tally
	tally.Line("ok  \tm/split\t12.5s")
	tally.Line("ok  \tm/split\t0.5s")
	why := ranWhy(splitPlan(), "m/split", modeReuse, tally.cacheablePart("m/split"))
	if !strings.HasPrefix(why, "its cacheable part reran, its result not replayed (its inputs changed, this stage has no result for them yet, or it holds no test but those)") ||
		!strings.Contains(why, "1 always-rerun tests, as TestAlways on the always-rerun list: it reads the clock") {
		t.Errorf("a split package whose cacheable part reran gives the reason %q", why)
	}
}

// TestASplitPackagesReasonSaysItsCacheablePartWasReused: one whose cacheable
// part was replayed says that, and that only its always-rerun tests ran.
func TestASplitPackagesReasonSaysItsCacheablePartWasReused(t *testing.T) {
	var tally Tally
	tally.Line("ok  \tm/split\t(cached)")
	tally.Line("ok  \tm/split\t0.5s")
	why := ranWhy(splitPlan(), "m/split", modeReuse, tally.cacheablePart("m/split"))
	if why != "its cacheable part was reused; it ran its 1 always-rerun tests, as TestAlways on the always-rerun list: it reads the clock" {
		t.Errorf("a split package whose cacheable part was reused gives the reason %q", why)
	}
}
