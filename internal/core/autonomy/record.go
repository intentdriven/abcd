package autonomy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// SchemaVersion is the record's shape version, written as schema_version.
const SchemaVersion = 1

// MaxWindow is the stale-record cap: a record ends at most seven days after
// it was set, so a forgotten one lapses while a run of several days fits
// (dcn-2610180937181736).
const MaxWindow = 7 * 24 * time.Hour

// MaxStepLen bounds a queued step, in characters, so one step cannot fill the
// record's 64 KiB.
const MaxStepLen = 500

// echoCap bounds how much of an untrusted value a message quotes back.
const echoCap = 64

// noteCap bounds a hand-back's note, in bytes, as stored and as printed.
const noteCap = 500

var (
	// ErrUntilUnreadable is an --until that is neither a clock time nor a
	// timestamp.
	ErrUntilUnreadable = errors.New("autonomy: --until is not a time")
	// ErrUntilPast is an --until already past.
	ErrUntilPast = errors.New("autonomy: --until is already past")
	// ErrUntilBeyondCap is an --until later than seven days on.
	ErrUntilBeyondCap = errors.New("autonomy: --until is past the seven-day cap")
	// ErrStepEmpty is a queued step with no words.
	ErrStepEmpty = errors.New("autonomy: the step is empty")
	// ErrStepTooLong is a queued step past MaxStepLen.
	ErrStepTooLong = errors.New("autonomy: the step is too long")
	// ErrQueueFull is a step the queue has no room for.
	ErrQueueFull = errors.New("autonomy: the queue is full")
)

// Who names a person acting on the record and the working copy they act from
// (its root, as git names it).
type Who struct {
	Name string
	Copy string
}

// Record is the away record. The package comment lists its fields.
type Record struct {
	SchemaVersion int          `json:"schema_version"`
	SetBy         string       `json:"set_by"`
	SetFrom       string       `json:"set_from"`
	Start         time.Time    `json:"start"`
	Until         time.Time    `json:"until"`
	OpenEnded     bool         `json:"open_ended"`
	HoldPushes    bool         `json:"hold_pushes"`
	Queue         []QueuedStep `json:"queue"`
	HandedBack    []HandBack   `json:"handed_back"`
	Stops         []Stop       `json:"stops"`
	Closed        *Closing     `json:"closed,omitempty"`
	// SentinelLaid says the away mode laid its sentinel under abcd's home
	// when it began (sentinel.go); only then does the stop check look for it.
	SentinelLaid bool `json:"sentinel_laid,omitempty"`
	// HomeDirs are the home folder's top-level real directories when the
	// away mode began, each by name and identity, never contents, at most
	// MaxHomeDirs within their byte budget (homewatch.go); the stop check
	// looks for each while the record holds. A record with none (one an
	// older abcd wrote) is never checked. HomeDirsUnwatched counts the real
	// directories not watched: past the cap or the budget, a name not valid
	// UTF-8 or not one plain path element, or an entry that could not be
	// read.
	HomeDirs          []HomeDir `json:"home_dirs,omitempty"`
	HomeDirsUnwatched int       `json:"home_dirs_unwatched,omitempty"`
	// DroppedStops, DroppedHandBacks and DroppedSteps count what was let go
	// to keep the record within MaxFileBytes: the oldest stops (by their
	// counts) and hand-backs as new ones arrive, and, only when a record
	// past its bound is carried or closed, the oldest queued steps.
	DroppedStops     int `json:"dropped_stops,omitempty"`
	DroppedHandBacks int `json:"dropped_handed_back,omitempty"`
	DroppedSteps     int `json:"dropped_queue,omitempty"`
	// ShedSettled counts the settled steps with no act class a build before
	// settled.json let go to keep the queue within its bound. Nothing adds to
	// it now: a settled step moves to settled.json whole (split.go), and the
	// count is printed only for the steps already let go.
	ShedSettled int `json:"shed_settled,omitempty"`
	// CarriedFromAgent is the closing of a record an agent's session closed
	// that the person had not acknowledged when setting the mode again
	// carried it into this one: if this record lapses unclosed, it is shown
	// to the person as that closing until they end it or acknowledge it
	// (AgentClosing; iss-2612222328489228).
	CarriedFromAgent *Closing `json:"carried_from_agent,omitempty"`
	// Notices name what was lost from the record or kept aside beside it
	// (split.go), carried while the record is unread. extras.json holds them.
	Notices []string `json:"notices,omitempty"`
	// side is what the read found of settled.json and extras.json, for the
	// write (split.go).
	side sideFiles
	// settledPrinted is settled.json's printed marker for this record: the
	// person's own back (or acknowledgement) of this build has printed its
	// settled steps (split.go).
	settledPrinted bool
}

