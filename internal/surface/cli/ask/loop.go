package ask

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// ErrInterrupted is Ctrl-C at a question: the terminal is restored and a
// newline written, nothing is recorded for the question, and the front door
// keeps the answers already given and exits 130.
var ErrInterrupted = errors.New("interrupted")

// ErrExplain is ? answered at a question put with Terminal.Explain: nothing
// is recorded, and the front door shows the question's full explanation and
// asks it again (itd-2610240823055889, criterion 6).
var ErrExplain = errors.New("the full explanation was asked for")

// ErrBack is ESC on a list with nothing typed, on a Terminal that allows it
// (Back): the person goes back one step, and nothing is recorded.
var ErrBack = errors.New("went back a step")

// ErrDetails is d on a list that offers the details of a row: the list returns
// the row the cursor was on, and the caller shows them and asks again.
var ErrDetails = errors.New("the details of a row were asked for")

// ExitInterrupted is the exit code a front door ends with on ErrInterrupted:
// 128 plus SIGINT, as a shell reports an interrupted command.
const ExitInterrupted = 130

// Terminal is where the answer loop puts a question: the keyboard it reads,
// the stream it draws on, and how it draws. The question is drawn on Out,
// which a front door makes stderr, so a --json result on stdout stays clean.
//
// A caller under signal.NotifyContext (or any handler of its own for SIGINT,
// SIGTERM or SIGHUP) must not draw: while an arrow-key list is up, such a
// signal from outside restores the terminal and is raised again with its
// default action (term.RawSession), so the process ends as on an unhandled
// signal, and neither the caller's handler nor any deferred cleanup runs. What
// such an end must clear away is Leaving's to do.
type Terminal struct {
	// In is the terminal the person answers at.
	In *os.File
	// Out is where the question is drawn.
	Out io.Writer
	// Getenv reads the environment (TERM, ABCD_ACCESSIBLE, ACCESSIBLE, and
	// COLUMNS and LINES for a size the terminal does not answer).
	Getenv func(string) string
	// Mode is the colour rung (term.ResolveColorMode).
	Mode term.ColorMode
	// ASCII draws the marks without a UTF-8 locale.
	ASCII bool
	// Explain makes ? answer the question with ErrExplain: a request for its
	// full explanation, never an answer. In the numbered reader it is a line
	// holding ? alone; in the arrow-key list, ? as the first key typed.
	Explain bool
	// Above are lines drawn above the question, already painted and safe
	// (a setup's answers so far), redrawn with it each time.
	Above []string
	// Back lets ESC with nothing typed go back a step: Put returns ErrBack.
	Back bool
	// Erase clears the question from the screen once it is answered,
	// instead of leaving its one-line record: the caller draws the next
	// step where it stood.
	Erase bool
	// Withhold, where set, reports true for a typed value the caller refuses,
	// which must not outlast its question.
	Withhold func(typed string) bool
	// Leaving, where set, runs when a signal from outside ends the process
	// while a list is up: what the caller must clear away then, since nothing
	// after the question runs. It runs on the session's signal goroutine,
	// before the process ends.
	Leaving func()
	// Roots are where Put reads the interview.list setting from
	// (layered.InterviewList): the machine's ~/.abcd.noindex/config.json under
	// Roots.Home, a repository's under Roots.Repo refused.
	Roots layered.Roots
}

// Mode is how the answer loop takes a choice.
type Mode int

const (
	// Arrows is the arrow-key list with typing to narrow, in raw mode.
	Arrows Mode = iota
	// Numbered reads whole lines and never touches the terminal's modes.
	Numbered
)

func (m Mode) String() string {
	if m == Numbered {
		return "numbered"
	}
	return "arrows"
}

