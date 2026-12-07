package drivescreen

// plain.go is the drive as plain lines (spc-2611251805244246 step 5; criteria
// 4a, 5e and 6), written where no region is redrawn: output that is no
// terminal, input that is not that terminal, TERM dumb or unset, and the
// plain look. One line per event, quiet ones included: the UTC time, the
// whole id, and the event's short form composed from its fields. An outcome
// follows as its two lines with the ASCII mark and its word, and a state line
// follows each change of the state's word, its on part or its act.
//
// No short form is made by cutting or matching a sentence, but the note
// kind's, which is its sentence; none takes the event's Detail, so a host
// session's words (a step's Next, a refusal's Remedy) never reach a plain
// line. Every line is masked whole, so no byte below 0x20 reaches the output
// and the drive writes no escape byte in the plain look
// (dcn-2612022215599599).
//
// The lines do not depend on the window, the look or the colour rung: every
// function here draws in the frame's plain form (plainFrame), which keeps
// only the locale, so a pipe and the plain look at a terminal write the same
// bytes.

import (
	"fmt"
	"strconv"
	"strings"
)

// Plain writes a drive as plain lines: each event and state is applied to
// Model, and the lines it makes are returned for the caller to write. A nil
// Model is a new one.
type Plain struct {
	Frame Frame
	Model *Model
}

// model is p's model, made where it has none.
func (p *Plain) model() *Model {
	if p.Model == nil {
		p.Model = &Model{}
	}
	return p.Model
}

// Apply applies e to p's model and returns its plain lines: the event's line,
// then the run's two outcome lines where e has just given it its outcome.
func (p *Plain) Apply(e Event) []string {
	ch := p.model().Apply(e)
	out := []string{p.Frame.PlainEvent(e)}
	if ch.Outcome && ch.Run != nil {
		out = append(out, p.Frame.PlainOutcome(ch.Run)...)
	}
	return out
}

// Set takes s as p's model's state and returns its state line where its word,
// its on part or its act changed, and nothing otherwise.
func (p *Plain) Set(s State) []string {
	if !p.model().Set(s) {
		return nil
	}
	return []string{p.Frame.PlainState(s)}
}

// plainFrame is f as plain lines draw in it: no window, the plain look and
// so the ASCII glyphs, and f's locale, which says whether foreign text past
// ASCII is kept or masked.
func plainFrame(f Frame) Frame { return Frame{Look: LookPlain, UTF8: f.UTF8} }

// PlainEvent is e's plain line: its UTC time, its whole issue id (its run id
// where it names no issue, nothing where it names neither), and its short
// form, masked whole.
func (f Frame) PlainEvent(e Event) string {
	f = plainFrame(f)
	line := f.Clock(e.At) + " "
	if id := e.Issue; id != "" {
		line += id + " "
	} else if e.Run != "" {
		line += e.Run + " "
	}
	return f.Mask(line + f.shortForm(e))
}

// shortForm is e's short form, composed from its fields.
func (f Frame) shortForm(e Event) string {
	cause := func(s string) string {
		if e.Cause != "" {
			return s + ": " + e.Cause
		}
		return s
	}
	where := func(s string) string { return joinWords(e.Stage, s) }
	round := func(s string) string {
		r := ""
		if e.Round > 0 {
			r = "round " + strconv.Itoa(e.Round)
		}
		return joinWords(e.Stage, r, s)
	}
	switch e.Kind {
	case KindJudged:
		return fmt.Sprintf("judged: %d eligible", e.Eligible)
	case KindOpened, KindTook:
		verb := "opened"
		if e.Kind == KindTook {
			verb = "taken up"
			if e.Over {
				verb = "taken over"
			}
		}
		s := joinWords(e.Lane, verb)
		if e.Run != "" {
			s += ", " + e.Run
		}
		if e.Title != "" {
			s += ": " + e.Title
		}
		return s
	case KindStageStarted:
		return round("started")
	case KindStageDone:
		return cause(round("done"))
	case KindRoundFailed:
		return cause(round("failed"))
	case KindRoundNotRun:
		return cause(round("did not run"))
	case KindStillRunning:
		return cause(round("still running"))
	case KindActivity:
		s := e.Stage
		if s == "" {
			s = "activity"
		}
		return s + ": " + e.Activity
	case KindWait:
		s := cause(where("paused"))
		switch {
		case !e.Until.IsZero():
			s += "; resumes about " + f.Clock(e.Until)
		case e.Wait > 0:
			s += "; looks again in " + Elapsed(e.Wait)
		}
		return s
	case KindResumed:
		return where("resumed")
	case KindLanded:
		if e.PR != 0 {
			return fmt.Sprintf("landed: pull request #%d queued to merge", e.PR)
		}
		return "landed"
	case KindMerged:
		if e.PR != 0 {
			return fmt.Sprintf("merged: pull request #%d", e.PR)
		}
		return "merged"
	case KindHandedBack:
		return cause("handed back")
	case KindHeldBack:
		return cause("held back")
	case KindPassedOver:
		return cause("passed over")
	case KindSetAside:
		return cause("set aside")
	case KindStopping:
		return cause("stopping")
	case KindNote:
		if e.Sentence != "" {
			return e.Sentence
		}
		return e.Cause
	}
	return cause(string(e.Kind))
}

// joinWords is the words that are not empty, a space between each.
func joinWords(words ...string) string {
	var out []string
	for _, w := range words {
		if w != "" {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// PlainOutcome is r's outcome as its two plain lines: the ASCII mark, its
// word and the run's name; then, starting beneath the name, what became of
// the issue: for a landing its pull request, how long it took and how many
// rounds were repeated; for a hand-back or a hold the drive's word for it and
// what is asked; for a lane set aside or passed over why. Both are masked whole and never cut.
func (f Frame) PlainOutcome(r *Run) []string {
	f = plainFrame(f)
	var mark strings.Builder
	for _, s := range f.MarkSpans(r.Mark()) {
		mark.WriteString(s.Text)
	}
	lead := mark.String() + " "
	return []string{
		f.Mask(lead + r.Name()),
		f.Mask(strings.Repeat(" ", f.Columns(lead)) + outcomeWhat(r)),
	}
}

// outcomeWhat is the second line of r's outcome, before it is indented.
func outcomeWhat(r *Run) string {
	with := func(s, c string) string {
		if c != "" {
			return s + ": " + c
		}
		return s
	}
	switch r.Outcome {
	case OutcomeLanded, OutcomeMerged:
		s := "landed in " + Elapsed(r.Took())
		if r.PR != 0 {
			s = fmt.Sprintf("PR #%d: %s", r.PR, s)
		}
		switch n := r.Retries(); {
		case n == 1:
			s += ", 1 retry"
		case n > 1:
			s += fmt.Sprintf(", %d retries", n)
		}
		return s
	case OutcomeHandedBack, OutcomeHeld:
		// The drive's own word leads, so text it did not write never stands
		// alone under the title, where it could pass for the drive's.
		word := "handed back"
		if r.Outcome == OutcomeHeld {
			word = "held"
		}
		if r.Ask != "" {
			return word + ": " + r.Ask
		}
		return with(word, r.Cause)
	case OutcomeSetAside:
		return with("set aside", r.Cause)
	case OutcomePassedOver:
		return with("passed over", r.Cause)
	}
	return "in hand"
}

// PlainState is s's state line: the UTC time it was written and `state: `
// with its line (Frame.StateLine) as it read then, masked whole.
func (f Frame) PlainState(s State) string {
	f = plainFrame(f)
	return f.Mask(f.Clock(s.Written) + " state: " + f.StateLine(s, s.Written))
}
