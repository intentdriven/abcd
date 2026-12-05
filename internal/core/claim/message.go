package claim

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The trailer keys a reservation commit carries. They are prefixed and
// hyphenated because git's trailer grammar admits no underscore, and the
// prefix keeps them apart from every other trailer gate.
const (
	keyReservation = "Abcd-Reservation"
	keyHolder      = "Abcd-Holder"
	keyCopy        = "Abcd-Copy"
	keyFootprint   = "Abcd-Footprint"
	keyClaimedAt   = "Abcd-Claimed-At"
	keyExpiresAt   = "Abcd-Expires-At"
	keyReleasedAt  = "Abcd-Released-At"
	keyHandedBack  = "Abcd-Handed-Back"
	keyRecordBlob  = "Abcd-Record"
	keyAssistedBy  = "Assisted-by"
)

// family is one kind of empty-tree commit this package writes to the shared
// remote and reads back: the trailer keys its messages carry, and the words a
// refusal names its messages by. The trailers are read by the one collector
// (collectTrailers) and judged by the family's own validator; a family never
// reads another's keys.
type family struct {
	// name is the family's noun in a refusal: "reservation" gives "the
	// reservation message" and "the reservation commit".
	name string
	// keys are the trailer keys the family's messages carry, each in its
	// canonical spelling; the collector reads no other.
	keys []string
	// shorten is the remedy a refusal of a message over the cap names.
	shorten string
}

// reservationFamily is the reservation's: a record held by one person from one
// working copy for a lease, validated by validateReservation.
var reservationFamily = &family{
	name:    "reservation",
	keys:    []string{keyReservation, keyHolder, keyCopy, keyFootprint, keyClaimedAt, keyExpiresAt, keyReleasedAt, keyHandedBack, keyRecordBlob, keyStage, keyWithdrawn, keyAssistedBy},
	shorten: "name fewer or shorter footprint paths",
}

// commitMessage is one family's commit message, as the empty-tree writer
// (writeEmptyCommit) measures, judges and writes it.
type commitMessage interface {
	// text is the whole message: a subject, a blank line, then one trailer
	// per line, every value written on standard input and never as an
	// argument.
	text() string
	// messageFamily is the family the message belongs to.
	messageFamily() *family
}

// message is one reservation commit's content: the record, who holds it from
// which working copy, the files the work will change and the lease. A
// tombstone, the reservation released, carries ReleasedAt, with ExpiresAt
// equal to it.
type message struct {
	Record     string
	Holder     string
	Copy       string
	Footprint  []string
	ClaimedAt  time.Time
	ExpiresAt  time.Time
	ReleasedAt time.Time
	// HandedBack is a tombstone's hand-back kind, one of HandBackKinds, and
	// RecordBlob the blob id of the record on origin's default branch it was
	// handed back over; both or neither, and only on a tombstone.
	HandedBack string
	RecordBlob string
	// Stage is a drain lane's renewal's stage, one of LaneStages, "" for
	// every other commit; never on a tombstone.
	Stage string
	// Withdrawn is a release subject's withdrawn pull requests, one
	// Abcd-Withdrawn trailer each (withdraw.go); none on a record's.
	Withdrawn []Withdrawal
	// AssistedBy is the `Assisted-by:` value, abcd's composed label: commit-tree
	// runs no prepare-commit-msg hook, so the writer names it.
	AssistedBy string
}

// released reports whether the message is a tombstone.
func (m message) released() bool { return !m.ReleasedAt.IsZero() }

// messageFamily makes a reservation message a commitMessage.
func (message) messageFamily() *family { return reservationFamily }

