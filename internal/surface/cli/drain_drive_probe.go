package cli

// drain_drive_probe.go is the pure half of asking the drive's terminal what it
// can do (spc-2611251808081374, "What the terminal is asked" and "The terminal
// is a trust boundary"; step 9): the questions, written as one, and a parser
// that reads the terminal's input as hostile and takes from it only the
// answers asked for. It starts no goroutine and touches no terminal: the
// caller writes driveProbeQuestions, notes the time, hands every read to
// driveProbe.feed with the time it came, calls expire once deadline has
// passed, and feeds each probeRead that feed and expire return to the key
// reader (drivekeys.Reader.Feed) at its own time, in order, marking the
// reader's Read for one whose Holding is set as Unclean and Several.
//
// What is held. A sequence that may yet be an answer is held across reads,
// but never longer than drivekeys.EscWait after its last byte, the wait after
// which the key reader would decide it anyway, and only while a question is
// open. Held bytes go back stamped with the time of the read that brought
// them, so the key reader is fed the reads and times it would have been fed
// without the probe, less the answers taken; and a read whose bytes end in a
// held sequence is reported Holding, as the key reader would have flagged it
// for ending inside a sequence. Once drivekeys.EscWait has passed with
// nothing held, the parser starts afresh, as the key decoder does.
//
// What is taken. An answer is taken only while its question is open, which is
// for driveAnswerWait (200 milliseconds) after it was asked on the caller's
// clock, and for the start's questions only until the device attributes
// answer, which a terminal sends last. It is taken only in the form asked
// for, within driveProbeAnswerBound bytes, once. Every other byte is given
// back in order, so the key decoder sees the input with whole answers taken
// out and drops whole any sequence that is no key. An answer is not taken
// inside a bracketed paste, nor where taking it out would join the bytes
// around it into something the terminal never sent: after a lone Esc, an
// Esc and 'O', or an unfinished character, and where it cuts a sequence or a
// control string. A cursor report is taken only with a row and a column
// inside the window the caller gives, never in the form of a modified F3
// (takeCursorReport).

