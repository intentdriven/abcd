package sweep

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	store "github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// hiddenEdit flags rel in the worktree at p and edits it, leaving its status
// clean.
func hiddenEdit(t *testing.T, repo *gittest.Repo, p, flag, rel string) {
	t.Helper()
	repo.Git("-C", p, "update-index", flag, "--", rel)
	write(t, filepath.Join(p, rel), "edited, and in no status\n")
	if st := repo.Git("-C", p, "status", "--porcelain"); st != "" {
		t.Fatalf("the edit shows in status, so the test proves nothing: %q", st)
	}
}

// TestSweepKeepsAWorktreeWithAFlaggedFile: the dry run keeps it, so apply
// never asks the prune for it, and the edit stands.
func TestSweepKeepsAWorktreeWithAFlaggedFile(t *testing.T) {
	for _, flag := range []string{"--skip-worktree", "--assume-unchanged"} {
		t.Run(flag, func(t *testing.T) {
			repo, _ := sweepRepo(t)
			p := mergedAdd(t, repo, "done")
			hiddenEdit(t, repo, p, flag, "a.txt")
			o := sweepOpts()
			asked := recordPrunes(&o)
			r := rowFor(t, apply(t, repo, o), "done")
			if r.Action != ActionKeep || r.Outcome != OutcomeKept || !strings.Contains(r.Reason, "told not to look at") ||
				!strings.Contains(r.Reason, `"a.txt"`) {
				t.Fatalf("the worktree with a flagged file: %+v", r)
			}
			if len(*asked) != 0 || !exists(p) {
				t.Fatalf("it is not removed: prune asked %q", *asked)
			}
		})
	}
}

// TestSweepSeesAFlaggedEditMadeAfterItsJudgement: the store's prune reads the
// flags at the removal, and its keep is no failure of the run.
func TestSweepSeesAFlaggedEditMadeAfterItsJudgement(t *testing.T) {
	repo, _ := sweepRepo(t)
	p := mergedAdd(t, repo, "done")
	o := sweepOpts()
	o.pruneOne = func(root, name string, opts store.PruneOptions) (store.Pruned, error) {
		hiddenEdit(t, repo, p, "--skip-worktree", "a.txt")
		return store.PruneOne(root, name, opts)
	}
	res := apply(t, repo, o)
	r := rowFor(t, res, "done")
	if r.Action != ActionRemove || r.Outcome != OutcomeKept || !strings.HasPrefix(r.Reason, "kept by the store's prune: it holds 1 tracked path(s)") ||
		!strings.Contains(autoRowLine(r), `first "a.txt"`) {
		t.Fatalf("an edit made after the judgement: %+v", r)
	}
	if b, err := os.ReadFile(filepath.Join(p, "a.txt")); err != nil || !strings.HasPrefix(string(b), "edited") {
		t.Fatalf("the edit stands: %q, %v", b, err)
	}
}

// TestDeleteProofRefusesAWorktreeWithAFlaggedFile: the guard's proof of a
// worktree removal refuses an edit under either flag, and passes a sparse
// checkout, whose flagged files are off the disk (that passed before too).
func TestDeleteProofRefusesAWorktreeWithAFlaggedFile(t *testing.T) {
	repo, _ := proofRepo(t)
	repo.Write("in/a.txt", "a\n")
	repo.Write("out/b.txt", "b\n")
	repo.Commit("two folders")
	add := func(name string) string {
		p := filepath.Join(t.TempDir(), name)
		repo.Git("worktree", "add", "-q", "-b", name, p, "main")
		repo.Git("-C", p, "commit", "-q", "--allow-empty", "-m", name)
		repo.Git("merge", "-q", "--ff-only", name)
		publish(repo)
		return p
	}
	o := DeleteProofOptions{Probe: idleProbe()}
	wt := func(p string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: p}
	}
	for name, flag := range map[string]string{"skip": "--skip-worktree", "assume": "--assume-unchanged"} {
		p := add(name)
		if pr := prove(t, o, wt(p)); !pr.Safe {
			t.Fatalf("%s before the edit: refused (%s), want safe", name, pr.Failed)
		}
		hiddenEdit(t, repo, p, flag, "in/a.txt")
		pr := prove(t, o, wt(p))
		proofRefused(t, pr, "told not to look at")
		proofRefused(t, pr, `"in/a.txt"`)
		if !strings.Contains(pr.Settle, "git ls-files -v") || !strings.Contains(pr.Settle, "git update-index "+strings.Replace(flag, "--", "--no-", 1)) {
			t.Errorf("%s: the way past is not named: %q", name, pr.Settle)
		}
	}
	sparse := add("sparse")
	repo.Git("-C", sparse, "sparse-checkout", "set", "in")
	if exists(filepath.Join(sparse, "out", "b.txt")) {
		t.Fatal("the checkout is not sparse, so the test proves nothing")
	}
	if pr := prove(t, o, wt(sparse)); !pr.Safe {
		t.Errorf("a sparse checkout: refused (%s), want safe", pr.Failed)
	}
}

