package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/sweep"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// These are the summaries of group A of the CLI output style (the lab of 4
// Dec 2026, proposals sweep, sweep-apply, status and peers): each drawn from
// a fixture holding the lab's real counts, at 52 columns, at 40, and in
// colour once.

// labSweep is a dry run holding the sweep lab's counts (the sweep world):
// 205 local branches (194 not merged, 10 merged ahead of HEAD, the default
// branch), 16 branches on origin (12 not merged, the default branch, 3 status
// branches) and 205 reservations, each one row (146 with a hand-back on an
// open record, 59 touched lately), every one kept, with the forge unmatched
// and the reservations' fetch unstamped.
func labSweep() sweep.Result {
	res := sweep.Result{
		ReservationsUnread: "no fetch of the reservations is stamped, so none can be shown absent",
		ForgeNote:          "the forge's repository could not be matched to origin",
	}
	add := func(n int, kind sweep.RowKind, why sweep.KeepWhy, name string) {
		for i := range n {
			res.Rows = append(res.Rows, sweep.Row{Kind: kind, Name: fmt.Sprintf("%s-%d", name, i), Action: sweep.ActionKeep, Why: why})
		}
	}
	add(194, sweep.RowBranch, sweep.WhyUnmerged, "work")
	add(10, sweep.RowBranch, sweep.WhyBehind, "merged")
	add(1, sweep.RowBranch, sweep.WhyProtected, "main")
	add(12, sweep.RowRemoteBranch, sweep.WhyUnmerged, "pushed")
	add(4, sweep.RowRemoteBranch, sweep.WhyProtected, "abcd-status/x")
	add(146, sweep.RowReservation, sweep.WhyHandBack, "iss-26100000000000")
	add(59, sweep.RowReservation, sweep.WhyRecent, "iss-26110000000000")
	return res
}

