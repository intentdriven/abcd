package cli

// drain_drive_term.go is the drive's terminal (spc-2611251805244246, "Terminal
// or plain", "The key mode" and "Every way out"; step 10): which window the
// drive's lines are drawn for and whether a region may be redrawn in it, the
// key mode while a region stands, the reader of the terminal's answers to the
// cursor-position question, and the one restoring exit path.
//
// Which children of the drive inherit the terminal. No child the drive starts
// takes the terminal as its standard input: Go starts a child whose Stdin is
// nil on the null device, and every child the drive starts is so started or
// fed a pipe of its own. No child is handed the terminal as its output: each
// one's standard output and error are a pipe the drive reads, a buffer, or the
// drive's log, and what the drive writes to the terminal goes through the one
// writer (driveScreen), masked. A child that opens the terminal device itself
// is the rule's one gap. Its read is closed off: each child is started either
// in a process group of its own, where key mode's ignored SIGTTIN, which it
// inherits, makes its read fail at once, or with terminal prompting switched
// off. Its write is not: a child in a group of its own keeps the drive's
// session and controlling terminal (procgroup sets the group alone), so it may
// open the device and write to it, unmasked, inside the region, whose row
// count the live writer then no longer matches. That write gains nothing this
// account could not do, and is an accepted gap beside F5 and F6 below (the
// full security review of the drive display's Milestone A, finding 3;
// accepted in dcn-2612050810152824, which says how to reverse it):
//
//   - in a process group of its own: every agent and the live proof's launch
//     (runner's launcher, procgroup.Lead, stdin the null device, output its
//     own pipes); a lane's preflight (drivePreflight, output to the log); a
//     release's rehearsal (driveRunCandidate, output to buffers);
//   - in the drive's group with prompting off: the git asks of origin
//     (gitutil.Net: GIT_TERMINAL_PROMPT=0, ssh BatchMode=yes), the forge's gh
//     calls (GH_PROMPT_DISABLED=1), and the local git and codesign reads,
//     which ask nothing and whose output is captured;
//   - none keeps the terminal: a re-execution onto a release (driveReexec)
//     replaces the process after key mode is restored, and the new process
//     enters key mode itself.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/term"
)

// driveMaxCols and driveMaxRows bound the window the drive draws for: a size
// the terminal or COLUMNS and LINES report past them is taken as them, so a
// hostile or broken size cannot make a bar of a million columns.
const (
	driveMaxCols = 1000
	driveMaxRows = 500
)

// clampWindow is a window's size held to what the drive draws for.
func clampWindow(cols, rows int) (int, int) {
	return min(max(cols, 0), driveMaxCols), min(max(rows, 0), driveMaxRows)
}

// driveWindow reports the window the drive's lines are drawn for, whether it
// is a terminal the drive may read, and whether a region may be redrawn in it
// (spc-2611251805244246, "Terminal or plain"). terminal is true only where the
// output is a terminal, the input is that same terminal, TERM is set and is
// not dumb, and the window is 20 columns or more; region where terminal is and
// the look is not plain. NO_COLOR is read for neither. Tests pin it, in the
// pattern of boardWidth.
//
// It is the one place the choice between keys and a redrawn region on one
// side, and plain lines on the other, is made.
var driveWindow = func(out io.Writer, in io.Reader, look string, getenv func(string) string) (cols, rows int, terminal, region bool) {
	o, ok := streamOf(out).(*os.File)
	if !ok || !term.IsTerminal(o) {
		return 0, 0, false, false
	}
	cols, rows = clampWindow(term.Size(o, getenv))
	i, ok := in.(*os.File)
	t := getenv("TERM")
	terminal = ok && term.IsTerminal(i) && sameTerminal(o, i) && t != "" && t != "dumb" && cols >= drivescreen.MinWidth
	return cols, rows, terminal, terminal && look != drivescreen.LookPlain.String()
}

