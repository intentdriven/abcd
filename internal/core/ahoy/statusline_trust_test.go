package ahoy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// trustFixture is a hermetic home with one abcd binary at <tmp>/bin/abcd that
// ~/.abcd.noindex/path-entry records, owned by the test's uid and writable by
// nobody else — the shape a documented install leaves, and the one the status
// line may run. It returns the binary's path.
func trustFixture(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	bin := filepath.Join(t.TempDir(), "bin", binName)
	writeTrustBinary(t, bin)
	recordPathEntry(t, bin)
	return bin
}

// groupHolds has every group read as holding members, or as unread when read
// is false, until the test ends (fsutil.SwapGroupMembersForTest). The status
// line admits a group write bit only when the group's sole member is its
// owner, and the groups a test's files get are the machine's: on a Linux
// account with a private group, that group is the owner alone.
func groupHolds(t *testing.T, members []uint32, read bool) {
	t.Helper()
	t.Cleanup(fsutil.SwapGroupMembersForTest(func(uint32) ([]uint32, bool) { return members, read }))
}

// groupHoldsAnother has every group hold you and one other account.
func groupHoldsAnother(t *testing.T) {
	t.Helper()
	me := uint32(os.Getuid())
	groupHolds(t, []uint32{me, me + 1}, true)
}

func writeTrustBinary(t *testing.T, bin string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// WriteFile's mode passes through the umask; pin it so the fixture says
	// exactly what each case changes.
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
}

