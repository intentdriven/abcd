package checklist_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// old_name_test.go — what stands at the old name when the folder is made is
// kept and named, a link or anything else that is not a file among it
// (iss-2612241040232726).

func TestWhatGivesWayAtTheOldNameIsKeptAndNamed(t *testing.T) {
	// The list beside it reads in each: moved and then its folder taken
	// away, or not yet moved past the copy.
	beside := map[string]func(t *testing.T) string{
		"a moved list": func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, sample()); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(abs(root, oldRel)); err != nil {
				t.Fatal(err)
			}
			return root
		},
		"the copy": func(t *testing.T) string {
			root := newRepo(t)
			plant(t, abs(root, mirrorRel), marshal(t, sample()))
			return root
		},
	}
	things := map[string]struct {
		put  func(path string) error
		kind fs.FileMode
	}{
		"a link":     {func(p string) error { return os.Symlink("elsewhere.json", p) }, fs.ModeSymlink},
		"a FIFO":     {func(p string) error { return syscall.Mkfifo(p, 0o600) }, fs.ModeNamedPipe},
		"a link out": {func(p string) error { return os.Symlink(filepath.Join(p, "..", "..", "..", "out"), p) }, fs.ModeSymlink},
	}
	for list, lay := range beside {
		for thing, tc := range things {
			t.Run(thing+" beside "+list, func(t *testing.T) {
				root := lay(t)
				if err := tc.put(abs(root, oldRel)); err != nil {
					t.Fatal(err)
				}
				was, err := os.Lstat(abs(root, oldRel))
				if err != nil {
					t.Fatal(err)
				}
				var said checklist.Beside
				kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
					return res.Checklist, nil
				}, &said)
				if err != nil {
					t.Fatal(err)
				}
				if !blocked(root) {
					t.Fatal("the old name is not the folder")
				}
				if kept == "" || said.Replaced != oldRel {
					t.Fatalf("nothing is named: kept %q, %+v", kept, said)
				}
				is, err := os.Lstat(abs(root, kept))
				if err != nil {
					t.Fatal(err)
				}
				if is.Mode().Type() != tc.kind || !os.SameFile(was, is) {
					t.Errorf("%s is %v, not what was at the old name", kept, is.Mode())
				}
			})
		}
	}
}
