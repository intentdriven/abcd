package gitutil_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

func resolved(t *testing.T, p string) string {
	t.Helper()
	got, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// TestLinkedWorktreeNamesTheMainCheckout: a linked worktree, at its top or
// below it, is one, and its main checkout is named.
func TestLinkedWorktreeNamesTheMainCheckout(t *testing.T) {
	ignoreHome(t)
	repo := newRepo(t, "")
	wt := addWorktree(t, repo)
	below := filepath.Join(wt, "a", "b")
	if err := os.MkdirAll(below, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{wt, below} {
		main, linked := gitutil.LinkedWorktree(dir)
		if !linked || main != resolved(t, repo) {
			t.Errorf("LinkedWorktree(%s) = %q, %v; want %q, true", dir, main, linked, resolved(t, repo))
		}
	}
}

// TestLinkedWorktreeIsNotAMainCheckoutASubmoduleOrAPlainFolder: each has no
// link file naming another tree's repository.
func TestLinkedWorktreeIsNotAMainCheckoutASubmoduleOrAPlainFolder(t *testing.T) {
	ignoreHome(t)
	inner := newRepo(t, "")
	addWorktree(t, inner)
	super := newRepo(t, "")
	if out, err := runGit(t, super, "-c", "protocol.file.allow=always", "submodule", "add", "-q", inner, "sub"); err != nil {
		t.Fatalf("submodule add: %v: %s", err, out)
	}
	for name, dir := range map[string]string{
		"a main checkout": super,
		"a submodule":     filepath.Join(super, "sub"),
		"a plain folder":  t.TempDir(),
	} {
		if main, linked := gitutil.LinkedWorktree(dir); linked || main != "" {
			t.Errorf("%s: LinkedWorktree = %q, %v; want not linked", name, main, linked)
		}
	}
}

// TestLinkedWorktreeOfABareRepositoryNamesNoMainCheckout: there is none.
func TestLinkedWorktreeOfABareRepositoryNamesNoMainCheckout(t *testing.T) {
	ignoreHome(t)
	repo := newRepo(t, "")
	addWorktree(t, repo)
	bare := filepath.Join(t.TempDir(), "bare.git")
	gittest.CloneBare(t, repo, bare)
	wt := filepath.Join(t.TempDir(), "of-bare")
	if out, err := runGit(t, bare, "worktree", "add", "-q", "--detach", wt, "HEAD"); err != nil {
		t.Fatalf("worktree add: %v: %s", err, out)
	}
	if main, linked := gitutil.LinkedWorktree(wt); !linked || main != "" {
		t.Fatalf("LinkedWorktree = %q, %v; want \"\", true", main, linked)
	}
}

// TestLinkedWorktreeOfAHeldLaneNamesNoMainCheckout: a lane whose .git file
// names a folder of the fence store is linked, whether or not that folder says
// which repository it shares, and nothing under the store is answered.
func TestLinkedWorktreeOfAHeldLaneNamesNoMainCheckout(t *testing.T) {
	home := ignoreHome(t)
	gitDir := abcdhome.Path(home, gitutil.FenceFolder, strings.Repeat("a", 40), "lane", "git")
	writeFileAt(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/main\n")
	wt := t.TempDir()
	writeFileAt(t, filepath.Join(wt, ".git"), "gitdir: "+gitDir+"\n")
	if main, linked := gitutil.LinkedWorktree(wt); !linked || main != "" {
		t.Fatalf("LinkedWorktree = %q, %v; want \"\", true", main, linked)
	}
}
