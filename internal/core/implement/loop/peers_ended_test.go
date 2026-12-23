package loop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The worktree of a lane nobody is left to work in (done, discarded, or handed
// back with nothing still to come of it) is no peer at work: what its branch
// moved holds no issue, and one that cannot be read stops no drain move. Every
// other lane stays a peer.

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
		"as it stands":               func(*testing.T, string) {},
		"its git file broken":        func(t *testing.T, worktree string) { breakGitFile(t, worktree) },
		"a sentence in its git file": sentenceGitFile,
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
			if strings.Count(res.Next, l.Branch) != 1 || !strings.Contains(res.Next, `could not be read ("`) {
				t.Fatalf("the answer names what was passed over, once, its reason quoted: %q", res.Next)
			}
			if name == "a sentence in its git file" && !quotedReasonRe.MatchString(res.Next) {
				t.Fatalf("the git file's text is quoted: %q", res.Next)
			}
		})
	}
}

// endLane writes the run's one lane as edit leaves it, with no agent awaited.
func endLane(t *testing.T, repo *gittest.Repo, runID string, edit func(st *State, l *Lane)) {
	t.Helper()
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	st.Lanes[0].Awaits = nil
	edit(&st, &st.Lanes[0])
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := writeState(root, st); err != nil {
		t.Fatal(err)
	}
}

// resolveOnLane commits, in the lane's worktree, the issue id moved from open/
// to resolved/.
func resolveOnLane(t *testing.T, repo *gittest.Repo, l Lane, id string) {
	t.Helper()
	open, err := filepath.Glob(filepath.Join(l.Worktree, ".abcd", "work", "issues", "open", id+"-*.md"))
	if err != nil || len(open) != 1 {
		t.Fatalf("the open record: %v %v", open, err)
	}
	splitRecord(t, l.Worktree, id)
	if err := os.Remove(open[0]); err != nil {
		t.Fatal(err)
	}
	commitAllInLane(repo, l, "the issue resolved on the lane")
}

// TestWhichEndedOrStuckLaneStillHoldsItsIssue: an ended lane holds nothing,
// unless something is still to come of it: a person finishing a stuck or closed
// lane's work, or a pull request left open.
func TestWhichEndedOrStuckLaneStillHoldsItsIssue(t *testing.T) {
	handedBack := func(kind string) func(*State, *Lane) {
		return func(_ *State, l *Lane) {
			l.Stage = StageHandedBack
			l.HandBack = &HandBack{At: time.Now(), Kind: kind, Reason: "it cannot go on", Home: "a person"}
		}
	}
	for name, c := range map[string]struct {
		end  func(*State, *Lane)
		held bool
	}{
		"handed back by its own receipt": {end: handedBack(HandBackDesignFinding)},
		"done":                           {end: func(_ *State, l *Lane) { l.Stage = StageDone }},
		"stuck":                          {end: handedBack(HandBackStuck), held: true},
		"closed":                         {end: handedBack(HandBackClosed), held: true},
		"its pull request left open": {end: func(st *State, l *Lane) {
			handedBack(HandBackDesignFinding)(st, l)
			l.PR = 7
		}, held: true},
		"a split bundle with nothing on the forge": {end: func(st *State, l *Lane) {
			handedBack(HandBackStuck)(st, l)
			st.Bundle = []Member{{Issue: eligibleIssue, Footprint: []string{"AGENTS.md"}, Split: true}}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			repo := drainRepo(t)
			runID, l, _ := issueLaneAwaiting(t, repo, secondIssue)
			resolveOnLane(t, repo, l, eligibleIssue)
			held := "(branch " + l.Branch + ") holds it in resolved/"

			_, err := Start(repo.Root(), eligibleIssue, Options{})
			if r := mustRefusal(t, err); !strings.Contains(r.Reason, held) {
				t.Fatalf("a lane at work holds it: %+v", r)
			}

			endLane(t, repo, runID, c.end)
			_, err = Start(repo.Root(), eligibleIssue, Options{})
			if !c.held {
				if err != nil {
					t.Fatalf("the ended lane's worktree holds nothing: %v", err)
				}
				return
			}
			if r := mustRefusal(t, err); !strings.Contains(r.Reason, held) {
				t.Fatalf("the lane still holds it: %+v", r)
			}
		})
	}
}

// TestASecondWorktreeOnAnEndedOrStuckLaneBranchStaysAPeer: only
// the lane's own worktree is left out, not one a person added on its branch.
func TestASecondWorktreeOnAnEndedOrStuckLaneBranchStaysAPeer(t *testing.T) {
	repo := drainRepo(t)
	runID, l, _ := issueLaneAwaiting(t, repo, secondIssue)
	resolveOnLane(t, repo, l, eligibleIssue)
	second := filepath.Join(t.TempDir(), "wt-second")
	repo.Git("worktree", "add", "-q", "--force", second, l.Branch)
	endLane(t, repo, runID, func(_ *State, l *Lane) {
		l.Stage = StageHandedBack
		l.HandBack = &HandBack{At: time.Now(), Kind: HandBackDesignFinding, Reason: "it cannot go on", Home: "a person"}
	})

	_, err := Start(repo.Root(), eligibleIssue, Options{})
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "wt-second (branch "+l.Branch+") holds it in resolved/") ||
		strings.Count(r.Reason, "holds it in") != 1 {
		t.Fatalf("the person's worktree holds it, and the lane's own does not: %+v", r)
	}
}
