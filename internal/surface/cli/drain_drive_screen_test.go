package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/ptytest"
	"github.com/intentdriven/abcd/internal/term/vttest"
)

// The drive's one writer (spc-2611251805244246 step 10): driveTerminal
// stands in for a loop that replays the fixture's events and states through
// the drive's own callbacks, the window is pinned, and what the drive writes
// is read through the test terminal.

// driveScreenTestdata is drivescreen's testdata folder, whole, read before a
// drive world moves the test into its repository.
var driveScreenTestdata, _ = filepath.Abs(filepath.Join("drivescreen", "testdata"))

// driveFixtureStep is one step of drivescreen's fixture as the loop hands it
// over: an event's keys are loop.DriveEvent's field names and a state's are
// loop.DriveState's JSON names, so the fixture reads into the loop's own types.
type driveFixtureStep struct {
	Event  *loop.DriveEvent `json:"event"`
	State  *loop.DriveState `json:"state"`
	Moment string           `json:"moment"`
}

// loadDriveSteps reads drivescreen's fixture.
func loadDriveSteps(t testing.TB) []driveFixtureStep {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(driveScreenTestdata, "drive-ten-runs.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Steps []driveFixtureStep `json:"steps"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f.Steps
}

// lockedVT is a test terminal that the drive's writer and the reader of its
// answers share: writes and reads under one lock, every byte written kept, and
// a read that waits for an answer (or a key the test types) rather than
// ending, as a terminal's does, until the terminal is closed.
type lockedVT struct {
	mu     sync.Mutex
	vt     *vttest.Terminal
	raw    bytes.Buffer
	typed  []byte
	closed bool
}

func newLockedVT(t *testing.T, cols, rows int) *lockedVT {
	v := &lockedVT{vt: vttest.New(t, cols, rows)}
	t.Cleanup(v.close)
	return v
}

func (v *lockedVT) Write(p []byte) (int, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.raw.Write(p)
	return v.vt.Write(p)
}

func (v *lockedVT) Read(p []byte) (int, error) {
	for {
		v.mu.Lock()
		if len(v.typed) > 0 {
			n := copy(p, v.typed)
			v.typed = v.typed[n:]
			v.mu.Unlock()
			return n, nil
		}
		n, _ := v.vt.Read(p)
		closed := v.closed
		v.mu.Unlock()
		if n > 0 {
			return n, nil
		}
		if closed {
			return 0, io.EOF
		}
		time.Sleep(time.Millisecond)
	}
}

// typeKeys is keys typed at the terminal while the drive draws.
func (v *lockedVT) typeKeys(s string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.typed = append(v.typed, s...)
}

func (v *lockedVT) close() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.closed = true
}

func (v *lockedVT) screen() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.vt.Screen()
}

func (v *lockedVT) lines() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.vt.Lines()
}

func (v *lockedVT) hidden() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.vt.CursorHidden
}

func (v *lockedVT) wrapped() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.vt.Wrapped()
}

func (v *lockedVT) palette(on bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.vt.Palette = on
}

func (v *lockedVT) writes() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.vt.Writes()
}

func (v *lockedVT) bytes() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.raw.String()
}

// switchWriter is the drive's standard output: what it writes before the loop
// starts goes to a buffer, and from the loop's start to the test terminal, so
// the terminal shows the drive's region from a blank window.
type switchWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *switchWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

func (s *switchWriter) set(w io.Writer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w = w
}

// recordKeys is a key session as the counting seam records it.
type recordKeys struct {
	keys *keyRecord
	err  error
}

func (k recordKeys) Restore() error {
	k.keys.restores.Add(1)
	k.keys.note("restore")
	return k.err
}

// keyRecord counts the key sessions entered and restored, and the order of
// what the tests note beside them.
type keyRecord struct {
	starts, restores atomic.Int32
	mu               sync.Mutex
	order            []string
	restoreErr       error
}

func (r *keyRecord) note(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.order = append(r.order, s)
}

func (r *keyRecord) seen() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.order)
}

// recordKeyMode stands the counting seam in for key mode, and returns its
// record.
func recordKeyMode(t *testing.T) *keyRecord {
	t.Helper()
	r := &keyRecord{}
	was := driveStartKeys
	t.Cleanup(func() { driveStartKeys = was; driveTermNow.Store(nil) })
	driveStartKeys = func(io.Reader, term.Hooks) (driveKeys, error) {
		r.starts.Add(1)
		r.note("start")
		return recordKeys{keys: r, err: r.restoreErr}, nil
	}
	return r
}

// replayConfig is one replay of the fixture through a drive.
type replayConfig struct {
	cols, rows int
	look       string
	mono       bool
	// keys are typed at the terminal before the loop starts.
	keys string
	// at is called at each named moment, with the screen made for the drive.
	at func(name string, r *replayed)
	// result is what the stand-in loop returns.
	result loop.TerminalResult
}

// replayed is what a replay saw.
type replayed struct {
	vt     *lockedVT
	scr    *driveScreen
	stderr io.Writer
	keys   *keyRecord
	shots  []string
	last   loop.DriveState
	now    time.Time
	out    string
	repo   string
	// before is how many rows had wrapped when the screen was made: the plan and
	// the lines said before it wrap as a terminal wraps any text, and only what
	// the screen draws after is held to the width.
	before int
}

// replayDrive runs a drive whose loop replays the fixture, at a terminal of
// cols by rows the window is pinned to, draws with no gap and no tick of its
// own, and keeps the screen at each named moment.
func replayDrive(t *testing.T, c replayConfig) *replayed {
	t.Helper()
	steps := loadDriveSteps(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	driveTerminalEnv(t, c.mono)
	pinDriveWindow(t, c.cols)
	was := driveWindow
	driveWindow = func(out io.Writer, in io.Reader, look string, getenv func(string) string) (int, int, bool, bool) {
		cols, _, term, region := was(out, in, look, getenv)
		return cols, c.rows, term, region
	}
	r := &replayed{vt: newLockedVT(t, c.cols, c.rows), repo: w.repo}
	r.keys = recordKeyMode(t)
	var mu sync.Mutex
	clock := steps[0].State.Written
	wasGap, wasTicks, wasNow, wasInput, wasMade := driveDrawGap, driveScreenTicks, driveScreenNow, driveAnswerInput, driveScreenMade
	t.Cleanup(func() {
		driveDrawGap, driveScreenTicks, driveScreenNow, driveAnswerInput, driveScreenMade = wasGap, wasTicks, wasNow, wasInput, wasMade
	})
	driveDrawGap, driveScreenTicks = 0, false
	driveScreenNow = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return clock
	}
	driveAnswerInput = func(io.Reader) io.Reader { return r.vt }
	// The start's art paints at the terminal's depth; from the moment the screen is
	// made, what is drawn is held to the codes the region paints with.
	r.vt.palette(true)
	driveScreenMade = func(s *driveScreen, stderr io.Writer) {
		r.scr, r.stderr, r.before = s, stderr, r.vt.wrapped()
		r.vt.palette(false)
	}
	if c.keys != "" {
		r.vt.typeKeys(c.keys)
	}
	// The drive's whole output reaches the terminal from the start, as at a real one:
	// the plan, the header and the lines said before the first frame stand above the
	// region, so it is anchored where a person sees it. Their clocks are pinned, and
	// read in UTC, so what stands above it is the same on every machine.
	at := clock
	pinDriveStart(t, 10, at)
	wasClock, wasLocal := driveClock, time.Local
	t.Cleanup(func() { driveClock, time.Local = wasClock, wasLocal })
	driveClock, time.Local = func() time.Time { return at }, time.UTC
	sw := &switchWriter{w: r.vt}
	driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		if o.Event == nil || o.State == nil {
			t.Fatal("the drive hands the loop no Event or no State")
		}
		for _, s := range steps {
			switch {
			case s.Event != nil:
				mu.Lock()
				clock = s.Event.At
				mu.Unlock()
				o.Event(*s.Event)
			case s.State != nil:
				mu.Lock()
				clock = s.State.Written
				mu.Unlock()
				r.last = *s.State
				o.State(*s.State)
			default:
				r.now = driveScreenNow()
				if n := r.vt.wrapped() - r.before; n != 0 {
					t.Errorf("%d columns, at %s: %d rows wrapped", c.cols, s.Moment, n)
				}
				shot := "== " + s.Moment + "\n"
				for _, l := range r.vt.screen() {
					shot += strings.TrimRight(l, " ") + "\n"
				}
				r.shots = append(r.shots, shot)
				if c.at != nil {
					c.at(s.Moment, r)
				}
			}
		}
		return c.result, nil
	}
	// The end is given, so the resume line the start prints is the same on every run.
	args := []string{"drain", "--drive", "--yes", "--until", "2030-01-01T00:00:00Z"}
	if c.look != "" {
		args = append(args, "--accessible", c.look)
	}
	var errb strings.Builder
	if code := Run(args, sw, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s", code, errb.String())
	}
	r.out = r.vt.bytes()
	return r
}

