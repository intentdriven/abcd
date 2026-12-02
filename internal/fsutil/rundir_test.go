package fsutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCreateRunDirRefusesASymlinkedAncestor: a link at any level of the chain —
// not only the leaf — is refused, and nothing is created at its target.
func TestCreateRunDirRefusesASymlinkedAncestor(t *testing.T) {
	for _, level := range []string{".abcd", ".abcd/.work.local", ".abcd/.work.local/logs"} {
		t.Run(level, func(t *testing.T) {
			base, elsewhere := t.TempDir(), t.TempDir()
			link := filepath.Join(base, filepath.FromSlash(level))
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, link); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			_, err := CreateRunDir(base, ".abcd/.work.local/logs/memory", "lint-x", 0o755)
			if !errors.Is(err, ErrNotRealDir) {
				t.Fatalf("CreateRunDir through a symlinked %s = %v, want ErrNotRealDir", level, err)
			}
			if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
				t.Errorf("created %d entr(y|ies) through the symlink", len(entries))
			}
		})
	}
}

// TestCreateRunDirCreatesAFreshDirectoryPerRun is the ordinary path: the chain
// is created, and a second run with the same name gets name-001 rather than
// sharing the first run's directory.
func TestCreateRunDirCreatesAFreshDirectoryPerRun(t *testing.T) {
	base := t.TempDir()
	first, err := CreateRunDir(base, ".abcd/.work.local/logs/memory", "lint-x", 0o755)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	second, err := CreateRunDir(base, ".abcd/.work.local/logs/memory", "lint-x", 0o755)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if filepath.Base(first) != "lint-x" || filepath.Base(second) != "lint-x-001" {
		t.Errorf("run directories = %s, %s; want lint-x, lint-x-001", filepath.Base(first), filepath.Base(second))
	}
	for _, d := range []string{first, second} {
		if !IsRealDir(d) {
			t.Errorf("%s is not a real directory", d)
		}
	}
}

// TestCreateRunDirRefusesANameThatIsAPath keeps the run directory one level
// deep: a name carrying a separator or a traversal is refused before anything
// under the proved chain is created.
func TestCreateRunDirRefusesANameThatIsAPath(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"a/b", "..", "../x", ""} {
		if _, err := CreateRunDir(base, "logs", name, 0o755); !errors.Is(err, os.ErrInvalid) {
			t.Errorf("CreateRunDir(name=%q) = %v, want os.ErrInvalid", name, err)
		}
	}
}

