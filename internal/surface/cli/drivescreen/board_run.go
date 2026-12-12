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
	"slices"
	"strconv"
	"strings"
	"time"
)

// stageAbout is what a stage does, said beside it while it is to come and
// once it passed.
var stageAbout = map[string]string{
	"validate": "precheck, two reviewers",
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
	out = append(out, f.stageLines(r, h.Reviewers, now, v.Spin)...)
	if !r.InHand() {
		out = append(out, Line{}, f.endLine(r))
	} else if l := f.fixesLine(r); l != nil {
		out = append(out, Line{}, l)
	} else if r.Dropped() != nil {
		// The loop arms a dropped pull request again only at a person's
		// word or its next read of the queue (dcn-2612111433499409).
		out = append(out, Line{}, Line{{boardIndent, Style{}}, {f.Glyph(MarkYours) + " ", roleYours},
			{"the queue dropped the pull request; it waits to be armed again", Style{}}})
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
		[2]string{"ESC", "keep it"}, [2]string{"y", "stop it"})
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
func (f Frame) stageLines(r *Run, reviewers []string, now time.Time, spin int) []Line {
	var out []Line
	for _, name := range laneStages {
		if name == StagePullRequest {
			out = append(out, f.reviewerLines(r, reviewers, now, spin)...)
		}
		s := r.findStage(name)
		var last *Round
		if s != nil {
			last = s.last()
		}
		switch {
		case last != nil && last.State == RoundPassed:
			// A stage passed before this drive saw it has no time.
			value, note := "", ""
			if !last.Start.IsZero() {
				value = Elapsed(s.Took())
			}
			if n := len(s.Rounds); n > 1 && !landingStage(name) {
				note = strconv.Itoa(n) + " rounds"
			}
			if name == StagePullRequest && r.PR > 0 {
				note = "#" + strconv.Itoa(r.PR)
			}
			out = append(out, f.stageRow(f.Glyph(MarkDone), roleDone, name, value, note))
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
			if name == StagePullRequest && last.Note != "" {
				note = last.Note
			}
			if note == "" && name == StageQueue && r.PR > 0 {
				note = "#" + strconv.Itoa(r.PR)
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
			note := "round " + strconv.Itoa(max(1, last.N))
			if name == StageQueue && last.Reason != "" {
				note = last.Reason
			}
			out = append(out, f.stageRow(f.Glyph(MarkFailed), roleStopped, name, value, note))
		case r.InHand():
			out = append(out, f.stageRow(f.pendingDot(), Grey, name, "", stageAbout[name]))
		default:
			out = append(out, f.stageRow(f.pendingDot(), Grey, name, "", "not reached"))
		}
	}
	return out
}

// reviewerName is a review role as its row names it: the ruthless reviewer
// is ruthless.
func reviewerName(role string) string {
	if n, ok := strings.CutSuffix(role, "-reviewer"); ok {
		return n
	}
	if n, ok := strings.CutPrefix(role, "intent-"); ok {
		return n
	}
	return role
}

// reviewerWidth is a reviewer row's name column: the mark and the name end
// where a stage's name does, so the times line up.
const reviewerWidth = 8

// reviewers are the review's reviewers to draw for r: the roles the drive's
// review runs, in its order, then any other a round of it named; none for a
// review that passed before this drive saw a reviewer of it.
func (r *Run) reviewers(roles []string) (*Round, []string) {
	var last *Round
	if s := r.findStage(StageReview); s != nil {
		last = s.last()
	}
	if last != nil && len(last.Reviewers) == 0 && last.State == RoundPassed {
		return last, nil
	}
	out := slices.Clone(roles)
	if last != nil {
		for _, v := range last.Reviewers {
			if !slices.Contains(out, v.Role) {
				out = append(out, v.Role)
			}
		}
	}
	return last, out
}

// reviewerLines are a row for each reviewer of r's review, under it: its
// mark and name in its state's colour, the time it took or the clock it
// asked for fixes at, and its verdict.
func (f Frame) reviewerLines(r *Run, roles []string, now time.Time, spin int) []Line {
	last, names := r.reviewers(roles)
	var out []Line
	for i, role := range names {
		var v *Reviewer
		if last != nil {
			for _, x := range last.Reviewers {
				if x.Role == role {
					v = x
				}
			}
		}
		mark, style, value, note := f.pendingDot(), Grey, "", ""
		switch {
		case v == nil:
		case v.State == RoundPassed:
			mark, style, note = f.Glyph(MarkDone), roleDone, verdictWords(v.Verdict)
			if !v.Start.IsZero() && !v.End.IsZero() {
				value = Elapsed(v.End.Sub(v.Start))
			}
		case v.State == RoundFailed:
			mark, style, value = f.Glyph(MarkFailed), roleStopped, f.Clock(v.End)
			note = verdictWords(v.Verdict)
			switch v.Findings {
			case 0:
			case 1:
				note += ": 1 finding"
			default:
				note += ": " + strconv.Itoa(v.Findings) + " findings"
			}
		case v.State == RoundRunning && r.InHand():
			mark, style, value = f.Spinner(spin), roleRunning, boardAge(now.Sub(v.Start))
		}
		l := Line{{boardIndent + "  ", Style{}}, {f.treeBranch(i == len(names)-1), Grey}, {mark + " " + f.Pad(reviewerName(role), reviewerWidth), style}}
		if value != "" || note != "" {
			l = append(l, Span{" ", Style{}}, Span{f.Pad(value, stageValueWidth), Grey})
			if note != "" {
				l = append(l, Span{" ", Style{}}, Span{note, Grey})
			}
		}
		out = append(out, l)
	}
	return out
}

// verdictWords is a verdict as a row says it: SHIP is ship, FIX FIRST fix
// first.
func verdictWords(v string) string {
	return strings.ToLower(strings.ReplaceAll(v, "_", " "))
}

// fixesLine says, under an opened run in hand whose latest review round a
// reviewer did not pass, who asked for fixes and what comes next; nil
// otherwise.
func (f Frame) fixesLine(r *Run) Line {
	s := r.findStage(StageReview)
	if s == nil || !r.InHand() {
		return nil
	}
	last := s.last()
	if last == nil || last.State != RoundFailed {
		return nil
	}
	var asked []string
	for _, v := range last.Reviewers {
		if v.State == RoundFailed {
			asked = append(asked, reviewerName(v.Role))
		}
	}
	if len(asked) == 0 {
		return nil
	}
	again := "every reviewer reads again"
	switch len(last.Reviewers) {
	case 1:
		again = "the reviewer reads again"
	case 2:
		again = "both reviewers read again"
	}
	return Line{{boardIndent, Style{}}, {f.Glyph(MarkYours) + " ", roleYours},
		{strings.Join(asked, " and ") + " asked for fixes; implement takes them, then " + again, Style{}}}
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
