package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/repolint"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// labLintResult is a result holding the lint lab's real counts (Design labs,
// CLI output, lint): 150 errors and 42 warnings, by what each line carries.
func labLintResult() repolint.Result {
	var res repolint.Result
	add := func(n int, rule string, sev repolint.Severity, msg string) {
		for i := range n {
			res.Findings = append(res.Findings, repolint.Finding{RuleID: rule, Severity: sev, File: "internal/x_test.go", Line: i + 1, Message: msg})
			if sev == repolint.SeverityError {
				res.Blockers++
			} else {
				res.Warnings++
			}
		}
	}
	add(89, "privacy-hygiene", repolint.SeverityError, "committed file contains an absolute local path")
	add(47, "privacy-hygiene", repolint.SeverityError, "committed file contains a non-reserved IPv4 address")
	add(11, "privacy-hygiene", repolint.SeverityError, "committed file contains a non-reserved IPv6 address")
	add(3, "privacy-hygiene", repolint.SeverityError, "committed file contains a non-reserved MAC address")
	add(38, "privacy-hygiene", repolint.SeverityWarn, "committed file contains a LAN hostname")
	add(2, "privacy-hygiene", repolint.SeverityWarn, "committed file contains a device hostname")
	add(2, "docs-currency", repolint.SeverityWarn, "possible change-narration")
	res.ExitCode = 2
	return res
}

// lintLabLines is the lab's counts drawn: the approved mock, each severity a
// headline with the groups that clear it, largest first.
var lintLabLines = []string{
	"",
	"  abcd lint",
	"",
	"  ✗ Errors    150",
	"     ├─ Local paths          89",
	"     │  abcd lint --show local-paths",
	"     └─ Network addresses    61",
	"        abcd lint --show addresses",
	"  ! Warnings   42",
	"     ├─ Host names           40",
	"     │  abcd lint --show hostnames",
	"     └─ Docs wording          2",
	"        abcd lint docs",
	"",
	"  Run abcd lint --show local-paths",
}

// TestLintSummaryIsTheMock: the lab's 192 findings are four group rows under
// two headlines, with one command each and the largest error group's command
// to run, at 52 columns and at 40 (where nothing needs cutting); painted, the
// errors are red, the warnings yellow, and the text is the plain one.
func TestLintSummaryIsTheMock(t *testing.T) {
	m := lintSummary(labLintResult())
	for _, width := range []int{52, 40} {
		got := summary.Render(m, summary.Frame{Width: width, Mode: term.Mono})
		if strings.Join(got, "\n") != strings.Join(lintLabLines, "\n") {
			t.Errorf("the lint summary at %d:\n--- got\n%s\n--- want\n%s", width, strings.Join(got, "\n"), strings.Join(lintLabLines, "\n"))
		}
	}
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if colour[3] != "  \x1b[31m✗ Errors\x1b[0m    \x1b[1m150\x1b[0m" || colour[8] != "  \x1b[33m! Warnings\x1b[0m   \x1b[1m42\x1b[0m" {
		t.Errorf("the headlines are not painted red and yellow:\n%q\n%q", colour[3], colour[8])
	}
	for i, l := range colour {
		if sgrEscape.ReplaceAllString(l, "") != lintLabLines[i] {
			t.Errorf("colour line %d without its escapes is %q, want %q", i, l, lintLabLines[i])
		}
	}
}

// TestLintSummaryClean: a clean run is one marked fact and no Run line.
func TestLintSummaryClean(t *testing.T) {
	got := summary.Render(lintSummary(repolint.Result{}), summary.Frame{Width: 52, Mode: term.Mono})
	want := []string{"", "  abcd lint", "", "  ✓ 0  findings", "       Conforms to the conventions"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the clean summary:\n%s", strings.Join(got, "\n"))
	}
}

// TestLintGroupOf: each finding falls in the group of what clears it, the
// privacy rule's by what the line carries.
func TestLintGroupOf(t *testing.T) {
	for _, c := range []struct{ rule, msg, want string }{
		{"privacy-hygiene", "committed file contains an absolute local path", "local-paths"},
		{"privacy-hygiene", "committed file contains a non-reserved MAC address", "addresses"},
		{"privacy-hygiene", "committed file contains a device hostname", "hostnames"},
		{"privacy-hygiene", "committed file contains a live agent-session URL", "tool-traces"},
		{"privacy-hygiene", "committed file contains a GitHub PAT (ghp_)", "secrets"},
		{"privacy-hygiene", "not scanned: over the 4 MiB privacy-scan cap; split the file or verify it by hand", "not-scanned"},
		{"docs-currency", "possible change-narration", "docs"},
		{"three-tier-layout", "missing the committed work tier (must be a directory)", "layout"},
		{"decision-durability", "no committed decisions/ folder", "decisions"},
		{"some-new-rule", "anything", "other"},
	} {
		if got := lintGroupOf(repolint.Finding{RuleID: c.rule, Message: c.msg}); got != c.want {
			t.Errorf("%s %q is in %q, want %q", c.rule, c.msg, got, c.want)
		}
	}
}