// sameTerminal reports whether a and b are one terminal device.
func sameTerminal(a, b *os.File) bool {
	sa, err := a.Stat()
	if err != nil {
		return false
	}
	sb, err := b.Stat()
	return err == nil && os.SameFile(sa, sb)
}

// driveLook is the look a drive draws in: the one --accessible names, which
// the flag's validation has already held to drivescreen's names. It is the
// one place a look is chosen: high contrast and plain are built in, and no
// terminal is asked which it wants.
func driveLook(accessible string) drivescreen.Look {
	l, _ := drivescreen.ParseLook(accessible)
	return l
}

// validLook reports whether s is a look --accessible takes.
func validLook(s string) bool {
	_, ok := drivescreen.ParseLook(s)
	return ok
}

// driveLookChoices are the looks --accessible takes, as a list of choices.
func driveLookChoices() string {
	n := drivescreen.LookNames()
	return strings.Join(n[:len(n)-1], ", ") + " or " + n[len(n)-1]
}

// driveFrame is the frame the drive's lines to out are drawn in: its window
// where a region may be redrawn there, none (plain output) where it may not,
// the look, the locale's glyphs, and the colour rung NO_COLOR and TERM give.
func driveFrame(out io.Writer, in io.Reader, look drivescreen.Look) drivescreen.Frame {
	cols, rows, _, region := driveWindow(out, in, look.String(), os.Getenv)
	if !region {
		cols, rows = 0, 0
	}
	return drivescreen.Frame{Cols: cols, Rows: rows, Look: look, UTF8: term.UTF8Locale(os.Getenv), Color: term.ResolveColorMode(os.Getenv, false)}
}

// driveKeys is a key session as the drive holds it: term.KeySession, which a
// test stands in for.
type driveKeys interface{ Restore() error }

// driveStartKeys enters key mode on the drive's terminal, in, a seam the
// tests replace to count and record. An input that is no file has no key
// mode. The drive's key mode passes the flow-control keys through
// (term.PassControls): a C-s typed at the board would otherwise stop the
// terminal's output, and every write of the drive behind it, until a C-q.
var driveStartKeys = func(in io.Reader, h term.Hooks) (driveKeys, error) {
	f, ok := in.(*os.File)
	if !ok {
		return nil, errors.New("the drive's input is no terminal")
	}
	return driveTermKeys(f, h, term.PassControls)
}

// driveTermKeys is term.StartKeys, a seam a test records the options of.
var driveTermKeys = func(f *os.File, h term.Hooks, opts ...term.KeyOption) (driveKeys, error) {
	return term.StartKeys(f, h, opts...)
}

// driveAnswerInput is what the reader of the terminal's answers reads, given
// the drive's input: the input itself, which a test replaces with its test
// terminal's answers.
var driveAnswerInput = func(in io.Reader) io.Reader { return in }

// driveFlushInput discards what the terminal in holds unread, as the start's
// key question appears: what was typed before it never answers it. A reader
// that is no terminal holds nothing to discard. Tests stand in for it.
var driveFlushInput = func(in io.Reader) error {
	if f, ok := in.(*os.File); ok && term.IsTerminal(f) {
		return term.FlushInput(f)
	}
	return nil
}

// driveAnswerWait is how long a cursor report is waited for after its
// question; driveReportDigits the most digits a row or a column takes;
// driveEscapeBound the most bytes one escape of the input is read to before it
// is discarded whole; driveAnswerBytes the most bytes read after a question
// before a report is no longer taken as its answer.
const (
	driveAnswerWait   = 200 * time.Millisecond
	driveReportDigits = 4
	driveEscapeBound  = 16
	driveAnswerBytes  = 256
)

// driveAnswerParser reads the terminal's input byte by byte and finds the
// cursor reports in it, ESC [ row ; col R and nothing else. Every other byte
// is discarded: a key, and every other escape whole, an escape cut short by an
// ESC included, so no byte of a key reaches anything.
type driveAnswerParser struct {
	esc  []byte
	over bool
}

