package worktree_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// hiddenEdit flags rel in the worktree at p and then edits it, so the
// worktree's status still reads clean.
func hiddenEdit(t *testing.T, repo *gittest.Repo, p, flag, rel string) {
	t.Helper()
	repo.Git("-C", p, "update-index", flag, "--", rel)
	if err := os.WriteFile(filepath.Join(p, rel), []byte("edited, and in no status\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if st := repo.Git("-C", p, "status", "--porcelain"); st != "" {
		t.Fatalf("the edit shows in status, so the test proves nothing: %q", st)
	}
}

func keptForFlags(t *testing.T, got worktree.Pruned, name, p, rel, outcome string) worktree.PruneRow {
	t.Helper()
	r := pruneRow(t, got, name)
	if r.Outcome != outcome || r.Unseen != `1 file(s) git is told not to look at, first "`+rel+`"` ||
		!strings.Contains(r.Reason, "told not to look at") || !strings.Contains(r.Reason, `"`+rel+`"`) ||
		!strings.Contains(r.Reason, "git update-index --no-") || !strings.Contains(r.Reason, "Do not commit one only to get past this") ||
		// Every copy is made before any file is put back, by a command that
		// reads a name as a name.
		!strings.Contains(r.Reason, "Once all those copies are made, put each file back with `git --literal-pathspecs restore -- '<file>'`") {
		t.Fatalf("the worktree with a flagged file: %+v", r)
	}
	if b, err := os.ReadFile(filepath.Join(p, rel)); err != nil || !strings.HasPrefix(string(b), "edited") {
		t.Fatalf("the edit stands: %q, %v", b, err)
	}
	return r
}

// TestPruneKeepsAWorktreeWithAFlaggedFile: an edit under either index flag,
// which no status lists, keeps the worktree, in the dry run and the real run.
func TestPruneKeepsAWorktreeWithAFlaggedFile(t *testing.T) {
	for _, flag := range []string{"--skip-worktree", "--assume-unchanged"} {
		t.Run(flag, func(t *testing.T) {
			repo, _ := pruneFixture(t)
			p := mergedWorktree(t, repo, "done")
			hiddenEdit(t, repo, p, flag, "done.txt")
			keptForFlags(t, prune(t, repo, worktree.PruneOptions{DryRun: true}), "done", p, "done.txt", "kept")
			r := keptForFlags(t, prune(t, repo, worktree.PruneOptions{}), "done", p, "done.txt", "kept")
			// core.ignoreStat sets assume-unchanged, never skip-worktree.
			if strings.Contains(r.Reason, "core.ignoreStat") != (flag == "--assume-unchanged") {
				t.Errorf("what may have set %s: %q", flag, r.Reason)
			}
			if !listed(t, repo, p) {
				t.Fatal("git still lists the worktree")
			}
		})
	}
}

// TestPruneReadsTheFlagsAtTheRemoval: a file flagged and edited after the
// worktree was judged, and after the caller's own check, is still seen, and
// the notes entry written for the removal is taken back.
func TestPruneReadsTheFlagsAtTheRemoval(t *testing.T) {
	repo, home := pruneFixture(t)
	p := mergedWorktree(t, repo, "done")
	tier := filepath.Join(p, ".abcd", ".work.local")
	if err := os.WriteFile(filepath.Join(tier, "NEXT.md"), []byte("next\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := prune(t, repo, worktree.PruneOptions{PreRemove: func(string) (bool, string) {
		hiddenEdit(t, repo, p, "--assume-unchanged", "done.txt")
		return false, ""
	}})
	r := keptForFlags(t, got, "done", p, "done.txt", "kept")
	if r.Archive != "" || len(notesEntries(t, repo, home)) != 0 {
		t.Fatalf("a kept worktree leaves no archive entry: %+v, %v", r, notesEntries(t, repo, home))
	}
}

// TestPruneReclaimsASparseCheckout: a sparse checkout flags every file it
// leaves off the disk, and those hold no edit. This passed before the flags
// were read.
func TestPruneReclaimsASparseCheckout(t *testing.T) {
	repo, _ := pruneFixture(t)
	repo.Write("in/a.txt", "a\n")
	repo.Write("out/b.txt", "b\n")
	repo.Commit("two folders")
	p := mergedWorktree(t, repo, "sparse")
	repo.Git("-C", p, "sparse-checkout", "set", "in")
	if exists(filepath.Join(p, "out", "b.txt")) || !strings.Contains(repo.Git("-C", p, "ls-files", "-v"), "S out/b.txt") {
		t.Fatal("the checkout is not sparse, so the test proves nothing")
	}
	got := prune(t, repo, worktree.PruneOptions{})
	if r := pruneRow(t, got, "sparse"); r.Outcome != "reclaimed" || exists(p) {
		t.Fatalf("the sparse checkout: %+v", r)
	}
}

