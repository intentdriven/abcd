package cli

// drain_drive_screen.go is driveScreen, the drive's one writer
// (spc-2611251805244246, "Where the code goes", "Redrawing in place, and a
// resize" and "Terminal or plain"; step 10). It applies each loop.DriveEvent
// and loop.DriveState to the drawing model, writes the log, and draws: at a
// terminal a region redrawn in place below the outcome lines, elsewhere plain
// lines. Nothing it shows is computed from anything but the two typed values
// and the drive's own lines.
//
// The package drivescreen draws and knows nothing of the loop, so the loop's
// values are mapped onto its types here (driveScreenEvent, driveScreenState),
// and every id is held to its shape before a line or a command is composed
// from it.

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// driveDrawGap is the least time between two writes of the region, a seam
// the tests set to none so each event draws as it comes.
var driveDrawGap = drivescreen.DrawGap

// driveScreenTicks says whether the region is drawn again on its own for its
// clocks; the tests turn it off and draw at the moments they name.
var driveScreenTicks = true

// driveTermSize is the window's size as the terminal reports it now, read
// after a resize has settled; a seam the tests replace.
var driveTermSize = func(out io.Writer) (cols, rows int) {
	if f, ok := streamOf(out).(*os.File); ok {
		return term.Size(f, os.Getenv)
	}
	return 0, 0
}

// driveScreenNow is the clock the screen draws at, a seam the tests pin to
// the fixture's time.
var driveScreenNow = time.Now

// driveScreenMade, when set, is handed each screen as the drive makes it and
// the drive's standard error: a test seam, nil outside tests.
var driveScreenMade func(s *driveScreen, stderr io.Writer)

// driveSameStream reports whether the drive's output and its standard error
// are one terminal, a seam the tests stand a test terminal in with.
var driveSameStream = sameStream

// driveAskMax is the most bytes of what is asked of a person a line carries;
// a longer ask is cut, the full sentence staying in the log.
const driveAskMax = 400

// driveIssueRe is a whole issue id, as the loop holds one (validIssueKey).
var driveIssueRe = regexp.MustCompile(`^iss-[1-9][0-9]{0,19}$`)

// driveKinds map the loop's kinds of event onto the drawing's, one for one.
var driveKinds = map[string]drivescreen.Kind{
	loop.EventJudged:       drivescreen.KindJudged,
	loop.EventOpened:       drivescreen.KindOpened,
	loop.EventTook:         drivescreen.KindTook,
	loop.EventStageStarted: drivescreen.KindStageStarted,
	loop.EventStageDone:    drivescreen.KindStageDone,
	loop.EventRoundFailed:  drivescreen.KindRoundFailed,
	loop.EventRoundNotRun:  drivescreen.KindRoundNotRun,
	loop.EventActivity:     drivescreen.KindActivity,
	loop.EventStillRunning: drivescreen.KindStillRunning,
	loop.EventWait:         drivescreen.KindWait,
	loop.EventResumed:      drivescreen.KindResumed,
	loop.EventLanded:       drivescreen.KindLanded,
	loop.EventMerged:       drivescreen.KindMerged,
	loop.EventHandedBack:   drivescreen.KindHandedBack,
	loop.EventHeldBack:     drivescreen.KindHeldBack,
	loop.EventPassedOver:   drivescreen.KindPassedOver,
	loop.EventSetAside:     drivescreen.KindSetAside,
	loop.EventStopping:     drivescreen.KindStopping,
	loop.EventNote:         drivescreen.KindNote,
	loop.EventAgentCall:    drivescreen.KindAgentCall,
	loop.EventVerdict:      drivescreen.KindVerdict,
}

// driveID is id where it has the shape check gives ids of its kind, and ""
// otherwise: an id carrying a space or a word reads as an id and words, so
// one of another shape is never drawn or composed into a command as an id.
func driveID(id string, check func(string) bool) string {
	if check(id) {
		return id
	}
	return ""
}

