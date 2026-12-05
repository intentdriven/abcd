package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The PATH rung's reading of the directories a PATH abcd is reached through:
// the path to the entry, and to each link on the way to the binary, is read
// one part at a time from the filesystem root, following a folder link by
// reading its target the same way, so every directory it stands in, the one
// holding a folder link and those above that link's target included, is owned
// by you or root, writable by neither its group nor others whether or not it
// carries the sticky bit, and outside the working tree; a ".." straight after
// a folder link whose target lies elsewhere is refused; at most four file
// links are followed; and the binary is a regular file you own that neither
// its group nor others can write. The status-line trust check reads the path
// the same way (internal/core/ahoy) and holds the same bar, except that it
// admits a group its owner alone belongs to, which sh cannot read portably,
// so the rung is the stricter of the two.
const (
	pathRefusalGroupDirectory   = "its directory is writable by its group"
	pathRefusalUnownedDirectory = "its directory is not owned by you or root"
	pathRefusalUnreadDirectory  = "its directory could not be examined"
	// pathRefusalOnTheWay begins the refusal of a directory above the one
	// holding the entry, or on the way through a link; the directory and
	// what it failed follow.
	pathRefusalOnTheWay        = "a directory it is reached through, "
	pathRefusalLinkIntoTheTree = "a link on its way leads inside the working tree"
	// pathRefusalInTheTree ends the refusal of a directory on the way that
	// lies inside the working tree, after pathRefusalOnTheWay and its name.
	pathRefusalInTheTree    = ", is inside the working tree"
	pathRefusalTooManyLinks = "it is reached through more than 4 links"
	pathRefusalUnreadLink   = "a link on its way could not be read"
	pathRefusalUnreadBinary = "it could not be examined"
	pathRefusalNotAFile     = "it is not a regular file"
	pathRefusalGroupBinary  = "the binary itself is writable by its group"
	pathRefusalBinaryOwner  = "the binary itself is not owned by you"
	// pathRefusalACLDirectory and pathRefusalACLBinary are the refusals, on
	// macOS, of an access-control list whose allow entry lets an account other
	// than the owner write; a directory above the entry is named after
	// pathRefusalOnTheWay and ends with pathRefusalACL.
	pathRefusalACLDirectory = "its directory" + pathRefusalACL
	pathRefusalACLBinary    = "the binary itself" + pathRefusalACL
	pathRefusalACL          = " lets another account write to it through its access-control list"
)

// pathRungDir makes dir and every missing directory above it with mode 0755,
// whatever the umask, and returns dir.
func pathRungDir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// pathRungChmod sets dir's mode, the sticky bit included, and fails the test
// if the filesystem did not keep it.
func pathRungChmod(t *testing.T, dir string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(dir, mode); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode() & (os.ModePerm | os.ModeSticky); got != mode {
		t.Skipf("the filesystem kept mode %v on %s, not %v", got, dir, mode)
	}
}

