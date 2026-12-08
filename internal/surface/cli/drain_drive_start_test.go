package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/term"
)

// A drive's start in seven lines, the full plan on `?`, the header after the
// yes, and one log whose path is said once (spc-2611251805244246 step 2;
// itd-2611141610192096 criteria 1 and 5b).

// driveCols is the columns a line of the drive takes, counted as the drive
// counts them where a terminal may draw an ambiguous rune wide, the stricter
// count.
func driveCols(s string) int { return drivescreen.Frame{}.Columns(s) }

// pinDriveWindow pins the window the drive's lines are drawn for at cols
// columns by 24 rows, a terminal the drive may read and redraw in, in every
// look but plain. Key mode is refused, so no test enters it on whatever
// terminal the test runs under.
func pinDriveWindow(t *testing.T, cols int) {
	t.Helper()
	was, wasKeys := driveWindow, driveStartKeys
	t.Cleanup(func() { driveWindow, driveStartKeys = was, wasKeys })
	driveWindow = func(_ io.Writer, _ io.Reader, look string, _ func(string) string) (int, int, bool, bool) {
		return cols, 24, true, look != drivescreen.LookPlain.String()
	}
	driveStartKeys = func(io.Reader, term.Hooks) (driveKeys, error) { return nil, errors.New("no key mode in a test") }
}

// driveTerminalEnv makes the drive's environment a UTF-8 terminal's: the
// locale, TERM, and colour unless mono is asked.
func driveTerminalEnv(t *testing.T, mono bool) {
	t.Helper()
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("TERM", "xterm-256color")
	// The depth is TERM's alone, as on CI: a truecolor terminal the tests run in
	// is not the one they draw at.
	t.Setenv("COLORTERM", "")
	t.Setenv("NO_COLOR", "")
	if mono {
		t.Setenv("NO_COLOR", "1")
	}
}

// pinDriveStart pins what the header names: the issues the drain counts
// eligible (n, or a count that cannot be read where n is below zero) and the
// instant the log opens.
func pinDriveStart(t *testing.T, n int, at time.Time) {
	t.Helper()
	wasEligible, wasClock := driveEligible, driveLogClock
	t.Cleanup(func() { driveEligible, driveLogClock = wasEligible, wasClock })
	driveEligible = func(string, time.Time) (int, error) {
		if n < 0 {
			return 0, errors.New("no rule")
		}
		return n, nil
	}
	driveLogClock = func() time.Time { return at }
}

// driveLogText is the drive's one log as one text, each line's stamp cut: where
// a drive started with --yes keeps the full plan it showed nobody.
func driveLogText(t *testing.T, repo string) string {
	t.Helper()
	return strings.Join(driveLogLines(t, repo), "\n")
}

// startShown is what a drive printed up to its first question, the question
// included, line by line.
func startShown(t *testing.T, out string) []string {
	t.Helper()
	before, _, asked := strings.Cut(out, drivescreen.Question)
	if !asked {
		t.Fatalf("the question was not asked:\n%s", out)
	}
	lines := strings.Split(before, "\n")
	lines[len(lines)-1] = drivescreen.Question
	return lines
}

// planLabels are the labels of the full plan every typed start has.
var planLabels = []string{"cap", "estimate", "bound", "drain", "restart", "holds", "review", "runner", "route",
	"profile", "gates", "first", "settings", "updates", "releases", "stop"}

func TestDriveStartIsAtMostSevenLinesAndNoneWraps(t *testing.T) {
	for _, cols := range []int{50, 80} {
		t.Run(fmt.Sprint(cols), func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			withTerminal(t)
			pinDriveWindow(t, cols)
			out, err := runCLIPipedStdin(t, "n\n", "drain", "--drive")
			if err != nil {
				t.Fatalf("a no is no failure: %v\n%s", err, out)
			}
			lines := startShown(t, string(out))
			if len(lines) > 7 {
				t.Fatalf("the start is %d lines:\n%s", len(lines), strings.Join(lines, "\n"))
			}
			for _, l := range lines {
				if driveCols(l) >= 50 {
					t.Errorf("a line of %d columns: %q", driveCols(l), l)
				}
			}
			if lines[0] != "abcd drain --drive: works through the issues" {
				t.Errorf("the start's heading: %q", lines[0])
			}
			if strings.Contains(string(out), "  cap:") {
				t.Errorf("the start shows the full plan unasked:\n%s", out)
			}
			if w.terminalCalls != 0 {
				t.Fatal("a no starts nothing")
			}
			noDrainBegun(t, w.repo)
		})
	}
}

