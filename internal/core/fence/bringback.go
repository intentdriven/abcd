package fence

// What a launch left is bringing hostile input back: it could write anything in
// its git directory. So no git outside the fence reads that directory
// (dcn-2612160516257338). A fixed script of abcd's runs inside the fence and
// writes the lane's commits to one bundle, and everything after works on abcd's
// own copy of that one file (spc-2610161751056096 "Bringing a launch's commits
// back").

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	bundleName = "lane.bundle"
	// bundleBound is the largest bundle abcd copies.
	bundleBound = 1 << 30
	// unpackBound is the most a bundle's objects may unpack to. A lane's bundle
	// holds its own commits and what a merge of the default branch brought it,
	// which this is far past in a large ordinary repository. A pack of one
	// repeated byte was measured to be taken in at a third of a GiB a second,
	// so a fetch of this much ends well inside hostGitLimit.
	unpackBound = 16 << 30
	// bundleLimit is how long the fenced command may run.
	bundleLimit = 10 * time.Minute

	// The script's own answers, apart from git's.
	exitHeadOff  = 10
	exitNoCommit = 11
)

// bundleScript is the fenced command. Its arguments are git, the launch's git
// directory, the worktree's name, the branch, the recorded commit and the
// folder it writes to.
const bundleScript = `git=$1 dir=$2 name=$3 branch=$4 recorded=$5 out=$6
g() { "$git" -c core.hooksPath=/dev/null -c core.fsmonitor=false -c gc.auto=0 -c maintenance.auto=false "$@"; }
head=$(g --git-dir="$dir/worktrees/$name" symbolic-ref -q HEAD) || { [ $? -eq 1 ] && exit 10; exit 1; }
[ "$head" = "refs/heads/$branch" ] || exit 10
new=$(g --git-dir="$dir" rev-list --count "$recorded..refs/heads/$branch") || exit 1
[ "$new" != 0 ] || exit 11
g --git-dir="$dir" bundle create -q "$out/lane.bundle" "refs/heads/$branch" "^$recorded" || exit 1
`

// errHeadOff is the refusal of a lane whose HEAD left the lane's branch.
var errHeadOff = errors.New("the lane's HEAD is not on its branch")

// notBroughtBack is why a launch's commits are still in its folder. It is the
// launch's failure: the branch stays where it was.
type notBroughtBack struct {
	branch, folder string
	err            error
}

func (e *notBroughtBack) Error() string {
	on := "a branch that cannot be told"
	if e.branch != "" {
		on = strconv.Quote(e.branch)
	}
	return fmt.Sprintf("fence: the commits on %s were not brought back, and %s is kept: %s",
		on, e.folder, termsafe.Sanitize(e.err.Error()))
}

func (e *notBroughtBack) Unwrap() error { return e.err }

// madeSafe is err with no byte in its text that a terminal obeys: an error of
// removing a folder, or of git, may name a file the launch chose.
type madeSafe struct{ err error }

func (e madeSafe) Error() string { return termsafe.Sanitize(e.err.Error()) }

func (e madeSafe) Unwrap() error { return e.err }

// locked adds to the refusal of a git that writes under lock what to do where
// the lock is there. A git that was ended leaves it, and a lock says nothing of
// who holds it, so abcd leaves it too.
func locked(err error, lock string) error {
	if _, serr := os.Lstat(lock); serr != nil {
		return err
	}
	return fmt.Errorf("%w; %s is there, which a git that was ended may have left: where no git is still at work in this repository, remove that file and call again", err, lock)
}

// broughtBack is what bringing back did. Tip is the commit the branch was moved
// to, and "" where the launch made none.
type broughtBack struct{ Branch, Tip string }

// newBringer is a bringer for this machine, with git at its admitted path.
func newBringer(home, git string, f Fence) bringer {
	return bringer{Home: home, Git: git, Fence: f, machine: machine{os: runtime.GOOS, arch: runtime.GOARCH},
		bound: bundleBound, unpack: unpackBound, limit: bundleLimit}
}

