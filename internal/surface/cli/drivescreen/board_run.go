package drivescreen

// board_run.go is one run, opened from the board (board.go):
//
//	  abcd drain  run 8041
//
//	  05-intent names the phase plan as the canonical
//	  build order; 08-abcd orders by build next's picks.
//	  iss-2610262038041 > lane 1 > 1m
//
//	  ✓ worktree   0s
//	  ✓ brief      0s
//	  ⠏ implement  1m   5 agent calls
//	  · validate        precheck, two reviewers
//	  · land            pull request, merge queue
//
//	  Last
//	    08:38  edited a file
//	    08:39  ran a command
//
//	  ⎋ back  l this run's log  s stop this run
//
// The title is wrapped, never cut, so the person reads it whole. Each stage
// done is green with how long it took; the one running is blue with the
// spinner, how long it has run and how many agent calls it made; a wait is
// yellow; what is to come is grey with what it does. An ended run says how it
// ended under its stages: landed with its pull request, or stopped with why.
// While a stop of the run is asked, the key line asks to confirm it.

import (
	"strconv"
	"strings"
	"time"
)

// stageAbout is what a stage still to come does, said beside it.
var stageAbout = map[string]string{
	"validate": "precheck, two reviewers",
	"land":     "pull request, merge queue",
}

// RunView is how an opened run is drawn: the spinner's frame, and whether a
// stop of the run waits on the person's confirm, or was asked and waits on
// the lane's next step.
type RunView struct {
	Spin       int
	Confirming bool
	Stopping   bool
}

// laneWords is a lane id as a line says it: `lane-1` as `lane 1`.
func laneWords(lane string) string {
	if n, ok := strings.CutPrefix(lane, "lane-"); ok && n != "" {
		return "lane " + n
	}
	return lane
}

// RunLines is the run of issue in m opened at now, or the board's title alone
// where m has no such run.
func (f Frame) RunLines(m *Model, issue string, now time.Time, v RunView) []Line {
	r := m.Find(issue)
	if r == nil {
		return f.fitAll([]Line{boardTitle([]Span{{"run", roleGrey}}), {}, f.keysLine([2]string{"⎋", "back"})})
	}
	short := f.ShortID(&m.IDs, r.Issue)
	out := []Line{boardTitle([]Span{{"run " + short, roleGrey}}), {}}
	width := f.Room() - f.Columns(boardIndent)
	if f.Plain() {
		width = 1 << 20
	}
	for _, l := range f.Wrap(r.Name(), max(8, width)) {
		out = append(out, Line{{boardIndent, Style{}}, {l, roleBright}})
	}
	id := Line{{boardIndent, Style{}}, {f.Mask(r.Issue), roleGrey}}
	if r.Lane != "" {
		id = append(id, joiner(), Span{laneWords(r.Lane), roleRunning})
	}
	age := r.Took()
	if r.InHand() && !r.Opened.IsZero() {
		age = now.Sub(r.Opened)
	}
	id = append(id, joiner(), Span{boardAge(age), roleGrey})
	out = append(out, id, Line{})
	out = append(out, f.stageLines(r, now, v.Spin)...)
	if !r.InHand() {
		out = append(out, Line{}, f.endLine(r))
	}
	if len(r.Recent) > 0 {
		out = append(out, Line{}, Line{{boardIndent, Style{}}, {"Last", roleGrey}})
		for _, a := range r.Recent {
			out = append(out, Line{{boardIndent + "  ", Style{}}, {a.At.Format("15:04"), roleGrey}, {"  ", Style{}}, {a.Kind, Style{}}})
		}
	}
	out = append(out, Line{})
	switch {
	case v.Confirming:
		out = append(out, Line{{boardIndent, Style{}}, {"stop run " + short + "? ", roleYours},
			{"y stops it, keeps its branch and releases its reservation; any other key keeps it", roleGrey}})
	case v.Stopping:
		out = append(out, Line{{boardIndent, Style{}}, {"stopping run " + short + " after its agent's call", roleYours}},
			f.keysLine([2]string{"⎋", "back"}, [2]string{"l", "this run's log"}))
	case r.InHand():
		out = append(out, f.keysLine([2]string{"⎋", "back"}, [2]string{"l", "this run's log"}, [2]string{"s", "stop this run"}))
	default:
		out = append(out, f.keysLine([2]string{"⎋", "back"}, [2]string{"l", "this run's log"}))
	}
	return f.fitAll(out)
}

