package gitutil_test

// heldlane_test.go holds the look every runner takes before it starts git
// (heldlane.go): in a worktree whose .git file names a folder under the fence
// folder of abcd's home, no process starts unless the variable the launch
// hands abcd names the folder too, and everywhere else git runs as before.
// No launch writes such a .git file yet, so gittest.HoldLane makes that state.

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// heldRunner is one exported function of the package that starts git in a
// directory it is given. silent marks one whose answer has no error to carry
// the refusal in: it starts no git and gives its empty answer.
type heldRunner struct {
	run    func(dir string) error
	silent bool
}

func silently(f func(dir string)) heldRunner {
	return heldRunner{run: func(dir string) error { f(dir); return nil }, silent: true}
}

func runs(f func(dir string) error) heldRunner { return heldRunner{run: f} }

// heldRunners is every exported function of the package that reaches a git
// command run in a directory. TestEveryRunnerOfThePackageIsAskedInAHeldLane
// holds it to the code.
var heldRunners = map[string]heldRunner{
	"AliasDefinedContext": runs(func(d string) error {
		_, err := gitutil.AliasDefinedContext(context.Background(), d, "", "zz")
		return err
	}),
	"ArchiveTree": runs(func(d string) error { _, err := gitutil.ArchiveTree(d, "HEAD"); return err }),
	"CommonDir":   runs(func(d string) error { _, err := gitutil.CommonDir(d); return err }),
	"CommonDirContext": runs(func(d string) error {
		_, err := gitutil.CommonDirContext(context.Background(), d)
		return err
	}),
	"CatFileBatch": runs(func(d string) error {
		_, err := gitutil.CatFileBatch(d, []string{strings.Repeat("a", 40)}, 1<<10)
		return err
	}),
	"CatFileBatchContext": runs(func(d string) error {
		_, err := gitutil.CatFileBatchContext(context.Background(), d, []string{strings.Repeat("a", 40)}, 1<<10)
		return err
	}),
	"ListIndex": runs(func(d string) error {
		_, err := gitutil.ListIndex(context.Background(), d, 1<<10)
		return err
	}),
	"TreePathTypes": runs(func(d string) error {
		_, err := gitutil.TreePathTypes(d, strings.Repeat("a", 40), []string{"a"})
		return err
	}),
	"RunCommitCommandBounded": runs(func(d string) error {
		_, err := gitutil.RunCommitCommandBounded(d, time.Minute, errors.New("stalled"), "status")
		return err
	}),
	"RunCommitCommandBoundedAsStored": runs(func(d string) error {
		_, err := gitutil.RunCommitCommandBoundedAsStored(d, time.Minute, errors.New("stalled"), "status")
		return err
	}),
	"FilterOverrides":      runs(func(d string) error { _, err := gitutil.FilterOverrides(d); return err }),
	"MergeDriverOverrides": runs(func(d string) error { _, err := gitutil.MergeDriverOverrides(d); return err }),
	"MergeDriverOverridesContext": runs(func(d string) error {
		_, err := gitutil.MergeDriverOverridesContext(context.Background(), d)
		return err
	}),
	"RepoConfig":   runs(func(d string) error { _, err := gitutil.RepoConfig(d, "^user"); return err }),
	"CheckIgnored": silently(func(d string) { gitutil.CheckIgnored(d, []string{"a"}) }),
	"IsIgnored":    silently(func(d string) { gitutil.IsIgnored(d, "a") }),
	"IgnoredUnder": runs(func(d string) error { _, err := gitutil.IgnoredUnder(d, "."); return err }),
	"IgnoreRules": runs(func(d string) error {
		_, err := gitutil.IgnoreRules(context.Background(), d, []string{"a"})
		return err
	}),
	"OwnExcludesArgs": runs(func(d string) error { _, err := gitutil.OwnExcludesArgs(context.Background(), d); return err }),
	"IgnoredInTree": runs(func(d string) error {
		_, err := gitutil.IgnoredInTree(context.Background(), d, os.TempDir(), []string{"a"})
		return err
	}),
	"CheckIgnoredInTree": runs(func(d string) error {
		_, err := gitutil.CheckIgnoredInTree(context.Background(), d, os.TempDir(), []string{"a"})
		return err
	}),
	"SharedRepositoryBare": runs(func(d string) error {
		_, err := gitutil.SharedRepositoryBare(context.Background(), d)
		return err
	}),
	"EmptyTree": runs(func(d string) error { _, err := gitutil.EmptyTree(d); return err }),
	"EmptyTreeName": runs(func(d string) error {
		_, err := gitutil.EmptyTreeName(d)
		return err
	}),
	"EmptyTreeNameContext": runs(func(d string) error {
		_, err := gitutil.EmptyTreeNameContext(context.Background(), d)
		return err
	}),
	"DefaultRef":        silently(func(d string) { gitutil.DefaultRef(d) }),
	"DefaultRefContext": silently(func(d string) { gitutil.DefaultRefContext(context.Background(), d) }),
	"DefaultRefFailureContext": runs(func(d string) error {
		return gitutil.DefaultRefFailureContext(context.Background(), d)
	}),
	"TrackedDefaultBranch": silently(func(d string) { gitutil.TrackedDefaultBranch(d, "origin") }),
	"TrackedDefaultBranchContext": silently(func(d string) {
		gitutil.TrackedDefaultBranchContext(context.Background(), d, "origin")
	}),
	"RunWithIndex": runs(func(d string) error { _, err := gitutil.RunWithIndex(d, "/ix", 1<<10, "ls-files"); return err }),
	"StreamWithIndex": runs(func(d string) error {
		return gitutil.StreamWithIndex(d, "/ix", io.Discard, "ls-files")
	}),
	"RunWithIndexAsCheckedOut": runs(func(d string) error {
		_, err := gitutil.RunWithIndexAsCheckedOut(d, "/ix", 1<<10, "ls-files")
		return err
	}),
	"StreamWithIndexAsCheckedOut": runs(func(d string) error {
		return gitutil.StreamWithIndexAsCheckedOut(d, "/ix", io.Discard, "ls-files")
	}),
	"Gitlinks":          runs(func(d string) error { _, err := gitutil.Gitlinks(d); return err }),
	"GitlinksWithIndex": runs(func(d string) error { _, err := gitutil.GitlinksWithIndex(d, "/ix"); return err }),
	"MovedGitlinks":     runs(func(d string) error { _, err := gitutil.MovedGitlinks(d, "/ix"); return err }),
	"HooksPaths":        runs(func(d string) error { _, err := gitutil.HooksPaths(d); return err }),
	"LazyFetchGuard": runs(func(d string) error {
		_, err := gitutil.LazyFetchGuard(context.Background(), d, []string{"log"})
		return err
	}),
	"ResolveRangeBase":   runs(func(d string) error { _, _, err := gitutil.ResolveRangeBase(d, "HEAD"); return err }),
	"ResolveCommit":      runs(func(d string) error { _, err := gitutil.ResolveCommit(d, "HEAD"); return err }),
	"RequireFullHistory": runs(func(d string) error { return gitutil.RequireFullHistory(d) }),
	"RunCappedBytes": runs(func(d string) error {
		_, err := gitutil.RunCappedBytes(d, 1<<10, "log")
		return err
	}),
	"RunCappedBytesContext": runs(func(d string) error {
		_, err := gitutil.RunCappedBytesContext(context.Background(), d, 1<<10, "log")
		return err
	}),
	"Status": runs(func(d string) error { _, err := gitutil.Status(d, 1<<10, gitutil.StatusOptions{}); return err }),
	"StatusContext": runs(func(d string) error {
		_, err := gitutil.StatusContext(context.Background(), d, 1<<10, gitutil.StatusOptions{})
		return err
	}),
	"DefaultBranchRoots": runs(func(d string) error { _, err := gitutil.DefaultBranchRoots(d); return err }),
	"Net":                runs(func(d string) error { _, err := gitutil.Net(d, "ls-remote", "."); return err }),
	"NetEach":            runs(func(d string) error { return gitutil.NetEach(d, 64, func(string) {}, "ls-remote", ".") }),
	"NetEachContext": runs(func(d string) error {
		return gitutil.NetEachContext(context.Background(), d, 64, func(string) {}, "ls-remote", ".")
	}),
	"RunNetEachContext": runs(func(d string) error {
		return gitutil.RunNetEachContext(context.Background(), d, 64, func(string) {}, "ls-remote", ".")
	}),
	"NetInputContext": runs(func(d string) error {
		_, err := gitutil.NetInputContext(context.Background(), d, "x\n", "hash-object", "--stdin")
		return err
	}),
	"LocalGit":         runs(func(d string) error { _, err := gitutil.LocalGit(d, "status"); return err }),
	"PersonLocalGit":   runs(func(d string) error { _, err := gitutil.PersonLocalGit(d, "status"); return err }),
	"RemoteHeadBranch": runs(func(d string) error { _, err := gitutil.RemoteHeadBranch(nil, d, "origin"); return err }),
	"RemoteHeadTip": runs(func(d string) error {
		_, _, err := gitutil.RemoteHeadTip(context.Background(), nil, d, "origin")
		return err
	}),
	"NetContext": runs(func(d string) error {
		_, err := gitutil.NetContext(context.Background(), d, "ls-remote", ".")
		return err
	}),
	"NetAskContext": runs(func(d string) error {
		_, err := gitutil.NetAskContext(context.Background(), d, 1<<10, "config", "--get", "user.name")
		return err
	}),
	"RunCappedAsStored":  runs(func(d string) error { _, err := gitutil.RunCappedAsStored(d, 1<<10, "log"); return err }),
	"RootCommitAsStored": runs(func(d string) error { _, err := gitutil.RootCommitAsStored(d); return err }),
	"RootCommitAsStoredContext": runs(func(d string) error {
		_, err := gitutil.RootCommitAsStoredContext(context.Background(), d)
		return err
	}),
	"IsAncestorAsStored": runs(func(d string) error { _, err := gitutil.IsAncestorAsStored(d, "HEAD", "HEAD"); return err }),
	"RunCappedExitOneAsStored": runs(func(d string) error {
		_, _, err := gitutil.RunCappedExitOneAsStored(d, 1<<10, "log")
		return err
	}),
	"RunCappedExitOneAsStoredContext": runs(func(d string) error {
		_, _, err := gitutil.RunCappedExitOneAsStoredContext(context.Background(), d, 1<<10, "log")
		return err
	}),
	"RunCappedBytesAsStoredGroupContext": runs(func(d string) error {
		_, err := gitutil.RunCappedBytesAsStoredGroupContext(context.Background(), d, "", 1<<10, "log")
		return err
	}),
	"RunCappedBytesAsStoredContext": runs(func(d string) error {
		_, err := gitutil.RunCappedBytesAsStoredContext(context.Background(), d, "", 1<<10, "log")
		return err
	}),
	"EachAsStoredContext": runs(func(d string) error {
		return gitutil.EachAsStoredContext(context.Background(), d, 64, func(string) {}, "log")
	}),
	"StreamAsStored":     runs(func(d string) error { return gitutil.StreamAsStored(d, io.Discard, "log") }),
	"WorkingTreeCommand": runs(func(d string) error { return gitutil.WorkingTreeCommand(d, "status").Run() }),
	"WorkingTreeCommandContext": runs(func(d string) error {
		return gitutil.WorkingTreeCommandContext(context.Background(), d, "status").Run()
	}),
	"WorkingTreeCommitCommand": runs(func(d string) error {
		return gitutil.WorkingTreeCommitCommand(context.Background(), d, "status").Run()
	}),
	"InRepo":     silently(func(d string) { gitutil.InRepo(d) }),
	"IsAncestor": runs(func(d string) error { _, err := gitutil.IsAncestor(d, "HEAD", "HEAD"); return err }),
	"RootCommit": runs(func(d string) error { _, err := gitutil.RootCommit(d); return err }),
	"RootCommitContext": runs(func(d string) error {
		_, err := gitutil.RootCommitContext(context.Background(), d)
		return err
	}),
	"CheckoutRoot": runs(func(d string) error { _, err := gitutil.CheckoutRoot(d, "the issue ledger"); return err }),
	"CheckoutRootContext": runs(func(d string) error {
		_, err := gitutil.CheckoutRootContext(context.Background(), d, "the issue ledger")
		return err
	}),
	"TrackedFiles": runs(func(d string) error { _, err := gitutil.TrackedFiles(d); return err }),
	"TrackedFilesContext": runs(func(d string) error {
		_, err := gitutil.TrackedFilesContext(context.Background(), d)
		return err
	}),
	"TrackedInTreeContext": runs(func(d string) error {
		_, err := gitutil.TrackedInTreeContext(context.Background(), d)
		return err
	}),
	"Run":        runs(func(d string) error { _, err := gitutil.Run(d, "log"); return err }),
	"RunLimited": runs(func(d string) error { _, err := gitutil.RunLimited(d, 1<<10, "log"); return err }),
	"RunLimitedContext": runs(func(d string) error {
		_, err := gitutil.RunLimitedContext(context.Background(), d, 1<<10, "log")
		return err
	}),
	"RunLimitedNetContext": runs(func(d string) error {
		_, err := gitutil.RunLimitedNetContext(context.Background(), d, 1<<10, "ls-remote", ".")
		return err
	}),
	"RunCapped":        runs(func(d string) error { _, err := gitutil.RunCapped(d, 1<<10, "log"); return err }),
	"RunCappedExitOne": runs(func(d string) error { _, _, err := gitutil.RunCappedExitOne(d, 1<<10, "log"); return err }),
	"RunCappedExitOneContext": runs(func(d string) error {
		_, _, err := gitutil.RunCappedExitOneContext(context.Background(), d, 1<<10, "log")
		return err
	}),
	"RunCappedContext": runs(func(d string) error {
		_, err := gitutil.RunCappedContext(context.Background(), d, 1<<10, "log")
		return err
	}),
	"OriginURL":       runs(func(d string) error { _, err := gitutil.OriginURL(context.Background(), d); return err }),
	"Toplevel":        runs(func(d string) error { _, err := gitutil.Toplevel(d); return err }),
	"ToplevelContext": runs(func(d string) error { _, err := gitutil.ToplevelContext(context.Background(), d); return err }),
	"RevParseAbsPath": runs(func(d string) error { _, err := gitutil.RevParseAbsPath(d, "--show-toplevel"); return err }),
	"RevParseAbsPathContext": runs(func(d string) error {
		_, err := gitutil.RevParseAbsPathContext(context.Background(), d, "--show-toplevel")
		return err
	}),
	"ListWorktrees": runs(func(d string) error { _, err := gitutil.ListWorktrees(d, 1<<10); return err }),
	"ListWorktreesContext": runs(func(d string) error {
		_, err := gitutil.ListWorktreesContext(context.Background(), d, 1<<10)
		return err
	}),
	"EachWorktree": runs(func(d string) error { return gitutil.EachWorktree(d, func(gitutil.Worktree) {}) }),
	"OpenVerifiedObjects": runs(func(d string) error {
		v, err := gitutil.OpenVerifiedObjects(context.Background(), d)
		if err == nil {
			v.Close()
		}
		return err
	}),
}

