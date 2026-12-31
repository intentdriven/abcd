package loop

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// connected_review.go gives one reviewer's place of a build to the person's
// connected model (itd-2612241131523235, spc-2612281014127771 step 1). What a
// request costs is set aside before it leaves (connected_money.go).
//
// The validate stage marks the place as that reviewer falls due, with the run's
// ordinary class walk and writer check behind it, and hands it to nobody: no
// await stands for it, so no host, runner or collection sees it. connectedPass
// then sends it, once. From the mark on, only that call fills the place: a
// return handed in for it is refused, and a file standing at its path is set
// aside unread. The reply is written to disk as it arrives, before any lock is
// asked for, the spending ledger's and the run's, and then recorded with its
// digest under the run's lock, so neither a busy lock nor a stopped step loses
// it: a later step files it and asks nothing again.
//
// Only what the sending call wrote is taken. That call makes a key pair for its
// one request: the public half is in the run state, written under the lock
// before anything leaves, the private half is in no file, and the reply on disk
// is signed with it. A file put there by anything else is not signed so, and is
// not taken for the model's answer.

// The statuses of a connected review's place.
const (
	// ConnectedWaiting: nothing was sent and nothing charged; every ordinary
	// step tries again.
	ConnectedWaiting = "waiting"
	// ConnectedSent: the request is on its way, or a step stopped with it out.
	ConnectedSent = "sent"
	// ConnectedHeld: it will not move on its own: a request went out, or a try
	// was charged, and brought back no usable review, or the cause lies in the
	// change itself (connected_held.go).
	ConnectedHeld = "held"
	// ConnectedFiled: the verdict is recorded.
	ConnectedFiled = "filed"
	// ConnectedHost: the place is given back to the host's reviewer.
	ConnectedHost = "host"
)

var connectedStatuses = []string{ConnectedWaiting, ConnectedSent, ConnectedHeld, ConnectedFiled, ConnectedHost}

// ConnectedPlace marks a validator's place as the connected model's and keeps
// what came of its request.
type ConnectedPlace struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Status   string `json:"status"`
	Why      string `json:"why,omitempty"`
	// SentAt is when the request was marked as on its way. A held place keeps it
	// where that request went out or the try was charged (connected_held.go).
	SentAt *time.Time `json:"sent_at,omitempty"`
	// StaleAt is when a sent codex place with no answer goes to the host, fixed
	// by the time limit its launch was started with (codexStaleAt).
	StaleAt *time.Time `json:"stale_at,omitempty"`
	// ReplyKey is the public half of the key the sending call signs the reply
	// with, in hex.
	ReplyKey string `json:"reply_key,omitempty"`
	// Reply is where the model's reply is kept, and ReplySHA256 the digest of
	// what abcd wrote there.
	Reply       string `json:"reply,omitempty"`
	ReplySHA256 string `json:"reply_sha256,omitempty"`
	// Kept is where an answer that was no review is kept.
	Kept string `json:"kept,omitempty"`
	// Codex marks the place as Codex's (codex_place.go): abcd's own launch of
	// codex fills it, not a provider call, and Provider is "codex".
	Codex bool `json:"codex,omitempty"`
	// NotBefore is when codex is started on a waiting place again, after a
	// used-up allowance or a failed sign-in.
	NotBefore *time.Time `json:"not_before,omitempty"`
	// Profile is the codex profile the place was last started on: the one a
	// wait is for. WaitingSince is when the place's wait began, kept across the
	// tries that end it the same way.
	Profile      string     `json:"profile,omitempty"`
	WaitingSince *time.Time `json:"waiting_since,omitempty"`
}

