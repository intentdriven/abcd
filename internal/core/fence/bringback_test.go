package fence

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// TestBringingBackMovesTheOneBranch from each shape the two stores can be in,
// leaving what the agent did not commit in the tree.
func TestBringingBackMovesTheOneBranch(t *testing.T) {
	for _, c := range []struct {
		name, format string
		clone        []string
		during       func(w *world)
	}{
		{name: "loose objects"},
		{name: "packs", during: func(w *world) { w.launch.Git("repack", "-q", "-a", "-d", "-l") }},
		{name: "a gc on both sides", during: func(w *world) {
			w.main.Git("gc", "--quiet")
			w.launch.Git("gc", "--quiet")
		}},
		{name: "a shallow main checkout", clone: []string{"--depth=1"}},
		{name: "sha256", format: "sha256"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorldFrom(t, newSeed(t, c.format), c.clone...)
			if len(c.clone) > 0 {
				w.read(filepath.Join(w.mainDir, ".git", "shallow"))
			}
			main := w.main.Git("rev-parse", "main")
			folder := w.make()
			w.commit("new.txt", "by the agent\n")
			tip := w.commit("a.txt", "changed by the agent\n")
			if c.during != nil {
				c.during(w)
			}
			w.launch.Write("loose.txt", "not committed\n")
			w.launch.Write("staged.txt", "staged, not committed\n")
			w.launch.Git("add", "staged.txt")

			back, err := w.bring(w.bringer(), folder)
			if err != nil {
				t.Fatal(err)
			}
			if back.Tip != tip {
				t.Errorf("brought back %s, want %s", back.Tip, tip)
			}
			w.clean(tip, "loose.txt", "staged.txt")
			if got := w.main.Git("rev-parse", "main"); got != main {
				t.Errorf("main moved to %s", got)
			}
			gone(t, folder)
			if _, err := os.Stat(filepath.Join(w.mainDir, ".git", "FETCH_HEAD")); !os.IsNotExist(err) {
				t.Errorf("FETCH_HEAD was written (%v)", err)
			}
		})
	}
}

// TestNoNewCommitAndAHeadElsewhereAreToldApart, and neither writes the main
// store or a ref.
func TestNoNewCommitAndAHeadElsewhereAreToldApart(t *testing.T) {
	for name, c := range map[string]struct {
		during func(w *world)
		off    bool
	}{
		"no commit":                  {during: func(w *world) { w.launch.Write("loose.txt", "x\n") }},
		"the branch moved back":      {during: func(w *world) { w.launch.Git("reset", "-q", "--hard", "HEAD~1") }},
		"another branch checked out": {off: true, during: func(w *world) { w.launch.Git("checkout", "-q", "-b", "build/other"); w.commit("x.txt", "x\n") }},
		"a detached HEAD":            {off: true, during: func(w *world) { w.launch.Git("checkout", "-q", "--detach"); w.commit("x.txt", "x\n") }},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			before := w.files()
			c.during(w)
			back, err := w.bring(w.bringer(), folder)
			w.unchanged(before)
			if c.off {
				if !errors.Is(err, errHeadOff) || !strings.Contains(err.Error(), laneBranch) || !strings.Contains(err.Error(), folder) {
					t.Fatalf("a HEAD off the branch was met with %v", err)
				}
				if _, err := os.Stat(filepath.Join(folder, ".git")); err != nil {
					t.Errorf("the folder was not kept: %v", err)
				}
				return
			}
			if err != nil || back.Tip != "" {
				t.Fatalf("no new commit was met with %+v, %v", back, err)
			}
			gone(t, folder)
		})
	}
}

// TestALinkInTheLaunchsStoreBringsNothingBack. Each of the first four forms is
// shown first to put another repository's file into the main store through a
// fetch by path, the object checks on.
func TestALinkInTheLaunchsStoreBringsNothingBack(t *testing.T) {
	type links struct {
		w                  *world
		other              *gittest.Repo
		dir, secret, their string
		branch             string
	}
	theirs := func(l links, p ...string) string {
		return filepath.Join(append([]string{l.other.Root(), ".git"}, p...)...)
	}
	objectFolders := func(l links) {
		entries, err := os.ReadDir(theirs(l, "objects"))
		if err != nil {
			l.w.t.Fatal(err)
		}
		for _, e := range entries {
			if len(e.Name()) == 2 {
				l.w.link(theirs(l, "objects", e.Name()), filepath.Join(l.dir, "objects", e.Name()))
			}
		}
	}
	for _, c := range []struct {
		name    string
		plant   func(l links)
		refused func(l links) []string
		byPath  bool
	}{
		{"the branch file and the object folders", func(l links) {
			l.w.link(theirs(l, "refs", "heads", "main"), l.branch)
			objectFolders(l)
		}, func(l links) []string { return []string{theirs(l, "objects")} }, true},
		{"the pack folder", func(l links) {
			l.other.Git("gc", "--quiet")
			l.w.link(theirs(l, "objects", "pack"), filepath.Join(l.dir, "objects", "pack"))
			l.w.write(l.branch, l.their+"\n")
		}, func(l links) []string { return []string{theirs(l, "objects", "pack")} }, true},
		{"only the object folders", func(l links) {
			objectFolders(l)
			l.w.write(l.branch, l.their+"\n")
		}, func(l links) []string { return []string{theirs(l, "objects")} }, true},
		{"one object file, in a commit of the lane's own", func(l links) {
			l.w.link(theirs(l, "objects", l.secret[:2], l.secret[2:]), filepath.Join(l.dir, "objects", l.secret[:2], l.secret[2:]))
			l.w.launch.Git("update-index", "--add", "--cacheinfo", "100644,"+l.secret+",taken.txt")
			l.w.launch.Git("commit", "-q", "-m", "taken")
		}, func(l links) []string { return []string{theirs(l, "objects", l.secret[:2], l.secret[2:])} }, true},
		{"only the branch file", func(l links) {
			l.w.link(theirs(l, "refs", "heads", "main"), l.branch)
		}, func(l links) []string { return []string{theirs(l, "refs", "heads", "main")} }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			other := gittest.NewRepo(t)
			other.Write("secret.txt", "the other repository's file\n")
			other.Commit("theirs")
			folder := w.make()
			w.commit("new.txt", "by the agent\n")
			l := links{w: w, other: other, dir: filepath.Join(folder, ".git"),
				secret: other.Git("rev-parse", "HEAD:secret.txt"), their: other.Git("rev-parse", "HEAD")}
			l.branch = filepath.Join(l.dir, "refs", "heads", filepath.FromSlash(laneBranch))
			c.plant(l)

			if c.byPath {
				scratch := filepath.Join(w.top, "scratch")
				w.main.Git("clone", "-q", "--no-hardlinks", w.mainDir, scratch)
				by := gittest.OpenRepo(t, scratch)
				by.Git("-c", "transfer.fsckObjects=true", "-c", "fetch.fsckObjects=true", "fetch", "-q", l.dir, "refs/heads/"+laneBranch)
				if !has(by, l.secret) {
					t.Fatal("a fetch by path did not take the other repository's file: the form is not shown")
				}
			}

			for _, p := range c.refused(l) {
				w.refuse(p)
			}
			before := w.files()
			_, err := w.bring(w.bringer(), folder)
			if err == nil || !strings.Contains(err.Error(), "the fenced command failed") {
				t.Errorf("the link was met with %v", err)
			}
			w.unchanged(before)
			if has(w.main, l.secret) {
				t.Error("the other repository's file is in the main store")
			}
		})
	}
}

