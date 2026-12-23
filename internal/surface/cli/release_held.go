package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// release_held.go keeps the hold abcd update meets (iss-2612230109231012) and
// hands it to the one notice the session-start line, the board, ahoy and
// --version draw. Only abcd update and its check read the plugin catalogue;
// the surfaces read what they left, from the disk alone.

// The record's three acts. Variables so the package's tests keep them off the
// machine's own home.
var (
	readReleaseHeld   = ahoy.ReadReleaseHeld
	recordReleaseHeld = ahoy.RecordReleaseHeld
	removeReleaseHeld = ahoy.RemoveReleaseHeld
)

// noteLatestHold keeps what an unnamed read of the catalogue for tag, the
// latest release, found: a catalogue behind tag records it as held, and one
// that names tag, or has moved past it, drops the record. A catalogue that
// could not be read, or that names tag's archive with another digest, says
// neither and changes nothing. A failure is one note on errw, never a failed
// update.
func noteLatestHold(errw io.Writer, tag string, h *update.Hold) {
	var err error
	switch {
	case h == nil || catalogueAhead(h, tag):
		err = removeReleaseHeld()
	case h.Shape == update.HoldCatalogueBehind:
		err = recordReleaseHeld(copies.Held{Release: tag, Names: h.Names, ReadAt: time.Now()})
	}
	noteUnrecorded(errw, tag, err)
}

// dropWithdrawnHold drops a hold on record of a release newer than latest, the
// latest release there is: that release was withdrawn, so nothing waits for it.
func dropWithdrawnHold(errw io.Writer, latest string) {
	if h, ok := readReleaseHeld(); ok && ahoy.ReleaseOlder(latest, h.Release) {
		noteUnrecorded(errw, h.Release, removeReleaseHeld())
	}
}

// noteUnrecorded is the one note of a record of tag that could not be kept or
// dropped, nothing when err is nil.
func noteUnrecorded(errw io.Writer, tag string, err error) {
	if err != nil {
		wf := summaryFrame(errw, false)
		fmt.Fprintf(errw, "note: whether %s waits for its plugin catalogue could not be recorded (%s)\n",
			wholeField(wf, tag), wholeField(wf, fsutil.RedactHome(err.Error())))
	}
}

// heldRelease is the hold on record, read only when the copies differ and so
// only when a notice could name it; the zero Held otherwise.
func heldRelease(inv copies.Inventory) copies.Held {
	if inv.Verdict != copies.Differ {
		return copies.Held{}
	}
	h, _ := readReleaseHeld()
	return h
}

// copiesNotice is the notice the board, ahoy and --version draw for inv, with
// the hold on record.
func copiesNotice(inv copies.Inventory) (copies.Notice, bool) {
	return copies.NoticeOf(inv, heldRelease(inv), time.Now())
}