// pathRungLink makes a symlink at link naming target, with link's directory.
func pathRungLink(t *testing.T, target, link string) {
	t.Helper()
	pathRungDir(t, filepath.Dir(link))
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// physical is dir with every link in it resolved, the spelling the shim names
// a directory by.
func physical(t *testing.T, dir string) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// runRecordedPathBinary runs the hook with the plugin root's binary missing,
// pathDir first on PATH and a fresh home whose path-entry records pathDir's
// abcd, from a working directory of its own.
func runRecordedPathBinary(t *testing.T, h binaryHook, pathDir string) (root, stdout, stderr string, code int) {
	t.Helper()
	return runRecordedPathBinaryIn(t, h, pathDir, t.TempDir())
}

// runRecordedPathBinaryIn is runRecordedPathBinary from the working directory
// work. The record names pathDir's abcd as PATH spells it, a "." or ".."
// included, since the rung matches the record against that spelling.
func runRecordedPathBinaryIn(t *testing.T, h binaryHook, pathDir, work string) (root, stdout, stderr string, code int) {
	t.Helper()
	root = hookRoot(t, failingBootstrap, false)
	home := t.TempDir()
	writeHookPathEntry(t, home, pathDir+"/abcd")
	stdout, stderr, code = hookRunHome(t, h.event, root, pathDir, work, home)
	return root, stdout, stderr, code
}

// TestBinaryHooksJudgeEveryDirectoryUpToTheRoot: a recorded PATH abcd runs
// only when every directory its path is read through, from the filesystem
// root to the one holding it and to the one holding each link on the way, is
// owned by you or root and writable by neither its group nor others, the
// sticky bit included. A folder link brings in the directory holding it and
// those above its target, wherever the link sits: in the path PATH gives, or
// in the target of another folder link. A directory that fails is named, so
// the person can go and look at it.
func TestBinaryHooksJudgeEveryDirectoryUpToTheRoot(t *testing.T) {
	cases := []struct {
		name string
		// arrange lays the tree out under base and returns the PATH
		// directory and the directory the refusal names ("" for none).
		arrange func(t *testing.T, base string) (pathDir, named string)
		reason  string
	}{
		{"a group-writable directory two levels above the entry", func(t *testing.T, base string) (string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "up", "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, filepath.Join(base, "up"), 0o775)
			return pathDir, filepath.Join(base, "up")
		}, "is writable by its group"},
		{"a 0755 directory under a world-writable parent", func(t *testing.T, base string) (string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "open", "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, filepath.Join(base, "open"), 0o777)
			return pathDir, filepath.Join(base, "open")
		}, "is world-writable"},
		{"a 0755 directory under a sticky world-writable parent", func(t *testing.T, base string) (string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "shared", "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, filepath.Join(base, "shared"), 0o777|os.ModeSticky)
			return pathDir, filepath.Join(base, "shared")
		}, "is world-writable"},
		{"a group-writable directory above a link hop's target", func(t *testing.T, base string) (string, string) {
			real := pathRungDir(t, filepath.Join(base, "cellar", "abcd", "1.0"))
			pathStub(t, real)
			pathDir := filepath.Join(base, "home", ".local", "bin")
			pathRungLink(t, filepath.Join(real, "abcd"), filepath.Join(pathDir, "abcd"))
			pathRungChmod(t, filepath.Join(base, "cellar"), 0o775)
			return pathDir, filepath.Join(base, "cellar")
		}, "is writable by its group"},
		{"a world-writable directory above a link hop's directory", func(t *testing.T, base string) (string, string) {
			real := pathRungDir(t, filepath.Join(base, "store"))
			pathStub(t, real)
			mid := filepath.Join(base, "up", "mid", "abcd")
			pathRungLink(t, filepath.Join(real, "abcd"), mid)
			pathDir := filepath.Join(base, "home", ".local", "bin")
			pathRungLink(t, mid, filepath.Join(pathDir, "abcd"))
			pathRungChmod(t, filepath.Join(base, "up"), 0o777)
			return pathDir, filepath.Join(base, "up")
		}, "is world-writable"},
		{"a world-writable directory above a folder link's target", func(t *testing.T, base string) (string, string) {
			store := pathRungDir(t, filepath.Join(base, "open", "store", "bin"))
			pathStub(t, store)
			pathRungLink(t, filepath.Join(base, "open", "store"), filepath.Join(base, "home", ".local"))
			pathRungChmod(t, filepath.Join(base, "open"), 0o777)
			return filepath.Join(base, "home", ".local", "bin"), filepath.Join(base, "open")
		}, "is world-writable"},
		{"a world-writable directory holding a folder link", func(t *testing.T, base string) (string, string) {
			pathStub(t, pathRungDir(t, filepath.Join(base, "clean", "bin")))
			pathRungLink(t, filepath.Join(base, "clean"), filepath.Join(base, "open", "lnk"))
			pathRungChmod(t, filepath.Join(base, "open"), 0o777)
			return filepath.Join(base, "open", "lnk", "bin"), filepath.Join(base, "open")
		}, "is world-writable"},
		{"a group-writable directory holding a folder link reached through another", func(t *testing.T, base string) (string, string) {
			pathStub(t, pathRungDir(t, filepath.Join(base, "real")))
			pathRungLink(t, filepath.Join(base, "real"), filepath.Join(base, "mid", "l2"))
			pathRungLink(t, filepath.Join(base, "mid"), filepath.Join(base, "home", "l1"))
			pathRungChmod(t, filepath.Join(base, "mid"), 0o775)
			return filepath.Join(base, "home", "l1", "l2"), filepath.Join(base, "mid")
		}, "is writable by its group"},
		{"a group-writable directory holding a link in a folder link's target", func(t *testing.T, base string) (string, string) {
			pathStub(t, pathRungDir(t, filepath.Join(base, "y", "n", "bin")))
			pathRungLink(t, filepath.Join(base, "y"), filepath.Join(base, "s", "m"))
			pathRungLink(t, filepath.Join(base, "s", "m", "n"), filepath.Join(base, "home", "l1"))
			pathRungChmod(t, filepath.Join(base, "s"), 0o775)
			return filepath.Join(base, "home", "l1", "bin"), filepath.Join(base, "s")
		}, "is writable by its group"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, h := range binaryHooks {
				t.Run(h.event, func(t *testing.T) {
					pathDir, named := c.arrange(t, t.TempDir())
					root, _, stderr, code := runRecordedPathBinary(t, h, pathDir)
					assertPathBinaryRefused(t, h, root, stderr, code,
						[]string{filepath.Join(pathDir, "abcd")},
						[]string{pathRefusalOnTheWay})
					want := pathRefusalOnTheWay + physical(t, named) + ", " + c.reason
					if !strings.Contains(stderr, want) {
						t.Fatalf("%s did not name the directory that failed (want %q); stderr: %s", h.event, want, stderr)
					}
				})
			}
		})
	}
}

