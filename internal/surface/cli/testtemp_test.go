package cli

// The package's tests run on unix only (they read modes, owners and process
// groups through syscall), so these helpers carry no build constraint.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// pinTestUmask sets the process umask to 022 for the whole package, so a
// folder made with mode 0777 — every t.TempDir folder — comes out writable by
// its owner alone whatever umask the caller runs the tests under. The hook
// shims and the status-line trust check judge the mode of every directory a
// binary is reached through, and a fixture they should run needs folders no
// other account can write. A test that needs another umask sets it and
// restores it.
func pinTestUmask() { syscall.Umask(0o022) }

// heldTempPrefix names the folders useHeldTempBase makes.
const heldTempPrefix = "abcd-cli-test-tmp-"

// heldTempStale is how old a folder useHeldTempBase made must be before a
// later run removes it: far past the longest timeout a run of this suite is
// given, so a run still going is never touched.
const heldTempStale = 24 * time.Hour

// useHeldTempBase points TMPDIR and GOTMPDIR, the folders os.MkdirTemp and
// t.TempDir make theirs in, at a folder whose every directory up to the
// filesystem root is owned by this account or root and writable by neither its
// group nor others, when the host's are not: the hook shims run a PATH abcd
// only through such directories, and the fixtures put the binaries the shims
// run in those folders. The new folder goes in the first of XDG_CACHE_HOME
// (when it is an absolute path, on every system), the account's cache folder
// and home that reads so and lies in no git work tree: the fixtures that must
// not be inside a repository would otherwise be inside that one, which git
// finds by walking up. The caller removes the folder it
// returns when the suite ends, whether or not its tests passed. A run that
// never reaches its end — a test that panics, or one the -timeout stops —
// leaves its folder, so each run first removes the folders of this name there
// older than heldTempStale. It returns "" when the host's folders already
// read so, and an error naming every candidate and why it was passed over
// when none does.
func useHeldTempBase() (made string, err error) {
	tmp := os.TempDir()
	if tempChainHeld(tmp) {
		if g := os.Getenv("GOTMPDIR"); g == "" || tempChainHeld(g) {
			return "", nil
		}
	}
	var bases []string
	// os.UserCacheDir reads XDG_CACHE_HOME on Linux, not on macOS.
	if d := os.Getenv("XDG_CACHE_HOME"); filepath.IsAbs(d) {
		bases = append(bases, d)
	}
	if d, err := os.UserCacheDir(); err == nil && !slices.Contains(bases, d) {
		bases = append(bases, d)
	}
	if d, err := os.UserHomeDir(); err == nil {
		bases = append(bases, d)
	}
	var passed []string
	for _, b := range bases {
		if tree := enclosingWorkTree(b); tree != "" {
			passed = append(passed, b+" lies in the git work tree at "+tree)
			continue
		}
		if err := os.MkdirAll(b, 0o700); err != nil {
			passed = append(passed, b+" could not be made ("+err.Error()+")")
			continue
		}
		if !tempChainHeld(b) {
			passed = append(passed, b+" or a directory above it is not owned by this account or root and writable by no one else")
			continue
		}
		removeStaleHeldTemps(b, time.Now())
		d, err := os.MkdirTemp(b, heldTempPrefix)
		if err != nil {
			passed = append(passed, b+" took no new folder ("+err.Error()+")")
			continue
		}
		os.Setenv("TMPDIR", d)
		os.Setenv("GOTMPDIR", d)
		return d, nil
	}
	if len(bases) == 0 {
		passed = append(passed, "this account has no cache folder or home")
	}
	return "", fmt.Errorf("cli tests: the temporary folder %s, or GOTMPDIR, is not owned by this account or root and writable by no one else up to the root, and no folder to make one in passes: %s; point TMPDIR and GOTMPDIR at a folder that does, outside any git work tree",
		tmp, strings.Join(passed, "; "))
}

// enclosingWorkTree is the nearest directory at or above dir, read
// physically as far as it exists, that holds a .git entry, or "".
func enclosingWorkTree(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	for d := abs; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		if d == filepath.Dir(d) {
			return ""
		}
	}
}

// removeStaleHeldTemps removes the folders useHeldTempBase made in base that
// were last changed more than heldTempStale before now. Only a directory this
// account owns, named with heldTempPrefix, is removed.
func removeStaleHeldTemps(base string, now time.Time) {
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	uid := uint32(os.Getuid())
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), heldTempPrefix) {
			continue
		}
		p := filepath.Join(base, e.Name())
		fi, err := os.Lstat(p)
		if err != nil || !fi.IsDir() || now.Sub(fi.ModTime()) <= heldTempStale {
			continue
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); !ok || st.Uid != uid {
			continue
		}
		_ = os.RemoveAll(p)
	}
}

// tempChainHeld reports whether dir, its links resolved, and every directory
// above it is owned by this account or root and writable by neither its group
// nor others: the hook shims' reading of the directories a PATH abcd is
// reached through, for a folder the suite makes with no link inside it.
func tempChainHeld(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return false
	}
	uid := uint32(os.Getuid())
	for d := real; ; d = filepath.Dir(d) {
		fi, err := os.Lstat(d)
		if err != nil || !fi.IsDir() || fi.Mode().Perm()&0o022 != 0 {
			return false
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok || (st.Uid != uid && st.Uid != 0) {
			return false
		}
		if d == filepath.Dir(d) {
			return true
		}
	}
}

