package cli

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// pathRungACL adds entry to path's access-control list with chmod +a, and
// clears the list when the test ends, so the folder can still be removed.
// It skips where the list cannot be set.
func pathRungACL(t *testing.T, path, entry string) {
	t.Helper()
	if out, err := exec.Command("/bin/chmod", "+a", entry, path).CombinedOutput(); err != nil {
		t.Skipf("could not set %q on %s: %v %s", entry, path, err, out)
	}
	t.Cleanup(func() { _ = exec.Command("/bin/chmod", "-N", path).Run() })
}

// TestBinaryHooksReadAnAccessControlListOnMacOS: on macOS a directory or
// binary on the way to a PATH abcd is refused when its access-control list
// carries an allow entry that lets an account other than its owner write,
// add a file or a folder, or delete one inside it, which its mode bits do
// not show; the refusal names the `chmod -a#` that removes the granting
// entry and the `chmod -N` that clears the whole list. An allow
// entry naming the owner, one that grants only reading, and a deny entry,
// such as the one macOS puts on every home folder, are admitted.
func TestBinaryHooksReadAnAccessControlListOnMacOS(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("access-control lists are read on macOS only")
	}
	me := strings.TrimSpace(func() string {
		out, err := exec.Command("/usr/bin/id", "-un").Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}())
	refused := []struct {
		name string
		// arrange lays the tree out under base and returns the PATH
		// directory and the path the refusal names ("" for the entry's own
		// directory or binary, which are not named by path).
		arrange func(t *testing.T, base string) (pathDir, named string)
		reason  string
		remedy  func(t *testing.T, pathDir, named string) string
	}{
		{"every account may add a file to the directory holding the entry", func(t *testing.T, base string) (string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "bin"))
			pathStub(t, pathDir)
			pathRungACL(t, pathDir, "group:everyone allow add_file")
			return pathDir, ""
		}, pathRefusalACLDirectory, func(t *testing.T, pathDir, _ string) string { return physical(t, pathDir) }},
		{"another account may add and delete in a directory above the entry", func(t *testing.T, base string) (string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "up", "bin"))
			pathStub(t, pathDir)
			pathRungACL(t, filepath.Join(base, "up"), "user:nobody allow add_subdirectory,delete_child")
			return pathDir, filepath.Join(base, "up")
		}, pathRefusalOnTheWay, func(t *testing.T, _, named string) string { return physical(t, named) }},
		{"every account may write the binary", func(t *testing.T, base string) (string, string) {
			pathDir := pathRungDir(t, filepath.Join(base, "bin"))
			pathStub(t, pathDir)
			pathRungACL(t, filepath.Join(pathDir, "abcd"), "group:everyone allow write")
			return pathDir, ""
		}, pathRefusalACLBinary, func(t *testing.T, pathDir, _ string) string { return physical(t, filepath.Join(pathDir, "abcd")) }},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			for _, h := range binaryHooks {
				t.Run(h.event, func(t *testing.T) {
					pathDir, named := c.arrange(t, t.TempDir())
					root, _, stderr, code := runRecordedPathBinary(t, h, pathDir)
					assertPathBinaryRefused(t, h, root, stderr, code,
						[]string{filepath.Join(pathDir, "abcd")},
						[]string{c.reason})
					if named != "" {
						if want := pathRefusalOnTheWay + physical(t, named) + "," + pathRefusalACL; !strings.Contains(stderr, want) {
							t.Fatalf("%s did not name the directory whose list failed (want %q); stderr: %s", h.event, want, stderr)
						}
					}
					shown := c.remedy(t, pathDir, named)
					if want := "`chmod -a# 0 " + shown + "` removes that entry, or `chmod -N " + shown + "` clears its whole list"; !strings.Contains(stderr, want) {
						t.Fatalf("%s did not name the commands that remove the entry and clear the list (want %q); stderr: %s", h.event, want, stderr)
					}
				})
			}
		})
	}
	t.Run("a platform name in the environment does not turn the reading off", func(t *testing.T) {
		for _, h := range binaryHooks {
			t.Run(h.event, func(t *testing.T) {
				base := t.TempDir()
				pathDir := pathRungDir(t, filepath.Join(base, "bin"))
				pathStub(t, pathDir)
				pathRungACL(t, pathDir, "group:everyone allow add_file")
				root := hookRoot(t, failingBootstrap, false)
				home := t.TempDir()
				writeHookPathEntry(t, home, pathDir+"/abcd")
				_, stderr, code := hookRunHomeEnv(t, h.event, root, pathDir, t.TempDir(), home, []string{"zO=Linux"})
				assertPathBinaryRefused(t, h, root, stderr, code,
					[]string{filepath.Join(pathDir, "abcd")},
					[]string{pathRefusalACLDirectory})
			})
		}
	})
	admitted := []struct {
		name  string
		entry string
	}{
		{"an allow entry naming the owner", "user:" + me + " allow add_file,add_subdirectory,delete_child"},
		{"an allow entry that grants only reading", "group:everyone allow list,search,readattr"},
		{"a deny entry", "group:everyone deny delete"},
	}
	for _, c := range admitted {
		t.Run(c.name, func(t *testing.T) {
			for _, h := range binaryHooks {
				t.Run(h.event, func(t *testing.T) {
					base := t.TempDir()
					pathDir := pathRungDir(t, filepath.Join(base, "up", "bin"))
					pathStub(t, pathDir)
					for _, p := range []string{filepath.Join(base, "up"), pathDir, filepath.Join(pathDir, "abcd")} {
						pathRungACL(t, p, c.entry)
					}
					root, stdout, stderr, code := runRecordedPathBinary(t, h, pathDir)
					if strings.Contains(stderr, "ignoring the abcd found on PATH") {
						t.Fatalf("%s refused a binary whose list lets nobody else write; stderr: %s", h.event, stderr)
					}
					if log := callLog(t, filepath.Join(root, "calls.log")); !strings.Contains(log, h.verb) {
						t.Fatalf("%s did not run the recorded abcd: calls %q, stdout %q, stderr %q, code %d", h.event, log, stdout, stderr, code)
					}
				})
			}
		})
	}
}
