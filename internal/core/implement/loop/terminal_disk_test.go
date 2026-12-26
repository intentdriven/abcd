//go:build unix

package loop

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/runstop"
)

// A drive waits for free disk space (terminal_disk.go, iss-2612231831480238).

const gib = uint64(1) << 30

// diskFloorStood is the floor the stand-in disk is judged against.
const diskFloorStood = 12 * gib

// standInDisk is a drive's reading of a disk whose free space a test sets.
type standInDisk struct {
	free uint64
	// more raises what is needed, as the floor would.
	more uint64
	// above is what each look asked above the floor.
	above []uint64
}

func (d *standInDisk) read(look DiskLook) DiskShort {
	d.above = append(d.above, look.Above)
	need := diskFloorStood + look.Above + d.more
	if d.free >= need {
		return DiskShort{}
	}
	return DiskShort{
		Act:  fmt.Sprintf("free space on /data: %d GiB free, %d GiB needed", d.free/gib, need/gib),
		Need: fmt.Sprintf("free space on /data: %d GiB needed", need/gib),
	}
}

// diskDrive is one drive of one lane over a stand-in disk, with what it said
// and the state it wrote last.
type diskDrive struct {
	w      *terminalWorld
	d      *standInDisk
	o      TerminalOptions
	events []DriveEvent
	on, do string
	// waits counts the sleeps made while the state named the disk.
	waits int
	// onWait, when set, runs at each of them, before the clock moves.
	onWait func(n int)
}

func newDiskDrive(t *testing.T, w *terminalWorld, free uint64, bound time.Duration) *diskDrive {
	t.Helper()
	// Each drive has its own count of sleeps for the guard against a wait
	// with no deadline.
	w.sleeps = nil
	dd := &diskDrive{w: w, d: &standInDisk{free: free}}
	dd.o = oneLane(t, w)
	dd.o.Disk = dd.d.read
	if bound > 0 {
		// The loop reads the clock to the second, so an end with a fraction,
		// which an earlier drive's waits leave on the test's clock, is one a
		// clock that only moves as the drive sleeps never reaches.
		dd.o.Until = w.clock.now().Add(bound).Truncate(time.Second)
	}
	dd.o.Event = func(e DriveEvent) {
		dd.events = append(dd.events, e)
		if !e.Quiet {
			w.lines = append(w.lines, e.Sentence)
		}
	}
	dd.o.State = func(s DriveState) { dd.on, dd.do = s.On, s.Do }
	w.onSleep = func(time.Duration) {
		if dd.on != "free disk space" {
			return
		}
		dd.waits++
		if dd.onWait != nil {
			dd.onWait(dd.waits)
		}
	}
	return dd
}

func (dd *diskDrive) run(t *testing.T) TerminalResult {
	t.Helper()
	res, err := RunTerminal(context.Background(), dd.w.repo.Root(), dd.o)
	if err != nil {
		t.Fatalf("%v\n%s", err, dd.said())
	}
	return res
}

func (dd *diskDrive) said() string { return strings.Join(dd.w.lines, "\n") }

// diskLane is the run of the drain's one lane, its lane and the drain's own
// record of it.
func diskLane(t *testing.T, w *terminalWorld) (State, Lane, DrainState) {
	t.Helper()
	st, _, err := readDrain(w.repo.Root())
	if err != nil || len(st.Lanes) != 1 {
		t.Fatalf("the drain has one lane: %+v %v", st.Lanes, err)
	}
	run, err := ReadState(w.repo.Root(), st.Lanes[0].RunID)
	if err != nil || len(run.Lanes) == 0 {
		t.Fatalf("the run has a lane: %v", err)
	}
	return run, run.Lanes[0], st
}

func refusalsOf(run State) []string {
	var out []string
	for _, e := range run.Record {
		if e.Stage == StageRefused {
			out = append(out, e.Note)
		}
	}
	return out
}

// onStage runs before as the named stage runs.
func onStage(w *terminalWorld, name Stage, before func()) {
	for i := range w.stages {
		if w.stages[i].Name != name {
			continue
		}
		run := w.stages[i].Run
		w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
			before()
			return run(c, l)
		}
	}
}

// implementerStarts counts the implementers the drive started.
func (dd *diskDrive) implementerStarts() int {
	n := 0
	for _, e := range dd.events {
		if e.Kind == EventStageStarted && e.Role == RoleImplementer {
			n++
		}
	}
	return n
}

// TestADriveWaitsForTheDiskBeforeAPreflight: with the disk short as the lane
// comes to its landing, no preflight runs, nothing is counted against the
// lane, the lane stays at land, and the wait names the act.
func TestADriveWaitsForTheDiskBeforeAPreflight(t *testing.T) {
	w := newTerminalWorld(t)
	w.needsPreflight = true
	dd := newDiskDrive(t, w, 20*gib, 2*time.Hour)
	onStage(w, StageLand, func() { dd.d.free = 11 * gib })
	var acts []string
	dd.onWait = func(int) { acts = append(acts, dd.do) }

	res := dd.run(t)

	if res.Ended != TerminalUntil || len(w.preflights) != 0 {
		t.Fatalf("the drive waits to its end with no preflight: %+v %q\n%s", res.Ended, w.preflights, dd.said())
	}
	run, lane, st := diskLane(t, w)
	if lane.Stage != StageLand || lane.Refused != nil || len(refusalsOf(run)) != 0 || len(st.HandBacks) != 0 ||
		st.Lanes[0].Outcome != DrainLaneInProgress {
		t.Fatalf("nothing counted, the lane at its landing: %s %+v %q %+v", lane.Stage, lane.Refused, refusalsOf(run), st.HandBacks)
	}
	const act = "free space on /data: 11 GiB free, 12 GiB needed"
	if len(acts) == 0 || acts[0] != act {
		t.Fatalf("the wait carries the act: %q", acts)
	}
	if !strings.Contains(dd.said(), "waiting 5m0s: free space on /data: 12 GiB needed") {
		t.Fatalf("the wait names the volume and the need:\n%s", dd.said())
	}
}

