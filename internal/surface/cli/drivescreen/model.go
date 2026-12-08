package drivescreen

// model.go is the drive as the display knows it (spc-2611251805244246 step 5,
// "The model, the outcomes and the plain lines"): the latest state, the
// counts, and one Run per issue the drive has touched, each with its stages,
// each stage's rounds, the lane's last activity, its wait, its events and,
// where it is the person's, what is asked and the command.
//
// The package knows nothing of the loop, so the model takes two values of its
// own, which the surface fills from the loop's: an Event from each
// loop.DriveEvent, field for field, and a State from each loop.DriveState.
// Model.Apply takes an event and Model.Set a state; nothing else changes the
// model, and nothing the screen shows is computed from anything but these two.
//
// What each drawing step takes from it:
//
//   - The card (step 6): Model.Current, the lane in hand, nil between lanes,
//     and Model.More, the other issues of its bundle; on the Run, Title (or
//     the Issue where it has none) with its short id through Model.IDs, Lane
//     and Opened for the header; DoneStages with each Stage.Took; LatestFailed
//     for the red line and its count of earlier failed rounds; Running with
//     Activity (shown only where its At is not before the running round's
//     Start) for the spinner's line; Wait for a wait's line; Mark for the
//     header's mark.
//   - An outcome (step 6): Change.Outcome from Apply says the run has just
//     reached its outcome; the Run's Mark, Title, Outcome, PR, Took, Retries,
//     Ask and Cause say what the two lines hold.
//   - The bars (step 7): Model.State with State.Line and State.Mark for the
//     status bar's state part, Model.Counts for its middle and its yours
//     count.
//   - The region (step 7) takes lines and nothing of the model.
//   - The closing summary (step 7): Model.Runs with each Run's outcome, then
//     Model.Yours, each with its whole Issue, Ask and Command; Model.Start and
//     Model.Last for how long the drive ran.
//
// The model stores every text as it was handed over: masking is done where a
// text is drawn (Frame.Mask, Fit, Cut), so there is one mask and one measure.
// Text an agent or an issue wrote (a title, a cause, a finding, an ask) is
// untrusted and is never drawn but through them.

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Kind is what an event is: one of the kinds below, as the loop names them.
// A kind this package does not know is kept and drawn by its cause.
type Kind string

// The kinds of event a drive hands over.
const (
	KindJudged       Kind = "judged"
	KindOpened       Kind = "opened"
	KindTook         Kind = "took"
	KindStageStarted Kind = "stage-started"
	KindStageDone    Kind = "stage-done"
	KindRoundFailed  Kind = "round-failed"
	KindRoundNotRun  Kind = "round-not-run"
	KindActivity     Kind = "activity"
	KindStillRunning Kind = "still-running"
	KindWait         Kind = "wait"
	KindResumed      Kind = "resumed"
	KindLanded       Kind = "landed"
	KindMerged       Kind = "merged"
	KindHandedBack   Kind = "handed-back"
	KindHeldBack     Kind = "held-back"
	KindPassedOver   Kind = "passed-over"
	KindSetAside     Kind = "set-aside"
	KindStopping     Kind = "stopping"
	KindNote         Kind = "note"
	// KindAgentCall is one call of an agent a lane's stage made, which the
	// opened run counts and no line shows: it goes to the log alone.
	KindAgentCall Kind = "agent-call"
)

