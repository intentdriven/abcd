package loop

// checkoutff_test.go holds the fast-forward of a drive's checkout
// (checkoutff.go; spc-2611251808377435, step 4) on real repositories: an
// upstream clone that lands commits on a bare origin, and the person's
// checkout, a clone of origin that fetched them. Every declined case takes a
// snapshot of the whole checkout before and after the call and compares all
// of it: HEAD, every ref under refs/heads/, the index's entries, every file's
// bytes and mode, tracked or not (the git directory's included where nothing
// ran), and the stash list. Watched failing: the file did not exist, so none
// of these compiled; the command's tests were watched failing again with each
// of the merge row's guards taken out.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// fastForwardCheckout judges the checkout at root and, where nothing is in
// the way, fast-forwards it (judgeCheckoutFF, then actCheckoutFF), as the
// drive's start does with the two told apart (terminal.startFastForward).
func fastForwardCheckout(root, branch, tip string, lanes []string, before func() error) (ffResult, error) {
	j, err := judgeCheckoutFF(root, branch, tip, lanes)
	if err != nil {
		return ffResult{}, err
	}
	return actCheckoutFF(j, before)
}

// ffFix is an upstream clone and the person's checkout over one bare origin.
type ffFix struct {
	t      *testing.T
	up, co *gittest.Repo
	tip    string
}

// newFF seeds origin with tracked files, an ignore rule for *.log and a
// directory r/, and clones it as the checkout, level with origin.
func newFF(t *testing.T) *ffFix {
	t.Helper()
	up := gittest.NewRepo(t)
	up.Write("f.txt", "a\n")
	up.Write("keep.txt", "k\n")
	up.Write("del.txt", "d\n")
	up.Write("old.txt", "o\n")
	up.Write("r/a.txt", "ra\n")
	up.Write(".gitignore", "*.log\n")
	up.Commit("seed")
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, origin)
	up.Git("remote", "add", "origin", origin)
	up.Git("push", "-q", "origin", "main")
	co := gittest.NewRepo(t)
	co.Git("remote", "add", "origin", origin)
	co.Git("fetch", "-q", "origin")
	co.Git("reset", "-q", "--hard", "origin/main")
	f := &ffFix{t: t, up: up, co: co}
	f.tip = up.Git("rev-parse", "HEAD")
	return f
}

// land commits what change makes upstream, pushes it to origin and fetches it
// into the checkout; the tip is origin's new answer.
func (f *ffFix) land(change func(up *gittest.Repo)) {
	f.t.Helper()
	change(f.up)
	f.up.Git("add", "-A", "-f")
	f.up.Git("commit", "-q", "--allow-empty", "-m", "incoming")
	f.push()
}

// push sends upstream's main to origin and fetches it into the checkout.
func (f *ffFix) push() {
	f.t.Helper()
	f.up.Git("push", "-q", "origin", "main")
	f.co.Git("fetch", "-q", "--no-recurse-submodules", "origin")
	f.tip = f.up.Git("rev-parse", "main")
}

// ff runs the fast-forward of the checkout to the tip.
func (f *ffFix) ff(lanes []string, before func() error) ffResult {
	f.t.Helper()
	res, err := fastForwardCheckout(f.co.Root(), "main", f.tip, lanes, before)
	if err != nil {
		f.t.Fatalf("fastForwardCheckout: %v", err)
	}
	return res
}

// declined runs the fast-forward, which must decline as kind naming path
// (when it is not ""), and proves the checkout unchanged, its git directory
// included.
func (f *ffFix) declined(kind ffKind, path string) ffResult {
	f.t.Helper()
	before := ffSnapshot(f.t, f.co, true)
	res := f.ff(nil, nil)
	f.wantDeclined(res, kind, path)
	ffSame(f.t, before, ffSnapshot(f.t, f.co, true))
	return res
}

func (f *ffFix) wantDeclined(res ffResult, kind ffKind, path string) {
	f.t.Helper()
	if res.Outcome != ffDeclined || res.Kind != kind {
		f.t.Fatalf("the fast-forward is declined as %s: %+v", kind, res)
	}
	if path != "" && !slices.Contains(res.Paths, path) {
		f.t.Fatalf("the declined fast-forward names %q: %+v", path, res)
	}
	if res.Sentence == "" || len(res.Paths) > ffMaxNamed || !slices.Contains(ffKinds, res.Kind) {
		f.t.Fatalf("a declined result carries a sentence, a known kind and at most %d paths: %+v", ffMaxNamed, res)
	}
}

// raced runs the fast-forward with change made between the reading and the
// act; it must end declined as git-refused with the checkout as change left
// it.
func (f *ffFix) raced(change func()) ffResult {
	f.t.Helper()
	var before map[string]string
	res := f.ff(nil, func() error {
		change()
		before = ffSnapshot(f.t, f.co, false)
		return nil
	})
	f.wantDeclined(res, ffGitRefused, "")
	ffSame(f.t, before, ffSnapshot(f.t, f.co, false))
	return res
}

