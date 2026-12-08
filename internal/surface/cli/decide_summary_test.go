package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labDecisions is the CLI output lab's decisions as at Friday 4 Dec 2026,
// newest first: 114 this week, 599 in November, 901 earlier.
func labDecisions() []decisions.Decision {
	ds := []decisions.Decision{{ID: "dcn-2612040946459832", Date: "2026-12-04", Text: "2026-12-04 — v0.18.1 release run failed"}}
	add := func(n int, date string) {
		for range n {
			ds = append(ds, decisions.Decision{ID: "dcn-1", Date: date, Text: date + " — x"})
		}
	}
	add(113, "2026-11-30")
	add(599, "2026-11-29")
	add(900, "2026-10-01")
	add(1, "not a date")
	return ds
}

var labNow = time.Date(2026, 12, 4, 17, 0, 0, 0, time.UTC)

// TestDecideSummaryIsTheApprovedLayout: bare `abcd decide` at 52 columns is
// the approved mock (Design labs, CLI output, decide), the same at 40, and
// its newest decision's date grey in colour.
func TestDecideSummaryIsTheApprovedLayout(t *testing.T) {
	m := decideSummary(labDecisions(), 137, labNow)
	want := []string{
		"",
		"  abcd decide",
		"",
		"  1,614 decisions",
		"     ├─ This week               114",
		"     ├─ November                599",
		"     └─ Earlier                 901",
		"  137 ADRs",
		"",
		"  v0.18.1 release run failed",
		"  4 Dec · newest",
		"",
		"  Run abcd decide --list",
	}
	sameLines(t, "decide at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "decide at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	if c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16}); c[10] != "  \x1b[2m4 Dec · newest\x1b[0m" || c[7] != "  \x1b[1m137\x1b[0m ADRs" {
		t.Errorf("the colour render:\n%q", c)
	}
}

// TestDecidePeriodsFollowTheCalendar: a week starts on Monday, the rest of
// this month and last month are named, and a long newest decision is cut at
// a word to the table above it; another year's date carries its year.
func TestDecidePeriodsFollowTheCalendar(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC) // a Sunday
	ds := []decisions.Decision{
		{Date: "2026-12-14", Text: "2026-12-14 — a decision long enough to run well past the table it sits under"},
		{Date: "2026-12-13"}, {Date: "2026-11-02"}, {Date: "2026-10-31"},
	}
	var got []string
	for _, g := range decidePeriods(ds, now) {
		got = append(got, g.Label+"="+summary.Count(g.Count))
	}
	if strings.Join(got, " ") != "This week=1 December=1 November=1 Earlier=1" {
		t.Errorf("the periods: %v", got)
	}
	lines := summary.Render(decideSummary(ds, 0, now), summary.Frame{Width: 52, Mode: term.Mono})
	if lines[10] != "  a decision long enough to run…" || lines[11] != "  14 Dec · newest" {
		t.Errorf("the newest decision:\n%s", strings.Join(lines, "\n"))
	}
	if shortDate("2025-03-01", now) != "1 Mar 2025" {
		t.Errorf("another year's date: %q", shortDate("2025-03-01", now))
	}
}

// TestDecideListFront: through the front door bare decide is the summary,
// --list one row per decision, --json the same listing either way, and
// --list refuses an operand or --adr.
func TestDecideListFront(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	decisionsRepo(t)
	runCLI(t, "decide", "the board keeps its last row on an empty ledger")
	bare := string(runCLI(t, "decide"))
	for _, want := range []string{"\n  abcd decide\n\n  1 decision\n", "This week", "\n  0 ADRs\n", "\n  the board keeps its last row", "\n  Run abcd decide --list\n"} {
		if !strings.Contains(bare, want) {
			t.Errorf("bare decide lacks %q:\n%s", want, bare)
		}
	}
	list := string(runCLI(t, "decide", "--list"))
	if !strings.HasPrefix(list, "\n  abcd decide list\n\n  1 decision\n\n  dcn-") || !strings.Contains(list, "the board keeps its last") {
		t.Errorf("decide --list:\n%s", list)
	}
	if a, b := runCLI(t, "decide", "--json"), runCLI(t, "decide", "--list", "--json"); !bytes.Equal(a, b) {
		t.Errorf("--list changes the payload:\n%s\n---\n%s", a, b)
	}
	for _, args := range [][]string{{"decide", "--list", "a decision as a sentence"}, {"decide", "--list", "--adr", "a title"}} {
		var stdout, stderr bytes.Buffer
		if code := Run(args, &stdout, &stderr); code != 2 {
			t.Errorf("%v exited %d:\n%s%s", args, code, stdout.String(), stderr.String())
		}
	}
}

// TestDecideListTakesNoReviewOrRecordingFlag: --list lists, so beside
// --reviewed, which marks a decision, or a recording's flags, it is a flag
// conflict, refused before anything is read or written.
func TestDecideListTakesNoReviewOrRecordingFlag(t *testing.T) {
	root := decisionsRepo(t)
	before := folderState(t, root)
	for _, args := range [][]string{
		{"decide", "--list", "--reviewed", "dcn-2612010000000001"},
		{"decide", "--list", "--door", "one-way"},
		{"decide", "--list", "--file", "go.mod"},
	} {
		code, env, out := codedRefusal(t, args...)
		if code != 2 || env.Code != "usage/flag-conflict" || !strings.Contains(out, "--list") {
			t.Errorf("abcd %s: exit %d code %q, want 2 and usage/flag-conflict naming --list:\n%s", strings.Join(args, " "), code, env.Code, out)
		}
	}
	if after := folderState(t, root); !sameFolder(before, after) {
		t.Errorf("a refused --list wrote to the folder")
	}
}