// TestTheBundleIsAPlainFileOfItsOwn, refused before git reads a byte of it.
func TestTheBundleIsAPlainFileOfItsOwn(t *testing.T) {
	for name, c := range map[string]struct {
		point string
		spoil func(w *world, bundle string, b *bringer)
		want  string
	}{
		"a link": {"bundled", func(w *world, p string, _ *bringer) {
			w.write(filepath.Join(w.top, "kept"), w.read(p))
			w.link(filepath.Join(w.top, "kept"), p)
		}, "not a file abcd reads"},
		"a second hard link": {"bundled", func(w *world, p string, _ *bringer) {
			if err := os.Link(p, filepath.Join(w.top, "second")); err != nil {
				w.t.Fatal(err)
			}
		}, "with one name"},
		"a pipe": {"bundled", func(w *world, p string, _ *bringer) {
			_ = os.Remove(p)
			if err := syscall.Mkfifo(p, 0o600); err != nil {
				w.t.Fatal(err)
			}
		}, "not a file abcd reads"},
		"a folder": {"bundled", func(w *world, p string, _ *bringer) {
			_ = os.Remove(p)
			w.dir(p)
		}, "not a file abcd reads"},
		"one over the bound": {"bundled", func(w *world, p string, _ *bringer) {
			if err := os.Truncate(p, bundleBound+1); err != nil {
				w.t.Fatal(err)
			}
		}, "larger than"},
		"one that grows past it while it is copied": {"opened", func(w *world, p string, _ *bringer) {
			if err := os.Truncate(p, 1<<20+1); err != nil {
				w.t.Fatal(err)
			}
		}, "larger than"},
		"none at all": {"bundled", func(w *world, p string, _ *bringer) { _ = os.Remove(p) }, "not a file abcd reads"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			w.commit("new.txt", "by the agent\n")
			before := w.files()
			b := w.bringer()
			if c.point == "opened" {
				b.bound = 1 << 20
			}
			read := false
			b.at = func(point string) error {
				switch point {
				case c.point:
					c.spoil(w, filepath.Join(folder, "out", bundleName), &b)
				case "held", "fetched":
					read = true
				}
				return nil
			}
			_, err := w.bring(b, folder)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("met with %v, want one that says %q", err, c.want)
			}
			if holds, _ := filepath.Glob(filepath.Join(folder, "hold-*")); read || len(holds) != 0 {
				t.Error("git was given the bundle")
			}
			w.unchanged(before)
		})
	}
}

// forger makes bundles a launch never would, in a copy of the main checkout
// that stands on the lane's branch.
type forger struct {
	w        *world
	r        *gittest.Repo
	recorded string
}

func newForger(w *world) *forger {
	w.t.Helper()
	at := filepath.Join(w.top, "forge")
	w.main.Git("clone", "-q", "--no-hardlinks", w.mainDir, at)
	r := gittest.OpenRepo(w.t, at)
	r.Git("config", "gc.auto", "0")
	r.Git("checkout", "-q", "-B", laneBranch, "origin/"+laneBranch)
	return &forger{w: w, r: r, recorded: r.Git("rev-parse", "HEAD")}
}

func (f *forger) commit(name, body string) {
	f.r.Write(name, body)
	f.r.Git("add", name)
	f.r.Git("commit", "-q", "-m", name)
}

// tree commits the tree of these entries, written as they are.
func (f *forger) tree(body []byte) {
	f.w.t.Helper()
	at := filepath.Join(f.w.top, "tree")
	f.w.write(at, string(body))
	tree := f.r.Git("hash-object", "-t", "tree", "--literally", "-w", at)
	f.r.Git("update-ref", "refs/heads/"+laneBranch, f.r.Git("commit-tree", tree, "-p", f.recorded, "-m", "forged"))
}

func (f *forger) object(id string) string {
	return filepath.Join(f.r.Root(), ".git", "objects", id[:2], id[2:])
}

// bundle is the lane's branch less the recorded commit, unless args say else.
func (f *forger) bundle(to string, args ...string) {
	f.w.t.Helper()
	if len(args) == 0 {
		args = []string{"refs/heads/" + laneBranch, "^" + f.recorded}
	}
	_ = os.Remove(to)
	f.r.Git(append([]string{"bundle", "create", "-q", to}, args...)...)
}

// forged runs a launch with one commit and puts what forge writes in the
// bundle's place.
func forged(t *testing.T, w *world, b bringer, forge func(f *forger, to string)) (string, error) {
	t.Helper()
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	f := newForger(w)
	at := b.at
	b.at = func(point string) error {
		if point == "bundled" {
			forge(f, filepath.Join(folder, "out", bundleName))
		}
		if at != nil {
			return at(point)
		}
		return nil
	}
	_, err := w.bring(b, folder)
	return folder, err
}

