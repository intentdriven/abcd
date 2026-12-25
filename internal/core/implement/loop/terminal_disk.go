package loop

// terminal_disk.go is a drive's wait for free disk space
// (iss-2612231831480238). The load gate admits no test run while the disk is
// below its floor, so a drive that runs a preflight, or pays an agent whose
// work ends in one, while the disk is short loses the landing and counts the
// machine's fault against the lane. A fault of the machine is waited on and
// never counted against a lane, and a full disk is one.

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The drive looks at the disk in three places. Before a lane's preflight
// (stepRefused), and before the step of a lane at implement or validate, where
// its agents are paid (driveLane): where the disk is short it waits once and
// goes back to the drain's next move, so merged lanes are still finished and
// swept. A run no drain lists is stepped by no move, so it waits where it is.
// And as a preflight fails, before what it wrote is removed (the surface, which
// returns PreflightDiskLow): the failure is waited on rather than counted, for
// as long a row as preflightDiskLow allows.

// DriveOnDisk is what a wait for the disk is on, as the drive's state names it.
const DriveOnDisk = "free disk space"

// terminalDiskLook is the wait between two looks at a disk that is short, which
// idle lengthens under the person's bound the longer nothing moves.
const terminalDiskLook = 5 * time.Minute

// diskEndingsCounted is the ending, counted in a row on one head, from which a
// preflight that ended with the disk short is handled as the failure it wraps.
const diskEndingsCounted = 4

// terminalDisk is what a drive keeps of the disk.
type terminalDisk struct {
	// short is the reading the drive waits on for the run runID, zero once a
	// look finds room or the drive waits on something else.
	short DiskShort
	runID string
	// said is the reason of the wait for the disk a line last gave, "" once a
	// look has found room since.
	said string
	// heads is what became of each run's, lane's and head's preflight that
	// ended with the disk short. It is this process's alone: a later drive
	// reads it afresh, which costs it a row of preflights more.
	heads map[string]diskHead
	// last is the head whose preflight last ended with the disk short.
	last string
}

// diskHead is one head's preflights that ended with the disk short.
type diskHead struct {
	// told is whether the person has been told that one is not counted.
	told bool
	// failedRun is whether the last one was make's own failure.
	failedRun bool
	// inRow counts those in a row, whatever their status.
	inRow int
	// status is how the last one ended, "" once it is counted.
	status string
	// runID and lane are whose preflight it was.
	runID, lane string
}

// above is what head's next preflight asks above the floor: a run's worth where
// make ran and failed with the disk short, since the run that follows writes as
// much again. Otherwise the floor the gate asks is enough, whether the gate or
// make gave up with nothing it gated run, or the preflight ended in a way that
// says nothing of how far it got.
func (d *terminalDisk) above(head string) uint64 {
	if d.heads[head].failedRun {
		return implement.DiskPerPreflight
	}
	return 0
}

// ended notes that head's preflight ended otherwise than with the disk short,
// which starts its row again.
func (d *terminalDisk) ended(head string) {
	if h, ok := d.heads[head]; ok {
		d.heads[head] = diskHead{told: h.told, runID: h.runID, lane: h.lane}
	}
}

// holdForDisk looks at the disk as look asks, and where it is short waits
// once. held reports that it did; again that the run is stepped on
// here, no move reaching it; ended why the run ends, "" to go on.
func (t *terminal) holdForDisk(ctx context.Context, runID string, look DiskLook) (held, again bool, ended string) {
	if t.o.Disk == nil {
		return false, false, ""
	}
	short := t.o.Disk(look)
	if short == (DiskShort{}) {
		t.diskFoundRoom()
		return false, false, ""
	}
	again, ended = t.waitDisk(ctx, runID, short)
	return true, again, ended
}

// diskFoundRoom ends the wait for the disk, and says so where it was said.
func (t *terminal) diskFoundRoom() {
	t.disk.short = DiskShort{}
	if t.disk.said == "" {
		return
	}
	t.disk.said = ""
	t.emit(DriveEvent{Kind: EventNote, Sentence: "the drive no longer waits for free disk space"})
}

// waitDisk waits once on short for runID, with nothing counted against the lane.
func (t *terminal) waitDisk(ctx context.Context, runID string, short DiskShort) (again bool, ended string) {
	// Another run's wait is said as one that starts, though it asks the same.
	if runID != t.disk.runID {
		t.disk.said = ""
	}
	t.disk.short, t.disk.runID = short, runID
	e := DriveEvent{Kind: EventWait, Run: runID, Cause: short.Need}
	if run, ok := t.typedRun(runID); ok {
		e.Issue = run.Key
		if i := run.current(); i >= 0 {
			e.Lane, e.Stage = run.Lanes[i].ID, string(run.Lanes[i].Stage)
		}
	}
	t.waitEvent(e)
	t.waitFor(DriveOnDisk, time.Time{}, driveAct{Words: short.Act, Person: true})
	if t.idle(ctx, terminalDiskLook, short.Need) {
		return false, TerminalWaited
	}
	return slices.Contains(t.stepped, runID), ""
}