// QueuedStep is one step queued for the person's return.
type QueuedStep struct {
	Step string    `json:"step"`
	At   time.Time `json:"at"`
	From string    `json:"from"`
	// Act is the class of act reserved to the person the step was queued
	// under (Acts); "" for a step queued without one.
	Act string `json:"act,omitempty"`
	// Handle names the step for `abcd mode queue --settle`, stable for the
	// step's life; a record written before handles carry none, and ID
	// computes it.
	Handle string `json:"handle,omitempty"`
	// Settled is what settled the step (`abcd mode queue --settle`): kept,
	// never deleted, and no longer owed to the person.
	Settled *Settling `json:"settled,omitempty"`
	// ShownToPerson says the person's own `abcd mode back`, or their
	// acknowledgement, has printed the step and the answers log has its
	// line: it is never logged as handed back again. The line is appended
	// before the write that sets the mark, so a write that fails or never
	// comes leaves the step unmarked, to be logged again, and never marked
	// with no line. That write also closes the record or acknowledges the
	// agent's closing it shows, so a marked step is never carried into a
	// record that takes new steps.
	ShownToPerson bool `json:"shown_to_person,omitempty"`
}

// HandBack is one owed item the stop check handed back to the person, by its
// branch and the head it had then.
type HandBack struct {
	Branch string    `json:"branch"`
	Head   string    `json:"head"`
	At     time.Time `json:"at"`
	// Note says more of the hand-back, bounded and cleaned; set only for an
	// item that replaced the forge's conflict.
	Note string `json:"note,omitempty"`
}

// StopKind is why a recorded stop happened.
type StopKind string

const (
	// StopWorkOwed is a stop with work owed.
	StopWorkOwed StopKind = "work-owed"
	// StopNoNextLook is a stop with nothing owed and no next look scheduled.
	StopNoNextLook StopKind = "no-next-look"
	// StopAPIError is a turn the host ended on an API error.
	StopAPIError StopKind = "api-error"
	// StopCheckIncomplete is a stop allowed because the check's time budget
	// ran out before it had read the owed work; Detail says what was not
	// read.
	StopCheckIncomplete StopKind = "check-incomplete"
	// StopAlarm is a stop let go while the home-folder alarm stands on a
	// record that holds (JudgeAlarm).
	StopAlarm StopKind = "home-folder-alarm"
)

// Stop is one recorded stop. Count, First and Last are kept by AddStop: a stop
// identical to the last one recorded adds to that entry instead of a new one.
type Stop struct {
	Kind StopKind `json:"kind"`
	// ErrorType is the host's error type for StopAPIError (rate_limit, …).
	ErrorType string `json:"error_type,omitempty"`
	// Detail is the next item at the stop, in plain words.
	Detail string `json:"detail,omitempty"`
	// PossiblyForcedByCap marks a stop at the host's continuation cap.
	PossiblyForcedByCap bool      `json:"possibly_forced_by_cap,omitempty"`
	Count               int       `json:"count"`
	First               time.Time `json:"first"`
	Last                time.Time `json:"last"`
}

