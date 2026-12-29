package worktree_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
)

// plain is a Python body; indented is the same lines, the last one moved into
// the if, which changes what runs.
const (
	plain    = "def f(x):\n    if x:\n        a()\n    b()\n"
	indented = "def f(x):\n    if x:\n        a()\n        b()\n"
)

// commitFile writes rel on the branch checked out in repo and commits it.
func commitFile(repo *gittest.Repo, rel, content string) string {
	repo.Write(rel, content)
	repo.Commit("change " + rel)
	return repo.Git("rev-parse", "HEAD")
}

// mergedInto asks the exported judgement about branch against main.
func mergedInto(t *testing.T, repo *gittest.Repo, branch string) (bool, string) {
	t.Helper()
	merged, by, _ := worktree.Merged(context.Background(), repo.Root(), "refs/heads/main", "refs/heads/"+branch, repo.Git("rev-parse", branch), nil)
	return merged, by
}

func wantMerged(t *testing.T, repo *gittest.Repo, branch string, want bool) {
	t.Helper()
	if merged, by := mergedInto(t, repo, branch); merged != want {
		t.Fatalf("Merged(%s) = %v (%q), want %v", branch, merged, by, want)
	}
}

// squashOnMain lands branch on main as one commit, with another change on main
// first, so the squash is not the branch's own tree.
func squashOnMain(repo *gittest.Repo, branch string) {
	repo.Git("switch", "-q", "main")
	commitFile(repo, "other-"+branch+".txt", "other\n")
	repo.Git("merge", "-q", "--squash", branch)
	repo.Git("commit", "-q", "-m", "squash "+branch)
}

// rebaseOnMain lands each of commits on main by a cherry-pick, after another
// change on main.
func rebaseOnMain(repo *gittest.Repo, commits ...string) {
	repo.Git("switch", "-q", "main")
	commitFile(repo, "other-"+commits[0]+".txt", "other\n")
	for _, c := range commits {
		repo.Git("cherry-pick", c)
	}
}

// shimGit puts a git first on PATH that runs body and then, unless body
// exited, the real git with the same arguments.
func shimGit(t *testing.T, body string) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git unavailable")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nREAL='" + real + "'\n" + body + "\nexec \"$REAL\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestMergedKeepsWhiteSpace (iss-2612240357493007): a change that differs from
// what landed in white space alone has not landed, and neither has any other
// later change to a squash-merged branch.
func TestMergedKeepsWhiteSpace(t *testing.T) {
	start := func(t *testing.T) *gittest.Repo {
		t.Helper()
		repo, _ := repoWithCommit(t)
		commitFile(repo, "f.py", "def f(x):\n    pass\n")
		repo.Write("bin.dat", "\x00\x01 one")
		repo.Write("run.sh", "#!/bin/sh\n")
		repo.Commit("files")
		repo.Git("switch", "-q", "-c", "b")
		return repo
	}
	t.Run("an exact squash merge", func(t *testing.T) {
		repo := start(t)
		commitFile(repo, "f.py", plain)
		commitFile(repo, "bin.dat", "\x00\x01 two")
		squashOnMain(repo, "b")
		wantMerged(t, repo, "b", true)
	})
	t.Run("an exact rebase merge", func(t *testing.T) {
		repo := start(t)
		c1 := commitFile(repo, "f.py", plain)
		c2 := commitFile(repo, "bin.dat", "\x00\x01 two")
		rebaseOnMain(repo, c1, c2)
		wantMerged(t, repo, "b", true)
	})
	for name, later := range map[string]func(repo *gittest.Repo){
		"indentation alone": func(repo *gittest.Repo) { commitFile(repo, "f.py", indented) },
		"a binary file":     func(repo *gittest.Repo) { commitFile(repo, "bin.dat", "\x00\x01 three") },
		"a file's mode": func(repo *gittest.Repo) {
			repo.Git("update-index", "--chmod=+x", "run.sh")
			repo.Git("commit", "-q", "-m", "mode")
			repo.Git("checkout", "-q", "--", "run.sh")
		},
		"an empty file": func(repo *gittest.Repo) { commitFile(repo, "empty", "") },
	} {
		t.Run("a squash merge and then a commit that changes "+name, func(t *testing.T) {
			repo := start(t)
			commitFile(repo, "f.py", plain)
			commitFile(repo, "bin.dat", "\x00\x01 two")
			squashOnMain(repo, "b")
			repo.Git("switch", "-q", "b")
			later(repo)
			repo.Git("switch", "-q", "main")
			wantMerged(t, repo, "b", false)
		})
	}
	t.Run("a landed commit amended by indentation alone", func(t *testing.T) {
		repo := start(t)
		c := commitFile(repo, "f.py", plain)
		rebaseOnMain(repo, c)
		repo.Git("switch", "-q", "b")
		repo.Write("f.py", indented)
		repo.Git("commit", "-q", "-a", "--amend", "--no-edit")
		repo.Git("switch", "-q", "main")
		wantMerged(t, repo, "b", false)
	})
}