func TestDriveStartQuestionMarkShowsTheFullPlanAndAsksAgain(t *testing.T) {
	for _, cols := range []int{50, 80} {
		t.Run(fmt.Sprint(cols), func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			withTerminal(t)
			pinDriveWindow(t, cols)
			out, err := runCLIPipedStdin(t, "?\ny\n", "drain", "--drive")
			if err != nil {
				t.Fatalf("drive: %v\n%s", err, out)
			}
			text := string(out)
			if got := strings.Count(text, drivescreen.Question); got != 2 {
				t.Fatalf("the question is asked %d times, want twice:\n%s", got, text)
			}
			_, rest, _ := strings.Cut(text, drivescreen.Question)
			plan, _, _ := strings.Cut(rest, drivescreen.Question)
			for _, label := range planLabels {
				if !strings.Contains(plan, "\n  "+label+":") {
					t.Errorf("the full plan has no %q line:\n%s", label, plan)
				}
			}
			for _, l := range strings.Split(plan, "\n") {
				if driveCols(l) >= cols {
					t.Errorf("a plan line of %d columns at %d: %q", driveCols(l), cols, l)
				}
			}
			if w.terminalCalls != 1 {
				t.Fatalf("y after the plan starts the drive: %d calls", w.terminalCalls)
			}
		})
	}
}

func TestDriveStartDashYesPrintsTheSixLinesAndNoQuestion(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	pinDriveWindow(t, 50)
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	lines := strings.Split(out.String(), "\n")
	for i, want := range []string{"abcd drain --drive: works through the issues", "  lanes    ", "  ends     ", "  runs on  ", "  review   ", "  first    "} {
		if i >= len(lines) || !strings.HasPrefix(lines[i], want) {
			t.Fatalf("line %d of the start is not %q:\n%s", i+1, want, out.String())
		}
	}
	if len(lines) > 6 && strings.HasPrefix(lines[6], "  ") {
		t.Errorf("--yes prints more than the six lines:\n%s", out.String())
	}
	if strings.Contains(out.String()+errb.String(), "Start?") || strings.Contains(out.String(), "  cap:") {
		t.Errorf("--yes asks nothing and shows no full plan:\n%s", out.String())
	}
	if w.terminalCalls != 1 {
		t.Fatalf("the scripted yes starts the drive: %d calls", w.terminalCalls)
	}
}

func TestDriveLogHoldsTheFullPlanWhicheverWayTheDriveStarted(t *testing.T) {
	for _, c := range []struct {
		name, stdin string
		args        []string
	}{
		{"scripted", "", []string{"drain", "--drive", "--yes"}},
		{"asked", "y\n", []string{"drain", "--drive"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			withTerminal(t)
			pinDriveWindow(t, 50)
			if out, err := runCLIPipedStdin(t, c.stdin, c.args...); err != nil || w.terminalCalls != 1 {
				t.Fatalf("drive: %v, %d calls\n%s", err, w.terminalCalls, out)
			}
			logged := driveLogLines(t, w.repo)
			if logged[0] != "abcd drain --drive works through this repository's issues with no further input:" {
				t.Fatalf("the log does not open on the full plan:\n%s", strings.Join(logged, "\n"))
			}
			text := strings.Join(logged, "\n")
			for _, label := range planLabels {
				if !strings.Contains(text, "\n  "+label+":") {
					t.Errorf("the log's plan has no %q line:\n%s", label, text)
				}
			}
			if strings.Count(text, logged[0]) != 1 {
				t.Errorf("the plan is in the log once:\n%s", text)
			}
		})
	}
}