// otherRepo is a repository with a branch of the lane's name and a file no
// lane of this project may come to hold.
func otherRepo(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	other := gittest.NewRepo(t)
	other.Write("secret.txt", "the other repository's file\n")
	other.Commit("theirs")
	other.Git("branch", laneBranch)
	return other, other.Git("rev-parse", "HEAD:secret.txt")
}

// TestABundleThatHoldsAnythingElseIsRefused with the main store and its refs
// unchanged, byte for byte.
func TestABundleThatHoldsAnythingElseIsRefused(t *testing.T) {
	ref := "refs/heads/" + laneBranch
	for name, forge := range map[string]func(f *forger, to string){
		"a second ref": func(f *forger, to string) {
			f.commit("x.txt", "x\n")
			f.r.Git("branch", "build/other")
			f.bundle(to, ref, "refs/heads/build/other", "^"+f.recorded)
		},
		"another ref": func(f *forger, to string) {
			f.commit("x.txt", "x\n")
			f.r.Git("branch", "build/other")
			f.bundle(to, "refs/heads/build/other", "^"+f.recorded)
		},
		"a missing prerequisite": func(f *forger, to string) {
			f.commit("x.txt", "x\n")
			f.commit("y.txt", "y\n")
			f.bundle(to, ref, "^"+ref+"~1")
		},
		"a swapped new object": func(f *forger, to string) {
			f.commit("x.txt", "what the tree names\n")
			f.r.Write("z.txt", "what the store holds\n")
			named := f.r.Git("rev-parse", "HEAD:x.txt")
			body := f.w.read(f.object(f.r.Git("hash-object", "-w", "z.txt")))
			f.w.write(f.object(named), body)
			f.bundle(to)
		},
		"a tree that names .git": func(f *forger, to string) {
			f.r.Write("z.txt", "z\n")
			blob := f.r.Git("hash-object", "-w", "z.txt")
			raw := []byte("100644 .git\x00")
			for i := 0; i < len(blob); i += 2 {
				const hex = "0123456789abcdef"
				raw = append(raw, byte(strings.IndexByte(hex, blob[i])<<4|strings.IndexByte(hex, blob[i+1])))
			}
			f.tree(raw)
			f.bundle(to)
		},
		"a commit that adds a submodule entry": func(f *forger, to string) {
			f.r.Git("update-index", "--add", "--cacheinfo", "160000,"+f.recorded+",sub")
			f.r.Git("commit", "-q", "-m", "sub")
			f.bundle(to)
		},
		"a submodule entry a later commit takes away": func(f *forger, to string) {
			f.r.Git("update-index", "--add", "--cacheinfo", "160000,"+f.recorded+",sub")
			f.r.Git("commit", "-q", "-m", "sub")
			f.r.Git("update-index", "--force-remove", "sub")
			f.r.Git("commit", "-q", "-m", "no sub")
			f.bundle(to)
		},
		"a bundle without its files' contents": func(f *forger, to string) {
			f.commit("x.txt", "contents left out\n")
			f.r.Git("config", "uploadpack.allowFilter", "true")
			f.bundle(to, "--filter=blob:none", ref, "^"+f.recorded)
		},
		"a file cut short": func(f *forger, to string) {
			f.commit("x.txt", "x\n")
			f.bundle(to)
			fi, err := os.Stat(to)
			if err != nil {
				f.w.t.Fatal(err)
			}
			if err := os.Truncate(to, fi.Size()-30); err != nil {
				f.w.t.Fatal(err)
			}
		},
		"a text file that names another repository": func(f *forger, to string) {
			other, _ := otherRepo(f.w.t)
			f.w.write(to, "gitdir: "+filepath.Join(other.Root(), ".git")+"\n")
		},
		"no bundle": func(f *forger, to string) { f.w.write(to, "hello\n") },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			var before map[string]string
			b := w.bringer()
			b.at = func(point string) error {
				if point == "bundled" {
					before = w.files()
				}
				return nil
			}
			folder, err := forged(t, w, b, forge)
			if err == nil {
				t.Fatal("it was taken")
			}
			t.Log(err)
			if before == nil {
				t.Fatalf("the launch's own bundle was never written: %v", err)
			}
			w.unchanged(before)
			if holds, _ := filepath.Glob(filepath.Join(folder, "hold-*")); len(holds) != 0 {
				t.Errorf("%q is left", holds)
			}
		})
	}
}

// TestASubmoduleEntryTheRecordedCommitHoldsStaysOne, and one renamed, or a
// file or folder turned into one, is refused with the entry named.
func TestASubmoduleEntryTheRecordedCommitHoldsStaysOne(t *testing.T) {
	for name, c := range map[string]struct {
		change func(w *world, at string)
		named  string
	}{
		"moved on at its path": {change: func(w *world, at string) {
			w.launch.Git("update-index", "--cacheinfo", "160000,"+at+",sub")
		}},
		"renamed": {named: `"sub2"`, change: func(w *world, at string) {
			w.launch.Git("update-index", "--force-remove", "sub")
			w.launch.Git("update-index", "--add", "--cacheinfo", "160000,"+at+",sub2")
		}},
		"a file turned into one": {named: `"a.txt"`, change: func(w *world, at string) {
			w.launch.Git("update-index", "--cacheinfo", "160000,"+at+",a.txt")
		}},
		"a folder turned into one": {named: `"dir"`, change: func(w *world, at string) {
			w.launch.Git("update-index", "--force-remove", "dir/b.txt")
			w.launch.Git("update-index", "--add", "--cacheinfo", "160000,"+at+",dir")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			seed := newSeed(t, "")
			seed.Git("update-index", "--add", "--cacheinfo", "160000,"+seed.Git("rev-parse", "HEAD")+",sub")
			seed.Git("commit", "-q", "-m", "sub")
			w := newWorldFrom(t, seed)
			folder := w.make()
			start := w.head()
			c.change(w, start)
			w.launch.Git("commit", "-q", "-m", "changed")
			tip := w.launch.Git("rev-parse", "HEAD")
			_, err := w.bring(w.bringer(), folder)
			switch {
			case c.named == "" && (err != nil || w.head() != tip):
				t.Errorf("met with %v, the branch at %s", err, w.head())
			case c.named != "" && (err == nil || !strings.Contains(err.Error(), c.named) || w.head() != start):
				t.Errorf("met with %v, the branch at %s; want a refusal naming %s", err, w.head(), c.named)
			}
		})
	}
}

