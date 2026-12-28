package loop

// driveevent.go is what the loop hands a drive's surface for each line it says
// (spc-2611251805244246 step 4): a typed event, so the surface draws its card,
// its outcomes and its plain lines from fields, and never reads one back out of
// a sentence. The loop decides what an event is and which of its words are a
// host session's; it formats nothing for a window.
//
// terminal.say stays the one choke point and hands a note; the sites whose
// event needs a field hand it whole. Where TerminalOptions.Event is set each
// event goes to it and none to Say; where it is nil Say gets the event's
// Sentence, the line of before, unless the event is quiet.
//
// Every string an event carries is masked as a terminal line, whoever wrote
// it, and no Command is ever composed from text an agent or an issue wrote:
// only from the route's kind and a whole, validated id.

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The kinds of DriveEvent.
const (
	// EventJudged: the drain's judgement of an issue was taken.
	EventJudged = "judged"
	// EventOpened: a lane was opened.
	EventOpened = "opened"
	// EventTook: a lane was taken over (Over) or taken up again.
	EventTook = "took"
	// EventStageStarted: an agent of a lane, or its preflight, started.
	EventStageStarted = "stage-started"
	// EventStageDone: a lane's stage was done.
	EventStageDone = "stage-done"
	// EventRoundFailed: a review round did not pass. Quiet.
	EventRoundFailed = "round-failed"
	// EventRoundNotRun: the drive waits on a role its runner did not start.
	EventRoundNotRun = "round-not-run"
	// EventActivity: what a lane's agent last did. Quiet.
	EventActivity = "activity"
	// EventStillRunning: an agent's call or a preflight is still running.
	EventStillRunning = "still-running"
	// EventWait: the drive waits.
	EventWait = "wait"
	// EventResumed: the drive moved after a wait. Quiet.
	EventResumed = "resumed"
	// EventLanded: a lane's landing was done.
	EventLanded = "landed"
	// EventMerged: a merged lane was finished.
	EventMerged = "merged"
	// EventHandedBack: an issue was handed back to a person.
	EventHandedBack = "handed-back"
	// EventHeldBack: an issue was held back, its judge not answering.
	EventHeldBack = "held-back"
	// EventPassedOver: an issue or lane was passed over for a person.
	EventPassedOver = "passed-over"
	// EventSetAside: a lane was set aside, to be tried again.
	EventSetAside = "set-aside"
	// EventStopping: the drive stops.
	EventStopping = "stopping"
	// EventNote: any other line, which is its Sentence.
	EventNote = "note"
	// EventAgentCall: an agent of a lane's stage ran once. Quiet where a drive
	// hands its events on: the run's screen counts it and the log says it.
	EventAgentCall = "agent-call"
	// EventVerdict: one reviewer of a review round returned its verdict,
	// quietly: a screen draws each reviewer on a row of its own.
	EventVerdict = "verdict"
)

// Where a lane's landing stands, as DriveEvent.Landing names it.
const (
	// LandingReview: the lane is at its landing with nothing pushed: its
	// records prepared, committed and reviewed.
	LandingReview = "review"
	// LandingOpen: its pull request is open and not armed to merge.
	LandingOpen = "open"
	// LandingQueued: its pull request is armed to merge, in the merge queue
	// or waiting on its checks.
	LandingQueued = "queued"
	// LandingDropped: its pull request is not in the merge queue and will not
	// merge unaided (ParkedDropped): the queue dropped it and the watch did not
	// arm it again, its head moved, or the watch's toggle or its requeue of a
	// stuck entry left it disarmed. A stuck entry refused past its bound, still
	// in the queue, is not, nor is a requeue that lost the network.
	LandingDropped = "dropped"
)

// landingOf is where lane l's landing stands, "" for a lane with no landing.
func landingOf(l Lane) string {
	switch {
	case l.Landing == nil:
		return ""
	case l.Landing.Armed:
		return LandingQueued
	case l.PR != 0:
		return LandingOpen
	}
	return LandingReview
}

