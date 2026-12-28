package loop

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

// The connected review beside a busy lock, a changed setting and a provider's
// own words (spc-2612281014127771 steps 4 and 5).

// driveWith is drive with the drive's options changed by set.
func (c *connectedTerminal) driveWith(t *testing.T, set func(*TerminalOptions)) TerminalResult {
	t.Helper()
	o := c.options(t)
	o.MaxLanes, o.Options.Profile = 3, "work"
	set(&o)
	res, err := RunTerminal(context.Background(), c.terminalWorld.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// stageEntries counts the entries of stage in the record of a run.
func stageEntries(t *testing.T, root, runID, stage string) int {
	t.Helper()
	n := 0
	for _, e := range stateOnDisk(t, root, runID).Record {
		if e.Stage == stage {
			n++
		}
	}
	return n
}

// TestADriveGoesOnWhenALaneIsPassedUnderABusyLock: the drive holds a claim on
// a lane whose review falls due under it, and the run lock is busy as it lets
// the claim go. It goes on, and lets go of the claim once the lock is free.
func TestADriveGoesOnWhenALaneIsPassedUnderABusyLock(t *testing.T) {
	c := newConnectedTerminal(t, Options{})
	c.realValidate(t)
	storeConnectedKey(t, c.home)
	shortLockTimeout(t)
	root := c.terminalWorld.repo.Root()
	var release func()
	t.Cleanup(func() {
		if release != nil {
			release()
		}
	})
	res := c.driveWith(t, func(o *TerminalOptions) {
		say := o.Say
		o.Say = func(s string) {
			say(s)
			switch {
			case release == nil && strings.Contains(s, "passed over") && strings.Contains(s, c.runID):
				release = holdRunLock(t, root)
			case release != nil && strings.Contains(s, "claim on it is kept"):
				release()
			}
		}
	})
	if release == nil {
		t.Fatalf("premise: the lock was held as the lane was passed:\n%s", strings.Join(c.lines, "\n"))
	}
	wantSays(t, "the drive's lines", strings.Join(c.lines, "\n"), "claim on it is kept")
	c.wantPassedOver(t, res, "waits")
}

// TestAPassedLaneWithNoClaimAsksForNoLock: a lane the drive never claimed is
// passed over while the run lock is busy.
func TestAPassedLaneWithNoClaimAsksForNoLock(t *testing.T) {
	c := newConnectedTerminal(t, Options{})
	c.step(c.runID)
	shortLockTimeout(t)
	root := c.terminalWorld.repo.Root()
	term := &terminal{repoRoot: root, o: c.options(t)}
	release := holdRunLock(t, root)
	defer release()
	if err := term.passConnected(stateOnDisk(t, root, c.runID), "its connected review waits"); err != nil {
		t.Fatal(err)
	}
	if said := strings.Join(c.lines, "\n"); strings.Contains(said, "claim on it is kept") {
		t.Fatalf("a claim is said to be kept, and the drive made none: %s", said)
	}
}

// TestAClaimStillOwedIsLetGoAtTheDrivesEnd: a claim the drive could not let go
// of while the lock was busy is let go as the drive ends.
func TestAClaimStillOwedIsLetGoAtTheDrivesEnd(t *testing.T) {
	c := newConnectedTerminal(t, Options{})
	c.step(c.runID)
	shortLockTimeout(t)
	root := c.terminalWorld.repo.Root()
	term := &terminal{repoRoot: root, o: c.options(t)}
	term.o.Options.driverIsSelf = true
	if err := ClaimDriver(root, c.runID, term.o.Options); err != nil {
		t.Fatal(err)
	}
	claimed := func() bool {
		ctl, err := runControl(root, c.runID)
		if err != nil {
			t.Fatal(err)
		}
		return ctl.Driver != nil
	}
	if !claimed() {
		t.Fatal("premise: the drive holds the claim")
	}
	release := holdRunLock(t, root)
	if err := term.passConnected(stateOnDisk(t, root, c.runID), "its connected review waits"); err != nil {
		release()
		t.Fatal(err)
	}
	release()
	if !claimed() {
		t.Fatal("premise: the lock kept the claim on the run")
	}
	term.ended(TerminalWaited)
	if claimed() {
		t.Fatalf("the drive ended with its claim on the run:\n%s", strings.Join(c.lines, "\n"))
	}
}

// TestADriveGoesOnWhenAPlaceCannotBeGivenToTheHost: the settings take the
// place away, and the write that gives it to the host meets a busy lock or a
// run file left at another version. No file of today's versions holds a
// connected place at another version, so that refusal is stood in for.
func TestADriveGoesOnWhenAPlaceCannotBeGivenToTheHost(t *testing.T) {
	other := func(c *connectedTerminal) error {
		return leftAt(c.runID, SchemaVersion-1, "the test stands in for it", "step it from a session")
	}
	for name, tc := range map[string]struct {
		busy, left, always, passed bool
	}{
		"a busy lock":                     {busy: true},
		"a file left until it is claimed": {left: true},
		"a file left at every try":        {left: true, always: true, passed: true},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedTerminal(t, Options{})
			c.step(c.runID)
			if got := c.place(t).Connected.Status; got != ConnectedWaiting {
				t.Fatalf("premise: waiting: %s", got)
			}
			machineConfig(t, `{"review":{"reviewers":["top"]}}`)
			shortLockTimeout(t)
			lockPatience(t, 0)
			root := c.terminalWorld.repo.Root()
			tried := 0
			give := connectedGive
			t.Cleanup(func() { connectedGive = give })
			connectedGive = func(p *placeCall, send bool) (*ConnectedResult, error) {
				tried++
				switch {
				case tc.busy && tried == 1:
					defer holdRunLock(t, root)()
				case tc.left && (tc.always || tried == 1):
					return nil, other(c)
				}
				return give(p, send)
			}
			res := c.driveWith(t, func(*TerminalOptions) {})
			said := strings.Join(c.lines, "\n")
			if tried == 0 {
				t.Fatalf("premise: the drive gave the place:\n%s", said)
			}
			ctl, err := runControl(root, c.runID)
			if err != nil {
				t.Fatal(err)
			}
			done := lanesDone(t, c.terminalWorld.repo)
			if tc.passed {
				if len(res.PassedLanes) != 1 || res.PassedLanes[0].Run != c.runID || ctl.Driver != nil || len(done) != 2 {
					t.Fatalf("passed = %+v, driver %+v, done %v\n%s", res.PassedLanes, ctl.Driver, done, said)
				}
				return
			}
			if len(res.PassedLanes) != 0 || !slices.Contains(done, c.issue) {
				t.Fatalf("the lane was not driven: passed %+v, done %v\n%s", res.PassedLanes, done, said)
			}
		})
	}
}