// TestPruneKeepsAWorktreeWhoseFlagsCannotBeRead: a listing that fails, and
// one cut at its cap, keep the worktree.
func TestPruneKeepsAWorktreeWhoseFlagsCannotBeRead(t *testing.T) {
	for name, list := range map[string]func(context.Context, string, int, ...string) ([]gitutil.IndexEntry, error){
		"failed": func(context.Context, string, int, ...string) ([]gitutil.IndexEntry, error) {
			return nil, errors.New("git: the index is broken")
		},
		"cut": func(ctx context.Context, dir string, _ int, spec ...string) ([]gitutil.IndexEntry, error) {
			return gitutil.ListIndex(ctx, dir, 16, spec...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, _ := pruneFixture(t)
			p := mergedWorktree(t, repo, "done")
			defer worktree.SwapListIndexForTest(list)()
			got := prune(t, repo, worktree.PruneOptions{})
			if r := pruneRow(t, got, "done"); r.Outcome != "kept" || r.Unseen == "" || !strings.Contains(r.Reason, "could not be checked") || !exists(p) {
				t.Fatalf("flags that cannot be read: %+v", r)
			}
		})
	}
}

// TestPruneNamesFlaggedPathsSafelyAndCountsTheRest: a link and a name with a
// line break are flagged paths like any other, each printed quoted, and a long
// list is cut with the count of the rest.
func TestPruneNamesFlaggedPathsSafelyAndCountsTheRest(t *testing.T) {
	repo, _ := pruneFixture(t)
	names := []string{"a\nb", "c", "d", "e", "f", "g", "h"}
	for _, n := range names[1:] {
		repo.Write(n, n+"\n")
	}
	repo.Write(names[0], "line break\n")
	if err := os.Symlink("nowhere", filepath.Join(repo.Root(), "c-link")); err != nil {
		t.Fatal(err)
	}
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "files")
	p := mergedWorktree(t, repo, "done")
	for _, n := range append(names, "c-link") {
		repo.Git("-C", p, "update-index", "--skip-worktree", "--", n)
	}
	r := pruneRow(t, prune(t, repo, worktree.PruneOptions{}), "done")
	if r.Outcome != "kept" || strings.Contains(r.Reason, "\n") || !strings.Contains(r.Reason, "it holds 8 tracked path(s)") ||
		!strings.Contains(r.Reason, `"a\nb", "c", "c-link", "d", "e" and 3 more`) || !exists(p) {
		t.Fatalf("eight flagged paths: %q", r.Reason)
	}
}