// ConnectedResult is what a step says of a connected review.
type ConnectedResult struct {
	Role     string `json:"role"`
	Reviewer int    `json:"reviewer"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Status   string `json:"status"`
	Why      string `json:"why,omitempty"`
	Verdict  string `json:"verdict,omitempty"`
	// Codex says the review is Codex's (codex_place.go).
	Codex bool `json:"codex,omitempty"`
	// WaitingUntil is when to look again at a waiting place, never further off
	// than heldLookAgain: the place's own not_before may be days on.
	WaitingUntil *time.Time `json:"waiting_until,omitempty"`
}

// ConnectedRoute is what a connected review is sent with.
type ConnectedRoute struct {
	// Roots are where the provider blocks and the key are read.
	Roots layered.Roots
	// AgentPrompt is the reviewer's agent definition.
	AgentPrompt func(role string) (string, error)
	// Runners is the step's runner configuration, which says which roles a
	// runner runs; nil leaves every role with the host.
	Runners *runner.Config
	// Setting reads the connected review setting again as the request is about
	// to go out, nil where there is none; nil here reads it from Roots.
	Setting func() (*oracle.Connected, error)
	// Again names the lane whose held review this call asks the model once
	// more (`implement step --ask-again`), "" for an ordinary step. A drive
	// sends no connected review, so it names none.
	Again string
	// Codex makes the Codex reviewer a Codex place is sent to; nil is the one
	// on this computer.
	Codex func(*runner.Config) *runner.CodexCLI
}

const (
	// connectedResolutions names the section of the material that holds what
	// the implementer says it resolved.
	connectedResolutions = "what the landing will record as resolved"
	// connectedRouteName names the connected call on a validator's route.
	connectedRouteName = "connected"
	// connectedOutputLimit is the output a review asks for, less where the
	// model's largest listed output is less.
	connectedOutputLimit = 65536
	// connectedSentStale is past the longest one call lasts: a request marked as
	// out for longer has no answer coming.
	connectedSentStale = connectedLongest + 5*time.Minute
	// connectedWhyBytes bounds the reason kept in the state and the record.
	connectedWhyBytes = 600
	// connectedReplyBytes bounds the kept reply: an answer over what a return
	// may hold is held, and JSON escapes it at most sixfold.
	connectedReplyBytes = 8 * 1024 * 1024
)

// connectedLockPatience is how long a connected place's write goes on asking
// for a run lock another invocation holds: a lock is held over a push or a
// renewal at origin, far past one lock wait, and a request is paid for once. It
// is a variable so a test can see the patience run out.
var connectedLockPatience = 5 * time.Minute

// connectedAfterSetAside stands between the setting aside of a request's cost
// and the marking of its place, connectedAfterCall between the call's return and
// the keeping of its reply, connectedBeforeSettle between the keeping of the
// reply and the settling of its cost, connectedAfterKeep between the recording of
// the reply and the judging, connectedAfterLeaving between the marking of the
// sum as released and the request, and connectedBeforeRetire between a request
// being read as out past its time and the place being written; a test stops a
// step there.
var (
	connectedAfterSetAside = func() {}
	connectedAfterLeaving  = func() {}
	connectedAfterCall     = func() {}
	connectedBeforeSettle  = func() {}
	connectedAfterKeep     = func() {}
	connectedBeforeRetire  = func() {}
)

// connectedSettings is what a review's request asks of the call beside its text:
// the output limit. A test adds a setting the adapter cannot send.
var connectedSettings = func(limit int64) oracle.Settings {
	return oracle.Settings{"max_tokens": json.RawMessage(strconv.FormatInt(limit, 10))}
}

// connectedReply is a reply as it is kept, without the key.
type connectedReply struct {
	Answer     string        `json:"answer"`
	Reported   string        `json:"model_reported"`
	Unfinished string        `json:"unfinished,omitempty"`
	Usage      *oracle.Usage `json:"usage,omitempty"`
	Redacted   int           `json:"redacted"`
	// MaskedIn names where the spans were masked, InPart the files sent in part.
	MaskedIn string   `json:"masked_in,omitempty"`
	InPart   []string `json:"in_part,omitempty"`
	Base     string   `json:"base"`
	Head     string   `json:"head"`
	// Charge is what the record says of the call's cost, as it was settled;
	// Applied the list and cap it was sent under, for a provider elsewhere.
	Charge  string `json:"charge,omitempty"`
	Applied string `json:"applied,omitempty"`
}

// connectedModels reports whether the validator's place is the connected
// model's, so that only its call fills it.
func (v ValidatorRun) connectedModels() bool {
	return v.Connected != nil && v.Connected.Status != ConnectedHost
}

// connectedHasOther reports whether the model already has another place of
// validator i's role in the round: one sent, filed or held. It takes one place
// of a role and never both, so a setting changed to name the other gives that
// one to the host. A place of codex's is not the model's.
func connectedHasOther(vs []ValidatorRun, i int) bool {
	for j, v := range vs {
		if j != i && v.Role == vs[i].Role && v.connectedModels() && !v.Connected.Codex && v.Connected.Status != ConnectedWaiting {
			return true
		}
	}
	return false
}

// connectedNames reports whether the setting names validator i of a round's
// vs. why says why it cannot be told: the setting names a place the run does
// not run, or does not say which of two.
func connectedNames(s *oracle.Connected, vs []ValidatorRun, i int) (named bool, why string) {
	if s == nil {
		return false, ""
	}
	role := connectedRole(s)
	if vs[i].Role != role {
		return false, ""
	}
	n := 0
	for _, v := range vs {
		if v.Role == role {
			n++
		}
	}
	switch {
	case n == 1 && s.Place == oracle.ConnectedSecond:
		return false, fmt.Sprintf("%s names the second %s, and this run runs one", oracle.ConnectedKey, role)
	case n == 1:
		return true, ""
	case s.Place == "":
		return false, fmt.Sprintf("this run runs %d %ss and %s names no place", n, role, oracle.ConnectedKey)
	case s.Place == oracle.ConnectedFirst:
		return vs[i].Reviewer == 0, ""
	}
	return vs[i].Reviewer == 1, ""
}

// takeConnectedPlace marks v as the connected model's: the lane stays at
// validate and no agent is handed the place.
func takeConnectedPlace(s *oracle.Connected, lane Lane, r ValidationRound, v *ValidatorRun) Outcome {
	v.Connected = &ConnectedPlace{Provider: s.Provider, Model: s.Model, Status: ConnectedWaiting}
	who := v.Role
	if v.Class != "" {
		who = fmt.Sprintf("%s (reviewer %d)", v.Role, v.Reviewer)
	}
	return Outcome{Stay: true, Note: fmt.Sprintf("round %d: the %s's place for %s's head %s is the connected model's (%s, %s)",
		r.Round, who, lane.ID, shortSHA(r.HeadSHA), s.Provider, s.Model)}
}

// connectedAt names one connected place: its lane, round and return path.
type connectedAt struct {
	lane  string
	round int
	ret   string
}

// find is the place at in st: the lane's index and the validator's, while the
// round is the lane's latest and at its head, and the place has no verdict.
func (at connectedAt) find(st *State) (li, vi int, ok bool) {
	for li, l := range st.Lanes {
		if l.ID != at.lane || l.Stage != StageValidate || len(l.Validation) == 0 {
			continue
		}
		r := l.Validation[len(l.Validation)-1]
		if r.Round != at.round || r.HeadSHA != l.HeadSHA {
			continue
		}
		for vi, v := range r.Validators {
			if v.Return == at.ret && v.Verdict == "" && v.connectedModels() {
				return li, vi, true
			}
		}
	}
	return 0, 0, false
}

// openConnectedPlaces are the connected places still without a verdict.
func openConnectedPlaces(st State) []connectedAt {
	var out []connectedAt
	for _, l := range st.Lanes {
		if l.Stage != StageValidate || len(l.Validation) == 0 {
			continue
		}
		r := l.Validation[len(l.Validation)-1]
		for _, v := range r.Validators {
			at := connectedAt{lane: l.ID, round: r.Round, ret: v.Return}
			if r.HeadSHA == l.HeadSHA && v.Verdict == "" && v.connectedModels() {
				out = append(out, at)
			}
		}
	}
	return out
}

// connectedPass follows a step: it sets aside whatever stands at a connected
// place's path, files a reply kept by a step that stopped before judging it, and
// sends the first place waiting, filing the verdict where the answer is a
// review. o.Connected is the setting in use, nil where there is
// none. One request is sent in a call at most, and none while the step found
// the run resting. A call that names a lane (cr.Again) sends that lane's held
// review or nothing.
func connectedPass(ctx context.Context, repoRoot, runID string, res StepResult, steps Stages, o Options, cr ConnectedRoute) (StepResult, error) {
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return res, err
	}
	resting := res.NextEligibleAt != nil || res.Outage != nil || res.RateLimit != nil
	called := false
	for _, at := range openConnectedPlaces(st) {
		aside, err := setAsidePlaced(repoRoot, runID, at, o)
		if err != nil {
			return res, err
		}
		res.Next = joinNext(res.Next, aside)
		p := &placeCall{ctx: ctx, root: repoRoot, runID: runID, at: at, steps: steps, o: o, cr: cr}
		p.again = cr.Again == at.lane
		got, err := p.fill((cr.Again == "" || p.again) && !called && !resting)
		if err != nil {
			return res, p.sayUnsaid(err)
		}
		res.Next = joinNext(append([]string{res.Next}, p.warned...)...)
		// A request made is the step's one, though its place may be gone.
		called = called || p.called
		if got == nil {
			// The place is gone, and no result is left to say what was asked
			// for or what stays booked.
			res.Next = joinNext(res.Next, p.unfiled())
			continue
		}
		res.Next = joinNext(res.Next, p.aside)
		if res.Connected == nil || p.called {
			res.Connected = got
		}
		if res.Fallback == nil {
			res.Fallback = p.fell
		}
		who := at.lane + ": the " + reviewCalled(got.Provider, got.Model, got.Codex)
		switch got.Status {
		case ConnectedFiled:
			after, err := ReadState(repoRoot, runID)
			if err != nil {
				return res, err
			}
			next := ""
			for _, l := range after.Lanes {
				if l.ID == at.lane {
					next = nextMove(after, l)
				}
			}
			res.Next = joinNext(res.Next, who+" is filed, "+got.Verdict, next)
		case ConnectedWaiting:
			waits, ways := " waits, nothing sent: ", connectedWays(runID, at.lane, got.Status, false)
			if got.Codex {
				// Codex's allowance and sign-in are learnt by asking it.
				now, err := ReadState(repoRoot, runID)
				if err != nil {
					return res, err
				}
				waits, ways = " waits: ", codexWays(runID, got.WaitingUntil, now.stepWork())
			}
			res.Next = joinNext(res.Next, who+waits+ownWords(got.Why)+"; "+ways)
		case ConnectedHost:
			sends := " sends nothing: "
			if got.Codex {
				sends = " is not had: "
			}
			res.Next = joinNext(res.Next, who+sends+ownWords(got.Why)+"; the next `abcd implement step` hands the place to the host's reviewer")
		case ConnectedSent:
			res.Next = joinNext(res.Next, who+" has no answer recorded yet: "+ownWords(got.Why))
		case ConnectedHeld:
			if p.again && resting {
				res.Next = joinNext(res.Next, "the run is resting, so nothing was asked")
			}
			res.Next = joinNext(res.Next, who+" is held: "+ownWords(got.Why)+"; "+
				connectedWays(runID, at.lane, got.Status, p.sent))
		}
	}
	after, err := ReadState(repoRoot, runID)
	if err != nil {
		return res, err
	}
	now := o.now()
	due, codexWait := after.reviewsWaitUntil(codexView{repoRoot, cr.Roots, cr.Runners, after, now})
	// The time to look again is given only where nothing else can be done: a
	// codex place alone carries none while the run has other work.
	if res.Connected != nil && res.Connected.Codex && due == nil {
		res.Connected.WaitingUntil = nil
	}
	// The place keeps the time it waits for; the session is told none so far
	// off that the lane's reservation would lapse before it comes back.
	until := timeTold(due, now)
	if res.Connected != nil {
		res.Connected.WaitingUntil = timeTold(res.Connected.WaitingUntil, now)
	}
	if until != nil {
		res.WaitingUntil = until
		if res.Connected != nil && res.Connected.Status == ConnectedWaiting && res.Connected.WaitingUntil == nil {
			res.Connected.WaitingUntil = until
		}
		said := fmt.Sprintf("look again at or after %s: run `abcd implement step --run %s` then",
			until.UTC().Format(time.RFC3339), runID)
		if until != due {
			waits := "codex may still answer until "
			if codexWait {
				waits = "codex is started again from "
			}
			said += "; " + waits + due.UTC().Format(time.RFC3339) + ", and " + askedSooner
		}
		if codexWait {
			said += "; " + codexWaitEnds
		}
		res.Next = joinNext(res.Next, said)
	}
	return res, nil
}

// stepWork reports whether a step could hand out or do anything in st beside
// asking a review that waits: an agent out whose return is to be taken, a lane
// with a move of its own, or a lane to open.
func (st State) stepWork() bool {
	if len(st.allAwaits()) > 0 {
		return true
	}
	for i := range st.Lanes {
		if laneWant(st, i).kind != wantNone {
			return true
		}
	}
	return len(st.readyPending()) > 0 && st.helperFree()
}

// reviewsWaitUntil is when to look again at st's reviews that wait, a connected
// one or Codex's, nil where none does; codexWait says the time is a wait for
// codex, which a changed setting ends. A connected place that waits for a cause
// is looked at after the drain's own wait, and a held one moves by no passing
// of time, so it has none. A time codex gives stands only where nothing else in
// the run can be done: a step with other work, or a place it can act on now,
// is given no time for it.
func (st State) reviewsWaitUntil(c codexView) (until *time.Time, codexWait bool) {
	busy := st.stepWork()
	var codex, waits, retry *time.Time
	for _, at := range openConnectedPlaces(st) {
		li, vi, ok := at.find(&st)
		if !ok {
			continue
		}
		lane := st.Lanes[li]
		t := c.turn(lane, lane.Validation[len(lane.Validation)-1], vi)
		switch {
		case t.retry:
			next := c.now.Add(codexRetry)
			retry = earlier(retry, &next)
		case t.now:
			busy = true
		default:
			codex = earlier(codex, t.from)
			if !t.out {
				waits = earlier(waits, t.from)
			}
		}
	}
	if busy {
		codex, waits = nil, nil
	}
	until = earlier(codex, retry)
	return until, waits != nil && until.Equal(*waits)
}

// earlier is the earlier of two times, either nil for none.
func earlier(a, b *time.Time) *time.Time {
	if a == nil || b != nil && b.Before(*a) {
		return b
	}
	return a
}

// ConnectedAfterStep is what follows `implement step`'s move, which came to
// res, or to answer. A step that moved is followed by connectedPass. A step
// whose answer is a wait for a landing or an opening, or the refusal of a run
// with a lane handed back, holds only what it names, so the connected review's
// pass runs beside it: the step keeps its own answer, which then says what the
// pass did and which lane's review waits. Every other answer stands alone, and
// nothing is sent.
func ConnectedAfterStep(ctx context.Context, repoRoot, runID string, res StepResult, answer error, steps Stages, o Options, cr ConnectedRoute) (StepResult, error) {
	if answer == nil {
		res.sayUnmade()
		return connectedPass(ctx, repoRoot, runID, res, steps, o, cr)
	}
	rf, ok := AsRefusal(answer)
	if !ok || !rf.connectedBeside {
		return res, answer
	}
	beside, err := connectedPass(ctx, repoRoot, runID, StepResult{}, steps, o, cr)
	said := beside.Next
	if err != nil {
		// What the pass's own refusal says it did, a kept answer among it, is
		// said too: its Error() leaves that out.
		if more, ok := AsRefusal(err); ok {
			said = joinNext(said, more.Wrote)
		}
		said = joinNext(said, "the connected review's turn did not finish: "+termsafe.Sanitize(err.Error()))
	}
	rf.Wrote = joinNext(rf.Wrote, fsutil.RedactHome(said))
	rf.WaitingUntil = beside.WaitingUntil
	return res, answer
}

// setAsidePlaced moves aside, unread, whatever stands at an open connected
// place's path, and says so.
func setAsidePlaced(repoRoot, runID string, at connectedAt, o Options) (string, error) {
	said := ""
	if !received(repoRoot, at.ret) {
		return said, nil
	}
	err := saveRun(repoRoot, runID, o, func(_ *os.Root, st *State) (bool, error) {
		li, vi, ok := at.find(st)
		if !ok {
			return false, nil
		}
		rounds := st.Lanes[li].Validation
		codex := rounds[len(rounds)-1].Validators[vi].Connected.Codex
		now := o.now()
		rel, dir, err := moveAside(repoRoot, st, st.Lanes[li], at.ret, now, "from "+placeHolder(codex)+" place")
		if err != nil || rel == "" {
			return false, err
		}
		said = asideSentence(codex, rel, dir)
		st.Record = append(st.Record, Entry{At: now, Lane: at.lane, Stage: string(StageValidate), Note: said})
		st.UpdatedAt = now
		return true, nil
	})
	return said, err
}

// placeHolder names whose a marked place is, as a possessive.
func placeHolder(codex bool) string {
	if codex {
		return "codex's"
	}
	return "the connected model's"
}

func asideSentence(codex bool, rel, dir string) string {
	call := "connected call"
	if codex {
		call = "launch of codex"
	}
	return fmt.Sprintf("%s stood at %s place, which only abcd's %s fills: it does not count, and is set aside at %s, unread", rel, placeHolder(codex), call, dir)
}

// placeCall is one connected place's turn in one call.
type placeCall struct {
	ctx         context.Context
	root, runID string
	at          connectedAt
	steps       Stages
	o           Options
	cr          ConnectedRoute
	// called says a request was made; aside what filing set aside; warned what
	// the spending ledger could not say; key is the provider's key, to keep out
	// of every message.
	called bool
	aside  string
	warned []string
	key    string
	// again says this call was asked, by name, to ask the model once more; sent
	// that the place, as the call leaves it, holds what went out or was charged;
	// unsent that the try being held reached nothing; hostOnly that the call
	// only gives the place to the host where a rule or a setting does, and
	// neither sends, waits nor holds (connected_drive.go).
	again, sent, unsent, hostOnly bool
	// theirs is the marked part of the reason being settled that the provider
	// may have written (words), "" for none.
	theirs string
	// applied is the list and cap applied to a provider elsewhere, as the
	// record names them, "" before they are read and for one here.
	applied string
	// sum is what this call set aside, nil where it set nothing aside.
	sum *connectedSum
	// askedOf is the provider and model of a request that went out or was
	// charged, "" for none, and askedCost what is said of its cost.
	askedOf, askedCost string
	// sentKey is the reply key of the request the place carried as this call
	// read it, "" for none, or of the one this call then marked it as out with:
	// the place is written only while it still carries that request.
	sentKey string
	// unless, set while a request is retired (retire), reports an answer kept
	// for it: the place is then not written, and stood says so.
	unless func(ConnectedPlace) bool
	stood  bool
	// waitSince is when a codex place's wait began, as the call found the place.
	waitSince *time.Time
	// once has the next note kept as one entry (noteOnce), renew the next
	// marking renew what is due of the run's reservation, and fell is the
	// fallback receipt this call wrote.
	once, renew bool
	fell        *runner.FallbackReceipt
}

// mine reports whether c stands at from and still carries the request this
// call read it with or has since sent (sentKey). The status alone does not say
// so: another step may have retired, held or sent the place again since.
func (p *placeCall) mine(c *ConnectedPlace, from string) bool {
	if c.Status != from || c.ReplyKey != p.sentKey {
		return false
	}
	if p.unless != nil && p.unless(*c) {
		p.stood = true
		return false
	}
	return true
}

// retire makes write, which sets aside a request read as past its time with no
// answer. An answer kept by the time of the write, which kept reads under the
// run's lock with no other lock taken, wins: this call takes it up instead.
// The request's sender keeps it with no lock, after what this call read.
func (p *placeCall) retire(send bool, kept func(ConnectedPlace) bool, write func() (*ConnectedResult, error)) (*ConnectedResult, error) {
	connectedBeforeRetire()
	p.unless, p.stood = kept, false
	got, err := write()
	p.unless = nil
	if err == nil && p.stood {
		return p.fill(send)
	}
	return got, err
}

// providerWords opens the part of a review's reason that a provider may have
// written: last in it, quoted, on one line and bounded, and left out of every
// line that says what to do next (ownWords).
const providerWords = "; the provider's words"

// words is theirs as that part, lead saying how it was come by.
func (p *placeCall) words(lead, theirs string) string {
	return providerWords + lead + ": " + strconv.Quote(p.reason(theirs))
}

// splitWords is why as abcd's own sentence and the part marked as the
// provider's, "" where it has none.
func splitWords(why string) (own, theirs string) {
	if i := strings.Index(why, providerWords); i >= 0 {
		return why[:i], why[i:]
	}
	return why, ""
}

// ownWords is why for a line that says what to do next: without what a provider
// wrote, saying where that is shown.
func ownWords(why string) string {
	own, theirs := splitWords(why)
	if theirs == "" {
		return own
	}
	return own + "; what the provider said is kept with the review's reason, which `abcd implement status` shows"
}

// abcdsAlone is the closed list of what says a failed call's whole report is
// abcd's own words: the mark a message is given where it is made of nothing
// but abcd's sentences and this machine's settings, and a time limit's, which
// only the call's own wording carries.
var abcdsAlone = []error{modelapi.ErrOwnWords, modelapi.ErrFirstByteLimit}

// callWords splits what a failed call says into abcd's own sentence and the
// marked part. The reason a service gave with a status is marked. So is the
// whole of any other report, abcd's part then a fixed sentence, unless
// abcdsAlone says it holds no word from the other end: a check made before the
// call may quote a server's model list or what it says it serves, as a failed
// call may.
func (p *placeCall) callWords(err error, sent bool) (own, theirs string) {
	msg := err.Error()
	var status *modelapi.StatusError
	const reported = ", as the call reports them"
	switch {
	case errors.As(err, &status) && status.Said != "":
		if own = strings.Replace(msg, ": "+status.Said, "", 1); own != msg {
			return own, p.words("", status.Said)
		}
		return fmt.Sprintf("the provider answered HTTP %d", status.Code), p.words(reported, msg)
	case errors.Is(err, modelapi.ErrTransportWords) && (!sent || errors.Is(err, modelapi.ErrNoAnswer)):
		return "abcd could not reach the provider", p.words(", as the connection reports them", msg)
	case slices.ContainsFunc(abcdsAlone, func(own error) bool { return errors.Is(err, own) }):
		return msg, ""
	case errors.Is(err, modelapi.ErrRefusedBeforeCall):
		return "the call was refused by a check made before it", p.words(reported, msg)
	case !sent:
		return "the call ended before anything was sent", p.words(reported, msg)
	}
	return "the request went out and the call ended in an error", p.words(reported, msg)
}

// fill takes the place as far as this call may: send says whether it may send.
// nil when the place is no longer open.
func (p *placeCall) fill(send bool) (*ConnectedResult, error) {
	st, err := ReadState(p.root, p.runID)
	if err != nil {
		return nil, err
	}
	li, vi, ok := p.at.find(&st)
	if !ok {
		return nil, nil
	}
	lane := st.Lanes[li]
	r := lane.Validation[len(lane.Validation)-1]
	v := r.Validators[vi]
	place := *v.Connected
	out := &ConnectedResult{Role: v.Role, Reviewer: v.Reviewer, Provider: place.Provider, Model: place.Model, Status: place.Status, Why: place.Why,
		Codex: place.Codex}
	if place.Status == ConnectedWaiting {
		out.WaitingUntil = place.NotBefore
	}
	p.sent, p.sentKey = place.SentAt != nil, place.ReplyKey
	if place.Codex {
		// A call that names a lane asks its held review again, and starts codex
		// on nothing.
		return p.fillCodex(out, st, lane, r, vi, send && p.cr.Again == "")
	}
	switch place.Status {
	case ConnectedSent:
		if place.Reply != "" {
			got, err := p.judgeKept(out, v, r.HeadSHA, place)
			return got, answerKept(err, place.Reply)
		}
		rel, data, stands := p.unrecorded(place)
		if data != nil {
			mine, err := p.recordReply(rel, answerDigest(data))
			if err != nil || !mine {
				return nil, answerKept(err, rel)
			}
			place.Reply, place.ReplySHA256 = rel, answerDigest(data)
			got, err := p.judgeKept(out, v, r.HeadSHA, place)
			return got, answerKept(err, rel)
		}
		if place.SentAt == nil || p.o.now().Sub(*place.SentAt) >= connectedSentStale {
			return p.retire(send, func(c ConnectedPlace) bool {
				_, data, _ := p.unrecorded(c)
				return c.Reply != "" || data != nil
			}, func() (*ConnectedResult, error) {
				return p.settle(out, ConnectedSent, ConnectedHeld,
					"the step that sent the request stopped before it kept a reply, and none is coming now; it may have been billed"+stands)
			})
		}
		out.Why = "its request went out at " + place.SentAt.Format(time.RFC3339) + " and may still be answered" + stands
		return out, nil
	case ConnectedWaiting:
		if !send {
			return out, nil
		}
	case ConnectedHeld:
		if !send || !p.again && !p.heldMoves(lane, r, vi, place) {
			return out, nil
		}
	default:
		return out, nil
	}
	return p.send(out, st, lane, r, vi)
}

// send sends a waiting place, or a held one being judged again, where every
// rule is met. Where more than one stands in the way, the rule that keeps the
// change at home and the person's settings come first and give the place to the
// host, then what holds it, then what it waits for. The change is screened
// before any of the waits. A held review a step named stays held where a rule
// is not met.
func (p *placeCall) send(out *ConnectedResult, st State, lane Lane, r ValidationRound, vi int) (*ConnectedResult, error) {
	v := r.Validators[vi]
	from, sentBefore := out.Status, p.sent
	asked := p.again && from == ConnectedHeld
	stays := func(why string) (*ConnectedResult, error) {
		return p.settle(out, from, ConnectedHeld, "asked again and nothing was sent: "+why)
	}
	wait := func(why string) (*ConnectedResult, error) {
		if asked {
			return stays(why)
		}
		p.sent = false
		return p.settle(out, from, ConnectedWaiting, why)
	}
	give := func(why string) (*ConnectedResult, error) {
		return p.settle(out, from, ConnectedHost, why)
	}
	// hold holds a place for a cause met before anything leaves.
	hold := func(why string) (*ConnectedResult, error) {
		if asked {
			return stays(why)
		}
		p.sent, p.unsent = false, true
		return p.settle(out, from, ConnectedHeld, why)
	}
	home, homeErr := reviewsKeptHome(p.cr.Roots, v.Role, diffBase(lane))
	if home != "" {
		return give(p.reason(home))
	}
	// A hold that went out or was charged is sent again only by a step that
	// names it or a setting that moves it: one that a rule let through to here
	// (heldMoves), and that is gone by this read, sends nothing.
	if from == ConnectedHeld && sentBefore && !asked && !movedBySettings(p.o.Connected, r.Validators, vi, *v.Connected) {
		return out, nil
	}
	s := p.o.Connected
	// unclear says why the setting does not tell which place it names, which
	// the review waits on once its change is screened.
	named, unclear := connectedNames(s, r.Validators, vi)
	if unclear == "" && !named {
		return give("your settings no longer name this place")
	}
	if named && connectedHasOther(r.Validators, vi) {
		return give("the connected model already has a place of this role in this round, and takes one")
	}
	out.Provider, out.Model = s.Provider, s.Model
	api, apiErr := oracle.LoadAPI(p.cr.Roots)
	var provider oracle.Provider
	configured := false
	if apiErr == nil {
		if provider, configured = api.Provider(s.Provider); configured && unclear == "" && !oracle.ConnectedAdmits(provider.Kind()) {
			return give("this abcd sends a build's review to no provider of this kind")
		}
	}
	// A provider elsewhere takes only what the person's list and cap allow.
	// Where they cannot be read the change is screened all the same, and the
	// review waits. So it is where no block says which kind of provider this
	// is: the list is not read, and every text of the request might be one it
	// keeps out.
	was := prepared{}.unlisted()
	var wasErr error
	if configured {
		was, wasErr = p.preparedFor(api, provider, v.Role, diffBase(lane))
		if wasErr != nil {
			was = was.unlisted()
		} else {
			// Whole: the setting bounds the list, and the cap stands last.
			p.applied = p.clean(was.applied())
		}
	}
	// Where a text of the request cannot be had, the change is screened all the
	// same for what keeps it at home or holds it, and nothing so screened is
	// sent.
	given, givenErr := p.given(st, lane, r, v, was)
	screened, screenErr := landreview.Screen(p.ctx, given)
	var rf *landreview.Refusal
	refused := errors.As(screenErr, &rf)
	if refused && rf.Home {
		return give(p.reason(rf.Msg))
	}
	// A stopped screening may not have reached a rule that keeps the change at
	// home, so no hold is settled after it.
	if p.hostOnly {
		return out, nil
	}
	if p.ctx.Err() != nil {
		if from == ConnectedHeld {
			return out, nil
		}
		return wait("the step was stopped before anything was sent")
	}
	// A name that cannot be compared matches no writer: it is waited on below.
	if matrix.KnownModel(s.Model) && !differsFromAll(v.WriterModels, s.Model) {
		return hold(fmt.Sprintf("%s counts as a model that wrote the change (%s), so it was sent nothing", s.Model, writersPhrase(v.WriterModels)))
	}
	switch {
	case refused && rf.InChange:
		return hold(p.reason(rf.Msg))
	case unclear != "":
		return wait(unclear)
	case homeErr != nil:
		return wait(p.reason(homeErr.Error()))
	case givenErr != nil:
		return wait(p.reason(givenErr.Error()))
	case screenErr != nil:
		return wait(p.reason(screenErr.Error()))
	case apiErr != nil:
		return wait(p.reason(apiErr.Error()))
	case !configured:
		return wait(fmt.Sprintf("provider %s is not configured on this computer", s.Provider))
	}
	// The set-up's rules, which refuse a run at its start, are asked again
	// before each request (connected_start.go).
	for _, f := range []*setupFault{modelFault(s.Model), filesFault(p.cr.Roots, p.cr.Runners, st, lane, v.Role, diffBase(lane)), providerFault(api, provider)} {
		if f != nil {
			return wait(p.reason(f.sentence()))
		}
	}
	if wasErr != nil {
		return wait(p.reason(wasErr.Error()))
	}
	if err := api.Admit(s.Provider, s.Model); err != nil {
		return wait(p.reason(err.Error()))
	}
	creds := credential.Store(p.cr.Roots.Home)
	if provider.Key != "" {
		key, err := creds.Resolve(provider.Key)
		if err != nil {
			return wait(p.reason(fmt.Sprintf("the key %s of provider %s cannot be read: %v", provider.Key, s.Provider, err)))
		}
		p.key = key
	}
	limit, err := connectedOutput(s.Model)
	if err != nil {
		return wait(p.reason(err.Error()))
	}

	// The place is marked as out before anything leaves, so a second step
	// cannot send it too, and a stopped one leaves it counted as sent. The
	// mark carries the key the reply will be signed with.
	public, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return wait(p.reason("no key could be made to sign the reply with: " + err.Error()))
	}
	replyKey := hex.EncodeToString(public)
	// The worst cost of the request is set aside before it leaves, and last of
	// the waits, so nothing that holds or hands back the change holds money.
	sum, err := p.setAside(provider, s.Model, screened.Bytes(), limit)
	if err != nil {
		return wait(p.reason(err.Error()))
	}
	p.sum = sum
	connectedAfterSetAside()
	note := ""
	if from == ConnectedHeld {
		why := "as your settings and the change now stand"
		if asked {
			why = "asked for by a step that named it"
		}
		note = fmt.Sprintf("round %d: the held connected review is sent to %s (%s), %s", p.at.round, s.Provider, s.Model, why)
	}
	// What goes to a provider elsewhere is recorded before it goes, so a step
	// cut short leaves it on record.
	if p.applied != "" {
		if note == "" {
			note = fmt.Sprintf("round %d: the connected review by %s (%s) is about to go out", p.at.round, s.Provider, s.Model)
		}
		note += ", " + p.applied
	}
	marked, err := p.mark(from, func(c *ConnectedPlace) {
		// The time is read here, under the lock, which may have been waited
		// for: a later step counts connectedSentStale from it.
		sentAt := p.o.now()
		c.Provider, c.Model, c.Status, c.Why, c.SentAt, c.ReplyKey = s.Provider, s.Model, ConnectedSent, "", &sentAt, replyKey
		// What an earlier request left is that request's, and stays in the
		// record.
		c.Reply, c.ReplySHA256, c.Kept = "", "", ""
	}, note)
	if err != nil || !marked {
		// What could not be given back is said by the step (booked).
		sum.release()
		return nil, err
	}
	p.sentKey = replyKey
	// back is where a request that did not leave puts the place: held again
	// where it was asked again after one that had, and waiting otherwise.
	back := func(why string) (*ConnectedResult, error) {
		if asked && sentBefore {
			p.sent = true
			return p.settle(out, ConnectedSent, ConnectedHeld, "asked again and nothing was sent: "+why)
		}
		p.sent = false
		return p.settle(out, ConnectedSent, ConnectedWaiting, why)
	}
	// heldCharged holds a place whose try is charged though nothing reached the
	// model, so a try that keeps failing is not charged again at every step
	// (connected_held.go).
	heldCharged := func(why string) (*ConnectedResult, error) {
		return p.settle(out, ConnectedSent, ConnectedHeld, joinNext(why, "nothing reached the model, and abcd does not try again by itself"))
	}
	// The locks of the ledger and of the run have been waited for since the
	// screening last looked at the context. A step stopped in that time begins
	// nothing: the sum is not marked as released, or is given back though it
	// was while the mark waited, and the place waits.
	err = p.ctx.Err()
	if err == nil {
		if err = sum.leaving(); err == nil {
			connectedAfterLeaving()
			err = p.ctx.Err()
		}
	}
	if err != nil {
		why := err.Error()
		if p.ctx.Err() != nil {
			why = "the step was stopped before the request was sent"
		}
		p.unsent = true
		if kept := sum.release(); kept != "" {
			// The sum stays open and is charged whole, so the try is a charged
			// one.
			return heldCharged(joinNext(p.reason(why), p.reason(kept)))
		}
		return back(p.reason(why))
	}
	// What the request was prepared under is read once more, last before the
	// request is handed to the send: anything changed or gone since sends
	// nothing, and the place goes the way it goes where it changed before the
	// step. The send still opens its record of the call and reads the key, so
	// a change in that moment goes unseen.
	var changed string
	home = ""
	now, nowLane, nowRound, nowVi, ours, err := p.stillOurs()
	switch {
	case err != nil:
		changed = "the run cannot be read again, so nothing was sent: " + err.Error()
	case !ours:
		p.warned = append(p.warned, fmt.Sprintf("%s: nothing was sent for the connected review: the place is no longer this call's", p.at.lane))
		sum.release()
		return nil, nil
	default:
		home, changed = p.since(now, nowLane, nowRound, nowVi, was)
	}
	if home != "" || changed != "" {
		p.unsent = true
		kept := sum.release()
		if kept != "" {
			kept = p.reason(kept)
		}
		if home != "" {
			// A sum that stays open is charged whole, and the place keeps
			// that its request is counted.
			p.sent = sentBefore || kept != ""
			return p.settle(out, ConnectedSent, ConnectedHost, joinNext(p.reason(home), kept))
		}
		why := p.reason(changed)
		if from == ConnectedHeld && sentBefore {
			// A hold that went out or was charged goes back as it stood, for
			// the next step to follow the change from.
			p.sent = true
			out.Provider, out.Model = v.Connected.Provider, v.Connected.Model
			return p.settle(out, ConnectedSent, ConnectedHeld, joinNext(why, kept))
		}
		if kept != "" {
			return heldCharged(joinNext(why, kept))
		}
		return back(why)
	}
	p.called, p.sent = true, true
	reply, sendErr := screened.Send(p.ctx, landreview.Dispatch{Config: api,
		Target: oracle.Target{Provider: s.Provider, Model: s.Model}, Creds: creds, FirstByteWait: s.Wait,
		Settings: connectedSettings(limit)})
	connectedAfterCall()
	if sendErr != nil {
		said, charged := sum.settle(reply, sendErr)
		own, theirs := p.callWords(sendErr, reply.Sent)
		p.theirs = theirs
		charge, why := p.reason(said), p.reason(own)
		if reply.Sent || charged {
			p.askedOf, p.askedCost = fmt.Sprintf("%s (%s)", s.Provider, s.Model), charge
		}
		if !reply.Sent {
			p.unsent = true
			if !charged {
				return back(joinNext(why, charge))
			}
			// A call the ledger does not give free is charged though nothing
			// reached the model.
			return heldCharged(joinNext(why, charge))
		}
		if reply.Trace != "" {
			why += "; the call is recorded at " + fsutil.RedactHome(reply.Trace)
		}
		return p.settle(out, ConnectedSent, ConnectedHeld, joinNext(why, charge))
	}
	kept := connectedReply{Answer: p.unkeyed(string(reply.Text)), Reported: p.unkeyed(reply.Record.ModelReported),
		Unfinished: p.unkeyed(reply.Unfinished), Usage: reply.Record.Usage, Redacted: screened.Redacted(),
		MaskedIn: screened.MaskedIn(), InPart: screened.InPart(),
		Base: given.Base, Head: given.Head, Charge: sum.unsettled(reply), Applied: p.applied}
	// The answer is on disk before any lock is asked for, the ledger's among
	// them: a step stopped from here on keeps it, and a sum it left unsettled is
	// charged whole.
	rel, data, err := p.writeReply(kept, replyKey, signer)
	connectedBeforeSettle()
	said, _ := sum.settle(reply, nil)
	charge := p.reason(said)
	p.askedOf, p.askedCost = fmt.Sprintf("%s (%s)", s.Provider, s.Model), charge
	if err != nil {
		return p.settle(out, ConnectedSent, ConnectedHeld,
			joinNext("the reply could not be kept, so it is not judged: "+p.reason(err.Error()), charge))
	}
	// This step files what it settled; the file keeps what was so when it was
	// written.
	kept.Charge = charge
	mine, err := p.recordReply(rel, answerDigest(data))
	if err != nil {
		// The answer is on disk, so the place stays as it is for a later step.
		return nil, answerKept(err, rel)
	}
	if !mine {
		return nil, nil
	}
	connectedAfterKeep()
	got, err := p.answered(out, v, kept)
	return got, answerKept(err, rel)
}

// unfiled is what is said where a call leaves no result: the request it made,
// if it made one, with its cost, and otherwise what stays booked.
func (p *placeCall) unfiled() string {
	if p.askedOf == "" {
		return p.booked()
	}
	said := "%s: this step asked %s for the connected review and filed no result of it, its place being gone or taken"
	if p.unsent {
		// Charged, though nothing reached the model.
		said = "%s: this step's call to %s for the connected review reached no model and left no result, its place being gone or taken"
	}
	return joinNext(fmt.Sprintf(said, p.at.lane, p.askedOf), p.askedCost)
}

// booked is what became of a sum the step set aside and could not write back,
// "" where there is none.
func (p *placeCall) booked() string {
	if p.sum == nil || p.sum.stays == "" {
		return ""
	}
	return p.reason(p.sum.stays)
}

// sayUnsaid adds to err, which ends the step with no answer of its own, what
// the spending ledger could not say and what became of such a sum.
func (p *placeCall) sayUnsaid(err error) error {
	said := joinNext(append(slices.Clone(p.warned), p.booked())...)
	if said == "" {
		return err
	}
	if rf, ok := AsRefusal(err); ok {
		rf.Wrote = joinNext(rf.Wrote, said)
		return err
	}
	return fmt.Errorf("%w; %s", err, said)
}

// answerKept adds to err, met once the model's answer was on disk at rel, that
// it is kept there, where err is a busy lock's refusal.
func answerKept(err error, rel string) error {
	if rf, ok := AsRefusal(err); ok && rf.Contention {
		rf.Wrote = joinNext(rf.Wrote, "the connected model's answer is kept at "+rel+", and a later `abcd implement step` judges it")
	}
	return err
}

// replyName is where the reply to the request signed with key is written,
// beside the return's path.
func (p *placeCall) replyName(key string) string {
	return path.Dir(p.at.ret) + "/connected-reply-" + key[:16] + ".json"
}

// writeReply puts the reply on disk, whole and signed, under the request's own
// name, with no lock, and returns its path and the bytes written. Whatever
// stands at that name already is replaced.
func (p *placeCall) writeReply(reply any, key string, signer ed25519.PrivateKey) (string, []byte, error) {
	body, err := json.Marshal(reply)
	if err != nil {
		return "", nil, err
	}
	data := append(append(body, '\n'), hex.EncodeToString(ed25519.Sign(signer, body))+"\n"...)
	if err := fsutil.EnsureRealDirAll(p.root, path.Dir(p.at.ret), dirPerm); err != nil {
		return "", nil, err
	}
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return "", nil, err
	}
	defer root.Close()
	rel := p.replyName(key)
	return rel, data, fsutil.WriteFileAtomicInRoot(root, rel, data, filePerm)
}

// signedBody splits a kept reply into the reply and the signature under it.
func signedBody(data []byte) (body, signature []byte, ok bool) {
	rest, ended := bytes.CutSuffix(data, []byte("\n"))
	i := bytes.LastIndexByte(rest, '\n')
	if !ended || i < 0 {
		return nil, nil, false
	}
	signature, err := hex.DecodeString(string(rest[i+1:]))
	return rest[:i], signature, err == nil
}

// unrecorded is the reply a step wrote and never recorded: the file at the
// request's own name, taken only where the sending call's key signed it. data
// is nil where there is none; stands says that a file there is not taken.
func (p *placeCall) unrecorded(place ConnectedPlace) (rel string, data []byte, stands string) {
	public, err := hex.DecodeString(place.ReplyKey)
	if err != nil || len(public) != ed25519.PublicKeySize {
		return "", nil, ""
	}
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return "", nil, ""
	}
	defer root.Close()
	rel = p.replyName(place.ReplyKey)
	got, err := localtier.ReadInRoot(root, rel, connectedReplyBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil, ""
	}
	body, signature, ok := signedBody(got)
	if err != nil || !ok || !ed25519.Verify(public, body, signature) {
		return "", nil, "; what stands at " + rel + " is not what the sending step signed, and is not taken for the model's answer"
	}
	return rel, got, ""
}

// recordReply writes where the reply is and its digest under the run's lock;
// false when the place is no longer the call's, or another step recorded it.
func (p *placeCall) recordReply(rel, digest string) (bool, error) {
	taken := false
	marked, err := p.mark(ConnectedSent, func(c *ConnectedPlace) {
		if taken = c.Reply != ""; !taken {
			c.Reply, c.ReplySHA256 = rel, digest
		}
	}, "")
	return marked && !taken, err
}

// judgeKept judges the reply a step kept and stopped before judging.
func (p *placeCall) judgeKept(out *ConnectedResult, v ValidatorRun, head string, place ConnectedPlace) (*ConnectedResult, error) {
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var reply connectedReply
	data, err := localtier.ReadInRoot(root, place.Reply, connectedReplyBytes)
	if err == nil && answerDigest(data) != place.ReplySHA256 {
		err = errors.New("its content is not what abcd wrote there")
	}
	if err == nil {
		body, _, ok := signedBody(data)
		if !ok {
			err = errors.New("it is not in the form abcd writes")
		} else {
			err = json.Unmarshal(body, &reply)
		}
	}
	if err == nil && reply.Head != head {
		err = errors.New("it judges another head")
	}
	if err != nil {
		return p.settle(out, ConnectedSent, ConnectedHeld,
			fmt.Sprintf("the reply kept at %s is lost (%s), and nothing is asked again by itself", place.Reply, p.reason(errCause(err).Error())))
	}
	return p.answered(out, v, reply)
}

// create writes data under a new name beside the return's path, and returns it.
func (p *placeCall) create(stem, ext string, data []byte) (string, error) {
	dir := path.Dir(p.at.ret)
	if err := fsutil.EnsureRealDirAll(p.root, dir, dirPerm); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return "", err
	}
	defer root.Close()
	for n := 1; n <= 99; n++ {
		rel := dir + "/" + stem + ext
		if n > 1 {
			rel = fmt.Sprintf("%s/%s-%d%s", dir, stem, n, ext)
		}
		err := fsutil.CreateExclusiveIn(root, rel, data, filePerm)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		return rel, err
	}
	return "", errors.New("ninety-nine kept files already stand")
}

// connectedOutput is the output a review asks model for: connectedOutputLimit,
// or the model's largest listed output where that is less.
func connectedOutput(model string) (int64, error) {
	rates, err := connectedRates()
	if err != nil {
		return 0, err
	}
	return outputWithin(rates, model), nil
}

func outputWithin(rates *spendlimit.RateTable, model string) int64 {
	if r, none := rates.Entry(model); none == "" && r.LargestOutput > 0 && r.LargestOutput < connectedOutputLimit {
		return r.LargestOutput
	}
	return connectedOutputLimit
}

// clean is s as it is kept and shown: without the key, a secret or the home's
// path, and on one line.
func (p *placeCall) clean(s string) string {
	s = p.unkeyed(s)
	s = fsutil.RedactHome(scanner.RedactRefusal(p.root, s))
	return strings.Join(strings.Fields(termsafe.Sanitize(s)), " ")
}

// reason is why as clean keeps it, bounded.
func (p *placeCall) reason(why string) string {
	why = p.clean(why)
	if len(why) > connectedWhyBytes {
		cut := connectedWhyBytes
		for cut > 0 && !utf8.RuneStart(why[cut]) {
			cut--
		}
		why = why[:cut] + "…"
	}
	return why
}

func (p *placeCall) unkeyed(s string) string {
	if p.key == "" {
		return s
	}
	return strings.ReplaceAll(s, p.key, "[key]")
}

// save is saveRun for a connected place: a run lock another invocation holds
// is asked for again, for connectedLockPatience, unless the step is being
// ended. fn has not run when the lock was not had, so it runs once.
func (p *placeCall) save(fn func(root *os.Root, st *State) (bool, error)) error {
	began := time.Now()
	for {
		ran := false
		err := saveRun(p.root, p.runID, p.o, func(root *os.Root, st *State) (bool, error) {
			ran = true
			return fn(root, st)
		})
		rf, refused := AsRefusal(err)
		// A file this process may not save stays refused however long it
		// waits, and a drive waits out a busy lock by its own rule.
		_, left := leftAtVersion(err)
		if ran || left || p.hostOnly || !refused || !rf.Contention || p.ctx.Err() != nil || time.Since(began) >= connectedLockPatience {
			return err
		}
	}
}

// mark changes the place under the run's lock while it still stands at from,
// and writes note to the record where one is given.
func (p *placeCall) mark(from string, change func(*ConnectedPlace), note string) (bool, error) {
	marked, once, renew := false, p.once, p.renew
	p.once, p.renew = false, false
	err := p.save(func(_ *os.Root, st *State) (bool, error) {
		marked = false
		li, vi, ok := p.at.find(st)
		if !ok {
			return false, nil
		}
		lane := st.Lanes[li]
		v := ownValidator(&lane, vi)
		if !p.mine(v.Connected, from) {
			return false, nil
		}
		place := *v.Connected
		change(&place)
		now := p.o.now()
		if note != "" && (place.Status != v.Connected.Status || place.Why != v.Connected.Why) {
			e := Entry{At: now, Lane: lane.ID, Stage: string(StageValidate), Note: note}
			if once {
				st.noteOnce(e)
			} else {
				st.Record = append(st.Record, e)
			}
		}
		v.Connected = &place
		st.Lanes[li] = lane
		st.UpdatedAt = now
		if renew {
			p.aside = joinNext(p.aside, renewReservation(p.root, st, now, nil))
		}
		marked = true
		return true, nil
	})
	return marked, err
}

// ownValidator is validator vi of the lane's latest round, in slices of the
// lane's own, so writing it writes no other copy of the state.
func ownValidator(lane *Lane, vi int) *ValidatorRun {
	lane.Validation = slices.Clone(lane.Validation)
	r := &lane.Validation[len(lane.Validation)-1]
	r.Validators = slices.Clone(r.Validators)
	return &r.Validators[vi]
}

// settle leaves the place at to with why, from from.
func (p *placeCall) settle(out *ConnectedResult, from, to, why string) (*ConnectedResult, error) {
	note := fmt.Sprintf("round %d: the connected review by %s (%s) ", p.at.round, out.Provider, out.Model)
	switch to {
	case ConnectedWaiting:
		note += "waits, nothing sent: " + why + "; " + connectedWays(p.runID, p.at.lane, to, false)
	case ConnectedHost:
		note += "sends nothing, and the host's reviewer takes the place: " + why
	default:
		note += "is held: " + why
		if from == ConnectedSent {
			// What went out, or was charged, keeps the place counted as sent.
			p.sent = true
			if !p.unsent {
				note += "; the reviewer saw only what it was sent"
			}
		}
		note += "; " + connectedWays(p.runID, p.at.lane, to, p.sent)
	}
	if to != ConnectedHost && p.applied != "" {
		note += "; " + p.applied
	}
	note += p.theirs
	why += p.theirs
	marked, err := p.mark(from, func(c *ConnectedPlace) {
		c.Provider, c.Model, c.Status, c.Why = out.Provider, out.Model, to, why
		// A place keeps when its request went out while it counts as sent: a
		// waiting one does not, nor one held before anything left.
		if to == ConnectedWaiting || (to == ConnectedHeld || to == ConnectedHost) && !p.sent {
			c.SentAt, c.ReplyKey = nil, ""
		}
	}, note)
	if err != nil || !marked {
		return nil, err
	}
	out.Status, out.Why = to, why
	return out, nil
}

// setting reads the connected review setting as it stands now, nil where none
// is in use.
func (p *placeCall) setting() (*oracle.Connected, error) {
	if p.cr.Setting != nil {
		return p.cr.Setting()
	}
	c, _, err := oracle.LoadConnected(p.cr.Roots)
	if err != nil || c == nil || !c.Admitted {
		return nil, err
	}
	return c, nil
}

// sameConnected reports whether a and b ask the same place of the same model in
// the same way.
func sameConnected(a, b *oracle.Connected) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Role == b.Role && a.Place == b.Place && a.Provider == b.Provider && a.Model == b.Model && a.Wait == b.Wait
}

// given is what the assembly and screening are handed for v's review: the
// lane's commits, the role's instructions, and the lane's own texts, held to
// the list and cap of was. A text off the list is not read. With an error it
// still tells the commits, so the change can be screened without the texts that
// could not be had.
func (p *placeCall) given(st State, lane Lane, r ValidationRound, v ValidatorRun, was prepared) (landreview.Given, error) {
	base := diffBase(lane)
	if lane.readsRecords(r) {
		base = lane.recordsBase(r)
	}
	// What may be sent is judged at the default branch's commit in every
	// round, never at a head of the lane's own, where a range may start.
	g := landreview.Given{Root: lane.Worktree, Base: base, Head: r.HeadSHA, Trusted: diffBase(lane),
		Limit: was.limit(), Allowed: was.allowed(),
		Instructions: func(string, string) string { return "" }}
	if p.cr.AgentPrompt == nil {
		return g, errors.New("no agent definition can be read for the request")
	}
	prompt, err := p.cr.AgentPrompt(v.Role)
	if err != nil {
		return g, err
	}
	if len(prompt) > maxAgentPromptBytes {
		return g, fmt.Errorf("the %s agent definition is larger than %d bytes", v.Role, maxAgentPromptBytes)
	}
	var scope strings.Builder
	if lane.readsRecords(r) {
		scope.WriteString(recordsRoundScope(base, r.HeadSHA))
		scope.WriteString(capFilingScope(lane))
	} else if lane.pastRecords() {
		scope.WriteString(pastRecordsScope(lane.Landing.Records))
	}
	// The implementer's notes are material, between the markers; abcd's own
	// sentence on how to judge them is the instruction.
	resolved := resolutionsList(lane, r)
	if resolved != "" && !was.keeps(oracle.PartResolutions) {
		g.LeftOut = append(g.LeftOut, connectedResolutions)
		resolved = ""
	}
	if resolved != "" {
		fmt.Fprintf(&scope, "%s\n\n%s They are listed in the material, in the section CONTEXT: %s.\n\n",
			resolutionsHeading, resolutionsAsk, connectedResolutions)
	}

	root, err := os.OpenRoot(p.root)
	if err != nil {
		return g, fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	about := fmt.Sprintf("- the run: `abcd build %s`, building %s against %s\n- the lane: %s, spec step %d, %q\n",
		st.Key, st.Intent, st.Spec, lane.ID, lane.SpecStep, lane.StepTitle)
	if iss := st.Issue(); iss != "" {
		about = fmt.Sprintf("- the run: `abcd build %s`, fixing %s by its remedy\n- the lane: %s, %q\n", st.Key, iss, lane.ID, lane.StepTitle)
	}
	about += fmt.Sprintf("- the branch: `%s`, its own changes `%s..%s`\n", lane.Branch, base, r.HeadSHA)
	var context []landreview.Part
	// kept reports whether part is on the list, and names to the model the text
	// of it that is not.
	kept := func(part, name string) bool {
		if was.keeps(part) {
			return true
		}
		g.LeftOut = append(g.LeftOut, name)
		return false
	}
	if kept(oracle.PartLane, "the lane") {
		context = append(context, landreview.Part{Name: "the lane", Text: about})
	}
	if kept(oracle.PartBrief, "the lane's brief") {
		brief, err := localtier.ReadInRoot(root, lane.Brief, maxRecordBytes)
		if err != nil {
			return g, fmt.Errorf("the lane's brief %s: %w", lane.Brief, errCause(err))
		}
		context = append(context, landreview.Part{Name: "the lane's brief", Text: string(brief)})
	}
	add := func(part, name, receiptRel string) error {
		if receiptRel == "" || !kept(part, name) {
			return nil
		}
		body, err := reportOf(p.root, root, p.runID, lane.ID, receiptRel)
		if err != nil {
			return err
		}
		context = append(context, landreview.Part{Name: name, Text: body})
		return nil
	}
	if err := add(oracle.PartReport, "the implementer's report", lane.Receipt); err != nil {
		return g, err
	}
	for _, prev := range lane.Validation {
		if prev.Round < r.Round && prev.Fix != "" {
			if err := add(oracle.PartFixReports, fmt.Sprintf("round %d's fix report", prev.Round), prev.Fix); err != nil {
				return g, err
			}
		}
	}
	if resolved != "" {
		context = append(context, landreview.Part{Name: connectedResolutions, Text: resolved})
	}
	g.Context = context
	g.Instructions = connectedInstructions(v.Role, strings.TrimSpace(prompt), scope.String())
	return g, nil
}

// connectedInstructions is the role's instructions for a reviewer that has no
// tools: its agent definition, how the material reads, the round's scope and
// the verdict the loop records.
func connectedInstructions(role, prompt, scope string) func(head, tok string) string {
	return func(head, tok string) string {
		var b strings.Builder
		p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
		p("# Review request\n\n## Your agent definition\n\n%s\n\n## The review\n\n", prompt)
		p("You are a fresh %s: you did not implement this lane, and nothing its implementer wrote binds your judgement. ", role)
		p("No one will answer a question about this request; what it does not settle, say so in your return. ")
		p("In this review you have no tools: you run no command and read no file, whatever your definition says, and ")
		p("everything the review reads is in this request. A file listed as not shown is therefore unread: a verdict passes ")
		p("over one only by naming it and saying its kind fits its path and the lane, and otherwise it is a finding.\n\n")
		p("%s%s", landreview.SectionsGuide(tok), landreview.MarkerGuide(tok))
		p("%s", scope)
		p("The head commit under review is %s.\n\n", head)
		if role == RoleRuthless {
			p("%s\n\n", findingSeverityLine)
		}
		p("Answer with your return, in your definition's shape. abcd writes its header lines, so write no line that ")
		p("opens with `Reviewed head` or `Reviewer model`.\n")
		p("%s\n", oneVerdictLine)
		p("%s\n", namesTheHeadLine(reviewerVerdicts[role], head))
		return b.String()
	}
}

// answered judges a kept reply to the request for v, and files the verdict
// where it is a review.
func (p *placeCall) answered(out *ConnectedResult, v ValidatorRun, reply connectedReply) (*ConnectedResult, error) {
	answer := strings.TrimSpace(reply.Answer)
	reported := reply.Reported
	tokens := "tokens not reported"
	if u := reply.Usage; u != nil {
		tokens = fmt.Sprintf("%d prompt, %d answer and %d reasoning tokens", u.PromptTokens, u.CompletionTokens, u.ReasoningTokens)
	}
	shown := "none"
	if reported != "" {
		shown = p.reason(reported)
	}
	// A reported name that is no name is described rather than repeated, in the
	// record and the reason.
	named := shown
	if reported != "" && !modelWritten(reported) {
		named = shownModel(reported)
	}
	// Where text was masked and which files went in part are named as `abcd
	// land review` names them.
	masked, maskedLine := "", ""
	if reply.MaskedIn != "" {
		masked, maskedLine = ", by place: "+reply.MaskedIn, "Masked before sending, by place: "+reply.MaskedIn+"\n"
	}
	inPart := landing.InPartLine(reply.InPart)
	facts := joinNext(fmt.Sprintf("asked %s, reported %s; %s; %d spans masked%s", out.Model, named, tokens, reply.Redacted, masked),
		strings.TrimSuffix(inPart, "\n"), reply.Charge, reply.Applied)
	body := fmt.Sprintf("Reviewed head: %s\n\n%s %s\nReviewer: connected provider %s\nModel asked: %s\nModel reported: %s\nTokens: %s\n"+
		"Range: %s..%s\nRedacted spans: %d\n%s%sThe reviewer saw only what it was sent.\n\n%s\n",
		reply.Head, ReviewerModelPrefix, shown, out.Provider, out.Model, shown, tokens, reply.Base, reply.Head, reply.Redacted,
		maskedLine, inPart, answer)

	unusable, theirs := "", ""
	switch {
	case reply.Unfinished != "":
		unusable, theirs = "the answer is cut short, so it is not complete", p.words(", as the call reports them", reply.Unfinished)
	case answer == "":
		unusable = "the answer is empty"
	case len(body) > maxReturnBytes:
		unusable = fmt.Sprintf("the return is over the %d bytes one may hold", maxReturnBytes)
	case reported == "":
		unusable = "the provider reported no model, so who answered is not known"
	case !modelWritten(reported) || !landing.SameModelName(out.Model, reported):
		unusable = fmt.Sprintf("the provider answered with the model %s, which is not the model asked, %s", named, out.Model)
	case !differsFromAll(v.WriterModels, reported):
		unusable = fmt.Sprintf("the model that answered, %s, counts as a model that wrote the change", named)
	default:
		if _, err := parseVerdict(body, reviewerVerdicts[v.Role], reply.Head); err != nil {
			unusable, theirs = "the answer states no verdict the loop can record", p.words("", err.Error())
		}
	}
	if unusable != "" {
		return p.hold(out, p.reason(unusable), theirs, facts, body)
	}
	return p.file(out, reported, facts, []byte(body))
}

