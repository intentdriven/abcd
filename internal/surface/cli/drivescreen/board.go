package drivescreen

// board.go is the live drive's board, the screen the person reads while a
// drive runs at a terminal (the 8 Dec ruling on the live drive screen, and
// the 11 Dec round that redrew it). It is no log: one row per lane, redrawn
// in place, and each lane opened on Enter.
//
//	  abcd drain
//	  ├─ run 1048
//	  ├─ started 10:29
//	  ├─ 984 eligible
//	  └─ 26 lanes since 7 Dec
//
//	   ▸ ⠇ iss-2610262032111048   10m   implement
//	     ✓ iss-2610111014218303   32m   landed
//	     ✗ iss-2611060809535371   18m   10:12
//
//	  ↑↓ choose   ENTER open   l log   s stop   ? help   q stop all
//
//   - The lanes list (BoardLines): the title and its facts as a tree, the
//     lanes in hand and those that ended within EndedWindow, newest first, the
//     selected one reversed and marked, even when it is the only one. Before
//     the first lane it lists the start-up's steps instead. A run handed back
//     or held is no row: it is the person's, and the yours view lists it.
//   - A lane, opened (RunLines): its id, lane and age, its title, its stages
//     and its last actions, repeats folded.
//   - Yours (YoursLines), ended (EndedLines), the help (HelpLines) and the log
//     (LogLines).
//
// A row's mark and id take its state's colour (running blue, landed green,
// failed red, waiting amber); its age and stage, the time it failed in place
// of the word, are dark grey. Text an issue or an agent wrote is drawn through
// FitLine and Wrap, which mask it.

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

// EndedWindow is how long a run that ended stays on the board; `e` lists
// every run that ended.
const EndedWindow = time.Hour

// The colour roles of the board's lines.
var (
	roleBright  = Bold
	roleDone    = Green
	roleYours   = Yellow
	roleRunning = Blue
	roleStopped = Red
	roleGrey    = Grey
)

// View is which of the board's views is drawn.
type View int

// The views.
const (
	ViewBoard View = iota
	ViewRun
	ViewYours
	ViewEnded
	ViewHelp
	ViewLog
)

// BoardHead is what the views' title names and the start-up said: when the
// drive began and the end its --until named (zero for none), the lanes the
// drain had opened before it and since when (zero Since for none found), the
// command that carries the drive on, and the start-up's steps the surface ran
// before the board was drawn.
type BoardHead struct {
	Start, Until time.Time
	Lanes        int
	Since        time.Time
	Resume       string
	Login        Step
	History      Step
	// Reviewers are the review roles a lane's review runs, by name: the run's
	// screen draws a row for each under its review before any has started.
	Reviewers []string
	// Version is the abcd that runs, as the title line names it in grey: a
	// release's tag, or a build's commit and kind (iss-2612111525367881).
	Version string
}

// boardIndent is the left margin every line of the board takes.
const boardIndent = "  "

// boardStageWidth is the stage column's width: the longest word it shows.
const boardStageWidth = 9

// joiner is the separator between the parts of one line: `>`, grey.
func joiner() Span { return Span{" > ", roleGrey} }

// boardRunning are the runs in hand that have a lane, newest opened first.
func boardRunning(m *Model) []*Run {
	var out []*Run
	for _, r := range m.Runs {
		if r.InHand() && (r.Run != "" || r.Lane != "") {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Opened.After(out[j].Opened) })
	return out
}

// boardEnds reports whether r is a run that ended on the board: landed,
// merged, or set aside (stopped). A hand-back or a hold is the person's, and
// an issue passed over at its judgement never ran.
func boardEnds(r *Run) bool {
	switch r.Outcome {
	case OutcomeLanded, OutcomeMerged, OutcomeSetAside:
		return true
	}
	return false
}

