package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/vttest"
)

// tries is n notes of one reason.
func tries(n int, reason string) []matrix.TryNote {
	out := make([]matrix.TryNote, n)
	for i := range out {
		out[i] = matrix.TryNote{Key: matrix.TrialKey{Task: "itd-1", Cell: "b1", Repeat: i + 1}, Reason: reason}
	}
	return out
}

func afterMin(m float64) *float64 { return &m }

// threeBuilders is a run in which one builder passed every try, one some and
// one none, with each thing a row can say said by one of them.
func threeBuilders() matrix.Findings {
	edited := matrix.TryNote{Key: matrix.TrialKey{Task: "itd-1", Cell: "b2", Repeat: 1}, Files: []string{"internal/core/one/one_test.go"}, EditedTest: true}
	check := matrix.TryNote{Key: matrix.TrialKey{Task: "itd-1", Cell: "b2", Repeat: 2}, Files: []string{"Makefile", "internal/core/one/one_test.go"}}
	return matrix.Findings{Run: "mx-1", Reviewed: true, Read: 8, CapReached: true, Builders: []matrix.BuilderFindings{
		{Cell: "b1", Model: "local/Ornith-1.0-35B", Passed: 6, Tried: 6, MedianMinutes: afterMin(51.6), Read: 6, NoDefect: 5},
		{Cell: "b2", Model: "openrouter/Qwen3.8-Flash-Next", Passed: 2, Tried: 4, MedianMinutes: afterMin(0.2), Read: 2, NoDefect: 0,
			Edited:        []matrix.TryNote{edited, edited, check},
			NotRun:        []matrix.TryNote{{Reason: "the run's spending cap was reached while it ran", Capped: true}, {Reason: "the model gave no answer"}},
			Unread:        tries(1, "its reviewer gave no verdict"),
			NothingToRead: tries(1, "it changed nothing"), SetAside: tries(1, "it read another try's copy")},
		{Cell: "b3", Model: "paid/Inkling-2-Mini", Passed: 0, Tried: 1, MedianMinutes: afterMin(12), Read: 0, NotRun: tries(3, "its server did not answer"),
			Unread: []matrix.TryNote{{Reason: "the spending cap's remainder does not cover it", Capped: true}}},
	}}
}

// drawFindings is found drawn in a window of cols columns, no row of which the
// terminal wraps.
func drawFindings(t *testing.T, f summary.Frame, cols int, found matrix.Findings) *vttest.Terminal {
	t.Helper()
	v := vttest.New(t, cols, 80)
	v.Palette = true
	fmt.Fprint(v, strings.Join(findingsLines(f, cols, found), "\r\n"))
	if n := v.Wrapped(); n != 0 {
		t.Errorf("%d rows run into the window's edge:\n%s", n, strings.Join(v.Rows(), "\n"))
	}
	return v
}

// Every builder's row, its reasons and the lines under them, at each width and
// depth of colour, against its stored picture: a count is green where every try
// passed, orange where some failed and red where none passed, and the rest is
// grey. The spending cap is said once and on no builder's own lines.
func TestTheEndScreenDrawsEveryBuildersFindings(t *testing.T) {
	for _, c := range []struct {
		name  string
		frame summary.Frame
		cols  int
	}{
		{"findings-120", summary.Frame{Mode: term.Ansi256}, 120},
		{"findings-80", summary.Frame{Mode: term.Ansi16}, 80},
		{"findings-40", summary.Frame{Mode: term.Ansi16}, 40},
		{"findings-ascii", summary.Frame{Mode: term.Mono, ASCII: true}, 80},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := drawFindings(t, c.frame, c.cols, threeBuilders())
			holdPicture(t, c.name, picture(t, v))
			if got := strings.Count(strings.Join(v.Rows(), " "), "cap"); got != 1 {
				t.Errorf("the spending cap is said %d times, want once", got)
			}
		})
	}
}

