package loop

// checkoutff_standin_test.go holds the fast-forward of a repository where
// git, unlike the judge's reads, would not read the range as stored: a
// replace ref for a commit or a blob the range brings in, or a graft file.
// The judge reads every object as stored, so it declines there rather than
// let the merge write content the stored range does not hold.

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// ffSide makes a commit on a side branch of upstream from the checkout's
// commit, writing files, and fetches it into the checkout; it returns it.
func ffSide(f *ffFix, files map[string]string) string {
	f.t.Helper()
	base := f.co.Git("rev-parse", "HEAD")
	f.up.Git("checkout", "-q", "-b", "side", base)
	for p, c := range files {
		f.up.Write(p, c)
	}
	f.up.Commit("side")
	side := f.up.Git("rev-parse", "HEAD")
	f.up.Git("push", "-q", "origin", "side")
	f.up.Git("checkout", "-q", "main")
	f.co.Git("fetch", "-q", "--no-recurse-submodules", "origin")
	return side
}

// ffStoodIn fails the test where the fast-forward took content the stored
// range does not hold, then requires it declined with nothing changed.
func ffStoodIn(f *ffFix, path, stored string) {
	f.t.Helper()
	before := ffSnapshot(f.t, f.co, true)
	res := f.ff(nil, nil)
	if res.Outcome == ffMoved {
		got, err := os.ReadFile(filepath.Join(f.co.Root(), path))
		f.t.Fatalf("the fast-forward moved the checkout; %s now reads %q (%v), the stored tip holding %q", path, got, err, stored)
	}
	f.wantDeclined(res, ffReplaced, "")
	ffSame(f.t, before, ffSnapshot(f.t, f.co, true))
}

// TestAFastForwardDeclinesWhereGitReadsObjectsOtherThanAsStored: a replace
// ref for the tip, one for a blob the range brings in, one for the tip beside
// a skip-worktree file with local bytes, and a graft file each decline the
// fast-forward as replaced-objects, with every byte of the checkout as it was.
func TestAFastForwardDeclinesWhereGitReadsObjectsOtherThanAsStored(t *testing.T) {
	t.Run("a replace ref for the tip", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		other := ffSide(f, map[string]string{"f.txt": "b\n", "g.txt": "other\n"})
		f.co.Git("update-ref", "refs/replace/"+f.tip, other)
		ffStoodIn(f, "g.txt", "(absent)")
	})
	t.Run("a replace ref for a blob the range brings in", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		blob := f.co.Git("rev-parse", f.tip+":f.txt")
		standin := filepath.Join(t.TempDir(), "standin")
		if err := os.WriteFile(standin, []byte("other\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		f.co.Git("update-ref", "refs/replace/"+blob, f.co.Git("hash-object", "-w", standin))
		ffStoodIn(f, "f.txt", "b\n")
	})
	t.Run("a replace ref for the tip beside a skip-worktree file", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		other := ffSide(f, map[string]string{"f.txt": "b\n", "keep.txt": "other\n"})
		f.co.Git("update-index", "--skip-worktree", "keep.txt")
		ffWrite(t, f.co, "keep.txt", "mine\n")
		f.co.Git("update-ref", "refs/replace/"+f.tip, other)
		ffStoodIn(f, "keep.txt", "k\n")
	})
	t.Run("a graft file", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		ffWrite(t, f.co, ".git/info/grafts", f.tip+"\n")
		ffStoodIn(f, "f.txt", "b\n")
	})
}
