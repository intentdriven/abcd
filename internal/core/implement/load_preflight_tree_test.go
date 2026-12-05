package implement

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// A preflight's waiter gives up its place once its checkout's HEAD moves or
// its tree goes dirty (iss-2612050806308979): that run can mint no receipt.

const (
	treeHead  = "1111111111111111111111111111111111111111"
	movedHead = "2222222222222222222222222222222222222222"
)

// treeAfter is a checkout read that answers clean at treeHead for the first
// n reads and then changed thereafter; it counts its reads.
type treeAfter struct {
	mu      sync.Mutex
	n       int
	changed TreeState
	reads   int
}

func (f *treeAfter) read(string) (TreeState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.reads <= f.n {
		return TreeState{Head: treeHead}, nil
	}
	return f.changed, nil
}

// queuedWholeRun is the whole run at 70000 (uid 501) queued behind a running
// preflight of another account at 60000, armed with a clean start at treeHead
// and the checkout read f.
func queuedWholeRun(t *testing.T, home string, clock *fakeClock, f *treeAfter) (WaitRequest, *runTable) {
	t.Helper()
	tb := &runTable{clock: clock, at: func(time.Time) ([]machineload.Proc, map[int][]string) {
		return joinRuns(wholeRunOf(60000, 502, 20*time.Minute, true), wholeRunOf(70000, 501, 5*time.Minute, false))
	}}
	req := wholeRunReq(t, home, 70000, 501, clock, tb)
	req.Words = wholeRunCommand
	req.PreflightState = treeHead + " clean"
	req.ReadTree = f.read
	req.ReadHead = func(string) (string, error) { return treeHead, nil }
	req.Timeout = time.Hour
	return req, tb
}

// TestWaitGivesUpWhenThePreflightsHeadMoves: a whole run queued at its head
// gives up at the first look after the head moved, naming both heads, takes
// no hold and leaves no marker, so the next waiter behind it opens.
func TestWaitGivesUpWhenThePreflightsHeadMoves(t *testing.T) {
	home := t.TempDir()
	clock := &fakeClock{now: waitT0}
	f := &treeAfter{n: 3, changed: TreeState{Head: movedHead}}
	req, _ := queuedWholeRun(t, home, clock, f)
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitGaveUp || !strings.Contains(res.GaveUp, treeHead[:12]) || !strings.Contains(res.GaveUp, movedHead[:12]) || res.Hold != nil {
		t.Fatalf("result = %+v; want gave up naming both heads, holding nothing", res)
	}
	if res.Polls != 3 || res.WaitedS != 45 {
		t.Fatalf("gave up after %d looks and %.0fs; want at the fourth look's read, after three polls of 15s", res.Polls, res.WaitedS)
	}
	if _, ok := readMarkerFile(t, home, 70002); ok {
		t.Fatal("the whole run's marker outlived the wait that gave up")
	}
	if h := readGateHold(t, home, GateTests); h != nil {
		t.Fatalf("hold = %+v after giving up; want none", h)
	}
	// The next waiter of the account, which queued behind it, opens once the
	// run that gave up has left the table and the running one has ended.
	next := &runTable{clock: clock, at: func(time.Time) ([]machineload.Proc, map[int][]string) {
		return wholeRun(80000, 501, time.Minute, false)
	}}
	nreq := wholeRunReq(t, home, 80000, 501, clock, next)
	nreq.Words = wholeRunCommand
	nreq.Timeout = time.Hour
	if got, err := WaitLoad(nreq); err != nil || got.Status != WaitOpen {
		t.Fatalf("next waiter = %+v, %v; want open", got, err)
	}
}

// TestWaitGivesUpWhenThePreflightsTreeGoesDirty: the same for a tree that no
// longer matches HEAD, naming the first differing path.
func TestWaitGivesUpWhenThePreflightsTreeGoesDirty(t *testing.T) {
	f := &treeAfter{n: 1, changed: TreeState{Head: treeHead, Dirty: "notes/draft.md"}}
	req, _ := queuedWholeRun(t, t.TempDir(), &fakeClock{now: waitT0}, f)
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitGaveUp || !strings.Contains(res.GaveUp, "notes/draft.md") || !strings.Contains(res.Reason, "could not mint a receipt") {
		t.Fatalf("result = %+v; want gave up naming the dirty path", res)
	}
}

