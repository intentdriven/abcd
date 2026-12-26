package gitutil_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestUnlookedReadsFlaggedPathsSafely: each flag counts while something stands
// at its path, a name with a line break and a link included (the link is not
// followed); an absent file and an empty submodule folder hold no edit.
func TestUnlookedReadsFlaggedPathsSafely(t *testing.T) {
	repo := gittest.NewRepo(t)
	root := repo.Root()
	in := func(rel string) string { return filepath.Join(root, rel) }
	for _, name := range []string{"skip", "assume", "both", "line\nbreak", "gone", "plain"} {
		repo.Write(name, name+"\n")
	}
	if err := os.Symlink("nowhere", in("link")); err != nil {
		t.Fatal(err)
	}
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "files")
	head := repo.Git("rev-parse", "HEAD")
	for _, sub := range []string{"empty-sub", "full-sub"} {
		repo.Git("update-index", "--add", "--cacheinfo", "160000,"+head+","+sub)
		if err := os.Mkdir(in(sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(in("full-sub/work"), []byte("work\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"skip", "both", "line\nbreak", "gone", "link", "empty-sub", "full-sub"} {
		repo.Git("update-index", "--skip-worktree", "--", name)
	}
	for _, name := range []string{"assume", "both"} {
		repo.Git("update-index", "--assume-unchanged", "--", name)
	}
	if err := os.Remove(in("gone")); err != nil {
		t.Fatal(err)
	}

	entries, err := gitutil.ListIndex(context.Background(), root, gitutil.MaxIndexListing)
	if err != nil {
		t.Fatal(err)
	}
	got := gitutil.Unlooked(root, entries)
	slices.Sort(got)
	want := []string{"assume", "both", "full-sub", "line\nbreak", "link", "skip"}
	if !slices.Equal(got, want) {
		t.Fatalf("the flagged paths that stand: %q, want %q", got, want)
	}
	if _, err := gitutil.ListIndex(context.Background(), root, 16); err == nil {
		t.Fatal("a listing past its cap is read")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := gitutil.ListIndex(ctx, root, gitutil.MaxIndexListing); !errors.Is(err, context.Canceled) {
		t.Fatalf("a listing whose time is gone: %v", err)
	}
}

// TestSubmoduleReadsBesideTheFlags: the folder a worktree keeps its
// submodules' repositories in is found through its .git file, a relative one
// included; a .git file that names nothing is an error, never "none".
func TestSubmoduleReadsBesideTheFlags(t *testing.T) {
	dir := t.TempDir()
	wt, admin := filepath.Join(dir, "wt"), filepath.Join(dir, "admin")
	for _, d := range []string{wt, admin} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := func(body string) {
		if err := os.WriteFile(filepath.Join(wt, ".git"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link("gitdir: ../admin\n")
	if got, err := gitutil.SubmoduleRepositories(wt); got != "" || err != nil {
		t.Fatalf("no modules folder: %q, %v", got, err)
	}
	if err := os.Mkdir(filepath.Join(admin, "modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := gitutil.SubmoduleRepositories(wt); got != filepath.Join(admin, "modules") || err != nil {
		t.Fatalf("a modules folder behind a relative link: %q, %v", got, err)
	}
	link("not a link\n")
	if got, err := gitutil.SubmoduleRepositories(wt); err == nil {
		t.Fatalf("a .git file naming nothing answered %q", got)
	}
}

// TestNoModulesFolderIsReadInAHeldLane: where the .git file names a launch's
// git directory, the answer is the held lane's own error whether or not a
// `modules` folder lies there, and never "none". The launch reads its own.
func TestNoModulesFolderIsReadInAHeldLane(t *testing.T) {
	_, lane, _ := laneRepo(t)
	gitDir, _ := gittest.HoldLane(t, lane)
	modules := filepath.Join(gitDir, "worktrees", "lane", "modules")
	held := func(what string) {
		t.Helper()
		if got, err := gitutil.SubmoduleRepositories(lane); got != "" || !errors.Is(err, gitutil.ErrLaneHeld) {
			t.Errorf("%s: %q, %v, want the held lane's own error", what, got, err)
		}
	}
	held("no modules folder in the launch's git directory")
	if err := os.Mkdir(modules, 0o700); err != nil {
		t.Fatal(err)
	}
	held("a modules folder in the launch's git directory")
	t.Setenv(gitutil.FenceGitDirEnv, gitDir)
	if got, err := gitutil.SubmoduleRepositories(lane); got != modules || err != nil {
		t.Errorf("asked by the launch itself: %q, %v", got, err)
	}
}
