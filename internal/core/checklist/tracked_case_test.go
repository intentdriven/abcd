package checklist_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/gittest"
)

// tracked_case_test.go — the question abcd puts to git about the checklist's
// files ignores case. Whether an entry spelt another way is the checklist's own
// file is for the volume to say, so each test asks the volume it runs on.

// foldsCase says the volume under root opens a name by any letter case.
func foldsCase(t *testing.T, root string) bool {
	t.Helper()
	plant(t, filepath.Join(root, "letter-case-probe"), nil)
	_, err := os.Lstat(filepath.Join(root, "LETTER-CASE-PROBE"))
	return err == nil
}

// indexOnly puts an entry in git's index under name, touching no working file.
func indexOnly(t *testing.T, repo *gittest.Repo, name string) {
	t.Helper()
	plant(t, filepath.Join(repo.Root(), "content"), []byte("{}"))
	blob := strings.TrimSpace(repo.Git("hash-object", "-w", "content"))
	repo.Git("update-index", "--add", "--cacheinfo", "100644,"+blob+","+name)
}

// otherCases is each of the checklist's names under another letter case, with
// the working list each is laid beside.
var otherCases = map[string]struct {
	name  string
	moved bool
}{
	"the list":     {".abcd/.work.local/Checklist.Live.json", true},
	"the copy":     {".abcd/.work.local/Checklist.Last-Good.json", true},
	"the old name": {".abcd/.work.local/CHECKLIST.JSON", false},
	"a folder":     {".abcd/.Work.Local/checklist.live.json", true},
}

func TestGitMatchesTheChecklistsNamesInAnyCase(t *testing.T) {
	for what, tc := range otherCases {
		t.Run(what, func(t *testing.T) {
			repo, root := gitCheckout(t, "")
			folds := foldsCase(t, root)
			if tc.moved {
				if err := checklist.WriteForTest(root, sample()); err != nil {
					t.Fatal(err)
				}
			} else {
				plant(t, abs(root, oldRel), marshal(t, sample()))
				plant(t, abs(root, mirrorRel), marshal(t, sample()))
			}
			// Where the volume keeps letter case apart, the entry is a file
			// of its own, and it is there too.
			if !folds {
				if err := os.MkdirAll(filepath.Dir(abs(root, tc.name)), 0o700); err != nil {
					t.Fatal(err)
				}
				plant(t, abs(root, tc.name), []byte("{}"))
			}
			indexOnly(t, repo, tc.name)

			res := checklist.Read(root)
			if !folds {
				if res.Source != checklist.FromFile || res.Warn {
					t.Fatalf("an unrelated tracked file stopped the list: %+v", res)
				}
				if err := addEntry(root, "added"); err != nil {
					t.Fatalf("an unrelated tracked file stopped a write: %v", err)
				}
				return
			}
			if !strings.Contains(res.Reason, "is tracked by git") && !strings.Contains(res.Reason, "tracked") {
				t.Errorf("the read does not say the file is tracked: %+v", res)
			}
			before := tierFiles(t, root)
			if err := addEntry(root, "added"); !errors.Is(err, checklist.ErrTracked) {
				t.Errorf("a write = %v, want ErrTracked", err)
			}
			_, _ = checklist.Protect(context.Background(), root)
			if !maps.Equal(before, tierFiles(t, root)) {
				t.Error("a tracked checklist was changed")
			}
		})
	}
}

// The same against a stood-in volume of each kind, so both answers are judged
// whatever volume the test runs on.
func TestTheVolumesAnswerDecidesATrackedSpelling(t *testing.T) {
	for kind, folds := range map[string]bool{"a volume that folds case": true, "a volume that keeps case apart": false} {
		for what, tc := range otherCases {
			t.Run(what+" on "+kind, func(t *testing.T) {
				repo, root := gitCheckout(t, "")
				if tc.moved {
					if err := checklist.WriteForTest(root, sample()); err != nil {
						t.Fatal(err)
					}
				} else {
					plant(t, abs(root, oldRel), marshal(t, sample()))
					plant(t, abs(root, mirrorRel), marshal(t, sample()))
				}
				indexOnly(t, repo, tc.name)
				asked := 0
				t.Cleanup(checklist.SwapSameNameForTest(func(spelling, name string) bool {
					asked++
					return folds && strings.EqualFold(spelling, name)
				}))

				res := checklist.Read(root)
				if asked == 0 {
					t.Fatal("the volume was not asked")
				}
				before := tierFiles(t, root)
				_, err := checklist.Protect(context.Background(), root)
				if folds {
					// A moved list's old name is a folder, which no
					// session start judges.
					var open *checklist.OpenError
					if !tc.moved && !errors.As(err, &open) {
						t.Errorf("a session start = %v, want an OpenError", err)
					}
					if !strings.Contains(res.Reason, "tracked by git") {
						t.Errorf("the read does not say the file is tracked: %+v", res)
					}
					if err := addEntry(root, "added"); !errors.Is(err, checklist.ErrTracked) {
						t.Errorf("a write = %v, want ErrTracked", err)
					}
					if !maps.Equal(before, tierFiles(t, root)) {
						t.Error("a tracked checklist was changed")
					}
					return
				}
				if err != nil || res.Source != checklist.FromFile || res.Warn {
					t.Fatalf("an unrelated entry stopped the list: %v %+v", err, res)
				}
				if err := addEntry(root, "added"); err != nil {
					t.Fatalf("an unrelated entry stopped a write: %v", err)
				}
			})
		}
	}
}

// The same before any list is there.
func TestGitMatchesNamesInAnyCaseWithNoListYet(t *testing.T) {
	repo, root := gitCheckout(t, "")
	folds := foldsCase(t, root)
	indexOnly(t, repo, otherCases["the list"].name)
	err := addEntry(root, "added")
	if folds != errors.Is(err, checklist.ErrTracked) || (!folds && err != nil) {
		t.Fatalf("the volume folds case %v, and the write = %v", folds, err)
	}
}

// The same for the folders above a checkout root that sits below git's top
// level.
func TestGitMatchesNamesInAnyCaseAboveACheckoutRoot(t *testing.T) {
	repo, root := gitCheckout(t, "projects/one")
	folds := foldsCase(t, root)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	const name = "Projects/one/.abcd/.work.local/checklist.live.json"
	if !folds {
		other := filepath.Join(repo.Root(), filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(other), 0o700); err != nil {
			t.Fatal(err)
		}
		plant(t, other, []byte("{}"))
	}
	indexOnly(t, repo, name)
	err := addEntry(root, "added")
	if folds != errors.Is(err, checklist.ErrTracked) || (!folds && err != nil) {
		t.Fatalf("the volume folds case %v, and the write = %v", folds, err)
	}
}
