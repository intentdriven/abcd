package sweep

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// refusedAs checks that p refuses, with failed in the check it names and settle
// in the way out it offers, and that it does not claim the branch holds work: no
// check reads that.
func refusedAs(t *testing.T, p guard.DeleteProof, failed, settle string) {
	t.Helper()
	proofRefused(t, p, failed)
	if !strings.Contains(p.Settle, settle) {
		t.Errorf("settle %q, want it to hold %q", p.Settle, settle)
	}
	if strings.Contains(p.Failed, "holds work") {
		t.Errorf("the refusal states as fact what the proof did not read: %q", p.Failed)
	}
}

// standInGit puts a git first on PATH that runs body and then, unless body
// exited, the real git with the same arguments.
func standInGit(t *testing.T, body string) {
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

// squashOnto lands branch's whole change on main as one commit, past another
// commit of main's, and publishes main.
func squashOnto(repo *gittest.Repo, branch string) {
	repo.Write("between-"+branch+".txt", "between\n")
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "between "+branch)
	repo.Git("merge", "-q", "--squash", branch)
	repo.Git("commit", "-q", "-m", "squash "+branch)
	publish(repo)
}

func localTarget(repo *gittest.Repo, branch string) guard.DeleteTarget {
	return guard.DeleteTarget{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: branch}
}

// TestADeleteRefusedWithAnOlderGitSaysItCannotConfirm: an older git can find the
// candidate commit by patch id but cannot test it. The refusal says so, and does
// not tell the person to merge a branch that may well be merged.
func TestADeleteRefusedWithAnOlderGitSaysItCannotConfirm(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "feat", "f.txt")
	repo.Git("push", "-q", "origin", "feat")
	lane := filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "laned", lane, "main")
	write(t, filepath.Join(lane, "lane.txt"), "lane\n")
	repo.Git("-C", lane, "add", "lane.txt")
	repo.Git("-C", lane, "commit", "-q", "-m", "lane")
	squashOnto(repo, "feat")
	squashOnto(repo, "laned")

	o := DeleteProofOptions{Forge: forgeSaying(`[]`), Probe: idleProbe()}
	targets := map[string]guard.DeleteTarget{
		"local":    localTarget(repo, "feat"),
		"origin":   {Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "feat"},
		"worktree": {Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: lane},
	}
	for name, target := range targets {
		if p := prove(t, o, target); !p.Safe {
			t.Fatalf("%s: a squash-merged branch is refused (%s), so this test proves nothing", name, p.Failed)
		}
	}

	defer gitutil.SwapGitVersionForTest(func() (string, error) { return "git version 2.39.5 (Apple Git-154)", nil })()
	standInGit(t, `for a in "$@"; do
  case "$a" in --merge-base=*) echo "error: unknown option 'merge-base'" >&2; exit 129 ;; esac
done`)
	for name, target := range targets {
		t.Run(name, func(t *testing.T) {
			p := prove(t, o, target)
			refusedAs(t, p, "this git is older", "git 2.40 or later")
			if strings.Contains(p.Settle, "Merge") {
				t.Errorf("a branch that may be merged already is told to merge: %q", p.Settle)
			}
		})
	}
}

// TestADeleteProofsTimeEndsTheJudgement: a proof whose time runs out refuses,
// for lack of time, branches that are in fact merged, by ancestry or by
// content. Where it runs out before the judgement the refusal says only that the
// time ran out; where it runs out during the judgement it also says which
// merge could not be told. Both offer the same way out.
//
// The rows ask the proof's steps directly. ProveDelete answers its own deadline
// with the time's words alone, so a person reads which merge could not be told
// only where the judgement's own shorter time ends first.
func TestADeleteProofsTimeEndsTheJudgement(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "ff", "ff.txt")
	repo.Git("merge", "-q", "--ff-only", "ff")
	publish(repo)
	branchWith(repo, "squashed", "s.txt")
	squashOnto(repo, "squashed")
	lane := filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "laned", lane, "main")

	root := repo.Root()
	def := gitutil.TrackedDefaultBranch(root, claim.Remote)
	wts, err := gitutil.ListWorktrees(root, proofListCap)
	if err != nil {
		t.Fatal(err)
	}
	removal := guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: root, Path: lane}
	over := deleteProver{o: DeleteProofOptions{Probe: idleProbe()}, deadline: time.Now()}
	// A worktree's status is the first thing read of it, so a time already
	// over ends there, before its branch is judged.
	unjudged := map[string]guard.DeleteProof{
		"before a target":    over.prove(localTarget(repo, "ff")),
		"a recursive rm":     over.tree(guard.DeleteTarget{Kind: guard.DeleteTree, Dir: root, Path: filepath.Join(root, "a.txt")}),
		"a worktree's files": over.worktree(root, def, wts, removal),
	}
	for name, p := range unjudged {
		t.Run(name, func(t *testing.T) {
			refusedAs(t, p, errOutOfTime.Error(), settleOutOfTime)
		})
	}
	judged := map[string]guard.DeleteProof{
		"by ancestry": over.localBranch(root, def, wts, gitutil.Held{}, localTarget(repo, "ff")),
		"by content":  over.localBranch(root, def, wts, gitutil.Held{}, localTarget(repo, "squashed")),
	}
	for name, p := range judged {
		t.Run(name, func(t *testing.T) {
			refusedAs(t, p, "time ran out before abcd could tell whether", settleOutOfTime)
		})
	}
	t.Run("a worktree's branch", func(t *testing.T) {
		ask := func(deadline time.Time) guard.DeleteProof {
			return deleteProver{o: DeleteProofOptions{Probe: idleProbe()}, deadline: deadline}.worktree(root, def, wts, removal)
		}
		if p := ask(time.Now().Add(time.Hour)); !p.Safe {
			t.Fatalf("with time to spare the removal is refused (%s), so this test proves nothing", p.Failed)
		}
		// The judgement's first read of the default branch does not answer, so
		// the deadline passes inside the judgement and nowhere before it.
		stalled, release := stallGit(t, `*'--end-of-options `+def+`^{commit}'*`)
		got := reaching(t, func(deadline time.Time) guard.DeleteProof {
			return answerPast(t, release, func() guard.DeleteProof { return ask(deadline) })
		}, stalled)
		refusedAs(t, got, "time ran out before abcd could tell whether its branch laned is merged into origin/main", settleOutOfTime)
	})
}