// sameLines fails unless got is want, line for line.
func sameLines(t *testing.T, what string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n--- got\n%s\n--- want\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// widest is the columns the widest of lines takes.
func widest(lines []string) int {
	w := 0
	for _, l := range lines {
		w = max(w, textwidth.Columns(l))
	}
	return w
}

// TestSweepSummaryIsTheChosenLayout: the dry run of the lab's counts is the
// approved layout: the two warnings, nothing to clear, 421 kept (the
// protected branches not counted, each reservation once), one row per thing
// that clears them, largest first, and the pull as the command to run.
func TestSweepSummaryIsTheChosenLayout(t *testing.T) {
	got := summary.Render(sweepSummary(labSweep(), ""), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "the dry run at 52 columns", got, []string{
		"",
		"  abcd sweep dry run",
		"",
		"  ! Merged judged from git (public)",
		"  ! No reservations fetch",
		"    abcd peers",
		"",
		"  ✓ Can clear    0",
		"  ✗ Kept       421",
		"    100% of items",
		"     ├─ Branches not merged           194",
		"     │  abcd sweep --show unmerged",
		"     ├─ Reserved, record open         146",
		"     │  abcd drain --dry-run",
		"     ├─ Reserved, touched lately       59",
		"     │  clears after 7 days untouched",
		"     ├─ Origin branches not merged     12",
		"     │  abcd sweep --show origin",
		"     └─ Merged, local main behind      10",
		"        git pull --ff-only",
		"",
		"  Run git pull --ff-only",
	})

	narrow := summary.Render(sweepSummary(labSweep(), ""), summary.Frame{Width: 40, Mode: term.Mono})
	sameLines(t, "the dry run at 40 columns", narrow[10:20], []string{
		"     ├─ Branches not merged         194",
		"     │  abcd sweep --show unmerged",
		"     ├─ Reserved, record open       146",
		"     │  abcd drain --dry-run",
		"     ├─ Reserved, touched lately     59",
		"     │  clears after 7 days untouched",
		"     ├─ Origin branches not merged   12",
		"     │  abcd sweep --show origin",
		"     └─ Merged, local main behind    10",
		"        git pull --ff-only",
	})
	if w := widest(narrow); w > 40 {
		t.Errorf("a line at 40 columns is %d wide:\n%s", w, strings.Join(narrow, "\n"))
	}

	applied := labSweep()
	applied.Applied = true
	for i := range applied.Rows {
		applied.Rows[i].Outcome = sweep.OutcomeKept
	}
	colour := summary.Render(sweepSummary(applied, ""), summary.Frame{Width: 52, Mode: term.Ansi16})
	for _, want := range []string{
		"  " + term.Ansi16.Paint(term.RoleTitle, "abcd sweep") + " " + term.Ansi16.Paint(term.RoleMode, "apply"),
		"  " + term.Ansi16.Paint(term.RoleWarningMark, "!") + " " + term.Ansi16.Paint(term.RoleWarning, "No reservations fetch"),
		"  " + term.Ansi16.Paint(term.RolePositive, "✓ Cleared") + "    " + term.Ansi16.Paint(term.RoleCount, "0"),
		"  " + term.Ansi16.Paint(term.RoleNegative, "✗ Kept") + "     " + term.Ansi16.Paint(term.RoleCount, "421"),
		"  " + term.Ansi16.Paint(term.RoleTitle, "Run") + " " + term.Ansi16.Paint(term.RoleRun, "git pull --ff-only"),
	} {
		if !strings.Contains(strings.Join(colour, "\n"), want) {
			t.Errorf("the applied run in colour lacks %q:\n%s", want, strings.Join(colour, "\n"))
		}
	}
}

// TestSweepSummaryCountsWhatCanBeCleared: what --apply would act on is the
// first headline, broken down by what it would do, and the Run line is the
// --apply the dry run admits, with --show clear under it; applied, the same
// items are what was done. Branches on origin kept for different causes share
// their one row.
func TestSweepSummaryCountsWhatCanBeCleared(t *testing.T) {
	res := sweep.Result{Rows: []sweep.Row{
		{Kind: sweep.RowWorktree, Name: "done", Action: sweep.ActionRemove},
		{Kind: sweep.RowWorktree, Name: "dirty", Action: sweep.ActionSavePatch},
		{Kind: sweep.RowBranch, Name: "loc", Action: sweep.ActionDelete},
		{Kind: sweep.RowBranch, Name: "loc2", Action: sweep.ActionDelete},
		{Kind: sweep.RowReservation, Name: "iss-1", Action: sweep.ActionDispatch},
		{Kind: sweep.RowRemoteBranch, Name: "feat", Action: sweep.ActionKeep, Why: sweep.WhyUnmerged},
		{Kind: sweep.RowRemoteBranch, Name: "held", Action: sweep.ActionKeep},
	}}
	got := summary.Render(sweepSummary(res, "abcd sweep --apply"), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "a dry run with work for --apply", got, []string{
		"",
		"  abcd sweep dry run",
		"",
		"  ✓ Can clear  5",
		"    71% of items",
		"     ├─ Branches to delete          2",
		"     ├─ Worktrees to remove         1",
		"     ├─ Patches to save             1",
		"     └─ Reservations to dispatch    1",
		"  ✗ Kept       2",
		"    29% of items",
		"     └─ Origin branches kept        2",
		"        abcd sweep --show origin",
		"",
		"  Run abcd sweep --apply",
		"      abcd sweep --show clear",
	})
}

// TestSweepShowListsOneGroup: --show lists the items of one group, one row
// each, the name and a short word within 52 columns; a name too long for its
// column is drawn whole on its own line, never cut, and its word follows on
// the next line in the word's column.
func TestSweepShowListsOneGroup(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "120")
	res := sweep.Result{Rows: []sweep.Row{
		{Kind: sweep.RowBranch, Name: "work-1", Action: sweep.ActionKeep, Why: sweep.WhyUnmerged},
		{Kind: sweep.RowBranch, Name: strings.Repeat("long-branch-", 6), Action: sweep.ActionKeep, Why: sweep.WhyUnmerged},
		{Kind: sweep.RowBranch, Name: "main", Action: sweep.ActionKeep, Why: sweep.WhyProtected},
		{Kind: sweep.RowBranch, Name: "loc", Action: sweep.ActionDelete},
		{Kind: sweep.RowReservation, Name: "iss-1", Action: sweep.ActionKeep, Why: sweep.WhyRecent},
	}}
	var b bytes.Buffer
	renderSweepShow(&b, res, sweepShowUnmerged)
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	sameLines(t, "--show unmerged", lines, []string{
		"",
		"  abcd sweep unmerged",
		"",
		"  work-1" + strings.Repeat(" ", 34) + "not merged",
		"  " + strings.Repeat("long-branch-", 6),
		"  " + strings.Repeat(" ", 40) + "not merged",
	})
	for _, l := range lines {
		if w := textwidth.Columns(l); w > 52 && l != "  "+strings.Repeat("long-branch-", 6) {
			t.Errorf("a --show row other than a whole name is %d columns wide: %q", w, l)
		}
	}
	b.Reset()
	renderSweepShow(&b, res, sweepShowBranches)
	for _, want := range []string{"  main", "protected", "  loc", "delete"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("--show branches lacks %q:\n%s", want, b.String())
		}
	}
	b.Reset()
	renderSweepShow(&b, res, sweepShowInbox)
	if !strings.HasSuffix(b.String(), "\n  none\n") {
		t.Errorf("an empty group says none:\n%s", b.String())
	}
}