// hold keeps the answer that was no review, under a name and a first line that
// say it is none, and leaves the place held. theirs is the marked part of the
// reason (words), "" for none.
func (p *placeCall) hold(out *ConnectedResult, why, theirs, facts, body string) (*ConnectedResult, error) {
	kept, keepErr := p.create("connected", ".unusable.md", []byte(landing.UnusableLabel+why+theirs+"\n\n"+body))
	note := fmt.Sprintf("round %d: the connected review by %s (%s) is held, and nothing was taken as a verdict: %s; the reviewer saw only what it was sent",
		p.at.round, out.Provider, facts, why)
	if keepErr != nil {
		why += "; the answer could not be kept: " + p.reason(keepErr.Error())
		note += "; the answer could not be kept"
	} else {
		why += "; the answer is kept at " + kept
		note += "; the answer is kept at " + kept
	}
	// A file set aside as the verdict was being filed, which the refused write
	// did not record.
	if p.aside != "" {
		note += "; " + p.aside
	}
	p.sent = true
	note += "; " + connectedWays(p.runID, p.at.lane, ConnectedHeld, true) + theirs
	why += theirs
	marked, err := p.mark(ConnectedSent, func(c *ConnectedPlace) {
		c.Status, c.Why, c.Kept = ConnectedHeld, why, kept
	}, note)
	if err != nil || !marked {
		return nil, err
	}
	out.Status, out.Why = ConnectedHeld, why
	return out, nil
}