// Event is one thing the drive says, as the surface hands it over from the
// loop's typed event, field for field. Every field is empty or zero where the
// event has none. Its fields carry no JSON names: a fixture names each by the
// field's name in lower case, which encoding/json matches.
type Event struct {
	// At is when the event happened. A terminal shows it on this machine's
	// clock, in At's location; plain lines write it in UTC.
	At   time.Time
	Kind Kind
	// Issue and Run are whole ids; Lane, Stage and Round say where in the run
	// the event is; Role is the agent's role in the stage.
	Issue, Run, Lane, Stage string
	Round                   int
	Role                    string
	// Title is the issue's title, on an opening and a take-over, and on any
	// event of an issue no lane opened for (a hand-back or a hold at the
	// judgement), so its outcome is not named by its id alone.
	Title string
	// Over tells a take-over of another's lane (true) from a take-up of this
	// drive's own, on a took event.
	Over bool
	// PR is the pull request's number, on a landing and a merge.
	PR int
	// Wait is how long a wait will last, and Until its named end, zero for
	// none.
	Wait  time.Duration
	Until time.Time
	// Cause is the clause the drive itself wrote, with whole ids: every short
	// form takes it.
	Cause string
	// Findings are a failed round's findings as the loop recorded them.
	Findings []string
	// Ask and Command are what is asked of the person and the one command for
	// it, on a hand-back or a hold.
	Ask, Command string
	// Activity is the kind of step the agent took, on an activity event.
	Activity string
	// Eligible and Opened are the drain's counts, on a judgement and an
	// opening.
	Eligible, Opened int
	// Detail is what follows the cause in the sentence, and Host is set where
	// it is a host session's words. No line of this package reads either: the
	// log takes the whole Sentence instead, which the loop composes without a
	// Detail marked Host.
	Detail string
	Host   bool
	// Acts is set where a person may have to act; Quiet for an event that is
	// no line of its own at a terminal.
	Acts, Quiet bool
	// Sentence is the full sentence, for the log; the note kind's short form.
	Sentence string
}

// Lanes are the drive's lane counts as the state carries them.
type Lanes struct {
	Done       int `json:"done"`
	InFlight   int `json:"in_flight"`
	SetAside   int `json:"set_aside"`
	HandedBack int `json:"handed_back"`
}

// State is the drive's state as the surface hands it over from
// loop.DriveState. Its JSON names are the stored state's, so a fixture or a
// state file reads into either.
type State struct {
	// Word is working, waiting, stalled or stopped.
	Word string `json:"state"`
	// Since is when the state began; Until the wait's named end, zero for
	// none.
	Since time.Time `json:"since"`
	Until time.Time `json:"until"`
	// On is the issue and its stage, or the thing outside the drive; Do the
	// one act open to a person, "" for none.
	On    string `json:"on"`
	Do    string `json:"do"`
	Lanes Lanes  `json:"lanes"`
	// Written is when the loop wrote the value.
	Written time.Time `json:"written"`
	// Line, where the surface sets it, is the state's line as the loop
	// composes it (loop.DriveLine) at a time, with no on part: the status
	// bar takes its state part from it under the Unicode glyphs, so the bar
	// and the loop's line are one composition. Nil is StateLine's own.
	Line func(now time.Time) string `json:"-"`
	// StopAfter is the ask to stop after the lane in hand
	// (spc-2611251808081374, "Stopping after the lane in hand"): who set it
	// and when, nil while none is set. The status bar reads it.
	StopAfter *StopAfter `json:"stop_after,omitempty"`
}

// StopAfter is a stop after the lane in hand as the state carries it: its
// source, one of the loop's closed list (keys, interrupt, app), and when it
// was set.
type StopAfter struct {
	Source string    `json:"source"`
	At     time.Time `json:"at"`
}

// Outcome is what became of a run's issue: OutcomeNone while it is in hand.
type Outcome int

// The outcomes of a run.
const (
	OutcomeNone Outcome = iota
	OutcomeLanded
	OutcomeMerged
	OutcomeHandedBack
	OutcomeHeld
	OutcomePassedOver
	OutcomeSetAside
)

var outcomeWords = [...]string{"in-hand", "landed", "merged", "handed-back", "held", "passed-over", "set-aside"}

// String is the outcome's word, for a test or a log.
func (o Outcome) String() string {
	if o < 0 || int(o) >= len(outcomeWords) {
		return "unknown"
	}
	return outcomeWords[o]
}

// RoundState is where a round of a stage stands.
type RoundState int

// The states of a round.
const (
	RoundRunning RoundState = iota
	RoundPassed
	RoundFailed
	// RoundNotRun is a round whose agent did not run.
	RoundNotRun
	// RoundStopped is a round still running when its run reached its
	// outcome, which ended it with no verdict.
	RoundStopped
)

var roundWords = [...]string{"running", "passed", "failed", "not-run", "stopped"}

// String is the round state's word.
func (s RoundState) String() string {
	if s < 0 || int(s) >= len(roundWords) {
		return "unknown"
	}
	return roundWords[s]
}

// Round is one round of a stage.
type Round struct {
	// N is the round's number, from 1.
	N int
	// loop is the number the loop names the round by, where it differs from
	// N: a round that did not run, started again under its own number, is a
	// new round drawn as the stage's next (Stage.round). 0 is N.
	loop       int
	Start, End time.Time
	State      RoundState
	// Note is what a passed round's event said; Reason why a round failed or
	// did not run; Findings a failed round's findings.
	Note, Reason string
	Findings     []string
}

