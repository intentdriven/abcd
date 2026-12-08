package drivescreen

// board_keys.go is the board's keys (board.go): Board holds which view is
// drawn and what is selected, takes a key's name as drivekeys names it, and
// says what the drive must do. It is pure: it writes nothing, reads no clock
// but the one it is handed, and never acts on the drive. The interrupt is no
// key of it: C-c reaches the drive as a signal.
//
//   - The board: up and down (C-p, C-n, k, j) move the selection over the runs
//     drawn; RET opens the one selected; y shows what is yours; e every run
//     that ended; l asks for the drive's log.
//   - A run, opened: ESC (q, C-g) goes back; l asks for the run's log; s asks
//     to stop the run, and y then confirms it, any other key keeping it.
//   - Yours: up and down move over the groups; RET opens the newest run of the
//     one selected; ESC goes back.
//   - Ended: up and down move over every run that ended; RET opens one; ESC
//     goes back.

import "time"

// BoardAction is what a key asks of the drive.
type BoardAction int

// The actions.
const (
	// BoardNone: the key changed nothing.
	BoardNone BoardAction = iota
	// BoardDraw: the view changed; draw it again.
	BoardDraw
	// BoardLog: say where the drive's log is.
	BoardLog
	// BoardRunLog: say where the opened run's lines are.
	BoardRunLog
	// BoardStopRun: stop the opened run (Board.Opened), confirmed.
	BoardStopRun
)

// Board is the board's view and selection. The zero value is the board with
// the first run selected.
type Board struct {
	view View
	// sel is the issue selected on the board or the ended list, "" for the
	// first.
	sel string
	// open is the issue opened, and from the view it was opened from.
	open string
	from View
	// group is the group selected on the yours view.
	group int
	// confirming is set while a stop of the opened run waits on y.
	confirming bool
	// stopping are the issues whose stop was asked.
	stopping map[string]bool
}

// View is the view drawn.
func (b *Board) View() View { return b.view }

// Opened is the issue of the opened run, "" where none is open.
func (b *Board) Opened() string {
	if b.view != ViewRun {
		return ""
	}
	return b.open
}

// Selected is the issue selected on the board, or on the ended list where it
// is drawn: the one held where it is still drawn, else the first drawn.
func (b *Board) Selected(m *Model, now time.Time) string {
	rows := b.rows(m, now)
	for _, r := range rows {
		if r.Issue == b.sel {
			return b.sel
		}
	}
	if len(rows) == 0 {
		return ""
	}
	return rows[0].Issue
}

// RunView is how the opened run is drawn: whether its stop waits on a
// confirm, or was asked.
func (b *Board) RunView(spin int) RunView {
	return RunView{Spin: spin, Confirming: b.confirming, Stopping: b.stopping[b.open]}
}

// GroupSelected is the group selected on the yours view.
func (b *Board) GroupSelected() int { return b.group }

// rows are the runs the selection moves over in the view drawn.
func (b *Board) rows(m *Model, now time.Time) []*Run {
	if b.view == ViewEnded {
		return boardEnded(m, now, 0)
	}
	return boardSelectable(m, now)
}

// Lines are the view drawn, for m at now in f, under head.
func (b *Board) Lines(f Frame, m *Model, head BoardHead, now time.Time, spin int) []Line {
	switch b.view {
	case ViewRun:
		return f.RunLines(m, b.open, now, b.RunView(spin))
	case ViewYours:
		return f.YoursLines(m, b.group)
	case ViewEnded:
		return f.EndedLines(m, b.Selected(m, now), now)
	}
	return f.BoardLines(m, head, b.Selected(m, now), now)
}

// Key takes one key's name for m at now and says what the drive must do.
func (b *Board) Key(m *Model, name string, now time.Time) BoardAction {
	if b.confirming {
		b.confirming = false
		if name == "y" && b.view == ViewRun {
			if r := m.Find(b.open); r != nil && r.InHand() {
				if b.stopping == nil {
					b.stopping = map[string]bool{}
				}
				b.stopping[b.open] = true
				return BoardStopRun
			}
		}
		return BoardDraw
	}
	back := name == "ESC" || name == "q" || name == "C-g"
	switch b.view {
	case ViewRun:
		switch {
		case back:
			b.view = b.from
			return BoardDraw
		case name == "l":
			return BoardRunLog
		case name == "s":
			if r := m.Find(b.open); r != nil && r.InHand() && !b.stopping[b.open] {
				b.confirming = true
				return BoardDraw
			}
		}
		return BoardNone
	case ViewYours:
		switch {
		case back:
			b.view = ViewBoard
			return BoardDraw
		case up(name):
			if b.group > 0 {
				b.group--
				return BoardDraw
			}
		case down(name):
			if b.group < YoursGroups(m)-1 {
				b.group++
				return BoardDraw
			}
		case name == "RET":
			if issue := YoursOpen(m, b.group); issue != "" {
				b.open, b.from, b.view = issue, ViewYours, ViewRun
				return BoardDraw
			}
		}
		return BoardNone
	case ViewEnded:
		if back {
			b.view = ViewBoard
			return BoardDraw
		}
	default:
		switch name {
		case "y":
			b.view, b.group = ViewYours, min(b.group, max(0, YoursGroups(m)-1))
			return BoardDraw
		case "e":
			b.view = ViewEnded
			return BoardDraw
		case "l":
			return BoardLog
		}
	}
	// The board and the ended list move and open alike.
	rows := b.rows(m, now)
	cur := b.Selected(m, now)
	at := 0
	for i, r := range rows {
		if r.Issue == cur {
			at = i
		}
	}
	switch {
	case up(name) && at > 0:
		b.sel = rows[at-1].Issue
		return BoardDraw
	case down(name) && at < len(rows)-1:
		b.sel = rows[at+1].Issue
		return BoardDraw
	case name == "RET" && cur != "":
		b.sel = cur
		b.open, b.from, b.view = cur, b.view, ViewRun
		return BoardDraw
	}
	return BoardNone
}

// StopTaken notes that the stop of issue was taken by the drive, or refused,
// so the opened run no longer says it is stopping.
func (b *Board) StopTaken(issue string) { delete(b.stopping, issue) }

// up and down are the keys that move the selection.
func up(name string) bool   { return name == "up" || name == "C-p" || name == "k" }
func down(name string) bool { return name == "down" || name == "C-n" || name == "j" }