// DriveEventKinds is every kind a DriveEvent carries.
var DriveEventKinds = []string{EventJudged, EventOpened, EventTook, EventStageStarted, EventStageDone, EventRoundFailed,
	EventRoundNotRun, EventActivity, EventStillRunning, EventWait, EventResumed, EventLanded, EventMerged, EventHandedBack,
	EventHeldBack, EventPassedOver, EventSetAside, EventStopping, EventNote, EventAgentCall, EventVerdict}

// DriveStagePreflight is the Stage of a lane's preflight, which runs in the
// drive's own checkout before its landing and is no stage of the run.
const DriveStagePreflight = "preflight"

// DriveEvent is one line the loop says, as fields. Its values are plain, so a
// surface that cannot import the loop maps them; every string is masked for a
// terminal line, and each is empty or zero where the event has none.
type DriveEvent struct {
	// At is when the loop said it, Kind one of DriveEventKinds.
	At   time.Time
	Kind string
	// Issue, Run and Lane are what the event is about. Stage is the lane's
	// stage, as the run names it (worktree, brief, implement, validate, land)
	// or DriveStagePreflight. Round is the round of a stage that has rounds:
	// 1 for implement, the review round for validate, so a fix implementer
	// started in validate's round n is Role implementer, Stage validate,
	// Round n, which a surface may show as implement's round n+1. Role is the
	// agent's role.
	Issue, Run, Lane, Stage string
	Round                   int
	Role                    string
	// Title is the issue's title, read from the move's own plan or from the
	// run's lane: on a judgement, an opening, a take, a hand-back and a hold.
	// One that cannot be read, or that is only the id, is none.
	Title string
	// Over is true on a take-over of a run a stop halted, false on a take-up
	// of a lane a drive let go.
	Over bool
	// PR is the pull request's number, on a landing and a merge, and on any
	// event of a lane whose pull request is open.
	PR int
	// Landing is where the lane's landing stands, on an event of a lane at
	// its landing (landingOf), the landing's own review rounds included, and
	// LandingDropped on the note of one the merge queue dropped; "" for a
	// lane not at its landing.
	Landing string
	// Passed is true on a verdict that lets the lane advance.
	Passed bool
	// Wait is how long a wait will last, Until its named end where it has one.
	Wait  time.Duration
	Until time.Time
	// Cause is the clause the drive gives for the line, with whole ids. It may
	// hold text the loop read rather than wrote, masked: a runner's stderr on a
	// round not run, a reason read from a record on a set-aside or an issue
	// passed over. It is not trusted wording; a surface shows it as text.
	Cause string
	// Findings are a failed round's located findings, each as the loop
	// recorded them: the reviewer's role and the file and line cited.
	Findings []string
	// Ask is what is asked of a person, on a hand-back, a hold and an issue
	// passed over, and Command the one command for it, composed from the
	// route's kind and a whole, validated id, "" where none can be.
	Ask, Command string
	// Activity is the kind of step an agent took (runner.ActivityKinds).
	Activity string
	// Eligible is the issues the move's plan found eligible, and Opened the
	// lanes the drain has opened, on a judgement and an opening.
	Eligible, Opened int
	// Detail is what follows the cause, and Host is true where it is a step's
	// Next or a remedy written for a host session (driveAct.shown): the
	// Sentence then leaves it out.
	Detail string
	Host   bool
	// Acts is true where a person may have to act; Quiet true for an event
	// that is no line of its own at a terminal, which Say is never handed.
	Acts, Quiet bool
	// Sentence is the full sentence for the log; "" on a quiet event the log
	// is not to write, such as an activity within a minute of the last one
	// written.
	Sentence string
	// Full is a note's sentence whole where Sentence leaves out the words
	// written for a host session (Detail), for the log to keep; "" where
	// Sentence is whole.
	Full string
}