// Closing is who ended the record by word, from which copy, and when.
type Closing struct {
	By   string    `json:"by"`
	From string    `json:"from"`
	At   time.Time `json:"at"`
	// Session is the host's session id where the environment set one, and
	// Agent says whether an agent's marker was set when the record was
	// closed, as a Settling records them (iss-2612222328489228).
	Session string `json:"session,omitempty"`
	Agent   bool   `json:"agent,omitempty"`
	// MarkLost says extras.json, which holds Agent, is gone, unreadable or
	// names another record,
	// so who closed the record is not known: it stays in front of the person
	// as an agent's close does.
	MarkLost bool `json:"mark_lost,omitempty"`
	// Acknowledged is the person's word, at their own terminal, that they
	// have read a record an agent's session closed; nil until then.
	Acknowledged *Acknowledging `json:"acknowledged,omitempty"`
	// HomeDirsMissing are the watched home-folder directories missing when
	// the record was closed, as the alarm showed each, at most eight
	// (shownHomeDirs); HomeDirsMissingMore counts the rest
	// (iss-2612201912320408). A view of a record an agent's session closed
	// shows them beside a fresh read, until the person acknowledges it.
	HomeDirsMissing     []string `json:"home_dirs_missing,omitempty"`
	HomeDirsMissingMore int      `json:"home_dirs_missing_more,omitempty"`
}

// Acknowledging is who acknowledged a record an agent's session closed,
// from which copy, and when (`abcd mode back --ack`).
type Acknowledging struct {
	By   string    `json:"by"`
	From string    `json:"from"`
	At   time.Time `json:"at"`
}

// Provenance says what the closing recorded beside its words: whether an
// agent's marker was set, and the host's session id where there was one.
func (c *Closing) Provenance() string {
	if c.MarkLost {
		return "whether an agent's session closed it is not known"
	}
	return (&Settling{Agent: c.Agent, Session: c.Session}).Provenance()
}

// Unacknowledged reports whether the record is one an agent's session
// closed, or may have (MarkLost), and the person has not yet acknowledged:
// what it held is still shown to the person and carried by setting the mode
// again.
func (r *Record) Unacknowledged() bool {
	return r != nil && r.Closed != nil && (r.Closed.Agent || r.Closed.MarkLost) && r.Closed.Acknowledged == nil
}

// carriedUnread reports whether the record carries an agent's closing the
// person has not acknowledged.
func (r *Record) carriedUnread() bool {
	return r != nil && r.CarriedFromAgent != nil && r.CarriedFromAgent.Acknowledged == nil
}

// carriedWords says that an agent's session had ended the mode before it was
// set again over what it closed.
func carriedWords(c *Closing) string {
	return c.endedWords() + ", and you have not acknowledged it; the mode was set again over what it closed"
}

// endedWords says who ended the away mode, as far as that is known, and when.
func (c *Closing) endedWords() string {
	if c.MarkLost {
		return "who ended the away mode at " + showTime(c.At) + " is not known"
	}
	return fmt.Sprintf("an agent's session (%s) ended the away mode at %s", c.Provenance(), showTime(c.At))
}

// The two notes a set writes open with setOpening and are told apart by
// windowNote and holdNote; a window's ends with the end it first ran to.
const (
	setOpening  = "setting the mode at"
	windowNote  = "asked for the window to end at"
	holdNote    = "asked to drop the hold on pushes"
	earlierThan = ", earlier than the "
	ranTo       = " it was to run to"
)

// noticeLatest is notice in place of an earlier set's note holding mark.
func (r *Record) noticeLatest(mark, line string) {
	r.Notices = slices.DeleteFunc(slices.Clone(r.Notices), func(n string) bool {
		return strings.HasPrefix(n, setOpening) && strings.Contains(n, mark)
	})
	r.notice(line)
}

// AgentClosing is the agent's closing the record shows the person at now,
// nil when there is none: its own closing while unacknowledged, or, once a
// record carried from such a closing has lapsed unclosed, the closing it
// carries, until the person ends it or acknowledges it.
func (r *Record) AgentClosing(now time.Time) *Closing {
	switch {
	case r.Unacknowledged():
		return r.Closed
	case r.Lapsed(now) && r.carriedUnread():
		return r.CarriedFromAgent
	}
	return nil
}

// markShown marks the open steps not yet shown to the person as shown, and
// returns them, oldest first: the steps the person sees for the first time.
// Its callers mark only in a write that closes the record, or acknowledges
// the agent's closing it shows, and fit it (Fit) before that write: the
// marks never reach a queue a step is added to, whose bound (queueBudget)
// therefore never counts them.
func (r *Record) markShown() []QueuedStep {
	var out []QueuedStep
	for i := range r.Queue {
		if r.Queue[i].Open() && !r.Queue[i].ShownToPerson {
			r.Queue[i].ShownToPerson = true
			out = append(out, r.Queue[i])
		}
	}
	return out
}