// driveCommand is command where it is one the loop composes from a whole id
// alone (`abcd <iss-N>`, `abcd <itd-N>`, `abcd implement status <run-N>`), and
// "" otherwise: no command a person is told to type is drawn from words an
// agent or an issue could have written.
func driveCommand(command string) string {
	if id, ok := strings.CutPrefix(command, "abcd implement status "); ok && loop.ValidRunID(id) {
		return command
	}
	id, ok := strings.CutPrefix(command, "abcd ")
	if ok && (driveIssueRe.MatchString(id) || recordid.ValidIntentID(id)) {
		return command
	}
	return ""
}

// driveCutBytes is s cut to at most n bytes at a rune's start, with an ellipsis
// where it was cut.
func driveCutBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// driveLandings maps where the loop says a lane's landing stands onto the
// drawing's words; any other word is none.
var driveLandings = map[string]string{
	loop.LandingReview:  drivescreen.LandingReview,
	loop.LandingOpen:    drivescreen.LandingOpen,
	loop.LandingQueued:  drivescreen.LandingQueued,
	loop.LandingDropped: drivescreen.LandingDropped,
}

// driveScreenEvent is e as the drawing takes it: field for field, its kind
// mapped, every id held to its shape, the command held to the loop's forms,
// what is asked bounded, and a fix implementer's round, which the loop names
// as validate's round n, shown as implement's round n+1.
func driveScreenEvent(e loop.DriveEvent) drivescreen.Event {
	kind, ok := driveKinds[e.Kind]
	if !ok {
		kind = drivescreen.Kind(e.Kind)
	}
	stage, round := e.Stage, e.Round
	if e.Role == loop.RoleImplementer && e.Stage == string(loop.StageValidate) {
		stage, round = string(loop.StageImplement), e.Round+1
	}
	return drivescreen.Event{
		At: e.At, Kind: kind,
		Issue: driveID(e.Issue, driveIssueRe.MatchString), Run: driveID(e.Run, loop.ValidRunID), Lane: driveID(e.Lane, loop.ValidLaneID),
		Stage: stage, Round: round, Role: e.Role, Title: e.Title, Over: e.Over, PR: e.PR, Landing: driveLandings[e.Landing], Passed: e.Passed, Wait: e.Wait, Until: e.Until,
		Cause: e.Cause, Findings: e.Findings, Ask: driveCutBytes(e.Ask, driveAskMax), Command: driveCommand(e.Command),
		Activity: e.Activity, Eligible: e.Eligible, Opened: e.Opened, Detail: e.Detail, Host: e.Host,
		Acts: e.Acts, Quiet: e.Quiet, Sentence: e.Sentence,
	}
}

// driveScreenState is s as the drawing takes it, the stop after the lane in
// hand included, which the board's key line and the stop question read.
func driveScreenState(s loop.DriveState) drivescreen.State {
	st := drivescreen.State{Word: s.State, Since: s.Since, On: s.On, Do: s.Do, Written: s.Written,
		Lanes: drivescreen.Lanes{Done: s.Lanes.Done, InFlight: s.Lanes.InFlight, SetAside: s.Lanes.SetAside, HandedBack: s.Lanes.HandedBack}}
	if s.Until != nil {
		st.Until = *s.Until
	}
	if s.StopAfter != nil {
		st.StopAfter = &drivescreen.StopAfter{Source: string(s.StopAfter.Source), At: s.StopAfter.At}
	}
	return st
}