// boardEnded are the runs that ended, newest first; within, where it is not
// zero, only those that ended no longer than within before now.
func boardEnded(m *Model, now time.Time, within time.Duration) []*Run {
	var out []*Run
	for _, r := range m.Runs {
		if !boardEnds(r) {
			continue
		}
		if within > 0 && now.Sub(r.Ended) > within {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Ended.After(out[j].Ended) })
	return out
}

// boardAge is a span as the header and a run's line say it: 0m, 5m, 16h.
func boardAge(d time.Duration) string {
	if d < time.Hour {
		return strconv.Itoa(int(max(0, d)/time.Minute)) + "m"
	}
	return strconv.Itoa(int(d/time.Hour)) + "h"
}

// boardTitle is the title line of a view: `abcd drain`, bright, and what the
// view is, grey.
func boardTitle(what []Span) Line {
	l := Line{{boardIndent, Style{}}, {"abcd drain", roleBright}, {"  ", Style{}}}
	return append(l, what...)
}

// boardRow is one lane's row as its columns: the mark, the id, the age and
// the stage or outcome, the mark and the id in the state's style.
type boardRow struct {
	run        *Run
	mark, id   string
	style      Style
	age, stage string
}

// runningRow is r's row while it is in hand: the spinner, how long its lane
// has run, and its stage, waiting, or its pull request at its landing.
func (f Frame) runningRow(r *Run, now time.Time, spin int) boardRow {
	row := boardRow{run: r, id: r.Issue, mark: f.Spinner(spin), style: roleRunning, age: boardAge(now.Sub(r.Opened))}
	stage, rd := r.Running()
	switch {
	case r.Wait != nil:
		row.mark, row.style, row.stage = f.Glyph(MarkWaiting), roleYours, "waiting"
	case r.Dropped() != nil:
		row.mark, row.style, row.stage = f.Glyph(MarkFailed), roleStopped, f.Clock(r.Dropped().End)
	case stage != nil && strings.HasPrefix(rd.Note, stagePreflight):
		row.stage = stagePreflight
	case stage != nil:
		row.stage = r.rowStage(stage.Name)
	default:
		// A lane between two rounds is at the stage its latest event named,
		// or past the furthest it ran: it reads "starting" only before any.
		row.stage = r.rowStage(r.reached())
	}
	return row
}

// rowStage is the stage name as a row of the lanes list says it: the pull
// request and the merge queue are the landing, by its number once it has
// one, and no stage at all is the lane starting.
func (r *Run) rowStage(name string) string {
	switch name {
	case "":
		return "starting"
	case StagePullRequest, StageQueue:
		if r.PR > 0 {
			return "#" + strconv.Itoa(r.PR)
		}
		return "landing"
	}
	return name
}

// reached is the stage r is at with no round running: the one its latest
// event named, else the furthest stage it ran, "" for none.
func (r *Run) reached() string {
	if r.At != "" {
		return r.At
	}
	at := ""
	for _, name := range laneStages {
		if s := r.findStage(name); s != nil && s.last() != nil {
			at = name
		}
	}
	return at
}

// endedRow is r's row once it ended: landed in green, or stopped in red with
// the time it stopped in place of the word.
func (f Frame) endedRow(r *Run) boardRow {
	row := boardRow{run: r, id: r.Issue, age: boardAge(r.Took())}
	if r.Outcome == OutcomeSetAside {
		row.mark, row.style, row.stage = f.Glyph(MarkFailed), roleStopped, f.Clock(r.Ended)
	} else {
		row.mark, row.style, row.stage = f.Glyph(MarkDone), roleDone, "landed"
	}
	return row
}

// boardIDWidth is the least width of the id column.
const boardIDWidth = 22