// Watched reports whether the stop check reads the home folder for rec at
// now: while it holds, and while it shows the person an agent's closing
// they have not acknowledged (AgentClosing), so a delete after an agent's
// session ended the mode is still told (iss-2612201912320408). A record that
// ended by its time unclosed, with no agent's close unread, is not watched:
// nobody ended the mode early and the person may be back and moving folders,
// so the views and the prompt hook's lapsed line tell them what is missing
// (Store.ShownHomeDirsAlarm).
func (r *Record) Watched(now time.Time) bool {
	return r.Holds(now) || r.AgentClosing(now) != nil
}

// unreadByPerson reports whether what the record holds is still unread by
// the person: a record not closed, or one an agent's session closed that
// the person has not acknowledged (Unacknowledged). begin carries such a
// record's queue, hand-backs and stops, and SetAway its watch of the home
// folder (homewatch.go), all on this one test, so they move together.
func (r *Record) unreadByPerson() bool {
	return r != nil && (r.Closed == nil || r.Unacknowledged())
}

// begin is the record `abcd mode autonomous` writes at now: until zero is
// open-ended (seven days at most), and otherwise must be after now and no
// later than seven days on. prev is the record already stored, or nil: an
// unclosed one's queue, hand-backs and stops are still unread, and so are
// those of a record an agent's session closed that the person has not
// acknowledged, so they are carried into the new record rather than dropped.
func begin(prev *Record, who Who, now, until time.Time, holdPushes bool) (*Record, error) {
	now = now.Truncate(time.Second)
	r := &Record{
		SchemaVersion: SchemaVersion,
		SetBy:         who.Name,
		SetFrom:       who.Copy,
		Start:         now,
		HoldPushes:    holdPushes,
	}
	switch {
	case until.IsZero():
		r.OpenEnded = true
		r.Until = now.Add(MaxWindow)
	case !until.After(now):
		return nil, fmt.Errorf("%w: %s", ErrUntilPast, showTime(until))
	case until.After(now.Add(MaxWindow)):
		return nil, fmt.Errorf("%w: %s is later than seven days from now (%s)", ErrUntilBeyondCap, showTime(until), showTime(now.Add(MaxWindow)))
	default:
		r.Until = until
	}
	if prev.unreadByPerson() {
		// The agent's closing travels with what it closed, so a record that
		// lapses unread still shows it (AgentClosing).
		switch {
		case prev.Unacknowledged():
			c := *prev.Closed
			r.CarriedFromAgent = &c
		case prev.carriedUnread():
			c := *prev.CarriedFromAgent
			r.CarriedFromAgent = &c
		}
		r.Queue = append(r.Queue, prev.Queue...)
		r.HandedBack = append(r.HandedBack, prev.HandedBack...)
		r.Stops = append(r.Stops, prev.Stops...)
		r.DroppedStops, r.DroppedHandBacks, r.DroppedSteps, r.ShedSettled = prev.DroppedStops, prev.DroppedHandBacks, prev.DroppedSteps, prev.ShedSettled
	}
	// What the record read says was lost is carried while it is unread, and
	// what this read found goes with it in any case: no write holds it yet.
	if prev.unreadByPerson() {
		r.Notices = append(r.Notices, prev.Notices...)
	} else if prev != nil {
		r.Notices = append(r.Notices, prev.side.fresh...)
	}
	// Each words what was asked, which holds even where this write is cut
	// short.
	if prev.unreadByPerson() {
		if r.Until.Before(prev.Until) {
			// A window shortened before, and not lengthened since, keeps the
			// end it first ran to. Only the note this cut continues is
			// replaced: after the window was lengthened, the earlier cut's
			// note says what this one does not.
			first := showTime(prev.Until)
			continued := -1
			for i, n := range r.Notices {
				if _, was, ok := strings.Cut(n, windowNote+" "+first+earlierThan); ok && strings.HasPrefix(n, setOpening) {
					first, continued = strings.TrimSuffix(was, ranTo), i
				}
			}
			if continued >= 0 {
				r.Notices = slices.Delete(slices.Clone(r.Notices), continued, continued+1)
			}
			// Of the earlier window notes the first alone stays beside this
			// one, so however often the window moves they push no other
			// note out.
			kept := false
			r.Notices = slices.DeleteFunc(slices.Clone(r.Notices), func(n string) bool {
				if !strings.HasPrefix(n, setOpening) || !strings.Contains(n, windowNote) {
					return false
				}
				drop := kept
				kept = true
				return drop
			})
			r.notice(fmt.Sprintf("%s %s %s %s%s%s%s", setOpening, showTime(now), windowNote, showTime(r.Until), earlierThan, first, ranTo))
		}
		if prev.HoldPushes && !holdPushes {
			r.noticeLatest(holdNote, fmt.Sprintf("%s %s %s the record before had", setOpening, showTime(now), holdNote))
		}
	}
	if prev != nil && !prev.unreadByPerson() && !prev.settledPrinted {
		// A record read by the person whose settled steps no back of this
		// build printed (one an older build's back closed, which never reads
		// settled.json) still owes the person those: they are carried.
		r.Queue = append(r.Queue, prev.SettledSteps()...)
	}
	if prev != nil {
		// What the read found of the side files goes with the write that
		// replaces them (split.go).
		r.side = prev.side
	}
	r.Fit()
	return r, nil
}