// compareDriveGolden fails unless got equals the golden file name under
// drivescreen's testdata, and writes got beside a named folder for a look
// where ABCD_DRIVE_GOT names one.
func compareDriveGolden(t *testing.T, name, got string) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join(driveScreenTestdata, name))
	if err == nil && string(want) == got {
		return
	}
	if dir := os.Getenv("ABCD_DRIVE_GOT"); dir != "" {
		if werr := os.WriteFile(filepath.Join(dir, name), []byte(got), 0o600); werr != nil {
			t.Errorf("writing what was drawn: %v", werr)
		}
	}
	if err != nil {
		t.Fatalf("the golden %s: %v", name, err)
	}
	t.Fatalf("the screen differs from %s; got:\n%s", name, got)
}

// TestDriveScreenEqualsTheGoldenAtEachMoment: at each named moment the screen
// equals the golden file for 50, 80 and 120 columns and for high contrast at
// 80, the board of the 8 Dec ruling; no row is wrapped; a tick with nothing
// changed writes nothing.
func TestDriveScreenEqualsTheGoldenAtEachMoment(t *testing.T) {
	for _, c := range []struct {
		name, look string
		cols       int
	}{
		{"inline-50.txt", "", 50},
		{"inline-80.txt", "", 80},
		{"inline-120.txt", "", 120},
		{"inline-80-high-contrast.txt", "high-contrast", 80},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := replayDrive(t, replayConfig{cols: c.cols, rows: 24, look: c.look, at: func(name string, r *replayed) {
				before := r.vt.writes()
				r.scr.tick()
				if after := r.vt.writes(); after != before {
					t.Errorf("at %s a tick with nothing changed wrote %d times", name, after-before)
				}
			}})
			compareDriveGolden(t, c.name, strings.Join(r.shots, ""))
		})
	}
}

// TestDriveScreenTakesNoKeyTypedDuringTheDrive: keys that arrive together
// before the region stands (an arrow, F3 and a modified F3, which reads as a
// cursor report of row 1) change nothing on the screen; key mode is entered
// once and ended once, at the end. A stop key among keys that come together
// is said to be ignored (TestAnAnswerTooCloseToTheKeyBeforeItIsAskedForAgain).
func TestDriveScreenTakesNoKeyTypedDuringTheDrive(t *testing.T) {
	r := replayDrive(t, replayConfig{cols: 80, rows: 24, keys: "\x1b[A\x1bOR\x1b[1;5R"})
	compareDriveGolden(t, "inline-80.txt", strings.Join(r.shots, ""))
	if s, e := r.keys.starts.Load(), r.keys.restores.Load(); s != 1 || e != 1 {
		t.Fatalf("key mode entered %d times and ended %d times, want once each", s, e)
	}
}

// TestDriveScreenWithNoColourMovesTheCursorAndPaintsNoColour: under
// NO_COLOR=1 the region is still redrawn in place, and no colour code is
// written.
func TestDriveScreenWithNoColourMovesTheCursorAndPaintsNoColour(t *testing.T) {
	r := replayDrive(t, replayConfig{cols: 80, rows: 24, mono: true})
	if !regexp.MustCompile(`\x1b\[[0-9]*[AM]`).MatchString(r.out) {
		t.Fatal("no cursor movement was written")
	}
	if m := regexp.MustCompile(`\x1b\[(?:[0-9]*;)*(?:3[0-9]|4[0-9]|9[0-7]|10[0-7])(?:;[0-9]*)*m`).FindString(r.out); m != "" {
		t.Fatalf("a colour code was written: %q", m)
	}
}

// TestDriveScreenPrintsAStandardErrorLineAboveTheRegion: a line the drive
// writes to its standard error while the region stands lands above it, and
// the region stays whole below it.
func TestDriveScreenPrintsAStandardErrorLineAboveTheRegion(t *testing.T) {
	was := driveSameStream
	t.Cleanup(func() { driveSameStream = was })
	driveSameStream = func(io.Writer, io.Writer) bool { return true }
	const said = "abcd drain --drive: a line said on standard error"
	checked := false
	replayDrive(t, replayConfig{cols: 80, rows: 24, at: func(name string, r *replayed) {
		if name != "first-lane-implementing" {
			return
		}
		fmt.Fprintln(r.stderr, said)
		screen := r.vt.screen()
		at := slices.IndexFunc(screen, func(l string) bool { return strings.TrimRight(l, " ") == said })
		keys := slices.IndexFunc(screen, func(l string) bool { return strings.Contains(l, "stop all") })
		if at < 0 || keys < 0 || at > keys {
			t.Fatalf("the line is not above the region (line row %d, key bar row %d):\n%s", at, keys, strings.Join(screen, "\n"))
		}
		if r.vt.wrapped() != r.before {
			t.Fatal("a row wrapped")
		}
		checked = true
	}})
	if !checked {
		t.Fatal("the moment never came")
	}
}

// TestDriveScreenLogHoldsEverySentenceAndAStateLinePerChange: the log holds
// every event's full sentence and a state: line per change, and no line of
// the screen or the log names a host session's command.
func TestDriveScreenLogHoldsEverySentenceAndAStateLinePerChange(t *testing.T) {
	r := replayDrive(t, replayConfig{cols: 80, rows: 24})
	log := driveLogText(t, r.repo)
	var m drivescreen.Model
	for _, s := range loadDriveSteps(t) {
		switch {
		case s.Event != nil && s.Event.Sentence != "":
			if !strings.Contains(log, s.Event.Sentence) {
				t.Errorf("the log lacks the sentence %q", s.Event.Sentence)
			}
		case s.State != nil:
			if m.Set(driveScreenState(*s.State)) {
				if want := "state: " + loop.DriveLine(*s.State, s.State.Written); !strings.Contains(log, want) {
					t.Errorf("the log lacks %q", want)
				}
			}
		}
	}
	for _, host := range []string{"abcd implement receipt", "abcd implement step"} {
		if strings.Contains(log, host) || strings.Contains(r.out, host) {
			t.Errorf("a line names a host session's command %q", host)
		}
	}
}

// TestDriveScreenWritesTheClosingBelowTheLastRegion: after the end, the
// closing summary stands below the last region, and the resume command stands
// whole on a line of its own.
func TestDriveScreenWritesTheClosingBelowTheLastRegion(t *testing.T) {
	r := replayDrive(t, replayConfig{cols: 50, rows: 24, result: loop.TerminalResult{Ended: loop.DrainStoppedEmpty, Resume: loop.TerminalResumeCommand}})
	lines := r.vt.lines()
	keys := -1
	for i, l := range lines {
		if strings.Contains(l, "stop all") {
			keys = i
		}
	}
	closing := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "yours, to decide or to fix:") })
	resume := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "    abcd drain --drive") })
	if keys < 0 || closing <= keys || resume <= closing {
		t.Fatalf("the closing is not below the region (key bar line %d, closing %d, resume %d):\n%s", keys, closing, resume, strings.Join(lines, "\n"))
	}
	if strings.TrimSpace(lines[resume-1]) != "to resume, type:" {
		t.Fatalf("the resume command is not on a line of its own:\n%s", strings.Join(lines[resume-1:resume+1], "\n"))
	}
}