// file writes the return and records its verdict as the validate stage's
// verifier records a host's, in one write under the run's lock.
func (p *placeCall) file(out *ConnectedResult, reported, facts string, body []byte) (*ConnectedResult, error) {
	def, ok := p.steps.lookup(StageValidate)
	if !ok || def.Verify == nil {
		return nil, errors.New("the validate stage's verifier is not built in this abcd")
	}
	refused := ""
	verdict := ""
	filed := false
	err := p.save(func(root *os.Root, st *State) (bool, error) {
		refused, verdict, filed, p.aside = "", "", false, ""
		li, vi, ok := p.at.find(st)
		if !ok {
			return false, nil
		}
		lane := st.Lanes[li]
		v := ownValidator(&lane, vi)
		if !p.mine(v.Connected, ConnectedSent) {
			return false, nil
		}
		now := p.o.now()
		before := "before the connected review was filed"
		if out.Codex {
			before = "before the Codex review was filed"
		}
		rel, dir, err := moveAside(p.root, st, lane, p.at.ret, now, before)
		if err != nil {
			return false, err
		}
		if rel != "" {
			p.aside = asideSentence(out.Codex, rel, dir)
			st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: string(StageValidate), Note: p.aside})
		}
		if err := fsutil.EnsureRealDirAll(p.root, path.Dir(p.at.ret), dirPerm); err != nil {
			return false, err
		}
		if err := fsutil.CreateExclusiveIn(root, filepath.ToSlash(p.at.ret), body, filePerm); err != nil {
			return false, fmt.Errorf("writing %s: %w", p.at.ret, err)
		}
		aw := v.await()
		route := &runner.RouteRecord{Asked: connectedRouteName, Ran: connectedRouteName, Model: reported}
		if out.Codex {
			route.Asked, route.Ran = runner.Codex, runner.Codex
		}
		c := Context{RepoRoot: p.root, RunDir: runRel(st.RunID), State: *st, Now: now, Await: &aw, Route: route, connectedReturn: body}
		if err := def.Verify(c, &lane, p.at.ret); err != nil {
			rf, ok := AsRefusal(err)
			if !ok {
				return false, errors.Join(err, root.Remove(p.at.ret))
			}
			refused = rf.Reason
			return false, root.Remove(p.at.ret)
		}
		v = &lane.Validation[len(lane.Validation)-1].Validators[vi]
		v.Route = route
		place := *v.Connected
		place.Status, place.Why = ConnectedFiled, ""
		place.Profile, place.WaitingSince = "", nil
		v.Connected = &place
		switch cfg := p.cr.Runners; {
		case out.Codex:
			st.madeBy(now, lane.ID, p.at.ret, runner.Codex)
		case cfg != nil && cfg.PersonRoute(v.Role).Runner == runner.Codex:
			why := "the connected model takes this place of the role: provider " + out.Provider + ", " + out.Model
			u := unmade(now, p.at.round, v.Role, p.at.ret, why, connectedRouteName)
			u.note = fmt.Sprintf("round %d: the %s was routed to codex, which was not asked (%s); its return at %s", p.at.round, v.Role, why, p.at.ret)
			st.nameUnmade(lane.ID, *u)
		}
		verdict, filed = v.Verdict, true
		note := fmt.Sprintf("round %d: the connected review by provider %s (%s) is filed at %s; the reviewer saw only what it was sent", p.at.round, out.Provider, facts, p.at.ret)
		if out.Codex {
			note = fmt.Sprintf("round %d: the Codex review (%s) is filed at %s; codex was sent the change and not the repository", p.at.round, facts, p.at.ret)
		}
		if n := validationNote(lane, p.at.ret); n != "" {
			note += "; " + n
		}
		st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: string(StageValidate), Note: note})
		lane.Refused = nil
		st.Lanes[li] = lane
		st.UpdatedAt = now
		if renewed := renewReservation(p.root, st, now, nil); renewed != "" {
			p.aside = joinNext(p.aside, renewed)
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	if refused != "" {
		if out.Codex {
			return p.codexUnusable(out, out.Role, runner.ReasonInvalid, "codex's answer is no review: the loop refuses the return it makes",
				p.words("", refused), string(body))
		}
		return p.hold(out, "the loop refused the return the answer makes", p.words("", refused), facts, string(body))
	}
	if !filed {
		// The round moved on while the answer was on its way.
		return nil, nil
	}
	out.Status, out.Why, out.Verdict = ConnectedFiled, "", verdict
	return out, nil
}