// The parts' bounds keep a record within MaxFileBytes in use, each in its
// JSON form: the queue refuses a step past queueBudget, and the stops and
// hand-backs let their oldest go past theirs. The rest of the record (who,
// from where, when) is a few hundred bytes.
const (
	queueBudget    = 24 << 10
	stopsBudget    = 24 << 10
	handBackBudget = 8 << 10
	// fitBudget is what Fit leaves a record, under MaxFileBytes with room
	// for the closing Back adds and the newline the store writes.
	fitBudget = MaxFileBytes - 1<<10
)

// shortHash is eight hex characters of the SHA-256 of s.
func shortHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:4])
}

// handleRe is a handle as abcd writes one (shortHash).
var handleRe = regexp.MustCompile(`^[0-9a-f]{8}$`)

// ID is the step's handle: the one stored, or, for a step queued before
// handles, the one its words, time and copy give. A stored one that is not a
// handle abcd writes is not one, so nothing but hex reaches a printed line.
func (q QueuedStep) ID() string {
	if handleRe.MatchString(q.Handle) {
		return q.Handle
	}
	return q.key()
}

// classKnown reports whether the step's act class is one abcd can read: this
// build gives every step it queues a handle, so a step with neither a handle
// nor a class was queued by an older abcd, or lost both with extras.json.
func (q QueuedStep) classKnown() bool { return q.Handle != "" || q.Act != "" }

// validText is s as JSON gives it back: a byte that is not UTF-8 would be
// written as the replacement character, and the key that pairs a step with
// its extras is made from what is written.
func validText(s string) string { return strings.ToValidUTF8(s, "\uFFFD") }

func jsonLen(v any) int {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return 0
	}
	return len(raw)
}

// oldestStop is the index of the stop seen least recently.
func (r *Record) oldestStop() int {
	o := 0
	for i, s := range r.Stops {
		if s.Last.Before(r.Stops[o].Last) {
			o = i
		}
	}
	return o
}

func (r *Record) dropStop(i int) {
	r.DroppedStops += max(r.Stops[i].Count, 1)
	r.Stops = append(r.Stops[:i:i], r.Stops[i+1:]...)
}