// TestTheDriveRenewsALaneLeftForItsConnectedReview: a lane passed over to a
// session for its connected review keeps its reservation, which the drive
// renews at its waits and at its moves; one passed over for another reason is
// left alone.
func TestTheDriveRenewsALaneLeftForItsConnectedReview(t *testing.T) {
	for name, renew := range map[string]func(t *testing.T, c *connectedTerminal, d DrainOptions){
		"at a wait": func(t *testing.T, c *connectedTerminal, d DrainOptions) {
			term := &terminal{repoRoot: c.terminalWorld.repo.Root(), o: c.options(t)}
			term.o.Drain.PassedLanes, term.o.Drain.LeftToSession = d.PassedLanes, d.LeftToSession
			term.renewHeld()
		},
		"at a move": func(t *testing.T, c *connectedTerminal, d DrainOptions) {
			d.driveEnds = true
			if _, err := Drain(c.terminalWorld.repo.Root(), Options{Now: c.clock.now}, d); err != nil {
				t.Fatal(err)
			}
		},
	} {
		for who, left := range map[string]bool{"left to a session": true, "passed for another reason": false} {
			t.Run(name+", "+who, func(t *testing.T) {
				c := newConnectedTerminal(t, Options{})
				c.step(c.runID)
				root := c.terminalWorld.repo.Root()
				before := stageEntries(t, root, c.runID, StageReservationRenewed)
				c.clock.t = time.Now().UTC().Add(90 * time.Minute)
				d := DrainOptions{PassedLanes: []string{c.runID}}
				if left {
					d.LeftToSession = []string{c.runID}
				}
				renew(t, c, d)
				if got := stageEntries(t, root, c.runID, StageReservationRenewed) > before; got != left {
					t.Fatalf("renewed = %v, want %v:\n%s", got, left, strings.Join(c.lines, "\n"))
				}
			})
		}
	}
}
