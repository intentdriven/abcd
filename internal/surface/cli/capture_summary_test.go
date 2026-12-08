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

// listedIssues are three open issues in the list's derived-priority order:
// one with a body, one not committed, one blocked by an open record.
func listedIssues() []capture.Issue {
	return []capture.Issue{
		{ID: "iss-7", Severity: capture.SeverityCritical, Status: capture.StateOpen, Slug: "abcd-launches-autonomous-bug-hunts-for-the-user", Body: "abcd launches autonomous bug hunts for the user"},
		{ID: "iss-92", Severity: capture.SeverityMajor, Status: capture.StateOpen, Slug: "hunch-unverified", Uncommitted: true},
		{ID: "iss-93", Severity: capture.SeverityMinor, Status: capture.StateOpen, Slug: "board-drops-its-last-row", BlockedByOpen: []string{"iss-92"}},
	}
}

// TestCaptureListOpenListsEveryRow: `capture list --open` lists every open
// issue, one row each in the list's order: the id, the severity, the slug cut
// to the width, the markers whole, and the body's first line in the
// record-text role under it, at 52 and at 40 columns.
func TestCaptureListOpenListsEveryRow(t *testing.T) {
	m := captureRowsSummary(capture.StateOpen, nil, capture.ListResult{Issues: listedIssues()})
	sameLines(t, "capture list --open at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"", "  abcd capture open", "",
		"  iss-7   critical  abcd-launches-autonomous-bug-hu…",
		"                    abcd launches autonomous bug…",
		"  iss-92  major     hunch-unverified [uncommitted]",
		"  iss-93  minor     board-drops… [blocked-by iss-92]",
		"", "  Run abcd drain --dry-run",
	})
	sameLines(t, "capture list --open at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), []string{
		"", "  abcd capture open", "",
		"  iss-7   critical  abcd-launches-auton…",
		"                    abcd launches…",
		"  iss-92  major     hunch… [uncommitted]",
		"  iss-93  minor     [blocked-by iss-92]",
		"", "  Run abcd drain --dry-run",
	})
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if !strings.Contains(colour[4], "\x1b[2;3mabcd launches autonomous bug…\x1b[0m") {
		t.Errorf("the body's first line is not in the record-text role: %q", colour[4])
	}
}

// TestCaptureListOtherStates: --all puts each row's state before its
// severity, and a skipped record is a warning naming the listing of them,
// never a row; --resolved lists no Run line, and an empty state is counted.
func TestCaptureListOtherStates(t *testing.T) {
	all := []capture.Issue{
		{ID: "iss-1", Severity: capture.SeverityMajor, Status: capture.StateOpen, Slug: "a"},
		{ID: "iss-2", Severity: capture.SeverityCritical, Status: capture.StateResolved, Slug: "b"},
	}
	got := summary.Render(captureRowsSummary(capture.StateAll, nil, capture.ListResult{Issues: all, Skipped: []capture.SkipRecord{{Path: "x"}}}), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "capture list --all", got, []string{
		"", "  abcd capture all", "",
		"  ! 1 record skipped", "    abcd capture list --skipped", "",
		"  iss-1  open major         a",
		"  iss-2  resolved critical  b",
		"", "  Run abcd drain --dry-run",
	})
	got = summary.Render(captureRowsSummary(capture.StateResolved, nil, capture.ListResult{Issues: all[1:]}), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "capture list --resolved", got, []string{
		"", "  abcd capture resolved", "",
		"  iss-2  critical  b",
	})
	got = summary.Render(captureRowsSummary(capture.StateWontfix, nil, capture.ListResult{}), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "capture list --wontfix, empty", got, []string{
		"", "  abcd capture wontfix", "",
		"  0 wontfix issues",
	})
}

