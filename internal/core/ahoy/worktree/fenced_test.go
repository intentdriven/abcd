package worktree_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
)

// fencedReason is what list and prune say of a lane a fenced launch holds.
const fencedReason = "in a fenced launch; its state is unknown until the launch ends"

// noneRanIn fails when a start of git names the folder at dir.
func noneRanIn(t *testing.T, starts []string, dir string) {
	t.Helper()
	for _, s := range gittest.StartsIn(starts, dir) {
		t.Errorf("git ran in the held lane: %s", s)
	}
}

// TestListSaysALaneIsInAFencedLaunch (itd-2610161621364075, criterion 2): a
// lane a launch holds is listed on the branch the checkout's own record names
// and judged by nothing, and no git starts in it; the lane beside it is judged
// as before, and the held one is too once the launch has ended.
func TestListSaysALaneIsInAFencedLaunch(t *testing.T) {
	repo, home := repoWithCommit(t)
	held := addToLane(t, repo, "held")
	addToLane(t, repo, "free")
	gitDir, restore := gittest.HoldLane(t, held)
	starts := gittest.RecordGit(t)

	got, err := worktree.List(repo.Root(), worktree.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r := rowNamed(t, got.Worktrees, "held")
	if r.Reason != fencedReason || r.Branch != "held" || r.Where != worktree.WhereStore || r.State != "" || r.Merged != "" {
		t.Errorf("the held lane's row: %+v", r)
	}
	if strings.Contains(r.Reason, home) || strings.Contains(r.Reason, filepath.Dir(gitDir)) {
		t.Errorf("the reason names the launch's folder: %q", r.Reason)
	}
	if r := rowNamed(t, got.Worktrees, "free"); r.State != "clean" || r.Reason != "" {
		t.Errorf("the lane beside it: %+v", r)
	}
	noneRanIn(t, starts(), held)

	restore()
	got, err = worktree.List(repo.Root(), worktree.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r := rowNamed(t, got.Worktrees, "held"); r.State != "clean" || r.Reason != "" {
		t.Errorf("once the launch has ended: %+v", r)
	}
}

// TestListAllSaysALaneIsInAFencedLaunch: under --all each lane is read from
// its own checkout. A held worktree's branch comes from the checkout a sibling
// names, or from the one the caller stands in, and where neither can say it is
// left out; a held lane is never read as one whose checkout is gone.
func TestListAllSaysALaneIsInAFencedLaunch(t *testing.T) {
	repo, _ := repoWithCommit(t)
	held := addToLane(t, repo, "held")
	gittest.HoldLane(t, held)
	starts := gittest.RecordGit(t)
	row := func(here string) (worktree.LaneListing, worktree.Row) {
		t.Helper()
		got, err := worktree.ListAll(worktree.AllOptions{Here: here})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Lanes) != 1 {
			t.Fatalf("lanes: %+v", got.Lanes)
		}
		return got.Lanes[0], rowNamed(t, got.Lanes[0].Worktrees, "held")
	}
	if l, r := row(""); l.Reason != "" || r.Reason != fencedReason || r.Branch != "" {
		t.Errorf("alone, from nowhere: lane %q, row %+v", l.Reason, r)
	}
	if _, r := row(repo.Root()); r.Reason != fencedReason || r.Branch != "held" {
		t.Errorf("alone, from its checkout: %+v", r)
	}
	addToLane(t, repo, "free")
	if _, r := row(""); r.Reason != fencedReason || r.Branch != "held" {
		t.Errorf("beside another lane, from nowhere: %+v", r)
	}
	noneRanIn(t, starts(), held)
}

// TestListSaysAGitFileItCannotRead: a lane whose .git file cannot be read may
// be held, so it is left unjudged and no git starts in it.
func TestListSaysAGitFileItCannotRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	repo, _ := repoWithCommit(t)
	p := addToLane(t, repo, "shut")
	if err := os.Chmod(filepath.Join(p, ".git"), 0); err != nil {
		t.Fatal(err)
	}
	starts := gittest.RecordGit(t)
	got, err := worktree.List(repo.Root(), worktree.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r := rowNamed(t, got.Worktrees, "shut"); r.Branch != "shut" || r.State != "" ||
		r.Reason != "its .git file cannot be read, so whether a fenced launch holds it is unknown" {
		t.Errorf("the row: %+v", r)
	}
	noneRanIn(t, starts(), p)
}

// TestPruneRemovesNoLaneAFencedLaunchHolds: a merged, clean worktree prune
// would reclaim is kept while a launch holds it, for the whole lane, for one
// name and for a name given as quiet, saying so; a launch that begins between
// the judgement and the removal keeps it too.
func TestPruneRemovesNoLaneAFencedLaunchHolds(t *testing.T) {
	repo, home := pruneFixture(t)
	p := mergedWorktree(t, repo, "held")
	_, restore := gittest.HoldLane(t, p)
	starts := gittest.RecordGit(t)
	for what, got := range map[string]worktree.Pruned{
		"prune":               prune(t, repo, worktree.PruneOptions{}),
		"a dry run":           prune(t, repo, worktree.PruneOptions{DryRun: true}),
		"prune of that name":  pruneOne(t, repo, "held", worktree.PruneOptions{}),
		"prune naming it yes": prune(t, repo, worktree.PruneOptions{Yes: []string{"held"}, QuietDays: 1}),
	} {
		if r := pruneRow(t, got, "held"); r.Outcome != worktree.OutcomeKept || r.Reason != fencedReason || r.Branch != "held" {
			t.Errorf("%s: %+v", what, r)
		}
	}
	noneRanIn(t, starts(), p)
	if !exists(p) || len(notesEntries(t, repo, home)) != 0 {
		t.Error("a held lane was removed or archived")
	}

	restore()
	began := func(string) (bool, string) { gittest.HoldLane(t, p); return false, "" }
	if r := pruneRow(t, prune(t, repo, worktree.PruneOptions{PreRemove: began}), "held"); r.Outcome != worktree.OutcomeKept || r.Reason != fencedReason {
		t.Errorf("a launch that began before the removal: %+v", r)
	}
	if !exists(p) || !listed(t, repo, p) {
		t.Error("the lane a launch had just taken was removed")
	}
}