// moved runs the fast-forward, which must move the checkout to the tip.
func (f *ffFix) moved(commits int) {
	f.t.Helper()
	from := f.co.Git("rev-parse", "HEAD")
	res := f.ff(nil, nil)
	if res.Outcome != ffMoved || res.From != from || res.To != f.tip || res.Commits != commits {
		f.t.Fatalf("the checkout moves from %s to %s, %d commits: %+v", from, f.tip, commits, res)
	}
	if head, ref := f.co.Git("rev-parse", "HEAD"), f.co.Git("rev-parse", "refs/heads/main"); head != f.tip || ref != f.tip {
		f.t.Fatalf("HEAD and main are at the tip %s: %s %s", f.tip, head, ref)
	}
	if sym := f.co.Git("symbolic-ref", "HEAD"); sym != "refs/heads/main" {
		f.t.Fatalf("HEAD still names main: %s", sym)
	}
}

// nothing runs the fast-forward, which must have nothing to do, and proves
// the checkout unchanged.
func (f *ffFix) nothing() {
	f.t.Helper()
	before := ffSnapshot(f.t, f.co, true)
	res := f.ff(nil, nil)
	if res.Outcome != ffNothing || res.Sentence != "" || res.Kind != "" {
		f.t.Fatalf("nothing to do and nothing said: %+v", res)
	}
	ffSame(f.t, before, ffSnapshot(f.t, f.co, true))
}

// ffMay runs git in r, its exit status ignored: a command that stops
// half-way on purpose (a conflict, a failing exec).
func ffMay(t *testing.T, r *gittest.Repo, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", r.Root(), "-c", "user.email=fixture@example.invalid",
		"-c", "user.name=Fixture", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Env = r.Env()
	_, _ = cmd.CombinedOutput()
}