// Fit lets go of what a record past its bound cannot hold, oldest first and
// counted: stops, then hand-backs, then open steps. A record within its
// bound is unchanged. The bound counts everything but the settled steps,
// which settled.json keeps under its own bound and Fit never lets go
// (split.go). begin fits what it carries and Back what it closes, so neither
// ever fails on size; Back prints every line before it fits.
func (r *Record) Fit() {
	for jsonLen(r.withoutSettled()) > fitBudget {
		switch {
		case len(r.Stops) > 0:
			r.dropStop(r.oldestStop())
		case len(r.HandedBack) > 0:
			r.HandedBack = r.HandedBack[1:]
			r.DroppedHandBacks++
		case slices.ContainsFunc(r.Queue, QueuedStep.Open):
			i := slices.IndexFunc(r.Queue, QueuedStep.Open)
			r.Queue = append(r.Queue[:i:i], r.Queue[i+1:]...)
			r.DroppedSteps++
		default:
			return
		}
	}
}

// Ends is when the record ends: its stored end, but never later than seven
// days after its start, whatever is stored.
func (r *Record) Ends() time.Time {
	limit := r.Start.Add(MaxWindow)
	if r.Until.IsZero() || r.Until.After(limit) {
		return limit
	}
	return r.Until
}

// Holds reports whether the person is away at now: a record, not closed, and
// now before its end. No record is not away.
func (r *Record) Holds(now time.Time) bool {
	return r != nil && r.Closed == nil && now.Before(r.Ends())
}

// Lapsed reports whether the record's end has passed while it is still
// unclosed: what is in it has not been read by `abcd mode back`.
func (r *Record) Lapsed(now time.Time) bool {
	return r != nil && r.Closed == nil && !now.Before(r.Ends())
}

// Close ends the record by word: who ended it, from which copy, and when,
// and, from c, the host's session id and whether an agent's session ended
// it (c.Agent is the marker's name, "" for a person's own terminal).
func (r *Record) Close(who Who, c Caller, now time.Time) {
	r.Closed = &Closing{By: who.Name, From: who.Copy, At: now.Truncate(time.Second), Session: c.Session, Agent: c.Agent != ""}
}

// AddStep queues a step for the person. Its whitespace is folded to single
// spaces, so it is one line; an empty step, or one past MaxStepLen
// characters, is refused and nothing is kept.
func (r *Record) AddStep(step, from string, now time.Time) error {
	return r.AddStepAct(step, from, "", now)
}

// AddStepAct is AddStep for a step queued under an act class. The queue's
// bound counts the open steps whole (class, handle and all), the new one
// included; settled steps are kept in settled.json under its own bound, not
// this one (split.go). A queue at its bound refuses the new step, naming the
// budget, and nothing is let go.
func (r *Record) AddStepAct(step, from, act string, now time.Time) error {
	step = strings.Join(strings.Fields(validText(step)), " ")
	from = validText(from)
	if step == "" {
		return ErrStepEmpty
	}
	if n := utf8.RuneCountInString(step); n > MaxStepLen {
		return fmt.Errorf("%w: %d characters, at most %d", ErrStepTooLong, n, MaxStepLen)
	}
	n := QueuedStep{Step: step, At: now.Truncate(time.Second), From: from, Act: act}
	h := n.ID()
	for slices.ContainsFunc(r.Queue, func(q QueuedStep) bool { return q.ID() == h }) {
		h = shortHash(h + "+")
	}
	n.Handle = h
	if open := r.OpenSteps(); jsonLen(append(open, n)) > queueBudget {
		return fmt.Errorf("%w: the queue's %d KiB budget is reached by %d open steps; nothing is dropped, and `abcd mode back` prints them; settling a step (`abcd mode queue --settle`) moves it out of the queue; steps carried from a record an agent's session closed stay queued, and what empties a carried queue is the person's own `abcd mode back` at their own terminal, or, once the mode no longer holds, their `abcd mode back --ack` there", ErrQueueFull, queueBudget>>10, len(open))
	}
	r.Queue = append(r.Queue[:len(r.Queue):len(r.Queue)], n)
	return nil
}

// AddStop records a stop at now. A stop identical to one already recorded,
// anywhere in the list (same kind, error type, detail, which names the item,
// and cap label), adds to that entry's count and last time instead, so two
// copies blocked on different items, alternating, keep two entries. Past
// stopsBudget the stop seen least recently goes, counted in DroppedStops.
func (r *Record) AddStop(s Stop, now time.Time) {
	now = now.Truncate(time.Second)
	for i := range r.Stops {
		if sameStop(r.Stops[i], s) {
			r.Stops[i].Count++
			r.Stops[i].Last = now
			return
		}
	}
	s.Count, s.First, s.Last = 1, now, now
	r.Stops = append(r.Stops, s)
	for len(r.Stops) > 1 && jsonLen(r.Stops) > stopsBudget {
		r.dropStop(r.oldestStop())
	}
}