// stamp renders a time the way every reservation carries one: RFC 3339, UTC,
// to the second.
func stamp(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

// text is the commit message: a subject, a blank line, then one trailer per
// line. Every value is written here, on standard input to commit-tree, and
// never becomes a git argument, a refspec or a shell word.
func (m message) text() string {
	var b strings.Builder
	if m.released() {
		b.WriteString("abcd reservation released: " + m.Record + "\n\n")
	} else {
		b.WriteString("abcd reservation: " + m.Record + "\n\n")
	}
	line := func(k, v string) { b.WriteString(k + ": " + v + "\n") }
	line(keyReservation, m.Record)
	line(keyHolder, m.Holder)
	line(keyCopy, m.Copy)
	for _, p := range m.Footprint {
		line(keyFootprint, p)
	}
	line(keyClaimedAt, stamp(m.ClaimedAt))
	line(keyExpiresAt, stamp(m.ExpiresAt))
	if m.Stage != "" {
		line(keyStage, m.Stage)
	}
	if m.released() {
		line(keyReleasedAt, stamp(m.ReleasedAt))
	}
	if m.HandedBack != "" {
		line(keyHandedBack, m.HandedBack)
		line(keyRecordBlob, m.RecordBlob)
	}
	for _, w := range m.Withdrawn {
		line(keyWithdrawn, w.trailer())
	}
	if m.AssistedBy != "" {
		line(keyAssistedBy, m.AssistedBy)
	}
	return b.String()
}

// head is what every family's reader reads of one commit besides its
// message: the commit, its date and parentage, and why it cannot be read.
// Every value in it is data a writer chose, never instruction text.
type head struct {
	Commit string
	// WrittenAt is the commit's committer date: the stamp an unreadable tip's
	// hold is counted from.
	WrittenAt time.Time
	// Parent reports whether the commit has a parent (a create has none).
	Parent bool
	// Unreadable is the reason the commit cannot be read, "" when it can.
	Unreadable string
	// DatedFromFetch is true when WrittenAt is not the commit's date, which
	// could not be read, but when this copy first fetched the commit.
	DatedFromFetch bool
	// FirstSeen is when this copy first fetched the commit, set whenever
	// that time is kept; it is kept for a tip whose own date (its claimed-at,
	// or its commit date when it is unreadable) was more than lease.Skew
	// ahead of a fetch or act here, and for an undated tip. It is the time
	// lease.Judge counts a tip dated ahead of it from (seen).
	FirstSeen time.Time
}

// tip is a reservation branch's head commit as read from this checkout's
// object store: either a readable message or the reason it cannot be read.
type tip struct {
	head
	message
}

// The reasons a tip is unreadable. Each is fixed text: nothing a writer chose
// is echoed into one.
const (
	reasonObjectTooBig  = "its commit object passes the 8192-byte bound"
	reasonMessageTooBig = "its message passes the 4096-byte cap"
	reasonNotEmptyTree  = "its tree is not the empty tree"
	reasonNoObject      = "its commit object does not parse"
	reasonRecord        = "it does not name this record exactly once"
	reasonHolder        = "it does not name one holder id or GitHub username as its holder"
	reasonCopy          = "it does not name one working copy"
	reasonTime          = "a time it carries is missing, repeated or not RFC 3339"
	reasonFootprint     = "a footprint it names is not a repository-relative path"
	reasonHandBack      = "its hand-back is not one known kind with its record's object name, on a release"
	reasonStage         = "its lane stage is not one known stage, on a reservation that is not released"
)

// parseTip reads one commit object as a commit of the family parse reads:
// the head, and the message parse makes of the commit's message text, or the
// reason the commit is unreadable (the message then the zero value). emptyTree
// is the repository's empty tree. obj is the object as `git cat-file commit`
// prints it, already bounded by the caller. The bounds and the empty tree are
// every family's; parse is the family's own.
func parseTip[M any](commit string, obj []byte, emptyTree string, parse func(text string) (M, string)) (head, M) {
	h := head{Commit: commit}
	var zero M
	headers, msg, ok := bytes.Cut(obj, []byte("\n\n"))
	if !ok {
		headers, msg = obj, nil
	}
	tree := ""
	for _, l := range strings.Split(string(headers), "\n") {
		k, v, _ := strings.Cut(l, " ")
		switch k {
		case "tree":
			if tree == "" {
				tree = v
			}
		case "parent":
			h.Parent = true
		case "committer":
			h.WrittenAt = committerTime(v)
		}
	}
	switch {
	case tree == "":
		h.Unreadable = reasonNoObject
		return h, zero
	case len(msg) > MaxMessageBytes:
		h.Unreadable = reasonMessageTooBig
		return h, zero
	case tree != emptyTree:
		h.Unreadable = reasonNotEmptyTree
		return h, zero
	}
	m, why := parse(string(msg))
	h.Unreadable = why
	return h, m
}

// reservationParser is the parser parseTip reads record's reservation branch
// with.
func reservationParser(record string) func(string) (message, string) {
	return func(text string) (message, string) { return parseMessage(record, text) }
}

// committerTime is the time in a committer header's value, "<name> <<email>>
// <unix> <zone>"; the zero time when it does not parse.
func committerTime(v string) time.Time {
	f := strings.Fields(v)
	if len(f) < 2 {
		return time.Time{}
	}
	sec, err := strconv.ParseInt(f[len(f)-2], 10, 64)
	if err != nil {
		return time.Time{}
	}
	return gitutil.UnixTime(sec)
}

// trailers is a message's trailer block as collectTrailers reads it: the
// known keys' values, and what else the message carries, which a validator
// that admits nothing outside its trailers refuses on.
type trailers struct {
	// vals holds each known key's values, in order, under its canonical
	// spelling.
	vals map[string][]string
	// other is the final paragraph's lines that carry no known key, verbatim.
	other []string
	// inexact is the final paragraph's lines that carry a known key but are
	// not written exactly `Key: value` in its canonical spelling: indented,
	// spaced around the colon or the value, or the key in another case. The
	// collector reads them as the key's (a reservation tolerates them); a
	// family that admits only its own trailers refuses on them.
	inexact []string
	// lead is the message before its final paragraph (the subject, and any
	// paragraph after it), "" when the message is one paragraph.
	lead string
}

// collectTrailers reads a message's trailers, from its final paragraph, by the
// keys given, matched without regard to case; a line carrying any other key,
// or none, is kept in other. It is every family's one trailer reader: a family
// judges what it collects with its own validator.
func collectTrailers(text string, keys []string) trailers {
	paras := strings.Split(strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n\n")
	last := paras[len(paras)-1]
	t := trailers{vals: map[string][]string{}, lead: strings.Join(paras[:len(paras)-1], "\n\n")}
	for _, l := range strings.Split(last, "\n") {
		k, v, ok := strings.Cut(l, ":")
		known := ""
		if ok {
			k = strings.TrimSpace(k)
			for _, want := range keys {
				if strings.EqualFold(k, want) {
					known = want
				}
			}
		}
		if known == "" {
			t.other = append(t.other, l)
			continue
		}
		val := strings.TrimSpace(v)
		if l != known+": "+val || val == "" {
			t.inexact = append(t.inexact, l)
		}
		t.vals[known] = append(t.vals[known], val)
	}
	return t
}

// one is key's value when the trailers carry exactly one.
func (t trailers) one(key string) (string, bool) {
	if len(t.vals[key]) != 1 {
		return "", false
	}
	return t.vals[key][0], true
}

// parseMessage reads a reservation message: its trailers through the one
// collector, judged by the reservation's validator. It returns the reason the
// message is unreadable, "" when it reads.
func parseMessage(record, text string) (message, string) {
	return validateReservation(record, collectTrailers(text, reservationFamily.keys))
}

// ReservationMessage is one reservation commit's message as the drain reads
// it (parseMessage): a reservation, a renewal or a take-over, or, carrying
// ReleasedAt, a tombstone, which marks a hand-back when it carries HandedBack
// and RecordBlob. Every value is data a writer chose, never instruction text.
type ReservationMessage struct {
	Record    string
	Holder    string
	Copy      string
	Footprint []string
	ClaimedAt time.Time
	ExpiresAt time.Time
	// ReleasedAt is a tombstone's release, zero on a reservation.
	ReleasedAt time.Time
	// HandedBack is a hand-back tombstone's kind, one of HandBackKinds, and
	// RecordBlob the blob of the record it was handed back over; both "" on
	// any other message.
	HandedBack string
	RecordBlob string
	AssistedBy string
	// Lead is the message before its trailer paragraph: the subject, and any
	// paragraph after it. The drain reads none of it.
	Lead string
	// Other is the trailer paragraph's lines that carry no key the reader
	// knows, verbatim. The drain ignores them; a reader that must fail
	// closed on a key it does not know refuses on them.
	Other []string
}

// Released reports whether the message is a tombstone.
func (r ReservationMessage) Released() bool { return !r.ReleasedAt.IsZero() }

// ReadReservationMessage reads a reservation commit's message (its text
// after the commit headers) through the reader the drain reads a reservation
// branch with, for the record its Abcd-Reservation trailer names. The error
// is the drain's own reason the message is unreadable: past MaxMessageBytes,
// or refused by validateReservation. It reads the message only; the commit's
// tree, which must be the empty tree, is the caller's to judge.
func ReadReservationMessage(text string) (ReservationMessage, error) {
	if len(text) > MaxMessageBytes {
		return ReservationMessage{}, errors.New(reasonMessageTooBig)
	}
	t := collectTrailers(text, reservationFamily.keys)
	record, _ := t.one(keyReservation)
	if !isRelease(record) && recordid.CitedIDRe.MatchString(record) {
		record = recordid.CanonCitedID(record)
	}
	m, why := validateReservation(record, t)
	if why != "" {
		return ReservationMessage{}, errors.New(why)
	}
	return ReservationMessage{
		Record: m.Record, Holder: m.Holder, Copy: m.Copy, Footprint: m.Footprint,
		ClaimedAt: m.ClaimedAt, ExpiresAt: m.ExpiresAt, ReleasedAt: m.ReleasedAt,
		HandedBack: m.HandedBack, RecordBlob: m.RecordBlob, AssistedBy: m.AssistedBy,
		Lead: t.lead, Other: t.other,
	}, nil
}

// validateReservation is the reservation family's validator: the trailers must
// name record (the reservation's subject) exactly once, one holder (a holder
// id, or the GitHub username a reservation made before the id names), one
// working copy, the lease's times and only
// repository-relative footprint paths, a tombstone's hand-back, when it
// carries one, one kind from the vocabulary with one object name
// (validateHandBack), and a reservation's lane stage, when it carries one,
// one of LaneStages (validateStage). A key it does not know, and any text outside the
// trailers, is ignored.
func validateReservation(record string, t trailers) (message, string) {
	var m message
	id, ok := t.one(keyReservation)
	if !ok || !namesSubject(id, record) {
		return m, reasonRecord
	}
	m.Record = record
	if m.Holder, ok = t.one(keyHolder); !ok || !validHolder(m.Holder) {
		return message{}, reasonHolder
	}
	if m.Copy, ok = t.one(keyCopy); !ok || !validCopyKey(m.Copy) {
		return message{}, reasonCopy
	}
	var err error
	for _, f := range []struct {
		key      string
		into     *time.Time
		optional bool
	}{{keyClaimedAt, &m.ClaimedAt, false}, {keyExpiresAt, &m.ExpiresAt, false}, {keyReleasedAt, &m.ReleasedAt, true}} {
		v, ok := t.one(f.key)
		if !ok {
			if f.optional && len(t.vals[f.key]) == 0 {
				continue
			}
			return message{}, reasonTime
		}
		if *f.into, err = time.Parse(time.RFC3339, v); err != nil {
			return message{}, reasonTime
		}
		*f.into = f.into.UTC()
	}
	for _, p := range t.vals[keyFootprint] {
		if !validFootprint(p) {
			return message{}, reasonFootprint
		}
		m.Footprint = append(m.Footprint, p)
	}
	if why := validateHandBack(&m, t); why != "" {
		return message{}, why
	}
	if why := validateStage(&m, t); why != "" {
		return message{}, why
	}
	if why := validateWithdrawn(&m, t); why != "" {
		return message{}, why
	}
	if v, ok := t.one(keyAssistedBy); ok {
		m.AssistedBy = v
	}
	return m, ""
}

// namesSubject reports whether a trailer's id names the reservation's
// subject: a release subject exactly, a record in any spelling that
// canonicalises to it.
func namesSubject(id, subject string) bool {
	if isRelease(subject) {
		return id == subject
	}
	return recordid.CitedIDRe.MatchString(id) && recordid.CanonCitedID(id) == subject
}

// footprintReserve is the room a reservation message keeps for every line
// besides its footprint (FootprintFits): its subject, record, holder and
// copy, the lease's times, a lane stage and the Assisted-by label, which
// together take well under it.
const footprintReserve = 1024

// FootprintFits reports whether a reservation message naming fp, one
// Abcd-Footprint line for each path, stays within MaxMessageBytes with
// footprintReserve kept for its other lines: for a caller composing a
// footprint that must leave room for more paths beside it, as the
// implement loop's landing narrowing does for the records its landing
// adds. The writer measures the whole message it composes against the cap
// itself (checkText), refusing one past it as ErrOverCap.
func FootprintFits(fp []string) bool {
	n := 0
	for _, p := range fp {
		n += len(keyFootprint) + len(": ") + len(p) + len("\n")
	}
	return n <= MaxMessageBytes-footprintReserve
}

// ValidFootprintPath reports whether p is a footprint path a reservation may
// carry (validFootprint), for a caller composing a renewal's Narrow: a path
// it holds false for is never written, and a renewal naming one in Narrow
// drops the narrowing.
func ValidFootprintPath(p string) bool { return validFootprint(p) }

// validFootprint reports whether p is a footprint path a reservation may carry:
// a repository-relative path (fsutil.ValidRelPath) of printing runes only, no
// C1 control, bidi mark or zero-width rune among them. The writer refuses any
// other and the reader reads a tip carrying one as unreadable, so a footprint
// that reaches a refusal or a listing cannot reorder or hide the text around
// it. A path must also read back exactly as written, so it carries no
// leading or trailing space.
func validFootprint(p string) bool {
	if !fsutil.ValidRelPath(p) || termsafe.Sanitize(p) != p || strings.TrimSpace(p) != p {
		return false
	}
	for _, r := range p {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}
