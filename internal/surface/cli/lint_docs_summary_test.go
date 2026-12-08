package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labDocsResult is a docs lint holding three blockers in three families and
// three warnings in two, one with no slash in its id.
func labDocsResult() docsLintResult {
	f := func(rule, sev string, line int) lint.Finding {
		return lint.Finding{File: "docs/page.md", Line: line, RuleID: rule, Severity: sev, Message: "a message"}
	}
	return docsLintResult{
		Findings: []lint.Finding{
			f("links_resolve", "blocker", 3), f("links_resolve", "blocker", 9), f("stray_root_docs", "blocker", 0),
			f("present_tense/no-longer", "warn", 4), f("present_tense/deprecated", "warn", 7), f("harness/tool-name", "warn", 2),
		},
		Blockers: 3, Checks: 12, Documents: 40,
	}
}

// TestDocsLintSummaryLayout: at a terminal `abcd lint docs` counts the
// blockers and the warnings, each broken into rule families, largest first,
// with the command that lists a family under it, the same at 52 and 40
// columns; painted, the blockers are red and the warnings yellow.
func TestDocsLintSummaryLayout(t *testing.T) {
	m := docsLintSummary(labDocsResult(), ".abcd/docs-lint.json")
	want := []string{
		"",
		"  abcd lint docs",
		"",
		"  ✗ Blockers  3",
		"     ├─ Links resolve      2",
		"     │  abcd lint docs --show links_resolve",
		"     └─ Stray root docs    1",
		"        abcd lint docs --show stray_root_docs",
		"  ! Warnings  3",
		"     ├─ Present tense      2",
		"     │  abcd lint docs --show present_tense",
		"     └─ Harness            1",
		"        abcd lint docs --show harness",
		"",
		"  Run abcd lint docs --show links_resolve",
	}
	sameLines(t, "docs at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "docs at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if !strings.HasPrefix(colour[3], "  \x1b[31m✗ Blockers\x1b[0m") || !strings.HasPrefix(colour[8], "  \x1b[33m! Warnings\x1b[0m") {
		t.Errorf("the headlines are not painted red and yellow:\n%q\n%q", colour[3], colour[8])
	}
	for i, l := range colour {
		if sgrEscape.ReplaceAllString(l, "") != want[i] {
			t.Errorf("colour line %d without its escapes is %q, want %q", i, l, want[i])
		}
	}
}

// TestDocsLintSummaryCleanAndUnchecked: a clean lint is one fact over the
// documents read; a config arming nothing, roots holding no document and
// skipped gitignored paths are each a short warning.
func TestDocsLintSummaryCleanAndUnchecked(t *testing.T) {
	frame := summary.Frame{Width: 52, Mode: term.Mono}
	sameLines(t, "clean", summary.Render(docsLintSummary(docsLintResult{Checks: 3, Documents: 40}, "x"), frame), []string{
		"", "  abcd lint docs", "", "  ✓ 0  findings", "       40 documents read",
	})
	sameLines(t, "no rules", summary.Render(docsLintSummary(docsLintResult{}, ".abcd/docs-lint.json"), frame), []string{
		"", "  abcd lint docs", "", "  ! Nothing checked", "    No rules in .abcd/docs-lint.json", "",
	})
	got := summary.Render(docsLintSummary(docsLintResult{Checks: 3, NothingChecked: true, Pruned: []string{"a/", "b.md"}}, "x"), frame)
	sameLines(t, "no documents", got, []string{
		"", "  abcd lint docs", "",
		"  ! Nothing checked", "    No documents under the roots",
		"  ! 2 gitignored paths skipped", "    abcd lint docs --list",
		"",
		"  ✓ 0  findings", "       0 documents read",
	})
}

// docsLintRepo lays a repository whose docs hold a change-narration blocker
// and two broken links, and chdirs into it.
func docsLintRepo(t *testing.T) {
	t.Helper()
	repo := t.TempDir()
	t.Chdir(repo)
	for _, d := range []string{".abcd", "docs"} {
		if err := os.MkdirAll(filepath.Join(repo, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, ".abcd", "docs-lint.json"), []byte(docsLintConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	page := "# Page\n\nThis was previously X.\n\nSee [gone](./missing.md) and [lost](./lost.md).\n"
	if err := os.WriteFile(filepath.Join(repo, "docs", "page.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
}

// runLintDocs runs `abcd lint docs` with args, returning stdout and the exit
// code.
func runLintDocs(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(append([]string{"lint", "docs"}, args...), &stdout, &stderr)
	return stdout.String(), code
}

// TestDocsLintTerminalViewIsTheSummary: off a terminal the gate prints its
// rows and its count, as CI's log reads them; at a terminal it prints the
// summary, --list there prints the piped rows byte for byte, and --show lists
// one family's locations. The exit code is the gate's whichever is drawn.
func TestDocsLintTerminalViewIsTheSummary(t *testing.T) {
	docsLintRepo(t)
	piped, code := runLintDocs(t)
	if code != 1 || !strings.HasPrefix(piped, "docs/page.md:3: [BLOCKER present_tense/previously] ") || !strings.HasSuffix(piped, "abcd lint docs — 3 finding(s), 3 blocker(s)\n") {
		t.Fatalf("off a terminal the gate's rows changed (exit %d):\n%s", code, piped)
	}

	asTerminal(t)
	sum, code := runLintDocs(t)
	want := "\n  abcd lint docs\n\n  ✗ Blockers  3\n" +
		"     ├─ Links resolve    2\n" +
		"     │  abcd lint docs --show links_resolve\n" +
		"     └─ Present tense    1\n" +
		"        abcd lint docs --show present_tense\n" +
		"\n  Run abcd lint docs --show links_resolve\n"
	if code != 1 || sum != want {
		t.Errorf("the terminal view (exit %d):\n%s\n--- want\n%s", code, sum, want)
	}
	if list, code := runLintDocs(t, "--list"); list != piped || code != 1 {
		t.Errorf("--list at a terminal (exit %d) is not the piped rows:\n%s", code, list)
	}
	show, _ := runLintDocs(t, "--show", "links_resolve")
	if show != "\n  abcd lint docs Links resolve\n\n  docs/page.md:5\n  docs/page.md:5\n" {
		t.Errorf("--show links_resolve:\n%q", show)
	}
	if none, _ := runLintDocs(t, "--show", "harness"); !strings.HasSuffix(none, "\n  none\n") {
		t.Errorf("--show of a family with no finding:\n%s", none)
	}
	for _, args := range [][]string{{"--list", "--show", "links_resolve"}, {"--show", "links_resolve", "--json"}} {
		if _, code := runLintDocs(t, args...); code != 2 {
			t.Errorf("lint docs %s exited %d, want 2", strings.Join(args, " "), code)
		}
	}
}

// TestDocsLintSummaryOffersShowOnlyForAPlainFamily: a rule id comes from
// .abcd/docs-lint.json, which the loader does not shape-check, so a family
// that is not a plain word is never pasted into a command or a row: its
// findings are counted under one row whose command, and the Run line, is
// --list.
func TestDocsLintSummaryOffersShowOnlyForAPlainFamily(t *testing.T) {
	res := docsLintResult{
		Findings: []lint.Finding{{File: "docs/page.md", Line: 1, RuleID: "x; touch pwned #", Severity: "warn", Message: "a message"}},
		Checks:   1, Documents: 1,
	}
	m := docsLintSummary(res, ".abcd/docs-lint.json")
	for _, l := range summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}) {
		if strings.Contains(l, "; touch pwned") {
			t.Errorf("a rendered line carries the rule id: %q", l)
		}
	}
	if m.Run.Command != "abcd lint docs --list" {
		t.Errorf("Run = %q, want abcd lint docs --list", m.Run.Command)
	}
}