// bringer brings one launch's commits back. No launch uses it yet; step 11 of
// spc-2610161751056096 calls it once the launch's processes have been ended.
type bringer struct {
	// Home is the person's home directory.
	Home string
	// Git is git's admitted path, and Fence what starts the script.
	Git   string
	Fence Fence

	// machine is the system the policy is derived for, bound the largest
	// bundle, unpack the most its objects may come to and limit the fenced
	// command's deadline.
	machine machine
	bound   int64
	unpack  int64
	limit   time.Duration

	// Only a test sets these. at is called at each point of the way, and an
	// error from it stops there and leaves everything as a death would. noLook
	// leaves out the look at what the bundle holds, and noFirstCheck the
	// object checks of the fetch into the holding repository.
	at                   func(point string) error
	noLook, noFirstCheck bool
}

// bringBack brings back the commits of the launch whose folder is folder, moves
// the lane's branch to them and removes the folder. It takes up wherever an
// earlier call died, and does nothing where the folder is gone. A worktree
// whose folder is gone does not keep the commits from coming back. An error
// keeps the folder for a later call. A refusal leaves the branch where it was.
func (b bringer) bringBack(ctx context.Context, folder string) (broughtBack, error) {
	rel := under(abcdhome.Path(b.Home), folder)
	if len(rel) != 5 || rel[0] != fences || !rootCommit(rel[1]) || rel[3] != "git" {
		return broughtBack{}, fmt.Errorf("fence: %s is not a launch's folder of a run", folder)
	}
	root, err := fsutil.OpenRealDirIn(abcdhome.Path(b.Home), strings.Join(rel, "/"))
	if errors.Is(err, fsutil.ErrNotRealDir) {
		if _, serr := os.Lstat(folder); errors.Is(serr, fs.ErrNotExist) {
			return broughtBack{}, nil
		}
	}
	if err != nil {
		return broughtBack{}, fmt.Errorf("fence: %w", err)
	}
	root.Close()
	s, err := readState(folder)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// The state is written before the worktree names the folder and removed
		// after everything else, so nothing depends on a folder without one.
		if err := removeAll(folder); err != nil {
			return broughtBack{}, madeSafe{fmt.Errorf("fence: %w", err)}
		}
		return broughtBack{}, nil
	case err != nil:
		return broughtBack{}, &notBroughtBack{"", folder, err}
	}
	if err := b.take(ctx, folder, &s); err != nil {
		if s.Stage == stageMoved || s.Stage == stageRemoving {
			return broughtBack{Branch: s.Branch, Tip: s.Tip}, madeSafe{fmt.Errorf("fence: %q is as the launch left it, and %s is not yet finished with: %w",
				s.Branch, folder, err)}
		}
		return broughtBack{Branch: s.Branch}, &notBroughtBack{s.Branch, folder, err}
	}
	return broughtBack{Branch: s.Branch, Tip: s.Tip}, nil
}