// driveEvents is what a terminal keeps for its events.
type driveEvents struct {
	// mu makes each hand-off, to Event or Say, one at a time: the loop says
	// its lines from its own goroutine, a renewal tick from another and an
	// agent's activity from the runner's. It guards logged and call too.
	mu sync.Mutex
	// logged is when an activity's sentence was last given for the log.
	logged time.Time
	// call is the call in flight, as its start's event named it, which the
	// line saying it still runs carries.
	call DriveEvent
	// pending is what the site of a wait knows of it that its reason does not
	// say, taken by the next wait said (sayWait); waited says a wait was said
	// since the drive last moved; failed names each round said failed. Each is
	// the loop goroutine's own.
	pending *DriveEvent
	waited  bool
	failed  map[string]bool
	// verdicts names each reviewer's verdict said (sayVerdicts).
	verdicts map[string]bool
}

// emit hands e on: to Event where it is set, else its Sentence to Say unless
// it is quiet. Every string is masked first.
func (t *terminal) emit(e DriveEvent) {
	if e.At.IsZero() {
		e.At = t.now()
	}
	e = hostFreeNoteEvent(maskEvent(e))
	t.ev.mu.Lock()
	defer t.ev.mu.Unlock()
	switch {
	case t.o.Event != nil:
		t.o.Event(e)
	case !e.Quiet && t.o.Say != nil:
		t.o.Say(e.Sentence)
	}
}

// maskEvent is e with every string masked as one terminal line, the home
// redacted.
func maskEvent(e DriveEvent) DriveEvent {
	for _, s := range []*string{&e.Kind, &e.Issue, &e.Run, &e.Lane, &e.Stage, &e.Role, &e.Title, &e.Cause, &e.Ask,
		&e.Command, &e.Activity, &e.Detail} {
		*s = driveText(*s)
	}
	if e.Findings != nil {
		f := make([]string, len(e.Findings))
		for i, s := range e.Findings {
			f[i] = driveText(s)
		}
		e.Findings = f
	}
	e.Sentence = termsafe.SanitizeLine(fsutil.RedactHome(e.Sentence))
	if e.Full != "" {
		e.Full = termsafe.SanitizeLine(fsutil.RedactHome(e.Full))
	}
	return e
}

// hostFreeNoteEvent is e, where it is a note, with the parts of its sentence
// that name a host session's command left out (hostFreeNote): they are its
// Host detail, and Full keeps the note whole for the log. Every event the
// terminal says passes here (emit, sayBeforeStart), whatever site wrote it,
// so no line a drive says names one: of any other kind, a wait's or a
// stop's among them, the cause its sentence says is judged the same way, as
// its site composed it. An event a site has already filtered (Host set)
// passes as it is.
func hostFreeNoteEvent(e DriveEvent) DriveEvent {
	if e.Host || e.Sentence == "" {
		return e
	}
	if e.Kind != EventNote {
		if e.Cause == "" || !strings.Contains(e.Sentence, e.Cause) {
			return e
		}
		if said, detail, host := hostFreeNote(e.Cause); host {
			if e.Detail != "" {
				detail = e.Detail + "; " + detail
			}
			e.Full, e.Sentence = e.Sentence, strings.Replace(e.Sentence, e.Cause, said, 1)
			e.Cause, e.Detail, e.Host = said, detail, true
		}
		return e
	}
	if said, detail, host := hostFreeNote(e.Sentence); host {
		e.Full, e.Sentence, e.Detail, e.Host = e.Sentence, said, detail, true
	}
	return e
}

// hostDetail reports whether a's words are a host session's and so stay out
// of a sentence: words there are that the drive's state would not show.
func hostDetail(a driveAct) bool {
	return strings.TrimSpace(a.Words) != "" && a.shown() == ""
}

// hostReason is what a line says in place of a reason that names a host
// session's command, the reason itself kept as the event's Host detail.
const hostReason = "a reason written for a host session"

