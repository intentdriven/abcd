package loop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The worktree of a lane that has ended (done, handed back, discarded) is no
// peer at work: what its branch moved holds no issue, and one that cannot be
// read stops no drain move. A lane that has not ended stays a peer.

// issueLaneAwaiting starts a run for the issue key and walks its lane to the
// implementer's await.
func issueLaneAwaiting(t *testing.T, repo *gittest.Repo, key string) (string, Lane, string) {
	t.Helper()
	start, err := Start(repo.Root(), key, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for range len(Sequence) {
		st, err := ReadState(repo.Root(), start.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if st.Lanes[0].awaiting() != nil {
			break
		}
		if _, err := advance(repo.Root(), start.RunID, DefaultStages(), Options{}); err != nil {
			t.Fatal(err)
		}
	}
	st, err := ReadState(repo.Root(), start.RunID)
	if err != nil {
		t.Fatal(err)
	}
	return start.RunID, st.Lanes[0], filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), start.RunID, "lane-1")
}

// commitAllInLane commits everything in the lane's worktree.
func commitAllInLane(repo *gittest.Repo, l Lane, message string) {
	repo.Git("-C", l.Worktree, "add", "-A")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", message)
}

func TestADrainPassesOverTheWorktreeOfAnEndedLane(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, worktree string){
		"as it stands":        func(*testing.T, string) {},
		"its git file broken": func(t *testing.T, worktree string) { breakGitFile(t, worktree) },
		"removed by hand": func(t *testing.T, worktree string) {
			if err := os.RemoveAll(worktree); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo := drainRepo(t)
			runID, l, dir := issueLaneAwaiting(t, repo, secondIssue)
			splitRecord(t, l.Worktree, eligibleIssue)
			commitAllInLane(repo, l, "one id in two folders")

			_, err := Drain(repo.Root(), Options{}, DrainOptions{})
			r := mustRefusal(t, err)
			if r.Check != CheckPeers || !strings.Contains(r.Reason, "(branch "+l.Branch+") could not be read") {
				t.Fatalf("a lane that has not ended is a peer: %+v", r)
			}

			// A locked worktree is kept by the hand-back.
			repo.Git("worktree", "lock", l.Worktree)
			if _, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{}); err != nil {
				t.Fatalf("the hand-back is taken: %v", err)
			}
			spoil(t, l.Worktree)

			res, err := Drain(repo.Root(), Options{}, DrainOptions{})
			if err != nil {
				t.Fatalf("the drain moves on past the ended lane's worktree: %v", err)
			}
			if res.Judging == nil || res.Judging.Issue != eligibleIssue {
				t.Fatalf("the issue the ended lane's branch moved is judged: %+v", res)
			}
			if strings.Count(res.Next, l.Branch) != 1 || !strings.Contains(res.Next, "could not be read") {
				t.Fatalf("the answer names what was passed over, once: %q", res.Next)
			}
		})
	}
}

func TestABuildIsNotHeldByTheWorktreeOfAStuckLane(t *testing.T) {
	repo := drainRepo(t)
	runID, l, _ := issueLaneAwaiting(t, repo, secondIssue)
	splitRecord(t, l.Worktree, eligibleIssue)
	open, err := filepath.Glob(filepath.Join(l.Worktree, ".abcd", "work", "issues", "open", eligibleIssue+"-*.md"))
	if err != nil || len(open) != 1 {
		t.Fatalf("the open record: %v %v", open, err)
	}
	if err := os.Remove(open[0]); err != nil {
		t.Fatal(err)
	}
	commitAllInLane(repo, l, "the issue resolved on the lane")

	_, err = Start(repo.Root(), eligibleIssue, Options{})
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "(branch "+l.Branch+") holds it in resolved/") {
		t.Fatalf("a lane that has not ended holds it: %+v", r)
	}

	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	st.Lanes[0].Stage, st.Lanes[0].Awaits = StageHandedBack, nil
	st.Lanes[0].HandBack = &HandBack{At: time.Now(), Kind: HandBackStuck, Reason: "it refused three times", Home: "a person"}
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := writeState(root, st); err != nil {
		t.Fatal(err)
	}

	if _, err := Start(repo.Root(), eligibleIssue, Options{}); err != nil {
		t.Fatalf("a stuck lane's worktree holds nothing: %v", err)
	}
}
