package autonomy

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// MaxSettledByLen bounds the words a step is settled by, in characters.
const MaxSettledByLen = 200

var (
	// ErrSettleNoStep is a --settle handle that names no open step.
	ErrSettleNoStep = errors.New("autonomy: no open step has that handle")
	// ErrSettleBlank is a settle with no words for what settled the step.
	ErrSettleBlank = errors.New("autonomy: --by names nothing: give a decision or issue id, or a short reason")
	// ErrSettleLong is a --by past MaxSettledByLen.
	ErrSettleLong = errors.New("autonomy: --by is too long")
	// ErrSettleReserved is the settling of a step queued under an act
	// reserved to the person, asked by an agent's session
	// (dcn-2612201925414700).
	ErrSettleReserved = errors.New("autonomy: the step is queued under an act reserved to the person")
)

// Settling is what settled a queued step: who or what the settler names (a
// decision or issue id, or a short reason), the working copy it was settled
// from, and when. A settled step is kept, never deleted, and no longer
// counts as owed to the person.
type Settling struct {
	By   string    `json:"by"`
	From string    `json:"from,omitempty"`
	At   time.Time `json:"at"`
	// Session is the host's session id where the environment set one, and
	// Agent says whether an agent's marker was set when the step was settled:
	// facts the settler's own words (By) cannot contradict.
	Session string `json:"session,omitempty"`
	Agent   bool   `json:"agent,omitempty"`
}

// Caller says who runs a settle: Agent is the variable that says an agent's
// session runs it, "" for a person's own terminal, and Session the host's
// session id where the environment sets one, "" otherwise. NoTerminal says
// standard input and standard output were not both a terminal: a step queued
// under an act class is then refused as to an agent's session, though the
// settling of any other step records no agent.
type Caller struct {
	Agent      string
	Session    string
	NoTerminal bool
}

// Open reports whether the step is still owed to the person.
func (q QueuedStep) Open() bool { return q.Settled == nil }

// SettledLine is the step as `abcd mode back` and bare `abcd mode` list it
// once settled: its class, words and handle, then what settled it, from
// which copy, and when.
func (q QueuedStep) SettledLine() string {
	s := termsafe.CleanProseLine(q.Step, MaxStepLen*4)
	if q.Act != "" {
		s = "[" + clean(q.Act) + "] " + s
	}
	by, from, at, who := "", "", "", ""
	if q.Settled != nil {
		by, from, at, who = clean(q.Settled.By), showCopy(q.Settled.From), showTime(q.Settled.At), q.Settled.Provenance()
	}
	return fmt.Sprintf("%s (handle %s; settled by %s from %s at %s; %s)", s, q.ID(), by, from, at, who)
}

// Provenance says what the settling recorded beside its words: whether an
// agent's marker was set, and the host's session id where there was one.
func (s *Settling) Provenance() string {
	who := "no agent marker"
	if s.Agent {
		who = "agent marker set"
	}
	if id := clean(s.Session); id != "" {
		who += ", session " + id
	}
	return who
}

// OpenSteps are the steps still owed to the person, oldest first.
func (r *Record) OpenSteps() []QueuedStep {
	var out []QueuedStep
	for _, q := range r.Queue {
		if q.Open() {
			out = append(out, q)
		}
	}
	return out
}

// SettledSteps are the steps settled and kept, oldest first.
func (r *Record) SettledSteps() []QueuedStep {
	var out []QueuedStep
	for _, q := range r.Queue {
		if !q.Open() {
			out = append(out, q)
		}
	}
	return out
}

// OpenCount is the number of steps still owed to the person.
func (r *Record) OpenCount() int {
	n := 0
	for _, q := range r.Queue {
		if q.Open() {
			n++
		}
	}
	return n
}

