package sweep

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/fsutil"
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

// TestDeleteProofRefusesATreeHoldingWhatStatusDoesNotList pins what a status
// read alone does not show: a tree holding a working tree of another
// repository (a submodule or an added embedded repository, whose own changes
// the status leaves unread) is refused, its changes or none.
func TestDeleteProofRefusesATreeHoldingWhatStatusDoesNotList(t *testing.T) {
	repo, _ := sweepRepo(t)
	root := repo.Root()
	in := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	tree := func(rel string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteTree, Dir: root, Path: in(rel)}
	}
	o := DeleteProofOptions{}

	repo.Write("vendor/x.go", "package x\n")
	if err := os.MkdirAll(in("vendor/lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	repo.Git("-C", "vendor/lib", "init", "-q")
	write(t, in("vendor/lib/l.go"), "package lib\n")
	repo.Git("-C", "vendor/lib", "add", "l.go")
	repo.Git("-C", "vendor/lib", "commit", "-q", "-m", "lib")
	repo.Git("add", "vendor")
	repo.Commit("vendor a repository")
	proofRefused(t, prove(t, o, tree("vendor")), "a working tree of another repository")
	write(t, in("vendor/lib/l.go"), "package lib // edited\n")
	proofRefused(t, prove(t, o, tree("vendor")), "a working tree of another repository")
	proofRefused(t, prove(t, o, tree("vendor/lib")), "working tree")
}

// TestDeleteProofRefusesATreeHoldingAFileGitIsToldNotToLookAt: a tracked
// file marked skip-worktree or assume-unchanged, which a status does not
// list whatever its content, refuses the tree holding it.
func TestDeleteProofRefusesATreeHoldingAFileGitIsToldNotToLookAt(t *testing.T) {
	repo, _ := sweepRepo(t)
	root := repo.Root()
	in := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	tree := func(rel string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteTree, Dir: root, Path: in(rel)}
	}
	o := DeleteProofOptions{}
	repo.Write("docs/x.md", "x\n")
	repo.Write("conf/y.md", "y\n")
	repo.Commit("docs and conf")
	repo.Git("update-index", "--skip-worktree", "docs/x.md")
	write(t, in("docs/x.md"), "x, edited\n")
	proofRefused(t, prove(t, o, tree("docs")), "not to look at")
	repo.Git("update-index", "--assume-unchanged", "conf/y.md")
	write(t, in("conf/y.md"), "y, edited\n")
	proofRefused(t, prove(t, o, tree("conf")), "not to look at")
}

// TestDeleteProofReadsATreeInTheCaseTheFilesystemFolds: where the filesystem
// folds case, a tree named in another case than git records it is the same
// tree, and its uncommitted edit refuses it.
func TestDeleteProofReadsATreeInTheCaseTheFilesystemFolds(t *testing.T) {
	repo, _ := sweepRepo(t)
	root := repo.Root()
	if !fsutil.CaseFoldingFS() {
		t.Skip("this filesystem does not fold case")
	}
	repo.Write("internal/a/a.go", "package a\n")
	repo.Commit("internal")
	write(t, filepath.Join(root, "internal", "a", "a.go"), "package a // edited\n")
	pr := prove(t, DeleteProofOptions{}, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: root, Path: filepath.Join(root, "INTERNAL")})
	proofRefused(t, pr, "git has not committed")
}

// TestDeleteProofOfATreeRefusesOnceItsTimeIsSpent pins the deadline: a tree
// proof whose time is gone is refused as out of time, not proven.
func TestDeleteProofOfATreeRefusesOnceItsTimeIsSpent(t *testing.T) {
	repo, _ := sweepRepo(t)
	root := repo.Root()
	repo.Write("internal/a/a.go", "package a\n")
	repo.Commit("internal")
	p := deleteProver{deadline: time.Now().Add(-time.Second), proved: map[guard.DeleteTarget]guard.DeleteProof{}, pins: map[string]proverPin{}}
	pr := p.tree(guard.DeleteTarget{Kind: guard.DeleteTree, Dir: root, Path: filepath.Join(root, "internal")})
	proofRefused(t, pr, errOutOfTime.Error())
}

// TestATrackedListingThatDoesNotParseIsRefused: a record of git's tracked
// listing the proof cannot read is no proof: it is refused, not passed over.
func TestATrackedListingThatDoesNotParseIsRefused(t *testing.T) {
	good := "H 100644 78981922613b2afb6025042ff6bd878ac1994e85 0\ta\x00S 160000 61780798228d17af2d34fce4cfbdf35556832472 0\tsub\x00"
	got, err := parseTrackedListing([]byte(good))
	if err != nil || len(got) != 2 || got[0] != (trackedPath{Tag: 'H', Mode: "100644", Name: "a"}) || got[1] != (trackedPath{Tag: 'S', Mode: "160000", Name: "sub"}) {
		t.Fatalf("a listing that parses is read: %+v, %v", got, err)
	}
	for _, bad := range []string{
		"H 100644 78981922613b2afb6025042ff6bd878ac1994e85 0 a\x00",
		"H 100644 0\ta\x00",
		"HH 100644 78981922613b2afb6025042ff6bd878ac1994e85 0\ta\x00",
		"H 100644 78981922613b2afb6025042ff6bd878ac1994e85 0\t\x00",
	} {
		if _, err := parseTrackedListing([]byte(bad)); err == nil {
			t.Errorf("%q: a record that does not parse is read", bad)
		}
	}
}
