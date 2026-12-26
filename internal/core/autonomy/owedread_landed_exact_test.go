package autonomy

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// landByPatch pushes branch without -u, lets land put its work on main, then
// pushes main, edits file there again so that merging branch conflicts, and
// deletes and prunes the branch's remote: what is left to judge branch by is
// its commits.
func (f *fx) landByPatch(branch string, land func()) {
	f.t.Helper()
	f.git("push", "-q", "origin", branch)
	land()
	f.git("push", "-q", "origin", "main")
	f.git("push", "-q", "origin", "--delete", branch)
	f.git("fetch", "-q", "--prune", "origin")
}

// mergeConflicts reports whether merging branch into the default branch
// conflicts. git names the tree it merged, and exits 1 where that tree has a
// conflict. It exits 1 with no tree for a name it cannot merge, and with
// another status where it cannot run the command, so both are errors.
func (f *fx) mergeConflicts(branch string) (bool, error) {
	cmd := exec.Command("git", "-C", f.root, "merge-tree", "--write-tree", "origin/main", branch)
	cmd.Env = gittest.Env(f.t)
	out, err := cmd.Output()
	if err == nil {
		return false, nil
	}
	tree, _, _ := strings.Cut(string(out), "\n")
	if gitutil.ExitCode(err) == 1 && gitutil.IsFullSHA(tree) {
		return true, nil
	}
	return false, fmt.Errorf("git made no merge of %s into origin/main: %w", branch, err)
}

// cherrySaysLanded fails the test unless merging branch into the default
// branch conflicts and `git cherry` marks every commit it lists as upstream:
// the case in which the stop check must not take git cherry's word.
func (f *fx) cherrySaysLanded(branch string) {
	f.t.Helper()
	conflicts, err := f.mergeConflicts(branch)
	if err != nil {
		f.t.Fatal(err)
	}
	if !conflicts {
		f.t.Fatalf("merging %s into origin/main does not conflict", branch)
	}
	out := f.git("cherry", "origin/main", branch)
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "- ") {
			f.t.Fatalf("git cherry does not show %s as upstream: %q", branch, out)
		}
	}
}

// notTold fails the test unless branch is neither owed as unpushed nor passed
// over as landed: the read says it could not tell.
func notTold(t *testing.T, owed Owed, branch string) {
	t.Helper()
	want := branch + " is not counted as unpushed: it could not be told whether it has landed"
	if has(owed, OwedUnpushed, branch) || !strings.Contains(strings.Join(owed.Notes, " "), want) {
		t.Fatalf("want %q in a note and nothing owed: %s", want, describe(owed))
	}
}

// TestABranchLandedWithOtherWhiteSpaceIsNotCalledLanded
// (iss-2612240357493007): `git cherry` leaves white space out, and a change
// that differs in indentation alone is not the same change.
func TestABranchLandedWithOtherWhiteSpaceIsNotCalledLanded(t *testing.T) {
	f := newFx(t)
	f.change("main", "a.py", "if x:\n    a()\n")
	f.git("push", "-q", "origin", "main")
	f.git("branch", "feat/ws")
	f.change("feat/ws", "a.py", "if x:\n    a()\n    b()\n")
	f.own("feat/ws")
	f.landByPatch("feat/ws", func() { f.change("main", "a.py", "if x:\n    a()\nb()\n") })
	f.cherrySaysLanded("feat/ws")
	notTold(t, f.read(false), "feat/ws")
}

// TestABranchWithWorkInAMergeCommitIsNotCalledLanded (iss-2612250414341660):
// what a branch keeps in a merge commit is outside the list `git cherry` gives,
// so a list that is all upstream says nothing about it.
func TestABranchWithWorkInAMergeCommitIsNotCalledLanded(t *testing.T) {
	f := newFx(t)
	f.git("branch", "feat/merge")
	c := f.change("feat/merge", "a1.txt", "a1\n")
	f.own("feat/merge")
	f.change("main", "m.txt", "m\n")
	f.git("checkout", "-q", "feat/merge")
	f.git("merge", "-q", "--no-commit", "--no-ff", "main")
	f.repo.Write("only-here.txt", "work of the merge\n")
	f.git("add", "--", "only-here.txt")
	f.git("commit", "-q", "-m", "merge main")
	f.git("checkout", "-q", "main")
	f.landByPatch("feat/merge", func() {
		f.git("cherry-pick", c)
		f.change("main", "a1.txt", "a1, edited\n")
	})
	f.cherrySaysLanded("feat/merge")
	notTold(t, f.read(false), "feat/merge")
}

// TestAMergeGitCannotMakeIsNoConflict: the two tests above rest on the merge
// conflicting, so their check of that must not pass where git made no merge at
// all.
func TestAMergeGitCannotMakeIsNoConflict(t *testing.T) {
	f := newFx(t)
	refused := func(t *testing.T) {
		t.Helper()
		if conflicts, err := f.mergeConflicts("no-such-branch"); err == nil {
			t.Errorf("a merge git did not make reads as conflicts=%v with no error", conflicts)
		}
	}
	t.Run("a name git cannot merge", refused)
	t.Run("a git that cannot run the command", func(t *testing.T) {
		// git answers 129 to a command line it does not understand, as one
		// older than `merge-tree --write-tree` does.
		bin := t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nexit 129\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		refused(t)
	})
}