// ffSnapshot is the whole checkout: HEAD as stored, every branch, the index's
// entries, the stash list and every file's mode and bytes (a link's target),
// the git directory's only with gitDir.
func ffSnapshot(t *testing.T, r *gittest.Repo, gitDir bool) map[string]string {
	t.Helper()
	s := map[string]string{
		"HEAD file": ffRead(t, filepath.Join(r.Root(), ".git", "HEAD")),
		"branches":  r.Git("for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/"),
		"index":     r.Git("ls-files", "--stage", "-v"),
		"stash":     r.Git("stash", "list"),
	}
	err := filepath.WalkDir(r.Root(), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(r.Root(), path)
		if rel == ".git" && !gitDir {
			return filepath.SkipDir
		}
		fi, err := os.Lstat(path)
		if err != nil {
			return err
		}
		v := fi.Mode().String()
		switch {
		case fi.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			v += " -> " + target
		case fi.Mode().IsRegular():
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(b)
			v += " " + hex.EncodeToString(sum[:])
		}
		s["file "+filepath.ToSlash(rel)] = v
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// ffSame fails the test naming every part of the checkout that differs.
func ffSame(t *testing.T, before, after map[string]string) {
	t.Helper()
	var diff []string
	for k, v := range before {
		if w, ok := after[k]; !ok || w != v {
			diff = append(diff, fmt.Sprintf("%s: %q, then %q", k, v, w))
		}
	}
	for k, w := range after {
		if _, ok := before[k]; !ok {
			diff = append(diff, fmt.Sprintf("%s: absent, then %q", k, w))
		}
	}
	if len(diff) > 0 {
		slices.Sort(diff)
		t.Fatalf("the checkout changed:\n  %s", strings.Join(diff, "\n  "))
	}
}

func ffRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func ffWrite(t *testing.T, r *gittest.Repo, rel, content string) {
	t.Helper()
	r.Write(rel, content)
}

// ffImport writes commits on upstream's main through one fast-import: each
// entry of commits is one commit's file changes (path to content).
func ffImport(t *testing.T, up *gittest.Repo, commits []map[string]string) {
	t.Helper()
	var b strings.Builder
	from := up.Git("rev-parse", "main")
	for i, files := range commits {
		msg := fmt.Sprintf("imported %d\n", i)
		fmt.Fprintf(&b, "commit refs/heads/main\ncommitter Fixture <fixture@example.invalid> %d +0000\ndata %d\n%s", 1700000000+i, len(msg), msg)
		if i == 0 {
			fmt.Fprintf(&b, "from %s\n", from)
		}
		paths := make([]string, 0, len(files))
		for p := range files {
			paths = append(paths, p)
		}
		slices.Sort(paths)
		for _, p := range paths {
			fmt.Fprintf(&b, "M 100644 inline %s\ndata %d\n%s\n", p, len(files[p]), files[p])
		}
		b.WriteString("\n")
	}
	cmd := exec.Command("git", "-C", up.Root(), "fast-import", "--quiet")
	cmd.Env = up.Env()
	cmd.Stdin = strings.NewReader(b.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git fast-import: %v\n%s", err, out)
	}
}

// ffFoldsCase reports whether the file system under dir folds case.
func ffFoldsCase(t *testing.T, dir string) bool {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "fold-probe"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(filepath.Join(dir, "fold-probe"))
	_, err := os.Lstat(filepath.Join(dir, "FOLD-PROBE"))
	return err == nil
}

// TestACleanCheckoutBehindIsFastForwarded: a clean checkout behind by one
// commit, and by several hundred, ends at the tip with its branch there.
func TestACleanCheckoutBehindIsFastForwarded(t *testing.T) {
	t.Run("by one", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.moved(1)
		if got := ffRead(t, filepath.Join(f.co.Root(), "f.txt")); got != "b\n" {
			t.Fatalf("the incoming file is checked out: %q", got)
		}
	})
	t.Run("by several hundred", func(t *testing.T) {
		f := newFF(t)
		var commits []map[string]string
		for i := range 300 {
			commits = append(commits, map[string]string{"many.txt": fmt.Sprintf("%d\n", i), fmt.Sprintf("m/%d.txt", i): "x\n"})
		}
		ffImport(t, f.up, commits)
		f.push()
		f.moved(300)
	})
}

// TestWorkOnPathsTheRangeDoesNotTouchIsKept: a dirty tracked file and an
// untracked file on paths the range does not touch are byte for byte the
// same after the fast-forward.
func TestWorkOnPathsTheRangeDoesNotTouchIsKept(t *testing.T) {
	f := newFF(t)
	f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
	ffWrite(t, f.co, "keep.txt", "mine\n")
	ffWrite(t, f.co, "mine.txt", "untracked\n")
	f.moved(1)
	if a, b := ffRead(t, filepath.Join(f.co.Root(), "keep.txt")), ffRead(t, filepath.Join(f.co.Root(), "mine.txt")); a != "mine\n" || b != "untracked\n" {
		t.Fatalf("the person's work is kept: %q %q", a, b)
	}
}

// TestADirtyFileTheRangeChangesDeclines: a dirty tracked file the range
// changes, deletes or renames declines the fast-forward, naming it, and so
// does one whose bytes are already origin's (F-19).
func TestADirtyFileTheRangeChangesDeclines(t *testing.T) {
	cases := []struct {
		name, path, dirty string
		change            func(up *gittest.Repo)
	}{
		{"changed", "f.txt", "mine\n", func(up *gittest.Repo) { up.Write("f.txt", "b\n") }},
		{"deleted", "del.txt", "mine\n", func(up *gittest.Repo) { up.Remove("del.txt") }},
		{"renamed", "old.txt", "mine\n", func(up *gittest.Repo) { up.Git("mv", "old.txt", "new.txt") }},
		{"bytes equal to origin's", "f.txt", "b\n", func(up *gittest.Repo) { up.Write("f.txt", "b\n") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFF(t)
			f.land(c.change)
			ffWrite(t, f.co, c.path, c.dirty)
			f.declined(ffDirtyPath, c.path)
		})
	}
}

// TestSomethingInTheWayOfAnAddedPathDeclines: each thing standing where the
// range adds a path declines the fast-forward as in-the-way, naming it.
func TestSomethingInTheWayOfAnAddedPathDeclines(t *testing.T) {
	cases := []struct {
		name, path string
		change     func(up *gittest.Repo)
		place      func(t *testing.T, co *gittest.Repo)
	}{
		{"an untracked file", "new.txt",
			func(up *gittest.Repo) { up.Write("new.txt", "n\n") },
			func(t *testing.T, co *gittest.Repo) { ffWrite(t, co, "new.txt", "mine\n") }},
		{"an ignored file", "new.log",
			func(up *gittest.Repo) { up.Write("new.log", "n\n") },
			func(t *testing.T, co *gittest.Repo) { ffWrite(t, co, "new.log", "mine\n") }},
		{"an untracked file where a directory is added", "d",
			func(up *gittest.Repo) { up.Write("d/x.txt", "n\n") },
			func(t *testing.T, co *gittest.Repo) { ffWrite(t, co, "d", "mine\n") }},
		{"an untracked directory where a file is added", "p/y.txt",
			func(up *gittest.Repo) { up.Write("p", "n\n") },
			func(t *testing.T, co *gittest.Repo) { ffWrite(t, co, "p/y.txt", "mine\n") }},
		{"a directory replaced by a file that holds an ignored file", "r/b.log",
			func(up *gittest.Repo) {
				if err := os.RemoveAll(filepath.Join(up.Root(), "r")); err != nil {
					t.Fatal(err)
				}
				up.Write("r", "now a file\n")
			},
			func(t *testing.T, co *gittest.Repo) { ffWrite(t, co, "r/b.log", "mine\n") }},
		{"an entry added with intent to add", "new.txt",
			func(up *gittest.Repo) { up.Write("new.txt", "n\n") },
			func(t *testing.T, co *gittest.Repo) {
				ffWrite(t, co, "new.txt", "mine\n")
				co.Git("add", "-N", "new.txt")
				co.Remove("new.txt")
			}},
		{"a symbolic link above the path", "lib",
			func(up *gittest.Repo) { up.Write("lib/x.txt", "n\n") },
			func(t *testing.T, co *gittest.Repo) {
				if err := os.Symlink(t.TempDir(), filepath.Join(co.Root(), "lib")); err != nil {
					t.Fatal(err)
				}
			}},
		{"a symbolic link at the path", "new.txt",
			func(up *gittest.Repo) { up.Write("new.txt", "n\n") },
			func(t *testing.T, co *gittest.Repo) {
				if err := os.Symlink("keep.txt", filepath.Join(co.Root(), "new.txt")); err != nil {
					t.Fatal(err)
				}
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFF(t)
			f.land(c.change)
			c.place(t, f.co)
			f.declined(ffInTheWay, c.path)
		})
	}
	t.Run("a file whose name differs only in case", func(t *testing.T) {
		f := newFF(t)
		if !ffFoldsCase(t, f.co.Root()) {
			t.Skip("this file system does not fold case")
		}
		f.land(func(up *gittest.Repo) { up.Write("README.MD", "n\n") })
		ffWrite(t, f.co, "readme.md", "mine\n")
		f.declined(ffInTheWay, "README.MD")
	})
}

// TestTheIndexDeclinesWhereGitWouldNotLook: a staged change anywhere declines
// as staged; a file marked assume-unchanged or skip-worktree with local
// changes on a path the range changes declines as hidden-change, since git
// would overwrite it without looking.
func TestTheIndexDeclinesWhereGitWouldNotLook(t *testing.T) {
	t.Run("a staged change on a path the range does not touch", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		ffWrite(t, f.co, "keep.txt", "staged\n")
		f.co.Git("add", "keep.txt")
		f.declined(ffStaged, "keep.txt")
	})
	for _, mark := range []string{"--assume-unchanged", "--skip-worktree"} {
		t.Run(mark, func(t *testing.T) {
			f := newFF(t)
			f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
			f.co.Git("update-index", mark, "f.txt")
			ffWrite(t, f.co, "f.txt", "mine\n")
			f.declined(ffHiddenChange, "f.txt")
		})
	}
}

