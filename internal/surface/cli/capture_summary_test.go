package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// sameLines fails unless got is want, line for line.
func sameLines(t *testing.T, what string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n--- got\n%s\n--- want\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// labIssues is a ledger holding the CLI output lab's open counts: 83 major,
// 1,406 minor, 128 nitpick.
func labIssues() []capture.Issue {
	var out []capture.Issue
	add := func(n int, s capture.Severity) {
		for range n {
			out = append(out, capture.Issue{ID: "iss-1", Severity: s, Status: capture.StateOpen})
		}
	}
	add(83, capture.SeverityMajor)
	add(1406, capture.SeverityMinor)
	add(128, capture.SeverityNitpick)
	return out
}

// TestCaptureListOpenIsTheApprovedLayout: `capture list --open` at 52 columns
// is the approved mock (Design labs, CLI output, capture), at 40 the same
// lines, and in colour the same text painted.
func TestCaptureListOpenIsTheApprovedLayout(t *testing.T) {
	m := captureListSummary(capture.StateOpen, capture.ListResult{Issues: labIssues()})
	want := []string{
		"",
		"  abcd capture open",
		"",
		"  1,617 open issues",
		"     ├─ Major                    83",
		"     │  abcd capture list --major",
		"     ├─ Minor                 1,406",
		"     │  abcd capture list --minor",
		"     └─ Nitpick                 128",
		"        abcd capture list --nitpick",
		"",
		"  Run abcd drain --dry-run",
	}
	got := summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "capture list --open at 52", got, want)
	sameLines(t, "capture list --open at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if colour[3] != "  \x1b[1m1,617\x1b[0m open issues" || colour[11] != "  \x1b[1mRun\x1b[0m \x1b[36mabcd drain --dry-run\x1b[0m" {
		t.Errorf("the colour render:\n%q", colour)
	}
}

// TestCaptureListOtherStates: --resolved draws its own tree, each command
// naming the state; --all counts the three states and breaks the open ones
// down; a skipped record is a warning, never a row.
func TestCaptureListOtherStates(t *testing.T) {
	resolved := []capture.Issue{{ID: "iss-1", Severity: capture.SeverityCritical, Status: capture.StateResolved}, {ID: "iss-2", Severity: capture.SeverityMinor, Status: capture.StateResolved}}
	got := summary.Render(captureListSummary(capture.StateResolved, capture.ListResult{Issues: resolved, Skipped: []capture.SkipRecord{{Path: "x"}}}), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "capture list --resolved", got, []string{
		"", "  abcd capture resolved", "",
		"  ! 1 record unreadable", "    abcd lint", "",
		"  2 resolved issues",
		"     ├─ Critical                  1",
		"     │  abcd capture list --resolved --critical",
		"     └─ Minor                     1",
		"        abcd capture list --resolved --minor",
	})
	all := append(labIssues()[:3], resolved...)
	got = summary.Render(captureListSummary(capture.StateAll, capture.ListResult{Issues: all}), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "capture list --all", got, []string{
		"", "  abcd capture all", "",
		"  3 open issues",
		"     └─ Major                     3",
		"        abcd capture list --major",
		"  2 resolved",
		"  abcd capture list --resolved",
		"  0 wontfix",
		"  abcd capture list --wontfix",
		"", "  Run abcd drain --dry-run",
	})
}

// TestCaptureRowsSummary: a severity filter lists one short row per issue in
// the list's order, the id and its body's first line cut at a word, at 52 and
// at 40.
func TestCaptureRowsSummary(t *testing.T) {
	res := capture.ListResult{Issues: []capture.Issue{
		{ID: "iss-2608210932052003", Severity: capture.SeverityCritical, Body: "abcd launches autonomous bug hunts for the user"},
		{ID: "iss-92", Severity: capture.SeverityMajor, Body: "# Maintainer hunch\n\nrecord only; do not implement this one"},
	}}
	m := captureRowsSummary(capture.StateOpen, []capture.Severity{capture.SeverityCritical, capture.SeverityMajor}, res)
	sameLines(t, "rows at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"", "  abcd capture open · critical, major", "",
		"  iss-2608210932052003  abcd launches autonomous…",
		"  iss-92                Maintainer hunch",
	})
	sameLines(t, "rows at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), []string{
		"", "  abcd capture open · critical, major", "",
		"  iss-2608210932052003  abcd launches…",
		"  iss-92                Maintainer hunch",
	})
}

// TestCaptureBoardSummary: bare capture counts the three states, the open
// ones by severity, the unanswered reading items on a line of their own, and
// warns of refused and uncommitted records.
func TestCaptureBoardSummary(t *testing.T) {
	var b captureBoard
	b.OpenCount, b.ResolvedCount, b.WontfixCount, b.SkippedCount, b.UncommittedCount = 3, 3070, 824, 2, 1
	b.Outstanding.Undispositioned = make([]lint.OutstandingItem, 4)
	got := summary.Render(captureBoardSummary(b, labIssues()[:3]), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "bare capture", got, []string{
		"", "  abcd capture", "",
		"  ! 2 records unreadable", "    abcd lint",
		"  ! 1 record not committed", "",
		"  3 open issues",
		"     └─ Major                     3",
		"        abcd capture list --major",
		"  3,070 resolved",
		"  abcd capture list --resolved",
		"  824 wontfix",
		"  abcd capture list --wontfix",
		"  4 reading items unanswered",
		"  abcd lint",
		"", "  Run abcd drain --dry-run",
	})
}

// TestMentionsSummaryIsTheApprovedLayout: bare `capture mentions` is the
// approved mock (Design labs, CLI output, mentions), and --code lists the
// rows named in code.
func TestMentionsSummaryIsTheApprovedLayout(t *testing.T) {
	var res capture.MentionsResult
	res.Ref, res.Commits = "main", 12990
	for i := range 27 {
		s := capture.StrengthTree
		if i >= 13 {
			s = capture.StrengthRecord
		}
		res.Rows = append(res.Rows, capture.MentionRow{ID: "iss-1", Strength: s, Evidence: []capture.MentionEvidence{{Subject: "feat: keep auto-merge pull requests current"}}})
	}
	want := []string{
		"",
		"  abcd capture mentions",
		"",
		"  27 maybe fixed",
		"  from 12,990 commits on main",
		"     ├─ Named in code            13",
		"     │  abcd capture mentions --code",
		"     └─ Named in a record        14",
		"        abcd capture mentions --record",
		"",
		"  Run abcd capture resolve <id>",
	}
	sameLines(t, "mentions at 52", summary.Render(mentionsSummary(res), summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "mentions at 40", summary.Render(mentionsSummary(res), summary.Frame{Width: 40, Mode: term.Mono}), want)
	if c := summary.Render(mentionsSummary(res), summary.Frame{Width: 52, Mode: term.Ansi16}); c[4] != "  \x1b[2mfrom 12,990 commits on main\x1b[0m" {
		t.Errorf("the walk is not grey: %q", c[4])
	}
	rows := mentionRowsSummary(res, capture.StrengthTree, "code")
	if len(rows.Rows) != 13 || rows.Title.Mode != "mentions · code" || rows.Run.Command != "abcd capture resolve <id>" {
		t.Errorf("--code rows: %+v", rows)
	}
}

// TestCaptureListSeverityFront: through the front door a severity alone lists
// the open issues of it, one row each, narrows --json to them, combines with a
// state, and a state alone draws the breakdown; mentions refuses --code with
// --record.
func TestCaptureListSeverityFront(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	captureLedgerRepo(t)
	major := captureWithRemedy(t, "the board drops its last row on an empty ledger", "--severity", "major", "--remedy", "render the row first")
	minor := captureWithRemedy(t, "a typo in the help of the capture verb", "--severity", "minor", "--remedy", "fix the typo")

	text := string(runCLI(t, "capture", "list", "--major"))
	if !strings.Contains(text, "\n  abcd capture open · major\n\n  "+major+"  ") || strings.Contains(text, minor) {
		t.Errorf("--major:\n%s", text)
	}
	var res capture.ListResult
	if err := json.Unmarshal(runCLI(t, "capture", "list", "--major", "--json"), &res); err != nil || len(res.Issues) != 1 || res.Issues[0].ID != major {
		t.Errorf("--major --json: %v %+v", err, res.Issues)
	}
	if text := string(runCLI(t, "capture", "list", "--all", "--minor")); !strings.Contains(text, minor) || strings.Contains(text, major) {
		t.Errorf("--all --minor:\n%s", text)
	}
	text = string(runCLI(t, "capture", "list", "--open"))
	for _, want := range []string{"\n  2 open issues\n", "├─ Major", "│  abcd capture list --major\n", "└─ Minor", "\n  Run abcd drain --dry-run\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("--open lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, major) {
		t.Errorf("the breakdown lists a row:\n%s", text)
	}
	if bare := string(runCLI(t, "capture")); !strings.Contains(bare, "\n  abcd capture\n\n") || !strings.Contains(bare, "\n  2 open issues\n") || strings.Contains(bare, "which ledger?") {
		t.Errorf("bare capture:\n%s", bare)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"capture", "mentions", "--code", "--record"}, &stdout, &stderr); code != 2 {
		t.Errorf("--code with --record exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
}