// diskLanding is a landing whose records commit is made at once and which
// waits for its receipt until a preflight has passed or a failure is noted.
// Each preflight's result comes from results, by its number from one; nil is a
// pass.
type diskLanding struct {
	results func(n int) error
	calls   int
	passed  bool
	noted   *PreflightFailure
}

func newDiskLanding(t *testing.T, w *terminalWorld, results func(n int) error) *diskLanding {
	t.Helper()
	// The landing reads the lane's branch at its head, as the worktree stage
	// of a real run leaves it.
	w.repo.Git("branch", "build/lane-1", w.head)
	dl := &diskLanding{results: results}
	for i := range w.stages {
		if w.stages[i].Name != StageLand {
			continue
		}
		w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
			switch {
			case l.Landing == nil:
				l.Landing = &Landing{RecordsDone: true, Records: l.HeadSHA}
				return Outcome{Stay: true, Note: "records committed"}, nil
			case l.Landing.PreflightFailed != nil:
				f := *l.Landing.PreflightFailed
				dl.noted = &f
				return Outcome{Note: "the fix round stands in as done"}, nil
			case dl.passed:
				return Outcome{Note: "land done"}, nil
			}
			r := contend(string(StageLand), "", l.ID, "no preflight receipt names the lane's head", "run the preflight")
			r.checkWait = c.Now
			return Outcome{}, r
		}
	}
	return dl
}

func (dl *diskLanding) preflight(_ context.Context, checkout, _ string, log io.Writer) error {
	dl.calls++
	if err := dl.results(dl.calls); err != nil {
		if _, werr := io.WriteString(log, "the preflight's output\n"); werr != nil {
			return werr
		}
		return err
	}
	dl.passed = true
	return mintStandInReceipt(checkout)
}

// preflightExits are the errors a preflight that started and failed returns:
// the outer gate's exit 1 and make's exit 2.
func preflightExits(t *testing.T) (exit1, exit2 error) {
	t.Helper()
	exit1 = exec.Command("false").Run()
	exit2 = &PreflightRunFailed{Err: makeFailed(t)}
	return exit1, exit2
}

// diskLow is err as a drive's preflight returns it with the disk short while
// it ran.
func diskLow(err error) error {
	return &PreflightDiskLow{Short: DiskShort{
		Act:  "free space on /data: 11 GiB free, 12 GiB needed",
		Need: "free space on /data: 12 GiB needed",
	}, Err: err}
}

// TestAPreflightThatEndsWithTheDiskLowIsNeitherCountedNorAFixRound: a
// preflight that failed while the disk was short is waited on, whatever its
// exit: no refusal is counted, no fix round opens, nothing says it failed, and
// it runs again once there is room.
func TestAPreflightThatEndsWithTheDiskLowIsNeitherCountedNorAFixRound(t *testing.T) {
	exit1, exit2 := preflightExits(t)
	for name, perr := range map[string]error{"exit 1": exit1, "exit 2": exit2} {
		t.Run(name, func(t *testing.T) {
			w := newTerminalWorld(t)
			dl := newDiskLanding(t, w, func(n int) error {
				if n == 1 {
					return diskLow(perr)
				}
				return nil
			})
			dd := newDiskDrive(t, w, 20*gib, 2*time.Hour)
			dd.o.Preflight = dl.preflight

			dd.run(t)

			run, lane, st := diskLane(t, w)
			if dl.calls != 2 || dl.noted != nil || len(refusalsOf(run)) != 0 || len(st.HandBacks) != 0 || lane.Stage != StageDone {
				t.Fatalf("waited and run again, nothing counted: calls %d, noted %+v, refusals %q, hand-backs %+v, stage %s\n%s",
					dl.calls, dl.noted, refusalsOf(run), st.HandBacks, lane.Stage, dd.said())
			}
			if dd.waits == 0 {
				t.Fatalf("no wait for the disk:\n%s", dd.said())
			}
			for _, e := range dd.events {
				if e.Kind == EventRoundFailed || strings.Contains(e.Sentence, "preflight failed") {
					t.Fatalf("the preflight is said to have failed: %+v", e)
				}
			}
			if !strings.Contains(dd.said(), "the preflight ended with the disk low") {
				t.Fatalf("the preflight's ending is said:\n%s", dd.said())
			}
		})
	}
}

// TestAfterAnExit2TheNextPreflightWaitsForRoomForARunMore: make ran and the
// disk was short, so the head is not run again until the disk holds the floor
// and a run's worth above it.
func TestAfterAnExit2TheNextPreflightWaitsForRoomForARunMore(t *testing.T) {
	_, exit2 := preflightExits(t)
	w := newTerminalWorld(t)
	var dd *diskDrive
	dl := newDiskLanding(t, w, func(n int) error {
		if n == 1 {
			// What the run wrote is gone again: above the floor, short of
			// a run's worth more.
			dd.d.free = 13 * gib
			return diskLow(exit2)
		}
		return nil
	})
	dd = newDiskDrive(t, w, 20*gib, 3*time.Hour)
	dd.o.Preflight = dl.preflight
	var callsAtWait []int
	dd.onWait = func(n int) {
		callsAtWait = append(callsAtWait, dl.calls)
		if n == 4 {
			dd.d.free = 17 * gib
		}
	}

	dd.run(t)

	_, lane, _ := diskLane(t, w)
	if dl.calls != 2 || dl.noted != nil || lane.Stage != StageDone {
		t.Fatalf("run again once there is room: calls %d, noted %+v, stage %s\n%s", dl.calls, dl.noted, lane.Stage, dd.said())
	}
	if len(callsAtWait) != 4 || slices.Max(callsAtWait) != 1 {
		t.Fatalf("no preflight while the disk holds less than a run more than the floor: %v", callsAtWait)
	}
	if !slices.Contains(dd.d.above, 4*gib) {
		t.Fatalf("no look asked for a run's worth above the floor: %v", dd.d.above)
	}
}