// TestACheckedOutSubmoduleTheRangeMovesDeclines: a submodule checked out here
// whose gitlink the range changes declines as submodule.
func TestACheckedOutSubmoduleTheRangeMovesDeclines(t *testing.T) {
	f := newFF(t)
	f.up.AddSubmodule("sub")
	f.push()
	f.co.Git("reset", "-q", "--hard", "origin/main")
	f.co.Git("-c", "protocol.file.allow=always", "submodule", "--quiet", "update", "--init")
	sub := gittest.OpenRepo(t, filepath.Join(f.up.Root(), "sub"))
	sub.Write("s.txt", "moved\n")
	sub.Commit("move the submodule")
	f.land(func(*gittest.Repo) {})
	f.declined(ffSubmodule, "sub")
}

// TestAnOperationInProgressDeclines: a merge, a rebase, a cherry-pick, a
// revert and a bisect in progress, unmerged index entries and a held
// index.lock each decline as in-progress.
func TestAnOperationInProgressDeclines(t *testing.T) {
	// side makes a local branch whose keep.txt conflicts with main's next
	// local commit.
	conflicting := func(f *ffFix) {
		f.co.Git("checkout", "-q", "-b", "side")
		ffWrite(f.t, f.co, "keep.txt", "side\n")
		f.co.Commit("side")
		f.co.Git("checkout", "-q", "main")
		ffWrite(f.t, f.co, "keep.txt", "main\n")
		f.co.Commit("local")
	}
	cases := []struct {
		name, says string
		make       func(f *ffFix)
	}{
		{"a merge", "merge", func(f *ffFix) {
			f.co.Git("checkout", "-q", "-b", "side")
			ffWrite(f.t, f.co, "side.txt", "s\n")
			f.co.Commit("side")
			f.co.Git("checkout", "-q", "main")
			f.co.Git("merge", "-q", "--no-ff", "--no-commit", "side")
		}},
		{"a rebase", "rebase", func(f *ffFix) {
			f.co.Git("commit", "-q", "--allow-empty", "-m", "local")
			ffMay(f.t, f.co, "rebase", "--exec", "false", "HEAD~1")
		}},
		{"a cherry-pick", "cherry-pick", func(f *ffFix) {
			conflicting(f)
			ffMay(f.t, f.co, "cherry-pick", "side")
		}},
		{"a revert", "revert", func(f *ffFix) {
			ffWrite(f.t, f.co, "keep.txt", "r1\n")
			f.co.Commit("r1")
			ffWrite(f.t, f.co, "keep.txt", "r2\n")
			f.co.Commit("r2")
			ffMay(f.t, f.co, "revert", "--no-edit", "HEAD~1")
		}},
		{"a bisect", "bisect", func(f *ffFix) { f.co.Git("bisect", "start") }},
		{"unmerged entries", "unmerged", func(f *ffFix) {
			conflicting(f)
			ffMay(f.t, f.co, "cherry-pick", "side")
			for _, n := range []string{"CHERRY_PICK_HEAD", "MERGE_MSG", "AUTO_MERGE", "sequencer"} {
				if err := os.RemoveAll(filepath.Join(f.co.Root(), ".git", n)); err != nil {
					f.t.Fatal(err)
				}
			}
		}},
		{"a held index.lock", "locked", func(f *ffFix) {
			if err := os.WriteFile(filepath.Join(f.co.Root(), ".git", "index.lock"), nil, 0o644); err != nil {
				f.t.Fatal(err)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFF(t)
			f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
			c.make(f)
			res := f.declined(ffInProgress, "")
			if !strings.Contains(res.Sentence, c.says) {
				t.Fatalf("the sentence says %q: %+v", c.says, res)
			}
		})
	}
}

// TestACheckoutOffTheDefaultBranchDeclines: HEAD detached, HEAD on another
// branch (main's own ref left where it was), and a main holding a commit
// origin does not while origin is ahead each decline.
func TestACheckoutOffTheDefaultBranchDeclines(t *testing.T) {
	t.Run("detached", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("checkout", "-q", "--detach")
		f.declined(ffDetached, "")
	})
	t.Run("another branch", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("checkout", "-q", "-b", "topic")
		res := f.declined(ffOtherBranch, "")
		if !strings.Contains(res.Sentence, "topic") {
			t.Fatalf("the sentence names the branch: %+v", res)
		}
	})
	t.Run("diverged", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("commit", "-q", "--allow-empty", "-m", "local")
		f.declined(ffDiverged, "")
	})
}

