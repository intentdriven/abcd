package drivescreen

// board.go is the live drive's board, the screen the person reads while a
// drive runs at a terminal (the 8 Dec ruling on the live drive screen). It
// stops being a log: one row per run, redrawn in place, and each run opened on
// Enter. Four views share it, each drawn whole by one function and fitted to
// the window:
//
//	  abcd drain  drive > until Mon 14 Dec 15:50 > 16h in
//
//	  ✓ Landed 12 > ! Yours 50 > ◦ Queued 929
//
//	  Running
//	  ▸ 8041  Phase plan vs build order       implement   1m
//	    5351  Worktree verb: ahoy or top      validate    6m
//
//	  Ended
//	  ✓ 3059  Out-of-scope list holds itd-85  landed      07:09
//	  ✗ 7817  Memory promotion wording        stopped     06:40
//
//	  ↑↓ select  ⏎ open  y yours  e ended  l log  C-c stop
//
//   - The board (BoardLines): the header, the counts on one line, the runs in
//     hand, and the runs that ended within EndedWindow, newest first. A run
//     handed back or held is no row: it is counted as the person's, and the
//     yours view lists it.
//   - A run, opened (RunLines): its title, its id, lane and age, its stages
//     with their times and the agent calls of the one running, and its last
//     three actions.
//   - Yours (YoursLines): what is the person's, grouped by kind, each group
//     with its count and the one command that shows it.
//   - Ended (EndedLines): every run of the drive that ended.
//
// Colour carries weight (the ruling's fourth point): titles and counts are
// bright, landed and done green, what is the person's yellow, a run at work
// and its stage blue, a stopped run red, and labels, the `>` separators, times
// and keys grey. Every part of a line is joined by `>` (the ruling's point
// 0). Text an issue or an agent wrote (a title, a cause, an activity) is drawn
// through FitLine and Wrap, which mask it.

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
	roleGrey    = Dim
)

// View is which of the board's views is drawn.
type View int

// The views.
const (
	ViewBoard View = iota
	ViewRun
	ViewYours
	ViewEnded
)

// BoardHead is what the board's header names: when the drive began, and the
// end its --until named, zero for none.
type BoardHead struct {
	Start, Until time.Time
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

// keysLine is the grey key line, with the keys' glyphs or their ASCII words.
func (f Frame) keysLine(keys ...[2]string) Line {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		name := k[0]
		if f.ASCII() {
			switch name {
			case "↑↓":
				name = "up/down"
			case "⏎":
				name = "RET"
			case "⎋":
				name = "ESC"
			}
		}
		parts = append(parts, name+" "+k[1])
	}
	// A window too narrow for every key sheds them from the one before the
	// last, so the last (the stop, or back) is always shown whole.
	for len(parts) > 1 && !f.Plain() && f.Columns(boardIndent+strings.Join(parts, "  ")) > f.Room() {
		parts = append(parts[:len(parts)-2], parts[len(parts)-1])
	}
	return Line{{boardIndent, Style{}}, {strings.Join(parts, "  "), roleGrey}}
}

// boardTitle is the title line of a view: `abcd drain`, bright, and what the
// view is, grey.
func boardTitle(what []Span) Line {
	l := Line{{boardIndent, Style{}}, {"abcd drain", roleBright}, {"  ", Style{}}}
	return append(l, what...)
}

// HeaderLine is the board's first line: `abcd drain  drive > until <when> >
// <age> in`.
func (f Frame) BoardHeader(h BoardHead, now time.Time) Line {
	parts := []Span{{"drive", roleGrey}}
	if !h.Until.IsZero() {
		parts = append(parts, joiner(), Span{"until " + h.Until.Format("Mon 2 Jan 15:04"), roleGrey})
	}
	if !h.Start.IsZero() {
		parts = append(parts, joiner(), Span{boardAge(now.Sub(h.Start)) + " in", roleGrey})
	}
	l := boardTitle(parts)
	// A window too narrow for the whole header drops the end, so how long the
	// drive has run is read whole.
	if !f.Plain() && !h.Until.IsZero() && f.Columns(l.text()) > f.Room() {
		return f.BoardHeader(BoardHead{Start: h.Start}, now)
	}
	return l
}