// TestAfterAnExit1TheFloorIsEnough: exit 1 says make never ran, so the floor
// the gate itself asks is what the next run waits for.
func TestAfterAnExit1TheFloorIsEnough(t *testing.T) {
	exit1, _ := preflightExits(t)
	w := newTerminalWorld(t)
	var dd *diskDrive
	dl := newDiskLanding(t, w, func(n int) error {
		if n == 1 {
			dd.d.free = 13 * gib
			return diskLow(exit1)
		}
		return nil
	})
	dd = newDiskDrive(t, w, 20*gib, 3*time.Hour)
	dd.o.Preflight = dl.preflight

	dd.run(t)

	_, lane, _ := diskLane(t, w)
	if dl.calls != 2 || lane.Stage != StageDone || dd.waits != 1 {
		t.Fatalf("one wait, then the preflight: calls %d, waits %d, stage %s\n%s", dl.calls, dd.waits, lane.Stage, dd.said())
	}
	if slices.Max(dd.d.above) != 0 {
		t.Fatalf("the floor alone is asked: %v", dd.d.above)
	}
}

// TestASecondExit2WithTheDiskLowOnOneHeadOpensTheFixRound: a real failure is
// not waited on without end. The first ending says once that it is not counted
// yet; the second in a row, its run begun with a run's worth to spare, is
// handled as the failure it wraps.
func TestASecondExit2WithTheDiskLowOnOneHeadOpensTheFixRound(t *testing.T) {
	_, exit2 := preflightExits(t)
	w := newTerminalWorld(t)
	dl := newDiskLanding(t, w, func(int) error { return diskLow(exit2) })
	dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
	dd.o.Preflight = dl.preflight
	dd.o.OutputLog = ".abcd/.work.local/logs/drive.log"

	dd.run(t)

	if dl.calls != 2 || dl.noted == nil || dl.noted.Head != w.head {
		t.Fatalf("the second ending opens the fix round: calls %d, noted %+v\n%s", dl.calls, dl.noted, dd.said())
	}
	var told []DriveEvent
	failed := 0
	for _, e := range dd.events {
		if strings.Contains(e.Sentence, "not counted yet") {
			told = append(told, e)
		}
		if e.Kind == EventRoundFailed {
			failed++
		}
	}
	if len(told) != 1 || !told[0].Acts || !strings.Contains(told[0].Sentence, "exit status 2") ||
		!strings.Contains(told[0].Sentence, ".abcd/.work.local/logs/drive.log") {
		t.Fatalf("the person is told once, with the exit and where the output is: %+v", told)
	}
	if failed != 1 {
		t.Fatalf("the preflight fails on the screen once, at the second ending: %d", failed)
	}
}

// TestAnExit2ThatIsNotTheSecondInARowOpensNoFixRound: an exit 1 between two
// exit 2s starts the count again.
func TestAnExit2ThatIsNotTheSecondInARowOpensNoFixRound(t *testing.T) {
	exit1, exit2 := preflightExits(t)
	w := newTerminalWorld(t)
	dl := newDiskLanding(t, w, func(n int) error {
		switch n {
		case 1, 3:
			return diskLow(exit2)
		case 2:
			return diskLow(exit1)
		}
		return nil
	})
	dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
	dd.o.Preflight = dl.preflight

	dd.run(t)

	_, lane, _ := diskLane(t, w)
	if dl.calls != 4 || dl.noted != nil || lane.Stage != StageDone {
		t.Fatalf("no fix round: calls %d, noted %+v, stage %s\n%s", dl.calls, dl.noted, lane.Stage, dd.said())
	}
}

// TestADriveStartsNoAgentWhileTheDiskIsLow: at implement and at validate the
// drive waits before the step, where the lane's agents are paid. The stages
// before them go on.
func TestADriveStartsNoAgentWhileTheDiskIsLow(t *testing.T) {
	t.Run("at implement", func(t *testing.T) {
		w := newTerminalWorld(t)
		dd := newDiskDrive(t, w, 1*gib, 2*time.Hour)

		res := dd.run(t)

		_, lane, st := diskLane(t, w)
		if res.Ended != TerminalUntil || dd.implementerStarts() != 0 || lane.Stage != StageImplement || len(st.HandBacks) != 0 {
			t.Fatalf("no implementer, the worktree and brief done: %s, %d started, stage %s\n%s",
				res.Ended, dd.implementerStarts(), lane.Stage, dd.said())
		}
		if dd.waits == 0 {
			t.Fatalf("no wait for the disk:\n%s", dd.said())
		}
	})
	t.Run("at validate", func(t *testing.T) {
		w := newTerminalWorld(t)
		validated := 0
		onStage(w, StageValidate, func() { validated++ })
		var dd *diskDrive
		for i := range w.stages {
			if w.stages[i].Name == StageImplement {
				verify := w.stages[i].Verify
				w.stages[i].Verify = func(c Context, l *Lane, receipt string) error {
					dd.d.free = 1 * gib
					return verify(c, l, receipt)
				}
			}
		}
		dd = newDiskDrive(t, w, 20*gib, 2*time.Hour)

		dd.run(t)

		_, lane, _ := diskLane(t, w)
		if validated != 0 || lane.Stage != StageValidate || dd.waits == 0 {
			t.Fatalf("no round at validate: %d steps, stage %s, %d waits\n%s", validated, lane.Stage, dd.waits, dd.said())
		}
	})
}