// feed takes one byte, and reports a row and a column where it ends a cursor
// report of the form asked for: only digits, at most driveReportDigits of
// each, with a semicolon between, each from 1. It says nothing of the window:
// the asker holds the report to it.
func (p *driveAnswerParser) feed(b byte) (row, col int, ok bool) {
	switch {
	case b == 0x1b:
		// An ESC starts afresh, as a terminal's parser takes one inside an
		// escape: what came before it is discarded whole.
		p.esc, p.over = append(p.esc[:0], b), false
		return 0, 0, false
	case p.esc == nil:
		return 0, 0, false
	}
	if len(p.esc) == 1 {
		switch b {
		case '[', 'O':
			p.esc = append(p.esc, b)
		default:
			p.esc = nil
		}
		return 0, 0, false
	}
	if p.esc[1] == 'O' {
		// SS3 and its one final byte (a function key): discarded.
		p.esc = nil
		return 0, 0, false
	}
	switch {
	case b >= 0x40 && b <= 0x7e:
		params, over := p.esc[2:], p.over
		p.esc, p.over = nil, false
		if over || b != 'R' {
			return 0, 0, false
		}
		return parseCursorReport(params)
	case b >= 0x20 && b <= 0x3f:
		if len(p.esc) >= driveEscapeBound {
			p.over = true
		} else {
			p.esc = append(p.esc, b)
		}
	default:
		// A control byte or a byte past the escape's range ends it unread.
		p.esc, p.over = nil, false
	}
	return 0, 0, false
}

// parseCursorReport reads row;col, each one to driveReportDigits digits and
// from 1, and nothing else.
func parseCursorReport(params []byte) (row, col int, ok bool) {
	semi := -1
	for i, c := range params {
		switch {
		case c == ';' && semi < 0:
			semi = i
		case c < '0' || c > '9':
			return 0, 0, false
		}
	}
	if semi < 1 || semi > driveReportDigits || len(params)-semi-1 < 1 || len(params)-semi-1 > driveReportDigits {
		return 0, 0, false
	}
	row, _ = strconv.Atoi(string(params[:semi]))
	col, _ = strconv.Atoi(string(params[semi+1:]))
	if row < 1 || col < 1 {
		return 0, 0, false
	}
	return row, col, true
}

// takeCursorReport reports whether row and col answer a question asked of a
// window of cols by rows: each inside the window, and not row 1 with a column
// from 2 to 16, which is how xterm writes a modified F3 (ESC [ 1 ; n R, its
// modifier running to 16 with meta). The drive asks only with its cursor at a
// row's first column, so no answer it wants has that form.
func takeCursorReport(row, col, cols, rows int) bool {
	if row < 1 || row > rows || col < 1 || col > cols {
		return false
	}
	return !(row == 1 && col >= 2 && col <= 16)
}

// driveAnswers reads the drive's terminal while a region stands and takes the
// cursor reports from it. Every read is handed whole, as it came, to the key
// handler where one is set (keys), which reads the board's keys from it; the
// key decoder drops a cursor report whole, as it drops every sequence that is
// no key. With no handler every other byte is discarded.
type driveAnswers struct {
	reports chan [2]int
	done    chan struct{}
	read    atomic.Int64
	keys    atomic.Pointer[func([]byte)]
}

// onKeys sets the handler each read is handed to, nil for none.
func (a *driveAnswers) onKeys(fn func([]byte)) {
	if fn == nil {
		a.keys.Store(nil)
		return
	}
	a.keys.Store(&fn)
}

// readDriveAnswers starts the reader on r, a seam the tests count.
var readDriveAnswers = func(r io.Reader) *driveAnswers {
	a := &driveAnswers{reports: make(chan [2]int, 4), done: make(chan struct{})}
	go a.run(r)
	return a
}

