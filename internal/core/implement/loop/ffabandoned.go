package loop

// ffabandoned.go is which runs with a lane in progress hold a drive's
// fast-forward of its checkout back (iss-2612022203551074). A lane in
// progress declines the fast-forward (ffRunsInProgress), but a run whose
// driver is gone and whose state has not moved within the longest lease a run
// can take is no one's work: the reservation system already reads a hold idle
// that long as lapsed, so such a run is let go for the fast-forward, said on
// one line naming it and why, and only the runs something still holds keep
// the checkout where it is, each named with the act that frees it. Letting a
// run go here touches no worktree, branch or lane of it: the sweep keeps the
// worktrees of a run not complete, so the line names the discard of each of
// its lanes in progress, which ends it for good (ffEndsFor).

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"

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
// moved is when a run let go last moved (ffLastMoved), which bounds the holds
// its let-go may release (ffHoldFor).
type ffRun struct {
	run  State
	gone bool
	why  string
	// ends is what ends a run let go for good (ffEndsFor), said apart from
	// why: it names a host session's step, so a drive's line keeps it as
	// the line's Host detail (letGoForFF).
	ends  string
	moved time.Time
	// stop is whether a stop's mark stands on a run let go, which a drive
	// takes over, for an issue's run it still hands out, as soon as no stop
	// of the person's holds over it (ffWhoseNext).
	stop bool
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
// the driver it names, or the process that recorded an agent's launch, is
// alive or cannot be judged because the process table cannot be read (why
// then says what the read failed with, ahead of the act that frees the run),
// and while it last moved within ffRunLease of now (a movement dated ahead of
// now included); let go otherwise.
func judgeFFRun(repoRoot string, run State, now time.Time, procs func() (sessionname.Table, error)) ffRun {
	id := termsafe.Sanitize(run.RunID)
	held := func(format string, a ...any) ffRun {
		return ffRun{run: run, why: termsafe.Sanitize(fsutil.RedactHome(fmt.Sprintf(format, a...)))}
	}
	c, err := ffControl(repoRoot, run.RunID)
	if err != nil {
		return held("run %s: its control record cannot be read, so whether a driver holds it cannot be told (%s); `abcd implement status --run %s` names what is wrong with it", id, refusalReason(err), id)
	}
	if c.Driver != nil || len(c.Launches) > 0 {
		tab, err := procs()
		if err != nil {
			return held("run %s: the process table cannot be read, so whether its driver or an agent of it lives cannot be told%s; start the drive again once the table can be read", id, tableSaid(err))
		}
		if d := c.Driver; d != nil && tab.Alive(d.host()) {
			return held("run %s is driven by %s, alive since it took the run at %s: the fast-forward waits until that driver ends, and once that driver ends a drive lets the run go if it has not moved within a day",
				id, driverName(*d), stamp(d.At))
		}
		for _, l := range c.Launches {
			if l.PID != 0 && tab.Alive(l.host()) {
				return held("run %s: the process that recorded an agent's launch at %s, process %d, is alive: the fast-forward waits until that process ends", id, stamp(l.At), l.PID)
			}
		}
	}
	moved := ffLastMoved(run, c)
	if now.Sub(moved) < ffRunLease {
		return held("run %s has no live driver but last moved at %s, within the day a run's lease can hold: a drive lets it go once %s passes with no movement, or its driver steps it on to its pull request (`abcd implement step --run %s`)",
			id, stamp(moved), stamp(moved.Add(ffRunLease)), id)
	}
	return ffRun{run: run, gone: true, moved: moved, stop: c.Stop != nil, why: termsafe.Sanitize(fmt.Sprintf("%s, run %s, has no live driver and has not moved since %s, past the day a run's lease can hold, so the fast-forward lets it go; its worktree, branch and lane are left as they are",
		run.Key, id, stamp(moved))), ends: termsafe.Sanitize(ffEndsFor(run) + " ends it for good")}
}

// ffEndsFor is the act that ends run for good: the discard of each of its
// lanes in progress (`abcd implement step --run <run> --discard <lane>`, which
// removes the lane's worktree and branch), the commands joined with "then". A
// lane id read from the state file is put in a command only when it is one
// the loop gives (ValidLaneID); any other is said plainly, with no command.
func ffEndsFor(run State) string {
	var acts []string
	odd := 0
	for _, l := range run.Lanes {
		switch l.Stage {
		case StageWorktree, StageBrief, StageImplement, StageValidate, StageLand:
			if !ValidLaneID(l.ID) {
				odd++
				continue
			}
			acts = append(acts, "`abcd implement step --run "+run.RunID+" --discard "+l.ID+"`")
		}
	}
	if odd > 0 {
		acts = append(acts, fmt.Sprintf("a look at the state by hand for %d %s whose id is not one the loop gives, so no command is named for %s",
			odd, plural(odd, "lane", "lanes"), plural(odd, "it", "them")))
	}
	return strings.Join(acts, " then ")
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

// ffControl reads the control record of runID for judgeFFRun. Unlike
// runControl, which answers an empty record where the checkout cannot be
// opened or the id is not a run's, every such read is an error here, so a
// run whose control record cannot be read is held rather than read as naming
// no driver.
func ffControl(repoRoot, runID string) (control, error) {
	if !ValidRunID(runID) {
		return control{}, fmt.Errorf("%q is not a run's id", runID)
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return control{}, fmt.Errorf("opening the checkout to read the run's control record: %w", err)
	}
	defer root.Close()
	return readControl(root, runID)
}

// ffHoldFor says what letting a run go does with its hold on one issue, as
// this checkout's view of origin shows it (r, found), where the run last
// moved at moved: release it only where it can still be the run's own and
// still blocks someone, that is this copy's, inside its lease, and claimed or
// renewed no later than moved; otherwise why it is left, which pushes
// nothing. A hold past its lease blocks no one; one claimed or renewed after
// the run last moved is a later hold, a hand reservation or the run stepped
// again, and is left standing.
func ffHoldFor(r claim.Reservation, found bool, moved time.Time) (bool, string) {
	switch {
	case !found:
		return false, "no reservation of it stands on origin as this checkout last fetched it, so nothing is pushed"
	case r.State == claim.StateReleased:
		return false, "its reservation is already released, so nothing is pushed"
	case r.State == claim.StateExpired:
		return false, fmt.Sprintf("its hold had lapsed at %s and blocks no one, so nothing is pushed", stamp(r.EffectiveExpiry))
	case r.State != claim.StateLive:
		return false, "its reservation cannot be read, so it is left as it stands and nothing is pushed"
	case r.Copy != claim.CopyThis:
		return false, "its reservation is not this copy's, so it is left as it stands and nothing is pushed"
	case r.ClaimedAt.After(moved):
		return false, fmt.Sprintf("its reservation was claimed or renewed at %s, after the run last moved, so it is a later hold and is left standing", stamp(r.ClaimedAt))
	}
	return true, ""
}