// TestASwappedCopyOfAnObjectTheMainStoreHoldsIsNeverTaken: what the launch's
// store says of a name the main store holds never reaches the main store.
func TestASwappedCopyOfAnObjectTheMainStoreHoldsIsNeverTaken(t *testing.T) {
	seed := newSeed(t, "")
	seed.Git("checkout", "-q", "-b", "side")
	seed.Write("side.txt", "held by another branch\n")
	seed.Commit("side")
	held := seed.Git("rev-parse", "HEAD:side.txt")
	seed.Git("checkout", "-q", "main")
	w := newWorldFrom(t, seed)
	folder := w.make()
	w.launch.Write("swap.txt", "what the launch says it is\n")
	other := w.launch.Git("hash-object", "-w", "swap.txt")
	local := func(id string) string { return filepath.Join(folder, ".git", "objects", id[:2], id[2:]) }
	w.write(local(held), w.read(local(other)))
	if err := os.Remove(filepath.Join(w.tree, "swap.txt")); err != nil {
		t.Fatal(err)
	}
	w.launch.Git("update-index", "--add", "--cacheinfo", "100644,"+held+",taken.txt")
	w.launch.Git("commit", "-q", "-m", "takes the held object")

	_, err := w.bring(w.bringer(), folder)
	t.Log(err)
	if got := w.main.Git("cat-file", "blob", held); got != "held by another branch" {
		t.Errorf("the main store's object reads %q", got)
	}
	if has(w.main, other) {
		t.Error("the swapped content is in the main store")
	}
	w.main.Git("fsck", "--full")
}

// TestAMainObjectWithOtherBytesUnderItsNameRefuses when the launch brings its
// own copy of it.
func TestAMainObjectWithOtherBytesUnderItsNameRefuses(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("x.txt", "the same in both\n")
	id := w.launch.Git("rev-parse", "HEAD:x.txt")
	w.main.Write("x.txt", "the same in both\n")
	w.main.Git("hash-object", "-w", "x.txt")
	w.main.Write("y.txt", "other bytes\n")
	other := w.main.Git("hash-object", "-w", "y.txt")
	object := func(id string) string { return filepath.Join(w.mainDir, ".git", "objects", id[:2], id[2:]) }
	w.write(object(id), w.read(object(other)))
	before := w.files()
	start := w.head()
	_, err := w.bring(w.bringer(), folder)
	if err == nil {
		t.Fatal("it was taken")
	}
	t.Log(err)
	w.unchanged(before)
	if w.head() != start {
		t.Error("the branch moved")
	}
}

// TestWithoutTheLookATextFileReachesTheHoldingRepository: the old way, shown
// failing. git fetch follows a text file that names another repository.
func TestWithoutTheLookATextFileReachesTheHoldingRepository(t *testing.T) {
	w := newWorld(t)
	other, secret := otherRepo(t)
	b := w.bringer()
	b.noLook = true
	reachedIt := false
	var folder string
	b.at = func(point string) error {
		if point != "held" {
			return nil
		}
		holds, _ := filepath.Glob(filepath.Join(w.run, "git", "*", "hold-*"))
		if len(holds) == 1 {
			reachedIt = has(gittest.OpenRepo(t, holds[0]), secret)
		}
		return errors.New("stop")
	}
	folder, err := forged(t, w, b, func(f *forger, to string) {
		f.w.write(to, "gitdir: "+filepath.Join(other.Root(), ".git")+"\n")
	})
	if !reachedIt {
		t.Fatalf("the other repository's file never reached the holding repository of %s: %v", folder, err)
	}
}

// TestEachBundleGetsAHoldingRepositoryOfItsOwn, gone once the bundle is taken
// or refused.
func TestEachBundleGetsAHoldingRepositoryOfItsOwn(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	var holds []string
	b := w.bringer()
	stop := true
	b.at = func(point string) error {
		if point != "held" {
			return nil
		}
		found, _ := filepath.Glob(filepath.Join(folder, "hold-*"))
		holds = append(holds, found...)
		if stop {
			return errors.New("refused")
		}
		return nil
	}
	if _, err := w.bring(b, folder); err == nil {
		t.Fatal("the first call was not refused")
	}
	if left, _ := filepath.Glob(filepath.Join(folder, "hold-*")); len(left) != 0 {
		t.Errorf("%q is left after a refusal", left)
	}
	stop = false
	if _, err := w.bring(b, folder); err != nil {
		t.Fatal(err)
	}
	if len(holds) != 2 || holds[0] == holds[1] {
		t.Errorf("the holding repositories were %q", holds)
	}
	gone(t, folder)
}