// TestARangePastTheBoundDeclines: a range of more paths than the bound, and
// one whose listing is past the bound's bytes with fewer paths, decline as
// too-large.
func TestARangePastTheBoundDeclines(t *testing.T) {
	for _, c := range []struct {
		name  string
		paths int
		width int
	}{
		{"past the paths", ffMaxRangePaths + 1, 8},
		{"past the bytes", ffMaxRangePaths - 1000, 220},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFF(t)
			files := map[string]string{}
			for i := range c.paths {
				name := fmt.Sprintf("big/%0*d", c.width, i)
				files[name] = "x"
			}
			ffImport(t, f.up, []map[string]string{files})
			f.push()
			f.declined(ffTooLarge, "")
		})
	}
}

// TestNothingToDo: a checkout level with the tip, ahead of it, or behind a tip
// it does not hold yet has nothing to do and says nothing.
func TestNothingToDo(t *testing.T) {
	t.Run("level", func(t *testing.T) {
		newFF(t).nothing()
	})
	t.Run("ahead", func(t *testing.T) {
		f := newFF(t)
		f.co.Git("commit", "-q", "--allow-empty", "-m", "local")
		f.nothing()
	})
	t.Run("a tip the repository does not hold", func(t *testing.T) {
		f := newFF(t)
		f.up.Write("f.txt", "b\n")
		f.up.Commit("not fetched")
		f.up.Git("push", "-q", "origin", "main")
		f.tip = f.up.Git("rev-parse", "HEAD")
		f.nothing()
	})
}

// TestALaneInProgressDeclines: any lane in progress declines, naming its run.
func TestALaneInProgressDeclines(t *testing.T) {
	f := newFF(t)
	f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
	before := ffSnapshot(t, f.co, true)
	res := f.ff([]string{"run-2611270000000001", "run-2611270000000002"}, nil)
	f.wantDeclined(res, ffLaneInProgress, "")
	if !strings.Contains(res.Sentence, "run-2611270000000001") || res.Commits != 1 {
		t.Fatalf("the sentence names the run and the count behind is kept: %+v", res)
	}
	ffSame(t, before, ffSnapshot(t, f.co, true))
}

// TestAChangeBetweenTheReadingAndTheActIsGitsToRefuse: a file made dirty, an
// ignored file made at a path the range adds, and a commit made between the
// reading and the act each end declined as git-refused with nothing changed.
func TestAChangeBetweenTheReadingAndTheActIsGitsToRefuse(t *testing.T) {
	t.Run("a file made dirty", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.raced(func() { ffWrite(t, f.co, "f.txt", "mine\n") })
	})
	t.Run("an ignored file made at an added path", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("new.log", "n\n") })
		f.raced(func() { ffWrite(t, f.co, "new.log", "mine\n") })
	})
	t.Run("a commit made", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.raced(func() { f.co.Git("commit", "-q", "--allow-empty", "-m", "made in the gap") })
	})
	t.Run("a branch switched to", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		var before map[string]string
		res := f.ff(nil, func() error {
			f.co.Git("checkout", "-q", "-b", "topic")
			before = ffSnapshot(t, f.co, true)
			return nil
		})
		f.wantDeclined(res, ffOtherBranch, "")
		ffSame(t, before, ffSnapshot(t, f.co, true))
	})
	t.Run("a refusal of the comparison before", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		before := ffSnapshot(t, f.co, true)
		_, err := fastForwardCheckout(f.co.Root(), "main", f.tip, nil, func() error { return fmt.Errorf("a held setting changed") })
		if err == nil || !strings.Contains(err.Error(), "a held setting changed") {
			t.Fatalf("the comparison's refusal is the call's: %v", err)
		}
		ffSame(t, before, ffSnapshot(t, f.co, true))
	})
}

// TestTheTipIsOriginsAnswer: a tracking ref moved by hand to a commit that
// descends from HEAD and that origin does not hold is never what the
// checkout goes to.
func TestTheTipIsOriginsAnswer(t *testing.T) {
	handMade := func(f *ffFix) string {
		tree := f.co.Git("rev-parse", "HEAD^{tree}")
		c := f.co.Git("commit-tree", tree, "-p", "HEAD", "-m", "made by hand")
		f.co.Git("update-ref", "refs/remotes/origin/main", c)
		return c
	}
	t.Run("level with origin", func(t *testing.T) {
		f := newFF(t)
		handMade(f)
		f.nothing()
	})
	t.Run("behind origin", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		hand := handMade(f)
		f.moved(1)
		if head := f.co.Git("rev-parse", "HEAD"); head == hand {
			t.Fatal("the checkout went to the hand-made commit")
		}
	})
}