// TestDriveScreenEventMapsEveryKindAndHoldsEachID: every kind of the loop's
// maps onto the drawing's of the same name; an id of another shape is drawn
// as none and a command is kept only where it is the loop's own form over a
// whole id; what is asked is bounded; a fix implementer is implement's next
// round; an empty sentence on a quiet event is no log line.
func TestDriveScreenEventMapsEveryKindAndHoldsEachID(t *testing.T) {
	for k, v := range driveKinds {
		if string(v) != k {
			t.Errorf("the loop's %q maps onto %q", k, v)
		}
	}
	if len(driveKinds) != len(loop.DriveEventKinds) {
		t.Errorf("%d kinds mapped, want the loop's %d", len(driveKinds), len(loop.DriveEventKinds))
	}
	e := driveScreenEvent(loop.DriveEvent{Issue: "iss-1 && rm", Run: "run-1", Lane: "lane-0", Command: "abcd iss-1; true", Ask: strings.Repeat("é", 400)})
	if e.Issue != "" || e.Run != "" || e.Lane != "" || e.Command != "" {
		t.Fatalf("an id or a command of another shape was kept: %+v", e)
	}
	if len(e.Ask) > driveAskMax+len("…") || !strings.HasSuffix(e.Ask, "…") {
		t.Fatalf("what is asked is not bounded: %d bytes", len(e.Ask))
	}
	for cmd, keep := range map[string]bool{
		"abcd iss-2611201130458812":                   true,
		"abcd itd-2611141610192096":                   true,
		"abcd implement status run-2611280800202981":  true,
		"abcd decide \"x\"":                           false,
		"abcd iss-2611201130458812 \x1b[2J":           false,
		"abcd implement status run-26112808002029811": false,
	} {
		if got := driveScreenEvent(loop.DriveEvent{Command: cmd}).Command; (got != "") != keep {
			t.Errorf("command %q kept %v, want %v", cmd, got != "", keep)
		}
	}
	fix := driveScreenEvent(loop.DriveEvent{Role: loop.RoleImplementer, Stage: string(loop.StageValidate), Round: 2})
	if fix.Stage != string(loop.StageImplement) || fix.Round != 3 {
		t.Fatalf("a fix implementer is %s round %d, want implement round 3", fix.Stage, fix.Round)
	}
	var log bytes.Buffer
	s := &driveScreen{out: io.Discard, log: &log, model: &drivescreen.Model{}, now: time.Now}
	s.plain = drivescreen.Plain{Model: s.model}
	s.event(loop.DriveEvent{At: time.Now(), Kind: loop.EventActivity, Quiet: true})
	if log.Len() != 0 {
		t.Fatalf("a quiet event with no sentence was logged: %q", log.String())
	}
}

// TestCursorReportParserTakesOnlyItsOwnForm: only ESC [ digits ; digits R,
// each at most four digits and from 1, is a report; every other escape is
// discarded whole, and an escape past its bound is discarded at its end.
func TestCursorReportParserTakesOnlyItsOwnForm(t *testing.T) {
	for in, want := range map[string][][2]int{
		"\x1b[12;40R":       {{12, 40}},
		"\x1b[9999;9999R":   {{9999, 9999}},
		"\x1b[12345;1R":     nil,
		"\x1b[0;1R":         nil,
		"\x1b[12;R":         nil,
		"\x1b[12;5;1R":      nil,
		"\x1b[?12;5R":       nil,
		"\x1b[12;5":         nil,
		"\x1bOR":            nil,
		"q\x1b[A\x1b[3~x":   nil,
		"\x1b[12;\x1b[3;4R": {{3, 4}},
		"\x1b[" + strings.Repeat("1", 40) + ";1R": nil,
		"\x1b[1\x07;1R":          nil,
		"ab\x1b[2;3Rcd\x1b[4;5R": {{2, 3}, {4, 5}},
	} {
		var p driveAnswerParser
		var got [][2]int
		for _, b := range []byte(in) {
			if r, c, ok := p.feed(b); ok {
				got = append(got, [2]int{r, c})
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: reports %v, want %v", in, got, want)
		}
	}
}

// TestCursorReportOutsideTheWindowLateOrOutOfFormIsNotTaken: the asker takes
// a report only inside the window, only within its wait, only after its
// question, and not row 1 with a column from 2 to 8 (a modified F3).
func TestCursorReportOutsideTheWindowLateOrOutOfFormIsNotTaken(t *testing.T) {
	for _, c := range []struct {
		name, answer string
		delay        time.Duration
		row, col     int
	}{
		{"inside", "\x1b[12;1R", 0, 12, 1},
		{"below the window", "\x1b[25;1R", 0, 0, 0},
		{"right of the window", "\x1b[12;81R", 0, 0, 0},
		{"a modified F3", "\x1b[1;5R", 0, 0, 0},
		{"a modified F3 with meta", "\x1b[1;16R", 0, 0, 0},
		{"out of form", "\x1b[12;1;1R", 0, 0, 0},
		{"late", "\x1b[12;1R", driveAnswerWait + 150*time.Millisecond, 0, 0},
		{"past the byte bound", strings.Repeat("x", driveAnswerBytes+1) + "\x1b[12;1R", 0, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			pr, pw := io.Pipe()
			t.Cleanup(func() { pw.Close() })
			a := readDriveAnswers(pr)
			row, col := a.ask(func() error {
				go func() {
					time.Sleep(c.delay)
					_, _ = io.WriteString(pw, c.answer)
				}()
				return nil
			}, 80, 24)
			if row != c.row || col != c.col {
				t.Fatalf("took %d;%d, want %d;%d", row, col, c.row, c.col)
			}
		})
	}
	t.Run("before the question", func(t *testing.T) {
		pr, pw := io.Pipe()
		t.Cleanup(func() { pw.Close() })
		a := readDriveAnswers(pr)
		if _, err := io.WriteString(pw, "\x1b[12;1R"); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for len(a.reports) == 0 && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if row, col := a.ask(func() error { return nil }, 80, 24); row != 0 || col != 0 {
			t.Fatalf("a report from before the question was taken: %d;%d", row, col)
		}
	})
}

// TestAccessibleTakesOnlyItsWords: --accessible with any other word is
// refused with exit 2 before anything runs.
func TestAccessibleTakesOnlyItsWords(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	msg := refusedDrive(t, "drain", "--drive", "--yes", "--accessible", "bright")
	if !strings.Contains(msg, "standard, high-contrast or plain") || strings.Contains(msg, "bright") {
		t.Fatalf("the refusal: %s", msg)
	}
	refusedDrive(t, "drain", "--dry-run", "--accessible", "plain")
	if w.terminalCalls != 0 {
		t.Fatal("the loop ran")
	}
}

// standingTerm stands a key session in for the process's, through the
// counting seam.
func standingTerm(t *testing.T, tell func(string)) (*driveTerm, *keyRecord) {
	t.Helper()
	rec := recordKeyMode(t)
	dt := &driveTerm{tell: tell}
	if !dt.enter() {
		t.Fatal("key mode was not entered")
	}
	return dt, rec
}

// TestADrivesPanicLeavesNoDrawOfItsScreen: a drive whose loop panics closes
// its screen on the way out, so no draw of the screen's own outlives the
// drive: none writes to the terminal once key mode is ended, and none reads
// a seam a later test swaps (iss-2612090343325344).
func TestADrivesPanicLeavesNoDrawOfItsScreen(t *testing.T) {
	recordKeyMode(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	pinDriveWindow(t, 80)
	wasTicks, wasInput, wasMade := driveScreenTicks, driveAnswerInput, driveScreenMade
	t.Cleanup(func() { driveScreenTicks, driveAnswerInput, driveScreenMade = wasTicks, wasInput, wasMade })
	driveScreenTicks = true
	driveAnswerInput = func(io.Reader) io.Reader { return strings.NewReader("") }
	var scr *driveScreen
	driveScreenMade = func(s *driveScreen, _ io.Writer) { scr = s }
	armed := false
	driveTerminal = func(context.Context, string, loop.TerminalOptions) (loop.TerminalResult, error) {
		scr.mu.Lock()
		armed = scr.region && scr.timer != nil
		scr.mu.Unlock()
		panic("a loop's panic")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("the panic did not go on")
			}
		}()
		var out, errb strings.Builder
		Run([]string{"drain", "--drive", "--yes"}, &out, &errb)
	}()
	if !armed {
		t.Fatal("premise: the region had no draw of its own waiting when the loop panicked")
	}
	scr.mu.Lock()
	closed, timer := scr.closed, scr.timer
	scr.mu.Unlock()
	if !closed || timer != nil {
		t.Fatalf("after the panic the screen is closed %v with a draw waiting %v: its ticks outlive the drive", closed, timer != nil)
	}
}

