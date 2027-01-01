package implement

import (
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The gate knows that a release is being cut (iss-2612170911526854). A full run
// shares the computer with the cut's own runs, so while a release reservation
// is held, a waiter at the gate of whole runs whose account holds none waits as
// long as a run of another account marked as a release's is queued or running
// at the gates here, and otherwise starts and is told that none was found. It
// never waits for the reservation itself, which can stand for a day while the
// cut waits on the forge.
//
// The holder's runs are told apart by a mark in their arguments
// (machineload.ReleaseRunFlag), which each puts there when it reads the
// reservation as its own account's, from any checkout of that account. A run of
// an account that holds a release is never held, and it does not queue behind
// an unmarked waiter: counting one the release holds would leave each waiting
// on the other.
//
// No two waiters wait for each other on a release, though each reads it from
// its own checkout and it can change while they wait. A marked waiter takes its
// mark off at the first look that no longer reads that release as its
// account's; a marked run of the reader's own account never holds it; and marked
// runs hold one wait no longer than WaitReleaseBound.
//
// Nothing already under way is stopped: the race gate, a waiter inside a turn
// already won and a narrow run are not held.

// WaitOnRelease: a release is being cut from another account's reservation,
// and a run of another account marked as a release's is at the gates here.
const WaitOnRelease = "release"

// WaitReleaseBound is the longest one wait is held by the runs marked for a
// release, added up over its looks. It then goes on in the ordinary order, so
// a mark that should have come off, or one written by hand, ends by itself.
const WaitReleaseBound = 2 * time.Hour

// ReleaseCut is one release being cut, as the waiter's checkout last read
// origin's reservations.
type ReleaseCut struct {
	// Release is the tag being cut, vX.Y.Z.
	Release string `json:"release"`
	// Holder is who reserved it, as a line names them; "" when the
	// reservation is unreadable.
	Holder string `json:"holder,omitempty"`
	// Until is when the reservation ends unless it is renewed or released.
	Until time.Time `json:"until"`
	// Own is true when the reservation is the caller's account's own.
	Own bool `json:"own"`
}

// releasesUnread is how a wait's ReleaseNote opens; the cause follows it.
const releasesUnread = "the releases being cut could not be read, so none holds this wait"

// releaseLook is what one look finds of the releases being cut: cuts, the
// runs at the gates marked for one of them, by pid, and own, true when this
// account is cutting one of them.
type releaseLook struct {
	cuts []ReleaseCut
	runs []int
	own  bool
}

// lookForReleases reads the releases being cut and the marked runs at one
// look, for the first gate to judge by and, at either gate, to take off a mark
// that is no longer this account's (WaitRequest.DropMark). An unmarked waiter
// at the race gate or inside a turn already won reads none. Releases that
// cannot be read hold nothing, and res.ReleaseNote says why.
func lookForReleases(req WaitRequest, res *WaitResult, snap machineload.Snapshot, args map[int][]string, at time.Time) releaseLook {
	if req.ReadReleases == nil {
		return releaseLook{}
	}
	judged := !req.Race && !machineload.TurnWon(snap, req.Self, args)
	marked := req.ReleaseMark != "" && !res.unmarked
	if !judged && !marked {
		return releaseLook{}
	}
	cuts, err := req.ReadReleases(req.Dir, at)
	res.ReleaseNote = ""
	if err != nil {
		cuts = nil
		res.ReleaseNote = releasesUnread + ": " + termsafe.Sanitize(err.Error())
	}
	if marked && req.DropMark != nil && !slices.ContainsFunc(cuts, func(c ReleaseCut) bool { return c.Own && c.Release == req.ReleaseMark }) {
		res.unmarked = true
		req.DropMark(max(res.deadline.Sub(at), 0))
	}
	if !judged || err != nil {
		return releaseLook{}
	}
	look := releaseLook{cuts: cuts, own: slices.ContainsFunc(cuts, func(c ReleaseCut) bool { return c.Own })}
	names := make([]string, len(cuts))
	for i, c := range cuts {
		names[i] = c.Release
	}
	look.runs = machineload.ReleaseRuns(snap, req.Self, args, names)
	return look
}

// releaseHolds reports whether marked runs hold this wait at the look at t,
// adding the time since the last look they did; past WaitReleaseBound they hold
// it no more.
func (w *holderWatch) releaseHolds(t time.Time, marked bool) bool {
	if !w.releaseAt.IsZero() {
		w.releaseHeld += t.Sub(w.releaseAt)
		w.releaseAt = time.Time{}
	}
	if !marked || w.releaseHeld >= WaitReleaseBound {
		return false
	}
	w.releaseAt = t
	return true
}