// hostWords is text, read from a record or a route, as a line may say it:
// where it names a host session's command (hostOnlyVerbs), hostReason, with
// the text as a Host detail; otherwise the text as it stands. The text is
// judged as the line would show it, masked and with each run of spaces one,
// so a tab or a doubled space cannot split a host session's command.
func hostWords(text string) (said, detail string, host bool) {
	if hostDetail(driveAct{Words: strings.Join(strings.Fields(driveText(text)), " "), Person: true}) {
		return hostReason, text, true
	}
	return text, "", false
}

// hostFreeErr is err as a line may say it: a refusal whose remedy names a
// host session's command is said short of its remedy, as stopOn says one,
// with the remedy as the Host detail; any other error whose words name one
// is said as hostReason, its words the detail (hostWords).
func hostFreeErr(err error) (said, detail string, host bool) {
	if r, ok := AsRefusal(err); ok && hostDetail(driveAct{Words: r.Remedy, Person: true}) {
		short := strings.TrimSuffix(r.Error(), "; remedy: "+r.Remedy)
		if _, _, again := hostWords(short); !again {
			return short, r.Remedy, true
		}
	}
	return hostWords(err.Error())
}

// HostFree is a line of the drive's log as a screen may show it: the parts
// naming a host session's command left out, as hostFreeNote leaves them out
// of every line the drive says. The log keeps the whole note (Full); a view
// of the log on the drive's own screen reads it through this.
func HostFree(line string) string {
	said, _, _ := hostFreeNote(line)
	return said
}

// splitUnquoted is s split at sep, but for a sep inside a text %q quoted: cut
// there, a note could lose the opening quote and say the rest as abcd's own
// words. A quote that never closes, as in a line the log view has cut, runs to
// the end of s.
func splitUnquoted(s, sep string) []string {
	var parts []string
	from, quoted := 0, false
	for i := 0; i < len(s); i++ {
		switch {
		case quoted && s[i] == '\\':
			i++
		case s[i] == '"':
			quoted = !quoted
		case !quoted && strings.HasPrefix(s[i:], sep):
			parts = append(parts, s[from:i])
			from = i + len(sep)
			i = from - 1
		}
	}
	return append(parts, s[from:])
}

// hostFreeNote is a note, clauses joined by "; " and their parts by ", ", as
// a line may say it: each part naming a host session's command
// (hostOnlyVerbs) is left out, with the parts after it that hang on it, and
// the parts left out are the Host detail; a text in quotes is one part, left
// out or kept whole (splitUnquoted),
// so the line keeps what a person may act on; hostReason where nothing is
// left (hostWords).
func hostFreeNote(note string) (said, detail string, host bool) {
	if _, _, h := hostWords(note); !h {
		return note, "", false
	}
	// held is each part left out, with the parts that hang on it, gathered
	// and joined once at the end: a line of many parts costs time in
	// proportion to its length.
	var keep []string
	var held [][]string
	for _, clause := range splitUnquoted(note, "; ") {
		var parts []string
		dropped := false
		for _, part := range splitUnquoted(clause, ", ") {
			if _, _, h := hostWords(part); h {
				held = append(held, []string{part})
				dropped = true
				continue
			}
			if dropped {
				// A part after a dropped one stands alone where a joining
				// word begins it, the word left out; any other goes on from
				// the dropped part (what it names, a condition on it) and is
				// left out with it.
				joined := false
				for _, join := range []string{"and ", "or ", "then "} {
					if rest, ok := strings.CutPrefix(part, join); ok {
						part, joined = rest, true
						break
					}
				}
				if !joined {
					held[len(held)-1] = append(held[len(held)-1], part)
					continue
				}
			}
			dropped = false
			parts = append(parts, part)
		}
		if len(parts) > 0 {
			keep = append(keep, strings.Join(parts, ", "))
		}
	}
	said = strings.Join(keep, "; ")
	if _, _, h := hostWords(said); h || strings.TrimSpace(said) == "" {
		return hostReason, note, true
	}
	joined := make([]string, len(held))
	for i, h := range held {
		joined[i] = strings.Join(h, ", ")
	}
	return said, strings.Join(joined, "; "), true
}