// TestDriveRestoresKeyModeOnEveryWayOut: key mode is ended at the end, on a
// panic, before the kill's exit and before a re-execution, each through the
// counting seam and the one restoring path; an interrupt that only stops
// after the lane leaves it standing.
func TestDriveRestoresKeyModeOnEveryWayOut(t *testing.T) {
	t.Run("a panic in the loop", func(t *testing.T) {
		r := recordKeyMode(t)
		w := newDriveWorld(t)
		w.passWalls(t)
		pinDriveWindow(t, 80)
		driveStartKeys = func(io.Reader, term.Hooks) (driveKeys, error) {
			r.starts.Add(1)
			return recordKeys{keys: r}, nil
		}
		wasInput := driveAnswerInput
		t.Cleanup(func() { driveAnswerInput = wasInput })
		driveAnswerInput = func(io.Reader) io.Reader { return strings.NewReader("") }
		driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
			panic("a loop's panic")
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("the panic did not go on")
				}
			}()
			var out, errb strings.Builder
			Run([]string{"drain", "--drive", "--yes"}, &out, &errb)
		}()
		if s, e := r.starts.Load(), r.restores.Load(); s != 1 || e != 1 {
			t.Fatalf("key mode entered %d and ended %d times, want once each", s, e)
		}
	})
	t.Run("a panic in a callback", func(t *testing.T) {
		dt, rec := standingTerm(t, nil)
		_ = dt
		func() {
			defer func() { _ = recover() }()
			defer driveRecoverRestoring()
			panic("a callback's panic")
		}()
		if rec.restores.Load() != 1 {
			t.Fatal("a callback's panic left key mode standing")
		}
	})
	t.Run("the kill's exit", func(t *testing.T) {
		_, rec := standingTerm(t, nil)
		exited := make(chan int, 1)
		was := driveExit
		t.Cleanup(func() { driveExit = was })
		driveExit = func(code int) { rec.note("exit"); exited <- code }
		s := watchDriveSignals(func() {}, func() {})
		t.Cleanup(s.close)
		s.ch <- syscall.SIGINT
		<-s.stop
		if rec.restores.Load() != 0 {
			t.Fatal("an interrupt that only stops after the lane ended key mode")
		}
		s.ch <- syscall.SIGINT
		select {
		case <-exited:
		case <-time.After(driveKillGrace + 5*time.Second):
			t.Fatal("the process did not exit")
		}
		if got := rec.seen(); !slices.Equal(got, []string{"start", "restore", "exit"}) {
			t.Fatalf("the order: %v, want key mode ended before the exit", got)
		}
	})
	t.Run("a re-execution", func(t *testing.T) {
		dt, rec := standingTerm(t, nil)
		was := driveReexec
		t.Cleanup(func() { driveReexec = was })
		driveReexec = func(string, []string, []string) error {
			rec.note("exec")
			return errors.New("the exec failed")
		}
		if err := driveExecRestoring("/x", nil, nil); err == nil {
			t.Fatal("the exec's failure was lost")
		}
		if got := rec.seen(); !slices.Equal(got, []string{"start", "restore", "exec", "start"}) {
			t.Fatalf("the order: %v, want key mode ended before the exec and entered again after its failure", got)
		}
		if !dt.standing() {
			t.Fatal("key mode does not stand after the failed exec")
		}
	})
	t.Run("an answer loop", func(t *testing.T) {
		dt, rec := standingTerm(t, nil)
		_ = driveAnswering(func() error {
			if dt.standing() {
				t.Fatal("an answer loop ran while key mode stood")
			}
			rec.note("answer")
			return nil
		})
		if got := rec.seen(); !slices.Equal(got, []string{"start", "restore", "answer", "start"}) {
			t.Fatalf("the order: %v", got)
		}
	})
}

// TestATerminalLeftInKeyModeIsToldOnce: where the terminal was left in key
// mode, one line goes to standard error and to the log, once.
func TestATerminalLeftInKeyModeIsToldOnce(t *testing.T) {
	var errb, log bytes.Buffer
	rec := recordKeyMode(t)
	rec.restoreErr = term.ErrLeftInKeyMode
	dt := &driveTerm{tell: driveTermLine(&errb, &log)}
	dt.enter()
	dt.restore()
	dt.enter()
	dt.restore()
	if n := strings.Count(errb.String(), driveLeftInKeyMode); n != 1 {
		t.Fatalf("standard error told it %d times:\n%s", n, errb.String())
	}
	if n := strings.Count(log.String(), driveLeftInKeyMode); n != 1 {
		t.Fatalf("the log told it %d times:\n%s", n, log.String())
	}
}

// TestNoChildOfTheDriveTakesTheTerminal: the children the surface starts (a
// lane's preflight and a staged release's run) take the null device as their
// input, write to the log or a buffer and never the terminal, and lead a
// process group of their own. The agents and the live proof are started by
// runner's launcher the same way (runner's TestTimeoutKillsTheProcessGroup),
// and a read of the terminal from another group fails rather than stopping
// the drive (term's TestKeyModeBackgroundReadIsAnErrorNotAStop).
func TestNoChildOfTheDriveTakesTheTerminal(t *testing.T) {
	var log, so, se bytes.Buffer
	pf := drivePreflightCmd(context.Background(), "/bin/true", nil, t.TempDir(), nil, &log)
	cand := driveCandidateCmd(context.Background(), driveCandidate{repoRoot: t.TempDir(), path: "/bin/true"}, nil, &so, &se)
	for name, c := range map[string]struct {
		stdin       io.Reader
		out, err    io.Writer
		group       bool
		wantOut     io.Writer
		wantErrSide io.Writer
	}{
		"preflight": {pf.Stdin, pf.Stdout, pf.Stderr, pf.SysProcAttr != nil && pf.SysProcAttr.Setpgid, &log, &log},
		"candidate": {cand.Stdin, cand.Stdout, cand.Stderr, cand.SysProcAttr != nil && cand.SysProcAttr.Setpgid, &so, &se},
	} {
		if c.stdin != nil {
			t.Errorf("%s takes an input", name)
		}
		if c.out != c.wantOut || c.err != c.wantErrSide {
			t.Errorf("%s writes somewhere other than its log or buffers", name)
		}
		if !c.group {
			t.Errorf("%s leads no process group of its own", name)
		}
	}
}

// TestDriveScreenWrapsALongStandardErrorLineWholeAndLogsIt: the first
// interrupt's notice, longer than any row, lands above the region wrapped at
// word breaks and never cut, at 50 and at 80 columns, and the log holds it
// whole.
func TestDriveScreenWrapsALongStandardErrorLineWholeAndLogsIt(t *testing.T) {
	was := driveSameStream
	t.Cleanup(func() { driveSameStream = was })
	driveSameStream = func(io.Writer, io.Writer) bool { return true }
	for _, cols := range []int{50, 80} {
		checked := false
		r := replayDrive(t, replayConfig{cols: cols, rows: 30, at: func(name string, r *replayed) {
			if name != "first-lane-implementing" {
				return
			}
			fmt.Fprintln(r.stderr, driveStopNotice)
			screen := r.vt.screen()
			first := slices.IndexFunc(screen, func(l string) bool { return strings.HasPrefix(l, "abcd drain --drive: stopping") })
			keys := slices.IndexFunc(screen, func(l string) bool { return strings.Contains(l, "stop all") })
			if first < 0 || keys < 0 || first > keys {
				t.Fatalf("%d columns: the notice is not above the region:\n%s", cols, strings.Join(screen, "\n"))
			}
			var words []string
			for _, l := range screen[first:keys] {
				if strings.TrimSpace(l) == "" {
					break
				}
				if n := utf8.RuneCountInString(strings.TrimRight(l, " ")); n >= cols {
					t.Fatalf("%d columns: a row of %d columns: %q", cols, n, l)
				}
				words = append(words, strings.Fields(l)...)
			}
			if !strings.Contains(strings.Join(words, " "), strings.Join(strings.Fields(driveStopNotice), " ")) {
				t.Fatalf("%d columns: the notice was cut:\n%s", cols, strings.Join(screen, "\n"))
			}
			checked = true
		}})
		if !checked {
			t.Fatal("the moment never came")
		}
		if !strings.Contains(driveLogText(t, r.repo), driveStopNotice) {
			t.Fatalf("%d columns: the log lacks the notice whole", cols)
		}
	}
}