// Stage is one stage of a run, with its rounds in order.
type Stage struct {
	Name   string
	Rounds []*Round
}

// last is the stage's last round, nil where it has none.
func (s *Stage) last() *Round {
	if len(s.Rounds) == 0 {
		return nil
	}
	return s.Rounds[len(s.Rounds)-1]
}

// Done reports whether the stage's last round passed.
func (s *Stage) Done() bool {
	r := s.last()
	return r != nil && r.State == RoundPassed
}

// Took is the summed time of the stage's ended rounds.
func (s *Stage) Took() time.Duration {
	var d time.Duration
	for _, r := range s.Rounds {
		if !r.Start.IsZero() && !r.End.IsZero() && r.End.After(r.Start) {
			d += r.End.Sub(r.Start)
		}
	}
	return d
}

// Activity is the last step a lane's agent took: its kind, from the runner's
// closed list, and when. Only the latest by time is kept.
type Activity struct {
	At    time.Time
	Stage string
	Kind  string
}

// later reports whether a is later than b: by its time, and of two at one
// instant by its stage, then its kind, so which of the two is kept does not
// depend on which came first.
func (a Activity) later(b Activity) bool {
	if !a.At.Equal(b.At) {
		return a.At.After(b.At)
	}
	if a.Stage != b.Stage {
		return a.Stage > b.Stage
	}
	return a.Kind > b.Kind
}

// Wait is a wait the drive is in: since At, until its named end where it has
// one, else for how long the loop said, and why.
type Wait struct {
	At, Until time.Time
	For       time.Duration
	Stage     string
	Cause     string
}

// Run is one issue the drive has touched, from its first event on.
type Run struct {
	// Issue is the whole issue id; Title its title as an event carried it;
	// Run and Lane the latest run id and lane that worked it.
	Issue, Title, Run, Lane string
	// Taken is set where the lane was taken over or up, and Over where it was
	// another's.
	Taken, Over bool
	// First is the time of the earliest event applied to the run, which
	// orders the runs; Opened when its lane opened (zero for an issue no lane
	// opened for); Ended when it reached its outcome.
	First, Opened, Ended time.Time
	Outcome              Outcome
	// PR is the pull request's number once it landed.
	PR int
	// Ask and Command are what is asked of the person and the command for it,
	// on a hand-back or a hold; Cause the clause of the event that gave the
	// run its outcome; Sentence that event's full sentence, for the log and
	// the yours file.
	Ask, Command, Cause, Sentence string
	Stages                        []*Stage
	// Activity is the lane's last activity; Wait the wait it is in, nil for
	// none.
	Activity Activity
	Wait     *Wait
	// Recent are the lane's last RecentActivities activities, oldest first,
	// which an opened run lists.
	Recent []Activity
	// Events are the run's events but its activities, in time order, ties in
	// the order they came.
	Events []Event
}

// Name is how the run is named on a line: its title, or its whole issue id
// where no event carried a title.
func (r *Run) Name() string {
	if r.Title != "" {
		return r.Title
	}
	if r.Issue != "" {
		return r.Issue
	}
	return r.Run
}

// InHand reports whether the run has no outcome yet.
func (r *Run) InHand() bool { return r.Outcome == OutcomeNone }

// Yours reports whether the run is the person's: handed back or held.
func (r *Run) Yours() bool { return r.Outcome == OutcomeHandedBack || r.Outcome == OutcomeHeld }

// Took is how long the run took from its lane's opening (its first event
// where no lane opened) to its outcome; zero while it is in hand.
func (r *Run) Took() time.Duration {
	start := r.Opened
	if start.IsZero() {
		start = r.First
	}
	if r.Ended.IsZero() || !r.Ended.After(start) {
		return 0
	}
	return r.Ended.Sub(start)
}

// Retries is how many rounds were repeated: each stage's rounds past its
// first, summed.
func (r *Run) Retries() int {
	n := 0
	for _, s := range r.Stages {
		n += max(0, len(s.Rounds)-1)
	}
	return n
}