// TestRemoveStaleHeldTempsTakesOnlyOldFoldersOfItsName: the sweep removes a
// folder useHeldTempBase made that is past heldTempStale, and leaves a recent
// one, an old folder of another name and an old file of its name.
func TestRemoveStaleHeldTempsTakesOnlyOldFoldersOfItsName(t *testing.T) {
	base := t.TempDir()
	now := time.Now()
	old := now.Add(-heldTempStale - time.Hour)
	mk := func(name string, dir bool, at time.Time) string {
		p := filepath.Join(base, name)
		var err error
		if dir {
			err = os.Mkdir(p, 0o700)
		} else {
			err = os.WriteFile(p, nil, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
		return p
	}
	stale := mk(heldTempPrefix+"1", true, old)
	recent := mk(heldTempPrefix+"2", true, now)
	other := mk("abcd-other-1", true, old)
	file := mk(heldTempPrefix+"3", false, old)
	removeStaleHeldTemps(base, now)
	if _, err := os.Lstat(stale); !os.IsNotExist(err) {
		t.Errorf("the stale folder %s is still there (%v)", stale, err)
	}
	for _, p := range []string{recent, other, file} {
		if _, err := os.Lstat(p); err != nil {
			t.Errorf("%s was removed (%v); only a stale folder of the sweep's name may be", p, err)
		}
	}
}

// TestUseHeldTempBasePassesOverAGitWorkTree: when the host's temporary folder
// does not read as held, a candidate base inside a git work tree is passed
// over, so no fixture meant to stand outside a repository is made inside one;
// with every candidate passed over, the error names each and why, and no
// folder is made. A base outside any work tree is taken.
func TestUseHeldTempBasePassesOverAGitWorkTree(t *testing.T) {
	open := filepath.Join(t.TempDir(), "open")
	if err := os.Mkdir(open, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(open, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Run("every base inside a work tree", func(t *testing.T) {
		repo := t.TempDir()
		if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		home := filepath.Join(repo, "home")
		if err := os.Mkdir(home, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("HOME", home)
		t.Setenv("XDG_CACHE_HOME", "")
		t.Setenv("TMPDIR", open)
		t.Setenv("GOTMPDIR", "")
		made, err := useHeldTempBase()
		if made != "" {
			_ = os.RemoveAll(made)
			t.Fatalf("useHeldTempBase made %s inside the git work tree at %s", made, repo)
		}
		if err == nil {
			t.Fatal("useHeldTempBase found no base and said nothing")
		}
		for _, want := range []string{home, "lies in the git work tree at"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("the error does not name %q: %v", want, err)
			}
		}
	})
	t.Run("a base outside any work tree", func(t *testing.T) {
		home := filepath.Join(t.TempDir(), "home")
		if err := os.Mkdir(home, 0o755); err != nil {
			t.Fatal(err)
		}
		if tree := enclosingWorkTree(home); tree != "" {
			t.Skipf("the test's own temporary folder lies in the git work tree at %s", tree)
		}
		t.Setenv("HOME", home)
		t.Setenv("XDG_CACHE_HOME", "")
		t.Setenv("TMPDIR", open)
		t.Setenv("GOTMPDIR", "")
		made, err := useHeldTempBase()
		if made != "" {
			defer os.RemoveAll(made)
		}
		if err != nil || made == "" {
			t.Fatalf("useHeldTempBase = %q, %v; want a folder under %s", made, err, home)
		}
		if !strings.HasPrefix(physicalOrSelf(made), physicalOrSelf(home)+string(filepath.Separator)) {
			t.Fatalf("useHeldTempBase made %s, not under %s", made, home)
		}
	})
}

// TestUseHeldTempBaseTriesXDGCacheHomeFirst: an absolute XDG_CACHE_HOME is a
// base on every system, also under a HOME no folder can be made in, where
// os.UserCacheDir answers a folder below that HOME on macOS.
func TestUseHeldTempBaseTriesXDGCacheHomeFirst(t *testing.T) {
	open := filepath.Join(t.TempDir(), "open")
	if err := os.Mkdir(open, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(open, 0o777); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(t.TempDir(), "cache")
	if tree := enclosingWorkTree(cache); tree != "" {
		t.Skipf("the test's own temporary folder lies in the git work tree at %s", tree)
	}
	t.Setenv("HOME", filepath.Join(file, "home"))
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("TMPDIR", open)
	t.Setenv("GOTMPDIR", "")
	made, err := useHeldTempBase()
	if made != "" {
		defer os.RemoveAll(made)
	}
	if err != nil || made == "" {
		t.Fatalf("useHeldTempBase = %q, %v; want a folder under %s", made, err, cache)
	}
	if !strings.HasPrefix(physicalOrSelf(made), physicalOrSelf(cache)+string(filepath.Separator)) {
		t.Fatalf("useHeldTempBase made %s, not under %s", made, cache)
	}
}

// physicalOrSelf is p with its links resolved, or p when they cannot be.
func physicalOrSelf(p string) string {
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real
	}
	return p
}