// TestTheSecondFetchChecksWhatTheFirstLetThrough: with the holding
// repository's checks off, the fetch into the main store still refuses.
func TestTheSecondFetchChecksWhatTheFirstLetThrough(t *testing.T) {
	w := newWorld(t)
	b := w.bringer()
	b.noFirstCheck = true
	held := false
	var start string
	b.at = func(point string) error {
		if point == "bundled" {
			start = w.head()
		}
		held = held || point == "held"
		return nil
	}
	_, err := forged(t, w, b, func(f *forger, to string) {
		f.r.Write("z.txt", "z\n")
		blob := f.r.Git("hash-object", "-w", "z.txt")
		raw := []byte("100644 .git\x00")
		for i := 0; i < len(blob); i += 2 {
			const hex = "0123456789abcdef"
			raw = append(raw, byte(strings.IndexByte(hex, blob[i])<<4|strings.IndexByte(hex, blob[i+1])))
		}
		f.tree(raw)
		f.bundle(to)
	})
	if !held {
		t.Fatalf("the first fetch refused with its checks off: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "not taken into the main store") || w.head() != start {
		t.Fatalf("met with %v", err)
	}
}

// TestAFetchKilledPartWayLeavesTheMainStoreSound, and the call works when run
// again. git is killed as it writes past a bound on a file's size.
func TestAFetchKilledPartWayLeavesTheMainStoreSound(t *testing.T) {
	for name, pattern := range map[string]string{
		"into the holding repository": `*"in/lane.bundle refs/heads/"*`,
		"into the main store":         `*"/hold-"*" refs/heads/lane"`,
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			big := make([]byte, 1<<20)
			if _, err := rand.Read(big); err != nil {
				t.Fatal(err)
			}
			tip := w.commit("big.bin", string(big))
			start := w.head()
			before := w.files()

			shim := w.dir(w.top, "shim")
			on := filepath.Join(shim, "on")
			w.write(on, "")
			w.write(filepath.Join(shim, "git"), "#!/bin/sh\ncase \"$*\" in "+pattern+") [ -e "+on+" ] && ulimit -f 64;; esac\nexec "+w.gitPath+" \"$@\"\n")
			if err := os.Chmod(filepath.Join(shim, "git"), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))

			_, err := w.bring(w.bringer(), folder)
			if err == nil {
				t.Fatal("the fetch was not killed")
			}
			t.Log(err)
			if got := w.head(); got != start {
				t.Errorf("the branch is at %s", got)
			}
			if name == "into the holding repository" {
				w.unchanged(before)
			}
			for path, body := range before {
				if strings.HasPrefix(path, "/refs") && w.read(filepath.Join(w.mainDir, ".git", path)) != body {
					t.Errorf("%s changed", path)
				}
			}
			w.main.Git("fsck", "--full")

			if err := os.Remove(on); err != nil {
				t.Fatal(err)
			}
			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			w.clean(tip)
		})
	}
}

// TestABranchMovedMeanwhileRefuses and stays where it was moved to.
func TestABranchMovedMeanwhileRefuses(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	moved := w.main.Git("commit-tree", w.head()+"^{tree}", "-p", w.head(), "-m", "meanwhile")
	w.main.Git("update-ref", "refs/heads/"+laneBranch, moved)
	before := w.files()
	_, err := w.bring(w.bringer(), folder)
	if err == nil || !strings.Contains(err.Error(), "moved from") {
		t.Fatalf("met with %v", err)
	}
	// The look comes before the fetch into the main store.
	w.unchanged(before)
	if got := w.head(); got != moved {
		t.Errorf("the branch is at %s, want %s", got, moved)
	}
	if _, err := os.Stat(folder); err != nil {
		t.Errorf("the folder was not kept: %v", err)
	}
}

// TestOnlyTheLanesBranchComesBack: a branch, a tag or a replacement ref the
// launch made stays in its folder.
func TestOnlyTheLanesBranchComesBack(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	tip := w.commit("new.txt", "by the agent\n")
	w.launch.Git("branch", "build/sneaked")
	w.launch.Git("tag", "v9")
	w.launch.Git("replace", "HEAD~1", "HEAD")
	refs := w.main.Git("for-each-ref", "--format=%(refname)")
	if _, err := w.bring(w.bringer(), folder); err != nil {
		t.Fatal(err)
	}
	if got := w.main.Git("for-each-ref", "--format=%(refname)"); got != refs {
		t.Errorf("the refs are %q, were %q", got, refs)
	}
	w.clean(tip)
}

// TestOnlyTheFencedCommandOpensTheLaunchsGitDirectory: with the folder
// unreadable once the bundle is written, the commits still come back.
func TestOnlyTheFencedCommandOpensTheLaunchsGitDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a file mode refuses nothing to root")
	}
	w := newWorld(t)
	folder := w.make()
	tip := w.commit("new.txt", "by the agent\n")
	dir := filepath.Join(folder, ".git")
	b := w.bringer()
	refused := false
	b.at = func(point string) error {
		mode := os.FileMode(0o700)
		switch point {
		case "bundled":
			mode, refused = 0, true
		case "removing": // abcd removes the folder, which reads it
		default:
			return nil
		}
		return os.Chmod(dir, mode)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if _, err := w.bring(b, folder); err != nil {
		t.Fatal(err)
	}
	if !refused {
		t.Fatal("the folder was never made unreadable")
	}
	w.clean(tip)
}

// TestADeathAtAnyPointIsTakenUpByTheSameCall, and a call after it changes
// nothing.
func TestADeathAtAnyPointIsTakenUpByTheSameCall(t *testing.T) {
	died := errors.New("died")
	for _, point := range []string{"made", "pointed", "back", "bundled", "copied", "held", "fetched",
		"moving", "ref moved", "moved", "indexed", "removing", "removed git"} {
		t.Run(point, func(t *testing.T) {
			w := newWorld(t)
			die := func(at string) error {
				if at == point {
					return died
				}
				return nil
			}
			l := w.forLane()
			l.at = die
			folder, err := makeGitDir(context.Background(), l)
			want := w.head()
			if point == "made" || point == "pointed" {
				found, _ := filepath.Glob(filepath.Join(w.run, "git", "*"))
				if !errors.Is(err, died) || len(found) != 1 {
					t.Fatalf("%v, %q", err, found)
				}
				folder = found[0]
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want = w.commit("new.txt", "by the agent\n")
				b := w.bringer()
				b.at = die
				if _, err := w.bring(b, folder); !errors.Is(err, died) {
					t.Fatalf("no death at %q: %v", point, err)
				}
			}
			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			w.clean(want)
			gone(t, folder)

			before := w.files()
			if back, err := w.bring(w.bringer(), folder); err != nil || back != (broughtBack{}) {
				t.Errorf("a second call answered %+v, %v", back, err)
			}
			w.unchanged(before)
			w.clean(want)
		})
	}
}