// TestWaitKeepsItsPlaceWhileTheHeadStands: an unmoved head and a clean tree
// keep the wait queued until its timeout, read at every look.
func TestWaitKeepsItsPlaceWhileTheHeadStands(t *testing.T) {
	f := &treeAfter{n: 1 << 30}
	req, _ := queuedWholeRun(t, t.TempDir(), &fakeClock{now: waitT0}, f)
	req.Timeout = 2 * time.Minute
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitTimedOut || !slices.Contains(res.Still, WaitOnPreflight) || f.reads < res.Polls {
		t.Fatalf("result = %+v after %d reads; want timed out, still on the running preflight, the checkout read at every look", res, f.reads)
	}
}

// TestRaceGateGivesUpWhenThePreflightsHeadMoves: the race gate gives up on the
// same comparison, queued above one slot or at one, where it would otherwise
// open at once.
func TestRaceGateGivesUpWhenThePreflightsHeadMoves(t *testing.T) {
	for _, slots := range []string{"1", "2"} {
		f := &treeAfter{n: 0, changed: TreeState{Head: movedHead}}
		req := raceGateReq(t.TempDir(), 60000, &fakeClock{now: waitT0}, raceRunsEnv(slots, ""), ownRaceCommand(70000))
		req.PreflightState, req.ReadTree = treeHead+" clean", f.read
		res, err := WaitLoad(req)
		if err != nil || res.Status != WaitGaveUp || res.Hold != nil {
			t.Fatalf("slots %s: %+v, %v; want the race gate to give up holding nothing", slots, res, err)
		}
	}
}

// TestWaitIgnoresThePreflightStateOutsideAPreflight: a narrow run, a command
// that is not the preflight's stages, a run that began dirty and a
// malformed state never read the checkout.
func TestWaitIgnoresThePreflightStateOutsideAPreflight(t *testing.T) {
	f := &treeAfter{changed: TreeState{Head: movedHead}}
	for name, edit := range map[string]func(*WaitRequest){
		"a narrow run": func(r *WaitRequest) {
			r.Narrow = true
			r.Words = []string{"go", "test", "-count=1", "./internal/core/implement/"}
		},
		"another command":        func(r *WaitRequest) { r.Words = []string{"go", "test", "./..."} },
		"a run that began dirty": func(r *WaitRequest) { r.PreflightState = treeHead + " dirty" },
		"a malformed state":      func(r *WaitRequest) { r.PreflightState = "HEAD clean" },
	} {
		req := waitReq(t.TempDir(), 60000, &fakeClock{now: waitT0}, poll{load: 3})
		req.Command, req.Words = true, wholeRunCommand
		req.PreflightState, req.ReadTree = treeHead+" clean", f.read
		edit(&req)
		res, err := WaitLoad(req)
		if err != nil || res.Status == WaitGaveUp {
			t.Errorf("%s: %+v, %v; want the state ignored", name, res, err)
		}
	}
	if f.reads != 0 {
		t.Fatalf("the checkout was read %d times; want never", f.reads)
	}
}

// TestReadPreflightTreeReadsHeadAndTheFirstDirtyPath reads a real checkout:
// its HEAD, then an untracked file as the first differing path.
func TestReadPreflightTreeReadsHeadAndTheFirstDirtyPath(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = gitutil.IsolatedEnv()
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "a.txt")
	git("-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "core.hooksPath=/dev/null", "commit", "-q", "-m", "a")
	head := git("rev-parse", "HEAD")
	st, err := readPreflightTree(dir)
	if err != nil || st.Head != head || st.Dirty != "" {
		t.Fatalf("clean checkout: %+v, %v; want head %s and no dirty path", st, err, head)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err = readPreflightTree(dir)
	if err != nil || st.Head != head || st.Dirty != "b.txt" {
		t.Fatalf("untracked file: %+v, %v; want head %s and b.txt", st, err, head)
	}
}