// TestTheMergeTakesNoneOfThePersonsMergeSettings: with merge.autoStash set,
// and with branch.main.mergeOptions holding --autostash or --no-ff, a dirty
// path in the way leaves the stash list empty and the checkout as it was; a
// clean one is fast-forwarded with no merge commit. Watched failing with the
// row's --no-autostash and its emptied mergeOptions taken out.
func TestTheMergeTakesNoneOfThePersonsMergeSettings(t *testing.T) {
	settings := [][2]string{
		{"merge.autoStash", "true"},
		{"branch.main.mergeOptions", "--autostash"},
		{"branch.main.mergeOptions", "--no-ff"},
	}
	for _, s := range settings {
		t.Run(s[0]+"="+s[1], func(t *testing.T) {
			f := newFF(t)
			f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
			f.co.Git("config", s[0], s[1])
			f.raced(func() { ffWrite(t, f.co, "f.txt", "mine\n") })
			if got := f.co.Git("stash", "list"); got != "" {
				t.Fatalf("nothing is stashed: %q", got)
			}
			f.co.Git("checkout", "--", "f.txt")
			f.moved(1)
		})
	}
}

// TestTheMergeRunsNoHook: a post-merge and a reference-transaction hook in the
// checkout's hooks directory are not run by a fast-forward that moves.
// Watched failing with the row's core.hooksPath taken out.
func TestTheMergeRunsNoHook(t *testing.T) {
	f := newFF(t)
	f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
	marker := filepath.Join(t.TempDir(), "ran")
	hooks := filepath.Join(f.co.Root(), ".git", "hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"post-merge", "reference-transaction"} {
		script := "#!/bin/sh\necho " + h + " >> '" + marker + "'\n"
		if err := os.WriteFile(filepath.Join(hooks, h), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f.moved(1)
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("a hook ran: %s", ffRead(t, marker))
	}
}

// TestTheInputsAreRefusedBeforeAnyCommand: a tip that is not a full object
// name the repository holds as a commit is refused, and a default branch name
// that begins with "-" is refused before any command is built.
func TestTheInputsAreRefusedBeforeAnyCommand(t *testing.T) {
	f := newFF(t)
	blob := f.co.Git("rev-parse", "HEAD:f.txt")
	for _, tip := range []string{"", "HEAD", "main", f.tip[:12], strings.ToUpper(f.tip), f.tip + strings.Repeat("0", 24), blob} {
		before := ffSnapshot(t, f.co, true)
		if res, err := fastForwardCheckout(f.co.Root(), "main", tip, nil, nil); err == nil {
			t.Errorf("the tip %q is refused: %+v", tip, res)
		}
		ffSame(t, before, ffSnapshot(t, f.co, true))
	}
	missing := filepath.Join(t.TempDir(), "no-repository")
	for _, name := range []string{"-x", "--upload-pack=x", "", "a=b", "a b", "a..b"} {
		_, err := fastForwardCheckout(missing, name, f.tip, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "default branch name") {
			t.Errorf("the default branch %q is refused by name, before any command: %v", name, err)
		}
	}
}

// ffForbidden are the words no command line of the file may hold.
var ffForbidden = []string{"reset", "checkout", "restore", "stash", "clean", "rebase", "pull", "update-ref",
	"branch", "read-tree", "--force", "-f", "--autostash"}

// TestTheTableHoldsNoCommandThatDiscardsWork: no row of ffCommands holds a
// word that resets, checks out, restores, stashes, cleans, rebases, pulls or
// writes a ref, or forces; the merge row is fast-forward only, overwrites no
// ignored file, stashes nothing and runs no hook.
func TestTheTableHoldsNoCommandThatDiscardsWork(t *testing.T) {
	for c, row := range ffCommands {
		for _, w := range row {
			if slices.Contains(ffForbidden, w) || strings.HasPrefix(w, "--force") {
				t.Errorf("row %d holds %q: %q", c, w, row)
			}
		}
	}
	for _, argv := range [][]string{ffMergeArgv("main", strings.Repeat("a", 40), false), ffStatusArgv([]string{"lfs"})} {
		for _, w := range argv {
			if slices.Contains(ffForbidden, w) {
				t.Errorf("%q holds %q", argv, w)
			}
		}
	}
	merge := ffMergeArgv("main", strings.Repeat("a", 40), false)
	for _, w := range []string{"--ff-only", "--no-overwrite-ignore", "--no-autostash", "core.hooksPath=" + os.DevNull,
		"merge.autoStash=false", "submodule.recurse=false", "branch.main.mergeOptions="} {
		if !slices.Contains(merge, w) {
			t.Errorf("the merge carries %q: %q", w, merge)
		}
	}
	if merge[len(merge)-1] != strings.Repeat("a", 40) || slices.Contains(merge, ffBranchSlot) {
		t.Errorf("the merge names the object last and fills its branch: %q", merge)
	}
}

// ffBuilders are the functions that build a command line from ffCommands, and
// ffGitutilPlain the gitutil functions the file calls that run no git.
var (
	ffBuilders     = []string{"ffArgv", "ffMergeArgv", "ffStatusArgv"}
	ffGitutilPlain = []string{"ScrubURLCredentials", "ParseStatus", "ExitCode"}
)

// TestEveryGitCommandInTheFileIsBuiltFromTheTable: every call checkoutff.go
// makes of gitutil that runs git passes a command line one of the table's
// builders made, and the file starts no program of its own. Watched failing
// with a status read whose arguments were written in place.
func TestEveryGitCommandInTheFileIsBuiltFromTheTable(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "checkoutff.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range file.Imports {
		if p := strings.Trim(imp.Path.Value, `"`); p == "os/exec" || p == "syscall" {
			t.Errorf("checkoutff.go imports %s: it starts no program of its own", p)
		}
	}
	runs := 0
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "gitutil" || slices.Contains(ffGitutilPlain, sel.Sel.Name) {
			return true
		}
		runs++
		at := fset.Position(call.Pos())
		last, ok := call.Args[len(call.Args)-1].(*ast.CallExpr)
		if !ok || !call.Ellipsis.IsValid() {
			t.Errorf("%s: gitutil.%s is not given a command line from the table", at, sel.Sel.Name)
			return true
		}
		if id, ok := last.Fun.(*ast.Ident); !ok || !slices.Contains(ffBuilders, id.Name) {
			t.Errorf("%s: gitutil.%s is given a command line no table builder made", at, sel.Sel.Name)
		}
		return true
	})
	if runs < 8 {
		t.Fatalf("the walk saw %d calls that run git; the file makes more", runs)
	}
}