// TestOpenRealDirRefusesALink: the write handle is opened on a real directory
// only, so a run directory swapped for a link is refused rather than written
// through.
func TestOpenRealDirRefusesALink(t *testing.T) {
	base, elsewhere := t.TempDir(), t.TempDir()
	link := filepath.Join(base, "run")
	if err := os.Symlink(elsewhere, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := OpenRealDir(link); !errors.Is(err, ErrNotRealDir) {
		t.Fatalf("OpenRealDir(link) = %v, want ErrNotRealDir", err)
	}
	root, err := OpenRealDir(base)
	if err != nil {
		t.Fatalf("OpenRealDir(real) = %v", err)
	}
	root.Close()
}

// TestOpenRealDirRefusesALevelSwappedForALinkBeforeItOpens: the proof and the
// open are two steps, and the open follows links, so the leaf or a level above
// it swapped for a link between them would carry the handle into the directory
// the link names. The handle is held to the directory the proof saw instead.
func TestOpenRealDirRefusesALevelSwappedForALinkBeforeItOpens(t *testing.T) {
	for _, level := range []string{"tier/logs", "tier"} {
		t.Run(level, func(t *testing.T) {
			base, elsewhere := t.TempDir(), t.TempDir()
			dir := filepath.Join(base, "tier", "logs")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			// The link names a directory with the same shape, so the open succeeds.
			if err := os.MkdirAll(filepath.Join(elsewhere, "logs"), 0o700); err != nil {
				t.Fatal(err)
			}
			swapped := filepath.Join(base, filepath.FromSlash(level))
			target := elsewhere
			if level == "tier/logs" {
				target = filepath.Join(elsewhere, "logs")
			}
			was := beforeRealDirOpen
			t.Cleanup(func() { beforeRealDirOpen = was })
			beforeRealDirOpen = func(string) {
				if err := os.Rename(swapped, swapped+".moved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, swapped); err != nil {
					t.Fatal(err)
				}
			}
			root, err := OpenRealDir(dir)
			if err == nil {
				root.Close()
				t.Fatalf("OpenRealDir opened %s after it was swapped for a link", level)
			}
			if !errors.Is(err, ErrNotRealDir) {
				t.Fatalf("OpenRealDir = %v, want ErrNotRealDir", err)
			}
		})
	}
}

// localLogs is the local tier's log directory, the walk the tests below open.
const localLogs = ".abcd/.work.local/logs"

// sameShape makes, under target, what stands below level in localLogs, so a
// walk that follows a link at level to target finds the leaf there.
func sameShape(t *testing.T, level, target string) {
	t.Helper()
	below := strings.TrimPrefix(strings.TrimPrefix(localLogs, level), "/")
	if err := os.MkdirAll(filepath.Join(target, filepath.FromSlash(below)), 0o700); err != nil {
		t.Fatal(err)
	}
}

// swapForLink moves the directory at path aside and stands a link to target in
// its place, as a racer would.
func swapForLink(t *testing.T, path, target string) {
	t.Helper()
	if err := os.Rename(path, path+".moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

// TestOpenRealDirInRefusesALevelSwappedForALinkBeforeTheOpen: a caller proves
// every level real and then opens the leaf, and a level above the leaf swapped
// in between for a link to a directory of the same shape takes a walk that
// follows links to the link's target, where the leaf proved real and the open
// agree. The walk down from the base follows no link, so the swap is refused at
// the level swapped, and so is the leaf swapped the same way.
func TestOpenRealDirInRefusesALevelSwappedForALinkBeforeTheOpen(t *testing.T) {
	for _, level := range []string{".abcd", ".abcd/.work.local", localLogs} {
		t.Run(level, func(t *testing.T) {
			base, elsewhere := t.TempDir(), t.TempDir()
			if err := EnsureRealDirAll(base, localLogs, 0o700); err != nil {
				t.Fatal(err)
			}
			sameShape(t, level, elsewhere)
			swapped := filepath.Join(base, filepath.FromSlash(level))
			swapForLink(t, swapped, elsewhere)
			root, err := OpenRealDirIn(base, localLogs)
			if err == nil {
				root.Close()
				t.Fatalf("the walk opened %s through a link at %s", localLogs, level)
			}
			var pe *os.PathError
			if !errors.Is(err, ErrNotRealDir) || !errors.As(err, &pe) || pe.Path != swapped {
				t.Fatalf("OpenRealDirIn = %v, want ErrNotRealDir naming %s", err, swapped)
			}
		})
	}
}

// TestOpenRealDirInRefusesALevelSwappedBetweenItsLstatAndItsOpen: each level is
// judged and then opened, two steps, and a level swapped for a link between them
// is refused whether the link leaves the base, which the open inside the level
// above will not follow, or stays inside it, which that open follows.
func TestOpenRealDirInRefusesALevelSwappedBetweenItsLstatAndItsOpen(t *testing.T) {
	for _, level := range []string{".abcd", ".abcd/.work.local", localLogs} {
		for _, inside := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s inside %v", level, inside), func(t *testing.T) {
				base := t.TempDir()
				if err := EnsureRealDirAll(base, localLogs, 0o700); err != nil {
					t.Fatal(err)
				}
				swapped := filepath.Join(base, filepath.FromSlash(level))
				target := t.TempDir()
				if inside {
					// A relative link, so it stays inside the base for an open
					// inside the level above.
					target = filepath.Join(base, "same-shape")
				}
				sameShape(t, level, target)
				link := target
				if inside {
					rel, err := filepath.Rel(filepath.Dir(swapped), target)
					if err != nil {
						t.Fatal(err)
					}
					link = rel
				}
				was := beforeRealDirOpen
				t.Cleanup(func() { beforeRealDirOpen = was })
				beforeRealDirOpen = func(dir string) {
					if dir == swapped {
						swapForLink(t, swapped, link)
					}
				}
				root, err := OpenRealDirIn(base, localLogs)
				if err == nil {
					root.Close()
					t.Fatalf("the walk opened %s after %s was swapped for a link", localLogs, level)
				}
				if !errors.Is(err, ErrNotRealDir) {
					t.Fatalf("OpenRealDirIn = %v, want ErrNotRealDir", err)
				}
			})
		}
	}
}

// TestOpenRealDirInOpensTheDirectoryAtRel: every level a real directory, the
// handle is the leaf; an absent level is refused as OpenRealDir refuses one, and
// a rel that is not a clean relative path is refused before anything is opened.
func TestOpenRealDirInOpensTheDirectoryAtRel(t *testing.T) {
	base := t.TempDir()
	if err := EnsureRealDirAll(base, "a/b", 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := OpenRealDirIn(base, "a/b")
	if err != nil {
		t.Fatalf("OpenRealDirIn(a/b) = %v", err)
	}
	f, err := root.Create("f")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	root.Close()
	if _, err := os.Stat(filepath.Join(base, "a", "b", "f")); err != nil {
		t.Fatalf("the write did not land in the leaf: %v", err)
	}
	if _, err := OpenRealDirIn(base, "a/c"); !errors.Is(err, ErrNotRealDir) {
		t.Errorf("OpenRealDirIn(absent) = %v, want ErrNotRealDir", err)
	}
	for _, rel := range []string{"", ".", "..", "../a", "/a", "a/../a/b", "a//b"} {
		if _, err := OpenRealDirIn(base, rel); !errors.Is(err, os.ErrInvalid) {
			t.Errorf("OpenRealDirIn(%q) = %v, want os.ErrInvalid", rel, err)
		}
	}
}