// Mark is the state the run shows: done, or retried where rounds were
// repeated, once landed or merged; yours once handed back or held; waiting
// once set aside, since a lane set aside is tried again; not started once
// passed over; and, in hand, waiting in a wait and running otherwise.
func (r *Run) Mark() Mark {
	switch r.Outcome {
	case OutcomeLanded, OutcomeMerged:
		if r.Retries() > 0 {
			return MarkRetried
		}
		return MarkDone
	case OutcomeHandedBack, OutcomeHeld:
		return MarkYours
	case OutcomeSetAside:
		return MarkWaiting
	case OutcomePassedOver:
		return MarkNotStarted
	}
	if r.Wait != nil {
		return MarkWaiting
	}
	return MarkRunning
}

// DoneStages are the stages whose last round passed, in order.
func (r *Run) DoneStages() []*Stage {
	var out []*Stage
	for _, s := range r.Stages {
		if s.Done() {
			out = append(out, s)
		}
	}
	return out
}

// Running is the stage whose last round is running and that round, or nils.
func (r *Run) Running() (*Stage, *Round) {
	for i := len(r.Stages) - 1; i >= 0; i-- {
		if l := r.Stages[i].last(); l != nil && l.State == RoundRunning {
			return r.Stages[i], l
		}
	}
	return nil, nil
}

// LatestFailed is the latest round that failed, by its end, with its stage,
// and how many rounds failed before it; nils and 0 where none failed.
func (r *Run) LatestFailed() (*Stage, *Round, int) {
	var st *Stage
	var rd *Round
	n := 0
	for _, s := range r.Stages {
		for _, x := range s.Rounds {
			if x.State != RoundFailed {
				continue
			}
			n++
			if rd == nil || !x.End.Before(rd.End) {
				st, rd = s, x
			}
		}
	}
	return st, rd, max(0, n-1)
}

// stage is the run's stage named name, added where it has none.
func (r *Run) stage(name string) *Stage {
	for _, s := range r.Stages {
		if s.Name == name {
			return s
		}
	}
	s := &Stage{Name: name}
	r.Stages = append(r.Stages, s)
	return s
}

// round is the stage's round the loop names n, added where it has none.
// Round 0 is the last round, or round 1 where there is none; starting puts a
// new round after the last instead. The loop starts a role its runner did not
// start again under the same round's number, so a start of a round that did
// not run is a new attempt: a round of its own, drawn as the stage's next,
// which the loop's later events of n then find.
func (s *Stage) round(n int, starting bool) *Round {
	if n <= 0 {
		if l := s.last(); l != nil && !starting {
			return l
		}
		n = len(s.Rounds) + 1
	}
	var found *Round
	for _, x := range s.Rounds {
		if x.named(n) {
			found = x
		}
	}
	if found != nil && !(starting && found.State == RoundNotRun) {
		return found
	}
	x := &Round{N: n}
	if found != nil {
		x.N, x.loop = s.last().N+1, n
	}
	s.Rounds = append(s.Rounds, x)
	return x
}

// named reports whether the loop names x by n.
func (x *Round) named(n int) bool {
	if x.loop != 0 {
		return x.loop == n
	}
	return x.N == n
}

// Counts are the drive's counts as the model knows them.
type Counts struct {
	// Eligible is what the drain counted at its latest judgement; Taken the
	// issues the drive has touched; Queued the eligible ones it has not.
	Eligible, Taken, Queued int
	// Landed counts the runs landed or merged, InHand those with no outcome,
	// Yours those handed back or held, SetAside and PassedOver the rest.
	Landed, InHand, Yours, SetAside, PassedOver int
}

// Model is the drive as the display knows it. The zero value is an empty
// drive, ready for Apply and Set.
type Model struct {
	// State is the latest state Set was handed, and HasState whether there
	// was one.
	State    State
	HasState bool
	// Eligible and Opened are the drain's counts at its latest judgement and
	// opening.
	Eligible, Opened int
	// Candidates is the count of eligible issues the drive started on, which
	// the status bar names while the drain judges and no lane has opened.
	Candidates int
	// Start and Last are the times of the earliest and the latest event or
	// state the model was handed.
	Start, Last time.Time
	// Runs are the issues the drive has touched, ordered by their first
	// event, and those first seen at one instant by their issue id.
	Runs []*Run
	// Events are the drive's own events, about no run (a judgement, a note,
	// a stop, a wait of the whole drive), in time order.
	Events []Event
	// Wait is a wait of the whole drive, nil for none.
	Wait *Wait
	// IDs are the issue ids the drive has shown, so their short forms are
	// told apart (dcn-2612021739040334). A run id is never shortened.
	IDs IDs
	// leads is each run id's lead: the run first seen with that id, which an
	// event naming only the run id is filed under. It is pinned when the id
	// is first seen, so a later opening of the same bundle at the same
	// instant, which may sort before it, never takes the lead from it.
	leads map[string]*Run
	// retired are run ids a reopen under a new run id left behind: a late
	// event naming only one of them is the drive's own, and never files into
	// the reopened run.
	retired map[string]bool
}

