//go:build unix

package loop

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// TestALaneWhoseStageLeftItsOutputHeldIsNotPreflighted: a lane whose
// implementer leaves a process holding its output open, outside its process
// group, is marked on its run with the role that did; the drive does not run
// the lane's preflight, and hands the lane back naming why.
func TestALaneWhoseStageLeftItsOutputHeldIsNotPreflighted(t *testing.T) {
	// The judge answers, then the implementer leaves its process behind.
	w := newTerminalWorld(t, "shape", "leaves")
	w.needsPreflight = true
	pidFile := filepath.Join(w.env.log, "claude.left.pid")
	t.Cleanup(func() {
		// The process left the launch's group, so nothing of the run's ends it.
		if raw, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 1 {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	o := oneLane(t, w)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if _, err := os.Stat(pidFile); err != nil {
		t.Fatalf("the stage left no process behind, so the test proves nothing: %v", err)
	}
	if len(w.preflights) != 0 {
		t.Fatalf("the lane's preflight ran: %q\n%s", w.preflights, strings.Join(w.lines, "\n"))
	}
	if got := lanesDone(t, w.repo); len(got) != 0 {
		t.Fatalf("the lane landed: %v", got)
	}
	st, _, err := readDrain(w.repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(st.HandBacks) != 1 || !strings.Contains(st.HandBacks[0].Reason, "held its output open") ||
		!strings.Contains(st.HandBacks[0].Reason, RoleImplementer) {
		t.Fatalf("the lane is handed back naming why: %+v (ended %s)\n%s", st.HandBacks, res.Ended, strings.Join(w.lines, "\n"))
	}
	if len(st.Lanes) != 1 {
		t.Fatalf("one lane opened: %+v", st.Lanes)
	}
	run, err := ReadState(w.repo.Root(), st.Lanes[0].RunID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Lanes[0].OutputHeld != RoleImplementer {
		t.Fatalf("the run's lane does not name the role that left its output held: %q", run.Lanes[0].OutputHeld)
	}
}

// TestAMarkThatCannotBeSavedStopsTheDrive: a lane's mark whose save is refused
// is tried again while the lock is busy, and once it still cannot be saved the
// drive stops, naming the lane and why: the role is never started again, and
// the lane is never preflighted or landed unmarked.
func TestAMarkThatCannotBeSavedStopsTheDrive(t *testing.T) {
	w := newTerminalWorld(t, "shape", "leaves")
	w.needsPreflight = true
	pidFile := filepath.Join(w.env.log, "claude.left.pid")
	t.Cleanup(func() {
		if raw, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 1 {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	was := saveOutputHeld
	t.Cleanup(func() { saveOutputHeld = was })
	tries := 0
	saveOutputHeld = func(string, string, Options, func(*os.Root, *State) (bool, error)) error {
		tries++
		return contend("state", "", "", "another invocation is changing this checkout's runs", "back off and retry")
	}
	o := oneLane(t, w)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if _, err := os.Stat(pidFile); err != nil {
		t.Fatalf("the stage left no process behind, so the test proves nothing: %v", err)
	}
	if tries < 2 {
		t.Errorf("the refused save was tried %d times; a busy lock is waited on", tries)
	}
	if res.Ended != TerminalWall || !strings.Contains(res.Why, "held its output open") || !strings.Contains(res.Why, "lane-1") {
		t.Fatalf("the drive stops naming the lane and why: %s %q\n%s", res.Ended, res.Why, strings.Join(w.lines, "\n"))
	}
	if got := w.launches(t); got != 2 {
		t.Errorf("%d agents ran; the judge and the one implementer, never a retry", got)
	}
	if len(w.preflights) != 0 {
		t.Errorf("the lane's preflight ran: %q", w.preflights)
	}
	if got := lanesDone(t, w.repo); len(got) != 0 {
		t.Errorf("the lane landed: %v", got)
	}
}