// ffFiltered lands a .gitattributes giving name to the paths pattern selects
// and fast-forwards the checkout over it, before the checkout names the
// filter.
func ffFiltered(f *ffFix, pattern, name string) {
	f.t.Helper()
	f.land(func(up *gittest.Repo) { up.Write(".gitattributes", pattern+" filter="+name+"\n") })
	f.moved(1)
}

// TestAMergeThatStopsPartWayIsAnError: a merge git ends after it has
// written part of the range, by its own exit or by a signal, is an error
// that names what it wrote (and the lock it left), never a declined result.
// Watched failing: both were declined as git-refused.
func TestAMergeThatStopsPartWayIsAnError(t *testing.T) {
	for _, c := range []struct {
		name, smudge string
		lock         bool
	}{
		{"by its own exit", "false", false},
		{"by a signal", "kill -9 $PPID", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFF(t)
			ffFiltered(f, "*.bin", "boom")
			f.co.Git("config", "filter.boom.smudge", c.smudge)
			f.co.Git("config", "filter.boom.required", "true")
			f.land(func(up *gittest.Repo) {
				up.Write("a.txt", "a\n")
				up.Write("z.bin", "z\n")
			})
			j, err := judgeCheckoutFF(f.co.Root(), "main", f.tip, nil)
			if err != nil || !j.move {
				t.Fatalf("the judgement finds nothing in the way: %+v %v", j, err)
			}
			res, err := actCheckoutFF(j, nil)
			var stopped *ffStoppedError
			if !errors.As(err, &stopped) {
				t.Fatalf("a merge stopped part-way is an error of its own: %+v %v", res, err)
			}
			if !slices.Contains(stopped.Paths, "a.txt") || stopped.Lock != c.lock || res.Outcome != ffNothing {
				t.Fatalf("the error names what git wrote and whether the lock stands: %+v %+v", stopped, res)
			}
		})
	}
}

// TestTheJudgeStartsNoContentFilter: a clean filter the checkout's
// configuration names does not run while the judge reads a file whose stat
// no longer matches the index. Watched failing with the status read's
// filter blanks taken out.
func TestTheJudgeStartsNoContentFilter(t *testing.T) {
	f := newFF(t)
	ffFiltered(f, "keep.txt", "x")
	marker := filepath.Join(t.TempDir(), "ran")
	script := filepath.Join(t.TempDir(), "clean.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho ran >> '"+marker+"'\ncat\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.co.Git("config", "filter.x.clean", script)
	path := filepath.Join(f.co.Root(), "keep.txt")
	b := ffRead(t, path)
	if err := os.WriteFile(path, []byte(b), 0o644); err != nil {
		t.Fatal(err)
	}
	f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
	j, err := judgeCheckoutFF(f.co.Root(), "main", f.tip, nil)
	if err != nil || !j.move {
		t.Fatalf("the judgement finds nothing in the way: %+v %v", j, err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("the judge ran the repository's clean filter: %s", ffRead(t, marker))
	}
}

// TestARefusalOfTheHoldIsNeverTooLarge: a read the drive's check refuses, with
// a reason that carries a capped read's words, is the judge's error, not a
// range or a listing past the bound. Watched failing: it was declined as
// too-large.
func TestARefusalOfTheHoldIsNeverTooLarge(t *testing.T) {
	f := newFF(t)
	f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
	clear, err := gitutil.SetBeforeHookedGit(func(args []string) error {
		return errors.New("a held setting changed: git config: output exceeded the 64-byte cap")
	})
	if err != nil {
		t.Fatal(err)
	}
	defer clear()
	before := ffSnapshot(t, f.co, true)
	res, err := fastForwardCheckout(f.co.Root(), "main", f.tip, nil, nil)
	var nr *gitutil.NotRunError
	if !errors.As(err, &nr) || res.Kind == ffTooLarge {
		t.Fatalf("the check's refusal is the call's error: %+v %v", res, err)
	}
	ffSame(t, before, ffSnapshot(t, f.co, true))
}

// TestAHeadMovedInTheGapIsTakenAsItStands: a checkout moved along the range
// between the reading and the act is fast-forwarded from where it now stands,
// with the count from there; one moved to the tip and past it has nothing to
// do. Watched failing with HEAD not read again: the first reported the old
// start and count, the second was an error.
func TestAHeadMovedInTheGapIsTakenAsItStands(t *testing.T) {
	t.Run("along the range", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		mid := f.tip
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "c\n") })
		res := f.ff(nil, func() error { f.co.Git("merge", "-q", "--ff-only", mid); return nil })
		if res.Outcome != ffMoved || res.From != mid || res.To != f.tip || res.Commits != 1 {
			t.Fatalf("the fast-forward starts where HEAD now stands: %+v", res)
		}
	})
	t.Run("to the tip and past it", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		res := f.ff(nil, func() error {
			f.co.Git("merge", "-q", "--ff-only", f.tip)
			f.co.Git("commit", "-q", "--allow-empty", "-m", "the person's own")
			return nil
		})
		if res.Outcome != ffNothing {
			t.Fatalf("a checkout past the tip has nothing to do: %+v", res)
		}
	})
}

