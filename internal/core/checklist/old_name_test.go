package checklist_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// A link or a pipe at the list's name, or at its copy's, is not written over
// and lost: the write keeps it under another name and answers which, and a
// write that is refused names it or leaves it where it was.
func TestALinkOrPipeAtAListNameIsSetAsideAndNamed(t *testing.T) {
	plants := map[string]struct {
		lay  func(string) error
		mode fs.FileMode
	}{
		"a link": {func(p string) error { return os.Symlink("elsewhere.json", p) }, fs.ModeSymlink},
		"a pipe": {mkfifo, fs.ModeNamedPipe},
	}
	for what, tc := range plants {
		for _, rel := range []string{liveRel, mirrorRel} {
			for _, unmoved := range []bool{false, true} {
				for _, refused := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s at %s, not yet moved %v, refused %v", what, shortName(rel), unmoved, refused), func(t *testing.T) {
						root := newRepo(t)
						list := marshal(t, listAt("10", open("first", "First")))
						other := liveRel
						if rel == liveRel {
							other = mirrorRel
						}
						plant(t, abs(root, other), list)
						if unmoved {
							plant(t, abs(root, oldRel), list)
						} else if err := os.Mkdir(abs(root, oldRel), 0o700); err != nil {
							t.Fatal(err)
						}
						if err := tc.lay(abs(root, rel)); err != nil {
							t.Fatalf("what the case is about could not be laid: %v", err)
						}
						if refused {
							full := errors.New("no room")
							defer checklist.SwapStepForTest(func(step string) error {
								if step == "write-list" {
									return full
								}
								return nil
							})()
						}
						var beside checklist.Beside
						kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
							c := res.Checklist
							c.Items = append(c.Items, entry("added", "Title of added", checklist.Working))
							return c, nil
						}, &beside)
						if (err != nil) != refused {
							t.Fatalf("the write answered %v", err)
						}
						aside := slices.DeleteFunc(namesIn(t, root), func(n string) bool {
							fi, err := os.Lstat(abs(root, checklist.TierRelPath+"/"+n))
							return err != nil || !strings.HasPrefix(n, "checklist.unreadable-") || fi.Mode().Type() != tc.mode
						})
						if refused && len(aside) == 0 {
							// Taken back: it is where it was.
							if fi, lerr := os.Lstat(abs(root, rel)); lerr != nil || fi.Mode().Type() != tc.mode {
								t.Fatalf("what was at %s is gone: %v\nsaid: %v", rel, namesIn(t, root), err)
							}
							return
						}
						if len(aside) != 1 {
							t.Fatalf("what was there is not kept: %v", namesIn(t, root))
						}
						if refused {
							if !strings.Contains(err.Error(), aside[0]) {
								t.Errorf("the refusal does not name %s: %v", aside[0], err)
							}
							return
						}
						if kept != checklist.TierRelPath+"/"+aside[0] || beside.Replaced != rel {
							t.Errorf("the write answers %q for %q, not %s for %s", kept, beside.Replaced, aside[0], rel)
						}
					})
				}
			}
		}
	}
}

// However many files set aside hold a secret, the sentences about them stay
// short enough to be given to a session, which is what ends their telling.
func TestSecretFilesAreSpokenOfWithinABound(t *testing.T) {
	var names []string
	for i := range 64 {
		names = append(names, fmt.Sprintf("%s/checklist.unreadable-20260101T000000Z-%d.json", checklist.TierRelPath, i+2))
	}
	said := checklist.Beside{Earlier: names, EarlierSecrets: names}.Differed()
	if len(said) > 2000 {
		t.Errorf("%d bytes about 64 files", len(said))
	}
	for _, want := range []string{names[63], "59 more"} {
		if !strings.Contains(said, want) {
			t.Errorf("it does not say %q: %s", want, said)
		}
	}
}
