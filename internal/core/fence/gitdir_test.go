package fence

// The git directory of a launch's own, over throwaway repositories under
// temporary folders. Nothing fences here: a command the launch point would
// fence runs as it is given, and a target the fence would refuse is refused by
// its file mode (step 11 puts the fence around both).

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

const laneBranch = "build/run-1-lane-1"

// asGiven starts each command as it was handed over.
type asGiven struct{ Fence }

func (asGiven) Wrap(_ Policy, argv, env []string) (Command, error) {
	return Command{Argv: argv, Env: env}, nil
}

// world is a person's home with one project and one lane's worktree in it.
type world struct {
	t                      *testing.T
	top, home, run         string
	mainDir, tree, gitPath string
	main, launch           *gittest.Repo
}

// newSeed is the repository the project is cloned from.
func newSeed(t *testing.T, format string) *gittest.Repo {
	t.Helper()
	seed := gittest.NewRepoFormat(t, format)
	seed.Write("a.txt", "one\n")
	seed.Write("dir/b.txt", "two\n")
	seed.Commit("first")
	seed.Write("a.txt", "one, again\n")
	seed.Commit("second")
	return seed
}

func newWorld(t *testing.T) *world { return newWorldFrom(t, newSeed(t, "")) }

func newWorldFrom(t *testing.T, seed *gittest.Repo, clone ...string) *world {
	t.Helper()
	gittest.Env(t)
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	w := &world{t: t, top: top, home: filepath.Join(top, "home"), gitPath: git}
	w.run = w.dir(abcdhome.Path(w.home), "fence", rootSHA, "run-1")
	w.mainDir = filepath.Join(w.home, "proj")
	from := seed.Root()
	if len(clone) > 0 {
		from = "file://" + from
	}
	seed.Git(append([]string{"clone", "-q", "--no-hardlinks"}, append(clone, from, w.mainDir)...)...)
	w.main = gittest.OpenRepo(t, w.mainDir)
	w.main.Git("config", "gc.auto", "0")
	w.main.Git("config", "maintenance.auto", "false")
	w.tree = abcdhome.Path(w.home, "worktrees", rootSHA, "run-1-lane-1")
	w.main.Git("worktree", "add", "-q", "-b", laneBranch, w.tree)
	w.launch = gittest.OpenRepo(t, w.tree)
	return w
}

func (w *world) dir(parts ...string) string {
	w.t.Helper()
	p := filepath.Join(parts...)
	if err := os.MkdirAll(p, 0o700); err != nil {
		w.t.Fatal(err)
	}
	return p
}

func (w *world) write(path, body string) {
	w.t.Helper()
	w.dir(filepath.Dir(path))
	_ = os.Remove(path)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) read(path string) string {
	w.t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		w.t.Fatal(err)
	}
	return string(body)
}

func (w *world) link(target, path string) {
	w.t.Helper()
	w.dir(filepath.Dir(path))
	if err := os.RemoveAll(path); err != nil {
		w.t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		w.t.Fatal(err)
	}
}

// refuse takes every permission from p until the test ends.
func (w *world) refuse(p string) {
	w.t.Helper()
	if os.Geteuid() == 0 {
		w.t.Skip("a file mode refuses nothing to root")
	}
	fi, err := os.Stat(p)
	if err != nil {
		w.t.Fatal(err)
	}
	if err := os.Chmod(p, 0); err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(func() { _ = os.Chmod(p, fi.Mode().Perm()) })
}

func (w *world) forLane() forLane {
	return forLane{RunFolder: w.run, Checkout: w.mainDir, MainCheckout: w.mainDir, Worktree: w.tree, Branch: laneBranch}
}

func (w *world) make() string {
	w.t.Helper()
	folder, err := makeGitDir(context.Background(), w.forLane())
	if err != nil {
		w.t.Fatal(err)
	}
	return folder
}

// commit is one commit of the agent's in the lane.
func (w *world) commit(name, body string) string {
	w.t.Helper()
	w.launch.Write(name, body)
	w.launch.Git("add", name)
	w.launch.Git("commit", "-q", "-m", name)
	return w.launch.Git("rev-parse", "HEAD")
}

func (w *world) bringer() bringer {
	b := newBringer(w.home, w.gitPath, asGiven{})
	b.machine, b.limit = mac, time.Minute
	return b
}

func (w *world) bring(b bringer, folder string) (broughtBack, error) {
	return b.bringBack(context.Background(), folder)
}

func (w *world) head() string { return w.main.Git("rev-parse", "refs/heads/"+laneBranch) }

// has says whether the main store holds object.
func has(r *gittest.Repo, object string) bool {
	cmd := exec.Command("git", "-C", r.Root(), "cat-file", "-e", object)
	cmd.Env = r.Env()
	return cmd.Run() == nil
}