// notAskedInALane are the exported functions the walk finds that run git in no
// directory they are given, each with why.
var notAskedInALane = map[string]string{
	"RunTreeCommand": "runs the command it is handed, which WorkingTreeCommand or WorkingTreeCommitCommand built and refused",
}

// laneRepo is a repository with a linked worktree on the branch "lane", and a
// folder below the worktree's top.
func laneRepo(t *testing.T) (repo *gittest.Repo, lane, below string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	repo = gittest.NewRepo(t)
	repo.Write("a/b/c.txt", "c\n")
	repo.Commit("one")
	lane = filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "lane", lane)
	return repo, lane, filepath.Join(lane, "a", "b")
}

// TestNoRunnerStartsGitInAHeldLane: asked at the top of a lane a launch holds
// or below it, every runner of the package starts no process and gives the
// package's own error for it.
func TestNoRunnerStartsGitInAHeldLane(t *testing.T) {
	_, lane, below := laneRepo(t)
	gittest.HoldLane(t, lane)
	gitutil.ColdGitVersionForTest(t)
	starts := gittest.RecordGit(t)
	for name, r := range heldRunners {
		for _, dir := range []string{lane, below} {
			err := r.run(dir)
			if !r.silent && !errors.Is(err, gitutil.ErrLaneHeld) {
				t.Errorf("%s in %s: %v, want the held lane's own error", name, filepath.Base(dir), err)
			}
			if err != nil && strings.Contains(err.Error(), "fence"+string(filepath.Separator)) {
				t.Errorf("%s names the launch's folder: %v", name, err)
			}
		}
		if got := starts(); len(got) > 0 {
			t.Fatalf("%s started git in a held lane: %q", name, got)
		}
	}
	if _, err := gitutil.HeldLane(lane); !errors.Is(err, gitutil.ErrLaneHeld) {
		t.Errorf("HeldLane = %v", err)
	}
}

