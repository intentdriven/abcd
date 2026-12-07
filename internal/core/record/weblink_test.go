package record

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestWebLinkNamesTheFileOnOriginsDefaultBranch: the record view's link is the
// github.com address of the file on origin's default branch as last fetched,
// for the https and ssh forms; a file origin's branch lacks, a remote off
// github.com and a checkout with no origin get none.
func TestWebLinkNamesTheFileOnOriginsDefaultBranch(t *testing.T) {
	r := gittest.NewRepo(t)
	rel := ".abcd/work/issues/open/iss-1-a b.md"
	p := filepath.Join(r.Root(), filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.Git("add", "-A")
	r.Git("commit", "-q", "-m", "record")
	if got := WebLink(r.Root(), rel); got != "" {
		t.Errorf("a checkout with no origin has a link: %q", got)
	}
	r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	r.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	const want = "https://github.com/o/r/blob/main/.abcd/work/issues/open/iss-1-a%20b.md"
	for _, u := range []string{"https://github.com/o/r.git", "git@github.com:o/r.git", "ssh://git@github.com/o/r"} {
		r.Git("config", "remote.origin.url", u)
		if got := WebLink(r.Root(), rel); got != want {
			t.Errorf("origin %s: got %q, want %q", u, got, want)
		}
	}
	if got := WebLink(r.Root(), ".abcd/work/issues/open/iss-2-local.md"); got != "" {
		t.Errorf("a file origin's branch lacks has a link: %q", got)
	}
	for _, u := range []string{"https://gitlab.com/o/r.git", "git://github.com/o/r.git", "/srv/git/r.git", "https://github.com/o/r/x.git"} {
		r.Git("config", "remote.origin.url", u)
		if got := WebLink(r.Root(), rel); got != "" {
			t.Errorf("origin %s has a link: %q", u, got)
		}
	}
	r.Git("config", "remote.origin.url", "https://github.com/o/r.git")
	if got := WebLink(r.Root(), "../outside.md"); got != "" {
		t.Errorf("a path outside the checkout has a link: %q", got)
	}
}