// TestDriveLogPathIsSaidOnceInTwoLinesAtFiftyAndOneAtEighty: the path is said
// once after the yes, under the header, in two lines where the window cannot
// hold it in one.
func TestDriveLogPathIsSaidOnceInTwoLinesAtFiftyAndOneAtEighty(t *testing.T) {
	for _, cols := range []int{50, 80} {
		t.Run(fmt.Sprint(cols), func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			driveTerminalEnv(t, false)
			pinDriveWindow(t, cols)
			var out, errb strings.Builder
			if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			logs, err := filepath.Glob(filepath.Join(w.repo, ".abcd", ".work.local", "logs", "drain-drive-*.log"))
			if err != nil || len(logs) != 1 {
				t.Fatalf("want one drive log, found %v (%v)", logs, err)
			}
			name := filepath.Base(logs[0])
			text := out.String() + errb.String()
			if got := strings.Count(text, name); got != 1 {
				t.Fatalf("the log's name is said %d times:\n%s", got, text)
			}
			lines := strings.Split(out.String(), "\n")
			i := 0
			for i < len(lines) && !strings.Contains(lines[i], name) {
				i++
			}
			first, said := i, lines[i:i+1]
			switch {
			case i == len(lines):
				t.Fatalf("the path is not said:\n%s", out.String())
			case cols == 50:
				if i == 0 || lines[i-1] != "log .abcd/.work.local/logs/" || lines[i] != "    "+name {
					t.Fatalf("at 50 columns the path is not said in two lines:\n%s", out.String())
				}
				first, said = i-1, lines[i-1:i+1]
			default:
				if lines[i] != "log .abcd/.work.local/logs/"+name {
					t.Fatalf("at 80 columns the path is not said in one line:\n%s", out.String())
				}
			}
			if first == 0 || !strings.HasPrefix(lines[first-1], "abcd drain --drive · ") {
				t.Errorf("the path does not follow the header:\n%s", out.String())
			}
			for _, l := range said {
				if driveCols(l) >= cols {
					t.Errorf("a path line of %d columns: %q", driveCols(l), l)
				}
			}
		})
	}
}

func TestDriveLogIsOneWhenTheProofWaitedOutALimit(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	proofs, _ := limitedProof(t, 1, func(now time.Time) time.Time { return now.Add(3 * time.Hour) })
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if *proofs != 2 || w.terminalCalls != 1 {
		t.Fatalf("the proof waits and the loop starts: %d proofs, %d calls", *proofs, w.terminalCalls)
	}
	logged := strings.Join(driveLogLines(t, w.repo), "\n")
	if strings.Count(logged, "abcd drain --drive works through this repository's issues") != 1 {
		t.Errorf("the one log holds the plan once:\n%s", logged)
	}
	if !strings.Contains(logged, "rate limit") {
		t.Errorf("the one log holds the proof's wait:\n%s", logged)
	}
	if got := strings.Count(out.String()+errb.String(), "drain-drive-"); got != 1 {
		t.Errorf("the log's path is said %d times:\n%s%s", got, out.String(), errb.String())
	}
}

func TestDriveStartInAPipeIsTheSixLinesUncutAndNoLogo(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	name := strings.Repeat("p", 60) + "-end"
	if err := os.Remove(w.profile); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(abcdhome.Path(w.home, "profiles", name), 0o700); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	lines := strings.Split(out.String(), "\n")
	if len(lines) < 6 || lines[3] != "  runs on  claude, login "+name {
		t.Fatalf("a pipe gets the start uncut:\n%s", out.String())
	}
	if strings.Contains(strings.Join(lines[:6], "\n"), "…") {
		t.Errorf("a pipe's start is cut:\n%s", out.String())
	}
	if strings.Contains(out.String(), "\x1b") || strings.Contains(out.String(), "▀") {
		t.Errorf("a pipe gets a logo or an escape byte:\n%q", out.String())
	}
}

