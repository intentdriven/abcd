package machineload

import (
	"slices"
	"testing"
	"time"
)

// TestReleaseRunsAreTheMarkedWaitersOfWholeRuns: a waiter marked for a named
// release counts, queued or running, at either gate of whole runs; an
// unmarked one, another release's, a narrow one, a mark among the gated
// command's words and the caller's own chain do not.
func TestReleaseRunsAreTheMarkedWaitersOfWholeRuns(t *testing.T) {
	args := map[int][]string{}
	var procs []Proc
	waiter := func(pid, parent int, words ...string) {
		procs = append(procs, Proc{PID: pid, PPID: parent, Age: time.Minute, Name: "abcd"})
		args[pid] = words
	}
	waiter(10, 1, "implement", "load", "--wait", "--release-run=v0.20.0")
	waiter(11, 1, "implement", "load", "--race-gate", "--release-run=v0.20.0")
	waiter(12, 1, "implement", "load", "--wait")
	waiter(13, 1, "implement", "load", "--wait", "--release-run=v0.19.0")
	waiter(14, 1, "implement", "load", "--wait", "--release-run=v0.20.0", "--narrow", "--", "go", "test", "./internal/core/spec")
	waiter(15, 1, "implement", "load", "--wait", "--", "go", "test", "--release-run=v0.20.0")
	waiter(16, 1, "implement", "load", "--wait", "--release-run=v0.20.0")
	procs = append(procs, Proc{PID: 17, PPID: 16, Age: time.Second, Name: "abcd"})
	snap := Snapshot{Procs: procs, HasProcs: true}
	got := ReleaseRuns(snap, Self{PID: 17}, args, []string{"v0.20.0"})
	if want := []int{10, 11}; !slices.Equal(got, want) {
		t.Fatalf("release runs %v, want %v", got, want)
	}
	if got := ReleaseRuns(snap, Self{PID: 17}, args, nil); len(got) != 0 {
		t.Fatalf("with no release held: %v", got)
	}
}
