package drivescreen

// card.go is the lane card (spc-2611251805244246 step 6, "The card, the bars
// and the region"; criterion 2): the lane in hand as five lines at most, each
// cut to one column less than the window, so none wraps.
//
//  1. The header: the running or waiting mark, the issue's short id, the
//     title, the lane and how long the lane has been open. The title is cut
//     first, down to a few columns, and then the lane is dropped. A bundle's
//     lane names its lead and says how many more issues it carries.
//  2. The stages done, with their summed time.
//  3. In red, the latest round that failed, with its stage, its round, how
//     many rounds failed before it and its reason, while the lane is in hand.
//  4. The stage running: the spinner, the stage and its round past the first,
//     how long it has run, and the agent's last activity with its age, which
//     turns yellow and says quiet after QuietAfter; or, in a wait, the waiting
//     mark, the stage, when it resumes where the wait names an end, and why.
//  5. Dim, the stages that follow.
//
// Every text is cut through the frame's primitives (FitLine, Cut), which mask
// it first, so a title, a reason or an activity reaches the line masked.

import (
	"strconv"
	"strings"
	"time"
)

// QuietAfter is how long a lane's agent may take no step before the card's
// running line turns yellow and says quiet.
const QuietAfter = 4 * time.Minute

// cutLeast is the fewest columns a cut text keeps before a part after it is
// shed: the title before the lane, an activity before its age.
const cutLeast = 12

// laneStages are the stages a lane passes through, in the order the loop runs
// them; the card's last line names those still to pass. The package imports
// nothing of the loop, so step 10, which maps the loop's values onto this
// package's, holds this list to the loop's stages.
var laneStages = []string{"worktree", "brief", "implement", "validate", "land"}

// LaneStages are the stages the card names, in the order it names them, for
// the surface to hold to the loop's own.
func LaneStages() []string { return append([]string(nil), laneStages...) }

// Card is the lane card for m at now in f: the lane in hand (Model.Current)
// as five lines at most, none wider than f.Room(), each with how soon it
// leaves a region too short for it (Region): what follows first, then the
// failed round, then the stages done, then the header and the stage line
// together. spin is the spinner's frame. It is empty between lanes and in
// plain output, which has no card.
func (f Frame) Card(m *Model, now time.Time, spin int) []RegionLine {
	if m == nil || f.Plain() {
		return nil
	}
	r := m.Current()
	if r == nil {
		return nil
	}
	room := f.Room()
	out := []RegionLine{{f.cardHeader(m, r, now, room), DropWithCard}}
	if l := f.cardDone(r, room); l != nil {
		out = append(out, RegionLine{l, DropDone})
	}
	if l := f.cardFailed(r, room); l != nil {
		out = append(out, RegionLine{l, DropFailed})
	}
	out = append(out, RegionLine{f.cardStage(r, now, spin, room), DropWithCard})
	if l := f.cardThen(r, room); l != nil {
		out = append(out, RegionLine{l, DropNext})
	}
	return out
}

// cardHeader is the card's first line: the run's mark, its short id, its
// title (with how many more issues its bundle carries), its lane and how long
// it has been open.
func (f Frame) cardHeader(m *Model, r *Run, now time.Time, room int) Line {
	before := append(f.MarkSpans(r.Mark()), Span{" ", Style{}})
	if r.Issue != "" {
		before = append(before, Span{f.ShortID(&m.IDs, r.Issue), Bold}, Span{" ", Style{}})
	}
	opened := r.Opened
	if opened.IsZero() {
		opened = r.First
	}
	var more Line
	if n := m.More(r); n > 0 {
		more = Line{{" +" + strconv.Itoa(n) + " more", Style{}}}
	}
	took := Span{f.Sep() + Elapsed(now.Sub(opened)), Style{}}
	short := append(append(Line{}, more...), took)
	tails := []Line{short}
	if r.Lane != "" {
		tails = []Line{append(append(Line{}, more...), Span{f.Sep() + r.Lane, Style{}}, took), short}
	}
	return f.squeeze(before, Span{r.Name(), Bold}, tails, room)
}

// cardDone is the line of the stages done and their summed time, nil where
// none is done.
func (f Frame) cardDone(r *Run, room int) Line {
	done := r.DoneStages()
	if len(done) == 0 {
		return nil
	}
	names := make([]string, len(done))
	var took time.Duration
	for i, s := range done {
		names[i] = s.Name
		took += s.Took()
	}
	before := append(f.MarkSpans(MarkDone), Span{" ", Style{}})
	return f.squeeze(before, Span{strings.Join(names, ", "), Style{}}, []Line{{{" " + Elapsed(took), Style{}}}}, room)
}

// cardFailed is the red line of the latest round that failed, with how many
// failed before it, nil where none failed. It stays while the lane is in
// hand, whatever runs after it.
func (f Frame) cardFailed(r *Run, room int) Line {
	st, rd, earlier := r.LatestFailed()
	if rd == nil {
		return nil
	}
	head := " " + joinWords(st.Name, "round "+strconv.Itoa(rd.N), "failed")
	if earlier > 0 {
		head += ", " + strconv.Itoa(earlier) + " failed before"
	}
	before := append(f.MarkSpans(MarkFailed), Span{head, Red})
	if rd.Reason == "" {
		return f.FitLine(before, room)
	}
	before = append(before, Span{": ", Red})
	return f.squeeze(before, Span{rd.Reason, Red}, nil, room)
}

