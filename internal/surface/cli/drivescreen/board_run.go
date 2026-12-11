package drivescreen

// board_run.go is one lane, opened from the board (board.go):
//
//	  abcd drain
//	  ├─ run 1048
//	  ├─ started 10:29
//	  ├─ 984 eligible
//	  └─ 26 lanes since 7 Dec
//
//	  iss-2610262032111048  lane 1 · 10m
//	  The mental model says a standalone intent ships as one spec; itd-2609…
//
//	  ✓ worktree    12s
//	  ✓ brief       48s
//	  ⠇ implement   4m         fix round 2
//	  ✗ validate    10:36      round 1
//	  · land        pull request, merge queue
//
//	  Last
//	    10:41  ran a command (×3)
//	    10:39  edited a file
//
//	  ESC back   l log   s stop this run   ? help   q stop all
//
// The title is one line, cut to the window. Each stage's mark and name take
// its state's colour: done green with how long it took, the one running blue
// with the spinner, a wait amber, a failure red with the time it failed in
// place of the word, and what is to come grey with what it does. An ended
// lane says how it ended under its stages. While a stop of the lane is asked,
// its prompt waits under the view.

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

// RunLines is the lane of issue in m opened at now, or the title alone
// where m has no such run.
func (f Frame) RunLines(m *Model, h BoardHead, issue string, now time.Time, v RunView) []Line {
	r := m.Find(issue)
	if r == nil {
		out := append(f.headLines(m, h, ""), Line{}, f.hintLine(hint{key: "ESC", does: "back"}, hint{key: "?", does: "help"}, hint{key: "q", does: "stop all"}))
		return f.fitAll(out)
	}
	out := append(f.headLines(m, h, r.Issue), Line{})
	age := r.Took()
	if r.InHand() && !r.Opened.IsZero() {
		age = now.Sub(r.Opened)
	}
	id := Line{{boardIndent, Style{}}, {f.Mask(r.Issue), Bold}, {"  ", Style{}}, {f.joinFacts(laneWords(r.Lane), boardAge(age)), Grey}}
	out = append(out, id)
	if r.Title != "" {
		out = append(out, Line{{boardIndent, Style{}}, {f.cutTo(r.Title), Style{}}})
	}
	out = append(out, Line{})
	out = append(out, f.stageLines(r, now, v.Spin)...)
	if !r.InHand() {
		out = append(out, Line{}, f.endLine(r))
	}
	if last := f.lastLines(r); last != nil {
		out = append(out, Line{})
		out = append(out, last...)
	}
	out = append(out, Line{})
	if v.Stopping {
		out = append(out, Line{{boardIndent, Style{}}, {f.Glyph(MarkYours) + " ", roleYours}, {"stopping this lane at its next step", Style{}}}, Line{})
	}
	hs := []hint{{key: "ESC", does: "back"}, {key: "l", does: "log"}}
	if r.InHand() && !v.Stopping {
		hs = append(hs, hint{key: "s", does: "stop this run"})
	}
	hs = append(hs, hint{key: "?", does: "help"}, hint{key: "q", does: "stop all"})
	out = append(out, f.hintLine(hs...))
	return f.fitAll(out)
}

// runStopPrompt is the prompt s opens under a lane: y stops it, n keeps it.
func (f Frame) runStopPrompt() []Line {
	return f.promptLines("Stop this lane?", "It stops at its next step; its branch is kept and its reservation released.",
		[2]string{"y", "stop it"}, [2]string{"n", "keep it"})
}

// roundsNote is what a stage's row says of its rounds: `round N` past the
// first, as `fix round N` for an implement that fixes what a check found.
func roundsNote(name string, n int) string {
	if n < 2 {
		return ""
	}
	if name == "implement" {
		return "fix round " + strconv.Itoa(n)
	}
	return "round " + strconv.Itoa(n)
}

// stageLines are r's lane stages, one row each.
func (f Frame) stageLines(r *Run, now time.Time, spin int) []Line {
	var out []Line
	for _, name := range laneStages {
		s := r.findStage(name)
		var last *Round
		if s != nil {
			last = s.last()
		}
		switch {
		case last != nil && last.State == RoundPassed:
			note := ""
			if n := len(s.Rounds); n > 1 {
				note = strconv.Itoa(n) + " rounds"
			}
			out = append(out, f.stageRow(f.Glyph(MarkDone), roleDone, name, Elapsed(s.Took()), note))
		case last != nil && last.State == RoundRunning && r.Wait != nil:
			out = append(out, f.stageRow(f.Glyph(MarkWaiting), roleYours, name, boardAge(now.Sub(r.Wait.At)), "waiting"))
		case last != nil && last.State == RoundRunning:
			note := roundsNote(name, last.N)
			if note == "" {
				if n := r.AgentCalls(last.Start); n == 1 {
					note = "1 agent call"
				} else if n > 1 {
					note = strconv.Itoa(n) + " agent calls"
				}
			}
			out = append(out, f.stageRow(f.Spinner(spin), roleRunning, name, boardAge(now.Sub(last.Start)), note))
		case last != nil && (last.State == RoundFailed || last.State == RoundStopped || last.State == RoundNotRun):
			at := last.End
			if at.IsZero() {
				at = r.Ended
			}
			value := last.State.String()
			if !at.IsZero() {
				value = f.Clock(at)
			}
			out = append(out, f.stageRow(f.Glyph(MarkFailed), roleStopped, name, value, "round "+strconv.Itoa(max(1, last.N))))
		case r.InHand():
			out = append(out, f.stageRow(f.pendingDot(), Grey, name, stageAbout[name], ""))
		default:
			out = append(out, f.stageRow(f.pendingDot(), Grey, name, "not reached", ""))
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
		l := append(lead, Span{f.Glyph(MarkDone) + " ", roleDone}, Span{"landed", Style{}})
		if r.PR > 0 {
			l = append(l, Span{" ", Style{}}, Span{"pull request #" + strconv.Itoa(r.PR), Grey})
		}
		return l
	case OutcomeHandedBack, OutcomeHeld:
		l := append(lead, Span{f.Glyph(MarkYours) + " ", roleYours}, Span{"handed back for a person", Style{}})
		if r.Ask != "" {
			l = append(l, Span{": ", Style{}}, Span{r.Ask, Style{}})
		}
		return l
	}
	l := append(lead, Span{f.Glyph(MarkYours) + " ", roleYours}, Span{"lane stopped", Style{}})
	if r.Cause != "" {
		l = append(l, Span{": " + r.Cause, Style{}})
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