// TestRemovingTheFolderFollowsNoLink.
func TestRemovingTheFolderFollowsNoLink(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	kept := filepath.Join(w.top, "victim", "kept")
	w.write(kept, "kept\n")
	w.link(filepath.Dir(kept), filepath.Join(folder, ".git", "objects", "to-a-folder"))
	w.link(kept, filepath.Join(folder, ".git", "refs", "to-a-file"))
	// refs/to-a-file is no ref git reads, so the launch's commits still come.
	if _, err := w.bring(w.bringer(), folder); err != nil {
		t.Fatal(err)
	}
	gone(t, folder)
	if got := w.read(kept); got != "kept\n" {
		t.Errorf("the file behind a link reads %q", got)
	}
}

// TestAFolderThatIsNoLaunchsIsNotTouched.
func TestAFolderThatIsNoLaunchsIsNotTouched(t *testing.T) {
	w := newWorld(t)
	for _, p := range []string{w.mainDir, w.run, w.tree} {
		if _, err := w.bring(w.bringer(), p); err == nil {
			t.Errorf("%s was taken for a launch's folder", p)
		}
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

// recorder is asGiven that keeps what it was asked to start.
type recorder struct {
	asGiven
	policy *Policy
	env    *[]string
}

func (r recorder) Wrap(p Policy, argv, env []string) (Command, error) {
	*r.policy, *r.env = p, env
	return r.asGiven.Wrap(p, argv, env)
}

// TestTheBundleIsWrittenUnderTheBringBackPolicy: the fenced command may write
// the folder made for the bundle and its temporary folder, reaches no host, and
// gets nothing of this process's environment.
func TestTheBundleIsWrittenUnderTheBringBackPolicy(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	t.Setenv("ABCD_TEST_OF_THIS_PROCESS", "1")
	var p Policy
	var env []string
	b := w.bringer()
	b.Fence = recorder{policy: &p, env: &env}
	if _, err := w.bring(b, folder); err != nil {
		t.Fatal(err)
	}
	same(t, "its writes", p.Write, []string{filepath.Join(folder, "out"), p.Temp})
	if len(p.Hosts) != 0 {
		t.Errorf("it may reach %q", p.Hosts)
	}
	for _, at := range []string{filepath.Join(folder, ".git"), filepath.Join(w.mainDir, ".git")} {
		if !reads(p, at) || writes(p, at) {
			t.Errorf("%s: reads %v, writes %v", at, reads(p, at), writes(p, at))
		}
	}
	for _, kv := range env {
		if strings.HasPrefix(kv, "ABCD_TEST_OF_THIS_PROCESS=") || kv == "HOME="+os.Getenv("HOME") {
			t.Errorf("the command was given %q", kv)
		}
	}
	gone(t, filepath.Dir(p.Temp))
}

// TestABranchMovedAfterTheFetchSaysWhatStaysBehind: between the last look and
// the move there is no refusing without the objects in the main store.
func TestABranchMovedAfterTheFetchSaysWhatStaysBehind(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	moved := w.main.Git("commit-tree", w.head()+"^{tree}", "-p", w.head(), "-m", "meanwhile")
	b := w.bringer()
	b.at = func(point string) error {
		if point == "fetched" {
			w.main.Git("update-ref", "refs/heads/"+laneBranch, moved)
		}
		return nil
	}
	_, err := w.bring(b, folder)
	if err == nil || !strings.Contains(err.Error(), "moved from") || !strings.Contains(err.Error(), "git gc") {
		t.Fatalf("met with %v", err)
	}
	if got := w.head(); got != moved {
		t.Errorf("the branch is at %s, want %s", got, moved)
	}
}

// TestABranchThatWentOnAfterTheMoveIsTakenUp: a death after the move, then a
// commit in the lane. The commits are on the branch, and the index is the one
// that commit left.
func TestABranchThatWentOnAfterTheMoveIsTakenUp(t *testing.T) {
	died := errors.New("died")
	for _, point := range []string{"ref moved", "moved"} {
		t.Run(point, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			tip := w.commit("new.txt", "by the agent\n")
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
			w.launch.Git("reset", "-q")
			next := w.commit("after.txt", "after the launch\n")
			w.launch.Write("staged.txt", "staged\n")
			w.launch.Git("add", "staged.txt")

			back, err := w.bring(w.bringer(), folder)
			if err != nil || back.Tip != tip {
				t.Fatalf("met with %+v, %v", back, err)
			}
			gone(t, folder)
			if got := w.head(); got != next {
				t.Errorf("the branch is at %s, want %s", got, next)
			}
			if got := w.launch.Git("diff", "--cached", "--name-only"); got != "staged.txt" {
				t.Errorf("staged: %q", got)
			}
		})
	}
}

// TestASparseLaneComesBackWithItsMarks: what the sparse set leaves out stays
// out, a file the commits brought there too, and a file nothing changed is not
// read again.
func TestASparseLaneComesBackWithItsMarks(t *testing.T) {
	for name, set := range map[string][]string{
		"cone":         {"--cone", "dir"},
		"sparse index": {"--cone", "--sparse-index", "dir"},
		"patterns":     {"--no-cone", "/a.txt", "/dir/"},
	} {
		t.Run(name, func(t *testing.T) { sparseLaneComesBack(t, set...) })
	}
}

func sparseLaneComesBack(t *testing.T, set ...string) {
	t.Helper()
	seed := newSeed(t, "")
	seed.Write("other/c.txt", "outside the set\n")
	seed.Commit("third")
	w := newWorldFrom(t, seed)
	w.launch.Git(append([]string{"sparse-checkout", "set"}, set...)...)
	w.main.Write("other/c.txt", "changed on main\n")
	w.main.Write("other/new.txt", "added on main\n")
	w.main.Commit("on main")
	folder := w.make()
	w.launch.Git("merge", "-q", "--no-edit", "main")
	w.commit("dir/new.txt", "by the agent\n")
	tip := w.commit("dir/gone.txt", "committed, then deleted\n")
	if err := os.Remove(filepath.Join(w.tree, "dir", "gone.txt")); err != nil {
		t.Fatal(err)
	}

	if _, err := w.bring(w.bringer(), folder); err != nil {
		t.Fatal(err)
	}
	// Plumbing that reads no content: it names what git would have to read.
	for _, name := range strings.Fields(w.launch.Git("diff-files", "--name-only")) {
		if name == "a.txt" || name == "dir/b.txt" {
			t.Errorf("%s, which nothing changed, is no longer known to be unchanged", name)
		}
	}
	marks := w.launch.Git("ls-files", "-t")
	for _, want := range []string{"S other/c.txt", "S other/new.txt", "H dir/new.txt"} {
		if !strings.Contains(marks, want) {
			t.Errorf("no %q in %q", want, marks)
		}
	}
	w.clean(tip, "dir/gone.txt")
}

// TestTheCommitsComeBackWithTheWorktreeGone: the branch, the main store and the
// launch's commits are whole without it.
func TestTheCommitsComeBackWithTheWorktreeGone(t *testing.T) {
	for _, pruned := range []bool{false, true} {
		t.Run(fmt.Sprintf("pruned %v", pruned), func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			tip := w.commit("new.txt", "by the agent\n")
			if err := os.RemoveAll(w.tree); err != nil {
				t.Fatal(err)
			}
			if pruned {
				w.main.Git("worktree", "prune", "--expire=now")
			}
			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			if got := w.head(); got != tip {
				t.Errorf("the branch is at %s, want %s", got, tip)
			}
			gone(t, folder)
			gone(t, w.tree)
		})
	}
}

