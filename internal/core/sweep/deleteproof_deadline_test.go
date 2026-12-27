package sweep

import (
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// shortBudget is the deadline a test here waits out.
const shortBudget = 500 * time.Millisecond

// refsProver is a prover of a branch delete on origin that proves safe, its
// read of origin's refs running seam first.
func refsProver(t *testing.T, seam func()) (deleteProver, guard.DeleteTarget) {
	t.Helper()
	repo, _ := proofRepo(t)
	p := NewDeleteProver(DeleteProofOptions{Forge: forgeSaying(`[]`),
		RemoteRefs: func(string, string, []string) (map[string]string, error) {
			seam()
			return map[string]string{}, nil
		}}).(deleteProver)
	// A short budget can end before the seam, leaving a proof behind.
	pinHere(t, p, repo.Root())
	return p, guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "feat"}
}

// A safe answer is given only after one more look at the deadline.
func TestTheProofChecksItsDeadlineBeforeItAnswersSafe(t *testing.T) {
	ranOut := guard.DeleteProof{Failed: errOutOfTime.Error(), Settle: settleOutOfTime}

	// pastDeadline asks a proof whose seam runs wait, and answers it once the
	// seam has returned. A budget the reads before the seam outran is doubled.
	pastDeadline := func(t *testing.T, wait func(deadline time.Time, answered <-chan struct{})) (guard.DeleteProof, deleteProver, *atomic.Int32) {
		t.Helper()
		for budget := shortBudget; budget <= 8*shortBudget; budget *= 2 {
			var deadline time.Time
			var calls atomic.Int32
			answered, entered, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p, target := refsProver(t, func() {
				if calls.Add(1) > 1 {
					return
				}
				close(entered)
				defer close(returned)
				wait(deadline, answered)
			})
			deadline = time.Now().Add(budget)
			p.deadline = deadline
			got := p.ProveDelete(target)
			other := target
			other.Branch = "other"
			if again := p.ProveDelete(other); again != ranOut {
				t.Errorf("a proof asked after the deadline = %+v, want %+v", again, ranOut)
			}
			close(answered)
			select {
			case <-entered:
				<-returned
				return got, p, &calls
			default:
			}
		}
		t.Fatal("the reads before the seam outran every budget, so this test proves nothing")
		return guard.DeleteProof{}, deleteProver{}, nil
	}

	t.Run("still running at the deadline", func(t *testing.T) {
		got, _, calls := pastDeadline(t, func(_ time.Time, answered <-chan struct{}) {
			select {
			case <-answered:
			case <-time.After(20 * shortBudget):
				t.Error("the proof is still running past its deadline")
			}
		})
		if got != ranOut {
			t.Errorf("the proof = %+v, want %+v", got, ranOut)
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("the seam ran %d times, want once", n)
		}
	})
	t.Run("reads that pass and end after the deadline", func(t *testing.T) {
		got, _, _ := pastDeadline(t, func(deadline time.Time, _ <-chan struct{}) {
			time.Sleep(time.Until(deadline) + 10*time.Millisecond)
		})
		if got != ranOut {
			t.Errorf("the proof = %+v, want %+v", got, ranOut)
		}
	})
	t.Run("in time, then asked again after the deadline", func(t *testing.T) {
		p, target := refsProver(t, func() {})
		if got := p.ProveDelete(target); !got.Safe {
			t.Fatalf("within its deadline the proof = %+v, want safe", got)
		}
		if got := p.ProveDelete(target); !got.Safe {
			t.Fatalf("the kept answer within the deadline = %+v, want safe", got)
		}
		p.deadline = time.Now().Add(-time.Millisecond)
		if got := p.ProveDelete(target); got != ranOut {
			t.Errorf("the kept answer past the deadline = %+v, want %+v", got, ranOut)
		}
	})
}

// The hook exits soon after it answers, and nothing of the proof runs after
// that. So a judgement the prover's time cuts ends early enough to stop its git
// and remove its replay folder, and the answer says which merge could not be
// told.
//
// How long the reads and the stop take is the computer's to say, so both have
// seconds here, not the one second a prover keeps: the judgement is to end after
// a window for the reads, well before the answer is due, and a longer window is
// tried where the reads outran it. Only the judgement's own refusal settles an
// attempt. The answer is due sooner than the ten seconds a judgement has of its
// own, so one that ends only at the prover's deadline never gives that refusal.
func TestADeleteProofOutOfTimeLeavesNoReplayFolder(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "squashed", "s.txt")
	squashOnto(repo, "squashed")
	stalled, release := stallGit(t, `*' merge-tree '*`)
	if tidy := NewDeleteProver(DeleteProofOptions{}).(deleteProver).tidy; tidy < time.Second {
		t.Errorf("a prover leaves its judgement %s to remove its folder, want a second or more", tidy)
	}

	var got guard.DeleteProof
	var left []string
	const due = 9 * time.Second
	for _, reads := range []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 6 * time.Second} {
		temp := t.TempDir()
		t.Setenv("TMPDIR", temp)
		p := NewDeleteProver(DeleteProofOptions{}).(deleteProver)
		p.deadline, p.tidy = time.Now().Add(due), due-reads
		got = answerPast(t, release, func() guard.DeleteProof {
			pr := p.ProveDelete(localTarget(repo, "squashed"))
			left, _ = filepath.Glob(filepath.Join(temp, "abcd-replay-*"))
			return pr
		})
		if stalled() && strings.HasPrefix(got.Failed, "time ran out before abcd could tell whether its tip") {
			refusedAs(t, got, "is merged into origin/main", settleOutOfTime)
			if len(left) != 0 {
				t.Errorf("the proof answered with its replay folder still there: %v", left)
			}
			return
		}
	}
	t.Fatalf("no judgement stopped in its git gave its own refusal: the last proof said %q, leaving %v", got.Failed, left)
}