// routeWord is w, a hand-back's kind or where it came from, where it is one
// word of the loop's own kinds and sources (lowercase letters and hyphens,
// as every kind, rule and source is), and other otherwise: a stored route's
// word cannot carry a command onto a line, since a host session's command
// holds a space.
func routeWord(w, other string) string {
	if w == "" || len(w) > 40 {
		return other
	}
	for _, r := range w {
		if (r < 'a' || r > 'z') && r != '-' {
			return other
		}
	}
	return w
}

// sayBeforeStart says line before the drive's terminal exists, as emit would:
// to Event as a note where it is set, else to Say.
func sayBeforeStart(o TerminalOptions, line string) {
	e := hostFreeNoteEvent(maskEvent(DriveEvent{At: o.Options.now(), Kind: EventNote, Sentence: line}))
	switch {
	case o.Event != nil:
		o.Event(e)
	case o.Say != nil:
		o.Say(e.Sentence)
	}
}

// roundsFailed says each lane of runID's failed round, once each, before
// the lane's issue is handed back: a round recorded on a step the drive did
// not say is said here rather than lost.
func (t *terminal) roundsFailed(runID string) {
	run, read := t.typedRun(runID)
	if !read {
		return
	}
	for _, l := range run.Lanes {
		t.sayRoundFailed(runID, l)
	}
}

// waitEvent notes what the next wait said is, beyond its reason: its kind,
// what it is about, and a host session's detail.
func (t *terminal) waitEvent(e DriveEvent) {
	t.ev.pending = &e
}

// stepNext is the reason a wait at runID's lane gives where the step's result
// names only its Next, cause in the drive's own words: a step's Next is
// written for a host session (it names `abcd implement receipt` or
// `abcd implement step`), so it is the wait's Detail, marked Host, and never
// its reason. The run's record keeps what the Next was made from.
func (t *terminal) stepNext(runID string, res StepResult, cause string) string {
	p := DriveEvent{Kind: EventWait, Run: runID, Lane: res.Lane, Cause: cause}
	if hostDetail(driveAct{Words: res.Next}) {
		p.Detail, p.Host = res.Next, true
	}
	t.waitEvent(p)
	if !p.Host {
		return cause + ": " + res.Next
	}
	return cause
}

// drainNext is the reason a wait after a move gives: the move's Next as it
// stands, or, where it names a host session's command, the Next with the
// parts naming one left out (hostFreeNote), they the wait's Detail and the
// whole Next its Full for the log; cause where nothing else is left. A
// drain's Next may be a person's act at a terminal, so only the parts naming
// a host session's command are kept out, and the person's act stays said.
func (t *terminal) drainNext(res DrainResult, cause string) string {
	said, detail, host := hostFreeNote(res.Next)
	if !host {
		return res.Next
	}
	if said == hostReason {
		said = cause
	}
	t.waitEvent(DriveEvent{Kind: EventWait, Cause: said, Detail: detail, Host: true, Full: res.Next})
	return said
}

// moveCause is a move's wait in the drive's own words: what it waits on and
// its named end.
func moveCause(res DrainResult) string {
	on, until, _ := moveWaitOn(res)
	if until.IsZero() {
		return "the drain waits on " + on
	}
	return fmt.Sprintf("the drain waits on %s until %s", on, until.UTC().Format(time.RFC3339))
}

// planTitle is id's title as the move's plan read it from the issue's record
// (capture.DrainVerdict.Title, which the judgement reads too), "" where the
// plan does not hold it.
func planTitle(res DrainResult, id string) string {
	for _, v := range res.Dispositions {
		if recordid.SameID(v.ID, id) {
			return titleOf(v.Title, id)
		}
	}
	return ""
}

// titleOf is title as an event's, "" where it is empty or only the id.
func titleOf(title, id string) string {
	t := strings.TrimSpace(title)
	if t == "" || t == id {
		return ""
	}
	return t
}

