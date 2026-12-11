package sweep

import (
	"fmt"
	"strings"
	"testing"
)

// TestTheDrivesEndSummaryIsOneShortLineOfCounts (iss-2612111459412366): at a
// drive's end the sweep printed one line of thousands of characters, five kept
// rows and a count of 230 more. Its summary is the counts and the command that
// lists the rows, whatever the rows say, with a refusal said in a few words.
func TestTheDrivesEndSummaryIsOneShortLineOfCounts(t *testing.T) {
	long := strings.Repeat("a reason read from the worktree's state ", 40)
	var rows []Row
	for i := range 235 {
		rows = append(rows, Row{Kind: RowWorktree, Name: fmt.Sprintf("lane-%d", i), Action: ActionKeep, Outcome: OutcomeKept, Reason: long})
	}
	rows = append(rows, Row{Kind: RowBranch, Name: "build/done", Action: ActionDelete, Outcome: OutcomeDeleted, Reason: long},
		Row{Kind: RowWorktree, Name: "dirty", Action: ActionSavePatch, Outcome: OutcomeSaved, Reason: long})
	a := Auto{Setting: Setting{On: true}, Ran: true, Result: Result{Rows: rows, Applied: true}, Fault: strings.Repeat("lsof timed out; ", 60)}
	got := a.Summary()
	want := "abcd swept on its own: 1 removed or deleted, 1 saved as a patch and kept, 235 left as they were; `abcd sweep` lists every row; part of it was refused, and `abcd sweep` says why"
	if got != want {
		t.Fatalf("the summary reads\n%q\nwant\n%q", got, want)
	}
	if strings.Contains(got, "\n") || len(got) > 240 {
		t.Fatalf("the summary is not one short line: %d bytes", len(got))
	}
	unjudged := Auto{Setting: Setting{On: true}, Ran: true, Fault: long, unjudged: true}.Summary()
	if strings.Contains(unjudged, "a reason read") || !strings.Contains(unjudged, "`abcd sweep` lists every row") {
		t.Fatalf("a sweep refused before it judged reads %q", unjudged)
	}
}