// TestDriveStartHeaderNamesTheEligibleIssuesAndTheClock: after the yes the
// header names the issues the drain counts eligible and the start's clock, at
// a terminal as the hour and minute and in a pipe and the log as the instant
// in UTC; a count that cannot be read is left out, never guessed.
func TestDriveStartHeaderNamesTheEligibleIssuesAndTheClock(t *testing.T) {
	at := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name     string
		cols, n  int
		want, in string
	}{
		{"terminal", 80, 9, "abcd drain --drive · 9 eligible · started 09:00", "abcd drain --drive - 9 eligible - started 2026-11-12T09:00:00Z"},
		{"pipe", 0, 1, "abcd drain --drive - 1 eligible - started 2026-11-12T09:00:00Z", "abcd drain --drive - 1 eligible - started 2026-11-12T09:00:00Z"},
		{"unread", 80, -1, "abcd drain --drive · started 09:00", "abcd drain --drive - started 2026-11-12T09:00:00Z"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			driveTerminalEnv(t, false)
			if c.cols > 0 {
				pinDriveWindow(t, c.cols)
			}
			pinDriveStart(t, c.n, at)
			var out, errb strings.Builder
			if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			if got := strings.Count("\n"+out.String(), "\n"+c.want+"\n"); got != 1 {
				t.Errorf("the header %q is said %d times:\n%s", c.want, got, out.String())
			}
			if logged := driveLogLines(t, w.repo); !slices.Contains(logged, c.in) {
				t.Errorf("the log has no header %q:\n%s", c.in, strings.Join(logged, "\n"))
			}
		})
	}
}

// TestDriveStartLogoIsDrawnWhereTheWindowHoldsIt: after the yes, at a UTF-8
// terminal, the logo the bare abcd prints stands above the header with abcd
// drain beside it, in colour as half blocks and with NO_COLOR as shade blocks
// with no escape byte; a window too narrow for it and a locale that is not
// UTF-8 draw none.
func TestDriveStartLogoIsDrawnWhereTheWindowHoldsIt(t *testing.T) {
	for _, c := range []struct {
		name       string
		cols       int
		mono, utf8 bool
		logo       bool
	}{
		{"colour at 50", 50, false, true, true},
		{"mono at 80", 80, true, true, true},
		{"mono at 50", 50, true, true, false},
		{"ascii at 80", 80, false, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			driveTerminalEnv(t, c.mono)
			if !c.utf8 {
				t.Setenv("LC_ALL", "C")
			}
			pinDriveWindow(t, c.cols)
			pinDriveStart(t, 3, time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC))
			var out, errb strings.Builder
			if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			lines := strings.Split(out.String(), "\n")
			header := slices.IndexFunc(lines, func(l string) bool {
				return strings.HasPrefix(l, "abcd drain --drive ") && strings.Contains(l, "3 eligible")
			})
			if header < 0 {
				t.Fatalf("no header:\n%s", out.String())
			}
			// The logo stands above the header; the drive's own lines below it name the command.
			named := slices.IndexFunc(lines[:header], func(l string) bool {
				return strings.Contains(l, driveLogoName) && !strings.HasPrefix(l, "abcd drain --drive")
			})
			if !c.logo {
				if named >= 0 || strings.Contains(out.String(), "▀") {
					t.Fatalf("a logo is drawn:\n%s", out.String())
				}
				return
			}
			if named < 0 || named >= header {
				t.Fatalf("no logo with %q beside it above the header:\n%s", driveLogoName, out.String())
			}
			for _, l := range lines[named:header] {
				if c.mono && strings.Contains(l, "\x1b") {
					t.Errorf("a mono logo row carries an escape byte: %q", l)
				}
				if !c.mono && !strings.Contains(l, "▀") {
					t.Errorf("a colour logo row is not half blocks: %q", l)
				}
			}
		})
	}
}

// spaced is s with each run of white space made one space, so a text the
// window wrapped reads as the text it wrapped.
func spaced(s string) string { return strings.Join(strings.Fields(s), " ") }