// regionScreen is a screen drawing a region on out at cols by rows, standard
// error routed to it, with no key mode.
func regionScreen(out io.Writer, log io.Writer, cols, rows int) *driveScreen {
	s := &driveScreen{out: out, log: log, model: &drivescreen.Model{}, now: time.Now, region: true, sameErr: true, in: strings.NewReader("")}
	s.frame = drivescreen.Frame{Cols: cols, Rows: rows, UTF8: true}
	s.plain = drivescreen.Plain{Frame: s.frame, Model: s.model}
	s.live = drivescreen.NewLive(out)
	s.takeSeams()
	return s
}

// TestDriveScreenBoundsAStandardErrorWithNoLineEnd: what standard error
// writes without a line end is printed as it stands past a bound, so the
// screen never holds more than the bound of it.
func TestDriveScreenBoundsAStandardErrorWithNoLineEnd(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	var log bytes.Buffer
	vt := newLockedVT(t, 80, 24)
	s := regionScreen(vt, &log, 80, 24)
	s.takeStderr(bytes.Repeat([]byte("x"), driveErrPartMax+100))
	if len(s.errPart) > driveErrPartMax {
		t.Fatalf("%d bytes held, more than %d", len(s.errPart), driveErrPartMax)
	}
	if !strings.Contains(log.String(), strings.Repeat("x", driveErrPartMax)) {
		t.Fatal("the piece printed was not logged")
	}
}

// TestDriveScreenWrapsALongNoteWhole: a stop longer than the row, carrying a
// command the person types, lands above the region wrapped at word breaks and
// never cut, at 50 and at 80 columns, so the act it names can be read and
// typed from the screen; no row wraps.
func TestDriveScreenWrapsALongNoteWhole(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	notes := map[string]string{
		loop.EventStopping: "the drive is stopping and leaves the run held for this account; to take it up again later run abcd implement resume --take run-2611280849156220",
	}
	for _, cols := range []int{50, 80} {
		for kind, note := range notes {
			vt := newLockedVT(t, cols, 30)
			s := regionScreen(vt, io.Discard, cols, 30)
			s.event(loop.DriveEvent{At: time.Now(), Kind: kind, Sentence: note})
			screen := vt.screen()
			keys := slices.IndexFunc(screen, func(l string) bool { return strings.Contains(l, "stop all") })
			if keys < 0 {
				t.Fatalf("%d columns, %s: no region was drawn:\n%s", cols, kind, strings.Join(screen, "\n"))
			}
			var words []string
			for _, l := range screen[:keys] {
				if n := utf8.RuneCountInString(strings.TrimRight(l, " ")); n >= cols {
					t.Fatalf("%d columns, %s: a row of %d columns: %q", cols, kind, n, l)
				}
				words = append(words, strings.Fields(l)...)
			}
			if !strings.Contains(strings.Join(words, " "), note) {
				t.Fatalf("%d columns, %s: the note was cut:\n%s", cols, kind, strings.Join(screen, "\n"))
			}
			if vt.wrapped() != 0 {
				t.Fatalf("%d columns, %s: a row wrapped", cols, kind)
			}
			s.finish()
			vt.close()
		}
	}
}

// regionWriteFails fails every write once fail is set.
type regionWriteFails struct {
	w    io.Writer
	fail atomic.Bool
}

func (f *regionWriteFails) Write(p []byte) (int, error) {
	if f.fail.Load() {
		return 0, errors.New("the terminal went away")
	}
	return f.w.Write(p)
}

// TestDriveScreenLogsTheClosingWhereTheRegionCannotBeClosed: where the last
// region's write fails, nothing is written below it, and the closing summary
// is kept in the log.
func TestDriveScreenLogsTheClosingWhereTheRegionCannotBeClosed(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	var log bytes.Buffer
	fw := &regionWriteFails{w: newLockedVT(t, 80, 24)}
	s := regionScreen(fw, &log, 80, 24)
	s.event(loop.DriveEvent{At: time.Now(), Kind: loop.EventJudged, Eligible: 2, Sentence: "the drain counted 2 eligible issues"})
	fw.fail.Store(true)
	s.finish()
	want := driveLogFrame.Closing(s.model)
	if len(want) == 0 || !strings.Contains(log.String(), driveLogFrame.Paint(want[0])) {
		t.Fatalf("the closing summary is not in the log:\n%s", log.String())
	}
}

// TestDriveScreenReadsTheAnswersAgainAfterAContinue: a reader whose read
// failed (the drive was in the background) ends, a question asked of it is
// not written, and a continue reads the terminal again, so a key typed after
// it is taken from the terminal rather than left for the shell.
func TestDriveScreenReadsTheAnswersAgainAfterAContinue(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	pr, pw := io.Pipe()
	t.Cleanup(func() { pw.Close() })
	in := &failOnce{r: pr}
	first := sharedDriveAnswers(in)
	select {
	case <-first.done:
	case <-time.After(5 * time.Second):
		t.Fatal("the reader did not end on its failed read")
	}
	asked := false
	if row, col := first.ask(func() error { asked = true; return nil }, 80, 24); asked || row != 0 || col != 0 {
		t.Fatal("a question was asked of a reader that had ended")
	}
	s := regionScreen(newLockedVT(t, 80, 24), io.Discard, 80, 24)
	s.in, s.answers, s.started = in, first, true
	s.continued()
	if s.answers == first {
		t.Fatal("the continue did not read the terminal again")
	}
	typed := make(chan error, 1)
	go func() { _, err := io.WriteString(pw, "q"); typed <- err }()
	select {
	case err := <-typed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a key typed after the continue was not read")
	}
}

// failOnce fails its first read, as a read of the terminal does from the
// background, and reads r after.
type failOnce struct {
	failed atomic.Bool
	r      io.Reader
}

func (f *failOnce) Read(p []byte) (int, error) {
	if !f.failed.Swap(true) {
		return 0, syscall.EIO
	}
	return f.r.Read(p)
}

// TestTheDrivesGoroutinesRestoreKeyModeOnAPanic: the loop is handed the
// restoring guard for its helper goroutines, and a panic on the signal
// goroutine ends key mode before it goes on.
func TestTheDrivesGoroutinesRestoreKeyModeOnAPanic(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	w.recordTerminal(t)
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if w.terminal.Guard == nil {
		t.Fatal("the loop is handed no guard for its goroutines")
	}
	_, rec := standingTerm(t, nil)
	raised := make(chan any, 2)
	was := driveRepanic
	t.Cleanup(func() { driveRepanic = was })
	driveRepanic = func(r any) { raised <- r }
	func() {
		defer w.terminal.Guard()
		panic("a loop goroutine's panic")
	}()
	if rec.restores.Load() != 1 || len(raised) != 1 {
		t.Fatalf("the loop's guard: %d restores, %d raised again", rec.restores.Load(), len(raised))
	}
	<-raised
	dt := &driveTerm{}
	if !dt.enter() {
		t.Fatal("key mode was not entered again")
	}
	s := watchDriveSignals(func() { panic("a signal goroutine's panic") }, func() {})
	t.Cleanup(s.close)
	s.ch <- syscall.SIGINT
	select {
	case r := <-raised:
		if r != "a signal goroutine's panic" {
			t.Fatalf("raised again: %v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the signal goroutine's panic was not recovered")
	}
	if rec.restores.Load() != 2 {
		t.Fatalf("the signal goroutine's panic left key mode standing (%d restores)", rec.restores.Load())
	}
}

// TestTheLogsFolderIsTheAccountsOwn: the drive's logs folder is taken only
// where this account owns it and no one else can write it, its group
// included, since on macOS every account shares the one primary group.
func TestTheLogsFolderIsTheAccountsOwn(t *testing.T) {
	for _, c := range []struct {
		name  string
		mode  os.FileMode
		other bool
		want  bool
	}{
		{"own, 0700", 0o700, false, true},
		{"own, 0755", 0o755, false, true},
		{"own, group-writable 0770", 0o770, false, false},
		{"own, world-writable 0703", 0o703, false, false},
		{"another owner's, 0700", 0o700, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "logs")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, c.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			was := driveEuid
			t.Cleanup(func() { driveEuid = was })
			if c.other {
				driveEuid = func() int { return os.Geteuid() + 1 }
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if got := driveOwnFolder(root); got != c.want {
				t.Fatalf("taken %v, want %v", got, c.want)
			}
		})
	}
}