// TestBinaryHooksJudgeTheEntrysDirectoryAndTheBinary: the directory holding
// the entry is held to the group bit as well as the other one, the binary to
// its owner and its group bit, and the links on the way to at most four.
func TestBinaryHooksJudgeTheEntrysDirectoryAndTheBinary(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(t *testing.T, base string) (pathDir string)
		reason  string
	}{
		{"a group-writable directory holding the entry", func(t *testing.T, base string) string {
			pathDir := pathRungDir(t, filepath.Join(base, "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, pathDir, 0o775)
			return pathDir
		}, pathRefusalGroupDirectory},
		{"a group-writable binary", func(t *testing.T, base string) string {
			pathDir := pathRungDir(t, filepath.Join(base, "bin"))
			pathStub(t, pathDir)
			if err := os.Chmod(filepath.Join(pathDir, "abcd"), 0o775); err != nil {
				t.Fatal(err)
			}
			return pathDir
		}, pathRefusalGroupBinary},
		{"a group-writable binary a link leads to", func(t *testing.T, base string) string {
			real := pathRungDir(t, filepath.Join(base, "store"))
			pathStub(t, real)
			if err := os.Chmod(filepath.Join(real, "abcd"), 0o775); err != nil {
				t.Fatal(err)
			}
			pathDir := filepath.Join(base, "bin")
			pathRungLink(t, filepath.Join(real, "abcd"), filepath.Join(pathDir, "abcd"))
			return pathDir
		}, pathRefusalGroupBinary},
		{"a chain of five links", func(t *testing.T, base string) string {
			prev := filepath.Join(pathRungDir(t, filepath.Join(base, "real")), "abcd")
			pathStub(t, filepath.Dir(prev))
			for _, hop := range []string{"h1", "h2", "h3", "h4", "h5"} {
				link := filepath.Join(base, hop, "abcd")
				pathRungLink(t, prev, link)
				prev = link
			}
			return filepath.Dir(prev)
		}, pathRefusalTooManyLinks},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, h := range binaryHooks {
				t.Run(h.event, func(t *testing.T) {
					pathDir := c.arrange(t, t.TempDir())
					root, _, stderr, code := runRecordedPathBinary(t, h, pathDir)
					assertPathBinaryRefused(t, h, root, stderr, code,
						[]string{filepath.Join(pathDir, "abcd")},
						[]string{c.reason})
				})
			}
		})
	}
}

// TestBinaryHooksTakeDirectoriesRootOwnsButNotABinaryItOwns: the owner rule
// through root-owned and own-owned files, since a test cannot make a file
// another account owns without being root. A link to the system's /bin/sh
// passes every directory on its way, each owned by root, and reaches the
// binary, which is refused because the binary must be your own; the clean
// installs in TestBinaryHooksRunARecordedPathBinaryThroughCleanDirectories
// are your own throughout and run.
func TestBinaryHooksTakeDirectoriesRootOwnsButNotABinaryItOwns(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("run as root, the system's /bin/sh is the caller's own")
	}
	for _, h := range binaryHooks {
		t.Run(h.event, func(t *testing.T) {
			pathDir := filepath.Join(t.TempDir(), "bin")
			pathRungLink(t, "/bin/sh", filepath.Join(pathDir, "abcd"))
			root, _, stderr, code := runRecordedPathBinary(t, h, pathDir)
			assertPathBinaryRefused(t, h, root, stderr, code,
				[]string{filepath.Join(pathDir, "abcd")},
				[]string{pathRefusalBinaryOwner})
		})
	}
}

