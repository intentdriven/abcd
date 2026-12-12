package drivescreen

// board_keys.go is the board's keys (board.go): Board holds which view is
// drawn and what is selected, takes a key's name as drivekeys names it, and
// says what the drive must do. It is pure: it writes nothing, reads no clock
// but the one it is handed, and never acts on the drive. The interrupt is no
// key of it: C-c reaches the drive as a signal, and the drive opens the stop
// question with Ask, as q does.
//
//   - Every view: the stop chord C-x C-c opens the stop question, short of
//     a search being typed in the log. Every view but the log: q opens it
//     too, and ? opens the help. The log's hints offer neither, and in the
//     log q does nothing, so a pager's q never puts the stop-all question up.
//   - The lanes list: up and down (C-p, C-n, k, j) move the selection over
//     the lanes drawn; RET opens the one selected; s asks to stop it; l opens
//     the drive's log; y shows what is yours; e every lane that ended. While a
//     stop after the lanes in hand is set, n stops the drive now and k
//     withdraws that stop.
//   - The stop question, under any view (stopask.go): y stops the drive now,
//     a after the lanes in hand, and n, k, ESC or C-g closes it.
//   - A stop of one lane, asked by s: y stops it; any other key keeps it.
//   - A lane, opened: ESC (C-g) goes back; l opens its log; s asks to stop it.
//   - Yours: up and down move over the groups; RET opens the newest run of the
//     one selected; ESC goes back.
//   - Ended: up and down move over every lane that ended; RET opens one; ESC
//     goes back.
//   - The help: ESC or ? goes back.
//   - The log (pager.go): its own keys, and ESC back.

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
	// confirming is set while a stop of the lane target waits on y.
	confirming bool
	target     string
	// helpFrom is the view the help was opened from.
	helpFrom View
	// log is the pager the log view draws.
	log pager
	// stopping are the issues whose stop was asked.
	stopping map[string]bool
	// asking is set while the stop question is open, and last is when the
	// last key came, or the interrupt that opened the question.
	asking bool
	last   time.Time
	// shown is when the screen drawn now appeared: a view opened or a
	// question put over it, for FreshFor.
	shown time.Time
}

// FreshFor is how long a screen just shown takes no ENTER: an ENTER
// hammered at the screen before lands on the new one, and ten fast ENTERs
// answer one prompt, not ten.
const FreshFor = 300 * time.Millisecond

// boardScreen is the screen the board draws, as far as a key can change it:
// the view, the lane open, and any question or search over it.
type boardScreen struct {
	view                          View
	open                          string
	asking, confirming, searching bool
}

func (b *Board) screen() boardScreen {
	return boardScreen{view: b.view, open: b.open, asking: b.asking, confirming: b.confirming, searching: b.log.searching}
}

// Ask opens the stop question at now, over whatever view is drawn: the
// interrupt's way in, where the drive reads keys. It sets nothing.
func (b *Board) Ask(now time.Time) {
	b.asking, b.confirming, b.last, b.shown = true, false, now, now
}

// StopKey reports whether name is a key that may set, make or withdraw a stop
// for m in the board's state, or open the stop question: what a read the
// drive does not take whole (several keys together, or more than keys) must
// say it ignored rather than drop silently.
func (b *Board) StopKey(m *Model, name string) bool {
	switch {
	case b.asking:
		return name == "y" || name == "a" || (name == "k" && m.State.StopAfter != nil)
	case name == stopChord:
		return true
	case b.confirming || (b.view == ViewLog && b.log.searching):
		return false
	case name == "q":
		return b.view != ViewLog
	case b.view != ViewBoard:
		return false
	}
	return m.State.StopAfter != nil && name == "n"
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

// Target is the issue of the lane whose stop was last asked by s.
func (b *Board) Target() string { return b.target }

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
	return RunView{Spin: spin, Confirming: b.confirming && b.target == b.open, Stopping: b.stopping[b.open]}
}

// rows are the runs the selection moves over in the view drawn.
func (b *Board) rows(m *Model, now time.Time) []*Run {
	if b.view == ViewEnded {
		return boardEnded(m, now, 0)
	}
	return boardSelectable(m, now)
}

// Lines are the view drawn, for m at now in f, under head. While the stop
// question, or the stop of one lane, waits, its two rows go under the view,
// whose key hints drop to faint, and the view is drawn two rows shorter so
// the window still holds it.
func (b *Board) Lines(f Frame, m *Model, head BoardHead, now time.Time, spin int) []Line {
	if (!b.asking && !b.confirming) || f.Plain() {
		return b.viewLines(f, m, head, now, spin)
	}
	short := f
	short.hush = true
	if short.Rows > 0 {
		short.Rows -= 2
	}
	ls := b.viewLines(short, m, head, now, spin)
	if b.asking {
		q := f.StopQuestion(m)
		return append(ls, q.Over, q.Keys)
	}
	return append(ls, f.fitAll(f.runStopPrompt())...)
}