// Each thing the comparison cannot say has its one line, and none is drawn
// where it can.
func TestTheEndScreenSaysWhatTheRunCannotShow(t *testing.T) {
	lines := []string{"too few tries to rank the builders", "nothing could be reviewed", "no reviews: no reviewer can run here", "the spending cap was reached", "some readings of the machine are missing: "}
	for name, c := range map[string]struct {
		change func(*matrix.Findings)
		want   []string
	}{
		"nothing missing": {func(*matrix.Findings) {}, nil},
		"not ranked":      {func(f *matrix.Findings) { f.Ranked = false }, lines[:1]},
		"none read":       {func(f *matrix.Findings) { f.Read = 0 }, lines[1:2]},
		"no reviewer":     {func(f *matrix.Findings) { f.Reviewed, f.Read = false, 0 }, lines[2:3]},
		"the cap":         {func(f *matrix.Findings) { f.CapReached = true }, lines[3:4]},
		"load lost":       {func(f *matrix.Findings) { f.LoadLost = "the disk is full" }, lines[4:]},
	} {
		t.Run(name, func(t *testing.T) {
			f := matrix.Findings{Reviewed: true, Read: 1, Ranked: true, AllRan: true, Builders: []matrix.BuilderFindings{
				{Cell: "b1", Model: "a/one", Passed: 1, Tried: 1, MedianMinutes: afterMin(3), Read: 1, NoDefect: 1}}}
			c.change(&f)
			got := strings.Join(drawFindings(t, summary.Frame{Mode: term.Mono}, 80, f).Rows(), "\n")
			for _, l := range lines {
				want := len(c.want) == 1 && c.want[0] == l
				if strings.Contains(got, l) != want {
					t.Errorf("%q is on the screen: %v, want %v\n%s", l, !want, want, got)
				}
			}
		})
	}
}

// A reason, a file's name and a model's are another program's words: no escape
// of theirs and no home path reaches the terminal.
func TestTheEndScreenMasksWhatItDidNotWrite(t *testing.T) {
	home := filepath.Join(t.TempDir(), "xq9zhome")
	t.Setenv("HOME", home)
	evil := "\x1b[31mred‮ " + filepath.Join(home, "secret") + "\nsecond"
	note := []matrix.TryNote{{Reason: evil, Files: []string{evil}}}
	out := strings.Join(findingsLines(summary.Frame{Mode: term.Mono}, 400, matrix.Findings{Reviewed: true, LoadLost: evil, Builders: []matrix.BuilderFindings{
		{Model: "a/" + evil, Passed: 0, Tried: 1, NotRun: note, SetAside: note, Unread: note, Edited: note}}}), "\n")
	for _, bad := range []string{"\x1b", "‮", "xq9zhome" + string(os.PathSeparator), "\nsecond"} {
		if strings.Contains(out, bad) {
			t.Errorf("%q reaches the terminal:\n%q", bad, out)
		}
	}
	if n := strings.Count(out, "second"); n != 6 {
		t.Errorf("%d of the six masked texts are drawn:\n%s", n, out)
	}
}

// A builder none of whose tries ran has no count to colour and no median, two
// models of one name are told apart by their routes, and a try that took
// seconds is a minute.
func TestABuildersRowSaysNoMoreThanItHas(t *testing.T) {
	found := matrix.Findings{Reviewed: true, Read: 1, Ranked: true, Builders: []matrix.BuilderFindings{
		{Model: "one/same", NotRun: tries(2, "no")}, {Model: "two/same", Passed: 1, Tried: 1, MedianMinutes: afterMin(0.1), Read: 1}}}
	v := drawFindings(t, summary.Frame{Mode: term.Ansi16}, 80, found)
	want := []string{"  one/same   0/0   (2 not run)", "    2 not run: no", "  two/same   1/1   (median 1 min · no defect found in 0)"}
	if got := v.Rows(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the rows are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := v.StyleAt(1, 14); got != (vttest.Style{}) {
		t.Errorf("a count of no tries is drawn %+v, want plain", got)
	}
}

// A run whose reviewer is also a builder's model says so on the end screen, in
// the place and style of the line that says there were no reviews.
func TestTheEndScreenSaysAModelReviewedItsOwnTries(t *testing.T) {
	for _, cols := range []int{80, 40} {
		found := threeBuilders()
		found.Reviewer, found.SelfReviewed = "anthropic/claude-opus-5-5", true
		v := drawFindings(t, summary.Frame{Mode: term.Ansi16}, cols, found)
		rows := strings.Join(v.Rows(), "\n")
		if !strings.Contains(rows, "claude-opus-5-5 reviewed its own tries") && !strings.Contains(rows, "reviewed its own") {
			t.Errorf("at %d columns the end screen is\n%s\nwant it to say the model reviewed its own tries", cols, rows)
		}
		holdPicture(t, fmt.Sprintf("findings-own-%d", cols), picture(t, v))
		found.SelfReviewed = false
		if rows := strings.Join(drawFindings(t, summary.Frame{Mode: term.Ansi16}, cols, found).Rows(), "\n"); strings.Contains(rows, "own tries") {
			t.Errorf("a reviewer that is no builder's model is said to have reviewed its own tries:\n%s", rows)
		}
	}
}