func recordPathEntry(t *testing.T, bin string) {
	t.Helper()
	writeUserPathEntry(t, "path="+bin+"\nbinary_sha256="+strings.Repeat("a", 64)+"\n")
	if err := os.Chmod(userPathEntryPath(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// relink replaces the fixture's binary at link with a symlink to target.
func relink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// TestStatusLineEntryTrust pins the checks the status line's wired binary must
// pass — the ones the plugin's hook shims apply before they run a PATH abcd
// (hooks/hooks.json), plus the plugin cache's versioned directory, which the
// next plugin update deletes. Each refusal names its reason.
func TestStatusLineEntryTrust(t *testing.T) {
	// The group of every file here holds an account besides you, so a group
	// write bit below is refused wherever the test runs (groupHolds).
	groupHoldsAnother(t)
	t.Run("the recorded install passes", func(t *testing.T) {
		bin := trustFixture(t)
		if ok, reason := statusLineEntryTrust(bin); !ok {
			t.Errorf("the recorded, owned install was refused: %s", reason)
		}
	})

	cases := []struct {
		name string
		// arrange returns the path to judge, after changing the fixture.
		arrange func(t *testing.T, bin string) string
		reason  string
	}{
		{"a relative path", func(*testing.T, string) string { return "abcd" }, "not an absolute path"},
		{"a binary that is gone", func(t *testing.T, bin string) string {
			if err := os.Remove(bin); err != nil {
				t.Fatal(err)
			}
			return bin
		}, "does not exist"},
		{"a binary path-entry does not record", func(t *testing.T, bin string) string {
			other := filepath.Join(filepath.Dir(bin), "abcd-darwin-arm64")
			writeTrustBinary(t, other)
			return other
		}, "path-entry does not record it"},
		{"no path-entry record at all", func(t *testing.T, bin string) string {
			if err := os.Remove(userPathEntryPath()); err != nil {
				t.Fatal(err)
			}
			return bin
		}, "path-entry records no abcd install"},
		{"a world-writable directory", func(t *testing.T, bin string) string {
			if err := os.Chmod(filepath.Dir(bin), 0o777); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(filepath.Dir(bin), 0o755) })
			return bin
		}, "its directory is world-writable"},
		{"a world-writable binary", func(t *testing.T, bin string) string {
			if err := os.Chmod(bin, 0o757); err != nil {
				t.Fatal(err)
			}
			return bin
		}, "the binary itself is world-writable"},
		{"a group-writable binary", func(t *testing.T, bin string) string {
			if err := os.Chmod(bin, 0o775); err != nil {
				t.Fatal(err)
			}
			return bin
		}, "writable by your group"},
		{"a binary another account owns", func(t *testing.T, bin string) string {
			ownPathAs(t, bin, uint32(os.Getuid())+1)
			return bin
		}, "not owned by you"},
		{"a binary inside the working tree", func(t *testing.T, _ string) string {
			repo := t.TempDir()
			if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
				t.Fatal(err)
			}
			inTree := filepath.Join(repo, "bin", binName)
			writeTrustBinary(t, inTree)
			recordPathEntry(t, inTree)
			sub := filepath.Join(repo, "internal")
			if err := os.Mkdir(sub, 0o755); err != nil {
				t.Fatal(err)
			}
			t.Chdir(sub)
			return inTree
		}, "inside the working tree"},
		{"the plugin cache's versioned directory", func(t *testing.T, _ string) string {
			cached := filepath.Join(os.Getenv("HOME"), ".claude", "plugins", "cache", "intentdriven", "abcd", "0.12.0", binName)
			writeTrustBinary(t, cached)
			recordPathEntry(t, cached)
			return cached
		}, "versioned directory"},
		{"a link into the plugin cache's versioned directory", func(t *testing.T, bin string) string {
			cached := filepath.Join(os.Getenv("HOME"), ".claude", "plugins", "cache", "intentdriven", "abcd", "0123456789ab", binName)
			writeTrustBinary(t, cached)
			if err := os.Remove(bin); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(cached, bin); err != nil {
				t.Fatal(err)
			}
			return bin
		}, "versioned directory"},
		// The recorded entry may be a link (binTargetOwnedSymlink), and
		// whoever can write the directory its TARGET sits in chooses what the
		// line runs as surely as whoever can write the link's own directory.
		{"a link into a world-writable directory", func(t *testing.T, bin string) string {
			open := t.TempDir()
			if err := os.Chmod(open, 0o777); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(open, 0o700) })
			target := filepath.Join(open, binName)
			writeTrustBinary(t, target)
			relink(t, target, bin)
			return bin
		}, "world-writable"},
		{"a link into a working tree", func(t *testing.T, bin string) string {
			repo := t.TempDir()
			if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(repo, "bin", binName)
			writeTrustBinary(t, target)
			relink(t, target, bin)
			t.Chdir(repo)
			return bin
		}, "inside the working tree"},
		// A directory is held to the binary's own standard: writable by its
		// owner alone. A group-writable /usr/local/bin (root:admin 0775) lets
		// every admin replace what the line runs.
		{"a group-writable directory", func(t *testing.T, bin string) string {
			if err := os.Chmod(filepath.Dir(bin), 0o775); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(filepath.Dir(bin), 0o755) })
			return bin
		}, "writable by its group"},
		{"a link into a group-writable directory", func(t *testing.T, bin string) string {
			shared := t.TempDir()
			if err := os.Chmod(shared, 0o775); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(shared, binName)
			writeTrustBinary(t, target)
			relink(t, target, bin)
			return bin
		}, "writable by its group"},
		{"a directory another account owns", func(t *testing.T, bin string) string {
			ownPathAs(t, filepath.Dir(bin), uint32(os.Getuid())+1)
			return bin
		}, "owned by another account"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bin := trustFixture(t)
			p := tc.arrange(t, bin)
			ok, reason := statusLineEntryTrust(p)
			if ok {
				t.Fatalf("statusLineEntryTrust(%s) passed; want a refusal naming %q", p, tc.reason)
			}
			if !strings.Contains(reason, tc.reason) {
				t.Errorf("reason = %q, want it to name %q", reason, tc.reason)
			}
			if home := os.Getenv("HOME"); strings.Contains(reason, home) {
				t.Errorf("reason carries the home path: %q", reason)
			}
		})
	}
}

// ownPathAs makes the owner lookup report uid for p alone, so a test can stand
// a file or directory in for one root or another account owns; every other
// path keeps its real owner.
func ownPathAs(t *testing.T, p string, uid uint32) {
	t.Helper()
	want := resolvePath(p)
	restore := fsutil.SwapOwnerUIDForTest(func(q string) (uint32, error) {
		if resolvePath(q) == want {
			return uid, nil
		}
		return fsutil.OwnerUID(q)
	})
	t.Cleanup(restore)
}