// SelectMode picks the mode (spc-2610030911534855, "The numbered fallback";
// open question 2, decided to honour both variables): numbered under TERM=dumb,
// which cannot move its cursor; numbered for ABCD_ACCESSIBLE non-empty, else
// ACCESSIBLE non-empty, so a screen-reader user who cannot set a file first
// gets it for one session, and abcd's own variable is the one named when both
// are set; numbered for interview.list set to numbered; arrows otherwise. why
// says which, or is empty for the default.
func SelectMode(getenv func(string) string, list string) (m Mode, why string) {
	switch {
	case getenv("TERM") == "dumb":
		return Numbered, "this terminal (TERM=dumb) cannot move its cursor"
	case getenv("ABCD_ACCESSIBLE") != "":
		return Numbered, "ABCD_ACCESSIBLE is set"
	case getenv("ACCESSIBLE") != "":
		return Numbered, "ACCESSIBLE is set"
	case list == layered.InterviewListNumbered:
		return Numbered, "interview.list is numbered"
	}
	return Arrows, ""
}

// keyHook, when set, sees every key the arrow-key loop applies; the restore
// tests panic from it to prove a panic inside the loop restores the terminal.
var keyHook func(Key)

// idleHook, when set, is called each time the arrow-key loop is about to wait
// for keys, with everything before it applied and drawn. Only a test sets it,
// to read the screen without waiting for a quiet moment.
var idleHook func()

// Put asks a at the terminal and returns its answers, one per part. It holds a
// to the structural check first (as Prepare does), reads interview.list
// through layered.InterviewList (a refusal is said in one line on Out; a
// repository's fault is passed over for the machine's setting, a fault in the
// machine's own file gives the numbered reader), then takes the answer in the
// mode SelectMode picks; an arrow-key list the terminal cannot take
// (TERM=dumb, or raw mode refused) falls to the numbered reader with one line
// on Out saying so, never a failed interview. Ctrl-C returns ErrInterrupted.
func (t Terminal) Put(a question.Ask) ([]Answer, error) {
	if err := check(a); err != nil {
		return nil, err
	}
	if t.Getenv == nil {
		t.Getenv = func(string) string { return "" }
	}
	list, note := t.listSetting()
	if note != "" {
		if _, err := fmt.Fprintln(t.Out, note); err != nil {
			return nil, err
		}
	}
	m, why := SelectMode(t.Getenv, list)
	if m == Numbered {
		if t.Getenv("TERM") == "dumb" {
			if _, err := fmt.Fprintf(t.Out, "abcd: %s, so the list is numbered.\n", why); err != nil {
				return nil, err
			}
		}
		return t.numbered(a)
	}
	got, err := t.arrows(a)
	var refused *rawRefused
	if errors.As(err, &refused) {
		if _, werr := fmt.Fprintf(t.Out, "abcd: this terminal refused the arrow-key list (%v), so the list is numbered.\n", refused.err); werr != nil {
			return nil, werr
		}
		return t.numbered(a)
	}
	return got, err
}

// listSetting reads interview.list for Put, and the one line to say when it
// was refused (sanitised: a refusal can echo a key a file holds), or "". A
// refusal never fails the interview, and a repository never decides how the
// person is asked: a fault the repository layer holds (the key set there, a
// misspelt key under interview, a malformed file) is passed over by reading
// the machine's file alone, so the person's own setting stands; a fault in
// the machine's own file gives the numbered list, which is always safe.
func (t Terminal) listSetting() (list, note string) {
	v, err := layered.InterviewList(t.Roots)
	if err == nil {
		return v.V, ""
	}
	if t.Roots.Repo != "" {
		mv, merr := layered.InterviewList(layered.Roots{Home: t.Roots.Home, HomeRefused: t.Roots.HomeRefused})
		if merr == nil {
			return mv.V, fmt.Sprintf("abcd: %s; how the list is read is taken from this machine's settings alone.",
				termsafe.Sanitize(err.Error()))
		}
		err = merr
	}
	return layered.InterviewListNumbered, fmt.Sprintf("abcd: %s; the list is numbered.", termsafe.Sanitize(err.Error()))
}

// rawRefused is raw mode refused by the terminal: the caller falls back.
type rawRefused struct{ err error }

func (r *rawRefused) Error() string { return r.err.Error() }

// asked is what the loop holds on the terminal: a question's numbered list
// (Picker), a plain list (listState), or a plan to say yes to (planState).
type asked interface {
	// Apply takes one key and says what the loop then does.
	Apply(Key) Outcome
	// takes is the pace its keys are read at now.
	takes() pace
	// dropped is told that of the keys of one read only acts were used.
	dropped(keys, acts []Key)
	// draw is its lines in the frame f, for a window of rows rows with above
	// lines drawn over it.
	draw(f Frame, rows, above int) []string
	// leaves is what stands in its place once it ends on out; keep leaves it
	// on the screen as it was.
	leaves(out Outcome, f Frame) (lines []string, keep bool)
}