// TestARetriedStartKeepsOneStandardError: a start tried again in the same
// process keeps the first start's standard error, wrapped once, so a region
// on the retry still knows it for the terminal it is; and the stream beneath
// every wrapper is the terminal itself.
func TestARetriedStartKeepsOneStandardError(t *testing.T) {
	w := goBackWorld(t)
	w.recordTerminal(t)
	calls := failingStarts(1)
	var made []io.Writer
	was := driveScreenMade
	t.Cleanup(func() { driveScreenMade = was })
	driveScreenMade = func(_ *driveScreen, stderr io.Writer) { made = append(made, stderr) }
	var out, errb strings.Builder
	if code := Run(resumeArgs(), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if *calls != 2 || len(made) != 1 {
		t.Fatalf("%d starts, %d screens", *calls, len(made))
	}
	d, ok := made[0].(*driveStderr)
	if !ok {
		t.Fatalf("the screen's standard error is %T", made[0])
	}
	if lw, ok := d.w.(*lockedWriter); !ok || lw.w != io.Writer(&errb) {
		t.Fatalf("the retry wrapped the standard error again: %T", d.w)
	}
	p := ptytest.Open(t, 80, 24)
	if got := driveStream(&lockedWriter{w: &driveStderr{w: &lockedWriter{w: p.Terminal}}}); got != io.Writer(p.Terminal) {
		t.Fatalf("the stream beneath the wrappers is %T", got)
	}
	if !sameStream(p.Terminal, &lockedWriter{w: &driveStderr{w: p.Terminal}}) {
		t.Fatal("a wrapped standard error at the same terminal is not known for it")
	}
}

// The events the loop sends for a lane whose first review round fails, in the
// loop's own shapes (TestDriveEventAFixRoundIsEndedOnADrive pins the end of
// the fix round): the fix implementer's round is implement's next, running
// while it works, and once its end comes implement is done and not running.
func TestDriveScreenAFixRoundEndsWithImplementDone(t *testing.T) {
	const issue, run, lane = "iss-2611271403520417", "run-2611280849156220", "lane-3"
	at := yoursAt
	ev := func(min int, kind, stage string, round int, role string) loop.DriveEvent {
		return loop.DriveEvent{At: at.Add(time.Duration(min) * time.Minute), Kind: kind, Issue: issue, Run: run, Lane: lane,
			Stage: stage, Round: round, Role: role, Sentence: kind}
	}
	m := &drivescreen.Model{}
	for _, e := range []loop.DriveEvent{
		{At: at, Kind: loop.EventOpened, Issue: issue, Run: run, Lane: lane, Title: "The status line counts twice", Sentence: "opened"},
		ev(1, loop.EventStageDone, string(loop.StageWorktree), 0, ""),
		ev(1, loop.EventStageDone, string(loop.StageBrief), 0, ""),
		ev(1, loop.EventStageStarted, string(loop.StageImplement), 1, loop.RoleImplementer),
		ev(5, loop.EventStageDone, string(loop.StageImplement), 1, ""),
		ev(5, loop.EventStageStarted, string(loop.StageValidate), 1, "ruthless-reviewer"),
		ev(7, loop.EventRoundFailed, string(loop.StageValidate), 1, "ruthless-reviewer"),
		ev(7, loop.EventStageStarted, string(loop.StageValidate), 1, loop.RoleImplementer),
	} {
		m.Apply(driveScreenEvent(e))
	}
	f := drivescreen.Frame{Cols: 80, UTF8: true}
	shown := func() string {
		var b strings.Builder
		for _, l := range f.RunLines(m, drivescreen.BoardHead{}, issue, at.Add(9*time.Minute), drivescreen.RunView{}) {
			for _, s := range l {
				b.WriteString(s.Text)
			}
			b.WriteString("\n")
		}
		return b.String()
	}
	r := m.Find(issue)
	if st, rd := r.Running(); st == nil || st.Name != string(loop.StageImplement) || rd.N != 2 {
		t.Fatalf("the fix implementer is not implement round 2, running:\n%s", shown())
	}
	m.Apply(driveScreenEvent(func() loop.DriveEvent {
		e := ev(9, loop.EventStageDone, string(loop.StageValidate), 1, loop.RoleImplementer)
		e.Quiet = true
		return e
	}()))
	if st, _ := r.Running(); st != nil {
		t.Fatalf("%s still runs after the fix round's end:\n%s", st.Name, shown())
	}
	var implement *drivescreen.Stage
	for _, s := range r.Stages {
		if s.Name == string(loop.StageImplement) {
			implement = s
		}
	}
	if implement == nil || !implement.Done() {
		t.Fatalf("implement is not done after the fix round's end:\n%s", shown())
	}
}

// markedBuffer is a buffer the screen writes while the test reads it, with a
// mark the test keeps of how much it has read.
type markedBuffer struct {
	lockedBuffer
	mark int
}

// narrowScreen is a region screen on a buffer at 80 columns whose window the
// test narrows (size), with a clock the test moves under the screen's lock.
func narrowScreen(t *testing.T) (s *driveScreen, out *markedBuffer, setCols func(int), advance func(time.Duration)) {
	t.Helper()
	wasGap, wasTicks, wasSize := driveDrawGap, driveScreenTicks, driveTermSize
	t.Cleanup(func() { driveDrawGap, driveScreenTicks, driveTermSize = wasGap, wasTicks, wasSize })
	driveDrawGap, driveScreenTicks = 0, false
	var mu sync.Mutex
	cols := 80
	driveTermSize = func(io.Writer) (int, int) { mu.Lock(); defer mu.Unlock(); return cols, 24 }
	out = &markedBuffer{}
	s = regionScreen(out, io.Discard, 80, 24)
	now := yoursAt
	s.now = func() time.Time { return now }
	t.Cleanup(s.finish)
	return s, out, func(c int) { mu.Lock(); cols = c; mu.Unlock() },
		func(d time.Duration) { s.mu.Lock(); now = now.Add(d); s.mu.Unlock() }
}

const narrowTitle = "The status line counts each lane twice"

// narrowOpen opens a lane on s and proves a region was drawn.
func narrowOpen(t *testing.T, s *driveScreen, out *markedBuffer) {
	t.Helper()
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventOpened, Issue: "iss-2611271403520417", Run: "run-2611280849156220", Lane: "lane-3",
		Title: narrowTitle, Sentence: "opened"})
	if !strings.Contains(out.String(), "stop all") {
		t.Fatalf("premise: no region was drawn at 80 columns:\n%q", out.String())
	}
}