// take does what is left to do for folder, from the stage s records.
func (b bringer) take(ctx context.Context, folder string, s *laneState) error {
	if s.Stage == stageRemoving {
		return b.remove(folder)
	}
	// From here no git outside the fence goes through the launch's folder.
	if err := b.putBack(folder, *s); err != nil {
		return err
	}
	if err := reached(b.at, "back"); err != nil {
		return err
	}
	common := filepath.Join(s.Main, gitName)
	ref := "refs/heads/" + s.Branch
	branch := func() (string, error) {
		return hostGit(ctx, s.Main, "", "--git-dir="+common, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	}
	if s.Stage == stageMoving {
		at, err := branch()
		if err != nil {
			return err
		}
		// The branch has the commit where it is at it, or has gone on from it.
		beyond, err := hostGit(ctx, s.Main, "", "--git-dir="+common, "rev-list", "--count", s.Tip, "^"+at)
		if at == s.Tip || err == nil && beyond == "0" {
			s.Stage = stageMoved
		} else {
			s.Stage, s.Tip = stageMade, ""
		}
	}

	if s.Stage == stageMade {
		made, err := b.writeBundle(ctx, folder, *s)
		if err != nil {
			return err
		}
		if !made {
			return b.finish(folder, s)
		}
		tip, err := b.takeIn(ctx, folder, *s)
		if err != nil {
			return err
		}
		s.Stage, s.Tip = stageMoving, tip
		if err := writeState(folder, *s); err != nil {
			return err
		}
		if err := reached(b.at, "moving"); err != nil {
			return err
		}
		if _, err := hostGit(ctx, s.Main, "", "--git-dir="+common, "update-ref", "--no-deref",
			"-m", "abcd: bring back the lane's commits", ref, tip, s.Recorded); err != nil {
			if at, rerr := branch(); rerr == nil && at != s.Recorded {
				return fmt.Errorf("%w; the launch's objects are in the main checkout's store, where no ref names them, until `git gc` clears them",
					movedBranch(s.Recorded, at))
			}
			return locked(err, filepath.Join(common, filepath.FromSlash(ref)+".lock"))
		}
		if err := reached(b.at, "ref moved"); err != nil {
			return err
		}
		s.Stage = stageMoved
		if err := writeState(folder, *s); err != nil {
			return err
		}
		if err := reached(b.at, "moved"); err != nil {
			return err
		}
	}

	// The lane's index is still the one from before the launch. A branch that
	// has gone on since was worked on in the lane, and the index is that work's.
	at, err := hostGit(ctx, s.Main, "", "--git-dir="+common, "for-each-ref", "--format=%(objectname)", ref)
	if err != nil {
		return err
	}
	if at == s.Tip {
		if err := b.readIndex(ctx, *s); err != nil {
			return err
		}
	}
	if err := reached(b.at, "indexed"); err != nil {
		return err
	}
	return b.finish(folder, s)
}

func movedBranch(recorded, at string) error {
	return fmt.Errorf("the branch moved from %s to %s while the launch ran", recorded, at)
}

// readIndex reads the lane's index anew from the commit brought back. The
// working tree holds what the agent left, so no file there is written, and -i
// asks nothing of it. What git knew of a file the commits did not change is
// kept, its sparse mark included, and a path they added outside the sparse set
// is marked as left out.
func (b bringer) readIndex(ctx context.Context, s laneState) error {
	admin := filepath.Join(s.Main, gitName, "worktrees", s.Name)
	if _, err := os.Lstat(admin); errors.Is(err, fs.ErrNotExist) {
		// The worktree was pruned, its index with it.
		return nil
	}
	// git otherwise drops the mark of a file it finds in the folder it runs
	// in, which here is the main checkout.
	git := func(stdin string, args ...string) (string, error) {
		return hostGit(ctx, s.Main, stdin, append([]string{"-c", "sparse.expectFilesOutsideOfPatterns=true", "--git-dir=" + admin}, args...)...)
	}
	lock := filepath.Join(admin, "index.lock")
	if _, err := git("", "read-tree", "-i", "--reset", s.Tip); err != nil {
		return locked(err, lock)
	}
	sparse, err := laneIsSparse(ctx, s.Main, s.Name)
	if err != nil || !sparse {
		return err
	}
	added, err := git("", "diff-tree", "-r", "-z", "--name-only", "--no-renames", "--diff-filter=A", "--ignore-submodules=none", s.Recorded, s.Tip)
	if err != nil {
		return err
	}
	var absent []string
	for _, p := range strings.Split(added, "\x00") {
		if p == "" {
			continue
		}
		if _, err := os.Lstat(filepath.Join(s.Worktree, p)); errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			absent = append(absent, p)
		}
	}
	if len(absent) == 0 {
		return nil
	}
	held, err := git(strings.Join(absent, "\x00")+"\x00", "sparse-checkout", "check-rules", "-z")
	if err != nil {
		return err
	}
	inside := map[string]bool{}
	for _, p := range strings.Split(held, "\x00") {
		inside[p] = true
	}
	var out strings.Builder
	for _, p := range absent {
		// One inside the set was deleted by the agent, and reads as deleted.
		if !inside[p] {
			out.WriteString(p + "\x00")
		}
	}
	if out.Len() == 0 {
		return nil
	}
	if _, err := git(out.String(), "update-index", "--skip-worktree", "-z", "--stdin"); err != nil {
		return locked(err, lock)
	}
	return nil
}

