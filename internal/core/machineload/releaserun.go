package machineload

import (
	"slices"
	"sort"
	"strings"
)

// ReleaseRunFlag marks a waiter as a run of the account that holds a release
// reservation, in the one spelling `--release-run=vX.Y.Z`, so that other
// accounts' gates can tell the release's runs from the rest. Like everything
// the gate judges another waiter by, it is read from the process table alone,
// and it means something only to a reader that itself sees that release held.
const ReleaseRunFlag = "--release-run"

// MarkedRelease is the release a waiter's args are marked with, "" when none.
func MarkedRelease(args []string) string {
	for _, a := range args {
		if a == "--" {
			break
		}
		if v, ok := strings.CutPrefix(a, ReleaseRunFlag+"="); ok {
			return v
		}
	}
	return ""
}

// ReleaseRuns returns, in pid order, the waiters of whole runs outside self's
// process and its ancestors, queued or running their command at either gate,
// that are marked as a run for one of releases.
func ReleaseRuns(snap Snapshot, self Self, args map[int][]string, releases []string) []int {
	if !snap.HasProcs || len(releases) == 0 {
		return nil
	}
	t := readGate(snap, self, args)
	var out []int
	for _, race := range []bool{false, true} {
		running, waiting := t.waiters(args, race)
		for _, pid := range append(running, waiting...) {
			if slices.Contains(releases, MarkedRelease(args[pid])) {
				out = append(out, pid)
			}
		}
	}
	sort.Ints(out)
	return out
}

// OtherAccounts is pids without those of self's account. A reader that holds
// no release is not held by a marked run of its own account: that account is
// not cutting it, so the mark is left over.
func OtherAccounts(snap Snapshot, self Self, pids []int) []int {
	own := map[int]bool{}
	for _, p := range snap.Procs {
		own[p.PID] = p.UID == self.UID
	}
	return slices.DeleteFunc(slices.Clone(pids), func(pid int) bool { return own[pid] })
}

// TurnWon reports whether self runs beneath a waiter, so it is part of a turn
// already won and of a run already under way.
func TurnWon(snap Snapshot, self Self, args map[int][]string) bool {
	return snap.HasProcs && readGate(snap, self, args).turnWon(args)
}

// turnWon is TurnWon over a table already read.
func (t gateTable) turnWon(args map[int][]string) bool {
	for _, pid := range t.candidates {
		if t.chain[pid] && isLoadWaiter(args[pid]) {
			return true
		}
	}
	return false
}

// OnlyQueued is a with every queued waiter outside keep dropped. The release
// holder's own run reads the queue so: the release holds those waiters, so
// counting them ahead would leave each side waiting on the other. A waiter
// running its command stays.
func (a Ahead) OnlyQueued(keep []int) Ahead {
	held := func(pid int) bool { return slices.Contains(a.Queued, pid) && !slices.Contains(keep, pid) }
	a.Waiters = slices.DeleteFunc(slices.Clone(a.Waiters), held)
	a.Crossed = slices.DeleteFunc(slices.Clone(a.Crossed), held)
	a.Queued = slices.DeleteFunc(slices.Clone(a.Queued), func(pid int) bool { return !slices.Contains(keep, pid) })
	return a
}
