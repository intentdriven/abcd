package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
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
// command and for a file tool. The session stands in another repository, which
// answers, so the question left open is the one about the checkout named.
func TestGuardHookSaysWhenGitLeavesTheCheckoutUnjudged(t *testing.T) {
	repo, pipe := pipeIncludedRepo(t)
	writeUnder(t, repo, "README.md", "x\n")
	other := realPath(t, t.TempDir())
	gitInitAt(t, other)
	for _, call := range []struct {
		tool  string
		input map[string]any
	}{
		{"Bash", map[string]any{"command": "echo y >> " + filepath.Join(repo, "README.md")}},
		{"Bash", map[string]any{"command": "git -C " + repo + " commit -m x"}},
		{"Write", map[string]any{"file_path": filepath.Join(repo, "README.md"), "content": "y"}},
	} {
		c := heldCall{session: "s1", cwd: other, tool: call.tool, input: call.input}
		a := runGuardHookWithin(t, c.payload(t), pipe, time.Minute)
		if isDeny(a.stdout) {
			t.Errorf("%s %v with git stalled was refused: %s", call.tool, call.input, a.stdout)
		}
		if a.code != 1 || !strings.Contains(a.stderr, "NOT CHECKED") || !strings.Contains(a.stderr, "main checkout") {
			t.Errorf("%s %v with git stalled: exit %d, stderr %q, want exit 1 saying the main checkout was not checked",
				call.tool, call.input, a.code, a.stderr)
		}
	}
}

// TestGuardHookSaysWhenGitCannotReadTheCheckout: a git that fails for another
// reason than a plain no leaves the change unjudged, and the hook says so. A
// plain no is an answer: a pull of a default branch never fetched says nothing.
func TestGuardHookSaysWhenGitCannotReadTheCheckout(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	run := func(tool string, input map[string]any) (string, string, int) {
		return runGuard(heldCall{session: "s1", cwd: f.main, tool: tool, input: input}.payload(t), "guard", "hook")
	}
	gitFixture(t, f.main, "remote", "remove", "origin")
	if stdout, stderr, code := run("Bash", map[string]any{"command": "git pull"}); code != 0 || isDeny(stdout) || stderr != "" {
		t.Errorf("a pull with no remote: exit %d, stdout %q, stderr %q, want silence", code, stdout, stderr)
	}
	if err := os.WriteFile(filepath.Join(f.main, ".git", "index"), []byte("not an index\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for tool, input := range map[string]map[string]any{
		"Bash":  {"command": "echo y >> README.md"},
		"Write": {"file_path": filepath.Join(f.main, "README.md"), "content": "y"},
	} {
		stdout, stderr, code := run(tool, input)
		if isDeny(stdout) {
			t.Errorf("%s with a damaged index was refused: %s", tool, stdout)
		}
		if code != 1 || !strings.Contains(stderr, "NOT CHECKED") || !strings.Contains(stderr, "main checkout") {
			t.Errorf("%s with a damaged index: exit %d, stderr %q, want exit 1 saying the main checkout was not checked",
				tool, code, stderr)
		}
	}
}

// TestGuardHookReadsTheLocalTierAsTheCheckout: a git command run from the
// local tier of a main checkout acts on the checkout, unless the folder is a
// bare repository or the line makes a repository there. A patch applied from
// there reaches no tracked file.
func TestGuardHookReadsTheLocalTierAsTheCheckout(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	scratch := filepath.Join(f.main, ".abcd", ".work.local", "scratch")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	gitFixture(t, scratch, "clone", "-q", "--bare", filepath.Join(filepath.Dir(f.main), "origin.git"), "bare.git")
	for _, c := range []string{
		"git -C " + f.main + " apply fix.diff",
		"git commit -am x",
		"git reset --hard",
		"git checkout other",
		"git stash",
		"git -C . commit -m x",
		"gh pr checkout 5",
		// A repository made elsewhere, or in a folder the line does not fix, is
		// not one made here, and a clone may have failed before a `;`.
		"d=$(mktemp -d); git init \"$d\" && git add -A && git commit -m x",
		"git clone -q " + filepath.Join(filepath.Dir(f.main), "origin.git") + " .; git commit --allow-empty -m x",
		"git init " + filepath.Join(filepath.Dir(f.main), "elsewhere") + " && git commit -m x",
	} {
		if reason := verdictIn(t, scratch, c); !mainDenied(reason) {
			t.Errorf("%q from the local tier: reason = %q, want the main-checkout deny", c, reason)
		}
	}
	for _, c := range []string{
		"git init && git commit --allow-empty -m x",
		"git init -q\ngit commit --allow-empty -m x",
		"git init -q -b main . && git add -A && git commit -m x",
		"git init " + scratch + " && git -C " + scratch + " commit --allow-empty -m x",
		"git clone -q " + filepath.Join(filepath.Dir(f.main), "origin.git") + " . && git commit --allow-empty -m x",
		"git status && git log --oneline | head",
		"git apply fix.diff",
		"git -C bare.git symbolic-ref HEAD refs/heads/main",
		"git -C bare.git branch -m main trunk",
		"cd bare.git && git symbolic-ref HEAD refs/heads/main",
	} {
		if reason := verdictIn(t, scratch, c); mainDenied(reason) {
			t.Errorf("%q changes nothing in the checkout and was refused: %s", c, reason)
		}
	}
}

// TestGuardHookSaysTheCheckoutWentUnjudgedOnAnAllowedDelete: the note that a
// delete the person allowed runs says too that git left the main checkout
// unjudged.
func TestGuardHookSaysTheCheckoutWentUnjudgedOnAnAllowedDelete(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	withProver(t, unprovable)
	t.Chdir(f.main)
	if err := os.WriteFile(filepath.Join(f.main, ".git", "index"), []byte("not an index\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const line = "git branch -D other && echo y >> README.md"
	if _, stderr, code := runGuard("", "guard", "allow", "--once", "--command", line); code != 0 {
		t.Fatalf("guard allow: exit %d (%s)", code, stderr)
	}
	stdout, stderr, code := runGuard(preToolUse(t, "Bash", line, f.main), "guard", "hook")
	if code != 0 || isDeny(stdout) || !strings.Contains(stdout, "allowed this exact command once") || !strings.Contains(stdout, "main checkout") {
		t.Fatalf("the allowed line: exit %d, stdout %q, stderr %q; want it admitted, saying the main checkout was not judged", code, stdout, stderr)
	}
}

// TestGuardHookReadsAWholeListOfTrackedFiles: a checkout whose list of tracked
// files runs past a megabyte is judged on all of it.
func TestGuardHookReadsAWholeListOfTrackedFiles(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	writeUnder(t, f.main, "mkdocs.yml", "x\n")
	gitFixture(t, f.main, "add", "mkdocs.yml")
	// The long names are index entries only, and sort before the file asked about.
	var entries strings.Builder
	for i := range 5000 {
		fmt.Fprintf(&entries, "100644 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391\ta/%s%05d\n", strings.Repeat("n", 230), i)
	}
	cmd := exec.Command("git", "update-index", "--add", "--index-info")
	cmd.Dir, cmd.Env, cmd.Stdin = f.main, gittest.Env(t), strings.NewReader(entries.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git update-index: %v\n%s", err, out)
	}
	if reason := verdictIn(t, f.main, "rm *.yml"); !mainDenied(reason) {
		t.Errorf("removing a tracked file that sorts past a megabyte of names: reason = %q, want the main-checkout deny", reason)
	}
}