// TestCaptureSkippedAndReadingListings: --skipped names each refused record's
// path, layer and error on one terminal-safe line, and --show reading each
// outstanding reading item; with none, each says so.
func TestCaptureSkippedAndReadingListings(t *testing.T) {
	var b bytes.Buffer
	writeSkippedRecords(&b, []capture.SkipRecord{{Path: ".abcd/work/issues/open/iss-9-x.md", Layer: "schema", Error: "unknown key forged"}, {Path: "y.md"}})
	if got := b.String(); got != ".abcd/work/issues/open/iss-9-x.md  refused by the schema layer: unknown key?forged\ny.md  refused by the reader: \n" {
		t.Errorf("--skipped:\n%q", got)
	}
	b.Reset()
	writeSkippedRecords(&b, nil)
	if b.String() != "no record skipped\n" {
		t.Errorf("--skipped, none: %q", b.String())
	}
	var o lint.OutstandingReadings
	o.Undispositioned = []lint.OutstandingItem{{Item: "rdi-3", Run: "rdg-1", Path: "readings/rdg-1/rdi-3.md"}}
	o.OpenHolds = []lint.OpenHold{{Item: "rdi-4", Disposition: "dsp-2", ExitCondition: "the next cut", Path: "dispositions/dsp-2.md"}}
	o.Unsafe = []lint.UnsafePath{{Path: "readings/rdg-2", Reason: "a symlink"}}
	b.Reset()
	writeReadingItems(&b, o)
	if got := b.String(); got != "rdi-3  unanswered  in run rdg-1  readings/rdg-1/rdi-3.md\n"+
		"rdi-4  held by dsp-2 until the next cut  dispositions/dsp-2.md\n"+
		"readings/rdg-2  not read: a symlink\n" {
		t.Errorf("--show reading:\n%s", got)
	}
	b.Reset()
	writeReadingItems(&b, lint.OutstandingReadings{})
	if b.String() != "no reading item outstanding\n" {
		t.Errorf("--show reading, none: %q", b.String())
	}
}

// TestCaptureRowsSummary: a severity filter names itself in the title, and a
// body's markdown marker is taken off its grey line.
func TestCaptureRowsSummary(t *testing.T) {
	res := capture.ListResult{Issues: []capture.Issue{
		{ID: "iss-92", Severity: capture.SeverityMajor, Status: capture.StateOpen, Slug: "hunch", Body: "# Maintainer hunch\n\nrecord only; do not implement this one"},
	}}
	m := captureRowsSummary(capture.StateOpen, []capture.Severity{capture.SeverityCritical, capture.SeverityMajor}, res)
	sameLines(t, "rows at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"", "  abcd capture open · critical, major", "",
		"  iss-92  major  hunch",
		"                 Maintainer hunch",
		"", "  Run abcd drain --dry-run",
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
		"  ! 2 records skipped", "    abcd capture list --skipped",
		"  ! 1 record not committed", "",
		"  3 open issues",
		"     └─ Major                     3",
		"        abcd capture list --major",
		"  3,070 resolved",
		"  abcd capture list --resolved",
		"  824 wontfix",
		"  abcd capture list --wontfix",
		"  4 reading items unanswered",
		"  abcd capture --show reading",
		"", "  Run abcd drain --dry-run",
	})
}

