package sweep

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// TestDeleteProofJudgesARecursiveDelete pins the recursive rm's proof
// (iss-2611281623098395): a tree outside any checkout, one holding nothing git
// tracks (build output, the local tier, an untracked directory) and one whose
// tracked paths hold nothing uncommitted are safe; a tree holding an edit, a
// staged change, an untracked file beside tracked ones or an ignored file
// under a tracked directory is refused, and so is one holding a worktree or
// git's own store. No remote, forge or fetch is needed for any of it.
func TestDeleteProofJudgesARecursiveDelete(t *testing.T) {
	repo, _ := sweepRepo(t)
	root := repo.Root()
	repo.Write("internal/a/a.go", "package a\n")
	repo.Write("internal/b/b.go", "package b\n")
	repo.Write("docs/x.md", "x\n")
	repo.Write(".abcd/work/CONTEXT.md", "context\n")
	repo.Commit("tracked trees")
	tree := func(p string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteTree, Dir: root, Path: p}
	}
	in := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	mkdir := func(rel string) {
		if err := os.MkdirAll(in(rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	o := DeleteProofOptions{}

	// Safe: nothing git tracks would go, or nothing uncommitted would.
	mkdir("bin")
	write(t, in("bin/abcd"), "binary\n")
	mkdir(".abcd/.work.local/scratch")
	write(t, in(".abcd/.work.local/scratch/n.md"), "scratch\n")
	outside := t.TempDir()
	write(t, filepath.Join(outside, "f"), "f\n")
	for _, p := range []string{in("internal/a"), in("docs"), in("docs/x.md"), in("bin"), in(".abcd/.work.local"),
		in(".abcd/.work.local/scratch"), in("missing"), outside} {
		if pr := prove(t, o, tree(p)); !pr.Safe {
			t.Errorf("%s: refused (%s), want safe", p, pr.Failed)
		}
	}

	// Refused: an edit, a staged change, an untracked file beside tracked
	// ones, an ignored file under a tracked directory.
	write(t, in("internal/a/a.go"), "package a // edited\n")
	proofRefused(t, prove(t, o, tree(in("internal/a"))), "git has not committed")
	proofRefused(t, prove(t, o, tree(in("internal"))), "git has not committed")
	repo.Git("checkout", "--", "internal/a/a.go")
	write(t, in("internal/b/new.go"), "package b\n")
	repo.Git("add", "internal/b/new.go")
	proofRefused(t, prove(t, o, tree(in("internal/b"))), "git has not committed")
	write(t, in("docs/draft.md"), "draft\n")
	proofRefused(t, prove(t, o, tree(in("docs"))), "git has not committed")
	proofRefused(t, prove(t, o, tree(in(".abcd"))), "git has not committed")

	// Refused whatever its state: the checkout itself, a tree holding it, a
	// linked worktree, git's own store.
	clean, _ := sweepRepo(t)
	proofRefused(t, prove(t, o, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: clean.Root(), Path: clean.Root()}), "working tree")
	proofRefused(t, prove(t, o, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: clean.Root(), Path: filepath.Dir(clean.Root())}), "working tree")
	proofRefused(t, prove(t, o, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: clean.Root(), Path: filepath.Join(clean.Root(), ".git")}), "git's own store")
	proofRefused(t, prove(t, o, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: clean.Root(), Path: filepath.Join(clean.Root(), ".git", "refs")}), "git's own store")
	wt := filepath.Join(t.TempDir(), "wt")
	clean.Git("worktree", "add", "-q", "-b", "side", wt, "main")
	proofRefused(t, prove(t, o, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: clean.Root(), Path: wt}), "worktree")
}