// TestGitRunsInAHeldLaneOnlyForTheLaunchThatHoldsIt: the variable admits abcd
// where it names the git directory the .git file points into, or the folder
// the file names itself, and nowhere else.
func TestGitRunsInAHeldLaneOnlyForTheLaunchThatHoldsIt(t *testing.T) {
	_, lane, below := laneRepo(t)
	gitDir, _ := gittest.HoldLane(t, lane)
	other := filepath.Join(filepath.Dir(filepath.Dir(gitDir)), "other", ".git")
	if err := os.MkdirAll(other, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(gitDir, link); err != nil {
		t.Fatal(err)
	}
	starts := gittest.RecordGit(t)
	for _, c := range []struct {
		what, value string
		goes        bool
	}{
		{"the launch's git directory", gitDir, true},
		{"the folder the .git file names", filepath.Join(gitDir, "worktrees", "lane"), true},
		{"a link to the launch's git directory", link, true},
		{"another launch's git directory", other, false},
		{"another lane's folder in this git directory", filepath.Join(gitDir, "worktrees", "two"), false},
		{"a folder around the git directory", filepath.Dir(gitDir), false},
		{"the fence folder", abcdhome.Path(os.Getenv("HOME"), "fence"), false},
		{"a relative path", "run-1/git/lane/.git", false},
		{"nothing", "", false},
	} {
		t.Setenv(gitutil.FenceGitDirEnv, c.value)
		before := len(starts())
		for _, dir := range []string{lane, below} {
			out, err := gitutil.Run(dir, "rev-parse", "--abbrev-ref", "HEAD")
			if c.goes && (err != nil || out != "lane") {
				t.Errorf("%s: %q, %v; want git's answer", c.what, out, err)
			}
			if !c.goes && !errors.Is(err, gitutil.ErrLaneHeld) {
				t.Errorf("%s: %q, %v; want the held lane's own error", c.what, out, err)
			}
		}
		if after := len(starts()); !c.goes && after != before {
			t.Errorf("%s started git: %q", c.what, starts()[before:])
		}
	}
}

// TestALaneIsHeldHoweverItsFolderIsReached: a link to the lane, a spelling
// git resolves, a home that has moved since, and a repository planted below
// the lane's top all name a held lane.
func TestALaneIsHeldHoweverItsFolderIsReached(t *testing.T) {
	repo, lane, below := laneRepo(t)
	gittest.HoldLane(t, lane)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(below, link); err != nil {
		t.Fatal(err)
	}
	planted := filepath.Join(lane, "planted")
	if err := os.MkdirAll(planted, 0o700); err != nil {
		t.Fatal(err)
	}
	gittest.NewRepoAt(t, planted)
	starts := gittest.RecordGit(t)
	ask := func(what, dir string, args ...string) {
		t.Helper()
		if _, err := gitutil.Run(dir, append(args, "rev-parse", "HEAD")...); !errors.Is(err, gitutil.ErrLaneHeld) {
			t.Errorf("%s: %v, want the held lane's own error", what, err)
		}
	}
	ask("a link into the lane", link)
	ask("a folder beside a link's target", link+"/../../a")
	ask("a spelling with dots", lane+"/a/../a/b/.")
	ask("a folder that is not there", filepath.Join(lane, "gone", "deeper"))
	ask("a repository planted below the lane's top", planted)
	ask("a -C of the command's own", repo.Root(), "-C", lane)
	t.Chdir(lane)
	ask("the working directory", "")
	ask("a relative path", "a")
	t.Setenv("HOME", t.TempDir())
	ask("a home that has moved", lane)
	t.Setenv("HOME", "")
	ask("no home", lane)
	if got := starts(); len(got) > 0 {
		t.Errorf("git started: %q", got)
	}
}

// TestAWorktreeCommandReachesNoHeldLane: `git worktree remove`, `move` and
// `repair` go through the .git file of the worktree they are given, so one
// run from the main checkout is refused for a held lane, and the reads of the
// repository's own list are not.
func TestAWorktreeCommandReachesNoHeldLane(t *testing.T) {
	repo, lane, _ := laneRepo(t)
	gittest.HoldLane(t, lane)
	starts := gittest.RecordGit(t)
	for _, args := range [][]string{
		{"worktree", "remove", "--", lane},
		{"worktree", "remove", "--force", lane},
		{"worktree", "move", lane, filepath.Join(t.TempDir(), "to")},
		{"worktree", "repair", lane},
		{"-c", "core.quotePath=false", "worktree", "remove", lane},
	} {
		if err := gitutil.WorkingTreeCommand(repo.Root(), args...).Run(); !errors.Is(err, gitutil.ErrLaneHeld) {
			t.Errorf("git %q: %v, want the held lane's own error", args, err)
		}
	}
	if got := starts(); len(got) > 0 {
		t.Errorf("git started: %q", got)
	}
	wts, err := gitutil.ListWorktrees(repo.Root(), 1<<16)
	if err != nil || len(wts) != 2 || gitutil.ShortRef(wts[1].Branch) != "lane" {
		t.Errorf("the main checkout's list = %+v, %v; want the lane and its branch", wts, err)
	}
}

// TestAGitFileThatCannotBeJudgedStartsNoGit: a .git file that cannot be read
// or is larger than git takes may name a launch's folder, so no git starts,
// under an error that says which.
func TestAGitFileThatCannotBeJudgedStartsNoGit(t *testing.T) {
	_, lane, below := laneRepo(t)
	file := filepath.Join(lane, ".git")
	starts := gittest.RecordGit(t)
	check := func(what string) {
		t.Helper()
		for _, dir := range []string{lane, below} {
			_, err := gitutil.Run(dir, "rev-parse", "HEAD")
			if !errors.Is(err, gitutil.ErrGitFileUnread) || errors.Is(err, gitutil.ErrLaneHeld) {
				t.Errorf("%s: %v, want the unread file's own error", what, err)
			}
			if err != nil && strings.Contains(err.Error(), lane) {
				t.Errorf("%s: the error carries an absolute path: %v", what, err)
			}
		}
		if got := starts(); len(got) > 0 {
			t.Fatalf("%s: git started: %q", what, got)
		}
	}
	if os.Getuid() != 0 {
		if err := os.Chmod(file, 0); err != nil {
			t.Fatal(err)
		}
		check("an unreadable .git file")
		if err := os.Chmod(file, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(file, append([]byte("gitdir: /x\n"), make([]byte, 1<<20)...), 0o600); err != nil {
		t.Fatal(err)
	}
	check("an oversize .git file")
	// The variable admits abcd where it names what the file names, which
	// cannot be told here.
	t.Setenv(gitutil.FenceGitDirEnv, filepath.Dir(lane))
	check("an oversize .git file with the variable set")
}

// TestGitRunsAsBeforeWhereNoLaunchHoldsTheLane: a main checkout, a linked
// worktree, a submodule, a bare repository, a worktree git answers for again
// once the launch has ended, a folder in no repository and a .git file that
// names no folder are git's to answer for, as before, the variable set or
// not. So are a linked worktree and a submodule whose repository lies in a
// launch's temporary folder or in a folder of checks: both are under the
// fence folder, and neither is a launch's git directory.
func TestGitRunsAsBeforeWhereNoLaunchHoldsTheLane(t *testing.T) {
	repo, lane, below := laneRepo(t)
	repo.AddSubmodule("sub")
	bare := filepath.Join(t.TempDir(), "bare.git")
	gittest.CloneBare(t, repo.Root(), bare)
	_, restore := gittest.HoldLane(t, lane)
	restore()
	fence := abcdhome.Path(os.Getenv("HOME"), "fence")
	temp := filepath.Join(fence, "t", "abcdefgh", "t", "001")
	checks := filepath.Join(fence, "checks", "c1", "turn")
	for _, top := range []string{temp, checks} {
		if err := os.MkdirAll(filepath.Join(top, "repo"), 0o700); err != nil {
			t.Fatal(err)
		}
		r := gittest.NewRepoAt(t, filepath.Join(top, "repo"))
		r.Write("c.txt", "c\n")
		r.Commit("one")
		r.AddSubmodule("sub")
		r.Git("worktree", "add", "-q", "-b", "lane", filepath.Join(top, "lane"))
	}
	for _, set := range []string{"", abcdhome.Path(os.Getenv("HOME"), "fence", "x")} {
		t.Setenv(gitutil.FenceGitDirEnv, set)
		for what, dir := range map[string]string{
			"the main checkout":     repo.Root(),
			"a folder below it":     filepath.Join(repo.Root(), "a", "b"),
			"its git directory":     filepath.Join(repo.Root(), ".git"),
			"a linked worktree":     lane,
			"a folder below that":   below,
			"a submodule":           filepath.Join(repo.Root(), "sub"),
			"a bare repository":     bare,
			"a bare one's contents": filepath.Join(bare, "refs"),

			"a linked worktree in a launch's temporary folder": filepath.Join(temp, "lane"),
			"a submodule in a launch's temporary folder":       filepath.Join(temp, "repo", "sub"),
			"a linked worktree in a folder of checks":          filepath.Join(checks, "lane"),
		} {
			if _, err := gitutil.HeldLane(dir); err != nil {
				t.Errorf("%s: HeldLane = %v", what, err)
			}
			if out, err := gitutil.Run(dir, "rev-parse", "HEAD"); err != nil || !gitutil.IsFullSHA(out) {
				t.Errorf("%s: %q, %v; want git's answer", what, out, err)
			}
		}
		outside := t.TempDir()
		if _, err := gitutil.Run(outside, "rev-parse", "HEAD"); gitutil.ExitCode(err) != 128 {
			t.Errorf("a folder in no repository: %v, want git's own refusal", err)
		}
		if err := os.WriteFile(filepath.Join(outside, ".git"), []byte("not a pointer\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := gitutil.Run(outside, "rev-parse", "HEAD"); gitutil.ExitCode(err) != 128 {
			t.Errorf("a .git file naming no folder: %v, want git's own refusal", err)
		}
	}
}

// TestAPointerIsALaunchsByTheRootCommitItNames: a .git file holds its folder
// where the component after the fence folder is a root commit's full object
// name, in any case and under any home, or where the file stops before that
// name is whole. A place of the fence folder's with another name there is no
// launch's.
func TestAPointerIsALaunchsByTheRootCommitItNames(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	fence := abcdhome.Path(home, "fence")
	linked := filepath.Join(t.TempDir(), "linked")
	if err := os.MkdirAll(fence, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fence, linked); err != nil {
		t.Fatal(err)
	}
	sha1, sha256 := strings.Repeat("a1", 20), strings.Repeat("b2", 32)
	const rest = "/run-1/git/lane/.git/worktrees/lane"
	for target, held := range map[string]bool{
		fence + "/" + sha1 + rest:                                             true,
		fence + "/" + sha256 + rest:                                           true,
		fence + "/" + strings.ToUpper(sha1) + rest:                            true,
		linked + "/" + sha1 + rest:                                            true,
		fence + "/t/../" + sha1 + rest:                                        true,
		fence + abcdhome.Path("/t/abcdefgh/t/1", "fence") + "/" + sha1 + rest: true,
		fence:                             true,
		fence + "/":                       true,
		fence + "/" + sha1:                true,
		fence + "/" + sha1[:9]:            true,
		fence + "/" + sha1[:9] + rest:     false,
		fence + "/t/abcdefgh/t/1" + rest:  false,
		fence + "/checks/c1" + rest:       false,
		linked + "/t/abcdefgh/t/1" + rest: false,
		fence + "/t":                      false,
		home + "/elsewhere" + rest:        false,
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: "+target+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := gitutil.HeldLane(dir); errors.Is(err, gitutil.ErrLaneHeld) != held || !held && err != nil {
			t.Errorf("a .git file naming %s: %v, want held %v", strings.TrimPrefix(target, home), err, held)
		}
	}
}

// TestGitStartsInTheFolderTheLookResolved: asked for a folder by a link, every
// runner starts git in the folder the look found behind it and never by the
// link, so a link that is turned elsewhere after the look moves no git.
func TestGitStartsInTheFolderTheLookResolved(t *testing.T) {
	repo, _, _ := laneRepo(t)
	real, err := filepath.EvalSymlinks(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "by-a-link")
	if err := os.Symlink(repo.Root(), link); err != nil {
		t.Fatal(err)
	}
	gitutil.ColdGitVersionForTest(t)
	starts := gittest.RecordGit(t)
	for name, r := range heldRunners {
		before := len(starts())
		_ = r.run(link)
		for _, s := range starts()[before:] {
			_, line, _ := strings.Cut(s, "\t")
			if strings.Contains(line, "by-a-link") || strings.Contains(line, "-C ") && !strings.Contains(line+" ", "-C "+real+" ") {
				t.Errorf("%s started git by the folder as written: git %s", name, line)
			}
		}
	}
	if len(starts()) == 0 {
		t.Fatal("no runner started git: nothing was judged")
	}
}

// TestACommandIsJudgedByTheRepositoryItNames: --git-dir and --work-tree say
// which repository a git command reads and where, whatever folder it starts
// in, so one that names a held lane or the launch's git directory is refused.
func TestACommandIsJudgedByTheRepositoryItNames(t *testing.T) {
	repo, lane, below := laneRepo(t)
	gitDir, _ := gittest.HoldLane(t, lane)
	own := filepath.Join(repo.Root(), ".git")
	for _, args := range [][]string{
		{"--git-dir", gitDir, "status"},
		{"--git-dir=" + filepath.Join(gitDir, "worktrees", "lane"), "status"},
		{"--git-dir", filepath.Join(lane, ".git"), "status"},
		{"--git-dir=" + own, "--work-tree=" + lane, "status"},
		{"--git-dir=" + own, "--work-tree", below, "status"},
		{"-C", filepath.Dir(lane), "--git-dir=" + own, "--work-tree=lane", "status"},
	} {
		if _, err := gitutil.RefuseHeldLane(repo.Root(), args); !errors.Is(err, gitutil.ErrLaneHeld) {
			t.Errorf("git %q: %v, want the held lane's own error", args, err)
		}
	}
	for _, args := range [][]string{
		{"--git-dir", own, "--work-tree=" + repo.Root(), "status"},
		{"--git-dir=.git", "--work-tree", ".", "status"},
		{"rev-parse", "--git-dir"},
	} {
		if _, err := gitutil.RefuseHeldLane(repo.Root(), args); err != nil {
			t.Errorf("git %q: %v, want git to start", args, err)
		}
	}
	t.Setenv(gitutil.FenceGitDirEnv, gitDir)
	if _, err := gitutil.RefuseHeldLane(repo.Root(), []string{"--git-dir", gitDir, "--work-tree", lane, "status"}); err != nil {
		t.Errorf("the launch's own: %v, want git to start", err)
	}
}

// TestAnUnreadableGitFileAboveARepositoryStartsNoGit: the .git file of a
// folder above the repository asked about may be a held lane's, wherever it
// lies, so one that cannot be read starts no git below it.
func TestAnUnreadableGitFileAboveARepositoryStartsNoGit(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	t.Setenv("HOME", t.TempDir())
	above := t.TempDir()
	repo := filepath.Join(above, "repo")
	if err := os.Mkdir(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	gittest.NewRepoAt(t, repo)
	if err := os.WriteFile(filepath.Join(above, ".git"), []byte("gitdir: /x\n"), 0); err != nil {
		t.Fatal(err)
	}
	starts := gittest.RecordGit(t)
	if _, err := gitutil.Run(repo, "rev-parse", "--git-dir"); !errors.Is(err, gitutil.ErrGitFileUnread) {
		t.Errorf("%v, want the unread file's own error", err)
	}
	if got := starts(); len(got) > 0 {
		t.Errorf("git started: %q", got)
	}
}

// TestAKeptAnswerIsNotGivenInAHeldLane: the tracked listing kept from before a
// launch began is not answered from while the launch holds the lane, since its
// key is read from the folder the .git file names.
func TestAKeptAnswerIsNotGivenInAHeldLane(t *testing.T) {
	_, lane, _ := laneRepo(t)
	if files, err := gitutil.TrackedInTreeContext(context.Background(), lane); err != nil || len(files) != 1 {
		t.Fatalf("before the launch: %q, %v", files, err)
	}
	gittest.HoldLane(t, lane)
	if files, err := gitutil.TrackedInTreeContext(context.Background(), lane); !errors.Is(err, gitutil.ErrLaneHeld) {
		t.Errorf("in the held lane: %q, %v; want the held lane's own error", files, err)
	}
}

// TestCheckoutRootSaysTheLaneIsHeld: the one question every record store asks
// names the fenced launch, and stays the refusal its callers map.
func TestCheckoutRootSaysTheLaneIsHeld(t *testing.T) {
	_, lane, _ := laneRepo(t)
	gittest.HoldLane(t, lane)
	_, err := gitutil.CheckoutRoot(lane, "the issue ledger")
	if !errors.Is(err, gitutil.ErrNoCheckoutRoot) || !errors.Is(err, gitutil.ErrLaneHeld) ||
		!strings.Contains(err.Error(), "fenced launch") || strings.Contains(err.Error(), "core.worktree") {
		t.Errorf("CheckoutRoot = %v", err)
	}
}

// TestEveryRunnerOfThePackageIsAskedInAHeldLane: heldRunners names exactly
// the exported functions of the package that reach a git command, so a runner
// added later is asked in a held lane too. The reach is read by name from the
// package's source: a use of a function's name is an edge to it.
func TestEveryRunnerOfThePackageIsAskedInAHeldLane(t *testing.T) {
	bodies, starters := packageFunctions(t)
	if len(starters) == 0 {
		t.Fatal("no function of the package starts git: the walk reads nothing")
	}
	reaches := func(name string) bool {
		seen := map[string]bool{}
		queue := []string{name}
		for len(queue) > 0 {
			n := queue[0]
			queue = queue[1:]
			if seen[n] {
				continue
			}
			seen[n] = true
			if starters[n] {
				return true
			}
			queue = append(queue, bodies[n]...)
		}
		return false
	}
	for name := range bodies {
		_, row := heldRunners[name]
		_, not := notAskedInALane[name]
		switch found := ast.IsExported(name) && reaches(name); {
		case found && !row && !not:
			t.Errorf("%s reaches a git command and heldRunners does not ask it", name)
		case !found && (row || not):
			t.Errorf("%s is named here and reaches no git command", name)
		}
	}
}

// packageFunctions reads the package's source: the names each function uses,
// and the functions that start git in a directory themselves.
func packageFunctions(t *testing.T) (bodies map[string][]string, starters map[string]bool) {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	bodies, starters = map[string][]string{}, map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			name := fn.Name.Name
			bodies[name] = append(bodies[name], "")
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Ident:
					bodies[name] = append(bodies[name], n.Name)
				case *ast.CallExpr:
					// probeGitVersion runs `git version` in no directory.
					if startsGit(n) && name != "probeGitVersion" {
						starters[name] = true
					}
				}
				return true
			})
		}
	}
	return bodies, starters
}

// startsGit reports whether call builds a command of the constant "git".
func startsGit(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !slices.Contains([]string{"Command", "CommandContext"}, sel.Sel.Name) {
		return false
	}
	return slices.ContainsFunc(call.Args, func(a ast.Expr) bool {
		lit, ok := a.(*ast.BasicLit)
		return ok && lit.Value == `"git"`
	})
}