// TestADeleteRefusedOnGitsAnswerSaysNotShownMerged: when git answers every
// question and no answer is a yes, the refusal says abcd found no proof. A
// landing that only looks like the branch's change is one such case.
func TestADeleteRefusedOnGitsAnswerSaysNotShownMerged(t *testing.T) {
	repo, _ := proofRepo(t)
	repo.Write("f.py", "def f(x):\n    pass\n")
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "f")
	publish(repo)
	branchWith(repo, "unmerged", "u.txt")
	// The same patch id, another text: the replay gives another tree.
	repo.Git("switch", "-q", "-c", "alike")
	repo.Write("f.py", "def f(x):\n    return x\n")
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "alike")
	repo.Git("switch", "-q", "main")
	repo.Write("f.py", "def f(x):\n  return x\n")
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "landed otherwise")
	publish(repo)

	for _, branch := range []string{"unmerged", "alike"} {
		t.Run(branch, func(t *testing.T) {
			p := prove(t, DeleteProofOptions{}, localTarget(repo, branch))
			refusedAs(t, p, "is merged into origin/main, as last fetched (none from ancestry, or from a rebase or squash)",
				"Merge it first")
		})
	}
}

// TestADeleteRefusedAtABoundSaysNotJudgedInFull: a limit reached or a git
// failure leaves the question open, and the refusal says the check could not be
// finished and to leave the target.
func TestADeleteRefusedAtABoundSaysNotJudgedInFull(t *testing.T) {
	t.Run("more commits of one patch id than are replayed", func(t *testing.T) {
		repo, _ := proofRepo(t)
		block := "job:\n  a\n  b\n  c\n  d\n  e\n  f\n"
		added := "job:\n  a\n  b\n  c\n  new\n  d\n  e\n  f\n"
		// blocks is ten equal blocks, the last edited of them holding the line.
		blocks := func(edited int) string {
			var b strings.Builder
			for i := range 10 {
				if i >= 10-edited {
					b.WriteString(added)
				} else {
					b.WriteString(block)
				}
			}
			return b.String() + "end\n"
		}
		commit := func(rel, content string) {
			repo.Write(rel, content)
			repo.Git("add", "-A")
			repo.Git("commit", "-q", "-m", "change "+rel)
		}
		commit("f.txt", blocks(0))
		repo.Git("switch", "-q", "-c", "b")
		commit("f.txt", blocks(1))
		repo.Git("switch", "-q", "main")
		commit("other.txt", "o\n")
		// The landing, then nine commits of the same patch id, each newer.
		for i := range 10 {
			commit("f.txt", blocks(i+1))
		}
		publish(repo)
		refusedAs(t, prove(t, DeleteProofOptions{}, localTarget(repo, "b")), "could not finish checking", "Leave it in place.")
	})
	t.Run("a read that failed", func(t *testing.T) {
		repo, _ := proofRepo(t)
		branchWith(repo, "squashed", "s.txt")
		squashOnto(repo, "squashed")
		standInGit(t, `for a in "$@"; do
  if [ "$a" = "-p" ]; then exit 128; fi
done`)
		refusedAs(t, prove(t, DeleteProofOptions{}, localTarget(repo, "squashed")), "could not finish checking", "Leave it in place.")
	})
}