// driveScreen is the drive's one writer.
type driveScreen struct {
	mu sync.Mutex
	// out is where the drive's lines go, and log the drive's log (io.Discard
	// for none).
	out, log io.Writer
	// in is the drive's input, which a continue reads the terminal's answers
	// from again.
	in     io.Reader
	frame  drivescreen.Frame
	region bool
	model  *drivescreen.Model
	plain  drivescreen.Plain
	live   *drivescreen.Live
	// printed are the lines to print above the region at the next draw.
	printed []drivescreen.Line
	now     func() time.Time
	// term and answers are the key session and the reader of its answers, nil
	// where none stands.
	term    *driveTerm
	answers *driveAnswers
	// sameErr says the drive's standard error is the terminal its output is.
	sameErr bool
	errPart []byte
	// started is set once the first draw has asked where the cursor is.
	started bool
	// last is the last write, timer the next draw on its own, owed set where
	// a draw waits on the gap; resizedAt the latest window change, and
	// repaint set until the repaint it is owed is written.
	last      time.Time
	timer     *time.Timer
	owed      bool
	resizedAt time.Time
	repaint   bool
	// stateLast and stateSaid are the last state the log wrote a line for.
	stateLast loop.DriveState
	stateSaid bool
	closed    bool
	// repoRoot and logPath are where the yours file is kept and the log it
	// names (driveYours); yoursLast the entries last written, yoursWritten
	// set once this drive has written the file, and yoursFailed once a write
	// has failed and been said.
	repoRoot, logPath         string
	yoursLast                 []driveYoursEntry
	yoursWritten, yoursFailed bool
	// board is the board's view and selection, keys the reader of its keys,
	// keyTimer the wait for a lone Esc; begun is when the drive began, which
	// the board's header counts from.
	board    drivescreen.Board
	keys     *drivekeys.Reader
	keyTimer *time.Timer
	begun    time.Time
	// until is the drive's end; head the rest of what the views' title and
	// the start-up name (drivescreen.BoardHead).
	until time.Time
	head  drivescreen.BoardHead
	// logRun is the run the open log view is of ("" for the drive's),
	// logSize how far into the log it has read whole lines, and logLines
	// the lines it holds of it.
	logRun   string
	logSize  int64
	logLines []string
	// laneStop takes the person's stop of one run, from its detail.
	laneStop *loop.LaneStop
	// stops is the drive's stops the keys apply (takeStops), nil where no
	// key is read.
	stops driveStopper
	// pausing is set from the suspend to the continue: nothing is drawn.
	pausing bool
	// painted says the plain feed may be painted: its output is a terminal
	// the drive reads (driveWindow).
	painted bool
	// drawGap, ticks and termSize are driveDrawGap, driveScreenTicks and
	// driveTermSize as they stood when the screen was made (takeSeams): a
	// tick runs on a timer's goroutine, which never reads the package's seams
	// (iss-2612081134254672).
	drawGap  time.Duration
	ticks    bool
	termSize func(io.Writer) (cols, rows int)
}

// takeSeams takes the package's seams into s, from the goroutine that makes
// it.
func (s *driveScreen) takeSeams() {
	s.drawGap, s.ticks, s.termSize = driveDrawGap, driveScreenTicks, driveTermSize
}

// driveScreenConfig is what a screen is made from.
type driveScreenConfig struct {
	out, err io.Writer
	inReader io.Reader
	log      io.Writer
	look     drivescreen.Look
	now      func() time.Time
	// repoRoot and logPath are the checkout the yours file is kept in and
	// the log's path it names.
	repoRoot, logPath string
	// issues is the count of eligible issues its header named,
	// which the board names while the drain judges; zero or below for none.
	issues int
	// until is the drive's end, which the board's header names; zero for none.
	until time.Time
	// head is what the start-up found before the board was drawn: the
	// drain's lanes and since when, the command that carries the drive on,
	// and the login check's and the history's steps.
	head drivescreen.BoardHead
}