// swapHoldsUnseen stands fn in for the read of a worktree for unseen work.
func swapHoldsUnseen(t *testing.T, fn func(context.Context, string) (store.UnseenHold, bool)) {
	t.Helper()
	prev := holdsUnseen
	holdsUnseen = fn
	t.Cleanup(func() { holdsUnseen = prev })
}

// TestSweepStoppedBeforeTheFlagsAreReadSaysStopped: a run that ends before a
// spent worktree's flags are read is reported as stopped, by the dry run and
// the applied one, and never as a worktree whose flags cannot be read.
func TestSweepStoppedBeforeTheFlagsAreReadSaysStopped(t *testing.T) {
	for name, run := range map[string]func(context.Context, string, Options) (Result, error){
		"dry run": runDry, "apply": runApply,
	} {
		t.Run(name, func(t *testing.T) {
			repo, _ := sweepRepo(t)
			p := mergedAdd(t, repo, "stopped")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			swapHoldsUnseen(t, func(read context.Context, dir string) (store.UnseenHold, bool) {
				cancel()
				<-read.Done()
				return store.HoldsUnseen(read, dir)
			})
			o := sweepOpts()
			asked := recordPrunes(&o)
			res, err := run(ctx, repo.Root(), o)
			if err == nil || !strings.Contains(res.Refusal, "the run was stopped while judging the worktrees") {
				t.Fatalf("a stopped run: %v, %+v", err, res)
			}
			if strings.Contains(res.Refusal, "could not be checked") || len(res.Rows) != 0 || len(*asked) != 0 || !exists(p) {
				t.Fatalf("it is reported as stopped and nothing goes: %+v, asked %q", res, *asked)
			}
		})
	}
}

// TestSweepKeepsASubmodulesWorkAsItKeepsAFlaggedFile: the dry run keeps a
// worktree with a checked-out submodule, so apply asks the prune for nothing
// and reports no failed removal.
func TestSweepKeepsASubmodulesWorkAsItKeepsAFlaggedFile(t *testing.T) {
	repo, _ := sweepRepo(t)
	withSubmodule(t, repo)
	p := mergedAdd(t, repo, "done")
	repo.Git("-C", p, "-c", "protocol.file.allow=always", "submodule", "update", "-q", "--init")
	write(t, filepath.Join(p, "sub", "new"), "new\n")
	o := sweepOpts()
	asked := recordPrunes(&o)
	r := rowFor(t, apply(t, repo, o), "done")
	if r.Action != ActionKeep || !strings.Contains(r.Reason, `submodule working tree(s)`) || len(*asked) != 0 || !exists(p) {
		t.Fatalf("a worktree holding a submodule's work: %+v, asked %q", r, *asked)
	}
}

// withSubmodule commits, on repo's main, a submodule at sub taken from a
// repository of its own.
func withSubmodule(t *testing.T, repo *gittest.Repo) {
	t.Helper()
	lib := gittest.NewRepo(t)
	lib.Write("l.txt", "l\n")
	lib.Commit("library")
	repo.Git("-c", "protocol.file.allow=always", "submodule", "add", "-q", lib.Root(), "sub")
	repo.Commit("a submodule")
}

// TestDeleteProofRefusesASubmodulesWorkAsItRefusesAFlaggedFile: git removes a
// worktree with a submodule only when forced, and then deletes the submodule's
// uncommitted files and its repository; the proof refuses while either stands.
func TestDeleteProofRefusesASubmodulesWorkAsItRefusesAFlaggedFile(t *testing.T) {
	repo, _ := proofRepo(t)
	withSubmodule(t, repo)
	p := filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "lane", p, "main")
	publish(repo)
	o := DeleteProofOptions{Probe: idleProbe()}
	target := guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: p}
	if pr := prove(t, o, target); !pr.Safe {
		t.Fatalf("a submodule never checked out: refused (%s), want safe", pr.Failed)
	}
	repo.Git("-C", p, "-c", "protocol.file.allow=always", "submodule", "update", "-q", "--init")
	write(t, filepath.Join(p, "sub", "new"), "new\n")
	pr := prove(t, o, target)
	proofRefused(t, pr, `submodule working tree(s)`)
	proofRefused(t, pr, `"sub"`)
	// Named beside the working tree: a forced removal takes it too.
	proofRefused(t, pr, `modules"`)
	repo.Git("-C", p, "submodule", "deinit", "-q", "-f", "sub")
	pr = prove(t, o, target)
	proofRefused(t, pr, "keeps the repository of a submodule")
	if !strings.Contains(pr.Settle, "Copy the worktree's folder") || !strings.Contains(pr.Settle, "from their own terminal") {
		t.Errorf("the way past is not named: %q", pr.Settle)
	}
	if strings.Contains(pr.Settle, "git --git-dir") {
		t.Errorf("the way past runs git in a kept repository: %q", pr.Settle)
	}
}

