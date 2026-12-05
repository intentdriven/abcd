package gitutil_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestATreeListingIsKeptUntilItsIndexChanges: what a working tree tracks is
// asked of git once per index, and a kept listing is never one for another
// index, another tree, another environment or a context that ended. A tree
// asked three times starts one ls-files; a path staged, a path removed from
// the index, and a byte of the index changed by hand each start another and
// are listed as git now lists them, and so does the same bytes written back;
// a linked worktree, whose index is its own, is asked for itself, and again
// once its own config changes; a split index, whose listing lies partly
// beside the index, is asked of git each time; a git that takes the
// repository for another account's refuses it, though its listing is kept;
// and an ended context is refused too.
func TestATreeListingIsKeptUntilItsIndexChanges(t *testing.T) {
	repo := newRepo(t, "")
	write := func(dir, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(dir string, args ...string) {
		t.Helper()
		if out, err := runGit(t, dir, args...); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	write(repo, "a.md")
	commitAll(t, repo)
	linked := filepath.Join(t.TempDir(), "linked")
	git(repo, "worktree", "add", "-q", "-b", "lane", linked)
	write(linked, "only-here.md")
	git(linked, "add", "only-here.md")
	asked := countAsked(t, "ls-files")

	list := func(top string, want ...string) {
		t.Helper()
		got, err := gitutil.TrackedInTreeContext(context.Background(), top)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("TrackedInTreeContext(%s) = %q, %v; want %q", top, got, err, want)
		}
		// A caller may change what it was given; the kept listing is not
		// the slice it holds.
		if len(got) > 0 {
			got[0] = "changed by the caller"
		}
	}
	for range 3 {
		list(repo, "a.md")
	}
	if n := asked(); n != 1 {
		t.Fatalf("a tree asked three times started %d ls-files; want one", n)
	}

	write(repo, "b.md")
	git(repo, "add", "b.md")
	list(repo, "a.md", "b.md")
	if n := asked(); n != 2 {
		t.Fatalf("after a path was staged, %d ls-files; want it asked again (2)", n)
	}
	git(repo, "rm", "-q", "--cached", "a.md")
	list(repo, "b.md")
	list(repo, "b.md")
	if n := asked(); n != 3 {
		t.Fatalf("after a path left the index, %d ls-files; want it asked again once (3)", n)
	}

	// A byte of the index changed by anything but git: the same size, the
	// same name, another listing.
	index := filepath.Join(repo, ".git", "index")
	data, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	at := strings.LastIndex(string(data), "b.md")
	if at < 0 {
		t.Fatal("the index does not hold b.md")
	}
	original := slices.Clone(data)
	data[at] = 'c'
	if err := os.WriteFile(index, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := gitutil.TrackedInTreeContext(context.Background(), repo); slices.Equal(got, []string{"b.md"}) {
		t.Fatalf("an index changed by hand was listed from the listing kept for the old one: %q, %v", got, err)
	}
	if n := asked(); n < 4 {
		t.Fatalf("after the index changed by hand, %d ls-files; want it asked again", n)
	}
	// The old bytes back, in a file written since: git is asked again, since
	// an index that changed and changed back while git read it must not pass
	// for one that held still.
	if err := os.WriteFile(index, original, 0o644); err != nil {
		t.Fatal(err)
	}
	before := asked()
	list(repo, "b.md")
	list(repo, "b.md")
	if n := asked(); n != before+1 {
		t.Fatalf("the index's old bytes back in a new write started %d ls-files; want it asked again once", n-before)
	}
	before = asked()

	list(linked, "a.md", "only-here.md")
	if n := asked(); n != before+1 {
		t.Fatalf("a linked worktree started %d ls-files; want its own (%d)", n, before+1)
	}

	// A worktree's own config is the tree's too.
	git(linked, "config", "extensions.worktreeConfig", "true")
	git(linked, "config", "--worktree", "core.quotePath", "true")
	list(linked, "a.md", "only-here.md")
	if n := asked(); n != before+2 {
		t.Fatalf("after the worktree's own config changed, %d ls-files; want it asked again (%d)", n, before+2)
	}

	list(repo, "b.md") // kept, for the two refusals below
	t.Run("another account's", func(t *testing.T) {
		t.Setenv("GIT_TEST_ASSUME_DIFFERENT_OWNER", "1")
		if got, err := gitutil.TrackedInTreeContext(context.Background(), repo); err == nil || !strings.Contains(err.Error(), "git could not read") {
			t.Fatalf("a repository git refuses as another account's = %q, %v; want it refused, kept listing or not", got, err)
		}
	})

	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := gitutil.TrackedInTreeContext(ended, repo); err == nil {
		t.Fatalf("an ended context = %q, %v; want it refused, kept listing or not", got, err)
	}

	// A split index keeps part of the listing beside the index: each
	// listing is git's.
	git(repo, "update-index", "--split-index")
	before = asked()
	list(repo, "b.md")
	list(repo, "b.md")
	if n := asked(); n != before+2 {
		t.Fatalf("a split index started %d ls-files for two listings; want each asked of git (%d)", n, before+2)
	}
}

// TestAConfigThatIncludesAnotherKeepsNothing: git reads the file an include
// or includeIf section names, which no key hashes, so where the repository's
// config or the worktree's own has one, every listing and every empty tree's
// name is git's own, and stays right as git's answer changes with that file.
func TestAConfigThatIncludesAnotherKeepsNothing(t *testing.T) {
	for _, tc := range []struct{ name, section string }{
		{"include", "[include]\n\tpath = extra.cfg\n"},
		{"includeIf", "[includeIf \"gitdir:/nowhere/\"]\n\tpath = extra.cfg\n"},
		{"include in capitals", "[INCLUDE]\n\tpath = extra.cfg\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRepo(t, "")
			if err := os.WriteFile(filepath.Join(repo, "a.md"), []byte("a\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			commitAll(t, repo)
			config := filepath.Join(repo, ".git", "config")
			f, err := os.OpenFile(config, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.WriteString(tc.section); err != nil {
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			listed := countAsked(t, "ls-files")
			named := countAsked(t, "hash-object")
			for range 2 {
				if got, err := gitutil.TrackedInTreeContext(context.Background(), repo); err != nil || !slices.Equal(got, []string{"a.md"}) {
					t.Fatalf("TrackedInTreeContext = %q, %v; want [a.md]", got, err)
				}
				if _, err := gitutil.EmptyTreeName(repo); err != nil {
					t.Fatal(err)
				}
			}
			if n, m := listed(), named(); n != 2 || m != 2 {
				t.Fatalf("a config that includes another: %d ls-files and %d hash-object for two asks each; want each asked of git (2, 2)", n, m)
			}
		})
	}
}

// TestAWorktreeConfigThatIncludesAnotherKeepsNothing: a linked worktree's own
// config is read by git too, so an include there gives the worktree's
// listing no key, as one in the repository's config does. The same worktree
// with a plain config of its own is listed once for two asks, so it is the
// include, and nothing else, that sends each listing to git.
func TestAWorktreeConfigThatIncludesAnotherKeepsNothing(t *testing.T) {
	repo := newRepo(t, "")
	if err := os.WriteFile(filepath.Join(repo, "a.md"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commitAll(t, repo)
	linked := filepath.Join(t.TempDir(), "linked")
	git := func(dir string, args ...string) {
		t.Helper()
		if out, err := runGit(t, dir, args...); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git(repo, "worktree", "add", "-q", "-b", "lane", linked)
	git(linked, "config", "extensions.worktreeConfig", "true")
	git(linked, "config", "--worktree", "core.quotePath", "true")
	listed := countAsked(t, "ls-files")
	list := func() {
		t.Helper()
		for range 2 {
			if got, err := gitutil.TrackedInTreeContext(context.Background(), linked); err != nil || !slices.Equal(got, []string{"a.md"}) {
				t.Fatalf("TrackedInTreeContext = %q, %v; want [a.md]", got, err)
			}
		}
	}
	list()
	if n := listed(); n != 1 {
		t.Fatalf("a worktree with a plain config of its own: %d ls-files for two listings; want one", n)
	}
	git(linked, "config", "--worktree", "include.path", "extra.cfg")
	list()
	if n := listed(); n != 3 {
		t.Fatalf("a worktree whose own config includes another: %d more ls-files for two listings; want each asked of git (2)", n-1)
	}
}