// finish records that nothing is left but to remove folder, and removes it.
func (b bringer) finish(folder string, s *laneState) error {
	s.Stage = stageRemoving
	if err := writeState(folder, *s); err != nil {
		return err
	}
	if err := reached(b.at, "removing"); err != nil {
		return err
	}
	return b.remove(folder)
}

// remove removes folder, the state file last (remove.go).
func (b bringer) remove(folder string) error {
	if err := removeAll(filepath.Join(folder, gitName)); err != nil {
		return err
	}
	if err := reached(b.at, "removed git"); err != nil {
		return err
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == stateName {
			continue
		}
		if err := removeAll(filepath.Join(folder, e.Name())); err != nil {
			return err
		}
	}
	return removeAll(folder)
}

// putBack writes the worktree's .git file as it was before the launch. One that
// names another launch's folder, of this run or any other, is that launch's
// while its folder has a state, and is left.
func (b bringer) putBack(folder string, s laneState) error {
	// With no worktree there is no .git file for a git to go through.
	if _, err := os.Lstat(s.Worktree); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	file := filepath.Join(s.Worktree, gitName)
	now, err := fsutil.ReadGuarded(file, 1<<20)
	if err == nil {
		if string(now) == s.Pointer {
			return nil
		}
		at, _ := strings.CutPrefix(strings.TrimRight(string(now), "\r\n"), "gitdir: ")
		// <root>/<run>/git/<name>/...
		all := abcdhome.Path(b.Home, fences)
		if rel := under(all, at); len(rel) > 4 && rel[2] == "git" && string(now) != launchPointer(folder, s.Name) {
			other := filepath.Join(all, rel[0], rel[1], rel[2], rel[3])
			if _, err := os.Lstat(filepath.Join(other, stateName)); !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("the worktree now belongs to another launch, in %s", other)
			}
		}
	}
	return writePointer(s.Worktree, s.Pointer)
}

// capped keeps the first bytes of what is written to it.
type capped struct{ b []byte }

func (c *capped) Write(p []byte) (int, error) {
	c.b = append(c.b, p[:min(len(p), 4096-len(c.b))]...)
	return len(p), nil
}

// writeBundle runs the script in the fence, which may write out/ and nothing
// else of the folder, and answers whether the launch made a commit.
func (b bringer) writeBundle(ctx context.Context, folder string, s laneState) (bool, error) {
	out := filepath.Join(folder, "out")
	if err := os.RemoveAll(out); err != nil {
		return false, err
	}
	if err := os.Mkdir(out, abcdhome.DirMode); err != nil {
		return false, err
	}
	all := abcdhome.Path(b.Home, fences, temps)
	if err := os.MkdirAll(all, abcdhome.DirMode); err != nil {
		return false, err
	}
	id, err := randomName()
	if err != nil {
		return false, err
	}
	around := filepath.Join(all, id)
	temp := filepath.Join(around, "t")
	if err := os.Mkdir(around, abcdhome.DirMode); err != nil {
		return false, err
	}
	defer os.RemoveAll(around)
	if err := os.Mkdir(temp, abcdhome.DirMode); err != nil {
		return false, err
	}

	dir := filepath.Join(folder, gitName)
	policy, err := deriveOn(b.machine, Launch{Kind: BringBack, Home: b.Home, Folder: filepath.Dir(filepath.Dir(folder)), Temp: temp,
		Checkout: s.Checkout, MainCheckout: s.Main, GitDir: dir, BundleDir: out})
	if err != nil {
		return false, err
	}
	env := []string{
		"PATH=" + filepath.Dir(b.Git) + ":/usr/bin:/bin", "HOME=" + temp, "TMPDIR=" + temp, "LC_ALL=C",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_ATTR_NOSYSTEM=1",
		"GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0",
	}
	fenced, err := b.Fence.Wrap(policy, []string{"/bin/sh", "-c", bundleScript, "abcd-bring-back",
		b.Git, dir, s.Name, s.Branch, s.Recorded, out}, env)
	if err != nil {
		return false, err
	}
	if fenced.Cleanup != nil {
		defer func() { _ = fenced.Cleanup() }()
	}
	bounded, cancel := context.WithTimeout(ctx, b.limit)
	defer cancel()
	cmd := exec.CommandContext(bounded, fenced.Argv[0], fenced.Argv[1:]...)
	cmd.Env, cmd.Dir = fenced.Env, temp
	procgroup.Bound(cmd, time.Second)
	said := &capped{}
	err = procgroup.RunToEOF(bounded, cmd, io.Discard, said)
	var exit *exec.ExitError
	switch {
	case err == nil:
		return true, reached(b.at, "bundled")
	case bounded.Err() != nil:
		return false, fmt.Errorf("the fenced command did not end: %w", bounded.Err())
	case errors.As(err, &exit) && exit.ExitCode() == exitHeadOff:
		return false, errHeadOff
	case errors.As(err, &exit) && exit.ExitCode() == exitNoCommit:
		return false, nil
	}
	return false, fmt.Errorf("the fenced command failed: %w (%s)", err, strconv.Quote(strings.TrimSpace(string(said.b))))
}

