package worktree_test

import (
	"slices"
	"strings"
	"testing"
)

// TestMergedTakesASquashOfABranchThatKeptOnlyItsOwnSide pins what a squash can
// leave behind besides the branch's own drafts: b merges g keeping only b's
// side, g is deleted with git's safe delete, and b lands as one squash commit.
// The commit holds the net change from every earlier state to b's tip, so b is
// merged, and g's work then stands on b alone.
func TestMergedTakesASquashOfABranchThatKeptOnlyItsOwnSide(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "g")
	side := commitFile(repo, "side.txt", "side work\n")
	repo.Git("switch", "-q", "-c", "b", "main")
	commitFile(repo, "x.txt", "x\n")
	repo.Git("merge", "-q", "--no-ff", "-s", "ours", "-m", "keep only this side", "g")
	repo.Git("branch", "-d", "g")
	repo.Git("switch", "-q", "main")
	commitFile(repo, "m.txt", "m\n")
	repo.Git("merge", "-q", "--squash", "b")
	repo.Git("commit", "-q", "-m", "squash b")

	if merged, by := mergedInto(t, repo, "b"); !merged || by != "content" {
		t.Fatalf("merged %v by %q, want merged by content", merged, by)
	}
	if got := repo.Git("ls-tree", "--name-only", "main"); repo.Git("branch", "--contains", side) == "" || slices.Contains(strings.Split(got, "\n"), "side.txt") {
		t.Fatalf("g's work is held by b and is not on main: main holds %q", got)
	}
}

// TestMergedKeepsASquashWhoseTakeBackConflicts pins the limit of what a squash
// need not have had (iss-2612251828580021): b changes a line, restores it and
// adds a file, main changes that line its own way, and b lands as one squash
// commit. Everything b ends with is on main, but the net change from b's first
// commit restores the line and conflicts there, so b is not shown merged.
func TestMergedKeepsASquashWhoseTakeBackConflicts(t *testing.T) {
	repo := cut(t, map[string]string{"l.txt": "1\n2\n3\n4\n5\n"})
	commitFile(repo, "l.txt", "1\n2\nbranch\n4\n5\n")
	repo.Write("new.txt", "new\n")
	commitFile(repo, "l.txt", "1\n2\n3\n4\n5\n")
	repo.Git("switch", "-q", "main")
	commitFile(repo, "l.txt", "1\n2\nmain\n4\n5\n")
	squashOnMain(repo, "b")
	oneAncestor(t, repo)
	if got := repo.Git("diff", "--name-only", "b", "main", "--", "new.txt"); got != "" {
		t.Fatalf("main holds the file b added: they differ in %q", got)
	}
	wantMerged(t, repo, "b", false)
}