func sameStop(a, b Stop) bool {
	return a.Kind == b.Kind && a.ErrorType == b.ErrorType && a.Detail == b.Detail && a.PossiblyForcedByCap == b.PossiblyForcedByCap
}

// AddHandBack records an item handed back, once per branch and head; it
// reports whether this call added it.
func (r *Record) AddHandBack(branch, head, note string, now time.Time) bool {
	branch, head = validText(branch), validText(head)
	for _, h := range r.HandedBack {
		if h.Branch == branch && h.Head == head {
			return false
		}
	}
	r.HandedBack = append(r.HandedBack, HandBack{Branch: branch, Head: head, At: now.Truncate(time.Second), Note: termsafe.CleanProseLine(note, noteCap)})
	for len(r.HandedBack) > 1 && jsonLen(r.HandedBack) > handBackBudget {
		r.HandedBack = r.HandedBack[1:]
		r.DroppedHandBacks++
	}
	return true
}

// Terms are the record's plain statement, one line each: until when, set by
// whom and from which copy; that pushes wait, when the person said so; that
// the mode grants no rights, the person's standing instruction deciding; and
// how it ends.
func (r *Record) Terms() []string {
	until := "until " + showTime(r.Ends())
	if r.OpenEnded {
		until += " (open-ended, seven days at most)"
	}
	lines := []string{fmt.Sprintf("Away %s, set by %s from %s.", until, showWho(r.SetBy), showCopy(r.SetFrom))}
	if r.HoldPushes {
		lines = append(lines, "The person said pushes wait for their return (--hold-pushes): finish the local work, then queue the push with `abcd mode queue 'push <branch>' --act held-push`.")
	}
	lines = append(lines,
		"The away mode grants no rights: the person's own standing instruction decides what is committed, pushed, and opened or merged as a pull request.",
		"It ends at its time or with `abcd mode back`, run only on the person's word.")
	return lines
}

// Lines are what `abcd mode back` prints: one plain line per queued step, per
// handed-back item and per recorded stop, the cap label and count included.
func (r *Record) Lines() []string {
	var lines []string
	for _, q := range r.OpenSteps() {
		lines = append(lines, "queued: "+termsafe.CleanProseLine(q.Step, MaxStepLen*4))
	}
	lines = append(lines, r.SettledLines()...)
	return append(lines, r.RecordedLines()...)
}

// SettledLines are the settled steps under their heading, none for none.
func (r *Record) SettledLines() []string {
	var lines []string
	if settled := r.SettledSteps(); len(settled) > 0 {
		lines = append(lines, "settled steps (kept, no longer owed):")
		for _, q := range settled {
			lines = append(lines, "settled: "+q.SettledLine())
		}
	}
	return lines
}

// RecordedLines are the lines of Lines past the queued and settled steps:
// each item handed back, each recorded stop, what was let go to keep the
// record within its bound, and what was lost or kept aside (Notices), for a
// listing that shows the steps its own way.
func (r *Record) RecordedLines() []string {
	var lines []string
	for _, h := range r.HandedBack {
		lines = append(lines, fmt.Sprintf("handed back: %s at %s", BranchWord(h.Branch, echoCap*2), shortHead(h.Head)))
		if h.Note != "" {
			lines = append(lines, "  "+termsafe.CleanProseLine(h.Note, noteCap))
		}
	}
	for _, s := range r.Stops {
		lines = append(lines, stopLine(s))
	}
	const kept = "were let go to keep the record within 64 KiB"
	if r.DroppedSteps > 0 {
		lines = append(lines, fmt.Sprintf("%s %s", count(r.DroppedSteps, "earlier queued step", "earlier queued steps"), kept))
	}
	if r.ShedSettled > 0 {
		lines = append(lines, r.ShedSettledLine())
	}
	if r.DroppedHandBacks > 0 {
		lines = append(lines, fmt.Sprintf("%s %s", count(r.DroppedHandBacks, "earlier item handed back", "earlier items handed back"), kept))
	}
	if r.DroppedStops > 0 {
		lines = append(lines, fmt.Sprintf("%s %s", count(r.DroppedStops, "earlier stop", "earlier stops"), kept))
	}
	for _, n := range r.Notices {
		lines = append(lines, "note: "+noticeWords(n))
	}
	return lines
}

