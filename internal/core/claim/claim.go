// Package claim is the reservation on the shared remote: before a person's
// agent starts on an issue or an intent, it reserves the record as a branch
// nobody merges, `refs/heads/abcd/reserve/<record-id>` on `origin`, so every
// participant — a second person, a second computer, a hosted cloud session —
// sees the reservation before starting the same item (itd-2609091034175565,
// adr-2610031352212697: claims are branches on the shared remote, never a
// hidden ref, because a hosted session's proxy refuses pushes outside
// refs/heads/).
//
// A reservation is a chain of empty-tree commits written with `git
// commit-tree`, whose trailers name the record, the holder (an opaque holder
// id, holderid.go, never the person's login), the working copy, the footprint and the lease. Every act is one
// plain fast-forward push, which is already the compare-and-swap: the remote
// takes it only when the tip the writer judged is still the tip.
//
// Every surface a person reads says reservation; inside the code it is a
// claim, the name the in-run claim in internal/core/implement already uses.
// Both are judged by internal/core/lease.
//
// The package owns the message format and its reader, the holder, the
// working-copy key, the fetch, the push protocol and the derived release. It
// never writes to stdout: a front door renders its results and refusals.
package claim

import (
	"errors"
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/lease"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// Remote is the one remote reservations live on.
	Remote = "origin"
	// RefPrefix is where a reservation branch sits on the remote, and
	// TrackingPrefix where this checkout keeps what it last fetched of them.
	// The prefix is disjoint from the implement loop's lane prefix build/,
	// and sits in abcd's folder of branches (folder.go), which also names the
	// old prefix a release before the folder wrote and this one still reads.
	RefPrefix      = FolderRefPrefix + "reserve/"
	TrackingPrefix = "refs/remotes/" + Remote + "/" + Folder + "/reserve/"

	// MaxMessageBytes caps a reservation commit's message: the writer refuses
	// a longer one and the reader reads one as unreadable.
	MaxMessageBytes = 4096
	// maxObjectBytes bounds the read of a tip's whole commit object, headers
	// and signature included.
	maxObjectBytes = 8192

	// TakeoverMargin is how long past a reservation's effective expiry (or an
	// unreadable tip's hold) another person waits before taking it over, by
	// the taker's clock: the slack that absorbs small skew between clocks,
	// and the only slack. It is lease.Skew, the allowance within which a
	// reservation dated ahead of the reader is still judged by its own dates.
	// A holder whose clock runs behind by more than half its lease plus this
	// margin can be taken over between its renewals;
	// nothing on the reader's side bounds it, since the commit date comes
	// from the same clock (spc-2610031753359849, the review of 2026-10-14).
	TakeoverMargin = lease.Skew
)

// ErrBackOff marks a refusal whose remedy is to take other work: the record is
// held, and the front door exits 3, as `implement claim` does for contention.
// ErrRefused marks every other refusal and failure, exit 2.
//
// ErrOverCap marks, beside ErrRefused, a refusal of a message the writer
// composed past MaxMessageBytes, so a caller can tell a footprint too large
// for one reservation from any other refusal.
//
// ErrFinished marks, beside ErrBackOff, the one back-off whose record sits
// finished on origin's default branch as the act just fetched it (an issue
// resolved or wontfix, an intent shipped or superseded), so a caller tells that
// refusal from every other without reading its message.
var (
	ErrBackOff  = errors.New("the record is reserved")
	ErrRefused  = errors.New("the reservation was refused")
	ErrOverCap  = errors.New("the message passes its cap")
	ErrFinished = errors.New("the record is finished on origin's default branch")
)

// refusal is a refusal carrying its class (ErrBackOff or ErrRefused), and
// also, when set, a mark beside it (ErrOverCap or ErrFinished). notRun is a
// git the check gitutil.SetBeforeHookedGit set did not run, when the refusal
// quotes one (redacted): it stays reachable through errors.As, so a drive
// tells its own stop from a failure of the act.
type refusal struct {
	msg    string
	kind   error
	also   error
	notRun error
}

func (e *refusal) Error() string { return e.msg }
func (e *refusal) Is(target error) bool {
	return target == e.kind || (e.also != nil && target == e.also)
}
func (e *refusal) Unwrap() error { return e.notRun }

// refuse is an ErrRefused refusal; every message ends saying what was not done.
func refuse(format string, args ...any) error {
	return &refusal{msg: fmt.Sprintf(format, args...), kind: ErrRefused, notRun: notRunIn(args)}
}

// refuseOverCap is an ErrRefused refusal of a message past its cap, marked
// ErrOverCap.
func refuseOverCap(format string, args ...any) error {
	return &refusal{msg: fmt.Sprintf(format, args...), kind: ErrRefused, also: ErrOverCap, notRun: notRunIn(args)}
}

// backOff is an ErrBackOff refusal.
func backOff(format string, args ...any) error {
	return &refusal{msg: fmt.Sprintf(format, args...), kind: ErrBackOff, notRun: notRunIn(args)}
}

// nothingPushed and noReservation end every refusal: the first for one met
// before the remote was asked, the second for one met reading or writing it.
const (
	nothingPushed = "nothing was pushed"
	noReservation = "no reservation was made"
)