// TestPruneReadsTheFlagsOnlyOfAWorktreeAboutToGo: one read for the worktree
// being removed, none for those merely listed.
func TestPruneReadsTheFlagsOnlyOfAWorktreeAboutToGo(t *testing.T) {
	repo, _ := pruneFixture(t)
	done := mergedWorktree(t, repo, "done")
	addToLane(t, repo, "fresh")
	dirty := mergedWorktree(t, repo, "dirty")
	if err := os.WriteFile(filepath.Join(dirty, "new"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var read []string
	defer worktree.SwapListIndexForTest(func(ctx context.Context, dir string, max int, spec ...string) ([]gitutil.IndexEntry, error) {
		read = append(read, filepath.Base(dir))
		return gitutil.ListIndex(ctx, dir, max, spec...)
	})()
	got := prune(t, repo, worktree.PruneOptions{})
	if r := pruneRow(t, got, "done"); r.Outcome != "reclaimed" || exists(done) {
		t.Fatalf("the merged worktree: %+v", r)
	}
	if strings.Join(read, ",") != "done" {
		t.Fatalf("the flags read: %q, want the one worktree removed", read)
	}
}

// TestPruneSaysWhereIgnoreStatSetTheFlags: with core.ignoreStat set, git flags
// the files it writes itself, so a new worktree is kept; the reason names the
// setting, whose decision it is, and how the flags are cleared together.
func TestPruneSaysWhereIgnoreStatSetTheFlags(t *testing.T) {
	repo, _ := pruneFixture(t)
	repo.Git("config", "core.ignoreStat", "true")
	p := mergedWorktree(t, repo, "ignorestat")
	r := pruneRow(t, prune(t, repo, worktree.PruneOptions{DryRun: true}), "ignorestat")
	if r.Outcome != "kept" || !strings.Contains(r.Reason, "core.ignoreStat") ||
		!strings.Contains(r.Reason, "is for the repository's owner to decide") ||
		!strings.Contains(r.Reason, "git ls-files -z | git update-index -z --no-assume-unchanged --stdin") || !exists(p) {
		t.Fatalf("flags git set itself: %+v", r)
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

// TestPruneKeepsASubmodulesWorkAsItKeepsAFlaggedFile: a worktree with a
// checked-out submodule, whose own files and commits no status of the worktree
// lists, is kept by the dry run and the real run alike, and so is one whose
// git directory still keeps the submodule's repository. Each row names that
// folder whenever it is there, since the forced removal that ends the way past
// takes it with the working trees, and the way past copies whole folders and
// runs no git in a kept repository. A submodule never checked out holds
// nothing, and the worktree goes (that passed before too).
func TestPruneKeepsASubmodulesWorkAsItKeepsAFlaggedFile(t *testing.T) {
	work := map[string]func(t *testing.T, repo *gittest.Repo, sub string){
		"an untracked file": func(t *testing.T, repo *gittest.Repo, sub string) {
			if err := os.WriteFile(filepath.Join(sub, "new"), []byte("new\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"a commit held only there": func(_ *testing.T, repo *gittest.Repo, sub string) {
			repo.Git("-C", sub, "checkout", "-q", "-b", "side")
			repo.Git("-C", sub, "commit", "-q", "--allow-empty", "-m", "only here")
			repo.Git("-C", sub, "checkout", "-q", "--detach", "HEAD~1")
		},
	}
	for name, leave := range work {
		t.Run(name, func(t *testing.T) {
			repo, _ := pruneFixture(t)
			withSubmodule(t, repo)
			p := mergedWorktree(t, repo, "done")
			repo.Git("-C", p, "-c", "protocol.file.allow=always", "submodule", "update", "-q", "--init")
			leave(t, repo, filepath.Join(p, "sub"))
			if st := repo.Git("-C", p, "status", "--porcelain", "--ignore-submodules=dirty"); st != "" {
				t.Fatalf("the work shows in status, so the test proves nothing: %q", st)
			}
			kept := func(opts worktree.PruneOptions, short, says string) {
				t.Helper()
				r := pruneRow(t, prune(t, repo, opts), "done")
				if r.Outcome != "kept" || r.Unseen != short || !strings.Contains(r.Reason, says) ||
					!strings.Contains(r.Reason, "from their own terminal") || !exists(p) {
					t.Fatalf("a worktree holding a submodule's work (%+v): %+v", opts.DryRun, r)
				}
				for _, want := range []string{`modules"`, "Copy the worktree's folder, and the `modules` folder"} {
					if !strings.Contains(r.Reason, want) {
						t.Errorf("the row does not say %q (%+v): %s", want, opts.DryRun, r.Reason)
					}
				}
				if strings.Contains(r.Reason, "git --git-dir") {
					t.Errorf("the way past runs git in a kept repository: %s", r.Reason)
				}
			}
			for _, dry := range []bool{true, false} {
				kept(worktree.PruneOptions{DryRun: dry}, `a submodule's working tree at "sub"`, "1 submodule working tree(s)")
			}
			repo.Git("-C", p, "submodule", "deinit", "-q", "-f", "sub")
			for _, dry := range []bool{true, false} {
				kept(worktree.PruneOptions{DryRun: dry}, "a submodule's repository in its git directory", "keeps the repository of a submodule")
			}
		})
	}
	t.Run("never checked out", func(t *testing.T) {
		repo, _ := pruneFixture(t)
		withSubmodule(t, repo)
		p := mergedWorktree(t, repo, "done")
		if r := pruneRow(t, prune(t, repo, worktree.PruneOptions{}), "done"); r.Outcome != "reclaimed" || exists(p) {
			t.Fatalf("a submodule never checked out: %+v", r)
		}
	})
}

// TestALaneTakenAfterTheListingIsHeldAsFenced: a launch that takes the
// worktree once its index has been listed leaves the later reads speaking of
// the launch's git directory, so the answer is the fenced one, whether the
// listing showed a flag or none.
func TestALaneTakenAfterTheListingIsHeldAsFenced(t *testing.T) {
	for name, flagged := range map[string]bool{"nothing flagged": false, "a flagged file": true} {
		t.Run(name, func(t *testing.T) {
			repo, _ := pruneFixture(t)
			p := mergedWorktree(t, repo, "done")
			if flagged {
				hiddenEdit(t, repo, p, "--skip-worktree", "done.txt")
			}
			defer worktree.SwapListIndexForTest(func(ctx context.Context, dir string, max int, spec ...string) ([]gitutil.IndexEntry, error) {
				entries, err := gitutil.ListIndex(ctx, dir, max, spec...)
				gittest.HoldLane(t, dir)
				return entries, err
			})()
			hold, held := worktree.HoldsUnseen(context.Background(), p)
			if !held || !hold.Unread || !errors.Is(hold.Err, gitutil.ErrLaneHeld) ||
				hold.Short != worktree.ReasonFenced || hold.Reason() != worktree.ReasonFenced {
				t.Fatalf("a launch that took the lane after the listing: held %v, %+v", held, hold)
			}
		})
	}
}