// TestBinaryHooksRefuseADirectoryAnotherAccountOwns: a directory above a link
// hop's target that an account other than you and root owns is refused, and
// named. Only root can give a test's directory another owner, so the test
// runs only as root; the owner reading itself is also covered as root-owned
// against own-owned (TestBinaryHooksTakeDirectoriesRootOwnsButNotABinaryItOwns).
func TestBinaryHooksRefuseADirectoryAnotherAccountOwns(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("giving a directory another owner needs root")
	}
	for _, h := range binaryHooks {
		t.Run(h.event, func(t *testing.T) {
			base := t.TempDir()
			real := pathRungDir(t, filepath.Join(base, "opt", "abcd"))
			pathStub(t, real)
			pathDir := filepath.Join(base, "bin")
			pathRungLink(t, filepath.Join(real, "abcd"), filepath.Join(pathDir, "abcd"))
			if err := os.Lchown(filepath.Join(base, "opt"), 65534, 65534); err != nil {
				t.Skipf("could not give the directory another owner: %v", err)
			}
			root, _, stderr, code := runRecordedPathBinary(t, h, pathDir)
			assertPathBinaryRefused(t, h, root, stderr, code,
				[]string{filepath.Join(pathDir, "abcd")},
				[]string{pathRefusalOnTheWay})
			want := pathRefusalOnTheWay + physical(t, filepath.Join(base, "opt")) + ", is not owned by you or root"
			if !strings.Contains(stderr, want) {
				t.Fatalf("%s did not name the directory another account owns (want %q); stderr: %s", h.event, want, stderr)
			}
		})
	}
}

// TestBinaryHooksRunARecordedPathBinaryThroughCleanDirectories: the documented
// install still runs, as a file and through links, up to four of them,
// relative ones included, when every directory on the way is yours or root's
// and writable by no one else.
func TestBinaryHooksRunARecordedPathBinaryThroughCleanDirectories(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(t *testing.T, base string) (pathDir string)
	}{
		{"the binary itself", func(t *testing.T, base string) string {
			pathDir := pathRungDir(t, filepath.Join(base, "home", ".local", "bin"))
			pathStub(t, pathDir)
			return pathDir
		}},
		{"a relative link", func(t *testing.T, base string) string {
			pathStub(t, pathRungDir(t, filepath.Join(base, "home", ".local", "share", "abcd")))
			pathDir := filepath.Join(base, "home", ".local", "bin")
			pathRungLink(t, filepath.Join("..", "share", "abcd", "abcd"), filepath.Join(pathDir, "abcd"))
			return pathDir
		}},
		{"a folder link", func(t *testing.T, base string) string {
			pathStub(t, pathRungDir(t, filepath.Join(base, "store", "bin")))
			pathRungLink(t, filepath.Join(base, "store"), filepath.Join(base, "home", ".local"))
			return filepath.Join(base, "home", ".local", "bin")
		}},
		{"a chain of four links", func(t *testing.T, base string) string {
			prev := filepath.Join(pathRungDir(t, filepath.Join(base, "real")), "abcd")
			pathStub(t, filepath.Dir(prev))
			for _, hop := range []string{"h1", "h2", "h3", "h4"} {
				link := filepath.Join(base, hop, "abcd")
				pathRungLink(t, prev, link)
				prev = link
			}
			return filepath.Dir(prev)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, h := range binaryHooks {
				t.Run(h.event, func(t *testing.T) {
					pathDir := c.arrange(t, t.TempDir())
					root, stdout, stderr, code := runRecordedPathBinary(t, h, pathDir)
					if strings.Contains(stderr, "ignoring the abcd found on PATH") {
						t.Fatalf("%s refused a recorded abcd reached through clean directories; stderr: %s", h.event, stderr)
					}
					if log := callLog(t, filepath.Join(root, "calls.log")); !strings.Contains(log, h.verb) {
						t.Fatalf("%s did not run the recorded abcd: calls %q, stdout %q, stderr %q, code %d", h.event, log, stdout, stderr, code)
					}
				})
			}
		})
	}
}

