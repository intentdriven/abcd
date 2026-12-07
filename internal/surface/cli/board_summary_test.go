package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/reviews"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labBoard is the facilitator's board as the CLI output lab read it: the lab
// block, 18 model roles from the project's table, auto set by the project,
// and one consistency review past its threshold.
func labBoard() (core.StatusInfo, boardOutput) {
	st := core.StatusInfo{IsGitRepo: true, HasRecord: true}
	b := boardOutput{Status: labBlock(), Facilitator: &boardFacilitator{Mode: "auto", Layer: "repo"}}
	b.Status.Now = b.Status.Now[1:]
	for range 18 {
		b.Oracle = append(b.Oracle, oracle.BoardRow{Winner: "repo"})
	}
	b.Reviews = &reviews.Board{Rows: []reviews.Row{
		{Entry: reviews.Entry{Kind: "dated", Scope: "consistency"}, Stale: true},
		{Entry: reviews.Entry{Kind: "dated", Scope: "plan-consistency"}},
		{Entry: reviews.Entry{Kind: reviews.KindReceipt}, Stale: true},
	}}
	return st, b
}

// TestFacilitatorBoardIsTheMock: the facilitator's text board at 52 is the
// lab's mock (Design labs, CLI output, board-facilitator), the same lines at
// 40 with the next intent's title cut, and painted by role in colour.
func TestFacilitatorBoardIsTheMock(t *testing.T) {
	st, b := labBoard()
	m := facilitatorSummary(st, b)
	want := []string{
		"",
		"  abcd facilitator",
		"",
		"  ! 1 review out of date",
		"    abcd intent consistency",
		"",
		"  ●    0  building",
		"  ✓   40  ready to build",
		"          next: Setting abcd up is short, plain, an…",
		"  ✗  268  parked",
		"      18  model roles",
		"          from the project's table",
		"    auto  facilitator",
		"          set by the project",
		"",
		"  Run abcd build itd-2610240823055889",
	}
	sameLines(t, "the board at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	want[8] = "          next: Setting abcd up is shor…"
	sameLines(t, "the board at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if c[7] != "  \x1b[32m✓\x1b[0m   \x1b[1m40\x1b[0m  ready to build" || c[9] != "  \x1b[33m✗\x1b[0m  \x1b[1m268\x1b[0m  parked" {
		t.Errorf("the colour render:\n%q\n%q", c[7], c[9])
	}
}

// TestFacilitatorBoardWaitingLines: each thing waiting on someone is a count
// with the command that clears it, a record not read is a warning, and a
// board with no head names no command to run.
func TestFacilitatorBoardWaitingLines(t *testing.T) {
	st, b := labBoard()
	b.Status.Now = nil
	b.Peers = &boardPeersLine{Live: 2, IDs: 3}
	b.Worktrees = &boardWorktreesLine{Held: 9, Reclaimable: 4}
	b.Findings = &boardFindingsLine{Open: 2}
	b.Facilitator.Error = "unreadable"
	b.Oracle[0].Winner = "machine"
	m := facilitatorSummary(st, b)
	var lines []string
	for _, f := range m.Facts {
		lines = append(lines, summary.Count(f.Count)+" "+f.Noun+"|"+f.Sub)
	}
	for _, want := range []string{"3 records differ at peers|abcd peers", "4 worktrees to clear|abcd ahoy worktree prune", "2 findings owed|abcd capture owed", "18 model roles|from several tables"} {
		if !strings.Contains(strings.Join(lines, "\n"), want) {
			t.Errorf("the facts lack %q:\n%s", want, strings.Join(lines, "\n"))
		}
	}
	if m.Run.Command != "" {
		t.Errorf("a board with no head names %q", m.Run.Command)
	}
	var warns []string
	for _, w := range m.Warnings {
		warns = append(warns, w.Text)
	}
	if strings.Join(warns, "|") != "1 review out of date|Facilitator mode not read" {
		t.Errorf("the warnings: %v", warns)
	}
	if m := facilitatorSummary(core.StatusInfo{IsGitRepo: true}, boardOutput{}); len(m.Warnings) != 1 || m.Warnings[0].Sub != "abcd ahoy install" {
		t.Errorf("an unmanaged checkout: %+v", m.Warnings)
	}
}

// TestFacilitatorBoardNamesTheCopyInUse: the facilitator's summary names the
// copy of abcd answering: copies that differ with the command that levels
// them and a copy abcd does not keep with the command that removes it, ahead
// of the other warnings, and as the last fact the version, with what the
// copy is on the grey line beneath; the title stays the view alone.
func TestFacilitatorBoardNamesTheCopyInUse(t *testing.T) {
	st, b := labBoard()
	b.InUse = &board.InUse{Version: "v0.18.1", What: "plugin, user scope", Differ: true, Gaps: []string{"claude plugin uninstall abcd@abcd-marketplace --scope project"}}
	got := summary.Render(facilitatorSummary(st, b), summary.Frame{Width: 80, Mode: term.Mono})
	want := []string{
		"",
		"  abcd facilitator",
		"",
		"  ! Plugin copies differ",
		"    abcd update",
		"  ! A second plugin copy",
		"    claude plugin uninstall abcd@abcd-marketplace --scope project",
		"  ! 1 review out of date",
		"    abcd intent consistency",
	}
	sameLines(t, "the top of the board", got[:min(len(got), len(want))], want)
	if tail := got[len(got)-4 : len(got)-2]; strings.Join(tail, "|") != "    v0.18.1  in use|             plugin, user scope" {
		t.Errorf("the copy in use after the table: %q", tail)
	}
	// The notice names the copy behind, the one step and its notes, ahead
	// of every other warning (dcn-2612071545079102).
	b.InUse = &board.InUse{Version: "v0.18.1", What: "plugin, user scope", Differ: true,
		Behind: "2 copies behind v0.18.2", Context: []string{"v0.18.1 · project-scope plugin", "v0.17.1 · binary on the command path"},
		Step: "abcd update", Notes: []string{"levels every copy; /plugin updates one scope"}}
	got = summary.Render(facilitatorSummary(st, b), summary.Frame{Width: 80, Mode: term.Mono})
	want = []string{
		"",
		"  abcd facilitator",
		"",
		"  ! 2 copies behind v0.18.2",
		"    v0.18.1 · project-scope plugin",
		"    v0.17.1 · binary on the command path",
		"    abcd update",
		"    levels every copy; /plugin updates one scope",
		"  ! 1 review out of date",
	}
	sameLines(t, "the notice at the top of the board", got[:min(len(got), len(want))], want)
	b.InUse = nil
	if m := facilitatorSummary(st, b); m.Title.Mode != "facilitator" || len(m.Warnings) != 1 || m.Facts[len(m.Facts)-1].Noun == "in use" {
		t.Errorf("no copy answering changes the board: %q %+v %+v", m.Title.Mode, m.Warnings, m.Facts)
	}
}

// TestTheBuildCommandNamesOnlyAWellFormedIntentID: the Run line offers
// `abcd build <id>` only for an id of the intent id's form, on the
// facilitator's board and on bare `abcd intent`; a head whose id is not of
// that form is still counted ready, with no command beside it.
func TestTheBuildCommandNamesOnlyAWellFormedIntentID(t *testing.T) {
	for _, id := range []string{"itd-1 x", "itd-", "ITD-12", "itd-12\n  Run abcd build itd-9"} {
		st, b := labBoard()
		b.Status.Now[0].ID = id
		if m := facilitatorSummary(st, b); m.Run.Command != "" || m.Facts[1].Count != 40 {
			t.Errorf("the board, head %q: Run %q, ready %d", id, m.Run.Command, m.Facts[1].Count)
		}
		blk := labBlock()
		blk.Now[1].ID = id
		if m := intentSummary(intent.StatusView{}, blk); m.Run.Command != "" {
			t.Errorf("bare intent, head %q: Run %q", id, m.Run.Command)
		}
	}
	st, b := labBoard()
	if m := facilitatorSummary(st, b); m.Run.Command != "abcd build itd-2610240823055889" {
		t.Errorf("the board with a well-formed head: Run %q", m.Run.Command)
	}
}
