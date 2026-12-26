package sweep

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	store "github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The recursive delete's proof and the worktree store: the store, a folder
// that holds it and a repository's folder in it are never proven, judged by
// path, from whichever repository or folder the line is run in. Every line
// here is judged as text and none is run; the home is a folder of the test's
// own.

// storeWorld is two repositories, the second with worktrees in the store.
type storeWorld struct {
	home, store, a, noRepo string
}

// resolvedDir is a temporary folder of the test's own by its real path.
func resolvedDir(t *testing.T) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func mustMkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func storeFixture(t *testing.T) (storeWorld, *gittest.Repo) {
	t.Helper()
	a, _ := sweepRepo(t)
	b, _ := sweepRepo(t)
	home := resolvedDir(t)
	t.Setenv("HOME", home)
	return storeWorld{
		home:   home,
		store:  filepath.Join(home, filepath.FromSlash(store.StoreRel)),
		a:      a.Root(),
		noRepo: resolvedDir(t),
	}, b
}

// lineRefused judges line as the guard's hook does, run in dir, and reports
// whether the delete's proof refused it.
func lineRefused(t *testing.T, dir, line string) bool {
	t.Helper()
	reg, err := guard.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	d, err := reg.ReadingFrom(guard.NewFiles(dir)).ProvingDeletes(NewDeleteProver(DeleteProofOptions{})).Check(line)
	if err != nil {
		t.Fatalf("Check(%q): %v", line, err)
	}
	for _, m := range d.Matches {
		if m == "rm-tracked-unproven" {
			return d.Verdict == guard.VerdictBlock
		}
	}
	return false
}

func TestADeleteOfTheWorktreeStoreIsNeverProven(t *testing.T) {
	w, b := storeFixture(t)
	oneRepo := filepath.Join(w.store, strings.Repeat("b", 40))
	b.Git("worktree", "add", "-q", "-b", "fix-login", filepath.Join(oneRepo, "fix-login"), "main")
	write(t, filepath.Join(oneRepo, "fix-login", "a.txt"), "edited\n")
	deep := filepath.Join(w.store, strings.Repeat("c", 40))
	b.Git("worktree", "add", "-q", "-b", "topic/two", filepath.Join(deep, "topic", "two"), "main")
	mustMkdir(t, filepath.Join(w.store, strings.Repeat("d", 40)))
	write(t, filepath.Join(w.store, strings.Repeat("d", 40), "left.txt"), "left\n")

	link := filepath.Join(resolvedDir(t), "lanes")
	if err := os.Symlink(w.store, link); err != nil {
		t.Fatal(err)
	}
	holder := filepath.Dir(w.store)
	refused := []string{oneRepo, deep, filepath.Join(w.store, strings.Repeat("d", 40)), w.store, holder, w.home,
		link, filepath.Join(link, strings.Repeat("b", 40))}
	if fsutil.CaseFoldingFS() {
		refused = append(refused, filepath.Join(holder, "WorkTrees"),
			filepath.Join(holder, "WorkTrees", strings.Repeat("B", 40)))
	}
	for _, dir := range []string{w.a, w.noRepo} {
		for _, p := range refused {
			pr := prove(t, DeleteProofOptions{}, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: dir, Path: p})
			if pr.Safe {
				t.Errorf("from %s, %s: proven safe, want refused", dir, p)
				continue
			}
			// Removing worktrees does not make a folder that merely holds
			// the store deletable.
			way, other := "git worktree remove", "Delete only the paths you mean inside it"
			if p == holder || p == w.home {
				way, other = other, way
			}
			if !strings.Contains(pr.Failed, "worktree store") || !strings.Contains(pr.Settle, way) || strings.Contains(pr.Settle, other) {
				t.Errorf("from %s, %s: failed %q, settle %q; want the store named and %q", dir, p, pr.Failed, pr.Settle, way)
			}
		}
		for _, line := range []string{"rm -rf " + oneRepo, "rm -rf " + oneRepo + "/", "find " + oneRepo + " -delete",
			"find " + w.store + " -type f -delete", "rm -rf " + w.store} {
			if !lineRefused(t, dir, line) {
				t.Errorf("from %s, %q: not refused by the delete's proof", dir, line)
			}
		}
	}
}

// macOS names a folder of the data volume by a second path, under
// /System/Volumes/Data, which is no link: the store is the same folder there.
func TestTheWorktreeStoreByItsDataVolumePathIsNeverProven(t *testing.T) {
	w, b := storeFixture(t)
	repo := filepath.Join(w.store, strings.Repeat("b", 40))
	b.Git("worktree", "add", "-q", "-b", "fix-login", filepath.Join(repo, "fix-login"), "main")
	const volume = "/System/Volumes/Data"
	if _, err := os.Stat(volume + w.home); err != nil {
		t.Skip("this system has no data-volume path for the home")
	}
	for _, p := range []string{w.store, filepath.Dir(w.store), w.home, repo} {
		pr := prove(t, DeleteProofOptions{}, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: w.noRepo, Path: volume + p})
		if pr.Safe || !strings.Contains(pr.Failed, "worktree store") {
			t.Errorf("%s by its data-volume path: safe %v, failed %q; want the store named", p, pr.Safe, pr.Failed)
		}
	}
}

func TestAnEverydayDeleteBesideTheWorktreeStoreIsProven(t *testing.T) {
	w, b := storeFixture(t)
	mustMkdir(t, w.store)
	empty := mustMkdir(t, filepath.Join(w.store, strings.Repeat("e", 40)))
	file := filepath.Join(w.store, "note.txt")
	write(t, file, "note\n")
	b.Git("worktree", "add", "-q", "-b", "fix-login", filepath.Join(w.store, strings.Repeat("b", 40), "fix-login"), "main")
	plain := mustMkdir(t, filepath.Join(resolvedDir(t), "plain"))
	write(t, filepath.Join(plain, "f"), "f\n")
	beside := mustMkdir(t, filepath.Join(filepath.Dir(w.store), "logs"))
	write(t, filepath.Join(beside, "f"), "f\n")
	scratch := resolvedDir(t)
	gittest.NewRepoAt(t, mustMkdir(t, filepath.Join(scratch, "clone")))
	t.Setenv("HOME", w.home)
	ignored := mustMkdir(t, filepath.Join(w.a, ".abcd", ".work.local", "node_modules"))
	write(t, filepath.Join(ignored, "x.js"), "x\n")

	for _, p := range []string{empty, file, plain, beside, scratch, ignored, filepath.Join(w.store, "gone")} {
		for _, dir := range []string{w.a, w.noRepo} {
			if pr := prove(t, DeleteProofOptions{}, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: dir, Path: p}); !pr.Safe {
				t.Errorf("from %s, %s: refused (%s), want safe", dir, p, pr.Failed)
			}
		}
	}

	// With no store, the folder that would hold it is judged as any other.
	bare := resolvedDir(t)
	t.Setenv("HOME", bare)
	held := mustMkdir(t, filepath.Join(bare, filepath.Dir(filepath.FromSlash(store.StoreRel)), "logs"))
	for _, p := range []string{filepath.Dir(held), filepath.Join(bare, filepath.FromSlash(store.StoreRel))} {
		if pr := prove(t, DeleteProofOptions{}, guard.DeleteTarget{Kind: guard.DeleteTree, Dir: w.a, Path: p}); !pr.Safe {
			t.Errorf("%s: refused (%s), want safe", p, pr.Failed)
		}
	}
}
