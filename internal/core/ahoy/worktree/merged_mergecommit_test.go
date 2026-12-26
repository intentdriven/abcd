package worktree_test

import "testing"

// TestMergedRefusesAMergeCommitsOwnWork: the ordinary commit is picked onto
// main, while a file added inside the merge commit exists on the branch alone.
func TestMergedRefusesAMergeCommitsOwnWork(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	c := commitFile(repo, "a1.txt", "a1\n")
	repo.Git("switch", "-q", "main")
	commitFile(repo, "m.txt", "m\n")
	repo.Git("switch", "-q", "b")
	repo.Git("merge", "-q", "--no-commit", "--no-ff", "main")
	commitFile(repo, "only-here.txt", "work of the merge\n")
	rebaseOnMain(repo, c)
	wantMerged(t, repo, "b", false)
}

// TestMergedCountsASquashOfABranchThatMergedMainCleanly: a squash merge still
// counts for a branch that took main in along the way without a conflict.
func TestMergedCountsASquashOfABranchThatMergedMainCleanly(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	commitFile(repo, "a1.txt", "a1\n")
	repo.Git("switch", "-q", "main")
	commitFile(repo, "m.txt", "m\n")
	repo.Git("switch", "-q", "b")
	repo.Git("merge", "-q", "--no-ff", "-m", "merge main", "main")
	commitFile(repo, "a2.txt", "a2\n")
	squashOnMain(repo, "b")
	wantMerged(t, repo, "b", true)
}