// CountsLine is the board's counts, on one line: landed, the person's, and
// queued.
func (f Frame) CountsLine(m *Model) Line {
	c := m.Counts()
	return Line{{boardIndent, Style{}},
		{f.Glyph(MarkDone) + " Landed", roleDone}, {" ", Style{}}, {strconv.Itoa(c.Landed), roleBright}, joiner(),
		{f.Glyph(MarkYours) + " Yours", roleYours}, {" ", Style{}}, {strconv.Itoa(c.Yours), roleBright}, joiner(),
		{f.Glyph(MarkNotStarted) + " Queued", roleGrey}, {" ", Style{}}, {strconv.Itoa(c.Queued), roleBright}}
}

// boardRow is one run's row as its columns: the mark, the id, the title, the
// stage or outcome and the time, each with its role.
type boardRow struct {
	run                *Run
	mark, id           string
	markStyle, idStyle Style
	stage, at          string
	stageStyle         Style
}

// runningRow is r's row while it is in hand: its stage, or waiting, and how
// long the stage has run, or its pull request at its landing.
func (f Frame) runningRow(m *Model, r *Run, now time.Time) boardRow {
	row := boardRow{run: r, id: f.ShortID(&m.IDs, r.Issue), idStyle: roleRunning, stageStyle: roleRunning}
	stage, round := r.Running()
	switch {
	case r.Wait != nil:
		row.stage, row.stageStyle = "waiting", roleYours
		row.at = boardAge(now.Sub(r.Wait.At))
	case stage != nil:
		row.stage = stage.Name
		if stage.Name == "land" {
			row.stage = "landing"
		}
		row.at = boardAge(now.Sub(round.Start))
	default:
		row.stage = "starting"
		row.at = boardAge(now.Sub(r.Opened))
	}
	if row.stage == "landing" && r.PR > 0 {
		row.at = "#" + strconv.Itoa(r.PR)
	}
	return row
}

// endedRow is r's row once it ended: landed in green, stopped in red, and
// when.
func (f Frame) endedRow(m *Model, r *Run) boardRow {
	row := boardRow{run: r, id: f.ShortID(&m.IDs, r.Issue), at: r.Ended.Format("15:04")}
	if r.Outcome == OutcomeSetAside {
		row.mark, row.markStyle, row.stage, row.stageStyle = f.Glyph(MarkFailed), roleStopped, "stopped", roleStopped
	} else {
		row.mark, row.markStyle, row.stage, row.stageStyle = f.Glyph(MarkDone), roleDone, "landed", roleDone
	}
	row.idStyle = row.markStyle
	return row
}

// rowLines draws rows in aligned columns, the selected one (by its issue)
// marked: a run in hand with the running mark in front, an ended run with its
// id in reverse.
func (f Frame) rowLines(rows []boardRow, selected string) []Line {
	markW, idW, atW := 1, 4, 0
	for _, r := range rows {
		markW = max(markW, f.Columns(r.mark), f.Columns(f.Glyph(MarkRunning)))
		idW = max(idW, f.Columns(f.Mask(r.id)))
		atW = max(atW, f.Columns(r.at))
	}
	room := f.Room()
	if f.Plain() {
		room = 1 << 20
	}
	fixed := f.Columns(boardIndent) + markW + 1 + idW + 2 + 2 + boardStageWidth + 2 + atW
	titleW := max(4, room-fixed)
	out := make([]Line, 0, len(rows))
	for _, r := range rows {
		sel := r.run.Issue == selected && selected != ""
		mark, markStyle, idStyle := r.mark, r.markStyle, r.idStyle
		if mark == "" && sel {
			mark, markStyle = f.Glyph(MarkRunning), roleRunning
		}
		if sel && r.mark != "" {
			idStyle = idStyle.And(Reverse)
		}
		title := f.Pad(f.Cut(r.run.Name(), titleW), titleW)
		l := Line{{boardIndent, Style{}},
			{f.Pad(mark, markW), markStyle}, {" ", Style{}},
			{f.Pad(f.Mask(r.id), idW), idStyle}, {"  ", Style{}},
			{title, roleBright}, {"  ", Style{}},
			{f.Pad(r.stage, boardStageWidth), r.stageStyle}, {"  ", Style{}},
			{r.at, roleGrey}}
		out = append(out, l)
	}
	return out
}