// TestDriveLogThatCannotBeOpenedLeavesTheFullPlanOnTheTerminal: with no log, what
// the yes covered is printed where the person reads it, --yes included, and the
// notice is wrapped to the window, never cut. A link where the folder belongs is
// no folder, and nothing is written through it.
func TestDriveLogThatCannotBeOpenedLeavesTheFullPlanOnTheTerminal(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plant func(t *testing.T, logs string) (elsewhere string)
	}{
		{"a file", func(t *testing.T, logs string) string {
			if err := os.WriteFile(logs, []byte("not a folder\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			return ""
		}},
		{"a link", func(t *testing.T, logs string) string {
			elsewhere := t.TempDir()
			if err := os.Symlink(elsewhere, logs); err != nil {
				t.Fatal(err)
			}
			return elsewhere
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			pinDriveWindow(t, 50)
			logs := filepath.Join(w.repo, ".abcd", ".work.local", "logs")
			if err := os.MkdirAll(filepath.Dir(logs), 0o700); err != nil {
				t.Fatal(err)
			}
			elsewhere := tc.plant(t, logs)
			var out, errb strings.Builder
			if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			text := out.String()
			if !strings.Contains(text, "  restart:  ") || !strings.Contains(text, "  releases: ") {
				t.Fatalf("with no log the full plan is not on the terminal:\n%s", text)
			}
			if !strings.Contains(spaced(text), spaced(driveLogUnopened)) {
				t.Fatalf("the notice that no log was opened is not whole:\n%s", text)
			}
			for _, l := range strings.Split(text, "\n") {
				if strings.HasPrefix(l, "abcd drain --drive: the drive's log") && driveCols(l) >= 50 {
					t.Errorf("the notice is a line of %d columns: %q", driveCols(l), l)
				}
			}
			if elsewhere != "" {
				if ents, err := os.ReadDir(elsewhere); err != nil || len(ents) != 0 {
					t.Fatalf("a log was written through the link: %v (%v)", ents, err)
				}
			}
		})
	}
}

// TestDriveLogLinkAtItsNameIsNotWrittenThrough: the log is made, never opened, so a
// link planted at the name it would take, to a file or to none, is passed over for
// the next free name, and what it points at is left as it was.
func TestDriveLogLinkAtItsNameIsNotWrittenThrough(t *testing.T) {
	for _, dangling := range []bool{false, true} {
		t.Run(fmt.Sprint("dangling ", dangling), func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			was := driveLogClock
			t.Cleanup(func() { driveLogClock = was })
			driveLogClock = func() time.Time { return time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC) }
			logs := filepath.Join(w.repo, ".abcd", ".work.local", "logs")
			if err := os.MkdirAll(logs, 0o700); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "elsewhere")
			if !dangling {
				if err := os.WriteFile(target, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(target, filepath.Join(logs, "drain-drive-20261112T090000Z.log")); err != nil {
				t.Fatal(err)
			}
			var out, errb strings.Builder
			if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			raw, err := os.ReadFile(target)
			switch {
			case dangling && !errors.Is(err, os.ErrNotExist):
				t.Fatalf("a file was made through the link: %q (%v)", raw, err)
			case !dangling && (err != nil || len(raw) != 0):
				t.Fatalf("the link's target was written: %q (%v)", raw, err)
			}
			raw, err = os.ReadFile(filepath.Join(logs, "drain-drive-20261112T090000Z-001.log"))
			if err != nil || !strings.Contains(string(raw), "abcd drain --drive works through this repository's issues") {
				t.Fatalf("the log did not take the next free name: %q (%v)", raw, err)
			}
			if !strings.Contains(out.String(), "drain-drive-20261112T090000Z-001.log") {
				t.Errorf("the path said is not the log written:\n%s", out.String())
			}
		})
	}
}

// TestDriveLogLevelAboveSwappedForALinkIsNotWrittenThrough: the drive proves each
// level of its log folder real and then opens the folder, and a level above logs
// swapped in between for a link to a directory of the same shape would carry the
// log into the directory the link names. The open walks down from the checkout's
// root and follows no link, so the swap is refused, nothing is written through
// it, and the drive says its log could not be opened.
func TestDriveLogLevelAboveSwappedForALinkIsNotWrittenThrough(t *testing.T) {
	for _, level := range []string{".abcd/.work.local", ".abcd"} {
		t.Run(level, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			swapped := filepath.Join(w.repo, filepath.FromSlash(level))
			elsewhere := t.TempDir()
			below := strings.TrimPrefix(strings.TrimPrefix(driveLogDir, level), "/")
			logs := filepath.Join(elsewhere, filepath.FromSlash(below))
			if err := os.MkdirAll(logs, 0o700); err != nil {
				t.Fatal(err)
			}
			was := driveLogOpening
			t.Cleanup(func() { driveLogOpening = was })
			driveLogOpening = func() {
				if err := os.Rename(swapped, swapped+".moved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(elsewhere, swapped); err != nil {
					t.Fatal(err)
				}
			}
			var out, errb strings.Builder
			// The rest of the drive reads the checkout through the link, so its
			// exit is not what this judges.
			_ = Run([]string{"drain", "--drive", "--yes"}, &out, &errb)
			made, err := os.ReadDir(logs)
			if err != nil || len(made) != 0 {
				t.Fatalf("a log was made through the link at %s: %v (%v)", level, made, err)
			}
			if !strings.Contains(spaced(out.String()), spaced(driveLogUnopened)) {
				t.Errorf("the drive did not say its log could not be opened:\n%s%s", out.String(), errb.String())
			}
		})
	}
}