// Change is what one event changed: the run it was applied to (nil for the
// drive's own), and whether that run has just reached its outcome, which a
// terminal and plain lines then write as the outcome's two lines.
type Change struct {
	Run     *Run
	Outcome bool
}

// Apply applies e to the model and says what changed. An event about a run
// the model does not know opens one, so none is dropped. An activity is kept
// as its run's last activity, the latest by time; every other event is kept
// in its run's events, or the drive's, in time order. So quiet events handed
// over in another order leave the same model.
func (m *Model) Apply(e Event) Change {
	m.saw(e.At)
	if e.Kind == KindJudged {
		m.Eligible = e.Eligible
	}
	if e.Issue == "" && e.Run != "" && m.retired[e.Run] {
		// A late event of a run id a reopen left behind: kept, about no run.
		m.Events = insertEvent(m.Events, e)
		return Change{}
	}
	r := m.find(e)
	if r == nil {
		switch e.Kind {
		case KindWait:
			m.Wait = &Wait{At: e.At, Until: e.Until, For: e.Wait, Cause: e.Cause}
		case KindResumed:
			m.Wait = nil
		}
		m.Events = insertEvent(m.Events, e)
		return Change{}
	}
	if r.First.IsZero() || e.At.Before(r.First) {
		r.First = e.At
		m.order()
	}
	if e.Issue != "" {
		m.IDs.Add(e.Issue)
		if e.Issue != r.Issue {
			r.Issue = e.Issue
			// The issue is the order's tie-break among runs first seen at
			// one instant, so a run that learns its issue takes its place by
			// it.
			m.order()
		}
	}
	if e.Title != "" {
		r.Title = e.Title
	}
	if e.Kind == KindActivity {
		a := Activity{At: e.At, Stage: e.Stage, Kind: e.Activity}
		if r.Activity.At.IsZero() || a.later(r.Activity) {
			r.Activity = a
		}
		r.Recent = recentWith(r.Recent, a)
		return Change{Run: r}
	}
	r.Events = insertEvent(r.Events, e)
	return Change{Run: r, Outcome: m.applyToRun(r, e)}
}

// RecentActivities is how many of a lane's last activities a run keeps.
const RecentActivities = 3

// recentWith is rs with a added in time order, the oldest past
// RecentActivities dropped, so activities handed over in another order keep
// the same list.
func recentWith(rs []Activity, a Activity) []Activity {
	rs = append(rs, a)
	sort.SliceStable(rs, func(i, j int) bool { return rs[j].later(rs[i]) })
	if len(rs) > RecentActivities {
		rs = append([]Activity(nil), rs[len(rs)-RecentActivities:]...)
	}
	return rs
}

// AgentCalls is how many agent calls r's stage made since since: the calls of
// the running round, where since is its start.
func (r *Run) AgentCalls(since time.Time) int {
	n := 0
	for _, e := range r.Events {
		if e.Kind == KindAgentCall && !e.At.Before(since) {
			n++
		}
	}
	return n
}

// retried reports whether e is the work of r's lane tried again after r was
// set aside or passed over: a loud event of the lane's work (an opening or
// a took, a stage's start or end, a round's, a wait) under r's run, later than r's
// end. A quiet event never takes a run back, so the order of the quiet
// events alone never changes the model; a hand-back, a hold and a landing
// stay where they are.
func (r *Run) retried(e Event) bool {
	if r.Outcome != OutcomeSetAside && r.Outcome != OutcomePassedOver || e.Quiet || !e.At.After(r.Ended) {
		return false
	}
	if e.Run != "" && r.Run != "" && e.Run != r.Run {
		return false
	}
	switch e.Kind {
	case KindOpened, KindTook, KindStageStarted, KindStageDone, KindRoundFailed, KindRoundNotRun, KindWait:
		return true
	}
	return false
}