// TestBinaryHooksRunThePathTheyWalked: a recorded PATH abcd reached through
// links runs as the file the walk ended on, its directory as the walk read it,
// every link resolved, and its own name, not as the spelling PATH gave. The stub records the path it
// was started by.
func TestBinaryHooksRunThePathTheyWalked(t *testing.T) {
	const argv0Stub = "#!/bin/sh\ncat >/dev/null\nprintf '%s\\n' \"$0\" >> \"$ABCD_CALLS.argv0\"\nprintf '%s %s\\n' \"$1\" \"$2\" >> \"$ABCD_CALLS\"\nexit 0\n"
	cases := []struct {
		name string
		// arrange returns the PATH directory and the binary the walk ends on.
		arrange func(t *testing.T, base string) (pathDir, walked string)
	}{
		{"a relative file link", func(t *testing.T, base string) (string, string) {
			real := pathRungDir(t, filepath.Join(base, "home", ".local", "share", "abcd"))
			pathDir := filepath.Join(base, "home", ".local", "bin")
			pathRungLink(t, filepath.Join("..", "share", "abcd", "abcd"), filepath.Join(pathDir, "abcd"))
			return pathDir, filepath.Join(real, "abcd")
		}},
		{"a folder link", func(t *testing.T, base string) (string, string) {
			real := pathRungDir(t, filepath.Join(base, "store", "bin"))
			pathRungLink(t, filepath.Join(base, "store"), filepath.Join(base, "home", ".local"))
			return filepath.Join(base, "home", ".local", "bin"), filepath.Join(real, "abcd")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, h := range binaryHooks {
				t.Run(h.event, func(t *testing.T) {
					pathDir, walked := c.arrange(t, t.TempDir())
					if err := os.WriteFile(walked, []byte(argv0Stub), 0o755); err != nil {
						t.Fatal(err)
					}
					root, stdout, stderr, code := runRecordedPathBinary(t, h, pathDir)
					if log := callLog(t, filepath.Join(root, "calls.log")); !strings.Contains(log, h.verb) {
						t.Fatalf("%s did not run the recorded abcd: calls %q, stdout %q, stderr %q, code %d", h.event, log, stdout, stderr, code)
					}
					log := strings.TrimRight(callLog(t, filepath.Join(root, "calls.log.argv0")), "\n")
					want := physical(t, walked)
					if log == "" {
						t.Fatalf("%s left no record of the path it ran", h.event)
					}
					for _, got := range strings.Split(log, "\n") {
						if got != want {
							t.Fatalf("%s ran %q, want the path it walked, %q; PATH gave %q", h.event, got, want, filepath.Join(pathDir, "abcd"))
						}
					}
				})
			}
		})
	}
}