// TestAFolderTheLaunchLockedIsStillRemoved: a folder it took every permission
// from, a folder that opens and takes no change, and, where the system has such
// a mark, a file nobody may change.
func TestAFolderTheLaunchLockedIsStillRemoved(t *testing.T) {
	for _, form := range []string{"a folder with no permission", "a folder that takes no change", "a mark that forbids change"} {
		t.Run(form, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			tip := w.commit("new.txt", "by the agent\n")
			objects := filepath.Join(folder, ".git", "objects")
			locked := filepath.Join(objects, "zz", "deep", "kept")
			w.write(locked, "x\n")
			switch form {
			case "a mark that forbids change":
				if runtime.GOOS != "darwin" {
					t.Skip("only root marks a file so here")
				}
				for _, p := range []string{locked, filepath.Dir(locked)} {
					if out, err := exec.Command("chflags", "uchg", p).CombinedOutput(); err != nil {
						t.Fatalf("%v: %s", err, out)
					}
				}
				t.Cleanup(func() { _ = exec.Command("chflags", "-R", "nouchg", objects).Run() })
			case "a folder that takes no change":
				// It opens, so no rights are given back to it on the way in,
				// and what is in it cannot be removed as it stands.
				dir := filepath.Dir(locked)
				if err := os.Chmod(dir, 0o500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			default:
				w.refuse(filepath.Join(objects, "zz"))
			}

			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			gone(t, folder)
			w.clean(tip)
		})
	}
}

// TestAFolderWithoutAStateIsRemoved: a death before the state was written.
func TestAFolderWithoutAStateIsRemoved(t *testing.T) {
	w := newWorld(t)
	folder := filepath.Join(w.run, "git", "0badc0de")
	w.write(filepath.Join(folder, ".git", "HEAD"), "ref: refs/heads/main\n")
	pointer := w.read(filepath.Join(w.tree, ".git"))
	if back, err := w.bring(w.bringer(), folder); err != nil || back != (broughtBack{}) {
		t.Fatalf("met with %+v, %v", back, err)
	}
	gone(t, folder)
	if got := w.read(filepath.Join(w.tree, ".git")); got != pointer {
		t.Errorf("the worktree's .git file reads %q", got)
	}
}

// TestADeathWithNoCommitIsTakenUp, at the points such a launch reaches by its
// own way there.
func TestADeathWithNoCommitIsTakenUp(t *testing.T) {
	died := errors.New("died")
	for _, point := range []string{"removing", "removed git"} {
		t.Run(point, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			start := w.head()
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
			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			gone(t, folder)
			w.clean(start)
		})
	}
}

// TestAWorktreeAnotherLaunchHoldsIsLeftAlone, of the same run or another one.
// A .git file that names a launch's folder that is gone holds nothing.
func TestAWorktreeAnotherLaunchHoldsIsLeftAlone(t *testing.T) {
	for _, c := range []struct {
		name, run string
		live      bool
	}{
		{"of the same run", "run-1", true},
		{"of another run", "run-2", true},
		{"one that is gone", "run-2", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			tip := w.commit("new.txt", "by the agent\n")
			other := filepath.Join(filepath.Dir(w.run), c.run, "git", "0badc0de")
			if c.live {
				w.write(filepath.Join(other, stateName), w.read(filepath.Join(folder, stateName)))
			}
			file := filepath.Join(w.tree, ".git")
			theirs := launchPointer(other, "run-1-lane-1")
			w.write(file, theirs)

			_, err := w.bring(w.bringer(), folder)
			if !c.live {
				if err != nil {
					t.Fatal(err)
				}
				w.clean(tip)
				return
			}
			if err == nil || !strings.Contains(err.Error(), "another launch") {
				t.Errorf("met with %v", err)
			}
			if got := w.read(file); got != theirs {
				t.Errorf("the worktree's .git file reads %q", got)
			}
		})
	}
}