// TestDriveLogIsOneThroughAResumingDrivesTriesAndTheWayBack: a start tried again
// and the way back to a kept copy say their lines through the drive's one log,
// whose path is said once (criterion 4b), not each through a log of its own. Each
// log the drive would open takes a new second, so no two share a name by chance.
func TestDriveLogIsOneThroughAResumingDrivesTriesAndTheWayBack(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fails int
		want  []string
	}{
		{"a start tried again", 1, []string{"could not start", "trying again in"}},
		{"the way back", 1 << 10, []string{"trying again in", "is restored from the kept copy"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := goBackWorld(t)
			w.recordTerminal(t)
			failingStarts(tc.fails)
			was := driveLogClock
			t.Cleanup(func() { driveLogClock = was })
			next := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
			driveLogClock = func() time.Time {
				next = next.Add(time.Second)
				return next
			}
			var out, errb strings.Builder
			if code := Run(resumeArgs(), &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			logged := driveLogText(t, w.repo)
			for _, s := range tc.want {
				if !strings.Contains(logged, s) {
					t.Errorf("the one log does not hold %q:\n%s", s, logged)
				}
			}
			if got := strings.Count(out.String()+errb.String(), "drain-drive-"); got != 1 {
				t.Errorf("the log's path is said %d times:\n%s%s", got, out.String(), errb.String())
			}
			// A resuming start has no plan, and its log still says what an
			// interrupt does in both cases.
			if !strings.Contains(logged, drivescreen.StopPlanLabel+": "+drivescreen.StopPlanText) {
				t.Errorf("a resuming start's log has no stop line:\n%s", logged)
			}
		})
	}
}

// TestDriveInterruptLineIsSaidOnceAfterTheYesInItsThreeWordings
// (spc-2611251808081374 step 3; dcn-2612022238189428): after the yes, under the
// log's path, one line says what an interrupt does, under 50 columns; its
// wording turns on whether keys are read, never on the look but for the plain
// look's second press, so a drive started in the plain look at a terminal is
// never told that one Ctrl-C stops after the lane. The log holds it too.
func TestDriveInterruptLineIsSaidOnceAfterTheYesInItsThreeWordings(t *testing.T) {
	for _, c := range []struct {
		name     string
		terminal bool
		args     []string
		want     string
	}{
		{"keys read", true, nil, drivescreen.InterruptKeys},
		{"high contrast", true, []string{"--accessible", "high-contrast"}, drivescreen.InterruptKeys},
		{"keys read in plain", true, []string{"--accessible", "plain"}, drivescreen.InterruptKeysPlain},
		{"no key read", false, nil, drivescreen.InterruptNoKeys},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			driveTerminalEnv(t, false)
			if c.terminal {
				pinDriveWindow(t, 80)
			}
			var out, errb strings.Builder
			if code := Run(append([]string{"drain", "--drive", "--yes"}, c.args...), &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			text := out.String() + errb.String()
			if got := strings.Count(text, c.want); got != 1 {
				t.Fatalf("the line %q is said %d times:\n%s", c.want, got, text)
			}
			if driveCols(c.want) >= 50 {
				t.Errorf("the line is %d columns: %q", driveCols(c.want), c.want)
			}
			for _, other := range []string{drivescreen.InterruptKeys, drivescreen.InterruptKeysPlain, drivescreen.InterruptNoKeys} {
				if other != c.want && strings.Contains(text, other) {
					t.Errorf("the drive also says %q:\n%s", other, text)
				}
			}
			lines := strings.Split(out.String(), "\n")
			i := slices.Index(lines, c.want)
			if i < 1 || !strings.Contains(lines[i-1], "drain-drive-") {
				t.Errorf("the line does not follow the log's path:\n%s", out.String())
			}
			if !strings.Contains(driveLogText(t, w.repo), c.want) {
				t.Errorf("the log does not hold the line:\n%s", driveLogText(t, w.repo))
			}
		})
	}
}