// TestMergedIsNoWhenAPatchIDCannotBeHad: a patch-id that fails is no answer,
// and no answer is unmerged.
func TestMergedIsNoWhenAPatchIDCannotBeHad(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	commitFile(repo, "f.py", plain)
	squashOnMain(repo, "b")
	wantMerged(t, repo, "b", true)
	shimGit(t, `for a in "$@"; do
  if [ "$a" = "patch-id" ]; then exit 1; fi
done`)
	wantMerged(t, repo, "b", false)
}

// TestMergedReadsPastOneCommitItCannotRead: one commit on the default branch
// whose patch git cannot show has no id and matches nothing; the others are
// still read, so a squash merge among them still counts.
func TestMergedReadsPastOneCommitItCannotRead(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	commitFile(repo, "f.py", plain)
	squashOnMain(repo, "b")
	unread := commitFile(repo, "later.txt", "later\n")
	shimGit(t, `patch= bad=
for a in "$@"; do
  case "$a" in -p) patch=1 ;; *`+unread+`*) bad=1 ;; esac
done
if [ -n "$patch" ] && [ -n "$bad" ]; then exit 128; fi`)
	wantMerged(t, repo, "b", true)
}

// TestMergedCountsOneLandedCommitOnce: the branch adds x, reverts that and adds
// x once more, then adds y. main picks the first add, the revert and y, so the
// second add is missing, and one landed commit cannot answer for two. With y in
// it the diff as a whole matches no single commit of main's either.
func TestMergedCountsOneLandedCommitOnce(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	c1 := commitFile(repo, "x.txt", "x\n")
	repo.Git("revert", "--no-edit", c1)
	c2 := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "x.txt", "x\n")
	c4 := commitFile(repo, "y.txt", "y\n")
	rebaseOnMain(repo, c1, c2, c4)
	wantMerged(t, repo, "b", false)
}

// TestMergedSeesASubmoduleChangeTheSettingsHide: diff.ignoreSubmodules in the
// repository's settings must not hide a later commit from the judgement.
func TestMergedSeesASubmoduleChangeTheSettingsHide(t *testing.T) {
	repo, _ := repoWithCommit(t)
	one := repo.Git("rev-parse", "HEAD")
	repo.Git("switch", "-q", "-c", "b")
	commitFile(repo, "f.py", plain)
	squashOnMain(repo, "b")
	repo.Git("switch", "-q", "b")
	repo.Git("update-index", "--add", "--cacheinfo", "160000,"+one+",sub")
	repo.Git("commit", "-q", "-m", "a submodule")
	repo.Git("switch", "-q", "-f", "main")
	repo.Git("config", "diff.ignoreSubmodules", "all")
	wantMerged(t, repo, "b", false)
}
