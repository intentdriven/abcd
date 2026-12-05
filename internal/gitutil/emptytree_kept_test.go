package gitutil_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/shellquote"
)

const (
	sha1EmptyTree   = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	sha256EmptyTree = "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321"
)

// countAsked puts a git first on PATH, for the length of t, that runs the git
// first on PATH before and counts each command it is asked whose arguments
// hold sub; the count is the function returned.
func countAsked(t *testing.T, sub string) func() int {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the counting git is a POSIX shell script")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	tally := filepath.Join(dir, "tally")
	shim := "#!/bin/sh\nfor a in \"$@\"; do\n  if [ \"$a\" = " + shellquote.Single(sub) + " ]; then echo x >> " + shellquote.Single(tally) + "; break; fi\ndone\n" +
		"exec " + shellquote.Single(real) + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(shim), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() int {
		data, err := os.ReadFile(tally)
		if os.IsNotExist(err) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(data), "x")
	}
}

// TestEmptyTreeNameIsKeptPerRepositoryAndObjectFormat: git is asked the empty
// tree's name once per repository and object format, and the kept answer is
// never another repository's or another format's. A SHA-1 and a SHA-256
// repository asked in turn each get their own name with one git each; a
// linked worktree of the SHA-256 one gets the SHA-256 name; a repository made
// again in the same place under the other format is asked again and named
// for its new format; a root git's search would not stop at (a subdirectory)
// is asked of git every time; and the context form shares the kept answer
// yet refuses a context already ended.
func TestEmptyTreeNameIsKeptPerRepositoryAndObjectFormat(t *testing.T) {
	one := gittest.NewRepoFormat(t, "sha1")
	two := gittest.NewRepoFormat(t, "sha256")
	two.Commit("c0")
	linked := filepath.Join(t.TempDir(), "linked")
	two.Git("worktree", "add", "--detach", linked)
	sub := filepath.Join(two.Root(), "sub")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	asked := countAsked(t, "hash-object")

	name := func(root, want string) {
		t.Helper()
		got, err := gitutil.EmptyTreeName(root)
		if err != nil || got != want {
			t.Fatalf("EmptyTreeName(%s) = %q, %v; want %q", root, got, err, want)
		}
	}
	for range 3 {
		name(one.Root(), sha1EmptyTree)
		name(two.Root(), sha256EmptyTree)
	}
	if n := asked(); n != 2 {
		t.Fatalf("git was asked %d times for two repositories asked three times each; want once per repository", n)
	}

	name(linked, sha256EmptyTree)
	name(linked, sha256EmptyTree)
	if n := asked(); n != 3 {
		t.Fatalf("git was asked %d times after a linked worktree was asked twice; want 3", n)
	}

	// The same place, made again under the other format.
	if err := os.RemoveAll(filepath.Join(one.Root(), ".git")); err != nil {
		t.Fatal(err)
	}
	one.Git("init", "-q", "--object-format=sha256", one.Root())
	name(one.Root(), sha256EmptyTree)
	if n := asked(); n != 4 {
		t.Fatalf("git was asked %d times after the repository was made again; want it asked again (4)", n)
	}

	name(sub, sha256EmptyTree)
	name(sub, sha256EmptyTree)
	if n := asked(); n != 6 {
		t.Fatalf("git was asked %d times after a subdirectory was asked twice; want each asked of git (6)", n)
	}

	got, err := gitutil.EmptyTreeNameContext(context.Background(), two.Root())
	if err != nil || got != sha256EmptyTree {
		t.Fatalf("EmptyTreeNameContext = %q, %v; want %q", got, err, sha256EmptyTree)
	}
	if n := asked(); n != 6 {
		t.Fatalf("the context form asked git (%d) for a repository whose answer is kept", n)
	}
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := gitutil.EmptyTreeNameContext(ended, two.Root()); err == nil || got != "" {
		t.Fatalf("EmptyTreeNameContext under an ended context = %q, %v; want it refused", got, err)
	}

	// Another git first on PATH answers for itself: the kept answer was the
	// last git's.
	gittest.ShimGit(t, []string{"no-such-subcommand"}, "", 0)
	name(two.Root(), sha256EmptyTree)
	if n := asked(); n != 7 {
		t.Fatalf("git was asked %d times after another git came first on PATH; want it asked again (7)", n)
	}

	// So does git in another environment: here one in which it takes the
	// repository for another account's.
	t.Setenv("GIT_TEST_ASSUME_DIFFERENT_OWNER", "1")
	got, err = gitutil.EmptyTreeName(two.Root())
	t.Logf("asked as another account's repository: %q, %v", got, err)
	if n := asked(); n != 8 {
		t.Fatalf("git was asked %d times in another environment; want it asked again (8)", n)
	}
}