// TestALaneAtItsLandingGoesOnWithTheDiskLow: a lane at land that waits for its
// merge pays no agent and runs no preflight, so it goes on.
func TestALaneAtItsLandingGoesOnWithTheDiskLow(t *testing.T) {
	w := newTerminalWorld(t)
	steps := 0
	var dd *diskDrive
	for i := range w.stages {
		if w.stages[i].Name == StageLand {
			w.stages[i].Run = func(Context, *Lane) (Outcome, error) {
				dd.d.free = 1 * gib
				if steps++; steps < 3 {
					return Outcome{Stay: true, Note: "waiting for its merge"}, nil
				}
				return Outcome{Note: "land done"}, nil
			}
		}
	}
	dd = newDiskDrive(t, w, 20*gib, 2*time.Hour)

	dd.run(t)

	_, lane, _ := diskLane(t, w)
	if steps != 3 || lane.Stage != StageDone || dd.waits != 0 {
		t.Fatalf("the landing goes on: %d steps, stage %s, %d waits\n%s", steps, lane.Stage, dd.waits, dd.said())
	}
}

// TestADriveGoesBackToItsMoveBetweenTwoWaitsForTheDisk: merged lanes are
// finished and swept by a move, so a lane waiting for the disk goes back to
// the next one after each look.
func TestADriveGoesBackToItsMoveBetweenTwoWaitsForTheDisk(t *testing.T) {
	for _, at := range []Stage{StageImplement, StageLand} {
		t.Run(string(at), func(t *testing.T) {
			w := newTerminalWorld(t)
			w.needsPreflight = true
			dd := newDiskDrive(t, w, 20*gib, time.Hour)
			if at == StageImplement {
				dd.d.free = 1 * gib
			} else {
				onStage(w, StageLand, func() { dd.d.free = 1 * gib })
			}
			moves := 0
			dd.o.Moved = func() { moves++ }
			var at []int
			dd.onWait = func(int) { at = append(at, moves) }

			dd.run(t)

			if len(at) < 3 {
				t.Fatalf("the drive waits for the disk: %v\n%s", at, dd.said())
			}
			for i := 1; i < len(at); i++ {
				if at[i] == at[i-1] {
					t.Fatalf("two waits with no move between them: %v", at)
				}
			}
		})
	}
}

// TestAMergedLaneIsFinishedWhileAnotherWaitsForTheDisk: one lane parked at its
// pull request merges while the drive's next lane waits for the disk, and the
// drive finishes it.
func TestAMergedLaneIsFinishedWhileAnotherWaitsForTheDisk(t *testing.T) {
	for _, at := range []Stage{StageImplement, StageLand} {
		t.Run(string(at), func(t *testing.T) {
			f, parked := parkDrainLane(t)
			parkedRun := f.runID
			w := &terminalWorld{repo: f.repo, bare: f.bare, clock: &clock{t: time.Now().UTC()}, stop: make(chan struct{})}
			w.env = judgeEnv(t, terminalFakeMode)
			t.Setenv(terminalScriptEnv, filepath.Join(w.env.log, "script"))
			w.stages = w.fakeStages(t)
			w.needsPreflight = true
			dd := newDiskDrive(t, w, 20*gib, 2*time.Hour)
			dd.o.Drain.Skip, dd.o.Drain.SkipReason = nil, ""
			if at == StageImplement {
				dd.d.free = 1 * gib
			} else {
				onStage(w, StageLand, func() { dd.d.free = 1 * gib })
			}
			finished := false
			dd.onWait = func(n int) {
				switch n {
				case 2:
					f.merged(t, parked.Landing.Pushed)
				case 4:
					run, err := ReadState(w.repo.Root(), parkedRun)
					if err != nil {
						t.Error(err)
						return
					}
					finished = run.Lanes[0].Stage == StageDone
				}
			}

			dd.run(t)

			if !finished {
				t.Fatalf("the merged lane is finished while the other waits (%d waits):\n%s", dd.waits, dd.said())
			}
		})
	}
}

// TestAHeadThatAlreadyPassedNeverWaitsForTheDisk: its preflight is not run
// again, so there is nothing to wait for.
func TestAHeadThatAlreadyPassedNeverWaitsForTheDisk(t *testing.T) {
	w := newTerminalWorld(t)
	w.noReceipt = true
	dd := newDiskDrive(t, w, 20*gib, time.Hour)
	w.onPreflight = func(string) error {
		dd.d.free = 1 * gib
		return nil
	}

	dd.run(t)

	_, _, st := diskLane(t, w)
	if len(w.preflights) != 1 || dd.waits != 0 || len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck {
		t.Fatalf("the lane goes to the stuck check: %d preflights, %d waits, %+v\n%s", len(w.preflights), dd.waits, st.HandBacks, dd.said())
	}
}