// rowLines draws rows in aligned columns, the selected one (by its issue)
// reversed from its marker to its stage and marked ▸.
func (f Frame) rowLines(rows []boardRow, selected string) []Line {
	idW := boardIDWidth
	for _, r := range rows {
		idW = max(idW, f.Columns(f.Mask(r.id))+2)
	}
	pointer := "▸"
	if f.ASCII() {
		pointer = ">"
	}
	out := make([]Line, 0, len(rows))
	for _, r := range rows {
		id, age, stage := f.Pad(f.Mask(r.id), idW), f.Pad(r.age, 5), f.Pad(r.stage, boardStageWidth+1)
		if r.run.Issue == selected && selected != "" {
			out = append(out, Line{{boardIndent, Style{}}, {" " + pointer + " ", Reverse}, {r.mark, r.style.And(Reverse)},
				{" " + id + " " + age + " " + stage + " ", Reverse}})
			continue
		}
		out = append(out, Line{{boardIndent + "   ", Style{}}, {r.mark + " " + id, r.style}, {" ", Style{}}, {age + " " + stage, Grey}})
	}
	return out
}

// boardSelectable are the issues the board's selection moves over, in the
// order drawn: the runs in hand, then the runs that ended within the window.
func boardSelectable(m *Model, now time.Time) []*Run {
	return append(boardRunning(m), boardEnded(m, now, EndedWindow)...)
}

// BoardLines is the lanes list at now for m: the title and its facts, the
// lanes in hand, the lanes that ended within EndedWindow and the key hints,
// the selected lane marked. Before the first lane it is the start-up's steps
// (StartingLines). Where the window is too short for every row, the oldest
// ended rows go first, then the lanes in hand furthest from the top; the
// title, its facts and the hints stay.
func (f Frame) BoardLines(m *Model, h BoardHead, selected string, now time.Time, spin int) []Line {
	running := boardRunning(m)
	ended := boardEnded(m, now, EndedWindow)
	if len(running) == 0 && len(ended) == 0 {
		return f.StartingLines(m, h, now, spin)
	}
	head := f.headLines(m, h, selected)
	keep := len(running) + len(ended)
	if f.Rows > 0 {
		// The fixed lines: the title and its facts, a blank, a blank before
		// the hints and the hints, and a stop's note with its blank.
		fixed := len(head) + 3
		if m.State.StopAfter != nil {
			fixed += 2
		}
		keep = min(keep, max(0, f.Rows-1-fixed))
	}
	if over := len(running) + len(ended) - keep; over > 0 {
		cut := min(over, len(ended))
		ended = ended[:len(ended)-cut]
		over -= cut
		running = running[:len(running)-min(over, len(running))]
	}
	var rows []boardRow
	for _, r := range running {
		rows = append(rows, f.runningRow(r, now, spin))
	}
	for _, r := range ended {
		rows = append(rows, f.endedRow(r))
	}
	out := append(head, Line{})
	out = append(out, f.rowLines(rows, selected)...)
	out = append(out, Line{})
	if m.State.StopAfter != nil {
		out = append(out, f.stopAfterNote(), Line{})
	}
	out = append(out, f.hintLine(hint{key: "↑↓", does: "choose", faint: len(rows) < 2}, hint{key: "ENTER", does: "open"},
		hint{key: "l", does: "log"}, hint{key: "s", does: "stop"}, hint{key: "?", does: "help"}, hint{key: "q", does: "stop all"}))
	return f.fitAll(out)
}

// stopAfterNote is the line a stop after the lanes in hand sets over the
// hints: k withdraws it, and n makes it now.
func (f Frame) stopAfterNote() Line {
	return Line{{boardIndent, Style{}}, {f.Glyph(MarkYours) + " ", roleYours}, {"stopping after the lanes in hand", Style{}},
		{"   ", Style{}}, {"k", KeyStyle}, {" keep going", Grey}, {"   ", Style{}}, {"n", KeyStyle}, {" stop now", Grey}}
}