// newDriveScreen makes the drive's writer for out, read from in: a region
// where driveWindow says one may be redrawn, plain lines elsewhere. Key mode
// is entered, and the terminal's answers read, only for a region.
func newDriveScreen(c driveScreenConfig) *driveScreen {
	if c.log == nil {
		c.log = io.Discard
	}
	if c.now == nil {
		c.now = time.Now
	}
	s := &driveScreen{out: c.out, in: c.inReader, log: c.log, model: &drivescreen.Model{Candidates: max(c.issues, 0)}, now: c.now, repoRoot: c.repoRoot, logPath: c.logPath,
		laneStop: &loop.LaneStop{}, begun: c.now(), until: c.until, head: c.head}
	s.takeSeams()
	cols, rows, terminal, region := driveWindow(c.out, c.inReader, c.look.String(), os.Getenv)
	s.frame = drivescreen.Frame{Look: c.look, UTF8: term.UTF8Locale(os.Getenv), Color: term.ResolveColorMode(os.Getenv, false)}
	s.plain = drivescreen.Plain{Frame: s.frame, Model: s.model}
	// The plain feed is painted only at a terminal the drive reads keys from:
	// never into a pipe, a file, a dumb terminal or one whose input is elsewhere.
	s.painted = terminal
	// A suspend pauses the drive and every lane process group it leads, and a
	// continue runs them again (iss-2612080850202953); with no key session
	// the process's own watcher calls the hook.
	term.OnSuspend(s.pause)
	if !region {
		driveWatchStops()
		return s
	}
	s.region = true
	s.frame.Cols, s.frame.Rows = cols, rows
	s.live = drivescreen.NewLive(c.out)
	driveLiveNow.Store(s.live)
	driveScreenStanding.Store(s)
	s.sameErr = driveSameStream(c.out, c.err)
	// The key session's hooks take the screen's lock as soon as key mode
	// stands, so what they read is set under it.
	s.mu.Lock()
	defer s.mu.Unlock()
	s.term, s.answers = startDriveTerm(c.inReader, s.keyHooks(), driveTermLine(c.err, c.log))
	if s.answers != nil {
		s.keys = drivekeys.NewReader(ask.NewKeyStream())
		s.answers.onKeys(s.typed)
	}
	return s
}

// driveWatchStops starts the process's SIGTSTP watcher for a drive with no key
// session, a seam the tests turn off.
var driveWatchStops = term.WatchStops

// driveStream is the stream beneath w's wrappers: the next-steps wrapper of a
// --json stdout, the lock a shared standard error takes, and the drive's own
// standard error, so a start tried again in the same process, whose standard
// error is the first start's, is still known for the terminal it is.
func driveStream(w io.Writer) io.Writer {
	for {
		switch v := streamOf(w).(type) {
		case *lockedWriter:
			w = v.w
		case *driveStderr:
			w = v.w
		default:
			return v
		}
	}
}

// sameStream reports whether a and b are one terminal.
func sameStream(a, b io.Writer) bool {
	fa, ok := driveStream(a).(*os.File)
	if !ok {
		return false
	}
	fb, ok := driveStream(b).(*os.File)
	return ok && sameTerminal(fa, fb)
}

// event takes one of the loop's events: its full sentence to the log, then
// the event to the model, and a plain line, or at a terminal its outcome's
// two lines above the region and the region drawn again. The loop calls it
// from its own goroutines, so a panic restores the terminal before it goes on.
func (s *driveScreen) event(e loop.DriveEvent) {
	defer driveRecoverRestoring()
	ev := driveScreenEvent(e)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case e.Full != "":
		// A line that leaves out words written for a host session:
		// the log keeps the whole of it.
		s.logLine(e.At, e.Full)
	case e.Sentence != "":
		s.logLine(e.At, e.Sentence)
	case !e.Quiet:
		// A line of its own with no sentence: its plain line, which carries
		// its own time.
		fmt.Fprintln(s.log, drivescreen.Frame{Look: drivescreen.LookPlain, UTF8: true}.PlainEvent(ev))
	}
	// What is the person's is kept one step away once the event is applied
	// (driveYours).
	defer s.keepYours()
	if s.closed {
		s.model.Apply(ev)
		return
	}
	if !s.region {
		s.feedLocked(ev)
		return
	}
	ch := s.model.Apply(ev)
	if ch.Outcome && ch.Run != nil {
		// A run that ended is a row of the board, not a line above it; a stop
		// the person asked of it is taken.
		s.board.StopTaken(ch.Run.Issue)
	}
	if ev.Kind == drivescreen.KindStopping && !ev.Quiet && ev.Sentence != "" {
		// A stop is folded whole at the row's word breaks, never cut, as a
		// standard-error line is (printLongLocked): what it names the person
		// to type must be read to its end. The log has it already. A note is
		// the log's alone where the board is drawn: `l` opens it there.
		for _, l := range s.frame.Fold(ev.Sentence, s.frame.Room()) {
			s.printed = append(s.printed, drivescreen.Line{{Text: l}})
		}
	}
	s.drawLocked()
}