// diskWaited is the wait for the disk the drive is still in, as its ending says
// it, "" for none: the run it waited for is still in progress and the drive's.
func (t *terminal) diskWaited() string {
	if t.disk.short == (DiskShort{}) || t.passedLane(t.disk.runID) || !t.laneInProgress(t.disk.runID) {
		return ""
	}
	return "waiting on " + t.disk.short.Act
}

// preflightDiskLow answers head's preflight that ended with the disk short. It
// reports true where the ending is handled as the failure it wraps, so that a
// failure of the head's own is not waited on without end: make's own failure
// twice in a row, the second run begun with a run's worth above the floor, or
// the diskEndingsCounted-th ending in a row and every one after it, whatever
// its status. A gate that gave up inside make is not make's own failure. The
// first ending on a head tells the person that it is not counted yet.
func (t *terminal) preflightDiskLow(runID string, lane Lane, head string, low *PreflightDiskLow) bool {
	status := low.Err.Error()
	var ee *exec.ExitError
	if errors.As(low.Err, &ee) {
		status = ee.String()
	}
	var ran *PreflightRunFailed
	failedRun := errors.As(low.Err, &ran)
	h := t.disk.heads[head]
	h.inRow++
	h.runID, h.lane = runID, lane.ID
	counted := (failedRun && h.failedRun) || h.inRow >= diskEndingsCounted
	h.failedRun, h.status = failedRun, fsutil.RedactHome(status)
	if counted {
		h.status = ""
	} else if !h.told {
		h.told = true
		where := "its output was not kept, since the drive has no log"
		if t.o.OutputLog != "" {
			where = "its output is in the drive's log (" + t.o.OutputLog + ")"
		}
		t.emit(DriveEvent{Kind: EventNote, Issue: lane.Key, Run: runID, Lane: lane.ID, Acts: true,
			Sentence: fmt.Sprintf("%s %s: the preflight ended with %s while the disk was low, so its failure is not counted yet; %s",
				runID, lane.ID, h.status, where)})
	}
	if t.disk.heads == nil {
		t.disk.heads = map[string]diskHead{}
	}
	t.disk.heads[head], t.disk.last = h, head
	return counted
}

// diskHeadKey names a run's lane at its head, as a preflight runs it.
func diskHeadKey(runID string, lane Lane) string {
	return runID + " " + lane.ID + " " + lane.HeadSHA
}

// diskUncounted is the last preflight that failed with the disk short and is
// still not counted, as an ending says it, "" for none: its lane still stands at
// the head it ran on, and is the drive's.
func (t *terminal) diskUncounted() string {
	h := t.disk.heads[t.disk.last]
	if h.status == "" || t.passedLane(h.runID) {
		return ""
	}
	run, ok := t.typedRun(h.runID)
	if !ok {
		return ""
	}
	if i := run.current(); i < 0 || diskHeadKey(h.runID, run.Lanes[i]) != t.disk.last {
		return ""
	}
	return fmt.Sprintf("the last preflight of %s %s ended with %s while the disk was low, which is not counted", h.runID, h.lane, h.status)
}

// DiskLook is what one reading of the disk is asked (TerminalOptions.Disk).
type DiskLook struct {
	// Above is the bytes wanted above the floor.
	Above uint64
	// Agent is whether the look is before an agent is paid. A stage uses the
	// person's own Go build cache, a preflight one made under abcd's home, so
	// only this look judges the volume of the person's cache too.
	Agent bool
}

// DiskShort is what a drive's reading of the disk finds short
// (TerminalOptions.Disk). The zero value is room.
type DiskShort struct {
	// Act is each short volume's free space and what is needed there, the
	// words of the act a person may take.
	Act string
	// Need is each short volume and what is needed there alone: a wait's
	// reason, which stays the same from one look to the next.
	Need string
}

// PreflightDiskLow is the error a drive's preflight returns when the preflight
// program failed and the drive's own reading, made before what the run wrote
// was removed, found the disk short. Err is the error the run would otherwise
// have returned, and Short the reading.
type PreflightDiskLow struct {
	Short DiskShort
	Err   error
}

func (e *PreflightDiskLow) Error() string { return e.Err.Error() }

func (e *PreflightDiskLow) Unwrap() error { return e.Err }