// maxEchoRunes bounds how much of an argument a refusal quotes back.
const maxEchoRunes = 80

// echo renders untrusted text for a refusal: terminal-safe, bounded, quoted.
func echo(s string) string {
	s = termsafe.Sanitize(s)
	if r := []rune(s); len(r) > maxEchoRunes {
		s = string(r[:maxEchoRunes-3]) + "..."
	}
	return fmt.Sprintf("%q", s)
}

// redacted is an error's text with the home directory redacted, as every
// refusal quotes git's or the filesystem's own reason. It prints as that
// text (%s, %v), and keeps the error when it is a git the drive's check did
// not run (gitutil.NotRunError), so refuse, backOff and the error types here
// keep that reachable through errors.As while their text stays redacted.
func redacted(err error) redactedText {
	r := redactedText{text: fsutil.RedactHome(err.Error())}
	var nr *gitutil.NotRunError
	if errors.As(err, &nr) {
		r.notRun = err
	}
	return r
}

// redactedText is redacted's answer: the text, and the git not run it
// quotes, if any.
type redactedText struct {
	text   string
	notRun error
}

func (r redactedText) String() string { return r.text }

// err is the text as an error, the git not run it quotes reachable through
// errors.As.
func (r redactedText) err() error { return &notRunText{text: r.text, notRun: r.notRun} }

// notRunText is an error that reads as redacted text and unwraps to the git
// not run it quotes, or to nothing.
type notRunText struct {
	text   string
	notRun error
}

func (e *notRunText) Error() string { return e.text }
func (e *notRunText) Unwrap() error { return e.notRun }

// notRunIn is the git not run that one of args quotes (a redacted text, or
// an error), for a refusal formatted from them; nil for none.
func notRunIn(args []any) error {
	for _, a := range args {
		switch v := a.(type) {
		case redactedText:
			if v.notRun != nil {
				return v.notRun
			}
		case error:
			var nr *gitutil.NotRunError
			if errors.As(v, &nr) {
				return v
			}
		}
	}
	return nil
}

// reservableID is the subject a reservation names, in canonical form, or a
// refusal. Only an issue or an intent is reservable as a record — the records
// a build or a drain takes — and a release as a release subject, rel-vX.Y.Z
// (release.go); the argument must already be a cited id in canonical grammar,
// or a release subject in its one spelling, so no ref name is ever formed from
// anything else and two spellings of one subject never make two branches.
func reservableID(arg string) (string, error) {
	if isRelease(arg) {
		return arg, nil
	}
	if !recordid.CitedIDRe.MatchString(arg) {
		return "", notReservable(arg)
	}
	id := recordid.CanonCitedID(arg)
	if id == "" || (id[:4] != "iss-" && id[:4] != "itd-") {
		return "", notReservable(arg)
	}
	return id, nil
}

// notReservable is the refusal of an argument that is no reservable subject.
func notReservable(arg string) error {
	return refuse("%s is not an issue or intent id (iss-N or itd-N), nor a release (rel-vX.Y.Z); %s", echo(arg), nothingPushed)
}

// refName is a reservable id's branch on the remote, a full ref; trackingName
// is this checkout's copy of it. Both take only reservableID's answer.
func refName(id string) string      { return reservations.ref(id) }
func trackingName(id string) string { return reservations.track(id) }

// Why a renewal found no reservation of this person's from this copy to renew.
const (
	NotHeldAbsent        = "absent"
	NotHeldUnreadable    = "unreadable"
	NotHeldReleased      = "released"
	NotHeldAnotherPerson = "another_person"
	NotHeldAnotherCopy   = "another_copy"
	NotHeldLapsed        = "lapsed"
	// NotHeldMoved: a release naming its Tip found this person's reservation
	// from this copy at another commit, renewed or reserved again since.
	NotHeldMoved = "moved"
)

// NotHeld is the refusal of an act that needs this person's own reservation
// from this copy — a renewal, or a release — when the tip is not one: Why
// names what it is instead, with what the tip says of it, so a caller words
// its own refusal (the land fence) without reading the message. It pushes
// nothing.
type NotHeld struct {
	Record string
	// Why is one of the NotHeld* reasons.
	Why string
	// Holder is the tip's holder, for another person's or another copy's.
	Holder string
	// Expiry is the tip's effective expiry, or an unreadable tip's hold.
	Expiry time.Time
	// ReleasedAt is a tombstone's time; Derived is true instead when the
	// record is finished on origin's default branch.
	ReleasedAt time.Time
	Derived    bool
	// Unreadable is why the tip cannot be read.
	Unreadable string
	// YourCopy names the person's other copy that holds it, when Why is
	// NotHeldAnotherCopy: "your worktree <path> on this machine" or "your
	// copy on another computer" (iss-2610250013552001).
	YourCopy string

	msg  string
	kind error
}

func (e *NotHeld) Error() string { return e.msg }

// Is matches the NotHeld's class, and ErrFinished when Derived names a record,
// not a release, finished on origin's default branch.
func (e *NotHeld) Is(target error) bool {
	return target == e.kind || (target == ErrFinished && e.Derived && !isRelease(e.Record))
}