// StartingLines is the start-up before the first lane opens, under the plan
// the start showed: its steps as stages (the login check, the drain's
// history, the issues, the lanes), the command that carries the drive on,
// and the hints.
func (f Frame) StartingLines(m *Model, h BoardHead, now time.Time, spin int) []Line {
	var out []Line
	step := func(name string, s Step) {
		if s.Done {
			out = append(out, f.stageRow(f.Glyph(MarkDone), roleDone, name, Elapsed(s.Took), s.Note))
			return
		}
		out = append(out, f.stageRow(f.pendingDot(), Grey, name, "", s.Note))
	}
	step("login", h.Login)
	step("history", h.History)
	c := m.Counts()
	judged := m.Eligible > 0 || c.Eligible > 0 || c.Taken > 0
	working := m.State.Word == "" || m.State.Word == "working"
	switch {
	case judged:
		out = append(out, f.stageRow(f.Glyph(MarkDone), roleDone, "issues", "", strconv.Itoa(max(c.Eligible, m.Eligible))+" eligible"))
	case working:
		out = append(out, f.stageRow(f.Spinner(spin), roleRunning, "issues", "", boardBeforeRuns(m)))
	default:
		out = append(out, f.stageRow(f.Glyph(MarkWaiting), roleYours, "issues", "", m.State.Word))
	}
	switch {
	case !working:
		out = append(out, f.stageRow(f.Glyph(MarkWaiting), roleYours, "lanes", "", boardBeforeRuns(m)))
	case judged:
		out = append(out, f.stageRow(f.Spinner(spin), roleRunning, "lanes", "", "opening the first lane"))
	default:
		out = append(out, f.stageRow(f.pendingDot(), Grey, "lanes", "", "open when the issues are read"))
	}
	if r := f.resumeLines(h.Resume); r != nil {
		out = append(out, Line{})
		out = append(out, r...)
	}
	if m.State.StopAfter != nil {
		out = append(out, Line{}, f.stopAfterNote())
	}
	out = append(out, Line{}, f.hintLine(hint{key: "l", does: "log"}, hint{key: "?", does: "help"}, hint{key: "q", does: "stop all"}))
	return f.fitAll(out)
}

// boardBeforeRuns is what the start-up says where no lane is drawn yet: the
// drain judging, with the eligible count where known, while the drive works
// (iss-2612071558445690), and `no lanes yet` otherwise.
func boardBeforeRuns(m *Model) string {
	c := m.Counts()
	if c.Taken > 0 {
		return "no run yet"
	}
	if m.State.Word != "working" {
		return "no lanes yet"
	}
	switch n := max(c.Eligible, m.Candidates); {
	case n == 1:
		return "judging 1 issue"
	case n > 1:
		return "judging " + strconv.Itoa(n) + " issues"
	}
	return "judging the issues"
}

// EndedLines is every run of the drive that ended, newest first, under the
// view's title, the selected one marked.
func (f Frame) EndedLines(m *Model, selected string, now time.Time) []Line {
	ended := boardEnded(m, now, 0)
	var rows []boardRow
	for _, r := range ended {
		rows = append(rows, f.endedRow(r))
	}
	out := []Line{boardTitle([]Span{{"ended", roleGrey}, joiner(), {strconv.Itoa(len(ended)), roleBright}}), {}}
	if len(rows) == 0 {
		out = append(out, Line{{boardIndent, Style{}}, {"no run has ended yet", roleGrey}})
	}
	drawn := f.rowLines(rows, selected)
	if f.Rows > 0 {
		drawn = drawn[:min(len(drawn), max(0, f.Rows-1-5))]
	}
	out = append(out, drawn...)
	out = append(out, Line{}, f.hintLine(hint{key: "ESC", does: "back"}, hint{key: "↑↓", does: "choose", faint: len(rows) < 2}, hint{key: "ENTER", does: "open"}))
	return f.fitAll(out)
}

// fitAll is every line of ls fitted to the room, masked; plain output cuts
// nothing.
func (f Frame) fitAll(ls []Line) []Line {
	if f.Plain() {
		for i, l := range ls {
			ls[i] = f.FitLine(l, 1<<20)
		}
		return ls
	}
	for i, l := range ls {
		ls[i] = f.FitLine(l, f.Room())
	}
	return ls
}