// boardSelectable are the issues the board's selection moves over, in the
// order drawn: the runs in hand, then the runs that ended within the window.
func boardSelectable(m *Model, now time.Time) []*Run {
	return append(boardRunning(m), boardEnded(m, now, EndedWindow)...)
}

// BoardLines is the board at now for m: the header, the counts, the runs in
// hand, the runs that ended within EndedWindow and the key line, the selected
// issue marked. Where the window is too short for every row, the oldest ended
// rows go first, then the runs in hand furthest from the top; the header, the
// counts and the key line stay.
func (f Frame) BoardLines(m *Model, h BoardHead, selected string, now time.Time) []Line {
	running := boardRunning(m)
	ended := boardEnded(m, now, EndedWindow)
	keep := len(running) + len(ended)
	if f.Rows > 0 {
		// The fixed lines: the header, a blank, the counts, a blank, a blank
		// before the keys and the keys, and each section's label and blank.
		fixed := 6
		if len(running) > 0 {
			fixed += 2
		}
		if len(ended) > 0 {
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
		rows = append(rows, f.runningRow(m, r, now))
	}
	for _, r := range ended {
		rows = append(rows, f.endedRow(m, r))
	}
	drawn := f.rowLines(rows, selected)
	out := []Line{f.BoardHeader(h, now), {}, f.CountsLine(m), {}}
	if len(running) > 0 {
		out = append(out, Line{{boardIndent, Style{}}, {"Running", roleGrey}})
		out = append(out, drawn[:len(running)]...)
		out = append(out, Line{})
	}
	if len(ended) > 0 {
		out = append(out, Line{{boardIndent, Style{}}, {"Ended", roleGrey}})
		out = append(out, drawn[len(running):]...)
		out = append(out, Line{})
	}
	if len(running) == 0 && len(ended) == 0 {
		out = append(out, Line{{boardIndent, Style{}}, {boardBeforeRuns(m), roleGrey}}, Line{})
	}
	if m.State.StopAfter != nil {
		// A stop after the run in hand is set: n makes it now, k withdraws it.
		out = append(out, f.keysLine([2]string{"↑↓", "select"}, [2]string{"⏎", "open"}, [2]string{"y", "yours"},
			[2]string{"e", "ended"}, [2]string{"l", "log"}, [2]string{"k", "keep going"}, [2]string{"n", "stop now"}))
		return f.fitAll(out)
	}
	out = append(out, f.keysLine([2]string{"↑↓", "select"}, [2]string{"⏎", "open"}, [2]string{"y", "yours"},
		[2]string{"e", "ended"}, [2]string{"l", "log"}, [2]string{"C-c", "stop"}))
	return f.fitAll(out)
}

// boardBeforeRuns is what the board says where no run is drawn: before the
// first lane, the stage, so a drive that judges for minutes reads as working
// (iss-2612071558445690): the drain judging, with the eligible count where
// known, while the drive works, and `no lanes yet` otherwise.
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
		rows = append(rows, f.endedRow(m, r))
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
	out = append(out, Line{}, f.keysLine([2]string{"↑↓", "select"}, [2]string{"⏎", "open"}, [2]string{"⎋", "back"}))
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