// TestAWaitForTheDiskEndsAsADriveEnds: the end time, a stop, a stop set from
// outside and eight hours with no end time each end it, and the ending says the
// disk and, where the drive names one, the command that goes on.
func TestAWaitForTheDiskEndsAsADriveEnds(t *testing.T) {
	const act = "waiting on free space on /data: 1 GiB free, 12 GiB needed"
	for _, c := range []struct {
		name  string
		bound time.Duration
		ended string
	}{
		{"the end time", time.Hour, TerminalUntil},
		{"a stop", 6 * time.Hour, TerminalStopped},
		{"a stop set from outside", 6 * time.Hour, TerminalHalted},
		{"eight hours", 0, TerminalWaited},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newTerminalWorld(t)
			dd := newDiskDrive(t, w, 1*gib, c.bound)
			switch c.ended {
			case TerminalWaited:
				// Eight hours of five-minute looks are eight hours of the
				// fixture's git work: fewer, longer looks end the same way.
				w.waitFloor(30 * time.Minute)
			case TerminalStopped:
				dd.onWait = func(n int) {
					if n == 3 {
						close(w.stop)
					}
				}
			case TerminalHalted:
				home, _ := stopWorld(t, false)
				dd.o.Options.stopHome = home
				dd.onWait = func(n int) {
					if n == 3 {
						if _, err := runstop.Set(home, w.clock.t); err != nil {
							t.Error(err)
						}
					}
				}
			}
			start := w.clock.t

			res := dd.run(t)

			if res.Ended != c.ended || !strings.Contains(res.Why, act) || dd.implementerStarts() != 0 {
				t.Fatalf("ended %q, why %q\n%s", res.Ended, res.Why, dd.said())
			}
			if c.ended != TerminalHalted && res.Resume == "" {
				t.Fatalf("no command to go on with: %+v", res)
			}
			switch c.ended {
			case TerminalUntil:
				if !slices.ContainsFunc(dd.events, func(e DriveEvent) bool {
					return e.Kind == EventStopping && strings.Contains(e.Cause, "--until") && strings.Contains(e.Cause, act)
				}) {
					t.Fatalf("the ending's cause does not say the disk:\n%s", dd.said())
				}
			case TerminalWaited:
				if d := w.clock.t.Sub(start); d < 8*time.Hour || d > 9*time.Hour {
					t.Fatalf("eight hours end it: %v", d)
				}
				if !strings.Contains(dd.said(), "nothing has moved for eight hours") || !strings.Contains(dd.said(), "free space on /data: 12 GiB needed") {
					t.Fatalf("the ending's cause does not say the disk:\n%s", dd.said())
				}
			}
		})
	}
}

// TestAWaitForTheDiskKeepsTheLanesReservation: a wait past the lease renews
// what the lane holds.
func TestAWaitForTheDiskKeepsTheLanesReservation(t *testing.T) {
	w := newTerminalWorld(t)
	dd := newDiskDrive(t, w, 1*gib, 6*time.Hour)
	start := w.clock.t
	var last time.Time
	dd.onWait = func(int) {
		last = w.clock.t
		if r := reservationOf(t, w.repo.Root(), eligibleIssue, w.clock.t); r.State != claim.StateLive {
			t.Errorf("the reservation lapsed %v into the wait: %+v", w.clock.t.Sub(start), r)
		}
	}

	dd.run(t)

	if last.Sub(start) < 4*time.Hour {
		t.Fatalf("the wait did not outlast a lease: %v over %d looks", last.Sub(start), dd.waits)
	}
}

// TestRefusalsBeforeAWaitForTheDiskAreNotAddedTo: two refusals of the same
// kind stand, the disk is waited on, and the pass lands the lane.
func TestRefusalsBeforeAWaitForTheDiskAreNotAddedTo(t *testing.T) {
	exit1, _ := preflightExits(t)
	w := newTerminalWorld(t)
	dl := newDiskLanding(t, w, func(n int) error {
		switch n {
		case 1, 2:
			return exit1
		case 3:
			return diskLow(exit1)
		}
		return nil
	})
	dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
	dd.o.Preflight = dl.preflight

	dd.run(t)

	_, lane, st := diskLane(t, w)
	if dl.calls != 4 || len(st.HandBacks) != 0 || lane.Stage != StageDone {
		t.Fatalf("the lane is not handed back: calls %d, %+v, stage %s\n%s", dl.calls, st.HandBacks, lane.Stage, dd.said())
	}
}