// TestMentionsSummaryIsTheApprovedLayout: bare `capture mentions` is the
// approved mock (Design labs, CLI output, mentions), reading the strongest
// mention's commit next under the caution that a mention is not a fix, and
// --code lists the rows named in code with the same read next.
func TestMentionsSummaryIsTheApprovedLayout(t *testing.T) {
	var res capture.MentionsResult
	res.Ref, res.Commits = "main", 12990
	for i := range 27 {
		s := capture.StrengthTree
		if i >= 13 {
			s = capture.StrengthRecord
		}
		res.Rows = append(res.Rows, capture.MentionRow{ID: "iss-1", Strength: s, Evidence: []capture.MentionEvidence{{Commit: "0123456789abcdef", Subject: "feat: keep auto-merge pull requests current"}}})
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
		"  Run git show 0123456789ab",
		"      A mention is not a fix",
	}
	sameLines(t, "mentions at 52", summary.Render(mentionsSummary(res), summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "mentions at 40", summary.Render(mentionsSummary(res), summary.Frame{Width: 40, Mode: term.Mono}), want)
	if c := summary.Render(mentionsSummary(res), summary.Frame{Width: 52, Mode: term.Ansi16}); c[4] != "  \x1b[2mfrom 12,990 commits on main\x1b[0m" {
		t.Errorf("the walk is not grey: %q", c[4])
	}
	rows := mentionRowsSummary(res, capture.StrengthTree, "code")
	if len(rows.Rows) != 13 || rows.Title.Mode != "mentions · code" || rows.Run.Command != "git show 0123456789ab" || rows.Run.Sub != "A mention is not a fix" {
		t.Errorf("--code rows: %+v", rows)
	}
}

// TestMentionsListsEachIssueDeclaredFixed: bare `capture mentions` lists each
// open issue a commit declared fixed with Resolves:, its id and that commit's
// subject, with git show of that commit beneath, and reads the first of them
// next, under the caution that a mention is not a fix; the other kinds stay
// counts, and a commit name not of a commit's form is offered no command.
func TestMentionsListsEachIssueDeclaredFixed(t *testing.T) {
	var res capture.MentionsResult
	res.Ref, res.Commits = "main", 40
	res.Rows = []capture.MentionRow{
		{ID: "iss-7", Strength: capture.StrengthResolves, Evidence: []capture.MentionEvidence{{Commit: "0123456789abcdef0123456789abcdef01234567", Subject: "fix: draw the board's last row"}}},
		{ID: "iss-9", Strength: capture.StrengthResolves, Evidence: []capture.MentionEvidence{{Commit: "fedcba9876543210", Subject: "fix: keep the ledger line apart"}}},
		{ID: "iss-10", Strength: capture.StrengthResolves, Evidence: []capture.MentionEvidence{{Commit: "HEAD; true", Subject: "fix: name the row"}}},
		{ID: "iss-11", Strength: capture.StrengthTree, Evidence: []capture.MentionEvidence{{Subject: "refactor: name the reader"}}},
	}
	got := strings.Join(summary.Render(mentionsSummary(res), summary.Frame{Width: 52, Mode: term.Mono}), "\n")
	for _, want := range []string{
		"Declared fixed", "Named in code",
		"iss-7  fix: draw the board's last row", "git show 0123456789ab\n",
		"iss-9  fix: keep the ledger line apart", "git show fedcba987654\n",
		"\n  Run git show 0123456789ab\n", "A mention is not a fix",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the mentions summary lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "<id>") || strings.Contains(got, "iss-11") || strings.Contains(got, "capture resolve") || strings.Contains(got, "HEAD; true") {
		t.Errorf("the mentions summary carries a placeholder or lists a row named in code:\n%s", got)
	}
}

// TestCaptureListSeverityFront: through the front door a severity alone lists
// the open issues of it, one row each, narrows --json to them, combines with a
// state, and a state alone lists its rows in priority order; --skipped and
// --show reading say when there is nothing to list, and refuse beside a filter,
// text, another value or --json; mentions refuses --code with --record.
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
	for _, want := range []string{"\n  " + major + "  major  ", "\n  " + minor + "  minor  ", "\n  Run abcd drain --dry-run\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("--open lacks %q:\n%s", want, text)
		}
	}
	if strings.Index(text, major) > strings.Index(text, minor) {
		t.Errorf("--open does not list the major issue first:\n%s", text)
	}
	if got := string(runCLI(t, "capture", "list", "--skipped")); !strings.Contains(got, "no record skipped\n") {
		t.Errorf("--skipped on a clean ledger: %q", got)
	}
	if got := string(runCLI(t, "capture", "--show", "reading")); !strings.Contains(got, "no reading item outstanding\n") {
		t.Errorf("--show reading on a ledger with no reading: %q", got)
	}
	for _, args := range [][]string{{"capture", "list", "--skipped", "--open"}, {"capture", "--show", "reading", "some text"}, {"capture", "--show", "other"}, {"capture", "--show", "reading", "--json"}} {
		var so, se bytes.Buffer
		if code := Run(args, &so, &se); code != 2 {
			t.Errorf("%v exited %d, want 2:\n%s%s", args, code, so.String(), se.String())
		}
	}
	if bare := string(runCLI(t, "capture")); !strings.Contains(bare, "\n  abcd capture\n\n") || !strings.Contains(bare, "\n  2 open issues\n") || strings.Contains(bare, "which ledger?") {
		t.Errorf("bare capture:\n%s", bare)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"capture", "mentions", "--code", "--record"}, &stdout, &stderr); code != 2 {
		t.Errorf("--code with --record exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
}
