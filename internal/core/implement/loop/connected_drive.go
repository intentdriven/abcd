package loop

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// connected_drive.go is the unattended drive beside the connected review
// (spc-2612281014127771 step 5; dcn-2612280908243992, dcn-2612280935514314).
// A drive sends no connected review and lets no other reviewer take its place:
// a lane a session opened, whose review for the named place waits, is held or
// first falls due under the drive, is passed over to a session. The reviews of
// a lane the drive opened are the drive's, as they were before there was a
// connected review, and a change a rule or the person's settings give to the
// host is reviewed as any other.

// openedByDrive reports whether a drive opened run: it started on the drive's
// profile, rather than being marked with one when a drive took it up.
func openedByDrive(run State) bool {
	return run.Profile != "" && !slices.ContainsFunc(run.Record, func(e Entry) bool { return e.Stage == StageProfile })
}

// driveStepOptions are what the drive's step over run takes: for a lane a
// session opened, the person's connected review too, so a review that first
// falls due is marked as the connected model's rather than handed out. why, not
// "", says the setting cannot be read, and the lane is a session's.
func (t *terminal) driveStepOptions(run State) (o Options, why string) {
	o = t.o.Options
	if openedByDrive(run) {
		return o, ""
	}
	setting, err := t.connectedSetting()
	if err != nil {
		return o, "your connected review setting cannot be read, so whether its review is the connected model's is not known: " + err.Error()
	}
	o.Connected = setting
	return o, ""
}

// connectedSetting is the connected review in use, nil where there is none.
func (t *terminal) connectedSetting() (*oracle.Connected, error) {
	c, _, err := oracle.LoadConnected(t.o.Options.roots(t.repoRoot))
	if err != nil || c == nil || !c.Admitted {
		return nil, err
	}
	return c, nil
}

// leftToSession is why the drive passes the lane of runID over for its
// connected review, "" where none stands in its way. A place not out with a
// request that a rule or the settings give to the host is given first, and the
// drive reviews it.
func (t *terminal) leftToSession(ctx context.Context, runID string) (run State, why string, err error) {
	run, err = ReadState(t.repoRoot, runID)
	if err != nil || len(openConnectedPlaces(run)) == 0 {
		return run, "", err
	}
	setting, serr := t.connectedSetting()
	if serr == nil {
		o := t.o.Options
		o.Connected = setting
		for _, at := range openConnectedPlaces(run) {
			li, vi, ok := at.find(&run)
			if !ok {
				continue
			}
			r := run.Lanes[li].Validation[len(run.Lanes[li].Validation)-1]
			if c := r.Validators[vi].Connected; c.Status != ConnectedWaiting && c.Status != ConnectedHeld {
				continue
			}
			p := &placeCall{ctx: ctx, root: t.repoRoot, runID: runID, at: at, steps: t.o.Stages, o: o, hostOnly: true,
				// The agent definition is read for the send, which a drive
				// makes none of: the screening reads the lane's texts beside
				// the change, and needs no instructions.
				cr: ConnectedRoute{Roots: o.roots(t.repoRoot), Runners: t.o.Runners.Config,
					AgentPrompt: func(string) (string, error) { return "", nil }}}
			if _, err := p.fill(true); err != nil {
				return run, "", err
			}
		}
		if run, err = ReadState(t.repoRoot, runID); err != nil {
			return run, "", err
		}
	}
	for _, at := range openConnectedPlaces(run) {
		li, vi, ok := at.find(&run)
		if !ok {
			continue
		}
		c := run.Lanes[li].Validation[len(run.Lanes[li].Validation)-1].Validators[vi].Connected
		stands := map[string]string{ConnectedWaiting: "waits", ConnectedHeld: "is held", ConnectedSent: "is out"}[c.Status]
		why = fmt.Sprintf("the connected review by %s (%s) of %s %s, and a drive neither sends one nor lets another reviewer take its place: "+
			"`abcd implement step --run %s` in a session goes on with it", c.Provider, c.Model, at.lane, stands, runID)
		if serr != nil {
			why += "; your connected review setting cannot be read: " + serr.Error()
		}
		return run, why, nil
	}
	return run, "", nil
}

// passConnected passes over the lane of run for why, a connected review's, and
// takes this drive's claim off the run so a session can step it.
func (t *terminal) passConnected(run State, why string) error {
	if t.passedLane(run.RunID) {
		return nil
	}
	t.o.Drain.LeftToSession = append(t.o.Drain.LeftToSession, run.RunID)
	t.passWith(run, PassedLane{Reason: termsafe.Sanitize(fsutil.RedactHome(why)), Session: true})
	return t.letDriverGo(run.RunID)
}

// letDriverGo takes this process's claim off the run's control record, where it
// holds one, judged under the run's lock.
func (t *terminal) letDriverGo(runID string) error {
	tab, err := readProcs()
	if err != nil {
		return nil
	}
	here, _, herr := t.o.Options.driverHere(tab)
	if herr != nil {
		return nil
	}
	return saveRecord(t.repoRoot, runID, func(root *os.Root, st *State) (bool, error) {
		c, err := readControl(root, runID)
		if err != nil || c.Driver == nil || c.Driver.PID != here.PID {
			return false, err
		}
		let := *c.Driver
		c.Driver = nil
		if err := writeControl(root, runID, c); err != nil {
			return false, err
		}
		now := t.o.Options.now()
		st.Record = append(st.Record, Entry{At: now, Stage: StageDriver,
			Note: driverName(let) + " let the run go: its connected review is a session's to send"})
		st.UpdatedAt = now
		return true, nil
	})
}