// copyBundle copies the one file the fenced command was to write to a folder no
// launch may write, and answers with the copy's path. Everything is asked of
// the open file, and git reads none of it until it is copied.
func (b bringer) copyBundle(folder string) (string, error) {
	from, fi, err := fsutil.OpenRegular(filepath.Join(folder, "out", bundleName))
	if err != nil {
		return "", fmt.Errorf("the bundle is not a file abcd reads: %w", err)
	}
	defer from.Close()
	if uid, err := fsutil.InfoOwnerUID(fi); err != nil || int(uid) != os.Geteuid() || !oneName(fi) {
		return "", errors.New("the bundle is not this account's own file with one name")
	}
	tooBig := fmt.Errorf("the bundle is larger than %d bytes", b.bound)
	if fi.Size() > b.bound {
		return "", tooBig
	}
	if err := reached(b.at, "opened"); err != nil {
		return "", err
	}
	in := filepath.Join(folder, "in")
	if err := os.RemoveAll(in); err != nil {
		return "", err
	}
	if err := os.Mkdir(in, abcdhome.DirMode); err != nil {
		return "", err
	}
	path := filepath.Join(in, bundleName)
	to, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(to, io.LimitReader(from, b.bound+1))
	if cerr := to.Close(); err == nil {
		err = cerr
	}
	switch {
	case err != nil:
		return "", err
	case n > b.bound:
		return "", tooBig
	}
	return path, reached(b.at, "copied")
}