// applyToRun applies e to r and reports whether r has just reached its
// outcome.
func (m *Model) applyToRun(r *Run, e Event) bool {
	if r.retried(e) {
		// The drive tries a lane set aside or passed over again under the
		// same run id: its work takes the run back in hand, keeping its
		// stages, so the card shows it and its end is said.
		r.Outcome, r.Ended, r.Wait = OutcomeNone, time.Time{}, nil
		r.Cause, r.Sentence = "", ""
	}
	switch e.Kind {
	case KindOpened, KindTook:
		if e.Run != "" && r.Run != "" && e.Run != r.Run && !r.InHand() {
			// A lane set aside or passed over is opened again: a new run of
			// the same issue starts afresh, keeping nothing of the outcome
			// it had but its events.
			r.Outcome, r.Ended, r.Stages, r.Wait, r.Activity, r.Recent = OutcomeNone, time.Time{}, nil, nil, Activity{}, nil
			r.Opened, r.PR = time.Time{}, 0
			r.Ask, r.Command, r.Cause, r.Sentence = "", "", "", ""
			m.retire(r)
		}
		if e.Run != "" {
			r.Run = e.Run
			m.pin(r)
		}
		if e.Lane != "" {
			r.Lane = e.Lane
		}
		if r.Opened.IsZero() || e.At.Before(r.Opened) {
			r.Opened = e.At
		}
		m.Opened = max(m.Opened, e.Opened)
		if e.Kind == KindTook {
			r.Taken, r.Over = true, e.Over
		}
		return false
	}
	if e.Run != "" && r.Run == "" {
		r.Run = e.Run
		m.pin(r)
	}
	if e.Lane != "" && r.Lane == "" {
		r.Lane = e.Lane
	}
	switch e.Kind {
	case KindStageStarted:
		x := r.stage(e.Stage).round(e.Round, true)
		x.Start, x.State = e.At, RoundRunning
		r.Wait = nil
	case KindStageDone:
		x := r.stage(e.Stage).round(e.Round, false)
		x.End, x.State, x.Note = e.At, RoundPassed, e.Cause
	case KindRoundFailed:
		x := r.stage(e.Stage).round(e.Round, false)
		x.End, x.State, x.Reason, x.Findings = e.At, RoundFailed, e.Cause, e.Findings
	case KindRoundNotRun:
		x := r.stage(e.Stage).round(e.Round, false)
		x.End, x.State, x.Reason = e.At, RoundNotRun, e.Cause
		if e.Wait > 0 || !e.Until.IsZero() {
			// The loop's wait on a role its runner did not start is this one
			// event: the lane is in that wait.
			r.Wait = &Wait{At: e.At, Until: e.Until, For: e.Wait, Stage: e.Stage, Cause: e.Cause}
		}
	case KindWait:
		r.Wait = &Wait{At: e.At, Until: e.Until, For: e.Wait, Stage: e.Stage, Cause: e.Cause}
	case KindResumed:
		r.Wait = nil
	case KindLanded:
		return r.end(e, OutcomeLanded)
	case KindMerged:
		return r.end(e, OutcomeMerged)
	case KindHandedBack:
		return r.end(e, OutcomeHandedBack)
	case KindHeldBack:
		return r.end(e, OutcomeHeld)
	case KindPassedOver:
		return r.end(e, OutcomePassedOver)
	case KindSetAside:
		return r.end(e, OutcomeSetAside)
	}
	return false
}

// end gives r the outcome o from e, and reports whether r had none before:
// a merge after a landing changes the outcome and is not said again. A
// hand-back or a hold always takes e's ask, command, cause and sentence.
func (r *Run) end(e Event, o Outcome) bool {
	first := r.InHand()
	if r.Yours() && (o == OutcomeSetAside || o == OutcomePassedOver) {
		// A run handed back or held stays the person's while that stands: a
		// set-aside or a pass after it leaves it on the yours list.
		return false
	}
	if laid := r.Outcome == OutcomeSetAside || r.Outcome == OutcomePassedOver; laid && o != OutcomeSetAside && o != OutcomePassedOver && e.At.After(r.Ended) {
		// The lane tried again under the same run id reached its outcome:
		// a lane set aside at its landing lands with no work said between.
		first = true
	}
	r.Outcome = o
	if e.PR != 0 {
		r.PR = e.PR
	}
	if first || o == OutcomeHandedBack || o == OutcomeHeld {
		// A hand-back or a hold says what is asked now, whatever outcome
		// came before it and whatever run id it came under, so no earlier
		// ask or command outlives it.
		r.Ask, r.Command, r.Cause, r.Sentence = e.Ask, e.Command, e.Cause, e.Sentence
	}
	if !first {
		return false
	}
	r.Ended, r.Wait = e.At, nil
	for _, s := range r.Stages {
		if l := s.last(); l != nil && l.State == RoundRunning {
			l.End, l.State = e.At, RoundStopped
		}
	}
	return true
}