// TestSweepShowRefusals: --show beside --apply or --json, and a word it does
// not take, refuse (exit 2) before anything is fetched, never repeating the
// value given.
func TestSweepShowRefusals(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"sweep", "--show", "clear", "--apply"},
		{"sweep", "--show", "clear", "--json"},
		{"sweep", "--show", "bogus-group"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		msg := stdout.String() + stderr.String()
		if code != 2 || !strings.Contains(msg, "nothing swept") || strings.Contains(msg, "bogus-group") {
			t.Errorf("%v exited %d, want 2 saying nothing was swept:\n%s", args, code, msg)
		}
	}
}

// TestSweepApplyNamesTheLaneAndTheWorkflow: an applied run says beneath its
// counts the lane it swept, whole, and what became of the reservation sweep's
// workflow, wrapped at words within 52 columns, each continuation under the
// first line's text; a dry run says neither.
func TestSweepApplyNamesTheLaneAndTheWorkflow(t *testing.T) {
	res := sweep.Result{Rows: []sweep.Row{}, Applied: true, Lane: abcdhome.Display("worktrees/488a0aa96ac5de805348635b27036addf15cddc2"),
		Workflow: "the reservation sweep's workflow was not dispatched (no forge client was given); its schedule runs it next at 03:17 UTC"}
	got := summary.Render(sweepSummary(res, ""), summary.Frame{Width: 52, Mode: term.Mono})
	text := strings.Join(got, "\n")
	if !strings.Contains(text, "\n  Lane · "+res.Lane+"\n  Workflow · the reservation sweep's") {
		t.Errorf("the applied run does not name its lane whole and then its workflow:\n%s", text)
	}
	var words []string
	at := slicesIndex(got, "  Lane · "+res.Lane) + 1
	for i, l := range got[at:] {
		if l == "" {
			break
		}
		if w := textwidth.Columns(l); w > 52 {
			t.Errorf("workflow line %q is %d wide", l, w)
		}
		lead := "  Workflow · "
		if i > 0 {
			lead = strings.Repeat(" ", textwidth.Columns("  Workflow · "))
		}
		if !strings.HasPrefix(l, lead) {
			t.Errorf("workflow line %q does not start under the first line's text", l)
		}
		words = append(words, strings.Fields(strings.TrimPrefix(l, lead))...)
	}
	if strings.Join(words, " ") != res.Workflow {
		t.Errorf("the workflow is not drawn whole:\n%s", text)
	}
	res.Applied = false
	if text := strings.Join(summary.Render(sweepSummary(res, ""), summary.Frame{Width: 52, Mode: term.Mono}), "\n"); strings.Contains(text, "Lane") || strings.Contains(text, "Workflow") {
		t.Errorf("a dry run names the lane or the workflow:\n%s", text)
	}
}

// slicesIndex is the index of s in ls, or -1.
func slicesIndex(ls []string, s string) int {
	for i, l := range ls {
		if l == s {
			return i
		}
	}
	return -1
}

// TestSweepHEADBehindOffTheDefaultBranchOffersNoPull: merged branches HEAD
// lacks while HEAD is off the default branch are kept under their own row,
// which lists them rather than offering a pull of the default branch.
func TestSweepHEADBehindOffTheDefaultBranchOffersNoPull(t *testing.T) {
	res := sweep.Result{Rows: []sweep.Row{
		{Kind: sweep.RowBranch, Name: "merged-1", Action: sweep.ActionKeep, Why: sweep.WhyHeadBehind},
		{Kind: sweep.RowBranch, Name: "merged-2", Action: sweep.ActionKeep, Why: sweep.WhyHeadBehind},
	}}
	got := strings.Join(summary.Render(sweepSummary(res, ""), summary.Frame{Width: 52, Mode: term.Mono}), "\n")
	if !strings.Contains(got, "└─ Merged, HEAD behind") || !strings.Contains(got, "abcd sweep --show branches") {
		t.Errorf("the kept row does not say HEAD is behind and list the branches:\n%s", got)
	}
	if strings.Contains(got, "git pull") || strings.Contains(got, "main behind") {
		t.Errorf("the summary offers a pull of the default branch:\n%s", got)
	}
	var b bytes.Buffer
	renderSweepShow(&b, res, sweepShowBranches)
	if !strings.Contains(b.String(), "HEAD behind") || strings.Contains(b.String(), "main behind") {
		t.Errorf("--show branches does not say HEAD behind:\n%s", b.String())
	}
}
