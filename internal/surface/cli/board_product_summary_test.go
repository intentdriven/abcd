package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// productBoard is the lab's board with three records in lanes, two of them
// issues (one worked in two lanes) and one an intent, and the copy in use a
// build from source.
func productBoard() (core.StatusInfo, boardOutput) {
	st, b := labBoard()
	b.Status.Now = append([]statusblock.Row{
		{ID: "iss-9", Kind: statusblock.KindIssue, Title: "issue: The stop check asks for a preflight", Lane: &statusblock.Lane{Lane: "lane-1", Stage: "land"}},
		{ID: "iss-9", Kind: statusblock.KindIssue, Title: "issue: The stop check asks for a preflight", Lane: &statusblock.Lane{Lane: "lane-2", Stage: "implement"}},
		{ID: "iss-12", Kind: statusblock.KindIssue, Title: "issue: The board wraps its facilitator line", Lane: &statusblock.Lane{Stage: "validate"}},
		{ID: "itd-2611141610192096", Title: "A drive's terminal output reads at a glance", Lane: &statusblock.Lane{Stage: "implement"}},
	}, b.Status.Now...)
	b.InUse = &board.InUse{Version: "dev 4f960382aafe", What: "build from source"}
	return st, b
}

// TestProductBoardIsASummary: the product thinker's text board is a summary
// in the approved style: the title with the view in grey, what is building
// grouped by kind rather than a row each, ready to build with the next one
// up beneath, parked, the facilitator mode with where it is set, the copy in
// use with no commit, and `abcd --list` as the one command; the same at 40
// with the title cut, and the marks painted in colour.
func TestProductBoardIsASummary(t *testing.T) {
	st, b := productBoard()
	m := productSummary(st, b)
	want := []string{
		"",
		"  abcd product",
		"",
		"  ●    3  building",
		"     ├─ Issues                    2",
		"     └─ Intents                   1",
		"  ✓   40  ready to build",
		"          next: Setting abcd up is short, plain, an…",
		"  ✗  268  parked",
		"    auto  facilitator",
		"          set by the project",
		"     dev  in use",
		"          build from source",
		"",
		"  Run abcd --list",
	}
	sameLines(t, "the product board at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	want[4] = "     ├─ Issues                    2"
	want[7] = "          next: Setting abcd up is shor…"
	sameLines(t, "the product board at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if c[3] != "  \x1b[32m●\x1b[0m    \x1b[1m3\x1b[0m  building" || c[8] != "  \x1b[33m✗\x1b[0m  \x1b[1m268\x1b[0m  parked" {
		t.Errorf("the colour render:\n%q\n%q", c[3], c[8])
	}
	for _, l := range summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}) {
		if strings.Contains(l, "4f960382") || strings.Contains(l, "iss-") || strings.Contains(l, "itd-") {
			t.Errorf("the product board carries a hash or a record id: %q", l)
		}
	}
}

// TestProductBoardWarnsAndNamesTheDrive: the copies' warnings come first as
// the copies reader words them, a doubt is a few words, the drive's state
// stands under building, and a board with nothing building or ready names
// no command.
func TestProductBoardWarnsAndNamesTheDrive(t *testing.T) {
	st, b := productBoard()
	b.InUse = &board.InUse{Version: "v0.18.1", What: "plugin, user scope", Differ: true, Gaps: []string{"claude plugin uninstall abcd@abcd-marketplace --scope project"}}
	b.Facilitator.Error = "unreadable"
	b.Facilitator.Mode = ""
	b.Drive = &driveShown{State: loop.DriveState{State: loop.DriveWaiting}, until: "14:00"}
	got := summary.Render(productSummary(st, b), summary.Frame{Width: 52, Mode: term.Mono})
	want := []string{
		"",
		"  abcd product",
		"",
		"  ! Plugin copies differ",
		"    abcd update",
		"  ! A second plugin copy",
		"    claude plugin uninstall abcd@abcd-marketplace --scope project",
		"  ! Facilitator mode not read",
		"",
		"  ●       3  building",
		"             drive waiting until 14:00",
	}
	sameLines(t, "the top of the product board", got[:min(len(got), len(want))], want)
	if tail := strings.Join(got[len(got)-4:len(got)-2], "|"); tail != "    v0.18.1  in use|             plugin, user scope" {
		t.Errorf("the copy in use: %q", tail)
	}
	b.Status = &statusblock.Block{Later: b.Status.Later}
	b.Drive = nil
	if m := productSummary(st, b); m.Run.Command != "" {
		t.Errorf("a board with nothing building or ready names %q", m.Run.Command)
	}
	if m := productSummary(core.StatusInfo{IsGitRepo: true}, boardOutput{}); len(m.Warnings) != 1 || m.Warnings[0].Sub != "abcd ahoy install" || len(m.Facts) != 0 {
		t.Errorf("an unmanaged checkout: %+v", m)
	}
}

// TestBoardListDrawsTheItems: `abcd --list` draws each record in a lane once,
// then every intent ready to build in pick order, each title over its id and
// state in grey, and opens the first one's record; with nothing to list it
// draws the counts.
func TestBoardListDrawsTheItems(t *testing.T) {
	_, b := productBoard()
	b.Status.Next = b.Status.Next[:2]
	b.Status.Next[0].Title = "Run the drain through the ledger"
	got := summary.Render(boardListSummary(b), summary.Frame{Width: 52, Mode: term.Mono})
	want := []string{
		"",
		"  abcd list",
		"",
		"  The stop check asks for a preflight",
		"  iss-9 · building",
		"  The board wraps its facilitator line",
		"  iss-12 · building",
		"  A drive's terminal output reads at a glance",
		"  itd-2611141610192096 · building",
		"",
		"  Setting abcd up is short, plain, and finishes",
		"  itd-2610240823055889 · next",
		"  \u201cRun the drain through the ledger\u201d",
		"  itd-r0 · ready",
		"  itd-r1",
		"  ready",
		"",
		"  Run abcd iss-9",
	}
	sameLines(t, "the list at 52", got, want)
	at40 := summary.Render(boardListSummary(b), summary.Frame{Width: 40, Mode: term.Mono})
	if at40[10] != "  Setting abcd up is short, plain, and…" {
		t.Errorf("the list at 40 cuts the title at a word: %q", at40[10])
	}
	if c := summary.Render(boardListSummary(b), summary.Frame{Width: 52, Mode: term.Ansi16}); !strings.Contains(c[4], "\x1b[") || strings.Contains(c[3], "\x1b[") {
		t.Errorf("the colour list paints the id line grey and the title plain:\n%q\n%q", c[3], c[4])
	}
	empty := summary.Render(boardListSummary(boardOutput{Status: &statusblock.Block{}}), summary.Frame{Width: 52, Mode: term.Mono})
	if strings.Join(empty, "\n") != strings.Join([]string{"", "  abcd list", "", "  ● 0  building", "  ✓ 0  ready to build", "  ✗ 0  parked"}, "\n") {
		t.Errorf("an empty list:\n%s", strings.Join(empty, "\n"))
	}
}

// TestBareBoardIsTheProductSummary is the conversion at the front door: bare
// abcd in a managed checkout draws the product thinker's summary, --list its
// items, and --format text the rows it drew before; --list beside --format,
// a record id or --version is refused.
func TestBareBoardIsTheProductSummary(t *testing.T) {
	root := managedCheckout(t)
	statusRecord(t, root)
	writeRunState(t, root, "itd-7")
	t.Setenv("NO_COLOR", "1")
	t.Setenv("COLUMNS", "52")
	text := string(runCLI(t))
	// The facilitator mode's word and the copy in use are the machine's, so
	// the lines are compared with their blanks collapsed.
	var squeezed []string
	for _, l := range strings.Split(text, "\n") {
		squeezed = append(squeezed, strings.Join(strings.Fields(l), " "))
	}
	flat := strings.Join(squeezed, "\n")
	for _, want := range []string{
		"\nabcd product\n\n",
		"\n● 1 building\n└─ Intents 1\n✓ 1 ready to build\nnext: The ready one\n✗ 2 parked\n",
		"\n\nRun abcd --list\n",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("the bare board lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "view for the product thinker") || strings.Contains(text, "building:") {
		t.Errorf("the bare board still draws the old rows:\n%s", text)
	}
	list := string(runCLI(t, "--list"))
	if !strings.Contains(list, "\n  abcd list\n\n  The unlinked one\n  itd-7 · building\n\n  The ready one\n  itd-2609010000000001 · next\n\n  Run abcd itd-7\n") {
		t.Errorf("--list:\n%s", list)
	}
	if rows := string(runCLI(t, "--format", "text")); !strings.HasPrefix(rows, "view for the product thinker\n") || !strings.Contains(rows, "building: The unlinked one") {
		t.Errorf("--format text keeps the rows:\n%s", rows)
	}
	for _, args := range [][]string{{"--list", "--format", "text"}, {"--list", "--format", "markdown"}, {"itd-7", "--list"}, {"--version", "--list"}} {
		_, err := runCLIStdinErr(t, "", args...)
		var ee *exitError
		if !errors.As(err, &ee) || ee.Code != 2 || !strings.Contains(ee.Msg, "--list") {
			t.Errorf("%v: err = %v, want exit 2 naming --list", args, err)
		}
	}
}