// find is the run e is about, opened where the model has none, or nil for an
// event about no run. An event naming an issue finds that issue's run, or the
// one an earlier event opened for its run id before any named the issue; one
// naming only a run finds the first run of that id, the lead of a bundle; one
// naming only a lane finds the run in hand on it.
func (m *Model) find(e Event) *Run {
	switch {
	case e.Issue != "":
		if r := m.Find(e.Issue); r != nil {
			return r
		}
		if e.Run != "" {
			for _, r := range m.Runs {
				if r.Issue == "" && r.Run == e.Run {
					return r
				}
			}
		}
	case e.Run != "":
		if r := m.leads[e.Run]; r != nil {
			return r
		}
		for _, r := range m.Runs {
			if r.Run == e.Run {
				return r
			}
		}
	case e.Lane != "":
		for i := len(m.Runs) - 1; i >= 0; i-- {
			if r := m.Runs[i]; r.InHand() && r.Lane == e.Lane {
				return r
			}
		}
	default:
		return nil
	}
	r := &Run{Issue: e.Issue, Run: e.Run, Lane: e.Lane, First: e.At}
	m.Runs = append(m.Runs, r)
	m.pin(r)
	m.order()
	return r
}

// retire drops r's pinned lead before it is reopened under a new run id, and
// marks the old id retired, so a late event naming only the old id is not
// filed into the reopened run.
func (m *Model) retire(r *Run) {
	if r.Run == "" {
		return
	}
	if m.leads[r.Run] == r {
		delete(m.leads, r.Run)
	}
	for _, o := range m.Runs {
		if o != r && o.Run == r.Run {
			return
		}
	}
	if m.retired == nil {
		m.retired = map[string]bool{}
	}
	m.retired[r.Run] = true
}

// pin makes r its run id's lead where that id has none yet.
func (m *Model) pin(r *Run) {
	if r.Run == "" {
		return
	}
	delete(m.retired, r.Run)
	if m.leads[r.Run] != nil {
		return
	}
	if m.leads == nil {
		m.leads = map[string]*Run{}
	}
	m.leads[r.Run] = r
}

// order keeps the runs ordered by their first event, and runs first seen at
// one instant by their issue, then their run id, then their lane, so the
// order does not depend on which event came first.
func (m *Model) order() {
	sort.SliceStable(m.Runs, func(i, j int) bool {
		a, b := m.Runs[i], m.Runs[j]
		if !a.First.Equal(b.First) {
			return a.First.Before(b.First)
		}
		if a.Issue != b.Issue {
			return a.Issue < b.Issue
		}
		if a.Run != b.Run {
			return a.Run < b.Run
		}
		return a.Lane < b.Lane
	})
}

// insertEvent is es with e after every event not later than it, but a quiet
// event goes before the events of its instant that are not: a quiet event
// ends what came before (a round done, failed or not run, a wait over), and
// the loop sends that end before it starts what follows, so the order of the
// quiet events alone never changes a run's events.
func insertEvent(es []Event, e Event) []Event {
	i := len(es)
	for i > 0 && (es[i-1].At.After(e.At) || e.Quiet && !es[i-1].Quiet && es[i-1].At.Equal(e.At)) {
		i--
	}
	es = append(es, Event{})
	copy(es[i+1:], es[i:])
	es[i] = e
	return es
}

// saw widens the model's span to t.
func (m *Model) saw(t time.Time) {
	if t.IsZero() {
		return
	}
	if m.Start.IsZero() || t.Before(m.Start) {
		m.Start = t
	}
	if t.After(m.Last) {
		m.Last = t
	}
}