// TestANewDriveOnTheSameStateStillWaitsForTheDisk: a drive that ended while it
// waited left nothing that lets the next one past the disk.
func TestANewDriveOnTheSameStateStillWaitsForTheDisk(t *testing.T) {
	w := newTerminalWorld(t)
	first := newDiskDrive(t, w, 1*gib, time.Hour)
	first.run(t)

	second := newDiskDrive(t, w, 1*gib, time.Hour)
	res := second.run(t)

	_, lane, _ := diskLane(t, w)
	if res.Ended != TerminalUntil || second.waits == 0 || second.implementerStarts() != 0 || lane.Stage != StageImplement {
		t.Fatalf("the second drive waits too: %s, %d waits, stage %s\n%s", res.Ended, second.waits, lane.Stage, second.said())
	}

	run, _, _ := diskLane(t, w)
	third := newDiskDrive(t, w, 20*gib, time.Hour)
	third.run(t)
	after, err := ReadState(w.repo.Root(), run.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !after.Complete() {
		t.Fatalf("with room the lane lands: stage %s\n%s", after.Lanes[0].Stage, third.said())
	}
}

// TestADriveThatWentOnDoesNotNameTheDiskAtItsEnd: a look that finds room ends
// the wait, so a later end says nothing of the disk.
func TestADriveThatWentOnDoesNotNameTheDiskAtItsEnd(t *testing.T) {
	w := newTerminalWorld(t)
	dd := newDiskDrive(t, w, 1*gib, 2*time.Hour)
	dd.onWait = func(n int) {
		if n == 2 {
			dd.d.free = 20 * gib
		}
	}
	onStage(w, StageValidate, func() { close(w.stop) })

	res := dd.run(t)

	_, _, st := diskLane(t, w)
	if res.Ended != TerminalStopped || st.Lanes[0].Outcome != DrainLaneInProgress || dd.waits != 2 {
		t.Fatalf("premise: stopped with the lane in progress after two waits: %s %d\n%s", res.Ended, dd.waits, dd.said())
	}
	if res.Why != "" {
		t.Fatalf("the ending names a disk the drive no longer waits on: %q", res.Why)
	}
}

// TestARunNoDrainListsWaitsForTheDiskWhereItStands: a run the drive's start
// takes up outside any drain is let go once its step returns, and no move
// reaches it again, so it waits for the disk inside its own steps.
func TestARunNoDrainListsWaitsForTheDiskWhereItStands(t *testing.T) {
	claimSameTable(t)
	w := newTerminalWorld(t)
	first := newDiskDrive(t, w, 1*gib, time.Hour)
	first.run(t)
	run, _, _ := diskLane(t, w)
	if err := os.Remove(filepath.Join(w.repo.Root(), filepath.FromSlash(DrainStateRel))); err != nil {
		t.Fatal(err)
	}

	bounded := newDiskDrive(t, w, 1*gib, time.Hour)
	res := bounded.run(t)
	if res.Ended != TerminalUntil || !strings.Contains(res.Why, "free space on /data") || res.Resume == "" ||
		strings.Contains(bounded.said(), "no drain lists") {
		t.Fatalf("waiting where it stands to the end time: %+v\n%s", res, bounded.said())
	}

	second := newDiskDrive(t, w, 1*gib, 3*time.Hour)
	second.onWait = func(n int) {
		if n == 3 {
			second.d.free = 20 * gib
		}
	}
	second.run(t)

	after, err := ReadState(w.repo.Root(), run.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !after.Complete() || second.waits != 3 || strings.Contains(second.said(), "no drain lists") {
		t.Fatalf("the run is stepped on once there is room: complete %v, %d waits\n%s", after.Complete(), second.waits, second.said())
	}
}

// TestEndingsWithTheDiskShortAreCountedFromTheFourth: a preflight that keeps
// ending with the disk short is handled, from the fourth in a row on one head,
// as the failure it wraps, whatever its status, so no head is waited on to the
// drive's end.
func TestEndingsWithTheDiskShortAreCountedFromTheFourth(t *testing.T) {
	_, exit2 := preflightExits(t)
	exit137 := exec.Command("sh", "-c", "exit 137").Run()
	t.Run("a status that is not make's", func(t *testing.T) {
		w := newTerminalWorld(t)
		dl := newDiskLanding(t, w, func(int) error { return diskLow(exit137) })
		dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
		dd.o.Preflight = dl.preflight

		dd.run(t)

		_, _, st := diskLane(t, w)
		if dl.calls != 6 || len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck {
			t.Fatalf("three waited on, three counted: calls %d, %+v\n%s", dl.calls, st.HandBacks, dd.said())
		}
	})
	t.Run("make's and another by turns", func(t *testing.T) {
		w := newTerminalWorld(t)
		dl := newDiskLanding(t, w, func(n int) error {
			if n%2 == 1 {
				return diskLow(exit2)
			}
			return diskLow(exit137)
		})
		dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
		dd.o.Preflight = dl.preflight

		dd.run(t)

		if dl.calls != 5 || dl.noted == nil {
			t.Fatalf("the fifth, make's own, opens the fix round: calls %d, noted %+v\n%s", dl.calls, dl.noted, dd.said())
		}
	})
}

// TestAGateThatGaveUpInsideMakeAsksForTheFloorAlone: a gate that gave up
// inside make exits 2 and ran nothing, so it is not make's own failure: the
// next run asks for the floor, and a second in a row is not counted.
func TestAGateThatGaveUpInsideMakeAsksForTheFloorAlone(t *testing.T) {
	gaveUp := fmt.Errorf("its preflight's load gate gave up, with nothing it gated run: %w", makeFailed(t))
	w := newTerminalWorld(t)
	var dd *diskDrive
	dl := newDiskLanding(t, w, func(n int) error {
		if n <= 2 {
			dd.d.free = 13 * gib
			return diskLow(gaveUp)
		}
		return nil
	})
	dd = newDiskDrive(t, w, 20*gib, 3*time.Hour)
	dd.o.Preflight = dl.preflight

	dd.run(t)

	run, lane, _ := diskLane(t, w)
	if dl.calls != 3 || dl.noted != nil || len(refusalsOf(run)) != 0 || lane.Stage != StageDone {
		t.Fatalf("waited on twice and run again: calls %d, noted %+v, refusals %q, stage %s\n%s",
			dl.calls, dl.noted, refusalsOf(run), lane.Stage, dd.said())
	}
	if slices.Max(dd.d.above) != 0 {
		t.Fatalf("the floor alone is asked: %v", dd.d.above)
	}
}

// TestAnEndingWithRoomStartsTheRowAgain: a preflight that ended with room
// between two that ended with the disk short clears both what made a second
// exit 2 a failure and the count of endings.
func TestAnEndingWithRoomStartsTheRowAgain(t *testing.T) {
	exit1, exit2 := preflightExits(t)
	t.Run("between two of make's own", func(t *testing.T) {
		w := newTerminalWorld(t)
		dl := newDiskLanding(t, w, func(n int) error {
			switch n {
			case 1, 3:
				return diskLow(exit2)
			case 2:
				return exit1
			}
			return nil
		})
		dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
		dd.o.Preflight = dl.preflight

		dd.run(t)

		_, lane, _ := diskLane(t, w)
		if dl.calls != 4 || dl.noted != nil || lane.Stage != StageDone {
			t.Fatalf("no fix round: calls %d, noted %+v, stage %s\n%s", dl.calls, dl.noted, lane.Stage, dd.said())
		}
	})
	t.Run("in the count of endings", func(t *testing.T) {
		w := newTerminalWorld(t)
		dl := newDiskLanding(t, w, func(n int) error {
			switch {
			case n == 4:
				return exit1
			case n <= 7:
				return diskLow(exit1)
			}
			return nil
		})
		dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
		dd.o.Preflight = dl.preflight

		dd.run(t)

		run, lane, st := diskLane(t, w)
		if dl.calls != 8 || len(refusalsOf(run)) != 1 || len(st.HandBacks) != 0 || lane.Stage != StageDone {
			t.Fatalf("one refusal, for the run with room: calls %d, %q, %+v, stage %s\n%s",
				dl.calls, refusalsOf(run), st.HandBacks, lane.Stage, dd.said())
		}
	})
}

// TestAPreflightEndedByAShortDiskWaitsOnItsRow: the screen's preflight row says
// what it waits for.
func TestAPreflightEndedByAShortDiskWaitsOnItsRow(t *testing.T) {
	exit1, _ := preflightExits(t)
	w := newTerminalWorld(t)
	dl := newDiskLanding(t, w, func(n int) error {
		if n == 1 {
			return diskLow(exit1)
		}
		return nil
	})
	dd := newDiskDrive(t, w, 20*gib, 2*time.Hour)
	dd.o.Preflight = dl.preflight

	dd.run(t)

	if !slices.ContainsFunc(dd.events, func(e DriveEvent) bool {
		return e.Kind == EventStillRunning && e.Stage == DriveStagePreflight && e.Cause == "waiting for free disk space" && e.Lane == "lane-1"
	}) {
		t.Fatalf("the preflight's row says it waits:\n%+v", dd.events)
	}
}

// TestTheEndingNamesTheLastStatusNotCounted: a drive that ends while a head's
// preflight stands failed and uncounted says so, with the status, in its
// ending's cause and in its result.
func TestTheEndingNamesTheLastStatusNotCounted(t *testing.T) {
	_, exit2 := preflightExits(t)
	w := newTerminalWorld(t)
	var dd *diskDrive
	dl := newDiskLanding(t, w, func(int) error {
		dd.d.free = 13 * gib
		return diskLow(exit2)
	})
	dd = newDiskDrive(t, w, 20*gib, time.Hour)
	dd.o.Preflight = dl.preflight

	res := dd.run(t)

	run, _, _ := diskLane(t, w)
	want := "the last preflight of " + run.RunID + " lane-1 ended with exit status 2 while the disk was low, which is not counted"
	if !strings.Contains(res.Why, "waiting on free space on /data") || !strings.Contains(res.Why, want) {
		t.Fatalf("the result says why: %q\n%s", res.Why, dd.said())
	}
	if !slices.ContainsFunc(dd.events, func(e DriveEvent) bool {
		return e.Kind == EventStopping && strings.Contains(e.Cause, want)
	}) {
		t.Fatalf("the ending's cause says it:\n%s", dd.said())
	}
}

// TestTheEndingNamesNoDiskWaitThatIsOver: a drive that next waits on something
// else no longer waits on the disk, and its ending does not say it does.
func TestTheEndingNamesNoDiskWaitThatIsOver(t *testing.T) {
	w := newTerminalWorld(t)
	dd := newDiskDrive(t, w, 1*gib, 3*time.Hour)
	dd.onWait = func(n int) {
		if n == 1 {
			dd.d.free = 100 * gib
			if err := os.Rename(w.bare, w.bare+".gone"); err != nil {
				t.Error(err)
			}
		}
	}

	res := dd.run(t)

	if res.Ended != TerminalUntil || dd.waits != 1 {
		t.Fatalf("premise: one wait for the disk, then another wait to the end time: %s, %d\n%s", res.Ended, dd.waits, dd.said())
	}
	if strings.Contains(res.Why, "free space") {
		t.Fatalf("the ending names a disk the drive no longer waits on: %q\n%s", res.Why, dd.said())
	}
}

// TestTheNotCountedLineSaysNoLogWasKept: with no log, the preflight's output
// was not kept, and the person is told that rather than sent to a log.
func TestTheNotCountedLineSaysNoLogWasKept(t *testing.T) {
	_, exit2 := preflightExits(t)
	w := newTerminalWorld(t)
	dl := newDiskLanding(t, w, func(n int) error {
		if n == 1 {
			return diskLow(exit2)
		}
		return nil
	})
	dd := newDiskDrive(t, w, 20*gib, 2*time.Hour)
	dd.o.Preflight = dl.preflight

	dd.run(t)

	if !strings.Contains(dd.said(), "its output was not kept, since the drive has no log") || strings.Contains(dd.said(), "in the drive's log") {
		t.Fatalf("the line says no log was kept:\n%s", dd.said())
	}
}

// TestALaneStoppedFromTheScreenEndsItsDiskWait: the ending names no wait of a
// lane the person set aside, and the next lane's wait is said as its own,
// though it asks for the same.
func TestALaneStoppedFromTheScreenEndsItsDiskWait(t *testing.T) {
	// stopped is a drive with the disk short throughout, whose first lane the
	// person stops at its second look, and that lane's run.
	stopped := func(t *testing.T, skip ...string) (*diskDrive, TerminalResult, string) {
		t.Helper()
		w := newTerminalWorld(t)
		dd := newDiskDrive(t, w, 1*gib, time.Hour)
		dd.o.LaneStop = &LaneStop{}
		dd.o.MaxLanes = 2
		dd.o.Drain.Skip = skip
		var first string
		dd.onWait = func(n int) {
			if n == 2 {
				run, _, _ := diskLane(t, w)
				first = run.RunID
				dd.o.LaneStop.Ask(first, w.clock.t)
			}
		}
		res := dd.run(t)
		if !slices.ContainsFunc(dd.events, func(e DriveEvent) bool { return e.Kind == EventSetAside }) {
			t.Fatalf("premise: the lane was stopped:\n%s", dd.said())
		}
		return dd, res, first
	}
	t.Run("with no other issue to take", func(t *testing.T) {
		dd, res, _ := stopped(t, secondIssue, thirdIssue)

		if strings.Contains(res.Why, "free space") {
			t.Fatalf("the ending names the stopped lane's wait: %q\n%s", res.Why, dd.said())
		}
	})
	t.Run("with a second issue to take", func(t *testing.T) {
		dd, _, first := stopped(t, thirdIssue)

		st, _, err := readDrain(dd.w.repo.Root())
		if err != nil || len(st.Lanes) != 2 || st.Lanes[1].RunID == first {
			t.Fatalf("premise: a second lane was opened: %+v %v\n%s", st.Lanes, err, dd.said())
		}
		second := st.Lanes[1].RunID
		if !slices.ContainsFunc(dd.events, func(e DriveEvent) bool {
			return e.Kind == EventWait && e.Run == second && strings.Contains(e.Cause, "free space")
		}) {
			t.Fatalf("no wait names the second run %s:\n%s", second, dd.said())
		}
	})
}

// TestEndingsOfAPreflightThatDifferAreCountedAlike: endings that differ in
// their status hand the lane back at the third in a row, and the hand-back
// names the last.
func TestEndingsOfAPreflightThatDifferAreCountedAlike(t *testing.T) {
	ends := []string{"exit 1", "exit 3", "kill -TERM $$"}
	w := newTerminalWorld(t)
	dl := newDiskLanding(t, w, func(n int) error {
		return exec.Command("/bin/sh", "-c", ends[(n-1)%len(ends)]).Run()
	})
	dd := newDiskDrive(t, w, 20*gib, 3*time.Hour)
	dd.o.Preflight = dl.preflight

	dd.run(t)

	_, lane, st := diskLane(t, w)
	if dl.calls != len(ends) || dl.noted != nil || len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck {
		t.Fatalf("the lane is handed back at the third: calls %d, noted %+v, hand-backs %+v\n%s",
			dl.calls, dl.noted, st.HandBacks, dd.said())
	}
	const last = "its preflight failed: signal: terminated"
	if lane.Refused == nil || lane.Refused.Reason != last || !strings.HasSuffix(st.HandBacks[0].Reason, last) {
		t.Fatalf("the lane keeps the last ending and the hand-back names it: %+v %q", lane.Refused, st.HandBacks[0].Reason)
	}
}

// TestAWaitForTheDiskIsSaidAsItStartsChangesAndEnds: not at each look, however
// long it lasts.
func TestAWaitForTheDiskIsSaidAsItStartsChangesAndEnds(t *testing.T) {
	w := newTerminalWorld(t)
	dd := newDiskDrive(t, w, 1*gib, 3*time.Hour)
	dd.onWait = func(n int) {
		switch n {
		case 8:
			dd.d.more = 4 * gib
		case 12:
			dd.d.free = 100 * gib
		}
	}

	dd.run(t)

	var waiting []string
	over := 0
	for _, line := range w.lines {
		if strings.HasPrefix(line, "waiting ") && strings.Contains(line, "free space on /data") {
			waiting = append(waiting, line)
		}
		if strings.Contains(line, "no longer waits for free disk space") {
			over++
		}
	}
	if dd.waits != 12 || len(waiting) != 2 || !strings.Contains(waiting[1], "16 GiB needed") || over != 1 {
		t.Fatalf("said as it starts, changes and ends: %d looks, %q, ended said %d\n%s", dd.waits, waiting, over, dd.said())
	}
}

// TestARunNoDrainListsWaitsInPlaceAtItsLanding: no move steps such a run, so
// the wait before its preflight stays where it is.
func TestARunNoDrainListsWaitsInPlaceAtItsLanding(t *testing.T) {
	claimSameTable(t)
	w := newTerminalWorld(t)
	w.needsPreflight = true
	first := newDiskDrive(t, w, 20*gib, time.Hour)
	onStage(w, StageLand, func() {
		if first.d.free > 11*gib {
			first.d.free = 11 * gib
		}
	})
	first.run(t)
	run, lane, _ := diskLane(t, w)
	if lane.Stage != StageLand {
		t.Fatalf("premise: the lane stopped at its landing: %s\n%s", lane.Stage, first.said())
	}
	if err := os.Remove(filepath.Join(w.repo.Root(), filepath.FromSlash(DrainStateRel))); err != nil {
		t.Fatal(err)
	}

	second := newDiskDrive(t, w, 11*gib, 3*time.Hour)
	second.onWait = func(n int) {
		if n == 3 {
			second.d.free = 20 * gib
		}
	}
	second.run(t)

	after, err := ReadState(w.repo.Root(), run.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !after.Complete() || second.waits != 3 || strings.Contains(second.said(), "no drain lists") {
		t.Fatalf("the run waits in place and lands: complete %v, %d waits\n%s", after.Complete(), second.waits, second.said())
	}
}

// TestTheWaitForTheDiskNamesItsLane: the wait's event says which issue, run,
// lane and stage it holds.
func TestTheWaitForTheDiskNamesItsLane(t *testing.T) {
	w := newTerminalWorld(t)
	dd := newDiskDrive(t, w, 1*gib, time.Hour)

	dd.run(t)

	run, _, _ := diskLane(t, w)
	i := slices.IndexFunc(dd.events, func(e DriveEvent) bool { return e.Kind == EventWait && strings.Contains(e.Cause, "free space") })
	if i < 0 {
		t.Fatalf("no wait for the disk:\n%s", dd.said())
	}
	if e := dd.events[i]; e.Issue != eligibleIssue || e.Run != run.RunID || e.Lane != "lane-1" || e.Stage != string(StageImplement) {
		t.Fatalf("the wait names its lane: %+v", e)
	}
}