// Settle marks the open step the handle names settled by the given words, from
// the copy from, at now, and keeps it. c.Agent is the variable that says an
// agent's session runs the settle, "" for a person's own terminal: an agent,
// or a caller with no terminal (c.NoTerminal), is refused a step queued under
// an act class (ErrSettleReserved, naming the act), and any caller may settle
// a step with none. A blank or over-long by, a handle
// naming no open step, and the refusal change nothing. The settled step
// leaves the queue's bound for settled.json's (split.go), so a settling
// never needs room in the queue and nothing is let go; one settled.json has
// no room for is refused (ErrSettledFull), the step left open.
func (r *Record) Settle(handle, by, from string, c Caller, now time.Time) (QueuedStep, error) {
	by = strings.Join(strings.Fields(by), " ")
	if by == "" {
		return QueuedStep{}, ErrSettleBlank
	}
	if c := utf8.RuneCountInString(by); c > MaxSettledByLen {
		return QueuedStep{}, fmt.Errorf("%w: %d characters, at most %d", ErrSettleLong, c, MaxSettledByLen)
	}
	i := slices.IndexFunc(r.Queue, func(q QueuedStep) bool { return q.Open() && q.ID() == strings.TrimSpace(handle) })
	if i < 0 {
		return QueuedStep{}, fmt.Errorf("%w: %q (`abcd mode queue` lists the open steps with their handles)", ErrSettleNoStep, clean(handle))
	}
	if q := r.Queue[i]; !q.classKnown() && (c.Agent != "" || c.NoTerminal) {
		return QueuedStep{}, fmt.Errorf("%w (its class is not known: an older abcd queued it, or %s was lost): settling it is the person's, at their own terminal; leave it queued for their return", ErrSettleReserved, ExtrasFile)
	}
	if q := r.Queue[i]; q.Act != "" && c.Agent != "" {
		return QueuedStep{}, fmt.Errorf("%w (%s): settling it is the person's, and an agent's session runs this (%s is set); leave it queued for their return", ErrSettleReserved, q.Act, c.Agent)
	}
	if q := r.Queue[i]; q.Act != "" && c.NoTerminal {
		return QueuedStep{}, fmt.Errorf("%w (%s): settling it is the person's, at their own terminal, and standard input and standard output are not both a terminal, which counts as an agent's session; run it yourself in your own terminal, with neither piped, or leave it queued for their return", ErrSettleReserved, q.Act)
	}
	next := slices.Clone(r.Queue)
	next[i].Handle = next[i].ID()
	next[i].Settled = &Settling{By: validText(by), From: validText(from), At: now.Truncate(time.Second), Session: c.Session, Agent: c.Agent != ""}
	settled := next[i]
	trial := *r
	trial.Queue = next
	// The bound leaves the room Fit leaves the record: the printed marker
	// and a longer stamp are written over this file later.
	if n := trial.settledFileLen(); n > fitBudget {
		return QueuedStep{}, fmt.Errorf("%w: %s would hold %d bytes with this settling, past the %d KiB a settling may fill, so the step stays open and nothing changed; `abcd mode back` prints every step, open and settled, and setting the mode again after it starts %s afresh", ErrSettledFull, SettledFile, n, fitBudget>>10, SettledFile)
	}
	r.Queue = next
	// A step settled since the person's back read the record is not yet
	// printed to them (split.go).
	r.settledPrinted = false
	return settled, nil
}

// ShedSettledLine says how many settled steps a build before settled.json
// let go to keep the queue within its bound, for the places that list
// settled steps.
func (r *Record) ShedSettledLine() string { return ShedSettledWords(r.ShedSettled) }

// ShedSettledWords is the line for n settled steps let go.
func ShedSettledWords(n int) string {
	return fmt.Sprintf("%s, with no act class and no longer owed, were let go to keep the queue within its bound", count(n, "settled step", "settled steps"))
}

// SettleStep is `abcd mode queue --settle <handle> --by <words>` from cwd:
// the open step the handle names, in the record not yet ended or in one an
// agent's session closed that the person has not acknowledged, is marked
// settled under the store's lock, and the record written. c is as in
// Record.Settle. It refuses when no such record stands.
func SettleStep(cwd, handle, by string, c Caller, o Options) (*Record, QueuedStep, error) {
	root, st, err := Resolve(cwd, o)
	if err != nil {
		return nil, QueuedStep{}, err
	}
	now := o.now()
	var settled QueuedStep
	rec, err := st.Update(func(cur *Record) (*Record, error) {
		// A record an agent's session closed is still listed for the person
		// until they acknowledge it, so its steps may still be settled
		// (iss-2612222328489228); the record stays closed and unacknowledged.
		if cur == nil || (cur.Closed != nil && !cur.Unacknowledged()) {
			return nil, fmt.Errorf("%w: no away record stands, so there is no queue to settle a step in", ErrNotAway)
		}
		q, err := cur.Settle(handle, by, root, c, now)
		if errors.Is(err, ErrSettledFull) {
			return nil, fmt.Errorf("%w (%s)", err, st.Display(SettledFile))
		}
		if err != nil {
			return nil, err
		}
		settled = q
		return cur, nil
	})
	return rec, settled, err
}