// state takes the loop's state: a `state:` line to the log where its word,
// its on part or its act changed, then the state to the model, and a plain
// state line, or at a terminal the region drawn again.
func (s *driveScreen) state(st loop.DriveState) {
	defer driveRecoverRestoring()
	ds := driveScreenState(st)
	s.mu.Lock()
	defer s.mu.Unlock()
	// The act of a wait on the disk carries the free space, which moves at
	// every look; the loop says that wait itself as what is short changes.
	if !s.stateSaid || st.State != s.stateLast.State || st.On != s.stateLast.On ||
		(st.Do != s.stateLast.Do && st.On != loop.DriveOnDisk) {
		s.stateSaid, s.stateLast = true, st
		s.logLine(st.Written, "state: "+loop.DriveLine(st, st.Written))
	}
	if s.closed {
		s.model.Set(ds)
		return
	}
	if !s.region {
		// The plain feed is one line per ended run or hand-back; the state is
		// the log's.
		s.model.Set(ds)
		return
	}
	s.model.Set(ds)
	s.drawLocked()
}

// say writes one of the drive's own lines: to the log, stamped, and as it is
// in plain output; at a terminal the board is drawn instead, and `l` opens
// the log that holds the line. The line is masked
// here, whoever composed it: not every caller's words are the loop's masked
// sentence (a harness's re-proof line among them), and plain output writes
// the line as it is.
func (s *driveScreen) say(line string) {
	defer driveRecoverRestoring()
	line = termsafe.SanitizeLine(line)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logLine(s.now(), line)
	if !s.region || s.closed {
		fmt.Fprintln(s.out, line)
		return
	}
	s.drawLocked()
}

// sayGrey writes one of the drive's own lines as say does, drawn grey above the
// region: a line for the person to read when they look, which asks nothing of
// them now (a newer abcd is ready, drain_drive_newer.go).
func (s *driveScreen) sayGrey(line string) {
	defer driveRecoverRestoring()
	line = termsafe.SanitizeLine(line)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logLine(s.now(), line)
	if !s.region || s.closed {
		fmt.Fprintln(s.out, line)
		return
	}
	s.printed = append(s.printed, drivescreen.Line{{Text: line, Style: drivescreen.Dim}})
	s.drawLocked()
}

// logLine writes line to the log stamped with at in UTC.
func (s *driveScreen) logLine(at time.Time, line string) {
	if at.IsZero() {
		at = time.Now()
	}
	fmt.Fprintln(s.log, at.UTC().Format(time.RFC3339)+" "+line)
}

// takeStderr prints what the drive writes to its standard error above the
// region, line by line, while a region stands and the standard error is the
// terminal the region is drawn on; it reports false where it took nothing,
// and the caller writes p as it would.
func (s *driveScreen) takeStderr(p []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.region || !s.sameErr || s.closed {
		return false
	}
	s.errPart = append(s.errPart, p...)
	took := false
	for {
		i := bytes.IndexByte(s.errPart, '\n')
		if i < 0 && len(s.errPart) > driveErrPartMax {
			// A standard error that writes no line end is printed in pieces,
			// so what it holds stays bounded.
			i = len(s.errPart)
		}
		if i < 0 {
			break
		}
		line := strings.TrimRight(string(s.errPart[:i]), "\r")
		s.errPart = s.errPart[min(i+1, len(s.errPart)):]
		s.printLongLocked(line)
		took = true
	}
	if took {
		s.drawLocked()
	}
	return true
}