// eligibleOf counts the issues the move's plan found eligible.
func eligibleOf(res DrainResult) int {
	n := 0
	for _, v := range res.Dispositions {
		if v.Outcome == capture.DrainEligible {
			n++
		}
	}
	return n
}

// laneRunOf is the run of the move's lane carrying id, "" for none.
func laneRunOf(res DrainResult, id string) string {
	for _, l := range res.Lanes {
		if recordid.SameID(l.Issue, id) || slices.Contains(l.Bundle, id) {
			return l.RunID
		}
	}
	return ""
}

// issueCommand is the one command a person reads an issue's state and next
// move with, "" where id is no whole issue id.
func issueCommand(id string) string {
	if !validIssueKey(id) {
		return ""
	}
	return "abcd " + id
}

// handBackAsk is what a hand-back asks of a person, by its route's kind, and
// the one command for it: the draft's on a promotion whose draft is a whole
// intent id, else the issue's. No word of the route's question, reason, rule
// or home is in either.
func handBackAsk(r DrainRoute) (ask, command string) {
	switch r.Route {
	case RoutePromoted:
		ask = askPromoted
		if recordid.ValidIntentID(r.Draft) {
			return ask, "abcd " + r.Draft
		}
	case RouteDecisionRecord:
		ask = askDecisionRecord
	case RouteRule:
		ask = askRule
	case RouteHome:
		ask = askHome
	default:
		ask = askLook
	}
	return ask, issueCommand(r.Issue)
}

// The asks a drive's event puts to a person: a hand-back's by its route's kind
// (handBackAsk), a hold's on a judge that did not answer, and a pass's. These,
// and a stuck or closed lane's (handback_lane.go), are the only words an
// event's Ask carries.
const (
	askPromoted       = "a look at the intent draft it was promoted to"
	askDecisionRecord = "a decision record, on a rule of trust or safety"
	askRule           = "a person's call, by the drain's rule"
	askHome           = "a decision, where it belongs"
	askLook           = "a person's look"
	askUnjudged       = "a look at the issue, which its judge did not judge"
	askPassedOver     = "a person's look at the issue"
)

// DriveAsk reports whether ask is one of the asks a drive's event puts to a
// person, word for word: what a reader of something the drive kept holds an
// ask to, as it holds an outcome to the drive's words.
func DriveAsk(ask string) bool {
	switch ask {
	case askPromoted, askDecisionRecord, askRule, askHome, askLook, askUnjudged, askPassedOver,
		askStuckPreflight, askStuckPreflightBefore, askStuckPreflightFinal, askStuckFinal, askStuckHold, askStuckMinutes, askStuckRefused, askStuckOther, askClosed, askStuckElsewhere:
		return true
	}
	return false
}

// judgedCause is what a judgement came to, in the drive's words.
func judgedCause(j DrainJudgement) string {
	switch {
	case !j.Applied:
		return "its answer was not applied"
	case j.Answer == JudgementYes:
		return "handed back before any lane opened"
	}
	return "its lane may open"
}

// laneRound is the round of stage s on lane l: 1 for implement, the latest
// review round for validate (1 before any), 0 for a stage with no rounds.
func laneRound(l Lane, s Stage) int {
	switch s {
	case StageImplement:
		return 1
	case StageValidate:
		if n := len(l.Validation); n > 0 {
			return l.Validation[n-1].Round
		}
		return 1
	}
	return 0
}

// laneOf is the lane of st named id, ok false for none.
func laneOf(st State, id string) (Lane, bool) {
	for _, l := range st.Lanes {
		if l.ID == id {
			return l, true
		}
	}
	return Lane{}, false
}

// typedRun is runID's state where the drive hands typed events, read for the
// fields its lines do not carry; ok false where it hands none or the state
// cannot be read. A drive that hands only lines reads nothing more than
// before.
func (t *terminal) typedRun(runID string) (State, bool) {
	if t.o.Event == nil || !ValidRunID(runID) {
		return State{}, false
	}
	st, err := ReadState(t.repoRoot, runID)
	return st, err == nil
}