// TestBinaryHooksSanitiseANewlineInADirectoryTheyName: the directory a
// refusal names is flattened before it is printed, as the binary's path is,
// so a directory name carrying a newline cannot make a second stderr line.
// A directory whose path holds a newline, with its owner and mode bits
// passing, is refused unexamined, as the status line refuses it, so here the
// entry's own directory is refused before the one above it is reached; the
// refusal is one line, with the path flattened.
func TestBinaryHooksSanitiseANewlineInADirectoryTheyName(t *testing.T) {
	for _, h := range binaryHooks {
		t.Run(h.event, func(t *testing.T) {
			base := t.TempDir()
			odd := filepath.Join(base, "first\nsecond part")
			pathDir := pathRungDir(t, filepath.Join(odd, "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, odd, 0o775)
			_, _, stderr, _ := runRecordedPathBinary(t, h, pathDir)
			ignoring := 0
			for _, line := range strings.Split(stderr, "\n") {
				if strings.HasPrefix(line, "abcd: ignoring") {
					ignoring++
				}
				if strings.HasPrefix(line, "second part") {
					t.Fatalf("the directory's name was printed on more than one line: %q", stderr)
				}
			}
			if ignoring != 1 || !strings.Contains(stderr, pathRefusalUnreadDirectory) || !strings.Contains(stderr, "firstsecond part") {
				t.Fatalf("want exactly one ignoring line refusing the directory unexamined, its path flattened, got %d in %q", ignoring, stderr)
			}
		})
	}
	// The entry's own directory is clean and the newline sits in the path of
	// the directory a folder link on the way leads to, the directory the link
	// target lies in, which is refused unexamined and named, flattened, on
	// every platform.
	for _, h := range binaryHooks {
		t.Run(h.event+" through a folder link", func(t *testing.T) {
			base := t.TempDir()
			odd := filepath.Join(base, "first\nsecond part")
			real := pathRungDir(t, filepath.Join(odd, "bin"))
			pathStub(t, real)
			pathRungChmod(t, odd, 0o775)
			pathRungLink(t, odd, filepath.Join(base, "lnk"))
			pathDir := pathRungDir(t, filepath.Join(base, "clean", "bin"))
			pathRungLink(t, filepath.Join(base, "lnk", "bin", "abcd"), filepath.Join(pathDir, "abcd"))
			_, _, stderr, _ := runRecordedPathBinary(t, h, pathDir)
			ignoring := 0
			for _, line := range strings.Split(stderr, "\n") {
				if strings.HasPrefix(line, "abcd: ignoring") {
					ignoring++
				}
				if strings.HasPrefix(line, "second part") {
					t.Fatalf("the directory's name was printed on more than one line: %q", stderr)
				}
			}
			want := pathRefusalOnTheWay + strings.ReplaceAll(physical(t, real), "\n", "") + ", could not be examined"
			if ignoring != 1 || !strings.Contains(stderr, want) {
				t.Fatalf("want exactly one ignoring line naming the directory flattened (%q), got %d in %q", want, ignoring, stderr)
			}
		})
	}
}

// TestBinaryHooksRefuseAFolderLinkInsideTheWorkingTree: a folder link the
// working tree holds is the project's to repoint, wherever it leads, so a
// PATH abcd reached through one is refused, naming the directory in the tree.
func TestBinaryHooksRefuseAFolderLinkInsideTheWorkingTree(t *testing.T) {
	for _, h := range binaryHooks {
		t.Run(h.event, func(t *testing.T) {
			clean := t.TempDir()
			pathStub(t, pathRungDir(t, filepath.Join(clean, "bin")))
			work := t.TempDir()
			pathRungLink(t, clean, filepath.Join(work, "lnk"))
			pathDir := filepath.Join(work, "lnk", "bin")
			root, _, stderr, code := runRecordedPathBinaryIn(t, h, pathDir, work)
			assertPathBinaryRefused(t, h, root, stderr, code,
				[]string{filepath.Join(pathDir, "abcd")},
				[]string{pathRefusalOnTheWay})
			if want := pathRefusalOnTheWay + physical(t, work) + pathRefusalInTheTree; !strings.Contains(stderr, want) {
				t.Fatalf("%s did not name the directory in the working tree (want %q); stderr: %s", h.event, want, stderr)
			}
		})
	}
}

// TestBinaryHooksRefuseALinkLeadingInsideTheWorkingTree: a file link outside
// the working tree that leads to a binary inside it is refused at that hop,
// so the project's own file never runs as the hooks.
func TestBinaryHooksRefuseALinkLeadingInsideTheWorkingTree(t *testing.T) {
	for _, h := range binaryHooks {
		t.Run(h.event, func(t *testing.T) {
			work := t.TempDir()
			inside := pathRungDir(t, filepath.Join(work, "bin"))
			pathStub(t, inside)
			pathDir := filepath.Join(t.TempDir(), "home", ".local", "bin")
			pathRungLink(t, filepath.Join(inside, "abcd"), filepath.Join(pathDir, "abcd"))
			root, _, stderr, code := runRecordedPathBinaryIn(t, h, pathDir, work)
			assertPathBinaryRefused(t, h, root, stderr, code,
				[]string{filepath.Join(pathDir, "abcd")},
				[]string{pathRefusalLinkIntoTheTree})
		})
	}
}

// TestBinaryHooksReadDotsAsTheStatusLineDoes: a "." in the path PATH gives is
// passed over and a ".." leaves the directory the walk stands in, as the
// system reads them, so such an entry still runs; but a ".." straight after a
// folder link whose target does not lie beside it is read by the system from
// where the link leads and by a reader of the path from where it sits, and is
// refused, as the status-line trust check refuses it.
func TestBinaryHooksReadDotsAsTheStatusLineDoes(t *testing.T) {
	t.Run("a dot and a dot-dot after a real directory run", func(t *testing.T) {
		for _, h := range binaryHooks {
			t.Run(h.event, func(t *testing.T) {
				base := t.TempDir()
				pathStub(t, pathRungDir(t, filepath.Join(base, "home", ".local", "bin")))
				pathDir := base + "/home/./.local/../.local/bin"
				root, stdout, stderr, code := runRecordedPathBinary(t, h, pathDir)
				if log := callLog(t, filepath.Join(root, "calls.log")); !strings.Contains(log, h.verb) {
					t.Fatalf("%s did not run the recorded abcd: calls %q, stdout %q, stderr %q, code %d", h.event, log, stdout, stderr, code)
				}
			})
		}
	})
	t.Run("a dot-dot straight after a folder link that leads elsewhere is refused", func(t *testing.T) {
		for _, h := range binaryHooks {
			t.Run(h.event, func(t *testing.T) {
				base := t.TempDir()
				pathStub(t, pathRungDir(t, filepath.Join(base, "else", "bin")))
				pathRungDir(t, filepath.Join(base, "else", "sub"))
				pathRungLink(t, filepath.Join(base, "else", "sub"), filepath.Join(base, "home", "d"))
				pathDir := base + "/home/d/../bin"
				root, _, stderr, code := runRecordedPathBinary(t, h, pathDir)
				assertPathBinaryRefused(t, h, root, stderr, code,
					[]string{pathDir + "/abcd"},
					[]string{"its directory could not be resolved"})
			})
		}
	})
}

// TestBinaryHooksNameAChmodForAModeTheyRefuse: a directory or binary refused
// for its group or other write bit is named with the command that clears it,
// since re-running the install leaves an existing folder's mode as it is; a
// refusal no chmod clears names none. A path holding a character the shell
// reads specially is quoted, so the command can be pasted as it stands.
func TestBinaryHooksNameAChmodForAModeTheyRefuse(t *testing.T) {
	cases := []struct {
		name string
		// arrange returns the PATH directory, the working directory, and the
		// path the remedy names ("" for none).
		arrange func(t *testing.T, base string) (pathDir, work, named string)
		// quoted is the path as the remedy spells it, from the physical path
		// named; nil leaves it as it is.
		quoted func(string) string
	}{
		{"a group-writable directory holding the entry", func(t *testing.T, base string) (string, string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, pathDir, 0o775)
			return pathDir, t.TempDir(), pathDir
		}, nil},
		{"a world-writable directory above the entry", func(t *testing.T, base string) (string, string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "open", "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, filepath.Join(base, "open"), 0o777)
			return pathDir, t.TempDir(), filepath.Join(base, "open")
		}, nil},
		{"a group-writable binary", func(t *testing.T, base string) (string, string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "bin"))
			pathStub(t, pathDir)
			if err := os.Chmod(filepath.Join(pathDir, "abcd"), 0o775); err != nil {
				t.Fatal(err)
			}
			return pathDir, t.TempDir(), filepath.Join(pathDir, "abcd")
		}, nil},
		{"a binary inside the working tree", func(t *testing.T, base string) (string, string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "bin"))
			pathStub(t, pathDir)
			return pathDir, base, ""
		}, nil},
		{"a group-writable directory whose name holds a space", func(t *testing.T, base string) (string, string, string) {
			dir := pathRungDir(t, filepath.Join(base, "My Tools"))
			pathDir := pathRungDir(t, filepath.Join(dir, "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, dir, 0o775)
			return pathDir, t.TempDir(), dir
		}, func(p string) string { return "'" + p + "'" }},
		{"a group-writable directory whose name holds a quote", func(t *testing.T, base string) (string, string, string) {
			dir := pathRungDir(t, filepath.Join(base, "it's"))
			pathDir := pathRungDir(t, filepath.Join(dir, "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, dir, 0o775)
			return pathDir, t.TempDir(), dir
		}, func(p string) string { return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, h := range binaryHooks {
				t.Run(h.event, func(t *testing.T) {
					pathDir, work, named := c.arrange(t, t.TempDir())
					root, _, stderr, code := runRecordedPathBinaryIn(t, h, pathDir, work)
					if log := callLog(t, filepath.Join(root, "calls.log")); log != "" || code == 0 {
						t.Fatalf("%s ran the refused abcd: calls %q, code %d, stderr %s", h.event, log, code, stderr)
					}
					if named == "" {
						if strings.Contains(stderr, "chmod") {
							t.Fatalf("%s named a chmod for a refusal no chmod clears; stderr: %s", h.event, stderr)
						}
						return
					}
					spelled := physical(t, named)
					if c.quoted != nil {
						spelled = c.quoted(spelled)
					}
					want := "`chmod go-w " + spelled + "`"
					if !strings.Contains(stderr, want) {
						t.Fatalf("%s did not name the command that clears the mode (want %q); stderr: %s", h.event, want, stderr)
					}
				})
			}
		})
	}
}

// TestBinaryHooksQuoteAPathUnderTheHomeAfterItsTilde: a directory under the
// home is named from ~/, and the rest of its path is quoted when it holds a
// character the shell reads specially, the ~/ kept outside the quotes so the
// shell still expands it.
func TestBinaryHooksQuoteAPathUnderTheHomeAfterItsTilde(t *testing.T) {
	for _, h := range binaryHooks {
		t.Run(h.event, func(t *testing.T) {
			home := physical(t, t.TempDir())
			dir := pathRungDir(t, filepath.Join(home, "My Tools"))
			pathDir := pathRungDir(t, filepath.Join(dir, "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, dir, 0o775)
			writeHookPathEntry(t, home, pathDir+"/abcd")
			root := hookRoot(t, failingBootstrap, false)
			_, stderr, code := hookRunHome(t, h.event, root, pathDir, t.TempDir(), home)
			if log := callLog(t, filepath.Join(root, "calls.log")); log != "" || code == 0 {
				t.Fatalf("%s ran the refused abcd: calls %q, code %d, stderr %s", h.event, log, code, stderr)
			}
			if want := "`chmod go-w ~/'My Tools'`"; !strings.Contains(stderr, want) {
				t.Fatalf("%s did not quote the path after its tilde (want %q); stderr: %s", h.event, want, stderr)
			}
		})
	}
}

// TestBinaryHooksShortenALinkedHome: a home reached through a link is
// shortened to ~ in a refusal through its resolved spelling too, since the
// walk names directories by their physical paths.
func TestBinaryHooksShortenALinkedHome(t *testing.T) {
	for _, h := range binaryHooks {
		t.Run(h.event, func(t *testing.T) {
			home := physical(t, t.TempDir())
			link := filepath.Join(t.TempDir(), "home")
			if err := os.Symlink(home, link); err != nil {
				t.Fatal(err)
			}
			dir := pathRungDir(t, filepath.Join(home, "My Tools"))
			pathDir := pathRungDir(t, filepath.Join(dir, "bin"))
			pathStub(t, pathDir)
			pathRungChmod(t, dir, 0o775)
			writeHookPathEntry(t, link, pathDir+"/abcd")
			root := hookRoot(t, failingBootstrap, false)
			_, stderr, code := hookRunHome(t, h.event, root, pathDir, t.TempDir(), link)
			if log := callLog(t, filepath.Join(root, "calls.log")); log != "" || code == 0 {
				t.Fatalf("%s ran the refused abcd: calls %q, code %d, stderr %s", h.event, log, code, stderr)
			}
			if want := "`chmod go-w ~/'My Tools'`"; !strings.Contains(stderr, want) {
				t.Fatalf("%s did not shorten the linked home (want %q); stderr: %s", h.event, want, stderr)
			}
		})
	}
}

// TestBinaryHooksShareOnePathRung: every shim that falls back to a PATH abcd
// judges it with the same text, and runs the path it walked, so a change to
// the rung reaches all of them.
func TestBinaryHooksShareOnePathRung(t *testing.T) {
	dir := filepath.Dir(hooksManifest(t))
	scripts, err := filepath.Glob(filepath.Join(dir, "*.sh"))
	if err != nil {
		t.Fatal(err)
	}
	const begin, end = "c=$(command -v abcd", `else g="$zf";`
	var first, firstName string
	n := 0
	for _, s := range scripts {
		data, err := os.ReadFile(s)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		i := strings.Index(text, begin)
		if i < 0 {
			continue
		}
		j := strings.Index(text[i:], end)
		if j < 0 {
			t.Fatalf("%s has a PATH rung that does not run the path it walked (%q)", filepath.Base(s), end)
		}
		rung := text[i : i+j+len(end)]
		n++
		if first == "" {
			first, firstName = rung, filepath.Base(s)
			continue
		}
		if rung != first {
			t.Errorf("%s judges a PATH abcd differently from %s", filepath.Base(s), firstName)
		}
	}
	if n != len(binaryHooks) {
		t.Fatalf("%d shims carry a PATH rung, want one per binary hook (%d)", n, len(binaryHooks))
	}
}