// TestDriveScreenNarrowedBelowTwentyColumnsGoesOnInPlainLines: a window
// narrowed below 20 columns mid-drive gets plain lines once the size holds
// (spc-2611251805244246 decision 8): a note owed above the region is
// written, the region is drawn no more, and a later outcome is a line of the
// plain feed.
func TestDriveScreenNarrowedBelowTwentyColumnsGoesOnInPlainLines(t *testing.T) {
	s, out, setCols, advance := narrowScreen(t)
	narrowOpen(t, s, out)
	mark := len(out.String())
	setCols(15)
	s.resized()
	s.event(loop.DriveEvent{At: yoursAt.Add(time.Minute), Kind: loop.EventNote, Sentence: "lane-3 handed back its note"})
	advance(drivescreen.ResizeSettle + time.Millisecond)
	s.tick()
	s.event(loop.DriveEvent{At: yoursAt.Add(2 * time.Minute), Kind: loop.EventHandedBack, Issue: "iss-2611271403520417", Run: "run-2611280849156220",
		Lane: "lane-3", Cause: "it needs a decision", Ask: "decide the count", Command: "abcd iss-2611271403520417", Acts: true, Sentence: "handed back"})
	after := out.String()[mark:]
	s.mu.Lock()
	region := s.region
	s.mu.Unlock()
	if region || strings.Contains(after, "stop all") {
		t.Fatalf("the region is still drawn below 20 columns:\n%q", after)
	}
	if !strings.Contains(after, "lane-3 handed back") && !strings.Contains(after, narrowTitle) {
		t.Fatalf("the outcome owed above the region was not written:\n%q", after)
	}
	if !strings.Contains(after, "yours   iss-…0417 > handed back") {
		t.Fatalf("a later outcome is not a line of the feed:\n%q", after)
	}
}

// TestDriveScreenFinishedInANarrowedWindowDrawsNoWideRegion: a drive that ends
// while a narrowing below 20 columns has not settled draws no region at the
// old width, which would wrap: the window is measured again, and the end is
// written in plain lines.
func TestDriveScreenFinishedInANarrowedWindowDrawsNoWideRegion(t *testing.T) {
	s, out, setCols, _ := narrowScreen(t)
	narrowOpen(t, s, out)
	mark := len(out.String())
	setCols(15)
	s.resized()
	s.finish()
	// The cursor the board's frames hid is shown again on every way out.
	after := strings.Replace(out.String()[mark:], "\x1b[?25h", "", 1)
	if strings.Contains(after, "stop all") {
		t.Fatalf("the end drew the region at the old width in a 15-column window:\n%q", after)
	}
	if strings.Contains(after, "\x1b[") {
		t.Fatalf("the end in a 15-column window wrote escapes:\n%q", after)
	}
}

// TestDriveScreenNarrowedBelowTwentyColumnsKeepsAHeldStandardErrorLine: a
// standard-error write with no line end, held for its end while the region
// stood, is printed and logged when a narrowing below 20 columns ends the
// region, as the drive's end prints and logs it; never dropped.
func TestDriveScreenNarrowedBelowTwentyColumnsKeepsAHeldStandardErrorLine(t *testing.T) {
	s, out, setCols, advance := narrowScreen(t)
	var log lockedBuffer
	s.log = &log
	narrowOpen(t, s, out)
	const held = "a notice the harness wrote with no line end"
	if !s.takeStderr([]byte(held)) {
		t.Fatal("premise: the region took no standard error")
	}
	if strings.Contains(out.String(), held) {
		t.Fatalf("premise: the part was printed before its end:\n%q", out.String())
	}
	setCols(15)
	s.resized()
	advance(drivescreen.ResizeSettle + time.Millisecond)
	s.tick()
	s.finish()
	if !strings.Contains(out.String(), held) {
		t.Fatalf("the held standard-error part was never printed:\n%q", out.String())
	}
	if !strings.Contains(log.String(), held) {
		t.Fatalf("the held standard-error part was never logged:\n%s", log.String())
	}
}

// TestDriveScreenSayMasksItsLine: a line the drive says is masked by the
// screen whoever composed it, so a control code in it reaches neither plain
// output nor the log.
func TestDriveScreenSayMasksItsLine(t *testing.T) {
	var out, log bytes.Buffer
	s := &driveScreen{out: &out, log: &log, model: &drivescreen.Model{}, now: time.Now}
	s.plain = drivescreen.Plain{Model: s.model}
	s.say("the harness is proven \x1b]0;owned\x07again \x1b[2J")
	for name, b := range map[string]string{"output": out.String(), "log": log.String()} {
		if strings.ContainsAny(b, "\x1b\x07") || !strings.Contains(b, "the harness is proven") {
			t.Fatalf("the %s holds the line unmasked: %q", name, b)
		}
	}
}

// TestDriveScreenSpacesItsWritesAndHoldsAResize: no two writes of the region
// come closer than drivescreen.DrawGap, and after a window change nothing is
// drawn until the size has held for drivescreen.ResizeSettle, a second change
// restarting the wait; the repaint is then drawn at the new width.
func TestDriveScreenSpacesItsWritesAndHoldsAResize(t *testing.T) {
	s, out, setCols, advance := narrowScreen(t)
	s.mu.Lock()
	s.drawGap = drivescreen.DrawGap
	s.mu.Unlock()
	narrowOpen(t, s, out)
	at := yoursAt
	stage := func(name string) {
		s.event(loop.DriveEvent{At: at, Kind: loop.EventStageStarted, Issue: "iss-2611271403520417", Run: "run-2611280849156220", Lane: "lane-3",
			Stage: name, Round: 1, Sentence: "started " + name})
	}
	wrote := func(step string, want bool) {
		t.Helper()
		n := len(out.String())
		defer func() { out.mark = n }()
		if got := n > out.mark; got != want {
			t.Fatalf("%s: wrote %v, want %v", step, got, want)
		}
	}
	out.mark = len(out.String())
	ms := time.Millisecond
	advance(40 * ms)
	stage("worktree")
	wrote("40ms after the first write", false)
	advance(60 * ms)
	s.tick()
	wrote("once the gap has passed", true)
	advance(100 * ms)
	setCols(60)
	s.resized()
	advance(100 * ms)
	stage("brief")
	wrote("100ms into a window change", false)
	advance(100 * ms)
	setCols(70)
	s.resized()
	advance(150 * ms)
	s.tick()
	wrote("150ms after a second change", false)
	advance(200 * ms)
	s.tick()
	wrote("once the second change has held", true)
	s.mu.Lock()
	cols := s.frame.Cols
	s.mu.Unlock()
	if cols != 70 {
		t.Fatalf("the repaint is drawn at %d columns, want the window's 70", cols)
	}
	stage("implement")
	wrote("at once after the repaint", false)
	advance(100 * ms)
	s.tick()
	wrote("a gap after the repaint", true)
}

// The loop's recordings of a lane set aside and tried again under its run:
// set aside at its landing (loop's TestARetriedSetAsideLaneIsWorkedUnderItsRun),
// which lands next with no work between, and set aside before its
// implementer's stage (loop's TestARetriedSetAsideLaneWorksItsStagesUnderItsRun),
// which works its stages before it lands.
const (
	retryAtLanding = "drive-retry-set-aside.jsonl"
	retryWithWork  = "drive-retry-set-aside-work.jsonl"
)

// retryRecording is the loop's recording name, from the set-aside on, as
// events of the run of issue: the screen's tests replay what the loop sends
// for a retry.
func retryRecording(t *testing.T, name, issue, run, lane string) []loop.DriveEvent {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "core", "implement", "loop", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var out []loop.DriveEvent
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var r struct {
			Kind, Stage, Role string
			Round, PR         int
			Quiet             bool
		}
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("line %d of the recording: %v", i+1, err)
		}
		out = append(out, loop.DriveEvent{At: yoursAt.Add(time.Duration(10+i) * time.Minute), Kind: r.Kind, Issue: issue, Run: run, Lane: lane,
			Stage: r.Stage, Round: r.Round, Role: r.Role, Quiet: r.Quiet, PR: r.PR, Cause: "it was blocked", Sentence: r.Kind + " " + r.Stage})
	}
	if len(out) == 0 || out[0].Kind != loop.EventSetAside {
		t.Fatalf("the recording does not begin with the set-aside: %+v", out)
	}
	return out
}

// boardRowText is the board's row of the run of issue as the region draws it
// now, "" where the board has none.
func boardRowText(s *driveScreen, issue string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	short := s.frame.ShortID(&s.model.IDs, issue)
	for _, l := range s.regionLines(s.now()) {
		var b strings.Builder
		for _, sp := range l {
			b.WriteString(sp.Text)
		}
		if text := strings.TrimSpace(b.String()); strings.Contains(text, short+"  ") {
			return text
		}
	}
	return ""
}

// sgrRe is a style escape, which a painted row carries between its spans.
var sgrRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

// unstyled is s with its style escapes taken out.
func unstyled(s string) string { return sgrRe.ReplaceAllString(s, "") }

