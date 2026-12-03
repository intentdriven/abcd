package loop

// ffabandoned.go is which runs with a lane in progress hold a drive's
// fast-forward of its checkout back (iss-2612022203551074). A lane in
// progress declines the fast-forward (ffLanesInProgress), but a run whose
// driver is gone and whose state has not moved within the longest lease a run
// can take is no one's work: the reservation system already reads a hold idle
// that long as lapsed, so such a run is let go for the fast-forward, said on
// one line naming it and why, and only the runs something still holds keep
// the checkout where it is, each named with the act that frees it. Letting a
// run go here touches no worktree, branch or lane of it: the sweep owns those.

import (
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/lease"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ffRunLease is how long a run may stand still, with no live driver, and
// still hold the fast-forward back: lease.Max, the longest lease a run's
// reservation takes (the land fence's), since the run's state does not
// record the term its own reservation took, and a run still within any
// lease it could hold is read as held.
const ffRunLease = lease.Max

// ffRun is one run with a lane in progress, judged for the fast-forward:
// gone where it is let go, and why, the reason it is let go or, for a run
// that holds the fast-forward back, what holds it and the act that frees it.
type ffRun struct {
	run  State
	gone bool
	why  string
}

// judgeFFRuns judges each of runs, all with a lane in progress, as of now.
// The process table is read once, and only where a run names a driver or an
// agent's launch.
func judgeFFRuns(repoRoot string, runs []State, now time.Time) []ffRun {
	var (
		tab    sessionname.Table
		tabErr error
		read   bool
	)
	procs := func() (sessionname.Table, error) {
		if !read {
			tab, tabErr = readProcs()
			read = true
		}
		return tab, tabErr
	}
	out := make([]ffRun, 0, len(runs))
	for _, run := range runs {
		out = append(out, judgeFFRun(repoRoot, run, now, procs))
	}
	return out
}

// judgeFFRun judges run: held while its control record cannot be read, while
// the driver or an agent's launch it names is alive or cannot be judged
// because the process table cannot be read, and while it last moved within
// ffRunLease of now (a movement dated ahead of now included); let go
// otherwise.
func judgeFFRun(repoRoot string, run State, now time.Time, procs func() (sessionname.Table, error)) ffRun {
	id := termsafe.Sanitize(run.RunID)
	held := func(format string, a ...any) ffRun {
		return ffRun{run: run, why: termsafe.Sanitize(fsutil.RedactHome(fmt.Sprintf(format, a...)))}
	}
	c, err := runControl(repoRoot, run.RunID)
	if err != nil {
		return held("run %s: its control record cannot be read, so whether a driver holds it cannot be told (%s); `abcd implement status --run %s` names what is wrong with it", id, refusalReason(err), id)
	}
	if c.Driver != nil || len(c.Launches) > 0 {
		tab, err := procs()
		if err != nil {
			return held("run %s: the process table cannot be read, so whether its driver or an agent of it lives cannot be told; start the drive again once it can be read", id)
		}
		if d := c.Driver; d != nil && tab.Alive(d.host()) {
			return held("run %s is driven by %s, alive since it took the run at %s: the fast-forward waits until that driver ends, and once that driver ends a drive's start lets the run go if it has not moved within a day",
				id, driverName(*d), stamp(d.At))
		}
		for _, l := range c.Launches {
			if l.PID != 0 && tab.Alive(l.host()) {
				return held("run %s has an agent in its call, process %d, launched at %s: the fast-forward waits until that agent ends", id, l.PID, stamp(l.At))
			}
		}
	}
	moved := ffLastMoved(run, c)
	if now.Sub(moved) < ffRunLease {
		return held("run %s has no live driver but last moved at %s, within the day a run's lease can hold: a drive's start lets it go once %s passes with no movement, or its driver steps it on to its pull request (`abcd implement step --run %s`)",
			id, stamp(moved), stamp(moved.Add(ffRunLease)), id)
	}
	return ffRun{run: run, gone: true, why: termsafe.Sanitize(fmt.Sprintf("%s, run %s, has no live driver and has not moved since %s, past the day a run's lease can hold, so the fast-forward lets it go; its worktree, branch and lane stay as they are for `abcd sweep`",
		run.Key, id, stamp(moved)))}
}

// ffLastMoved is when run last moved: the latest of its state's own date, its
// driver's claim, each agent's launch and its stop's dates.
func ffLastMoved(run State, c control) time.Time {
	moved := run.UpdatedAt
	later := func(t time.Time) {
		if t.After(moved) {
			moved = t
		}
	}
	if c.Driver != nil {
		later(c.Driver.At)
	}
	for _, l := range c.Launches {
		later(l.At)
	}
	if s := c.Stop; s != nil {
		later(s.SetAt)
		later(s.NotedAt)
		if s.HaltedAt != nil {
			later(*s.HaltedAt)
		}
	}
	return moved
}

// ffHold is what declined the start's fast-forward, for the hooks' refusal to
// name before the pull (behindRemedy): clause, "" where nothing declined it,
// and, where runs held it, the act that frees each (judgeFFRun).
type ffHold struct {
	clause string
	frees  []string
}

// ffMayBeBehind reports whether the checkout at root may be behind tip, so the
// runs are judged (and any let go) only for a fast-forward that may be made:
// false only where HEAD reads cleanly as tip or as a commit holding it, and
// true on any read that fails, which judgeCheckoutFF then reads for itself.
func ffMayBeBehind(root, tip string) bool {
	head, err := gitutil.RunCappedAsStored(root, ffSmallRead, ffArgv(ffHead)...)
	if err != nil {
		return true
	}
	if head == tip {
		return false
	}
	held, err := ffHoldsCommit(root, tip)
	if err != nil || !held {
		return true
	}
	ahead, err := ffIsAncestor(root, tip, head)
	return err != nil || !ahead
}