// TestSweepGivesAReadThatFailedAsAHint: a worktree kept because it could not
// be read for unseen work was not shown to hold any, so its evidence is a
// hint; one kept for a file found there is proven (that passed before too).
func TestSweepGivesAReadThatFailedAsAHint(t *testing.T) {
	strength := func(t *testing.T, res Result, name, says string) Strength {
		t.Helper()
		for _, e := range rowFor(t, res, name).Evidence {
			if strings.Contains(e.Detail, says) {
				return e.Strength
			}
		}
		t.Fatalf("no evidence says %q: %+v", says, rowFor(t, res, name))
		return ""
	}
	repo, _ := sweepRepo(t)
	p := mergedAdd(t, repo, "unsure")
	hiddenEdit(t, repo, p, "--skip-worktree", "a.txt")
	res, err := runDry(context.Background(), repo.Root(), sweepOpts())
	if err != nil {
		t.Fatal(err)
	}
	if got := strength(t, res, "unsure", "told not to look at"); got != Proven {
		t.Errorf("a flagged file found: %q, want %q", got, Proven)
	}
	swapHoldsUnseen(t, func(read context.Context, dir string) (store.UnseenHold, bool) {
		ended, cancel := context.WithCancel(read)
		cancel()
		return store.HoldsUnseen(ended, dir)
	})
	res, err = runDry(context.Background(), repo.Root(), sweepOpts())
	if err != nil {
		t.Fatal(err)
	}
	if got := strength(t, res, "unsure", "could not be checked"); got != Hint {
		t.Errorf("a read that failed: %q, want %q", got, Hint)
	}
}

// TestDeleteProofRefusesWhenTheFlagReadFailsOrIsLate: the worktree proof
// refuses on a read that could not be made, and says time ran out where the
// read outlasted the proof. Both held before the read had this seam.
func TestDeleteProofRefusesWhenTheFlagReadFailsOrIsLate(t *testing.T) {
	repo, _ := proofRepo(t)
	p := filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "lane", p, "main")
	target := guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: p}
	swapHoldsUnseen(t, func(ctx context.Context, dir string) (store.UnseenHold, bool) {
		ended, cancel := context.WithCancel(ctx)
		cancel()
		return store.HoldsUnseen(ended, dir)
	})
	proofRefused(t, prove(t, DeleteProofOptions{Probe: idleProbe()}, target), "could not be checked")
	root := repo.Root()
	def := gitutil.TrackedDefaultBranch(root, claim.Remote)
	wts, err := gitutil.ListWorktrees(root, proofListCap)
	if err != nil {
		t.Fatal(err)
	}
	reached := false
	swapHoldsUnseen(t, func(ctx context.Context, dir string) (store.UnseenHold, bool) {
		reached = true
		<-ctx.Done()
		return store.HoldsUnseen(ctx, dir)
	})
	// The worktree proof is asked directly, on this goroutine: ProveDelete
	// answers at the deadline without waiting for the read, so its answer says
	// nothing about the read, and the proof it leaves behind would still be
	// reading holdsUnseen while this test's cleanup sets it back.
	got := reaching(t, func(deadline time.Time) guard.DeleteProof {
		return deleteProver{o: DeleteProofOptions{Probe: idleProbe()}, deadline: deadline}.worktree(root, def, wts, target)
	}, func() bool { return reached })
	if want := (guard.DeleteProof{Failed: errOutOfTime.Error(), Settle: settleOutOfTime}); got != want {
		t.Errorf("a read that outlasted the proof = %+v, want %+v", got, want)
	}
}

// TestAutomaticSweepsShortRowNamesTheFlaggedFile: the report of the sweep abcd
// runs on its own cuts each row short, and still names how many files are
// flagged and the first of them.
func TestAutomaticSweepsShortRowNamesTheFlaggedFile(t *testing.T) {
	repo, _ := originRepo(t)
	p := mergedAdd(t, repo, "short")
	publish(repo)
	hiddenEdit(t, repo, p, "--skip-worktree", "a.txt")
	a := Automatic(context.Background(), repo.Root(), autoOpts(t, repo, sweepOpts()))
	if !a.Ran || a.Fault != "" {
		t.Fatalf("ran %v, fault %q", a.Ran, a.Fault)
	}
	if text := a.Text(); !strings.Contains(text, `1 file(s) git is told not to look at, first "a.txt"`) || !exists(p) {
		t.Fatalf("the short report: %s", text)
	}
}