// TestLintGroupOfCoversEveryPrivacyLabel pins lintGroupOf's words against the
// scanner's own labels: every pattern the privacy rule reads (the network set
// and the harness-leak class) falls in the group its kind says, so a relabel
// that drops the word the group is matched on fails here instead of moving
// its findings to Secrets.
func TestLintGroupOfCoversEveryPrivacyLabel(t *testing.T) {
	patterns := append(scanner.NetworkPatterns(), scanner.HarnessLeakPatterns()...)
	if len(patterns) == 0 {
		t.Fatal("the scanner reports no pattern for the privacy rule")
	}
	for _, p := range patterns {
		want := "addresses"
		switch {
		case scanner.IsHarnessLeakKind(p.Kind):
			want = "tool-traces"
		case strings.HasSuffix(p.Kind, "hostname"):
			want = "hostnames"
		}
		msg := "committed file contains a " + p.Label
		if got := lintGroupOf(repolint.Finding{RuleID: "privacy-hygiene", Message: msg}); got != want {
			t.Errorf("pattern %s (%s) labelled %q is in %q, want %q", p.Name, p.Kind, p.Label, got, want)
		}
	}
}

// TestLintGroupOfReadsTheRulesRealMessages runs the real privacy rule over a
// repository holding one specimen of each class, assembled at run time so
// this file carries none, and holds each finding to its group: the rule's own
// sentence, not a copy of it, is what lintGroupOf is matched against.
func TestLintGroupOfReadsTheRulesRealMessages(t *testing.T) {
	repo := lintRepo(t, true)
	specimens := map[string]struct{ body, group string }{
		"path.md":    {"see " + "/ho" + "me/zed/notes.txt for it\n", "local-paths"},
		"address.md": {"peer reachable at " + strings.Join([]string{"100", "64", "3", "9"}, ".") + "\n", "addresses"},
		"host.md":    {"ssh into " + strings.Join([]string{"printer", "local"}, ".") + "\n", "hostnames"},
		"session.md": {"Run recorded at https://agent-host.dev/code/session_" + testsecret.Synthetic(17, 22) + "\n", "tool-traces"},
		"footer.md":  {"Generated with [Some Tool](https://tool.dev)\n", "tool-traces"},
	}
	for name, s := range specimens {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(s.body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGitT(t, repo, "add", "-A")
	res, err := repolint.Evaluate(repolint.DefaultRules(), repolint.Context{RepoRoot: repo})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range res.Findings {
		s, ok := specimens[f.File]
		if f.RuleID != "privacy-hygiene" || !ok {
			continue
		}
		seen[f.File] = true
		if got := lintGroupOf(f); got != s.group {
			t.Errorf("%s: %q is in %q, want %q", f.File, f.Message, got, s.group)
		}
	}
	for name := range specimens {
		if !seen[name] {
			t.Errorf("the privacy rule raised no finding on %s; the specimen no longer matches", name)
		}
	}
}

// TestLintDrawsTheSummary is the front door: bare lint draws the summary (no
// rule id, no fix sentence), --show lists one group's locations, --list keeps
// every finding as it was, --json is the same payload with or without --list,
// and the exit code is the tri-state whichever is asked.
func TestLintDrawsTheSummary(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	repo := lintRepo(t, false)
	t.Chdir(repo)

	run := func(args ...string) (string, int) {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		return stdout.String(), code
	}
	text, code := run("lint")
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	for _, want := range []string{"\n  abcd lint\n\n", "  ✗ Errors", "└─ Folder layout", "        abcd lint --show layout\n", "\n  Run abcd lint --show layout\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("the summary does not carry %q:\n%s", want, text)
		}
	}
	for _, absent := range []string{"three-tier-layout", "fix:", "\x1b"} {
		if strings.Contains(text, absent) {
			t.Errorf("the summary carries %q:\n%s", absent, text)
		}
	}
	shown, code := run("lint", "--show", "layout")
	if code != 2 || !strings.Contains(shown, "\n  abcd lint folder layout\n\n") || !strings.Contains(shown, ".abcd/work") {
		t.Errorf("--show layout (exit %d):\n%s", code, shown)
	}
	if none, _ := run("lint", "--show", "hostnames"); !strings.Contains(none, "  none\n") {
		t.Errorf("--show of an empty group:\n%s", none)
	}
	listed, code := run("lint", "--list")
	if code != 2 || !strings.Contains(listed, "[three-tier-layout]") || !strings.Contains(listed, "error(s)") {
		t.Errorf("--list is not the detail (exit %d):\n%s", code, listed)
	}
	plain, _ := run("lint", "--json")
	withList, _ := run("lint", "--list", "--json")
	if plain != withList {
		t.Errorf("--list changes the payload:\n%s\n---\n%s", plain, withList)
	}
}

// TestLintDetailFlagsRefuse: --list with --show, a --show naming no group and
// --show with --json refuse with exit 2, never repeating the value given.
func TestLintDetailFlagsRefuse(t *testing.T) {
	for _, args := range [][]string{
		{"lint", "--list", "--show", "docs"},
		{"lint", "--show", "bogus-group"},
		{"lint", "--show", "docs", "--json"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		msg := stdout.String() + stderr.String()
		if code != 2 {
			t.Errorf("%v exited %d, want 2:\n%s", args, code, msg)
		}
		if strings.Contains(msg, "bogus-group") {
			t.Errorf("%v repeats the value given:\n%s", args, msg)
		}
	}
}