// viewLines are the view drawn, for m at now in f, under head.
func (b *Board) viewLines(f Frame, m *Model, head BoardHead, now time.Time, spin int) []Line {
	switch b.view {
	case ViewRun:
		return f.RunLines(m, head, b.open, now, b.RunView(spin))
	case ViewYours:
		return f.YoursLines(m, b.group)
	case ViewEnded:
		return f.EndedLines(m, b.Selected(m, now), now)
	case ViewHelp:
		return f.HelpLines(head)
	case ViewLog:
		return b.log.lines(f, head.Version)
	}
	return f.BoardLines(m, head, b.Selected(m, now), now, spin)
}

// Key takes one key's name for m at now and says what the drive must do. An
// ENTER within FreshFor of a screen appearing is taken as typed at the
// screen before, and does nothing.
func (b *Board) Key(m *Model, name string, now time.Time) BoardAction {
	if name == "RET" && !b.shown.IsZero() && !now.Before(b.shown) && now.Sub(b.shown) < FreshFor {
		return BoardNone
	}
	before := b.screen()
	a := b.key(m, name, now)
	switch {
	case b.screen() != before || a == BoardLog || a == BoardRunLog:
		b.shown = now
	case name != "RET":
		// A key the screen took is the person at this screen: an ENTER
		// after it is theirs too (a search typed, then found).
		b.shown = time.Time{}
	}
	return a
}

// key is Key's work for every key it takes.
func (b *Board) key(m *Model, name string, now time.Time) BoardAction {
	soon := b.soon(now)
	if b.asking {
		switch name {
		case "y", "a":
			if soon {
				return BoardAgain
			}
			b.asking = false
			if name == "a" {
				return BoardStopAfter
			}
			return BoardStopNow
		case "k":
			// With a stop after the lanes in hand set, k here withdraws it:
			// the one place it is withdrawn, after the question.
			if m.State.StopAfter == nil {
				b.asking = false
				return BoardDraw
			}
			if soon {
				return BoardAgain
			}
			b.asking = false
			return BoardKeepGoing
		case "n", "ESC", "C-g":
			b.asking = false
			return BoardDraw
		}
		return BoardNone
	}
	if b.view == ViewLog && b.log.searching {
		return b.log.key(name)
	}
	if name == stopChord {
		b.asking, b.confirming = true, false
		return BoardDraw
	}
	if b.confirming {
		b.confirming = false
		if name == "y" {
			if r := m.Find(b.target); r != nil && r.InHand() {
				if b.stopping == nil {
					b.stopping = map[string]bool{}
				}
				b.stopping[b.target] = true
				return BoardStopRun
			}
		}
		return BoardDraw
	}
	if name == "q" && b.view != ViewLog {
		b.asking = true
		return BoardDraw
	}
	if name == "?" && b.view != ViewHelp && b.view != ViewLog {
		b.helpFrom, b.view = b.view, ViewHelp
		return BoardDraw
	}
	back := name == "ESC" || name == "C-g"
	switch b.view {
	case ViewHelp:
		if back || name == "?" {
			b.view = b.helpFrom
			return BoardDraw
		}
		return BoardNone
	case ViewLog:
		if back {
			b.view = b.log.from
			return BoardDraw
		}
		return b.log.key(name)
	case ViewRun:
		switch {
		case back:
			b.view = b.from
			return BoardDraw
		case name == "l":
			return BoardRunLog
		case name == "s":
			return b.askStopRun(m, b.open)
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
		// With a stop after the lanes in hand set, n opens the stop
		// question, where only y stops every lane now; k moves the
		// selection here as everywhere, and withdraws the stop only at the
		// question.
		if m.State.StopAfter != nil && name == "n" {
			b.asking = true
			return BoardDraw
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
		case "s":
			return b.askStopRun(m, b.Selected(m, now))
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

// askStopRun opens the stop of the lane of issue, where it is in hand and no
// stop of it was asked yet.
func (b *Board) askStopRun(m *Model, issue string) BoardAction {
	if r := m.Find(issue); r != nil && r.InHand() && !b.stopping[issue] {
		b.confirming, b.target = true, issue
		return BoardDraw
	}
	return BoardNone
}

// ShowLog opens the log view on lines, titled by path (the parts of the
// path the log is of, general to specific), from the view drawn.
func (b *Board) ShowLog(path []string, lines []string) {
	from := b.view
	if from == ViewLog {
		from = b.log.from
	}
	b.log = pager{path: path, from: from}
	b.log.take(lines)
	b.view = ViewLog
}

// LogLines takes the log's lines again, read afresh while the log is open:
// it follows the end where it follows.
func (b *Board) LogLines(lines []string) { b.log.take(lines) }

// LogOpen reports whether the log view is drawn, and the path it is of.
func (b *Board) LogOpen() ([]string, bool) {
	if b.view != ViewLog {
		return nil, false
	}
	return b.log.path, true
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
