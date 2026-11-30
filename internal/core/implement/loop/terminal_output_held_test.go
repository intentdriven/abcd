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