// run reads r until it ends. A panic restores the terminal before it goes on.
func (a *driveAnswers) run(r io.Reader) {
	defer close(a.done)
	defer driveRecoverRestoring()
	var p driveAnswerParser
	buf := make([]byte, 64)
	for {
		n, err := r.Read(buf)
		a.read.Add(int64(n))
		if fn := a.keys.Load(); fn != nil && n > 0 {
			(*fn)(append([]byte(nil), buf[:n]...))
		}
		for _, b := range buf[:n] {
			if row, col, ok := p.feed(b); ok {
				select {
				case a.reports <- [2]int{row, col}:
				default:
				}
			}
		}
		if err != nil {
			return
		}
	}
}

// ask writes the cursor-position question through write and waits up to
// driveAnswerWait for its answer: a report that came before the question is
// no answer, nor one outside the window of cols by rows, nor one read after
// driveAnswerBytes more bytes. It answers 0, 0 where none came.
//
// A report answering an earlier question that timed out, arriving after this
// one drained the channel, is taken as this one's answer: it needs a terminal
// slower than the wait twice over, and the window still bounds it, so it is
// left (the security review's F5 of step 10).
func (a *driveAnswers) ask(write func() error, cols, rows int) (row, col int) {
	select {
	case <-a.done:
		// The reader has ended: a question now would leave its answer in the
		// terminal's input for the shell to read.
		return 0, 0
	default:
	}
	for {
		select {
		case <-a.reports:
			continue
		default:
		}
		break
	}
	from := a.read.Load()
	if write() != nil {
		return 0, 0
	}
	deadline := time.NewTimer(driveAnswerWait)
	defer deadline.Stop()
	for {
		select {
		case r := <-a.reports:
			if a.read.Load()-from > driveAnswerBytes {
				return 0, 0
			}
			if takeCursorReport(r[0], r[1], cols, rows) {
				return r[0], r[1]
			}
		case <-deadline.C:
			return 0, 0
		case <-a.done:
			return 0, 0
		}
	}
}

// driveTerm is the drive's key session, the one in this process: entered
// while a region stands, ended on every way out (driveRestoreTerminal), and
// ended around any answer loop (driveAnswering).
type driveTerm struct {
	mu    sync.Mutex
	in    io.Reader
	hooks term.Hooks
	keys  driveKeys
	// tell says one line on standard error and in the log.
	tell func(string)
	told bool
}

// driveTermNow is the key session standing in this process, nil for none.
var driveTermNow atomic.Pointer[driveTerm]

// driveLeftInKeyMode is what the drive says where its terminal was left in
// key mode because another process group held it.
const driveLeftInKeyMode = "abcd drain --drive: the terminal was left in key mode, since another process group held it when the drive ended its key mode; once that group is done, type `stty sane` to reset it"

// enter puts the terminal in key mode, reporting whether it is in key mode.
func (t *driveTerm) enter() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.keys != nil {
		return true
	}
	k, err := driveStartKeys(t.in, t.hooks)
	if err != nil {
		return false
	}
	t.keys = k
	driveTermNow.Store(t)
	return true
}

// standing reports whether key mode stands.
func (t *driveTerm) standing() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.keys != nil
}

// restore ends key mode, where it stands. A terminal another process group
// held, and so left in key mode, is told once, never passed in silence.
func (t *driveTerm) restore() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.keys == nil {
		return
	}
	err := t.keys.Restore()
	t.keys = nil
	if errors.Is(err, term.ErrLeftInKeyMode) && !t.told && t.tell != nil {
		t.told = true
		t.tell(driveLeftInKeyMode)
	}
}

// driveRestoreTerminal ends the standing key session, if any: the one
// restoring exit path, called on the drive's return, on a panic, before the
// kill's exit and before a re-execution.
func driveRestoreTerminal() {
	if l := driveLiveNow.Load(); l != nil {
		// The cursor a frame of the board hid is shown again.
		l.ShowCursor()
	}
	if t := driveTermNow.Load(); t != nil {
		t.restore()
	}
}

// driveLiveNow is the board's live writer standing in this process, nil for
// none, whose hidden cursor the restoring exit path shows again.
var driveLiveNow atomic.Pointer[drivescreen.Live]