// loop is one list on a terminal, and what of it is on screen. mu serialises
// the drawing between the key loop and the session's signal goroutine (a
// resize, a continue).
type loop struct {
	t Terminal
	q asked

	mu       sync.Mutex
	s        *session
	drawn    []string // the lines on screen, before any was cut to the width
	width    int      // the width the screen was drawn at
	finished bool
	err      error // a write that failed on the signal goroutine
}

// arrows runs the arrow-key list in raw mode.
func (t Terminal) arrows(a question.Ask) ([]Answer, error) {
	p := NewPicker(a)
	p.withhold = t.Withhold
	if t.Explain {
		p.AllowExplain()
	}
	if t.Back {
		p.AllowBack()
	}
	out, err := t.run(p)
	switch {
	case err != nil:
		return nil, err
	case out == Interrupted:
		_, _ = io.WriteString(t.Out, lineEnd)
		return nil, ErrInterrupted
	case out == Explain:
		return nil, ErrExplain
	case out == Back:
		return nil, ErrBack
	}
	return p.Answers(), nil
}

// run holds q on the terminal in raw mode, its cursor hidden, until a key ends
// it, and returns how it ended. The terminal is restored, and the cursor
// shown, on every way out: the deferred guard on a return or a panic, and the
// session's own handler for a signal from outside.
func (t Terminal) run(q asked) (Outcome, error) {
	l := &loop{t: t, q: q}
	// The session's goroutine may call a hook before s is set below, so mu is
	// held until it is.
	var s *session
	err := l.locked(func() (err error) {
		s, err = startSession(t.In, t.Out, term.Hooks{Resized: l.redrawAll, Continued: l.redrawFresh, Leaving: l.leaving})
		l.s = s
		return err
	})
	if err != nil {
		return Pending, &rawRefused{err: err}
	}
	defer s.guard()
	defer l.end()
	// Keys typed ahead (during a wait, left from the last answer, or while the
	// question is drawn) never answer this question, and a moment passes after
	// it appears before one does (answering), so one burst of ENTERs answers
	// one question.
	if err := discard(t.In); err != nil {
		return Pending, err
	}
	var gate term.EnterGate

	err = l.locked(func() error { return l.draw(false) })
	if err == nil {
		err = discard(t.In)
	}
	if err != nil {
		return Pending, err
	}
	gate.Open()
	buf := make([]byte, 256)
	var pending []byte
	for {
		if idleHook != nil {
			idleHook()
		}
		n, rerr := t.In.Read(buf)
		pending = append(pending, buf[:n]...)
		var keys []Key
		keys, pending = DecodeKeys(pending)

		out, err := l.act(keys, gate.Admits())
		if out != Pending || err != nil {
			return out, err
		}
		if rerr != nil {
			if rerr == io.EOF {
				rerr = errors.New("the terminal closed before the question was answered")
			}
			return Pending, rerr
		}
	}
}

// act applies the keys of one read that may answer, and draws what changed. An
// outcome other than Pending ends the question, its place on screen already
// cleared or left as leaves says.
func (l *loop) act(keys []Key, ready bool) (Outcome, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return Pending, l.err
	}
	acts, dropped := answering(keys, ready, l.q.takes())
	for _, k := range acts {
		if keyHook != nil {
			keyHook(k)
		}
		switch out := l.q.Apply(k); out {
		case Pending:
		case Suspended:
			if err := l.rest(); err != nil {
				return Pending, err
			}
			if err := l.s.suspend(); err != nil {
				return Pending, err
			}
			if p, ok := l.q.(*Picker); ok {
				p.resting = false
			}
			// The shell has written since the stop: draw anew beneath it.
			l.drawn = nil
		default:
			if err := l.rest(); err != nil {
				return out, err
			}
			l.finished = true
			return out, l.leave(out)
		}
	}
	if dropped {
		l.q.dropped(keys, acts)
	}
	return Pending, l.draw(false)
}