// setCall keeps the event of the call in flight for the line saying it still
// runs.
func (t *terminal) setCall(e DriveEvent) {
	t.ev.mu.Lock()
	defer t.ev.mu.Unlock()
	t.ev.call = e
}

// notRun is the wait on role of runID's lane laneID, whose runner did not
// start it: it names the lane's stage and round as the role's start names
// them (startCall), so the drive marks that round as not run, never a round
// of no stage.
func (t *terminal) notRun(runID, laneID, role string) DriveEvent {
	e := DriveEvent{Kind: EventRoundNotRun, Run: runID, Lane: laneID, Role: role}
	if run, ok := t.typedRun(runID); ok {
		e.Issue = run.Key
		if l, ok := laneOf(run, laneID); ok {
			e.Stage, e.Round = string(l.Stage), laneRound(l, l.Stage)
		}
	}
	return e
}

// resumed says, quietly, that the drive moved after a wait it said: e is the
// EventResumed its caller composed.
func (t *terminal) resumed(e DriveEvent) {
	if !t.ev.waited {
		return
	}
	t.ev.waited = false
	e.Quiet, e.Sentence = true, "resumed after the wait"
	t.emit(e)
}

// failedRound is lane l's latest review round, where every validator of it
// has returned and one did not pass: the roles that did not, in order, and
// their located findings as the loop recorded them.
func failedRound(l Lane) (round int, roles, findings []string, ok bool) {
	if len(l.Validation) == 0 {
		return 0, nil, nil, false
	}
	r := l.Validation[len(l.Validation)-1]
	for _, v := range r.Validators {
		if v.Verdict == "" {
			return 0, nil, nil, false
		}
		if v.Pass {
			continue
		}
		roles = append(roles, v.Role)
		for _, f := range v.Findings {
			findings = append(findings, fmt.Sprintf("%s: %s:%d", v.Role, f.File, f.Line))
		}
	}
	return r.Round, roles, findings, len(roles) > 0
}

// sayVerdicts says, once each and quietly, every verdict a reviewer of lane
// l's latest review round has returned: its role, the round, whether it
// passed and its located findings.
func (t *terminal) sayVerdicts(runID string, l Lane) {
	if len(l.Validation) == 0 {
		return
	}
	r := l.Validation[len(l.Validation)-1]
	for _, v := range r.Validators {
		if v.Verdict == "" {
			continue
		}
		key := fmt.Sprintf("%s %s %d %s %d", runID, l.ID, r.Round, v.Role, v.Reviewer)
		if t.ev.verdicts[key] {
			continue
		}
		if t.ev.verdicts == nil {
			t.ev.verdicts = map[string]bool{}
		}
		t.ev.verdicts[key] = true
		var findings []string
		for _, f := range v.Findings {
			findings = append(findings, fmt.Sprintf("%s: %s:%d", v.Role, f.File, f.Line))
		}
		t.emit(DriveEvent{Kind: EventVerdict, Issue: l.Key, Run: runID, Lane: l.ID, Stage: string(StageValidate), Round: r.Round, Role: v.Role,
			Landing: landingOf(l), Cause: v.Verdict, Passed: v.Pass, Findings: findings, Quiet: true,
			Sentence: fmt.Sprintf("%s %s: the %s returned %s on validate round %d", runID, l.ID, v.Role, v.Verdict, r.Round)})
	}
}