// cardStage is the line of the stage running, or of the wait the lane is in.
func (f Frame) cardStage(r *Run, now time.Time, spin int, room int) Line {
	if w := r.Wait; w != nil {
		return f.cardWait(r, w, room)
	}
	before := f.runningSpans(spin)
	st, rd := r.Running()
	if st == nil {
		return f.FitLine(append(before, Span{" starting the next stage", Style{}}), room)
	}
	before = append(before, Span{" ", Style{}}, Span{stageRound(st.Name, rd.N), Bold},
		Span{" " + Elapsed(now.Sub(rd.Start)), Style{}})
	a := r.Activity
	if a.At.IsZero() || a.At.Before(rd.Start) || a.Stage != "" && a.Stage != st.Name {
		// No activity of this round: a runner with no stream says nothing,
		// and the card leaves the part out.
		return f.FitLine(before, room)
	}
	age := now.Sub(a.At)
	style, tail := Style{}, ", "+Elapsed(age)+" ago"
	if age >= QuietAfter {
		style, tail = Yellow, tail+f.Sep()+"quiet"
	}
	before = append(before, Span{f.Sep(), Style{}})
	return f.squeeze(before, Span{a.Kind, style}, []Line{{{tail, style}}}, room)
}

// cardWait is the line of a lane's wait: the waiting mark, the stage and its
// round, when it resumes where the wait names an end, and why.
func (f Frame) cardWait(r *Run, w *Wait, room int) Line {
	before := f.MarkSpans(MarkWaiting)
	name := w.Stage
	if name == "" {
		if st, _ := r.Running(); st != nil {
			name = st.Name
		}
	}
	if name != "" {
		n := 0
		if s := r.findStage(name); s != nil {
			if l := s.last(); l != nil {
				n = l.N
			}
		}
		before = append(before, Span{" ", Style{}}, Span{stageRound(name, n), Bold})
	}
	if !w.Until.IsZero() {
		before = append(before, Span{f.Sep(), Style{}}, Span{"resumes about " + f.Clock(w.Until), Bold.And(Yellow)})
	}
	if w.Cause == "" {
		return f.FitLine(before, room)
	}
	before = append(before, Span{f.Sep(), Style{}})
	return f.squeeze(before, Span{w.Cause, Yellow}, nil, room)
}

// cardThen is the dim line of the stages that follow, nil where none does:
// from the first stage the run has reached, each one not done and not the one
// running or waiting.
func (f Frame) cardThen(r *Run, room int) Line {
	cur := ""
	if st, _ := r.Running(); st != nil {
		cur = st.Name
	}
	if r.Wait != nil && r.Wait.Stage != "" {
		cur = r.Wait.Stage
	}
	start := len(laneStages)
	for i, name := range laneStages {
		if r.findStage(name) != nil {
			start = i
			break
		}
	}
	if start == len(laneStages) {
		start = 0
	}
	var rest []string
	for _, name := range laneStages[start:] {
		if name == cur {
			continue
		}
		if s := r.findStage(name); s != nil && s.Done() {
			continue
		}
		rest = append(rest, name)
	}
	if len(rest) == 0 {
		return nil
	}
	return f.FitLine(Line{{"then " + strings.Join(rest, ", "), Dim}}, room)
}

// runningSpans is the running stage's lead: the spinner at frame spin where f
// animates, else the running mark, and in either case the mark's word beside
// it where f is wordy, so high contrast says running beside its spinner.
func (f Frame) runningSpans(spin int) Line {
	l := f.MarkSpans(MarkRunning)
	if f.Animates() {
		l[0].Text = f.Spinner(spin)
	}
	return l
}

// stageRound is a stage's name, with its round where past the first.
func stageRound(name string, n int) string {
	if n > 1 {
		return name + " round " + strconv.Itoa(n)
	}
	return name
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

// squeeze is before, mid and a tail in width columns, mid cut first: the
// first of tails (longest first) that leaves mid cutLeast columns, or all of
// mid where it is narrower, is taken, and mid is cut to the room left; where
// none does, the line with the last tail is cut at the right. No tails is one
// empty tail.
func (f Frame) squeeze(before Line, mid Span, tails []Line, width int) Line {
	if len(tails) == 0 {
		tails = []Line{nil}
	}
	midW := f.Columns(f.Mask(mid.Text))
	for _, tail := range tails {
		left := width - f.Width(before) - f.Width(tail)
		if left >= 0 && left >= min(cutLeast, midW) {
			l := append(append(Line{}, before...), Span{f.Cut(mid.Text, left), mid.Style})
			return f.FitLine(append(l, tail...), width)
		}
	}
	l := append(append(Line{}, before...), mid)
	return f.FitLine(append(l, tails[len(tails)-1]...), width)
}
