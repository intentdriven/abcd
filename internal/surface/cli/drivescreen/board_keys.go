package drivescreen

// board_keys.go is the board's keys (board.go): Board holds which view is
// drawn and what is selected, takes a key's name as drivekeys names it, and
// says what the drive must do. It is pure: it writes nothing, reads no clock
// but the one it is handed, and never acts on the drive. The interrupt is no
// key of it: C-c reaches the drive as a signal, and the drive opens the stop
// question with Ask.
//
//   - The board: up and down (C-p, C-n, k, j) move the selection over the runs
//     drawn; RET opens the one selected; y shows what is yours; e every run
//     that ended; l asks for the drive's log; q opens the stop question, as
//     the stop chord, C-x C-c, does from any view.
//     While a stop after the run in hand is set, n stops the drive now and k
//     withdraws that stop.
//   - The stop question, over any view (stopask.go): a stops the drive after
//     the run in hand, n stops it now, and k, ESC or C-g closes the question.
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
	// BoardStopAfter: stop the drive after the run in hand.
	BoardStopAfter
	// BoardStopNow: stop the drive now.
	BoardStopNow
	// BoardKeepGoing: withdraw the stop after the run in hand.
	BoardKeepGoing
	// BoardAgain: a key that sets, makes or withdraws a stop came too soon
	// after the key before it to be taken; ask for it again (Frame.KeyAgain).
	BoardAgain
)

// StopKeyGap is the least time a key that sets, makes or withdraws a stop must
// come after the key before it to be taken: keys sooner are pasted text, or a
// slip, and set nothing (spc-2611251808081374, "A paste never acts").
const StopKeyGap = 100 * time.Millisecond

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
	// asking is set while the stop question is open, and last is when the
	// last key came, or the interrupt that opened the question.
	asking bool
	last   time.Time
}

// Ask opens the stop question at now, over whatever view is drawn: the
// interrupt's way in, where the drive reads keys. It sets nothing.
func (b *Board) Ask(now time.Time) {
	b.asking, b.confirming, b.last = true, false, now
}

// StopKey reports whether name is a key that may set, make or withdraw a stop
// for m in the board's state, or open the stop question: what a read the
// drive does not take whole (several keys together, or more than keys) must
// say it ignored rather than drop silently.
func (b *Board) StopKey(m *Model, name string) bool {
	switch {
	case b.asking:
		return name == "a" || name == "n"
	case name == stopChord:
		return true
	case b.view != ViewBoard || b.confirming:
		return false
	case name == "q":
		return true
	}
	return m.State.StopAfter != nil && (name == "n" || name == "k")
}

// soon reports whether a key at now came sooner than StopKeyGap after the
// last, and notes now as the last key's time.
func (b *Board) soon(now time.Time) bool {
	soon := !b.last.IsZero() && now.Sub(b.last) < StopKeyGap
	b.last = now
	return soon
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

// rows are the runs the selection moves over in the view drawn.
func (b *Board) rows(m *Model, now time.Time) []*Run {
	if b.view == ViewEnded {
		return boardEnded(m, now, 0)
	}
	return boardSelectable(m, now)
}

// Lines are the view drawn, for m at now in f, under head. While the stop
// question is open its two rows take the view's key line, the view drawn a row
// shorter so the window still holds it.
func (b *Board) Lines(f Frame, m *Model, head BoardHead, now time.Time, spin int) []Line {
	if !b.asking || f.Plain() {
		return b.viewLines(f, m, head, now, spin)
	}
	short := f
	if short.Rows > 0 {
		short.Rows--
	}
	ls := b.viewLines(short, m, head, now, spin)
	q := f.StopQuestion(m)
	if len(ls) > 0 {
		ls = ls[:len(ls)-1]
	}
	return append(ls, q.Over, q.Keys)
}

// viewLines are the view drawn, for m at now in f, under head.
func (b *Board) viewLines(f Frame, m *Model, head BoardHead, now time.Time, spin int) []Line {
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
	soon := b.soon(now)
	if b.asking {
		switch name {
		case "a", "n":
			if soon {
				return BoardAgain
			}
			b.asking = false
			if name == "a" {
				return BoardStopAfter
			}
			return BoardStopNow
		case "k", "ESC", "C-g":
			b.asking = false
			return BoardDraw
		}
		return BoardNone
	}
	if name == stopChord {
		b.asking, b.confirming = true, false
		return BoardDraw
	}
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
		set := m.State.StopAfter != nil
		switch {
		case name == "q":
			b.asking = true
			return BoardDraw
		case set && (name == "n" || name == "k") && soon:
			return BoardAgain
		case set && name == "n":
			return BoardStopNow
		case set && name == "k":
			return BoardKeepGoing
		}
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

// stopChord is C-x then C-c as the key reader names it (drivekeys.StopChord):
// it opens the stop question from any view.
const stopChord = "C-x C-c"

// up and down are the keys that move the selection.
func up(name string) bool   { return name == "up" || name == "C-p" || name == "k" }
func down(name string) bool { return name == "down" || name == "C-n" || name == "j" }
