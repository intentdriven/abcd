package implement

import (
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The gate knows that a release is being cut (iss-2612170911526854). A full run
// shares the computer with the cut's own runs, so while a release reservation
// is held, another account's waiter at the gate of whole runs waits as long as
// the holder has a run queued or running at the gates here, and otherwise
// starts and is told it slows the release. It never waits for the reservation
// itself, which can stand for a day while the cut waits on the forge.
//
// The holder's runs are told apart by a mark in their arguments
// (machineload.ReleaseRunFlag), which each puts there when it reads the
// reservation as its own account's, from any checkout of that account. The
// holder's run is never held, and it does not queue behind the runs the release
// holds: counting one ahead would leave each waiting on the other.
//
// Nothing already under way is stopped: the race gate, a waiter inside a turn
// already won and a narrow run are not held.

// WaitOnRelease: a release is being cut from another account's reservation,
// and its holder has a run queued or running at the gates here.
const WaitOnRelease = "release"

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

// releaseLook is what one look finds of the releases being cut: cuts, the
// runs at the gates marked for one of them, by pid, and own, true when this
// account is cutting one of them.
type releaseLook struct {
	cuts []ReleaseCut
	runs []int
	own  bool
}

// lookForReleases reads the releases being cut and the holder's runs at one
// look. A waiter inside a turn already won reads none. Releases that cannot be
// read hold nothing, and res.ReleaseNote says why.
func lookForReleases(req WaitRequest, res *WaitResult, snap machineload.Snapshot, args map[int][]string, at time.Time) releaseLook {
	if req.ReadReleases == nil || machineload.TurnWon(snap, req.Self, args) {
		return releaseLook{}
	}
	cuts, err := req.ReadReleases(req.Dir, at)
	if err != nil {
		res.ReleaseNote = "the releases being cut could not be read, so none holds this wait: " + termsafe.Sanitize(err.Error())
		return releaseLook{}
	}
	res.ReleaseNote = ""
	look := releaseLook{cuts: cuts, own: slices.ContainsFunc(cuts, func(c ReleaseCut) bool { return c.Own })}
	names := make([]string, len(cuts))
	for i, c := range cuts {
		names[i] = c.Release
	}
	look.runs = machineload.ReleaseRuns(snap, req.Self, args, names)
	return look
}