func stopLine(s Stop) string {
	var b strings.Builder
	switch s.Kind {
	case StopWorkOwed:
		b.WriteString("stopped with work owed")
	case StopNoNextLook:
		b.WriteString("stopped with no next look")
	case StopCheckIncomplete:
		b.WriteString("allowed to stop, the check out of time")
	case StopAlarm:
		b.WriteString("stopped under the home-folder alarm")
	case StopAPIError:
		b.WriteString("stopped on an API error")
		if s.ErrorType != "" {
			b.WriteString(" (" + clean(s.ErrorType) + ")")
		}
	default:
		b.WriteString("stopped (" + clean(string(s.Kind)) + ")")
	}
	if s.PossiblyForcedByCap {
		b.WriteString(", possibly forced by the cap")
	}
	if s.Detail != "" {
		b.WriteString(": " + termsafe.CleanProseLine(s.Detail, 256))
	}
	if s.Count > 1 {
		fmt.Fprintf(&b, " (%d times, first %s, last %s)", s.Count, showTime(s.First), showTime(s.Last))
	} else {
		b.WriteString(" (" + showTime(s.Last) + ")")
	}
	return b.String()
}

func clean(s string) string { return termsafe.CleanProseLine(s, echoCap*2) }

// noticeWords is a stored notice as it is printed.
func noticeWords(n string) string { return termsafe.CleanProseLine(n, noteCap) }

func shortHead(h string) string {
	if len(h) > 12 {
		h = h[:12]
	}
	return clean(h)
}

// showTime renders a time for the person, in the machine's local time.
func showTime(t time.Time) string { return t.Local().Format("2006-01-02 15:04 MST") }

func showWho(name string) string {
	if strings.TrimSpace(name) == "" {
		return "someone git does not name"
	}
	return clean(name)
}

func showCopy(p string) string {
	if p == "" {
		return "an unnamed working copy"
	}
	return clean(fsutil.DisplayPath(p))
}

// clockRe is a clock time, H:MM or HH:MM.
var clockRe = regexp.MustCompile(`^(\d{1,2}):(\d{2})$`)

// localLayouts are the timestamp forms read in now's location; RFC 3339,
// which names its own offset, is tried first.
var localLayouts = []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02 15:04"}

// parseUntil reads --until against now, in now's location (the machine's
// local time at the front door): a clock time is its next occurrence after
// now; a timestamp is RFC 3339 or a date and time read in local time. One
// that is neither is ErrUntilUnreadable, and one not after now ErrUntilPast.
func parseUntil(s string, now time.Time) (time.Time, error) {
	raw := s
	s = strings.TrimSpace(s)
	loc := now.Location()
	if m := clockRe.FindStringSubmatch(s); m != nil {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		if h > 23 || mi > 59 {
			return time.Time{}, unreadable(raw)
		}
		y, mo, d := now.Date()
		t := time.Date(y, mo, d, h, mi, 0, 0, loc)
		if !t.After(now) {
			t = time.Date(y, mo, d+1, h, mi, 0, 0, loc)
		}
		return t, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		for _, layout := range localLayouts {
			if t, err = time.ParseInLocation(layout, s, loc); err == nil {
				break
			}
		}
	}
	if err != nil {
		return time.Time{}, unreadable(raw)
	}
	if !t.After(now) {
		return time.Time{}, fmt.Errorf("%w: %s", ErrUntilPast, showTime(t))
	}
	return t, nil
}

func unreadable(raw string) error {
	return fmt.Errorf("%w: %q is neither a clock time (09:00) nor a timestamp (2026-10-19T09:00, or RFC 3339)",
		ErrUntilUnreadable, termsafe.CleanProseLine(raw, echoCap))
}