// stageLines are r's lane stages, one line each.
func (f Frame) stageLines(r *Run, now time.Time, spin int) []Line {
	nameW := 0
	for _, s := range laneStages {
		nameW = max(nameW, len(s))
	}
	var out []Line
	for _, name := range laneStages {
		s := r.findStage(name)
		var last *Round
		if s != nil {
			last = s.last()
		}
		lead := Line{{boardIndent, Style{}}}
		switch {
		case last != nil && last.State == RoundPassed:
			out = append(out, append(lead, Span{f.Glyph(MarkDone) + " " + f.Pad(name, nameW), roleDone},
				Span{"  ", Style{}}, Span{Elapsed(s.Took()), roleGrey}))
		case last != nil && last.State == RoundRunning && r.Wait != nil:
			out = append(out, append(lead, Span{f.Glyph(MarkWaiting) + " " + f.Pad(name, nameW), roleYours},
				Span{"  ", Style{}}, Span{"waiting " + boardAge(now.Sub(r.Wait.At)), roleYours}))
		case last != nil && last.State == RoundRunning:
			l := append(lead, Span{f.Spinner(spin) + " " + f.Pad(name, nameW), roleRunning},
				Span{"  ", Style{}}, Span{boardAge(now.Sub(last.Start)), roleRunning})
			if n := r.AgentCalls(last.Start); n > 0 {
				word := "agent calls"
				if n == 1 {
					word = "agent call"
				}
				l = append(l, Span{"   " + strconv.Itoa(n) + " " + word, roleGrey})
			}
			out = append(out, l)
		case last != nil && (last.State == RoundFailed || last.State == RoundStopped || last.State == RoundNotRun):
			out = append(out, append(lead, Span{f.Glyph(MarkFailed) + " " + f.Pad(name, nameW), roleStopped},
				Span{"  ", Style{}}, Span{last.State.String(), roleStopped}))
		default:
			dot := "·"
			if f.ASCII() {
				dot = "."
			}
			l := append(lead, Span{dot + " " + f.Pad(name, nameW), roleGrey})
			if about := stageAbout[name]; about != "" && r.InHand() {
				l = append(l, Span{"  " + strings.Repeat(" ", 3) + about, roleGrey})
			}
			out = append(out, l)
		}
	}
	return out
}

// endLine says how r ended: landed with its pull request, or stopped with
// why.
func (f Frame) endLine(r *Run) Line {
	lead := Line{{boardIndent, Style{}}}
	switch r.Outcome {
	case OutcomeLanded, OutcomeMerged:
		l := append(lead, Span{f.Glyph(MarkDone) + " landed", roleDone})
		if r.PR > 0 {
			l = append(l, joiner(), Span{"#" + strconv.Itoa(r.PR), roleDone})
		}
		return l
	case OutcomeHandedBack, OutcomeHeld:
		l := append(lead, Span{f.Glyph(MarkYours) + " yours", roleYours})
		if r.Ask != "" {
			l = append(l, joiner(), Span{r.Ask, Style{}})
		}
		return l
	}
	l := append(lead, Span{f.Glyph(MarkFailed) + " stopped", roleStopped})
	if r.Cause != "" {
		l = append(l, joiner(), Span{r.Cause, Style{}})
	}
	return l
}

// laneStages are the stages a lane passes through, in the order the loop runs
// them: an opened run lists each. The package imports nothing of the loop, so
// a test holds this list to the loop's stages.
var laneStages = []string{"worktree", "brief", "implement", "validate", "land"}

// findStage is r's stage named name, nil for none. Unlike stage it adds
// nothing: drawing never changes the model.
func (r *Run) findStage(name string) *Stage {
	for _, s := range r.Stages {
		if s.Name == name {
			return s
		}
	}
	return nil
}
