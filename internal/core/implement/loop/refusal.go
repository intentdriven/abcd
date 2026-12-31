package loop

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/peers"
)

// Refusal is the one shape every refusal of the loop takes (criterion 13): the
// stage it happened at, the reason and the remedy, in text and in --json. A
// refusal writes nothing: the state file is as it was before the call, except
// for the time a landing began waiting for its full check (ruling DR6d-2),
// which the call that finds the wait writes once, whatever the call answers.
type Refusal struct {
	// Stage is where the loop refused: "check" before a run starts, "state" for
	// a run that cannot be read, "pause" for the window clock, or the lane stage
	// ("worktree", "implement", …) and "receipt" inside a run.
	Stage string `json:"stage"`
	// Check names the pre-start check that failed, when Stage is "check".
	Check string `json:"check,omitempty"`
	// Lane names the lane, inside a run.
	Lane   string `json:"lane,omitempty"`
	Reason string `json:"reason"`
	Remedy string `json:"remedy"`
	// Contention marks a refusal that is somebody else's hold rather than the
	// caller's fault — a peer holding the record, a run locked by another
	// invocation, a pause: back off and take other work. The CLI maps it to
	// exit 3, as `abcd implement` does.
	Contention bool `json:"contention,omitempty"`
	// Wrote says what the call did before it refused, "" for nothing.
	Wrote string `json:"wrote,omitempty"`
	// WaitingUntil is when to look again, where a review of the run waits for
	// its connected model or for Codex (reviewsWaitUntil).
	WaitingUntil *time.Time `json:"waiting_until,omitempty"`
	// Checks is every pre-start check's row, when Stage is "check", so a caller
	// sees the whole picture rather than the first failure.
	Checks []CheckRow `json:"checks,omitempty"`
	// Excluded is every planned intent a pick excluded and the check that
	// excluded it, when a pick found no candidate.
	Excluded []Excluded `json:"excluded,omitempty"`
	// Outage is the run's lost connection a refusal is held by: the shared
	// probe a lane waits on, or, at the stage "outage", the give-up with what
	// the run had done and what is left (iss-2610080620372731).
	Outage *OutageInfo `json:"outage,omitempty"`
	// connectedBeside marks a step's answer that holds only what it names, a
	// landing's or an opening's wait or the refusal of a run with a lane handed
	// back: the connected review's pass runs beside it (ConnectedAfterStep).
	// An answer that stops the run, a pause, a stop, the tripwire or an outage,
	// never carries it.
	connectedBeside bool
	// cutShort marks a validator's return refused because its launch reports it
	// stopped short (runner.Sides.StoppedShort). The verifier reads only the bytes,
	// and a later hand-in brings no report, so the return is set aside as the role
	// pauses.
	cutShort bool
	// leftAtVersion marks the refusal of a whole save by a session that is not the
	// run's driver, over a file stating another version (mayWholeSave): the run is left
	// as its file stands, and a route names it.
	leftAtVersion bool
	// keptOverStop marks a refusal of the drive's start that a stop must not
	// hide: a fast-forward that did not finish, which left the checkout
	// part-way, or a held setting found changed just before the merge, which
	// the person settles before anything else (startStopped, KeptOverStop).
	keptOverStop bool
	// interrupted marks a refusal of the drive's start whose git died of an
	// interrupt, a termination or a hang-up, which is the stop where the drive
	// recorded one or heard the signal (startStopped).
	interrupted bool
	// work marks an implementer's receipt refused for the work it reports: it
	// names this run, this lane and this branch in the schema this abcd reads,
	// and what it reports is short of done (verifyLaneReceipt). A drive sets such
	// a receipt aside and starts the role again (receipt_standing.go).
	work bool
	// judged is the hex sha256 of the receipt's bytes the verifier judged, and
	// named the files of the lane's directory the receipt names beside it (its
	// report and its definition of done's output), as the receipt names them. A
	// drive sets aside only those bytes, and moves those files with them
	// (consumeRefused). Neither is ever written to the run's state.
	judged string
	named  []laneNamed
	// unjudged is each peer a start's peers check could not read, copied from
	// its row: the drain stops its move on them rather than passing the issue
	// over as contended.
	unjudged []peers.Peer
	// handBack marks a step's refusal of a standing receipt that hands its lane
	// back (handIn): the step says so in its own words (collectStanding).
	handBack bool
	// checkWait is when a landing began waiting for its full check (ruling
	// DR6d-2): the call that finds the wait writes it on the lane once.
	checkWait time.Time
	// outage is the lost connection a stage met, which the call records in
	// the shared run once the tier lock is released.
	outage *outageReport
	// modeUnread marks a merge gate whose facilitator.mode could not be read: for
	// an armed lane's watch that is a wait, the arming left as it is.
	modeUnread bool
	// gateUnread marks a merge gate that could not read what it asks at the
	// arming: a wait by design, asked again on a later turn (stuck.go).
	gateUnread bool
	// runnerWait is the record line of a landing waiting at its arming for
	// the report of a runner that ran one of its implementers
	// (land_runner_wait.go): a wait by design, bounded by the land stage
	// itself, whose first call writes the line on the lane once.
	runnerWait string
	// personAct marks a remedy that is the act of the person at the drive's own terminal,
	// what keeps the drive from a run its terminal holds and how they end it
	// (terminalKept): the drive's state shows only such a remedy as the person's act, never
	// one written for the drive or for a host session (drivestate.go).
	personAct bool
	// driverUnjudged marks a claim's refusal over a recorded driver that no reading of
	// the process table judged, or over a run whose control record could not be read
	// to say whether it names one (claimDriverMade): a driver that was not judged is
	// not taken for gone, so the claim recorded nothing. A step goes on past it, never
	// stopped by the machine's process listing (claimRun); a take-over stops on it
	// (takeRun).
	driverUnjudged bool
	// originUnread marks a land fence that could not read the reservation
	// from origin: a wait by design, never logged on a drain's lane
	// (stuck.go).
	originUnread bool
	// heldChange marks a drive's refusal of a hold that changed since the
	// drive took it (heldChangedRefusal, or a hooks directory grown past its
	// bound): no git step was taken, and a drive waits on it, proving the
	// change against origin's tip each round (holdAtPass), rather than ending
	// (iss-2612131638030281).
	heldChange bool
	// held names, for heldChangedRefusal, each difference it found, as its
	// reason names them, so a wait can say them without the settings' list.
	held []string
	// releaseHeld marks a fence held by another person's release cut: a
	// pause someone chose, so a wait by design, never logged on a drain's
	// lane (stuck.go).
	releaseHeld bool
	// pathHeld marks the loop's widening of a lane's hold that backed off
	// another holder's live hold on a path the lane's branch changes
	// (holdLaneChanges): a wait by design until that hold ends, so it is
	// never a failed step and never counts toward the refusals bound. It is
	// logged on a drain's lane with a count of 0 and counts toward the
	// minutes bound alone (stuck.go), so two lanes each waiting on a path
	// the other holds do not wait on each other for ever.
	pathHeld bool
	// overCap marks a reservation refused because the paths it would hold
	// cannot fit a reservation message (claim.ErrOverCap, or the widening's
	// own bound, widen.go): no relaunch changes it, so a receipt names it as
	// a gap of its own.
	overCap bool
	// final is why the refusal cannot change, "" when it can: an issue
	// finished at the lane's base or on origin's default branch, or the
	// reservation now another person's. A drain hands a lane refused so back
	// at once (stuck.go).
	final string
	// recordMoved marks a drain's resume refused because the issue's record changed since
	// the run let it go: the caller drops the lane (dropMovedRun), since asking again
	// meets the same record.
	recordMoved bool
	// takeUpIssue is the issue a take-up of a run with members stopped at: the
	// member or the lead whose reservation backed off to another holder, or
	// whose record moved while the run was let go (reserveTaken). A drive that
	// drops the lane records the drop on that issue alone (dropRun), so the
	// drain routes it alone and splits the rest (spc-2611201455051897 step 5);
	// "" for a run without members and for every other refusal.
	takeUpIssue string
	// takeUpLeft is each hold a take-up of a run with members made fresh and
	// whose plain release did not reach origin before it refused
	// (stoppedTakeUp). A drive that drops the lane keeps each on the run
	// (dropRun), so the release the drain makes as it splits the lane
	// (releaseHandedBack) tries it again rather than leaving it to lapse.
	takeUpLeft []takeUpHold
	// recordAbsent marks runFootprint's refusal of an issue whose record is in no
	// status folder of the checkout, nor of origin's default branch as last fetched,
	// which the landing meets as it reserves the lane's whole found_at again
	// (reserveOnLeavingLand). It names no lane, so the stuck bounds never count it, and
	// a drive sets the lane aside at the stuck bound's minutes rather than wait on it
	// without end (itd-2611141610197753 decision 8; terminal.blocked). It is told by
	// this flag alone, never by its words: every other refusal that names no lane is
	// the machine's, not the lane's, and sets nothing aside.
	recordAbsent bool
	// recordFinished marks a reservation refused because its record sits finished
	// on origin's default branch as claim just fetched it (claim.ErrFinished), the
	// one reservation refusal a build's resume goes past to close its merged lanes
	// (startChecked, closeOnResume).
	recordFinished bool
	// capped is the holder's live reservations when the refusal is the cap's
	// (claim.CapError): the drain waits on it rather than refusing its move
	// (drain_wait.go).
	capped []string
	// outOfQueue marks the merge-queue watch's report of an armed pull
	// request that left the queue disarmed, whose head moved under it, that
	// the loop's own toggle left disarmed when the forge refused to arm it
	// again, or that the loop took out of the queue as a stuck entry and
	// the forge then refused to queue and to arm (queue.go): a drain reads its
	// parked lane as dropped, the refusal its note.
	outOfQueue bool
	// sayWaiting marks the merge-queue watch's report of a pull request that
	// is, or may still be, in the merge queue and needs a person (queue.go): a
	// stuck entry refused past its bound, or one whose taking out or putting
	// back lost the network. A drain says it as its parked lane's note and reads
	// the lane as waiting, never dropped.
	sayWaiting bool
	// failedCheck is the check that failed on the merge group of a pull
	// request the queue dropped, as the forge names it, "" where the watch
	// read none: the drive's screen names it on the merge queue's row.
	failedCheck string
}