// replayRetry opens the lane of narrowOpen and replays the loop's retry
// recording name onto s up to the event that stop names ("" for all of it),
// checking the card has the lane at each of the retried lane's loud work
// events. It returns how much of out stood when the set-aside was printed,
// and how many work events the card was checked at.
func replayRetry(t *testing.T, s *driveScreen, out *markedBuffer, name, stop string) (mark, cards int) {
	t.Helper()
	const issue, run, lane = "iss-2611271403520417", "run-2611280849156220", "lane-3"
	narrowOpen(t, s, out)
	for i, e := range retryRecording(t, name, issue, run, lane) {
		if e.Kind == stop {
			break
		}
		s.event(e)
		if i == 0 {
			mark = len(out.String())
			continue
		}
		if e.Kind == loop.EventLanded || e.Quiet {
			continue
		}
		s.mu.Lock()
		current := s.model.Current()
		s.mu.Unlock()
		if current == nil || current.Issue != issue {
			t.Fatalf("no card for the lane tried again at its %s %s", e.Kind, e.Stage)
		}
		cards++
	}
	return mark, cards
}

// TestDriveScreenPrintsARetriedLanesOutcomeLive: a lane set aside at its
// landing and tried again under its run, as the loop sends it, lands with no
// work between, and its landing is drawn live as its row of the board.
func TestDriveScreenPrintsARetriedLanesOutcomeLive(t *testing.T) {
	s, out, _, _ := narrowScreen(t)
	mark, _ := replayRetry(t, s, out, retryAtLanding, "")
	want := boardRowText(s, "iss-2611271403520417")
	if !strings.Contains(want, "landed") {
		t.Fatalf("premise: the run's row is not the landing:\n%s", want)
	}
	if after := unstyled(out.String()[mark:]); !strings.Contains(after, want) {
		t.Fatalf("the retried lane's landing was not printed live:\nwant\n%s\nin\n%q", want, after)
	}
}

// TestDriveScreenHasTheCardOfARetriedLaneWhileItWorks: a lane set aside
// before its implementer's stage and tried again under its run, as the loop
// sends it, has the card at each of its stages' work, and its landing is
// drawn live as its row of the board.
func TestDriveScreenHasTheCardOfARetriedLaneWhileItWorks(t *testing.T) {
	s, out, _, _ := narrowScreen(t)
	mark, cards := replayRetry(t, s, out, retryWithWork, "")
	if cards == 0 {
		t.Fatalf("premise: the recording %s holds no work between the set-aside and the landing", retryWithWork)
	}
	want := boardRowText(s, "iss-2611271403520417")
	if !strings.Contains(want, "landed") {
		t.Fatalf("premise: the run's row is not the landing:\n%s", want)
	}
	if after := unstyled(out.String()[mark:]); !strings.Contains(after, want) {
		t.Fatalf("the retried lane's landing was not printed live:\nwant\n%s\nin\n%q", want, after)
	}
}

// TestDriveScreenPrintsARetriedLanesHandBackLive: a lane set aside, tried
// again under its run and then handed back has the card while it works, and
// its hand-back is counted live among the person's on the board, which keeps
// no row for a hand-back.
func TestDriveScreenPrintsARetriedLanesHandBackLive(t *testing.T) {
	s, out, _, _ := narrowScreen(t)
	mark, cards := replayRetry(t, s, out, retryWithWork, loop.EventLanded)
	if cards == 0 {
		t.Fatalf("premise: the recording %s holds no work before the landing", retryWithWork)
	}
	s.event(loop.DriveEvent{At: yoursAt.Add(2 * time.Hour), Kind: loop.EventHandedBack, Issue: "iss-2611271403520417", Run: "run-2611280849156220",
		Lane: "lane-3", Cause: "it needs a decision", Ask: "decide the count", Command: "abcd iss-2611271403520417", Acts: true, Sentence: "handed back"})
	s.mu.Lock()
	yours := s.model.Counts().Yours
	s.mu.Unlock()
	if after := unstyled(out.String()[mark:]); yours != 1 || boardRowText(s, "iss-2611271403520417") != "" {
		t.Fatalf("the retried lane's hand-back was not counted live (%d yours), or is a row:\n%q", yours, after)
	}
}

// TestDriveScreenKeepsTheRunsLinesInTheLogUnderTheBoard: where the board is
// drawn, a note of a run and a line the drive says go to the log alone, which
// `l` opens, and never above the board; plain output still prints each.
func TestDriveScreenKeepsTheRunsLinesInTheLogUnderTheBoard(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	const note, said = "run-2612030000000001 lane-1: landing prepared at 1a2b3c4", "abcd drain --drive: the probe asks whether the account is alive"
	var out, log lockedBuffer
	s := regionScreen(&out, &log, 80, 24)
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventNote, Run: "run-2612030000000001", Lane: "lane-1", Sentence: note})
	s.say(said)
	got := out.String()
	s.finish()
	for _, line := range []string{note, said} {
		if strings.Contains(got, line) {
			t.Fatalf("the line %q was printed above the board:\n%q", line, got)
		}
		if !strings.Contains(log.String(), line) {
			t.Fatalf("the log does not keep %q:\n%s", line, log.String())
		}
	}
	var plain, plainLog bytes.Buffer
	p := &driveScreen{out: &plain, log: &plainLog, model: &drivescreen.Model{}, now: time.Now}
	p.plain = drivescreen.Plain{Model: p.model}
	p.say(said)
	if !strings.Contains(plain.String(), said) {
		t.Fatalf("plain output does not print the drive's line:\n%q", plain.String())
	}
}

// TestDriveScreenLogsTheWholeNoteItSaysWithoutHostWords: a note whose words
// written for a host session the loop left out of its line (Full keeps it
// whole) is printed without them, and the log keeps the whole note.
func TestDriveScreenLogsTheWholeNoteItSaysWithoutHostWords(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	var out, log lockedBuffer
	s := regionScreen(&out, &log, 80, 24)
	t.Cleanup(s.finish)
	const whole = "run-2612030000000001 is left as it stands; `abcd implement step --run run-2612030000000001` claims it"
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventNote, Run: "run-2612030000000001", Sentence: "run-2612030000000001 is left as it stands",
		Detail: "`abcd implement step --run run-2612030000000001` claims it", Host: true, Full: whole})
	if strings.Contains(out.String(), "implement step") {
		t.Fatalf("the host session's words were printed:\n%q", out.String())
	}
	if !strings.Contains(log.String(), whole) {
		t.Fatalf("the log does not keep the whole note:\n%s", log.String())
	}
}

// TestDriveScreenTickReadsNoPackageSeamAndEndsAtFinish: a screen's tick reads
// the draw gap, the ticks switch and the window's size as the screen took them
// when it was made, never the package's seams, which a test may restore while
// a tick of another screen runs; and once finish returns no tick is armed
// (iss-2612081134254672). Run under -race, the write below races a tick that
// reads the seam.
func TestDriveScreenTickReadsNoPackageSeamAndEndsAtFinish(t *testing.T) {
	wasGap, wasTicks, wasSize := driveDrawGap, driveScreenTicks, driveTermSize
	t.Cleanup(func() { driveDrawGap, driveScreenTicks, driveTermSize = wasGap, wasTicks, wasSize })
	ticked := make(chan struct{}, 1)
	size := func(io.Writer) (int, int) {
		select {
		case ticked <- struct{}{}:
		default:
		}
		return 80, 24
	}
	driveDrawGap, driveScreenTicks, driveTermSize = 0, true, size
	s := regionScreen(io.Discard, io.Discard, 80, 24)
	s.mu.Lock()
	s.scheduleLocked(time.Millisecond)
	s.mu.Unlock()
	// The seams are restored while the tick may be running.
	driveDrawGap, driveScreenTicks, driveTermSize = wasGap, wasTicks, size
	select {
	case <-ticked:
	case <-time.After(5 * time.Second):
		t.Fatal("the screen never ticked")
	}
	s.finish()
	s.mu.Lock()
	armed := s.timer != nil
	s.mu.Unlock()
	if armed {
		t.Fatal("a tick is still armed after finish")
	}
}