// Set takes s as the drive's latest state and reports whether its word, its
// on part or its act changed, which plain lines write as a state line.
func (m *Model) Set(s State) bool {
	changed := !m.HasState || s.Word != m.State.Word || s.On != m.State.On || s.Do != m.State.Do
	m.State, m.HasState = s, true
	m.saw(s.Written)
	return changed
}

// Find is the run of the whole issue id issue, nil for none.
func (m *Model) Find(issue string) *Run {
	for _, r := range m.Runs {
		if r.Issue == issue {
			return r
		}
	}
	return nil
}

// Current is the lane in hand, the card's run: the latest run in hand that
// has opened a lane, or, where it shares its run id with other runs in hand
// (a bundle), its lead: the run first seen with that id while it is in hand,
// else the first of them. Nil between lanes.
func (m *Model) Current() *Run {
	for i := len(m.Runs) - 1; i >= 0; i-- {
		r := m.Runs[i]
		if !r.InHand() || r.Run == "" && r.Lane == "" {
			continue
		}
		if r.Run != "" {
			if lead := m.leads[r.Run]; lead != nil && lead.InHand() {
				return lead
			}
			for _, lead := range m.Runs[:i] {
				if lead.InHand() && lead.Run == r.Run {
					return lead
				}
			}
		}
		return r
	}
	return nil
}

// More is how many other runs in hand share r's run id: the issues of its
// bundle the card says there are more of.
func (m *Model) More(r *Run) int {
	if r == nil || r.Run == "" {
		return 0
	}
	n := 0
	for _, o := range m.Runs {
		if o != r && o.InHand() && o.Run == r.Run {
			n++
		}
	}
	return n
}

// Yours are the runs that are the person's, handed back or held, in order.
func (m *Model) Yours() []*Run {
	var out []*Run
	for _, r := range m.Runs {
		if r.Yours() {
			out = append(out, r)
		}
	}
	return out
}

// Counts counts the model's runs.
func (m *Model) Counts() Counts {
	c := Counts{Eligible: m.Eligible, Taken: len(m.Runs)}
	for _, r := range m.Runs {
		switch r.Outcome {
		case OutcomeNone:
			c.InHand++
		case OutcomeLanded, OutcomeMerged:
			c.Landed++
		case OutcomeHandedBack, OutcomeHeld:
			c.Yours++
		case OutcomeSetAside:
			c.SetAside++
		case OutcomePassedOver:
			c.PassedOver++
		}
	}
	c.Queued = max(0, c.Eligible-c.Taken)
	return c
}

// Mark is the mark the status bar shows for the state: running while
// working, waiting while waiting, yours while stalled or stopped with an act
// named, done once stopped with none, and not started for a word this package
// does not know.
func (s State) Mark() Mark {
	switch s.Word {
	case "working":
		return MarkRunning
	case "waiting":
		return MarkWaiting
	case "stalled":
		return MarkYours
	case "stopped":
		if strings.TrimSpace(s.Do) != "" {
			return MarkYours
		}
		return MarkDone
	}
	return MarkNotStarted
}

// StateLine is the state as one line in f, the form loop.DriveLine composes:
// `<word> <elapsed> · on <what> · you: <act>`, the on part left out where the
// state names nothing, and, where there is no act, "nothing to do" while
// working or waiting and "needs a look" while stalled or stopped. The elapsed
// time is DriveLine's, whole minutes and then hours and minutes, measured at
// now. Under the Unicode glyphs the line is DriveLine's byte for byte; under
// the ASCII glyphs its separators are f's. Every value is masked.
func (f Frame) StateLine(s State, now time.Time) string {
	var d time.Duration
	if !s.Since.IsZero() {
		d = now.Sub(s.Since)
	}
	line := strings.TrimSpace(f.Mask(s.Word)) + " " + stateElapsed(d)
	if on := strings.TrimSpace(f.Mask(s.On)); on != "" {
		line += f.Sep() + "on " + on
	}
	act := strings.TrimSpace(f.Mask(s.Do))
	switch {
	case act != "":
	case s.Word == "stalled" || s.Word == "stopped":
		act = "needs a look"
	default:
		act = "nothing to do"
	}
	return line + f.Sep() + "you: " + act
}

// stateElapsed is the state's elapsed time as loop.DriveLine writes it:
// whole minutes under an hour (40m), hours and minutes from there (2h44m).
func stateElapsed(d time.Duration) string {
	m := max(int(d/time.Minute), 0)
	if m < 60 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%dh%02dm", m/60, m%60)
}
