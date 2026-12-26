package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labChecklist is a checklist shaped like the one the CLI output audit of 7
// Dec 2026 read: working items first, one waiting item whose next look has
// passed, then done and dropped ones.
func labChecklist() checklist.Result {
	c := checklist.Checklist{Schema: checklist.Schema, UpdatedAt: "2026-12-05T12:08:00Z", UpdatedBy: testSessionID}
	add := func(id string, st checklist.State, nextLook string) {
		c.Items = append(c.Items, checklist.Item{ID: id, Title: "Title of " + id, State: st, NextLook: nextLook})
	}
	add("land-drain-bundles-pr-1", checklist.Working, "")
	add("land-records-pr-r", checklist.Working, "")
	add("prs-1798-iss-a-1799", checklist.Waiting, "2026-11-25T21:23:17Z")
	add("look-later", checklist.Working, "2026-12-09T09:00:00Z")
	for range 3 {
		add("shipped", checklist.Done, "")
	}
	for range 4 {
		add("gone", checklist.Dropped, "")
	}
	return checklist.Result{Checklist: c, Source: checklist.FromFile}
}

var checklistLabNow = time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)

// TestChecklistSummaryIsTheStyle: bare `abcd checklist` counts the open and
// the closed items by state, largest first, names the item whose next look
// has passed and then the oldest working ones by id, and runs --list; the
// same at 40 columns, and its group commands grey in colour.
func TestChecklistSummaryIsTheStyle(t *testing.T) {
	m := checklistSummary(labChecklist(), checklistLabNow)
	want := []string{
		"",
		"  abcd checklist",
		"",
		"  4 open items",
		"     ├─ Working                   3",
		"     │  abcd checklist --state working",
		"     └─ Waiting                   1",
		"        abcd checklist --state waiting",
		"  7 closed items",
		"     ├─ Dropped                   4",
		"     └─ Done                      3",
		"",
		"  Look overdue",
		"  prs-1798-iss-a-1799",
		"",
		"  Oldest working",
		"  land-drain-bundles-pr-1",
		"  land-records-pr-r",
		"",
		"  Run abcd checklist --list",
	}
	sameLines(t, "checklist at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "checklist at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if !strings.Contains(c[5], "\x1b[2mabcd checklist --state working\x1b[0m") || !strings.Contains(c[12], "\x1b[1mLook overdue\x1b[0m") {
		t.Errorf("the colour render:\n%q", c)
	}
}

// TestChecklistSummaryOnNothing: a checklist never written counts nothing; one the reader passed over warns in a few words and names the
// payload that carries the reason.
func TestChecklistSummaryOnNothing(t *testing.T) {
	never := checklist.Result{Source: checklist.FromNothing, Reason: "No checklist has been written in this working copy yet."}
	sameLines(t, "never written", summary.Render(checklistSummary(never, checklistLabNow), summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"",
		"  abcd checklist",
		"",
		"  0 open items",
	})
	lastGood := labChecklist()
	lastGood.Source, lastGood.Reason = checklist.FromLastGood, "Showing the last good copy, because checklist.json failed its checks."
	got := summary.Render(checklistSummary(lastGood, checklistLabNow), summary.Frame{Width: 52, Mode: term.Mono})
	if got[3] != "  ! Showing the last good copy" || got[4] != "    abcd checklist --json" || got[6] != "  4 open items" {
		t.Errorf("the last good copy:\n%s", strings.Join(got, "\n"))
	}
	failed := checklist.Result{Source: checklist.FromNothing, Unread: true, Reason: "No checklist to show: checklist.json failed its checks."}
	if got := summary.Render(checklistSummary(failed, checklistLabNow), summary.Frame{Width: 52, Mode: term.Mono}); got[3] != "  ! No checklist to show" {
		t.Errorf("nothing to show:\n%s", strings.Join(got, "\n"))
	}
}

// TestChecklistRowsSummary: --list is one row per item in the file's order,
// its id and its state; --state narrows it to one state and drops the state
// column; a state holding nothing counts zero.
func TestChecklistRowsSummary(t *testing.T) {
	got := summary.Render(checklistRowsSummary(labChecklist(), ""), summary.Frame{Width: 40, Mode: term.Mono})
	if got[1] != "  abcd checklist list" || got[3] != "  land-drain-bundles-pr-1  working" || got[5] != "  prs-1798-iss-a-1799      waiting" {
		t.Errorf("--list:\n%s", strings.Join(got, "\n"))
	}
	if got[len(got)-1] != "  gone                     dropped" || len(got) != 3+11 {
		t.Errorf("--list ends:\n%s", strings.Join(got, "\n"))
	}
	sameLines(t, "--state waiting", summary.Render(checklistRowsSummary(labChecklist(), "waiting"), summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"",
		"  abcd checklist waiting",
		"",
		"  prs-1798-iss-a-1799",
	})
	none := checklist.Result{Source: checklist.FromNothing, Reason: "No checklist has been written in this working copy yet."}
	if got := summary.Render(checklistRowsSummary(none, "done"), summary.Frame{Width: 52, Mode: term.Mono}); got[3] != "  0 done items" {
		t.Errorf("an empty state:\n%s", strings.Join(got, "\n"))
	}
}

// TestChecklistFrontDoorSummaryListAndState: through the front door bare
// checklist is the summary, --list the rows, --state one state's rows, show
// every field of one item, --json the same payload whichever flag is given,
// and an unknown state is refused at exit 2.
func TestChecklistFrontDoorSummaryListAndState(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	checklistCheckout(t)
	mustChecklist(t, "add", "Wait for the review", "--waits-on", "pr:42", "--promise", "pr:42 merged => add the wrapper")
	mustChecklist(t, "add", "Build the verbs")

	bare := mustChecklist(t)
	for _, want := range []string{"\n  abcd checklist\n\n  2 open items\n", "Working", "Waiting", "\n  Oldest working\n  build-the-verbs\n", "\n  Run abcd checklist --list\n"} {
		if !strings.Contains(bare, want) {
			t.Errorf("bare checklist lacks %q:\n%s", want, bare)
		}
	}
	if strings.Contains(bare, testSessionID) || strings.Contains(bare, "pr:42 merged") {
		t.Errorf("bare checklist prints a session id or a promise:\n%s", bare)
	}
	list := mustChecklist(t, "--list")
	if !strings.Contains(list, "\n  abcd checklist list\n\n  wait-for-the-review  waiting\n  build-the-verbs      working\n") {
		t.Errorf("checklist --list:\n%s", list)
	}
	if waiting := mustChecklist(t, "--state", "waiting"); !strings.Contains(waiting, "\n  wait-for-the-review\n") || strings.Contains(waiting, "build-the-verbs") {
		t.Errorf("checklist --state waiting:\n%s", waiting)
	}
	show := mustChecklist(t, "show", "wait-for-the-review")
	for _, want := range []string{"Wait for the review", "waiting", "pr:42", "pr:42 merged => add the wrapper"} {
		if !strings.Contains(show, want) {
			t.Errorf("show lacks %q:\n%s", want, show)
		}
	}
	a := mustChecklist(t, "--json")
	for _, args := range [][]string{{"--list", "--json"}, {"--state", "done", "--json"}} {
		if b := mustChecklist(t, args...); !bytes.Equal([]byte(a), []byte(b)) {
			t.Errorf("%v changes the payload:\n%s\n---\n%s", args, a, b)
		}
	}
	if out, errOut, code := runChecklist(t, "--state", "finished"); code != 2 || !strings.Contains(out+errOut, "working, waiting, done, dropped") {
		t.Errorf("an unknown state exited %d:\n%s%s", code, out, errOut)
	}
}