// rest draws the question without a typed value it may not leave on screen
// (Terminal.Withhold), before it ends or is paused. The caller holds mu.
func (l *loop) rest() error {
	p, ok := l.q.(*Picker)
	if !ok || p.withhold == nil || l.finished || len(l.drawn) == 0 {
		return nil
	}
	p.resting = true
	return l.draw(false)
}

// locked runs f holding mu, which is released however f ends.
func (l *loop) locked(f func() error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return f()
}

// signalWait bounds a wait for mu on the session's signal goroutine, which a
// signal's way out runs on. It is longer than a stop holds mu.
const signalWait = time.Second

// lockSoon takes mu for a hook on the session's signal goroutine, and reports
// false where it is not free within signalWait.
func (l *loop) lockSoon() bool {
	for until := time.Now().Add(signalWait); !l.mu.TryLock(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(until) {
			return false
		}
	}
	return true
}

// end ends the drawing of a question on the way out of run. After a key has
// ended the question, it does nothing.
func (l *loop) end() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.close()
}

// close is end with mu held. A drawing that panics here goes no further: the
// way out goes on, and a panic already under way is the one reported.
func (l *loop) close() {
	done := false
	defer func() {
		if !done {
			_ = recover()
		}
	}()
	_ = l.rest()
	l.finished = true
	done = true
}

// leaving is the hook for a way out the program does not take itself.
func (l *loop) leaving() {
	if l.lockSoon() {
		func() {
			defer l.mu.Unlock()
			l.close()
		}()
	}
	if l.t.Leaving != nil {
		l.t.Leaving()
	}
}

// redrawAll is the resize hook: the whole question at the new width.
func (l *loop) redrawAll() {
	if !l.lockSoon() {
		return
	}
	defer l.mu.Unlock()
	if l.finished || l.err != nil {
		return
	}
	l.err = l.draw(true)
}

// redrawFresh is the continue hook after a stop from outside: the shell has
// written since, so the question is drawn anew beneath, not over, it.
func (l *loop) redrawFresh() {
	if !l.lockSoon() {
		return
	}
	defer l.mu.Unlock()
	if l.finished || l.err != nil || l.s == nil {
		return
	}
	l.s.hide()
	l.drawn = nil
	l.err = l.draw(true)
}

// draw redraws the question in place, with cursor-up and erase-line alone and
// never the alternate screen, so the Terminal's scrollback keeps the
// interview. Only the lines from the first that changed are written, and where
// none did, as after a key with no meaning, not one byte is; full writes every
// line, as a new width does. A drawing that does not return, as in a panic, is
// the last one. The caller holds mu.
func (l *loop) draw(full bool) error {
	finished := l.finished
	l.finished = true
	err := l.render(full)
	l.finished = finished
	return err
}

// render is draw's work.
func (l *loop) render(full bool) error {
	cols, rows := term.Size(l.t.In, l.t.Getenv)
	f := Frame{Width: cols, Mode: l.t.Mode, ASCII: l.t.ASCII}
	lines := slices.Concat(l.t.Above, l.q.draw(f, rows, len(l.t.Above)))
	same := 0
	if !full && l.width == cols {
		for same < min(len(lines), len(l.drawn)) && lines[same] == l.drawn[same] {
			same++
		}
		if same == len(lines) && same == len(l.drawn) {
			return nil
		}
	}
	if err := l.t.paint(lines[same:], len(l.drawn)-same, rows, cols); err != nil {
		return err
	}
	l.drawn, l.width = lines, cols
	return nil
}

// leave replaces the question on screen with what it leaves there, nothing
// where the caller draws the next step in its place (Erase). Those lines are
// written whole, never cut: they are the record of the answer the scrollback
// keeps, and nothing is drawn over them. paint erases every old row before
// writing them (cols 0), so a line the terminal wraps lands on an erased row
// and leaves none stale. The caller holds mu.
func (l *loop) leave(out Outcome) error {
	lines, keep := l.q.leaves(out, Frame{Mode: l.t.Mode, ASCII: l.t.ASCII})
	if keep {
		return nil
	}
	if l.t.Erase {
		lines = nil
	}
	_, rows := term.Size(l.t.In, l.t.Getenv)
	return l.t.paint(lines, len(l.drawn), rows, 0)
}