// TestSweepReportsAKeepForFlagsWhoseArchiveEntryStands: where the notes entry
// written for a removal cannot be taken back from a worktree then kept for its
// flags, the run says so and faults. This passed before too.
func TestSweepReportsAKeepForFlagsWhoseArchiveEntryStands(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes from a folder it may not write")
	}
	repo, home := sweepRepo(t)
	p := mergedAdd(t, repo, "done")
	if err := os.MkdirAll(filepath.Join(p, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(p, ".abcd", ".work.local", "NEXT.md"), "next\n")
	o := sweepOpts()
	o.pruneOne = func(root, name string, opts store.PruneOptions) (store.Pruned, error) {
		check := opts.PreRemove
		opts.PreRemove = func(abs string) (bool, string) {
			keep, why := check(abs)
			hiddenEdit(t, repo, p, "--skip-worktree", "a.txt")
			// The entry is written by now: its folder's parent is closed.
			lanes, err := filepath.Glob(abcdhome.Path(home, "notes", "*"))
			if err != nil || len(lanes) != 1 {
				t.Fatalf("the notes archive: %q, %v", lanes, err)
			}
			if err := os.Chmod(lanes[0], 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(lanes[0], 0o700) })
			return keep, why
		}
		return store.PruneOne(root, name, opts)
	}
	res, err := runApply(context.Background(), repo.Root(), o)
	r := rowFor(t, res, "done")
	if err == nil || r.Outcome != OutcomeKept || !strings.Contains(r.Reason, "could not be taken back") || !exists(p) {
		t.Fatalf("an entry that stands: %v, %+v", err, r)
	}
}

// TestALaneTakenBeforeTheUnseenReadIsCalledFenced: a launch that takes a lane
// after it was judged, and before it is read for unseen work, is what the dry
// run, the apply and the delete proof report, in the words each has for a
// fenced lane. None of the three asks for a git command in the lane, and the
// apply counts no fault.
func TestALaneTakenBeforeTheUnseenReadIsCalledFenced(t *testing.T) {
	const fenced = "in a fenced launch; its state is unknown until the launch ends"
	takenAtTheRead := func(t *testing.T, p string) {
		t.Helper()
		swapHoldsUnseen(t, func(ctx context.Context, dir string) (store.UnseenHold, bool) {
			gittest.HoldLane(t, p)
			return store.HoldsUnseen(ctx, dir)
		})
	}
	t.Run("dry run", func(t *testing.T) {
		repo, _ := sweepRepo(t)
		takenAtTheRead(t, mergedAdd(t, repo, "done"))
		r := rowFor(t, dryRun(t, repo, sweepOpts()), "done")
		if r.Action != ActionKeep || r.Reason != fenced || !hasEvidence(r, KindState, Hint) {
			t.Fatalf("the row: %+v", r)
		}
	})
	t.Run("apply", func(t *testing.T) {
		repo, _ := sweepRepo(t)
		p := mergedAdd(t, repo, "done")
		o := sweepOpts()
		o.pruneOne = func(root, name string, opts store.PruneOptions) (store.Pruned, error) {
			check := opts.PreRemove
			opts.PreRemove = func(abs string) (bool, string) {
				keep, why := check(abs)
				gittest.HoldLane(t, p)
				return keep, why
			}
			return store.PruneOne(root, name, opts)
		}
		r := rowFor(t, apply(t, repo, o), "done")
		if r.Outcome != OutcomeKept || r.Reason != "kept by the store's prune: "+fenced || !exists(p) {
			t.Fatalf("the row: %+v", r)
		}
	})
	t.Run("delete proof", func(t *testing.T) {
		repo, _ := proofRepo(t)
		// A plain worktree: the store's add leaves a local tier in it, which
		// the proof refuses before it reaches the read.
		p := filepath.Join(t.TempDir(), "plain")
		repo.Git("worktree", "add", "-q", "-b", "plain", p, "main")
		takenAtTheRead(t, p)
		pr := prove(t, DeleteProofOptions{Probe: idleProbe()},
			guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: p})
		if pr.Safe || pr.Failed != "it is in a fenced launch, so abcd reads nothing of it until the launch ends" ||
			pr.Settle != "Let the launch end first." {
			t.Fatalf("the proof: %+v", pr)
		}
	})
}