// driveScreenStanding is the screen whose region stands in this process, nil
// for none, which the kill's exit closes before the process ends.
var driveScreenStanding atomic.Pointer[driveScreen]

// driveRecoverRestoring is deferred on every goroutine the drive starts and
// every callback the loop calls into the drive: a panic there restores the
// terminal before it goes on, so no way out leaves it in key mode.
func driveRecoverRestoring() {
	if r := recover(); r != nil {
		driveRestoreTerminal()
		driveRepanic(r)
	}
}

// driveRepanic lets a recovered panic go on; a test seam, since a panic
// raised again on a goroutine of its own ends the test binary.
var driveRepanic = func(r any) { panic(r) }

// driveAnswering runs an answer loop with key mode ended, and enters key mode
// again after it, so a key session and a raw session never stand at once. It
// leaves the reader of the terminal's answers running: an answer loop on the
// same input while a region has stood would lose bytes to it. None does today
// (the consent's loop runs before the first region); the loop of
// spc-2611251808081374 hands the reader's bytes to itself instead (the
// security review's F6 of step 10).
func driveAnswering(fn func() error) error {
	t := driveTermNow.Load()
	if t == nil || !t.standing() {
		return fn()
	}
	t.restore()
	defer t.enter()
	return fn()
}

// driveExecRestoring is driveReexec with key mode ended first, since the new
// process enters key mode itself, and entered again where the exec failed
// and the drive goes on.
func driveExecRestoring(path string, args, env []string) error {
	t := driveTermNow.Load()
	was := t != nil && t.standing()
	driveRestoreTerminal()
	err := driveReexec(path, args, env)
	if err != nil && was {
		t.enter()
	}
	return err
}

// driveExitRestoring is driveExit with key mode ended first: the kill's exit,
// which no deferred restore outlives. The screen is closed under its lock
// first, as on a panic, so no frame is part-way written, its cursor hidden,
// when the process ends.
func driveExitRestoring(code int) {
	if s := driveScreenStanding.Load(); s != nil {
		s.leave()
	}
	driveRestoreTerminal()
	driveExit(code)
}

// startDriveTerm enters key mode on in for a region and starts the reader of
// its answers, where in is a terminal: a session and a reader, or nils where
// key mode cannot be entered (the drive then draws without anchoring its bar).
// tell says the drive's line where the terminal is left in key mode.
func startDriveTerm(in io.Reader, hooks term.Hooks, tell func(string)) (*driveTerm, *driveAnswers) {
	t := &driveTerm{in: in, hooks: hooks, tell: tell}
	if !t.enter() {
		return nil, nil
	}
	return t, sharedDriveAnswers(driveAnswerInput(in))
}

// driveAnswersNow is the one reader of the terminal's answers in this
// process, and the input it reads. A read of a terminal cannot be called
// back, so a drive that starts again in the same process (a start tried
// again) takes the reader already reading rather than a second one beside it.
var driveAnswersNow struct {
	mu sync.Mutex
	in io.Reader
	a  *driveAnswers
}

// sharedDriveAnswers is the reader of r's answers, started once for r.
func sharedDriveAnswers(r io.Reader) *driveAnswers {
	driveAnswersNow.mu.Lock()
	defer driveAnswersNow.mu.Unlock()
	if a := driveAnswersNow.a; a != nil && driveAnswersNow.in == r {
		select {
		case <-a.done:
		default:
			return a
		}
	}
	driveAnswersNow.in, driveAnswersNow.a = r, readDriveAnswers(r)
	return driveAnswersNow.a
}

// driveTermLine says a line where the terminal is left in key mode: on w, the
// drive's standard error before any routing, and stamped in log.
func driveTermLine(w, log io.Writer) func(string) {
	return func(line string) {
		fmt.Fprintln(w, line)
		if log != nil {
			fmt.Fprintln(log, time.Now().UTC().Format(time.RFC3339)+" "+line)
		}
	}
}