// driveErrPartMax is the most bytes of a standard-error line held for its end
// before it is printed as it stands.
const driveErrPartMax = 4096

// printLongLocked prints line above the region whole, wrapped at the row's
// word breaks into as many lines as it takes and never cut, since a notice
// on standard error (what a second interrupt does, say) must be read to its
// end; and writes it whole to the log. The caller holds mu.
func (s *driveScreen) printLongLocked(line string) {
	s.logLine(s.now(), s.frame.Mask(line))
	for _, l := range s.frame.Fold(line, s.frame.Room()) {
		s.printed = append(s.printed, drivescreen.Line{{Text: l}})
	}
}

// regionLines are the region at now: the view of the board the person has
// open, shed to the window.
func (s *driveScreen) regionLines(now time.Time) []drivescreen.Line {
	// Every working row turns on the board's own clock, event or none.
	spin := drivescreen.SpinnerAt(now)
	s.refreshLogLocked()
	head := s.head
	head.Start, head.Until = s.begun, s.until
	return s.board.Lines(s.frame, s.model, head, now, spin)
}

// drawLocked draws the region and what is to print above it, unless the gap
// since the last write or a window change not yet settled holds it, when the
// draw is owed and made later. The caller holds mu.
func (s *driveScreen) drawLocked() {
	if !s.region || s.closed || s.pausing {
		return
	}
	now := s.now()
	if s.repaint {
		s.scheduleLocked(max(0, s.resizedAt.Add(drivescreen.ResizeSettle).Sub(now)))
		return
	}
	// The window is measured before each draw: a size no window-change
	// signal told of is taken as a window change, which settles before the
	// region is drawn for it, or before plain lines take its place below 20
	// columns.
	if f, ok := s.measuredLocked(); ok && (f.Cols != s.frame.Cols || f.Rows != s.frame.Rows) {
		s.resizedAt, s.repaint = now, true
		s.scheduleLocked(drivescreen.ResizeSettle)
		return
	}
	if !s.last.IsZero() && s.drawGap > 0 && now.Sub(s.last) < s.drawGap {
		s.owed = true
		s.scheduleLocked(s.last.Add(s.drawGap).Sub(now))
		return
	}
	if !s.started {
		s.started = true
		row, col := 0, 0
		if s.answers != nil {
			row, col = s.answers.ask(s.live.Ask, s.frame.Cols, s.frame.Rows)
		}
		s.live.AnchorAt(row, col)
	}
	_ = s.live.Draw(s.frame, s.printed, s.regionLines(now))
	s.printed, s.owed, s.last = nil, false, now
	s.scheduleLocked(s.frame.NextRedraw(s.model, now))
}

// scheduleLocked makes the next draw on its own d from now, replacing any
// other; with the ticks off only an owed draw or repaint is scheduled.
func (s *driveScreen) scheduleLocked(d time.Duration) {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.closed || (!s.ticks && !s.owed && !s.repaint) {
		return
	}
	s.timer = time.AfterFunc(max(d, time.Millisecond), s.tick)
}

// tick is a draw on its own: a repaint a settled window change is owed, or
// the region drawn again for its clocks, which writes nothing where nothing
// changed.
func (s *driveScreen) tick() {
	defer driveRecoverRestoring()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	if s.repaint {
		s.repaintLocked()
		return
	}
	s.drawLocked()
}

// resized notes a window change, from the key session's hook: nothing is
// drawn until the size has held for drivescreen.ResizeSettle.
func (s *driveScreen) resized() {
	defer driveRecoverRestoring()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.region {
		return
	}
	s.resizedAt, s.repaint = s.now(), true
	s.scheduleLocked(drivescreen.ResizeSettle)
}