import (
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// driveProbeAnswerBound is the most bytes one answer may take, the device
// attributes' long list included. A sequence longer than that is no answer.
const driveProbeAnswerBound = 64

// driveProbeGlyph is the character the width question draws: a box rule,
// which East Asian Width counts ambiguous, and one the drive itself draws.
const driveProbeGlyph = "─"

// driveCursorQuestion asks where the cursor is (DSR 6); a terminal answers
// ESC [ row ; col R.
const driveCursorQuestion = "\x1b[6n"

// driveProbeModes are the private modes asked about with DECRQM, in the order
// asked: synchronised frames, in-band size reports, focus events and
// bracketed paste.
var driveProbeModes = [...]int{2026, 2048, 1004, 2004}

// driveProbeQuestions is every question, as one write: the four modes, the
// keyboard protocol, the width of one ambiguous character, and the device
// attributes last, which every terminal answers, so an old one that answers
// nothing else ends the wait at once.
//
// The width question returns to the line's first column, draws the glyph,
// asks where the cursor is, then returns to the first column and erases to
// the line's end: the caller writes it with the cursor on a line of its own,
// at the start before the region is drawn. Column 2 says the glyph took one
// column, column 3 two.
//
// Bracketed paste is switched on before the questions are written (by
// drivescreen.Switched), so its answer says whether the terminal took it.
func driveProbeQuestions() []byte {
	var b []byte
	for _, m := range driveProbeModes {
		b = append(b, "\x1b[?"...)
		b = strconv.AppendInt(b, int64(m), 10)
		b = append(b, "$p"...)
	}
	b = append(b, "\x1b[?u"...)
	b = append(b, '\r')
	b = append(b, driveProbeGlyph...)
	b = append(b, driveCursorQuestion...)
	b = append(b, "\r\x1b[K"...)
	b = append(b, "\x1b[c"...)
	return b
}

// driveTermFeatures is what the terminal answered for. Anything not answered
// is off.
type driveTermFeatures struct {
	Frames      bool // mode 2026 recognised: frames written as one
	SizeReports bool // mode 2048 recognised: in-band size reports
	Focus       bool // mode 1004 recognised: focus events
	Keyboard    bool // the keyboard protocol answered
	// Paste is mode 2004 recognised; PasteConfirmed is the mode reported set,
	// which only a terminal that took the switch-on written before the
	// question reports. Bracketed paste is switched on wherever a region is
	// redrawn either way; only the confirmation lifts the 100-millisecond
	// floor on a stop's key.
	Paste, PasteConfirmed bool
	// AmbiguousWide is the glyph reported two columns wide: the drive draws
	// with the ASCII glyph set (drivescreen.Frame.AmbiguousWide).
	AmbiguousWide bool
	// Attributes is the device attributes answered. Every terminal answers
	// them, so they switch nothing on.
	Attributes bool
}

// anyAnswered reports whether the terminal answered for any feature: a mode
// recognised or the keyboard protocol. It is what links, the progress report
// and the window's title wait on.
func (f driveTermFeatures) anyAnswered() bool {
	return f.Frames || f.SizeReports || f.Focus || f.Keyboard || f.Paste
}

// floorLifted reports whether a stop's key may come sooner than 100
// milliseconds after the key before it: only where bracketed paste was
// confirmed.
func (f driveTermFeatures) floorLifted() bool { return f.PasteConfirmed }

// links reports whether a pull request's number may carry a link.
func (f driveTermFeatures) links() bool { return f.anyAnswered() }

// progress reports whether a progress report may be written; --no-progress
// is the caller's to apply.
func (f driveTermFeatures) progress() bool { return f.anyAnswered() }

// title reports whether the window's title may be pushed, set and popped.
func (f driveTermFeatures) title() bool { return f.anyAnswered() }

// notify reports whether a notification may be written, while the window is
// unfocused; --no-notify is the caller's to apply.
func (f driveTermFeatures) notify() bool { return f.Focus }

// clipboard reports whether a copy may be written to the clipboard.
func (f driveTermFeatures) clipboard() bool { return f.Keyboard }

// switchOn marks on s each mode the terminal answered for, and the window's
// title where anything was answered, and returns what switches them on, for
// one write. Bracketed paste is not among them: it went on before the
// questions. Neither is the progress report, whose flag is the caller's: the
// caller marks it on with its first report.
func (f driveTermFeatures) switchOn(s *drivescreen.Switched) string {
	var out string
	for _, c := range []struct {
		on   bool
		feat drivescreen.Feature
	}{
		{f.Frames, drivescreen.FeatureFrames},
		{f.Keyboard, drivescreen.FeatureKeyboard},
		{f.Focus, drivescreen.FeatureFocus},
		{f.SizeReports, drivescreen.FeatureSizeReports},
		{f.title(), drivescreen.FeatureTitle},
	} {
		if c.on {
			out += s.On(c.feat)
		}
	}
	return out
}

// probeState is where the parser stands in the terminal's input.
type probeState uint8

const (
	probeGround    probeState = iota
	probeEsc                  // after an Esc
	probeCSI                  // inside a CSI sequence
	probeSS3                  // after Esc and 'O'
	probeString               // inside a control string (OSC, DCS, APC, PM, SOS)
	probeStringEsc            // after an Esc inside a control string
)

// driveProbe takes the terminal's answers out of its input. It keeps no
// clock: each call is given the time. It is not safe for concurrent use.
type driveProbe struct {
	asked      time.Time // when the start's questions were written
	cols, rows int       // the window they were asked in

	// What has been answered, and whether the start's questions are over.
	modes      [len(driveProbeModes)]bool
	modeValue  [len(driveProbeModes)]int
	keyboard   bool
	widthTaken bool
	wide       bool
	attributes bool
	closed     bool

	// A cursor question asked since (askCursor).
	cursorAsked          bool
	cursorAt             time.Time
	cursorCols           int
	cursorRows           int
	cursorRow, cursorCol int
	cursorTaken          bool

	// The parser.
	state   probeState
	held    []byte      // the current sequence's bytes, not yet given back
	heldAt  []time.Time // the time of the read that brought each held byte
	heldIn  []uint64    // the number of that read
	read    uint64      // the number of the read being fed, from 1
	whole   bool        // held is the whole of the current sequence, so it may be taken
	now     time.Time   // the time of the read being fed
	noTake  bool        // the current sequence cut another or follows an open one
	tail    [4]byte
	tailLen int
	cur     [8]byte // the current sequence's first bytes, to know a paste marker
	curLen  int
	pasting bool
	lastAt  time.Time
}

// newDriveProbe is a parser for the start's questions, written at asked in a
// window of cols by rows.
func newDriveProbe(asked time.Time, cols, rows int) *driveProbe {
	return &driveProbe{asked: asked, cols: cols, rows: rows}
}

// askCursor opens a cursor question written at at, in a window of cols by
// rows (after a resize): its answer is taken until driveAnswerWait has passed
// and read with cursor. A new question drops the last answer.
func (p *driveProbe) askCursor(at time.Time, cols, rows int) {
	p.cursorAsked, p.cursorAt, p.cursorCols, p.cursorRows = true, at, cols, rows
	p.cursorTaken, p.cursorRow, p.cursorCol = false, 0, 0
}

// cursor is the answer to the last cursor question, or false.
func (p *driveProbe) cursor() (row, col int, ok bool) {
	return p.cursorRow, p.cursorCol, p.cursorTaken
}

// features is what the terminal has answered for so far.
func (p *driveProbe) features() driveTermFeatures {
	on := func(i int) bool { return p.modes[i] && p.modeValue[i] >= 1 && p.modeValue[i] <= 3 }
	paste := len(driveProbeModes) - 1
	return driveTermFeatures{
		Frames:         on(0),
		SizeReports:    on(1),
		Focus:          on(2),
		Paste:          on(paste),
		PasteConfirmed: p.modes[paste] && (p.modeValue[paste] == 1 || p.modeValue[paste] == 3),
		Keyboard:       p.keyboard,
		AmbiguousWide:  p.widthTaken && p.wide,
		Attributes:     p.attributes,
	}
}

// done reports whether the start's questions are over at now: the device
// attributes answered, or driveAnswerWait passed. The caller waits no longer.
func (p *driveProbe) done(now time.Time) bool {
	return p.attributes || !now.Before(p.asked.Add(driveAnswerWait))
}

// startOpen reports whether the start's questions take answers at now.
func (p *driveProbe) startOpen(now time.Time) bool {
	return !p.closed && !p.attributes && now.Before(p.asked.Add(driveAnswerWait))
}

// cursorOpen reports whether the cursor question takes an answer at now.
func (p *driveProbe) cursorOpen(now time.Time) bool {
	return p.cursorAsked && !p.cursorTaken && now.Before(p.cursorAt.Add(driveAnswerWait))
}

// open reports whether any question takes an answer at now.
func (p *driveProbe) open(now time.Time) bool { return p.startOpen(now) || p.cursorOpen(now) }

// deadline is when expire next has something to decide: the end of an open
// question's wait, or drivekeys.EscWait after the last held byte. False when
// there is nothing to decide.
func (p *driveProbe) deadline() (time.Time, bool) {
	var at time.Time
	ok := false
	earliest := func(t time.Time) {
		if !ok || t.Before(at) {
			at, ok = t, true
		}
	}
	if !p.closed && !p.attributes {
		earliest(p.asked.Add(driveAnswerWait))
	}
	if p.cursorAsked && !p.cursorTaken {
		earliest(p.cursorAt.Add(driveAnswerWait))
	}
	if n := len(p.heldAt); n > 0 {
		earliest(p.heldAt[n-1].Add(drivekeys.EscWait))
	}
	return at, ok
}

// probeRead is bytes the probe gives back for the key reader, at the time of
// the read that brought them. Holding is set on a read whose bytes ended in a
// sequence the probe still holds: the key reader would have flagged that read
// for ending inside a sequence, so the caller marks it Unclean and Several.
//
// Bytes of two reads are never one probeRead, even at one time: the key
// reader judges each read on its own.
type probeRead struct {
	At      time.Time
	Bytes   []byte
	Holding bool
	read    uint64 // the number of the read that brought them
}

// expire closes what has run out at now: the questions whose wait has passed
// and a held sequence drivekeys.EscWait old; and once no question is open it
// gives back whatever is still held.
func (p *driveProbe) expire(now time.Time) []probeRead {
	out := p.settle(nil, now)
	if len(p.held) > 0 && !p.open(now) {
		out = p.release(out)
	}
	return out
}

// settle closes what has run out at now, and gives back a held sequence the
// key reader would have decided by now.
func (p *driveProbe) settle(out []probeRead, now time.Time) []probeRead {
	if !now.Before(p.asked.Add(driveAnswerWait)) {
		p.closed = true
	}
	if p.cursorAsked && !p.cursorTaken && !now.Before(p.cursorAt.Add(driveAnswerWait)) {
		p.cursorAsked = false
	}
	if p.pasting && now.Sub(p.lastAt) >= drivekeys.PasteQuiet {
		p.pasting = false // as the key reader ends a paste whose end never came
	}
	switch n := len(p.heldAt); {
	case n > 0 && !now.Before(p.heldAt[n-1].Add(drivekeys.EscWait)):
		// The key reader decides an unfinished sequence once EscWait has
		// passed: it is no answer now, and the decoder starts afresh.
		out = p.release(out)
		p.fresh()
	case n == 0 && !now.Before(p.lastAt.Add(drivekeys.EscWait)):
		p.fresh()
	}
	return out
}

// fresh starts the parser afresh, as the key decoder is once its wait has
// decided what it held.
func (p *driveProbe) fresh() {
	p.state, p.tailLen, p.noTake, p.whole = probeGround, 0, false, false
}

// feed takes one read, b, that came at now, and returns its bytes with the
// answers taken out, for the key reader: what was held from earlier reads
// and is now given back, at their own times, then this read's, at now. The
// last probeRead is always this read's, empty where nothing of it is given
// back; the caller feeds the key reader nothing for an empty one, so the
// reads it does feed come in time order.
func (p *driveProbe) feed(b []byte, now time.Time) []probeRead {
	out := p.settle(nil, now)
	p.lastAt, p.now = now, now
	p.read++
	for i := 0; i < len(b); i++ {
		out = p.step(out, b[i], now)
	}
	if len(p.held) > 0 && !(p.whole && !p.noTake && !p.pasting && p.open(now)) {
		out = p.release(out)
	}
	if len(out) == 0 || out[len(out)-1].read != p.read {
		out = append(out, probeRead{At: now, read: p.read})
	}
	out[len(out)-1].Holding = len(p.held) > 0
	return out
}

// emitAt gives c back, as brought by read number n at at.
func (p *driveProbe) emitAt(out []probeRead, c byte, at time.Time, n uint64) []probeRead {
	copy(p.tail[:], p.tail[1:])
	p.tail[len(p.tail)-1] = c
	if p.tailLen < len(p.tail) {
		p.tailLen++
	}
	if k := len(out); k > 0 && out[k-1].read == n {
		out[k-1].Bytes = append(out[k-1].Bytes, c)
		return out
	}
	return append(out, probeRead{At: at, Bytes: []byte{c}, read: n})
}

// emit gives back c, of the read being fed.
func (p *driveProbe) emit(out []probeRead, c byte) []probeRead {
	return p.emitAt(out, c, p.now, p.read)
}

// hold holds c, of the read being fed.
func (p *driveProbe) hold(c byte) {
	p.held = append(p.held, c)
	p.heldAt = append(p.heldAt, p.now)
	p.heldIn = append(p.heldIn, p.read)
}

// release gives back what is held, each byte at its read's time: the current
// sequence can no longer be taken.
func (p *driveProbe) release(out []probeRead) []probeRead {
	for i, c := range p.held {
		out = p.emitAt(out, c, p.heldAt[i], p.heldIn[i])
	}
	p.drop()
	return out
}

// drop forgets what is held: taken as an answer, or given back.
func (p *driveProbe) drop() {
	p.held, p.heldAt, p.heldIn, p.whole = p.held[:0], p.heldAt[:0], p.heldIn[:0], false
}

// keep adds c to the current sequence: held while the sequence may still be
// an answer, given back at once otherwise.
func (p *driveProbe) keep(out []probeRead, c byte) []probeRead {
	if p.whole {
		p.hold(c)
		return out
	}
	return p.emit(out, c)
}

// begin starts a sequence at an Esc. cut is set where the Esc cut a sequence
// or a control string, which taking this one out would join to what follows.
func (p *driveProbe) begin(out []probeRead, cut bool) []probeRead {
	p.noTake = cut || p.openBefore()
	p.state = probeEsc
	p.drop()
	p.whole = true
	p.hold(0x1b)
	p.curLen = 0
	p.track(0x1b)
	return out
}

// track notes c as a byte of the current sequence.
func (p *driveProbe) track(c byte) {
	if p.curLen < len(p.cur) {
		p.cur[p.curLen] = c
	}
	p.curLen++
}

// openBefore reports whether what was given back ends unfinished for the key
// decoder: an Esc, an Esc and 'O', or the start of a character.
func (p *driveProbe) openBefore() bool {
	t := p.tail[len(p.tail)-p.tailLen:]
	if len(t) == 0 {
		return false
	}
	if t[len(t)-1] == 0x1b || len(t) >= 2 && t[len(t)-2] == 0x1b && t[len(t)-1] == 'O' {
		return true
	}
	for i := len(t) - 1; i >= 0; i-- {
		c := t[i]
		if c < 0x80 {
			return false
		}
		if c >= 0xc0 { // a lead byte: open unless its character is whole
			return !utf8.FullRune(t[i:])
		}
	}
	return false
}

// step reads one byte.
func (p *driveProbe) step(out []probeRead, c byte, now time.Time) []probeRead {
	const esc, can, sub, bel = 0x1b, 0x18, 0x1a, 0x07
	switch p.state {
	case probeGround:
		if c == esc {
			return p.begin(out, false)
		}
		return p.emit(out, c)

	case probeEsc:
		switch {
		case c == '[':
			p.state = probeCSI
			p.track(c)
			return p.keep(out, c)
		case c == ']' || c == 'P' || c == '_' || c == '^' || c == 'X':
			out = p.release(out)
			p.state = probeString
			return p.emit(out, c)
		case c == 'O':
			out = p.release(out)
			p.state = probeSS3
			return p.emit(out, c)
		case c == esc:
			// Esc before Esc: the first is a key, the second starts afresh
			// after it, open.
			out = p.release(out)
			return p.begin(out, false)
		}
		out = p.release(out)
		p.state = probeGround
		return p.emit(out, c)

	case probeSS3:
		p.state = probeGround
		if c >= 0x40 && c <= 0x7e {
			return p.emit(out, c)
		}
		return p.step(out, c, now) // openBefore sees the Esc and 'O'

	case probeCSI:
		switch {
		case c >= 0x40 && c <= 0x7e:
			p.track(c)
			out = p.keep(out, c)
			p.state = probeGround
			if p.whole && !p.noTake && !p.pasting && p.take(p.held, now) {
				p.drop()
				return out
			}
			out = p.release(out)
			p.markPaste()
			return out
		case c >= 0x20 && c <= 0x3f:
			p.track(c)
			out = p.keep(out, c)
			if p.whole && (len(p.held) > driveProbeAnswerBound || !answerByte(c)) {
				out = p.release(out)
			}
			return out
		case c == can || c == sub:
			out = p.keep(out, c)
			p.state = probeGround
			return p.release(out)
		case c == esc:
			out = p.release(out)
			return p.begin(out, true)
		}
		out = p.release(out)
		p.state = probeGround
		return p.step(out, c, now)

	case probeString:
		switch c {
		case bel, can, sub:
			p.state = probeGround
			return p.emit(out, c)
		case esc:
			// Held, not taken: what follows says whether it ends the string.
			p.state = probeStringEsc
			p.drop()
			p.hold(esc)
			return out
		}
		return p.emit(out, c)

	case probeStringEsc:
		if c == '\\' {
			p.state = probeGround
			out = p.release(out)
			return p.emit(out, c)
		}
		// A new Esc ends the string unterminated and starts a sequence, which
		// taking out would leave the string open over what follows: it is
		// never taken. Its Esc is held still, or already given back.
		p.state, p.noTake = probeEsc, true
		p.whole = len(p.held) > 0
		p.curLen = 0
		p.track(esc)
		return p.step(out, c, now)
	}
	return p.emit(out, c)
}

// markPaste follows the bracketed-paste markers: the sequence just ended,
// given back, is one when it is exactly ESC [ 200 ~ or ESC [ 201 ~.
func (p *driveProbe) markPaste() {
	if p.curLen != 6 {
		return
	}
	switch string(p.cur[:6]) {
	case "\x1b[200~":
		p.pasting = true
	case "\x1b[201~":
		p.pasting = false
	}
}

// answerByte reports whether c may stand inside an answer's parameters.
func answerByte(c byte) bool { return c >= '0' && c <= '9' || c == ';' || c == '?' || c == '$' }

// take takes seq, a whole CSI sequence, where it answers an open question in
// the form asked, and reports whether it did.
func (p *driveProbe) take(seq []byte, now time.Time) bool {
	if len(seq) > driveProbeAnswerBound || len(seq) < 4 {
		return false
	}
	body, final := seq[2:len(seq)-1], seq[len(seq)-1]
	start := p.startOpen(now)
	switch {
	case final == 'y' && start:
		return p.takeMode(body)
	case final == 'u' && start && !p.keyboard:
		if f, ok := probeFields(body, "?", 3, 1); ok && len(f) == 1 {
			p.keyboard = true
			return true
		}
	case final == 'c' && start:
		if _, ok := probeFields(body, "?", 4, 0); ok {
			p.attributes = true
			return true
		}
	case final == 'R':
		f, ok := probeFields(body, "", driveReportDigits, 2)
		if !ok {
			return false
		}
		row, col := f[0], f[1]
		if start && !p.widthTaken && (col == 2 || col == 3) && takeCursorReport(row, col, p.cols, p.rows) {
			p.widthTaken, p.wide = true, col == 3
			return true
		}
		if p.cursorOpen(now) && takeCursorReport(row, col, p.cursorCols, p.cursorRows) {
			p.cursorTaken, p.cursorRow, p.cursorCol = true, row, col
			return true
		}
	}
	return false
}

// takeMode takes a report of a mode asked about: ? mode ; value $, the value
// one digit from 0 to 4, once per mode.
func (p *driveProbe) takeMode(body []byte) bool {
	if len(body) < 2 || body[len(body)-1] != '$' {
		return false
	}
	body = body[:len(body)-1]
	semi := -1
	for i, c := range body {
		if c == ';' {
			semi = i
			break
		}
	}
	if semi < 0 || len(body)-semi-1 != 1 {
		return false
	}
	mode, ok := probeFields(body[:semi], "?", 4, 1)
	if !ok {
		return false
	}
	value := int(body[semi+1] - '0')
	if value < 0 || value > 4 {
		return false
	}
	for i, m := range driveProbeModes {
		if m == mode[0] && !p.modes[i] {
			p.modes[i], p.modeValue[i] = true, value
			return true
		}
	}
	return false
}

// probeFields reads body as prefix, then numbers of one to digits digits
// separated by single semicolons: exactly n of them, or at least one where n
// is 0.
func probeFields(body []byte, prefix string, digits, n int) ([]int, bool) {
	if len(body) < len(prefix) || string(body[:len(prefix)]) != prefix {
		return nil, false
	}
	body = body[len(prefix):]
	var out []int
	for len(body) > 0 || len(out) == 0 {
		j := 0
		for j < len(body) && body[j] >= '0' && body[j] <= '9' {
			j++
		}
		if j == 0 || j > digits {
			return nil, false
		}
		v, _ := strconv.Atoi(string(body[:j]))
		out = append(out, v)
		body = body[j:]
		if len(body) > 0 {
			if body[0] != ';' || len(body) == 1 {
				return nil, false
			}
			body = body[1:]
		}
	}
	if n > 0 && len(out) != n {
		return nil, false
	}
	return out, true
}