// sayRoundFailed says, once and quietly, that lane l of runID's latest review
// round did not pass.
func (t *terminal) sayRoundFailed(runID string, l Lane) {
	round, roles, findings, ok := failedRound(l)
	if !ok {
		return
	}
	key := fmt.Sprintf("%s %s %d", runID, l.ID, round)
	if t.ev.failed[key] {
		return
	}
	if t.ev.failed == nil {
		t.ev.failed = map[string]bool{}
	}
	t.ev.failed[key] = true
	cause := fmt.Sprintf("the %s did not pass", strings.Join(roles, " and the "))
	t.emit(DriveEvent{Kind: EventRoundFailed, Issue: l.Key, Run: runID, Lane: l.ID, Stage: string(StageValidate), Round: round, Landing: landingOf(l),
		Role: roles[0], Cause: cause, Findings: findings, Quiet: true,
		Sentence: fmt.Sprintf("%s %s: validate round %d failed: %s", runID, l.ID, round, cause)})
}

// sayTook says a lane's reservation is held again: taken over (over) from a
// stop that halted it, or taken up after a drive let it go.
func (t *terminal) sayTook(run State, over bool) {
	verb := "took up"
	if over {
		verb = "took over"
	}
	e := DriveEvent{Kind: EventTook, Over: over, Issue: run.Key, Run: run.RunID,
		Sentence: fmt.Sprintf("%s %s, run %s: its reservation is held again", verb, run.Key, run.RunID)}
	if i := run.current(); i >= 0 {
		l := run.Lanes[i]
		e.Lane, e.Stage, e.Title, e.Landing, e.PR = l.ID, string(l.Stage), titleOf(l.StepTitle, run.Key), landingOf(l), l.PR
	}
	t.emit(e)
}

// activity hands on, quietly, a step a lane's agent took, as the runner read
// it: a kind from the closed list, never a word of the agent's. Its sentence is
// given for the log at most once a minute. It may be called from the runner's
// goroutine, and once after its launch has returned.
func (t *terminal) activity(run, lane, role string, a runner.Activity) {
	if !slices.Contains(runner.ActivityKinds, a.Kind) {
		return
	}
	at := a.At
	if at.IsZero() {
		at = t.now()
	}
	e := DriveEvent{At: at, Kind: EventActivity, Run: run, Lane: lane, Role: role, Activity: string(a.Kind), Quiet: true}
	t.ev.mu.Lock()
	if t.ev.logged.IsZero() || at.Sub(t.ev.logged) >= time.Minute {
		t.ev.logged = at
		e.Sentence = fmt.Sprintf("%s %s: the %s %s", run, lane, role, a.Kind)
	}
	t.ev.mu.Unlock()
	t.emit(e)
}

// activityLost notes, quietly, what a launch's activity callback was not
// handed whole; nothing where it lost nothing.
func (t *terminal) activityLost(run, lane, role string, lost runner.ActivityLoss) {
	n := lost.Panicked + lost.Overflowed + lost.Abandoned
	if n == 0 {
		return
	}
	t.emit(DriveEvent{Kind: EventNote, Run: run, Lane: lane, Role: role, Quiet: true,
		Sentence: fmt.Sprintf("%s %s: %d step(s) the %s took were not shown (%d panicked, %d overflowed, %d abandoned)",
			run, lane, n, role, lost.Panicked, lost.Overflowed, lost.Abandoned)})
}

// activityRequest asks req's runner for what its agent does, where a drive
// takes it (RunnerActivity), and returns the launch's own count of what was
// lost, fresh and zero, nil where none is asked: a launch refused before it
// starts leaves it zero, and it is read only once the dispatch has returned
// (activityDone).
func (o Options) activityRequest(req *runner.Request, run, lane, role string) *runner.ActivityLoss {
	if o.RunnerActivity == nil {
		return nil
	}
	on := o.RunnerActivity
	req.OnActivity = func(a runner.Activity) { on(run, lane, role, a) }
	lost := new(runner.ActivityLoss)
	req.ActivityLost = lost
	return lost
}

// activityDone tells RunnerActivityLost what the launch lost, once its
// dispatch has returned.
func (o Options) activityDone(lost *runner.ActivityLoss, run, lane, role string) {
	if lost != nil && o.RunnerActivityLost != nil {
		o.RunnerActivityLost(run, lane, role, *lost)
	}
}