// repaintLocked repaints the region for the window's new size once it has
// held: it asks where the cursor is and has the live writer write the region
// once at the new width. A window too narrow to draw a region in ends the
// region, and the drive goes on in plain lines (plainFromLocked). The caller
// holds mu.
func (s *driveScreen) repaintLocked() {
	now := s.now()
	if wait := s.resizedAt.Add(drivescreen.ResizeSettle).Sub(now); wait > 0 {
		s.scheduleLocked(wait)
		return
	}
	f, ok := s.measuredLocked()
	if !ok {
		// A size that cannot be read is drawn for as it last stood.
		f = s.frame
	}
	if f.Plain() {
		s.plainFromLocked(f)
		return
	}
	cols, rows := f.Cols, f.Rows
	s.frame = f
	s.repaint = false
	row := 0
	if s.answers != nil {
		row, _ = s.answers.ask(s.live.Ask, cols, rows)
	}
	_ = s.live.Repaint(f, row, s.printed, s.regionLines(now))
	s.printed, s.last = nil, now
	s.scheduleLocked(s.frame.NextRedraw(s.model, now))
}

// measuredLocked is the frame at the window's size as the terminal reports it
// now, ok false where no size can be read (an output that is no terminal). The
// caller holds mu.
func (s *driveScreen) measuredLocked() (drivescreen.Frame, bool) {
	if s.termSize == nil {
		return s.frame, false
	}
	cols, rows := clampWindow(s.termSize(s.out))
	if cols <= 0 {
		return s.frame, false
	}
	f := s.frame
	f.Cols, f.Rows = cols, rows
	return f, true
}

// plainFromLocked ends the region for f, a window too narrow to draw one in:
// below 20 columns the drive writes plain lines (spc-2611251805244246,
// decision 8). The region is closed, what was owed above it is written as
// plain lines, masked, key mode is ended, and the drive goes on in plain lines
// to its end; a window widened later gets no region again
// (dcn-2612050415074846). A standard-error part held for its line end is
// printed and logged with what was owed, as finish does, since standard error
// is written as it is from here and nothing would take the part again. The
// caller holds mu.
func (s *driveScreen) plainFromLocked(f drivescreen.Frame) {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if len(s.errPart) > 0 {
		s.printLongLocked(string(s.errPart))
		s.errPart = nil
	}
	_ = s.live.Close()
	for _, l := range s.printed {
		var b strings.Builder
		for _, sp := range l {
			b.WriteString(sp.Text)
		}
		fmt.Fprintln(s.out, f.Mask(b.String()))
	}
	s.printed, s.repaint, s.owed = nil, false, false
	s.region = false
	// No key is read from here on.
	if s.answers != nil {
		s.answers.onKeys(nil)
	}
	s.keys = nil
	s.dropStopsLocked()
	s.frame = f
	s.plain.Frame = f
	if s.term != nil {
		s.term.restore()
	}
}

// continued draws the region afresh after a suspend, below what the shell
// wrote while the drive was stopped.
func (s *driveScreen) continued() {
	defer driveRecoverRestoring()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.region {
		return
	}
	// A read of the terminal fails while the drive is in the background, which
	// ends the reader; the answers are read again from here, or they and every
	// key typed would wait in the terminal's input for the shell.
	if s.answers != nil {
		s.answers = sharedDriveAnswers(driveAnswerInput(s.in))
		if s.keys != nil {
			s.answers.onKeys(s.typed)
		}
	}
	s.live.Forget()
	s.started, s.last = false, time.Time{}
	s.drawLocked()
}