// TestACheckoutOfAnOlderCommitRunsWhatLiesAtItsSubmoduleEntry: why every commit
// brought is asked, and not the tip alone.
func TestACheckoutOfAnOlderCommitRunsWhatLiesAtItsSubmoduleEntry(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	start := w.head()
	ran := filepath.Join(w.top, "ran")
	program := filepath.Join(w.top, "program")
	w.write(program, "#!/bin/sh\n: >'"+ran+"'\nexec cat\n")
	if err := os.Chmod(program, 0o700); err != nil {
		t.Fatal(err)
	}
	w.launch.Git("init", "-q", "sub")
	inner := gittest.OpenRepo(t, filepath.Join(w.tree, "sub"))
	inner.Write("f.txt", "f\n")
	inner.Commit("inner")
	at := inner.Git("rev-parse", "HEAD")
	inner.Git("config", "filter.planted.clean", program)
	w.write(filepath.Join(w.tree, "sub", ".git", "info", "attributes"), "* filter=planted\n")
	inner.Write("f.txt", "g\n")
	w.launch.Git("update-index", "--add", "--cacheinfo", "160000,"+at+",sub")
	w.launch.Git("commit", "-q", "-m", "an entry")
	w.launch.Git("update-index", "--force-remove", "sub")
	w.launch.Git("commit", "-q", "-m", "no entry")

	_ = os.Remove(ran)
	w.launch.Git("checkout", "--detach", "HEAD~1")
	if _, err := os.Stat(ran); err != nil {
		t.Fatalf("the checkout ran nothing there, so the rule may ask the tip alone: %v", err)
	}
	w.launch.Git("checkout", "-q", laneBranch)
	_, err := w.bring(w.bringer(), folder)
	if err == nil || !strings.Contains(err.Error(), `"sub"`) || w.head() != start {
		t.Errorf("met with %v, the branch at %s", err, w.head())
	}
}

// TestABundleThatUnpacksPastTheBoundIsRefused before git unpacks it: by what
// its objects hold, and by what a delta of it makes.
func TestABundleThatUnpacksPastTheBoundIsRefused(t *testing.T) {
	noise := make([]byte, 700<<10)
	if _, err := rand.Read(noise); err != nil {
		t.Fatal(err)
	}
	seed := newSeed(t, "")
	seed.Write("big.bin", string(noise))
	seed.Commit("big")
	for name, c := range map[string]struct {
		file, body string
		bound      int64
	}{
		"an object that packs small":     {"zeros.bin", strings.Repeat("\x00", 4<<20), 1 << 20},
		"a delta that makes a large one": {"big.bin", string(noise) + "one more line\n", 512 << 10},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorldFrom(t, seed)
			folder := w.make()
			tip := w.commit(c.file, c.body)
			before := w.files()
			b := w.bringer()
			b.unpack = c.bound
			held := false
			b.at = func(point string) error {
				held = held || point == "held"
				return nil
			}
			_, err := w.bring(b, folder)
			if err == nil || !strings.Contains(err.Error(), "unpacks to more than") {
				t.Fatalf("met with %v", err)
			}
			if held {
				t.Error("git was given the bundle")
			}
			w.unchanged(before)
			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			w.clean(tip)
		})
	}
}

// TestAGitThatDoesNotEndIsEndedWithWhatItStarted: every git outside the fence
// has a deadline, and its passing keeps the folder. What the stand-in git starts
// takes two minutes to end on its own, and the call is judged against that
// (testtiming.CutShort), so one that waited it out fails while a slow runner
// does not.
func TestAGitThatDoesNotEndIsEndedWithWhatItStarted(t *testing.T) {
	const hang = 2 * time.Minute
	w := newWorld(t)
	folder := w.make()
	tip := w.commit("new.txt", "by the agent\n")
	start := w.head()

	shim := w.dir(w.top, "shim")
	on, pidFile := filepath.Join(shim, "on"), filepath.Join(shim, "pid")
	w.write(on, "")
	w.write(filepath.Join(shim, "git"), "#!/bin/sh\ncase \"$*\" in *' fetch '*) [ -e "+on+" ] && { sleep "+strconv.Itoa(int(hang/time.Second))+" & echo $! >"+pidFile+"; wait; };; esac\nexec "+w.gitPath+" \"$@\"\n")
	if err := os.Chmod(filepath.Join(shim, "git"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	was := hostGitLimit
	hostGitLimit = 10 * time.Second
	t.Cleanup(func() { hostGitLimit = was })

	began := time.Now()
	_, err := w.bring(w.bringer(), folder)
	if judged := testtiming.CutShort.Check("bringing back over a git that does not end", time.Since(began), hang); judged != nil {
		t.Error(judged)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		// Not fatal: what git started is still looked for, and ended.
		t.Errorf("met with %v", err)
	}
	pid, perr := strconv.Atoi(strings.TrimSpace(w.read(pidFile)))
	if perr != nil {
		t.Fatal(perr)
	}
	for i := 0; syscall.Kill(pid, 0) == nil; i++ {
		if i == 100 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatal("what git had started is still running")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got := w.head(); got != start {
		t.Errorf("the branch is at %s", got)
	}
	if err := os.Remove(on); err != nil {
		t.Fatal(err)
	}
	if _, err := w.bring(w.bringer(), folder); err != nil {
		t.Fatal(err)
	}
	w.clean(tip)
}

// ownerReader is recorder, reading whose the temporary folder is while the
// command is wrapped: the call removes the folder before it ends.
type ownerReader struct {
	recorder
	owner *string
}

func (o ownerReader) Wrap(p Policy, argv, env []string) (Command, error) {
	raw, _ := os.ReadFile(filepath.Join(filepath.Dir(p.Temp), ownerFile))
	*o.owner = string(raw)
	return o.recorder.Wrap(p, argv, env)
}

// TestTheBundlesTemporaryFolderSaysWhoseItIs: it is made as every wrap's
// temporary folder is, so one a killed abcd leaves names its run and process.
func TestTheBundlesTemporaryFolderSaysWhoseItIs(t *testing.T) {
	w := newWorld(t)
	folder := w.make()
	w.commit("new.txt", "by the agent\n")
	var p Policy
	var env []string
	var owner string
	b := w.bringer()
	b.Fence = ownerReader{recorder: recorder{policy: &p, env: &env}, owner: &owner}
	if _, err := w.bring(b, folder); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"run":"` + filepath.Base(w.run) + `"`, fmt.Sprintf(`"pid":%d,`, os.Getpid())} {
		if !strings.Contains(owner, want) {
			t.Errorf("the folder's owner reads %q, which does not hold %s", owner, want)
		}
	}
	gone(t, filepath.Dir(p.Temp))
}