// files is every file below the main git directory's store and refs, by path.
func (w *world) files() map[string]string {
	w.t.Helper()
	out := map[string]string{}
	common := filepath.Join(w.mainDir, ".git")
	for _, top := range []string{"objects", "refs", "packed-refs", "HEAD", "config"} {
		err := filepath.WalkDir(filepath.Join(common, top), func(p string, d fs.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil || d.IsDir() {
				return err
			}
			out[strings.TrimPrefix(p, common)] = w.read(p)
			return nil
		})
		if err != nil {
			w.t.Fatal(err)
		}
	}
	return out
}

func (w *world) unchanged(before map[string]string) {
	w.t.Helper()
	after := w.files()
	for name, body := range after {
		if was, ok := before[name]; !ok || was != body {
			w.t.Errorf("the main git directory's %s was written", name)
		}
	}
	for name := range before {
		if _, ok := after[name]; !ok {
			w.t.Errorf("the main git directory's %s is gone", name)
		}
	}
}

// clean asserts the lane is as a landing wants it: on its branch at want, with
// a sound store and nothing marked as changed but the files named.
func (w *world) clean(want string, left ...string) {
	w.t.Helper()
	if got := w.head(); got != want {
		w.t.Errorf("the branch is at %s, want %s", got, want)
	}
	w.main.Git("fsck", "--full")
	lane := gittest.OpenRepo(w.t, w.tree)
	if got := lane.Git("rev-parse", "--absolute-git-dir"); got != filepath.Join(w.mainDir, ".git", "worktrees", "run-1-lane-1") {
		w.t.Errorf("the worktree's git directory is %s", got)
	}
	var marked []string
	for _, line := range strings.Split(lane.Git("status", "--porcelain", "--untracked-files=all"), "\n") {
		if line != "" {
			marked = append(marked, strings.Fields(line)[1])
		}
	}
	slices.Sort(marked)
	slices.Sort(left)
	if !slices.Equal(marked, left) {
		w.t.Errorf("git marks %q as changed, want %q", marked, left)
	}
}

func gone(t *testing.T, p string) {
	t.Helper()
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Errorf("%s is still there (%v)", p, err)
	}
}

// TestAWritableMainStoreLetsAForgedObjectIntoACheckout is the old grant, shown
// failing: git takes an object by its name, so whoever may write the main
// objects/ writes what a later checkout writes.
func TestAWritableMainStoreLetsAForgedObjectIntoACheckout(t *testing.T) {
	w := newWorld(t)
	blob := w.main.Git("rev-parse", "HEAD:dir/b.txt")
	w.main.Write("forged.txt", "forged under another's name\n")
	forged := w.main.Git("hash-object", "-w", "forged.txt")
	object := func(id string) string { return filepath.Join(w.mainDir, ".git", "objects", id[:2], id[2:]) }
	w.write(object(blob), w.read(object(forged)))

	if err := os.Remove(filepath.Join(w.mainDir, "dir", "b.txt")); err != nil {
		t.Fatal(err)
	}
	w.main.Git("checkout", "--", "dir/b.txt")
	if got := w.read(filepath.Join(w.mainDir, "dir", "b.txt")); got != "forged under another's name\n" {
		t.Fatalf("the checkout wrote %q: the old grant is not shown to fail", got)
	}
}