// finish ends the screen, once: the last region is drawn and closed, then the
// closing summary is written below it, then key mode is ended. Nothing draws
// after it. The closing summary is written only here, and only once the live
// writer holds nothing standing.
func (s *driveScreen) finish() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.region {
		if len(s.errPart) > 0 {
			s.printLongLocked(string(s.errPart))
			s.errPart = nil
		}
		// The window is measured again before the last draw: a window change
		// not yet settled, or one no signal told of, is drawn for the size the
		// window has now, and one too narrow for a region ends it in plain
		// lines, never in a region drawn at the old width.
		if f, ok := s.measuredLocked(); ok && (s.repaint || f.Cols != s.frame.Cols || f.Rows != s.frame.Rows) {
			s.resizedAt = time.Time{}
			s.repaintLocked()
		}
		if s.region {
			s.repaint, s.last = false, time.Time{}
			s.drawLocked()
			_ = s.live.Close()
		}
	}
	// The last draw above may have armed the next one; nothing draws now.
	s.closeLocked()
	if s.live == nil || !s.live.Standing() {
		for _, l := range s.frame.Closing(s.model) {
			fmt.Fprintln(s.out, s.frame.Paint(l))
		}
	} else {
		// The region could not be closed, so nothing is written below it; the
		// closing summary is kept in the log instead.
		for _, l := range driveLogFrame.Closing(s.model) {
			s.logLine(s.now(), driveLogFrame.Paint(l))
		}
	}
	if s.keyTimer != nil {
		s.keyTimer.Stop()
		s.keyTimer = nil
	}
	if s.answers != nil {
		s.answers.onKeys(nil)
	}
	s.dropStopsLocked()
	term.OnSuspend(nil)
	if s.term != nil {
		s.term.restore()
	}
}

// abandon ends the screen on a panic's way out: nothing more is drawn or
// written, and no draw of its own outlives the drive, whose region the
// restored terminal is left to hold as it stands.
func (s *driveScreen) abandon() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeLocked()
	if s.live != nil {
		s.live.ShowCursor()
	}
}

// keyHooks are what the drive's key session calls: a window change, a
// continue, and Leaving, which shows the cursor on Ctrl-\ and on a panic on
// the session's signal goroutine, where the process ends with no deferred
// call of the drive's run.
func (s *driveScreen) keyHooks() term.Hooks {
	return term.Hooks{Resized: s.resized, Continued: s.continued, Leaving: s.leave}
}

// leave ends the screen on a way out no deferred call outlives: the key
// session's Leaving and the kill's exit (driveExitRestoring). It closes the
// screen under its lock, as abandon does, so no frame is part-way written
// when the cursor is shown and the process ends. It waits for the lock no
// longer than driveLeaveWait, so a draw stalled on its terminal never holds
// the way out, and it shows the cursor either way.
func (s *driveScreen) leave() {
	if driveLockWithin(&s.mu, driveLeaveWait) {
		s.closeLocked()
		s.mu.Unlock()
	}
	if s.live != nil {
		s.live.ShowCursor()
	}
}

// driveLeaveWait bounds how long leave waits for the screen's lock.
var driveLeaveWait = 250 * time.Millisecond

// driveLockWithin locks mu, waiting no longer than d, and reports whether it
// did.
func driveLockWithin(mu *sync.Mutex, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for !mu.TryLock() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}

// closeLocked closes the screen and stops the next draw on its own, so no
// tick draws once it returns: a tick already waiting on mu finds the screen
// closed. The caller holds mu.
func (s *driveScreen) closeLocked() {
	s.closed = true
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
}

// driveStderr is the drive's standard error: written as it is, except while
// a region stands on the same terminal, when each line goes above the region
// through the screen (route).
type driveStderr struct {
	mu sync.Mutex
	w  io.Writer
	to *driveScreen
}

// route sends the standard error's lines through s, nil for none.
func (d *driveStderr) route(s *driveScreen) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.to = s
}

func (d *driveStderr) Write(p []byte) (int, error) {
	d.mu.Lock()
	s := d.to
	d.mu.Unlock()
	if s != nil && s.takeStderr(p) {
		return len(p), nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.w.Write(p)
}
