package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// capListing is a listing of n decisions, newest first, each id and text
// naming its place.
func capListing(n int) decisions.Listing {
	var l decisions.Listing
	for i := range n {
		l.Decisions = append(l.Decisions, decisions.Decision{
			ID: fmt.Sprintf("dcn-26120400000000%02d", n-i), Date: "2026-12-04",
			Text: fmt.Sprintf("2026-12-04 — decision %d of the listing", n-i),
		})
	}
	return l
}

// TestDecideListIsCapped: `abcd decide --list` counts the decisions first,
// shows the newest twenty, and names --all as the command for the rest; at 40
// columns the rows are cut at a word. Painted, the count is bold and its
// context grey.
func TestDecideListIsCapped(t *testing.T) {
	m := decideRowsSummary(capListing(23), false)
	want := []string{"", "  abcd decide list", "", "  23 decisions", "  Newest 20 shown", ""}
	for i := 23; i > 3; i-- {
		want = append(want, fmt.Sprintf("  dcn-26120400000000%02d  decision %d of the listing", i, i))
	}
	want = append(want, "", "  Run abcd decide --list --all")
	sameLines(t, "list at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	narrow := summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono})
	if len(narrow) != len(want) || narrow[6] != "  dcn-2612040000000023  decision 23 of…" || narrow[3] != "  23 decisions" {
		t.Errorf("list at 40:\n%s", strings.Join(narrow, "\n"))
	}
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if colour[3] != "  \x1b[1m23\x1b[0m decisions" || colour[4] != "  \x1b[2mNewest 20 shown\x1b[0m" {
		t.Errorf("the colour render:\n%q\n%q", colour[3], colour[4])
	}
}

// TestDecideListAllShowsEveryRow: with --all every decision is a row, under
// its count, and no command for the rest; twenty or fewer need no --all.
func TestDecideListAllShowsEveryRow(t *testing.T) {
	lines := summary.Render(decideRowsSummary(capListing(23), true), summary.Frame{Width: 52, Mode: term.Mono})
	if lines[1] != "  abcd decide list all" || lines[3] != "  23 decisions" || len(lines) != 5+23 || strings.Contains(strings.Join(lines, "\n"), "Run ") {
		t.Errorf("list --all:\n%s", strings.Join(lines, "\n"))
	}
	few := summary.Render(decideRowsSummary(capListing(20), false), summary.Frame{Width: 52, Mode: term.Mono})
	if len(few) != 5+20 || strings.Contains(strings.Join(few, "\n"), "Newest") || strings.Contains(strings.Join(few, "\n"), "Run ") {
		t.Errorf("twenty decisions:\n%s", strings.Join(few, "\n"))
	}
}

// TestDecideListAllFront: through the front door --list shows twenty rows of
// twenty-one decisions, --all and --list --all every one, and --json carries
// every decision whichever is given.
func TestDecideListAllFront(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	root := decisionsRepo(t)
	for i := range 21 {
		if _, err := decisions.RecordWith(root, fmt.Sprintf("the listing holds decision number %d", i), decisions.Meta{}); err != nil {
			t.Fatal(err)
		}
	}
	rows := func(out string) int { return strings.Count(out, "\n  dcn-") }
	list := string(runCLI(t, "decide", "--list"))
	if rows(list) != 20 || !strings.Contains(list, "\n  21 decisions\n  Newest 20 shown\n") || !strings.HasSuffix(list, "\n  Run abcd decide --list --all\n") {
		t.Errorf("decide --list:\n%s", list)
	}
	for _, args := range [][]string{{"decide", "--all"}, {"decide", "--list", "--all"}} {
		if out := string(runCLI(t, args...)); rows(out) != 21 || strings.Contains(out, "Run ") {
			t.Errorf("abcd %s:\n%s", strings.Join(args, " "), out)
		}
	}
	bare := runCLI(t, "decide", "--json")
	for _, args := range [][]string{{"decide", "--list", "--json"}, {"decide", "--all", "--json"}} {
		if got := runCLI(t, args...); !bytes.Equal(got, bare) {
			t.Errorf("abcd %s changes the payload", strings.Join(args, " "))
		}
	}
	if strings.Count(string(bare), `"id": "dcn-`) != 21 {
		t.Errorf("--json does not carry every decision:\n%s", bare)
	}
	if code, env, _ := codedRefusal(t, "decide", "--all", "a decision as a sentence"); code != 2 || env.Code != "usage/flag-conflict" {
		t.Errorf("--all with an operand: exit %d code %q", code, env.Code)
	}
}
