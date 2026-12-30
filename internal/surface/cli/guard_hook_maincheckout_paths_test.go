package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestGuardHookReadsALinkAndASpacedNameAsGitDoes: removing a link changes the
// link and never what it points to, a name that begins with a space is that
// name, and asking gh for its help switches nothing.
func TestGuardHookReadsALinkAndASpacedNameAsGitDoes(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	if err := os.WriteFile(filepath.Join(f.main, " lead.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{
		filepath.Join(f.main, "out"):       outside,
		filepath.Join(f.wt, "readme-link"): filepath.Join(f.main, "README.md"),
		filepath.Join(f.wt, "docs-link"):   filepath.Join(f.main, "docs"),
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	gitFixture(t, f.main, "add", " lead.txt", "out")
	gitFixture(t, f.main, "commit", "-q", "-m", "a spaced name and a tracked link")

	for _, c := range []string{"rm readme-link", "rm -f docs-link", "rm -rf " + filepath.Join(f.wt, "docs-link")} {
		if reason := verdictIn(t, f.wt, c); mainDenied(reason) {
			t.Errorf("%q removes a link in a worktree and was refused: %s", c, reason)
		}
	}
	// A slash after the link's name goes through it to what it points to.
	if reason := verdictIn(t, f.wt, "rm -rf docs-link/"); !mainDenied(reason) {
		t.Errorf("a removal through a link: reason = %q, want the main-checkout deny", reason)
	}
	for _, c := range []string{"rm out", "echo y > \" lead.txt\"", "rm \" lead.txt\""} {
		if reason := verdictIn(t, f.main, c); !mainDenied(reason) {
			t.Errorf("%q in a main checkout: reason = %q, want the main-checkout deny", c, reason)
		}
	}
	if reason := hookCall(t, "", f.main, "Write", filepath.Join(f.main, " lead.txt")); !mainDenied(reason) {
		t.Errorf("a file tool's write to a spaced name: reason = %q", reason)
	}
	for _, c := range []string{"gh pr checkout --help", "gh pr checkout -h"} {
		if reason := verdictIn(t, f.main, c); mainDenied(reason) {
			t.Errorf("%q asks for help and was refused: %s", c, reason)
		}
	}
}

// TestGuardHookSaysWhenGitLeavesTheCheckoutUnjudged: what git does not answer
// about is not refused, and the hook says it was not checked, for a shell
// command and for a file tool.
func TestGuardHookSaysWhenGitLeavesTheCheckoutUnjudged(t *testing.T) {
	repo, pipe := pipeIncludedRepo(t)
	writeUnder(t, repo, "README.md", "x\n")
	for tool, input := range map[string]map[string]any{
		"Bash":  {"command": "echo y >> README.md"},
		"Write": {"file_path": filepath.Join(repo, "README.md"), "content": "y"},
	} {
		c := heldCall{session: "s1", cwd: repo, tool: tool, input: input}
		a := runGuardHookWithin(t, c.payload(t), pipe, time.Minute)
		if isDeny(a.stdout) {
			t.Errorf("%s with git stalled was refused: %s", tool, a.stdout)
		}
		if a.code != 1 || !strings.Contains(a.stderr, "NOT CHECKED") || !strings.Contains(a.stderr, "main checkout") {
			t.Errorf("%s with git stalled: exit %d, stderr %q, want exit 1 saying the main checkout was not checked", tool, a.code, a.stderr)
		}
	}
}