// TestAFastForwardDeclinesAMergeSettingItDoesNotReadExactly: a word in the
// default branch's mergeOptions that starts --verify or --no-verify and is not
// one of the two whole words the judge reads declines the fast-forward as
// merge-options, with nothing changed, since git would take a shortened
// spelling as the setting it shortens.
func TestAFastForwardDeclinesAMergeSettingItDoesNotReadExactly(t *testing.T) {
	for _, opts := range []string{
		"--ff-only --verify-sig",
		"--verify-signatures --no-verify-sig",
		"'--verify-s'",
	} {
		t.Run(opts, func(t *testing.T) {
			f := newFF(t)
			f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
			f.co.Git("config", "branch.main.mergeOptions", opts)
			res := f.declined(ffMergeOptions, "")
			if strings.Contains(res.Sentence, "verify-s") {
				t.Fatalf("the sentence does not repeat the setting's words: %+v", res)
			}
		})
	}
}

// TestAFastForwardKeepsTheSignatureCheckWheneverTheMergeOptionsNameIt: with
// the whole word --verify-signatures anywhere in the default branch's
// mergeOptions, the merge carries the check, whatever words follow it, so an
// unsigned tip is declined by git with nothing changed; a later
// --no-verify-signatures does not take it back, since git may read that word
// as a path or as another option's argument. A value holding white space
// other than a space or a tab, which the two readers split differently, is
// declined as merge-options with nothing changed.
func TestAFastForwardKeepsTheSignatureCheckWheneverTheMergeOptionsNameIt(t *testing.T) {
	for _, c := range []struct {
		name, opts string
		kind       ffKind
	}{
		{"after the paths' marker", "--verify-signatures -- --no-verify-signatures", ffGitRefused},
		{"as a message", "--verify-signatures -m --no-verify-signatures", ffGitRefused},
		{"as a strategy option", "--verify-signatures -X --no-verify-signatures", ffGitRefused},
		{"as a branch name", "--verify-signatures --into-name --no-verify-signatures", ffGitRefused},
		{"taken back as a word of its own", "--verify-signatures --no-verify-signatures", ffGitRefused},
		{"parted by a tab", "--ff-only\t--verify-signatures", ffGitRefused},
		{"parted by a vertical tab", "--verify-signatures -mx\v--no-verify-signatures", ffMergeOptions},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFF(t)
			f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
			f.co.Git("config", "branch.main.mergeOptions", c.opts)
			if got := f.co.Git("config", "--get", "branch.main.mergeOptions"); got != c.opts {
				t.Fatalf("the key reads back as written: %q", got)
			}
			res := f.declined(c.kind, "")
			if c.kind == ffGitRefused && !strings.Contains(res.Sentence, "signature") {
				t.Fatalf("git's own words say why: %+v", res)
			}
			if c.kind == ffMergeOptions && strings.Contains(res.Sentence, "verify-s") {
				t.Fatalf("the sentence does not repeat the setting's words: %+v", res)
			}
		})
	}
}

// TestAFastForwardDeclinesAReplaceBaseWithNoTrailingSlash: with
// GIT_REPLACE_REF_BASE naming a base that does not end in a slash, which git
// takes as a plain prefix of the ref's name, a ref written as the base and the
// tip's name declines the fast-forward as replaced-objects, with every byte of
// the checkout as it was.
func TestAFastForwardDeclinesAReplaceBaseWithNoTrailingSlash(t *testing.T) {
	f := newFF(t)
	f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
	other := ffSide(f, map[string]string{"f.txt": "b\n", "g.txt": "other\n"})
	f.co.Git("update-ref", "refs/x"+f.tip, other)
	t.Setenv("GIT_REPLACE_REF_BASE", "refs/x")
	ffStoodIn(f, "g.txt", "(absent)")
}

// TestAFastForwardDeclinesAMergeSettingItCannotSplitExactly: a quote or a
// backslash anywhere in the default branch's mergeOptions declines the
// fast-forward as merge-options, with nothing changed, since git splits the
// key as a shell would and the judge reads only a value it can split exactly.
func TestAFastForwardDeclinesAMergeSettingItCannotSplitExactly(t *testing.T) {
	for name, opts := range map[string]string{
		"a single quote": `--ver'ify-signatures'`,
		"a double quote": `--ver"ify-signatures"`,
		"a backslash":    `--ve\rify-signatures`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFF(t)
			f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
			f.co.Git("config", "branch.main.mergeOptions", opts)
			if got := f.co.Git("config", "--get", "branch.main.mergeOptions"); got != opts {
				t.Fatalf("the key reads back as written: %q", got)
			}
			res := f.declined(ffMergeOptions, "")
			if strings.Contains(res.Sentence, "ify-signatures") {
				t.Fatalf("the sentence does not repeat the setting's words: %+v", res)
			}
		})
	}
}