// TestALaunchCommitsWithTheMainGitDirectoryReadOnly: a commit in the lane
// needs no write below the main .git, and the main checkout's git answers while
// the launch holds commits.
func TestALaunchCommitsWithTheMainGitDirectoryReadOnly(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	start := w.head()

	common := filepath.Join(w.mainDir, ".git")
	mode := func(add bool) {
		err := filepath.WalkDir(common, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			fi, err := d.Info()
			if err != nil {
				return err
			}
			perm := fi.Mode().Perm() &^ 0o222
			if add {
				perm = fi.Mode().Perm() | 0o200
			}
			return os.Chmod(p, perm)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	mode(false)
	t.Cleanup(func() { mode(true) })
	w.commit("new.txt", "by the agent\n")
	tip := w.commit("a.txt", "changed by the agent\n")
	mode(true)

	w.main.Git("gc", "--quiet")
	w.main.Git("fetch", "--quiet", "origin")
	if got := w.main.Git("for-each-ref", "--format=%(objectname)", "refs/heads/"+laneBranch); got != start {
		t.Errorf("the main checkout sees the branch at %s during the launch, want %s", got, start)
	}
	if has(w.main, tip) {
		t.Error("the agent's commit is in the main store before it is brought back")
	}
	back, err := w.bring(w.bringer(), folder)
	if err != nil {
		t.Fatal(err)
	}
	if back.Tip != tip || back.Branch != laneBranch {
		t.Errorf("brought back %+v, want %s", back, tip)
	}
	w.clean(tip)
}

// TestALanesPolicyAcceptsTheDirectoryMade: what step 3 asks of a launch's own
// git directory holds for the one made here.
func TestALanesPolicyAcceptsTheDirectoryMade(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	l := Launch{Kind: Lane, Home: w.home, Folder: w.run, Temp: w.dir(abcdhome.Path(w.home), "fence/t/abcdefgh/t"),
		Dir: w.tree, Checkout: w.mainDir, MainCheckout: w.mainDir, GitDir: filepath.Join(folder, ".git"),
		Harness: []string{w.dir(w.top, "harness")}, Endpoint: "https://api.anthropic.com"}
	// The programs are the fixture's own: a system's /bin is a link on some
	// systems, which the policy refuses.
	l.Abcd = filepath.Join(w.top, "abcd")
	bin := w.dir(w.top, "bin")
	l.Shell = filepath.Join(bin, "bash")
	for _, program := range []string{l.Abcd, l.Shell} {
		w.write(program, "")
		if err := os.Chmod(program, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	p, err := deriveOn(mac, l)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"objects", "worktrees/run-1-lane-1", "refs/heads/build", "logs/refs/heads/build"} {
		if !writes(p, filepath.Join(l.GitDir, n)) {
			t.Errorf("the launch may not write %s of its git directory", n)
		}
	}
	if fi, err := os.Stat(l.GitDir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("the git directory's mode is %v (%v)", fi.Mode(), err)
	}
	if got := w.launch.Git("rev-parse", "--absolute-git-dir"); got != filepath.Join(l.GitDir, "worktrees", "run-1-lane-1") {
		t.Errorf("the worktree names %s", got)
	}
	linked := filepath.Join(w.top, "linked")
	if err := os.Symlink(bin, linked); err != nil {
		t.Fatal(err)
	}
	l.Shell = filepath.Join(linked, "bash")
	if _, err := deriveOn(mac, l); err == nil || !strings.Contains(err.Error(), "goes through a link at") {
		t.Errorf("a shell reached through a link: %v", err)
	}
}

// TestAnExtensionAbcdDoesNotKnowRefusesTheLaunch, naming it, and leaves the
// worktree as it was.
func TestAnExtensionAbcdDoesNotKnowRefusesTheLaunch(t *testing.T) {
	w := newWorld(t)
	pointer := w.read(filepath.Join(w.tree, ".git"))
	w.main.Git("config", "core.repositoryformatversion", "1")
	config := filepath.Join(w.mainDir, ".git", "config")
	w.write(config, w.read(config)+"[extensions]\n\tsomethingNew = true\n")
	_, err := makeGitDir(context.Background(), w.forLane())
	if err == nil || !strings.Contains(err.Error(), `"somethingnew"`) {
		t.Fatalf("an unknown extension was met with %v", err)
	}
	if got := w.read(filepath.Join(w.tree, ".git")); got != pointer {
		t.Errorf("the worktree's .git is %q", got)
	}
}

// TestALaneStillInAnEarlierLaunchGetsNoSecondDirectory: not while the worktree
// names that launch's folder, and not after it was put back while the commits
// or the index are still to come, in this run or another.
func TestALaneStillInAnEarlierLaunchGetsNoSecondDirectory(t *testing.T) {
	died := errors.New("died")
	for _, point := range []string{"", "back", "fetched", "moving", "ref moved", "moved", "indexed"} {
		t.Run("died at "+point, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			w.commit("new.txt", "by the agent\n")
			if point != "" {
				b := w.bringer()
				b.at = func(at string) error {
					if at == point {
						return died
					}
					return nil
				}
				if _, err := w.bring(b, folder); !errors.Is(err, died) {
					t.Fatalf("no death at %q: %v", point, err)
				}
			}
			for _, run := range []string{w.run, filepath.Join(filepath.Dir(w.run), "run-2")} {
				l := w.forLane()
				l.RunFolder = run
				_, err := makeGitDir(context.Background(), l)
				if err == nil || !strings.Contains(err.Error(), "brought back first") || !strings.Contains(err.Error(), folder) {
					t.Fatalf("a second directory in %s was met with %v", filepath.Base(run), err)
				}
			}
			if found, err := unfinished(w.forLane()); err != nil || !slices.Equal(found, []string{folder}) {
				t.Errorf("the lane's unfinished folders: %q, %v", found, err)
			}
			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			if found, err := unfinished(w.forLane()); err != nil || len(found) != 0 {
				t.Errorf("after it: %q, %v", found, err)
			}
			w.make()
		})
	}
}

// TestAFolderOnlyWaitingToBeRemovedHoldsNoLane.
func TestAFolderOnlyWaitingToBeRemovedHoldsNoLane(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	b := w.bringer()
	b.at = func(at string) error {
		if at == "removing" {
			return errors.New("died")
		}
		return nil
	}
	if _, err := w.bring(b, folder); err == nil {
		t.Fatal("no death")
	}
	w.make()
}

// TestASparseLaneWantsAGitThatReadsItsPatterns, before anything is made.
func TestASparseLaneWantsAGitThatReadsItsPatterns(t *testing.T) {
	w, sparse := newWorld(t), newWorld(t)
	sparse.launch.Git("sparse-checkout", "set", "dir")
	t.Cleanup(gitutil.SwapGitVersionForTest(func() (string, error) { return "git version 2.40.1", nil }))
	w.make()
	if _, err := makeGitDir(context.Background(), sparse.forLane()); err == nil || !strings.Contains(err.Error(), "2.41") {
		t.Fatalf("met with %v", err)
	}
	gone(t, filepath.Join(sparse.run, "git"))
}