// TestStatusLineEntryTrustDirectoryStandard: every directory the entry is
// reached through is held to the binary's standard — no other write bit, and
// no group write bit unless the group is its owner alone — and may be owned by
// the caller or by root, so ~/.local/bin (yours, 0755) and a system directory
// (root, 0755) are admitted while a group-writable /usr/local/bin (root:admin
// 0775) is not. Each directory refusal names the remedy.
func TestStatusLineEntryTrustDirectoryStandard(t *testing.T) {
	// The group of every file here holds an account besides you, so a group
	// write bit below is refused wherever the test runs (groupHolds).
	groupHoldsAnother(t)
	t.Run("a 0755 directory you own is admitted", func(t *testing.T) {
		bin := trustFixture(t)
		if err := os.Chmod(filepath.Dir(bin), 0o755); err != nil {
			t.Fatal(err)
		}
		if ok, reason := statusLineEntryTrust(bin); !ok {
			t.Errorf("a 0755 directory was refused: %s", reason)
		}
	})
	t.Run("a 0755 directory root owns is admitted", func(t *testing.T) {
		bin := trustFixture(t)
		if err := os.Chmod(filepath.Dir(bin), 0o755); err != nil {
			t.Fatal(err)
		}
		ownPathAs(t, filepath.Dir(bin), 0)
		if ok, reason := statusLineEntryTrust(bin); !ok {
			t.Errorf("a root-owned 0755 directory was refused: %s", reason)
		}
	})
	for _, tc := range []struct {
		name string
		mode os.FileMode
		uid  func() uint32
	}{
		{"a 0775 directory root owns", 0o775, func() uint32 { return 0 }},
		{"a 0775 directory you own", 0o775, func() uint32 { return uint32(os.Getuid()) }},
		{"a 0777 directory", 0o777, func() uint32 { return uint32(os.Getuid()) }},
		{"a 0755 directory another account owns", 0o755, func() uint32 { return uint32(os.Getuid()) + 1 }},
	} {
		t.Run(tc.name+" is refused with the remedy", func(t *testing.T) {
			bin := trustFixture(t)
			dir := filepath.Dir(bin)
			if err := os.Chmod(dir, tc.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			ownPathAs(t, dir, tc.uid())
			ok, reason := statusLineEntryTrust(bin)
			if ok {
				t.Fatalf("statusLineEntryTrust passed a %04o directory owned by uid %d", uint32(tc.mode), tc.uid())
			}
			for _, want := range []string{"its directory", "~/.local/bin", "`abcd ahoy install`"} {
				if !strings.Contains(reason, want) {
					t.Errorf("reason = %q, want it to name %q", reason, want)
				}
			}
		})
	}
}

// TestStatusLineEntryTrustSparesASessionStartedInHome: the working-tree check
// bounds at the git checkout the session stands in. A session started in the
// home folder, which is no checkout, has no working tree for ~/.local/bin to
// sit inside, so the documented install is not refused for where the session
// happened to open.
func TestStatusLineEntryTrustSparesASessionStartedInHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	bin := filepath.Join(home, ".local", "bin", binName)
	writeTrustBinary(t, bin)
	recordPathEntry(t, bin)
	t.Chdir(home)
	if ok, reason := statusLineEntryTrust(bin); !ok {
		t.Errorf("the documented install was refused from a session in the home folder: %s", reason)
	}
	// A home folder that is itself a dotfiles checkout is still the person's
	// own home, not a project that could plant a binary in ~/.local/bin.
	if err := os.Mkdir(filepath.Join(home, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if ok, reason := statusLineEntryTrust(bin); !ok {
		t.Errorf("the documented install was refused because the home folder is a checkout: %s", reason)
	}
}

// TestStatusLineEntryTrustJudgesEveryLinkInAChain: a recorded entry reached
// through a chain of links is judged hop by hop. Whoever can write the
// directory a MIDDLE link sits in can repoint that link and choose what the
// line runs, as surely as for the first link or the final target
// (iss-2610050844241683). The example from the record: ~/.local/bin/abcd links
// to a link in a group-writable /opt/homebrew/bin, which links to the real
// binary.
func TestStatusLineEntryTrustJudgesEveryLinkInAChain(t *testing.T) {
	// The group of every file here holds an account besides you, so a group
	// write bit below is refused wherever the test runs (groupHolds).
	groupHoldsAnother(t)
	// chain makes bin a link to a link at <midDir>/abcd, which links to a
	// binary in a directory that passes on its own.
	chain := func(t *testing.T, bin, midDir string) {
		t.Helper()
		real := filepath.Join(t.TempDir(), "real", binName)
		writeTrustBinary(t, real)
		if err := os.MkdirAll(midDir, 0o755); err != nil {
			t.Fatal(err)
		}
		mid := filepath.Join(midDir, binName)
		if err := os.Symlink(real, mid); err != nil {
			t.Fatal(err)
		}
		relink(t, mid, bin)
	}

	t.Run("a chain through directories that pass is admitted", func(t *testing.T) {
		bin := trustFixture(t)
		chain(t, bin, filepath.Join(t.TempDir(), "mid"))
		if ok, reason := statusLineEntryTrust(bin); !ok {
			t.Errorf("a two-link chain through owned 0755 directories was refused: %s", reason)
		}
	})
	t.Run("a middle link in a group-writable directory is refused", func(t *testing.T) {
		bin := trustFixture(t)
		midDir := filepath.Join(t.TempDir(), "mid")
		chain(t, bin, midDir)
		if err := os.Chmod(midDir, 0o775); err != nil {
			t.Fatal(err)
		}
		ok, reason := statusLineEntryTrust(bin)
		if ok {
			t.Fatal("a middle link in a group-writable directory was admitted")
		}
		if !strings.Contains(reason, "writable by its group") {
			t.Errorf("reason = %q, want it to name the group-writable directory", reason)
		}
	})
	t.Run("a middle link inside the working tree is refused", func(t *testing.T) {
		bin := trustFixture(t)
		repo := t.TempDir()
		if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		chain(t, bin, filepath.Join(repo, "bin"))
		t.Chdir(repo)
		ok, reason := statusLineEntryTrust(bin)
		if ok {
			t.Fatal("a middle link inside the working tree was admitted")
		}
		if !strings.Contains(reason, "inside the working tree") {
			t.Errorf("reason = %q, want it to name the working tree", reason)
		}
	})
	t.Run("a middle link another account's directory holds is refused", func(t *testing.T) {
		bin := trustFixture(t)
		midDir := filepath.Join(t.TempDir(), "mid")
		chain(t, bin, midDir)
		ownPathAs(t, midDir, uint32(os.Getuid())+1)
		ok, reason := statusLineEntryTrust(bin)
		if ok {
			t.Fatal("a middle link in another account's directory was admitted")
		}
		if !strings.Contains(reason, "owned by another account") {
			t.Errorf("reason = %q, want it to name the other account", reason)
		}
	})
	t.Run("a relative middle link is resolved against its own directory", func(t *testing.T) {
		bin := trustFixture(t)
		base := t.TempDir()
		real := filepath.Join(base, "real", binName)
		writeTrustBinary(t, real)
		midDir := filepath.Join(base, "mid")
		if err := os.Mkdir(midDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join("..", "real", binName), filepath.Join(midDir, binName)); err != nil {
			t.Fatal(err)
		}
		relink(t, filepath.Join(midDir, binName), bin)
		if ok, reason := statusLineEntryTrust(bin); !ok {
			t.Fatalf("a relative middle link through passing directories was refused: %s", reason)
		}
		if err := os.Chmod(midDir, 0o775); err != nil {
			t.Fatal(err)
		}
		if ok, _ := statusLineEntryTrust(bin); ok {
			t.Fatal("a relative middle link in a group-writable directory was admitted")
		}
	})
	t.Run("a chain longer than the bound is refused", func(t *testing.T) {
		bin := trustFixture(t)
		base := t.TempDir()
		next := filepath.Join(base, "real", binName)
		writeTrustBinary(t, next)
		for i := 0; i < maxStatusLineLinks; i++ {
			link := filepath.Join(base, "hop"+string(rune('a'+i)), binName)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(next, link); err != nil {
				t.Fatal(err)
			}
			next = link
		}
		// bin itself is one more link, so the chain is one past the bound.
		relink(t, next, bin)
		ok, reason := statusLineEntryTrust(bin)
		if ok {
			t.Fatalf("a chain of %d links was admitted", maxStatusLineLinks+1)
		}
		if !strings.Contains(reason, "links") {
			t.Errorf("reason = %q, want it to name the chain of links", reason)
		}
	})
}

// TestStatusLineEntryTrustJudgesEveryDirectoryUpToTheRoot: every directory
// from the one holding the entry, each link on the way and the binary up to
// the filesystem root is judged, and, for a directory link on the way, the
// directories above the link and above its target. A directory there that is
// writable by its group or by every account, a sticky one included, or that
// another account owns, is refused, and the refusal names it.
func TestStatusLineEntryTrustJudgesEveryDirectoryUpToTheRoot(t *testing.T) {
	// The group of every file here holds an account besides you, so a group
	// write bit below is refused wherever the test runs (groupHolds).
	groupHoldsAnother(t)
	// mkdirs makes each directory with mode 0755, whatever the umask.
	mkdirs := func(t *testing.T, dirs ...string) {
		t.Helper()
		for _, d := range dirs {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	chmod := func(t *testing.T, dir string, mode os.FileMode) {
		t.Helper()
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Lstat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != mode.Perm() || fi.Mode()&os.ModeSticky != mode&os.ModeSticky {
			t.Fatalf("%s has mode %v after chmod, want %v", dir, fi.Mode(), mode)
		}
	}
	// installAt puts the binary at bin, 0755 folder and all, and has
	// path-entry record it as the install.
	installAt := func(t *testing.T, bin string) string {
		t.Helper()
		mkdirs(t, filepath.Dir(bin))
		writeTrustBinary(t, bin)
		recordPathEntry(t, bin)
		return bin
	}

	refused := []struct {
		name string
		// arrange returns the path to judge and the directory the refusal
		// must name.
		arrange func(t *testing.T, base string) (entry, open string)
		reason  string
	}{
		{"a group-writable directory above the install folder", func(t *testing.T, base string) (string, string) {
			bin := installAt(t, filepath.Join(base, "opt", "bin", binName))
			chmod(t, filepath.Join(base, "opt"), 0o775)
			return bin, filepath.Join(base, "opt")
		}, "writable by its group"},
		{"a world-writable directory above the install folder", func(t *testing.T, base string) (string, string) {
			bin := installAt(t, filepath.Join(base, "opt", "bin", binName))
			chmod(t, filepath.Join(base, "opt"), 0o777)
			return bin, filepath.Join(base, "opt")
		}, "world-writable"},
		// The sticky bit (as /tmp carries) keeps another account from
		// renaming an entry it does not own, but the standard is the page's:
		// writable by neither the group nor every account, with no exception.
		{"a sticky world-writable directory above the install folder", func(t *testing.T, base string) (string, string) {
			bin := installAt(t, filepath.Join(base, "shared", "bin", binName))
			chmod(t, filepath.Join(base, "shared"), 0o777|os.ModeSticky)
			return bin, filepath.Join(base, "shared")
		}, "world-writable"},
		{"a group-writable directory two levels above the install folder", func(t *testing.T, base string) (string, string) {
			bin := installAt(t, filepath.Join(base, "srv", "opt", "bin", binName))
			chmod(t, filepath.Join(base, "srv"), 0o775)
			return bin, filepath.Join(base, "srv")
		}, "writable by its group"},
		{"a directory above the install folder that another account owns", func(t *testing.T, base string) (string, string) {
			bin := installAt(t, filepath.Join(base, "opt", "bin", binName))
			ownPathAs(t, filepath.Join(base, "opt"), uint32(os.Getuid())+1)
			return bin, filepath.Join(base, "opt")
		}, "owned by another account"},
		// The recorded entry links to a link whose own folder is 0755 and
		// yours, inside a folder every account can write.
		{"a world-writable directory above a link hop's directory", func(t *testing.T, base string) (string, string) {
			bin := installAt(t, filepath.Join(base, "home", ".local", "bin", binName))
			real := filepath.Join(base, "store", binName)
			mkdirs(t, filepath.Dir(real))
			writeTrustBinary(t, real)
			mid := filepath.Join(base, "up", "mid", binName)
			mkdirs(t, filepath.Dir(mid))
			if err := os.Symlink(real, mid); err != nil {
				t.Fatal(err)
			}
			relink(t, mid, bin)
			chmod(t, filepath.Join(base, "up"), 0o777)
			return bin, filepath.Join(base, "up")
		}, "world-writable"},
		{"a group-writable directory above the binary a link leads to", func(t *testing.T, base string) (string, string) {
			bin := installAt(t, filepath.Join(base, "home", ".local", "bin", binName))
			real := filepath.Join(base, "cellar", "abcd", "1.0", binName)
			mkdirs(t, filepath.Dir(real))
			writeTrustBinary(t, real)
			relink(t, real, bin)
			chmod(t, filepath.Join(base, "cellar"), 0o775)
			return bin, filepath.Join(base, "cellar")
		}, "writable by its group"},
		// A directory link on the way: ~/.local is a link into a store whose
		// own parent is group-writable. The entry's path as written never
		// names that parent; the walk reaches it through the link.
		{"a group-writable directory above a directory link's target", func(t *testing.T, base string) (string, string) {
			mkdirs(t, filepath.Join(base, "home"), filepath.Join(base, "shared", "real", "bin"))
			writeTrustBinary(t, filepath.Join(base, "shared", "real", "bin", binName))
			if err := os.Symlink(filepath.Join(base, "shared", "real"), filepath.Join(base, "home", ".local")); err != nil {
				t.Fatal(err)
			}
			entry := filepath.Join(base, "home", ".local", "bin", binName)
			recordPathEntry(t, entry)
			chmod(t, filepath.Join(base, "shared"), 0o775)
			return entry, filepath.Join(base, "shared")
		}, "writable by its group"},
		{"a world-writable directory holding a directory link", func(t *testing.T, base string) (string, string) {
			mkdirs(t, filepath.Join(base, "open"), filepath.Join(base, "clean", "bin"))
			writeTrustBinary(t, filepath.Join(base, "clean", "bin", binName))
			if err := os.Symlink(filepath.Join(base, "clean"), filepath.Join(base, "open", "lnk")); err != nil {
				t.Fatal(err)
			}
			entry := filepath.Join(base, "open", "lnk", "bin", binName)
			recordPathEntry(t, entry)
			chmod(t, filepath.Join(base, "open"), 0o777)
			return entry, filepath.Join(base, "open")
		}, "world-writable"},
	}
	for _, tc := range refused {
		t.Run(tc.name+" is refused, naming it", func(t *testing.T) {
			trustFixture(t)
			entry, open := tc.arrange(t, t.TempDir())
			ok, reason := statusLineEntryTrust(entry)
			if ok {
				t.Fatalf("statusLineEntryTrust(%s) passed with %s above it; want a refusal naming that directory", entry, open)
			}
			for _, want := range []string{resolvePath(open), tc.reason, "`abcd ahoy install`"} {
				if !strings.Contains(reason, want) {
					t.Errorf("reason = %q, want it to name %q", reason, want)
				}
			}
			if home := os.Getenv("HOME"); strings.Contains(reason, home) {
				t.Errorf("reason carries the home path: %q", reason)
			}
		})
	}

	admitted := []struct {
		name    string
		arrange func(t *testing.T, base string) string
	}{
		{"every directory on the way clean", func(t *testing.T, base string) string {
			return installAt(t, filepath.Join(base, "srv", "opt", "bin", binName))
		}},
		{"a chain whose every directory is clean", func(t *testing.T, base string) string {
			bin := installAt(t, filepath.Join(base, "home", ".local", "bin", binName))
			real := filepath.Join(base, "cellar", "abcd", "1.0", binName)
			mkdirs(t, filepath.Dir(real))
			writeTrustBinary(t, real)
			relink(t, real, bin)
			return bin
		}},
		{"a directory link through clean directories", func(t *testing.T, base string) string {
			mkdirs(t, filepath.Join(base, "home"), filepath.Join(base, "store", "real", "bin"))
			writeTrustBinary(t, filepath.Join(base, "store", "real", "bin", binName))
			if err := os.Symlink(filepath.Join("..", "store", "real"), filepath.Join(base, "home", ".local")); err != nil {
				t.Fatal(err)
			}
			entry := filepath.Join(base, "home", ".local", "bin", binName)
			recordPathEntry(t, entry)
			return entry
		}},
	}
	for _, tc := range admitted {
		t.Run(tc.name+" is admitted", func(t *testing.T) {
			trustFixture(t)
			entry := tc.arrange(t, t.TempDir())
			if ok, reason := statusLineEntryTrust(entry); !ok {
				t.Errorf("statusLineEntryTrust(%s) refused an install every directory of which is clean: %s", entry, reason)
			}
		})
	}
}