// Error renders the refusal as one line: stage, reason, remedy.
func (r *Refusal) Error() string {
	var b strings.Builder
	b.WriteString("refused at ")
	b.WriteString(r.Stage)
	if r.Check != "" {
		b.WriteString(" (" + r.Check + ")")
	}
	if r.Lane != "" {
		b.WriteString(" for " + r.Lane)
	}
	b.WriteString(": " + r.Reason)
	if r.Remedy != "" {
		b.WriteString("; remedy: " + r.Remedy)
	}
	return b.String()
}

// AsRefusal returns err's Refusal, if it carries one.
func AsRefusal(err error) (*Refusal, bool) {
	var r *Refusal
	if errors.As(err, &r) {
		return r, true
	}
	return nil, false
}

// refuse builds a Refusal.
func refuse(stage, check, lane, reason, remedy string) *Refusal {
	return &Refusal{Stage: stage, Check: check, Lane: lane, Reason: reason, Remedy: remedy}
}

// contend builds a contention Refusal.
func contend(stage, check, lane, reason, remedy string) *Refusal {
	r := refuse(stage, check, lane, reason, remedy)
	r.Contention = true
	return r
}

// refusef is refuse with a formatted reason.
func refusef(stage, lane, remedy, format string, a ...any) *Refusal {
	return refuse(stage, "", lane, fmt.Sprintf(format, a...), remedy)
}

// KeptOverStop reports whether err is a refusal of the drive's start that
// stands over a stop (keptOverStop): a front door that ends a stopped start
// as stopped says this one as the refusal it is (iss-2612131550010961).
func KeptOverStop(err error) bool {
	r, ok := AsRefusal(err)
	return ok && r.keptOverStop
}