// takeIn copies the bundle, takes its one branch into a holding repository made
// for it, judges it there and fetches the commit into the main store, with the
// object checks on both times. It answers with the commit, which no ref of the
// main checkout names yet.
func (b bringer) takeIn(ctx context.Context, folder string, s laneState) (string, error) {
	// A call that died left these.
	stale, err := filepath.Glob(filepath.Join(folder, "hold-*"))
	if err != nil {
		return "", err
	}
	for _, p := range stale {
		if err := os.RemoveAll(p); err != nil {
			return "", err
		}
	}
	bundle, err := b.copyBundle(folder)
	if err != nil {
		return "", err
	}

	ref := "refs/heads/" + s.Branch
	head := ""
	if !b.noLook {
		// Before any fetch, which takes other things than a bundle.
		heads, err := hostGit(ctx, s.Main, "", "bundle", "list-heads", bundle)
		if err != nil {
			return "", fmt.Errorf("the file is no bundle: %w", err)
		}
		name := ""
		head, name, _ = strings.Cut(heads, " ")
		if name != ref {
			return "", fmt.Errorf("the bundle does not hold the lane's branch and no other ref: %q", heads)
		}
		bounded, cancel := context.WithTimeout(ctx, hostGitLimit)
		defer cancel()
		if err := boundUnpacked(bounded, bundle, s.Format, b.unpack); err != nil {
			return "", err
		}
	}

	common := filepath.Join(s.Main, gitName)
	hold, err := os.MkdirTemp(folder, "hold-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(hold)
	if _, err := hostGit(ctx, s.Main, "", "init", "--bare", "--quiet", "--template=", "--object-format="+s.Format, hold); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(hold, "objects", "info"), abcdhome.DirMode); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(hold, "objects", "info", "alternates"), []byte(filepath.Join(common, "objects")+"\n"), 0o600); err != nil {
		return "", err
	}
	if err := copyIfFile(filepath.Join(common, "shallow"), filepath.Join(hold, "shallow")); err != nil {
		return "", err
	}

	// What every fetch is run with: no hook, tag, submodule or maintenance,
	// and nothing written to FETCH_HEAD.
	fetch := func(dir string, checked bool, at []string, from, spec string) error {
		on := strconv.FormatBool(checked)
		args := append(at,
			"-c", "transfer.fsckObjects="+on, "-c", "fetch.fsckObjects="+on,
			"-c", "protocol.file.allow=always", "-c", "gc.auto=0", "-c", "maintenance.auto=false", "-c", "fetch.writeCommitGraph=false",
			"fetch", "--quiet", "--no-tags", "--no-recurse-submodules", "--no-write-fetch-head", "--no-auto-maintenance", from, spec)
		_, err := hostGit(ctx, dir, "", args...)
		return err
	}
	// The holding repository is bare, and git started in it looks no further.
	inHold := []string{"-c", "safe.bareRepository=all"}
	if err := fetch(hold, !b.noFirstCheck, inHold, bundle, ref+":refs/heads/lane"); err != nil {
		return "", fmt.Errorf("the bundle was not taken: %w", err)
	}
	if err := reached(b.at, "held"); err != nil {
		return "", err
	}
	holdGit := func(stdin string, args ...string) (string, error) {
		return hostGit(ctx, hold, stdin, append(inHold, args...)...)
	}
	tip, err := holdGit("", "rev-parse", "--verify", "--end-of-options", "refs/heads/lane^{commit}")
	if err != nil {
		return "", err
	}
	if !b.noLook && tip != head {
		return "", errors.New("the commit taken in is not the one the bundle names")
	}
	if err := newSubmodules(ctx, holdGit, s, tip); err != nil {
		return "", err
	}
	// Looked at before the main store is written, so that a branch moved
	// meanwhile leaves nothing there.
	at, err := hostGit(ctx, s.Main, "", "--git-dir="+common, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	if at != s.Recorded {
		return "", movedBranch(s.Recorded, at)
	}
	if err := fetch(s.Main, true, []string{"--git-dir=" + common}, hold, "refs/heads/lane"); err != nil {
		return "", fmt.Errorf("the commit was not taken into the main store: %w", err)
	}
	return tip, reached(b.at, "fetched")
}

// newSubmodules refuses a commit on which a path is a submodule entry that the
// recorded commit does not hold as one: git reads the repository at such a path
// in the working tree, which the agent could plant. It asks the tip and every
// commit the launch brought that the main store does not hold, since a checkout
// of an older commit reads that repository as one of the tip does.
func newSubmodules(ctx context.Context, holdGit func(string, ...string) (string, error), s laneState, tip string) error {
	brought, err := holdGit("", "rev-list", tip, "^"+s.Recorded)
	if err != nil {
		return err
	}
	have, err := hostGit(ctx, s.Main, brought+"\n", "cat-file", "--batch-check")
	if err != nil {
		return err
	}
	ask := tip + " " + s.Recorded + "\n"
	for _, line := range strings.Split(have, "\n") {
		if commit, missing := strings.CutSuffix(line, " missing"); missing && gitutil.IsFullSHA(commit) && commit != tip {
			ask += commit + " " + s.Recorded + "\n"
		}
	}
	// Each line has one commit held against the recorded one.
	out, err := holdGit(ask, "diff-tree", "--stdin", "-r", "-z", "--no-renames", "--no-commit-id", "--ignore-submodules=none")
	if err != nil {
		return err
	}
	fields := strings.Split(out, "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		mode := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		if len(mode) > 1 && mode[1] == "160000" && mode[0] != "160000" {
			return fmt.Errorf("the branch adds the submodule entry %q; such a change is made in a lane without a fence", fields[i+1])
		}
	}
	return nil
}