// lineEnd ends every line abcd draws at a terminal. Raw mode clears OPOST, and
// so may a program that ran before: a bare line feed would then start the next
// line under the end of this one.
const lineEnd = "\r\n"

// writeLines writes lines, each starting at the margin whatever mode the
// terminal is in.
func writeLines(w io.Writer, lines ...string) error {
	var b strings.Builder
	for _, ln := range lines {
		b.WriteString("\r" + ln + lineEnd)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// paint moves up over the onScreen lines last drawn (no further than the
// window's top), writes lines over them, each erased first, erases what is
// left of the old ones, and leaves the cursor beneath the new lines.
//
// The move up counts lines, so each line must take one row: with cols above
// zero, a line wider than cols-1 columns (a long typed filter, a label that is
// one word wider than its column, material the wrap could not break) is cut
// to fit (fit), or the terminal would wrap it onto a row the next move up
// never reaches, leaving the old drawing's top on screen. With cols zero the
// lines are written whole, so every old row is erased before any is written.
func (t Terminal) paint(lines []string, onScreen, rows, cols int) error {
	const eraseLine = "\x1b[2K"
	var b strings.Builder
	up := min(onScreen, max(rows-1, 0))
	if up > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", up)
		if cols == 0 {
			// A line written whole may wrap onto the next old row, which the
			// per-line erase below never reaches: erase every old row first.
			_ = writeLines(&b, slices.Repeat([]string{eraseLine}, up)...)
			fmt.Fprintf(&b, "\x1b[%dA", up)
		}
	}
	ellipsis := "…"
	if t.ASCII {
		ellipsis = "..."
	}
	for _, ln := range lines {
		if cols > 0 {
			ln = fit(ln, cols-1, ellipsis)
		}
		_ = writeLines(&b, eraseLine+ln)
	}
	if extra := up - len(lines); extra > 0 {
		_ = writeLines(&b, slices.Repeat([]string{eraseLine}, extra)...)
		fmt.Fprintf(&b, "\x1b[%dA", extra)
	}
	_, err := io.WriteString(t.Out, b.String())
	return err
}

// fit cuts a drawn line to at most limit columns, ending it with ellipsis when
// it is cut. The CSI sequences the drawing composes (colour) take no column
// and are kept; a cut line that held one ends with a reset, so a colour the
// cut left open never runs on. Whether a line fits is textwidth.Columns' word:
// a wide rune two, at most two marks on a rune none, and any further mark one,
// so a run of marks is never taken for a short line. The cut itself measures a
// rune at a time, where a mark has no rune before it and counts one, so it
// errs towards cutting early, never late. Untrusted text reaches here
// sanitised (Safe), so the only escapes are the drawing's.
func fit(line string, limit int, ellipsis string) string {
	limit = max(limit, 1)
	if textwidth.Columns(stripCSI(line)) <= limit {
		return line
	}
	keep := limit - textwidth.Columns(ellipsis)
	if keep < 0 {
		keep, ellipsis = limit, ""
	}
	var b strings.Builder
	cols, styled := 0, false
	for i := 0; i < len(line); {
		if n := csiLen(line[i:]); n > 0 {
			b.WriteString(line[i : i+n])
			i, styled = i+n, true
			continue
		}
		r, size := utf8.DecodeRuneInString(line[i:])
		w := textwidth.Columns(string(r))
		if cols+w > keep {
			break
		}
		b.WriteRune(r)
		cols += w
		i += size
	}
	b.WriteString(ellipsis)
	if styled {
		b.WriteString(reset)
	}
	return b.String()
}

// csiLen is the length of the CSI sequence s starts with (ESC '[', parameter
// and intermediate bytes, one final byte), or zero.
func csiLen(s string) int {
	if len(s) < 2 || s[0] != 0x1b || s[1] != '[' {
		return 0
	}
	for j := 2; j < len(s); j++ {
		if s[j] >= 0x40 && s[j] <= 0x7e {
			return j + 1
		}
	}
	return 0
}

// stripCSI is s without its CSI sequences.
func stripCSI(s string) string {
	if !strings.Contains(s, "\x1b[") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if n := csiLen(s[i:]); n > 0 {
			i += n
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
