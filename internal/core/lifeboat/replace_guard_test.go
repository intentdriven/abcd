package lifeboat

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// dirState reads every entry under dir: a file as its bytes, a folder as its
// name with a slash, a link as where it points.
func dirState(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		switch {
		case d.IsDir():
			out[rel+"/"] = ""
		case d.Type()&os.ModeSymlink != 0:
			to, lerr := os.Readlink(p)
			if lerr != nil {
				return lerr
			}
			out[rel] = "-> " + to
		default:
			data, ferr := os.ReadFile(p)
			if ferr != nil {
				return ferr
			}
			out[rel] = string(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameState(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func putFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// siblings lists what sits beside dest, so a refused pack is seen to leave no
// staging folder and no folder moved aside.
func siblings(t *testing.T, dest string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(dest))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	slices.Sort(out)
	return out
}

// TestPackRefusesToLoseLaterWork: a pack over a lifeboat holding anything the
// pack does not write is refused, names it, and changes nothing
// (iss-2611040555097951).
func TestPackRefusesToLoseLaterWork(t *testing.T) {
	cases := []struct {
		name  string
		after func(t *testing.T, dest string)
		named []string
	}{
		{"press release", func(t *testing.T, dest string) {
			if _, err := ComposePressRelease(dest, nil, okScan); err != nil {
				t.Fatalf("press release: %v", err)
			}
		}, []string{"press-release.json", "press-release.md"}},
		{"principles", func(t *testing.T, dest string) {
			if _, err := SynthesizePrinciples(dest, nil, okScan); err != nil {
				t.Fatalf("principles: %v", err)
			}
		}, []string{"principles.json", "principles.md"}},
		{"review", func(t *testing.T, dest string) {
			if _, err := ReviewLifeboat(dest, t.TempDir(), nil, okScan); err != nil {
				t.Fatalf("review: %v", err)
			}
		}, []string{"review/"}},
		{"lessons", func(t *testing.T, dest string) {
			putFile(t, dest, "graveyard/lessons.json", "{}\n")
			putFile(t, dest, "graveyard/low-confidence/l-1.json", "{}\n")
		}, []string{"graveyard/lessons.json", "graveyard/low-confidence/"}},
		{"older review home", func(t *testing.T, dest string) {
			putFile(t, dest, "audit/oracle-0.json", "{}\n")
		}, []string{"audit/"}},
		{"a file of one's own", func(t *testing.T, dest string) {
			putFile(t, dest, "notes.txt", "mine\n")
		}, []string{"notes.txt"}},
		{"a folder of one's own", func(t *testing.T, dest string) {
			putFile(t, dest, "drafts/a.md", "mine\n")
			putFile(t, dest, "drafts/deeper/b.md", "mine\n")
		}, []string{"drafts/"}},
		{"an empty folder of one's own", func(t *testing.T, dest string) {
			if err := os.Mkdir(filepath.Join(dest, "later"), 0o755); err != nil {
				t.Fatal(err)
			}
		}, []string{"later/"}},
		{"a file of one's own among packed ones", func(t *testing.T, dest string) {
			putFile(t, dest, "docs/adrs/mine.md", "mine\n")
		}, []string{"docs/adrs/mine.md"}},
		{"an edited packed file", func(t *testing.T, dest string) {
			putFile(t, dest, "docs/adrs/0001-example.md", "rewritten by hand\n")
		}, []string{"docs/adrs/0001-example.md"}},
		{"a link", func(t *testing.T, dest string) {
			if err := os.Symlink(t.TempDir(), filepath.Join(dest, "elsewhere")); err != nil {
				t.Skipf("cannot symlink: %v", err)
			}
		}, []string{"elsewhere"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := packFixture(t)
			dest, _ := packInto(t, repo, okScan)
			c.after(t, dest)
			before, beside := dirState(t, dest), siblings(t, dest)

			_, err := Pack(repo, dest, okScan)
			if err == nil {
				t.Fatal("the pack replaced the lifeboat; want a refusal")
			}
			for _, n := range c.named {
				if !strings.Contains(err.Error(), n) {
					t.Errorf("the refusal does not name %q: %v", n, err)
				}
			}
			if !sameState(before, dirState(t, dest)) {
				t.Error("the refused pack changed the lifeboat")
			}
			if got := siblings(t, dest); !slices.Equal(got, beside) {
				t.Errorf("the refused pack left %v beside the lifeboat, want %v", got, beside)
			}
		})
	}
}

// TestPackOverPlainLifeboatGoesOn: a lifeboat holding only what packing writes
// is packed again with no question, also when the source has moved on since, and
// when the file manager has left its own metadata in it.
func TestPackOverPlainLifeboatGoesOn(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	if _, err := Pack(repo, dest, okScan); err != nil {
		t.Fatalf("re-pack over a plain lifeboat: %v", err)
	}

	// The source drops a record and gains another: the old copy goes, unasked.
	if err := os.Remove(filepath.Join(repo, ".abcd", "development", "decisions", "adrs", "0001-example.md")); err != nil {
		t.Fatal(err)
	}
	putFile(t, repo, ".abcd/development/decisions/adrs/0002-next.md", "# 2. Next\n\n## Context\n\nMoved on.\n")
	putFile(t, dest, ".DS_Store", "finder\n")
	putFile(t, dest, "docs/.DS_Store", "finder\n")
	if _, err := Pack(repo, dest, okScan); err != nil {
		t.Fatalf("re-pack after the source moved on: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "docs", "adrs", "0001-example.md")); !os.IsNotExist(err) {
		t.Error("the record the source dropped is still in the lifeboat")
	}
	if _, err := os.Stat(filepath.Join(dest, "docs", "adrs", "0002-next.md")); err != nil {
		t.Errorf("the new record was not packed: %v", err)
	}
}

// TestPackCatchesWorkArrivingBeforeTheSwap: what lands in the lifeboat after the
// first look and before the swap refuses the pack as well, and stays.
func TestPackCatchesWorkArrivingBeforeTheSwap(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	beside := siblings(t, dest)

	beforeSwap = func() { putFile(t, dest, "review/late.json", "{}\n") }
	t.Cleanup(func() { beforeSwap = nil })

	_, err := Pack(repo, dest, okScan)
	if err == nil || !strings.Contains(err.Error(), "review/") {
		t.Fatalf("want a refusal naming review/, got: %v", err)
	}
	if _, serr := os.Stat(filepath.Join(dest, "review", "late.json")); serr != nil {
		t.Errorf("the late file is gone: %v", serr)
	}
	if _, serr := os.Stat(filepath.Join(dest, ProvenanceName)); serr != nil {
		t.Errorf("the old lifeboat was not put back: %v", serr)
	}
	if got := siblings(t, dest); !slices.Equal(got, beside) {
		t.Errorf("the refused pack left %v beside the lifeboat, want %v", got, beside)
	}
}

// refusedAsNotALifeboat holds the second look's refusal of a folder that no
// longer shows abcd produced it, which the replace flag does not lift.
func refusedAsNotALifeboat(t *testing.T, err error) {
	t.Helper()
	var later *LaterWorkError
	if err == nil || errors.As(err, &later) || !strings.Contains(err.Error(), "carries no parseable "+ProvenanceName) {
		t.Fatalf("want the refusal of a folder with no parseable provenance, got: %v", err)
	}
}

// TestPackReplacingRefusesWhenTheProvenanceStopsReading: the flag asks for
// later work to go, not for a folder that no longer shows it is a lifeboat.
func TestPackReplacingRefusesWhenTheProvenanceStopsReading(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, file string){
		"no longer parses": func(t *testing.T, file string) {
			if err := os.WriteFile(file, []byte("not json"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"gone": func(t *testing.T, file string) {
			if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}
		},
		"cannot be read": func(t *testing.T, file string) {
			if os.Getuid() == 0 {
				t.Skip("root reads every file")
			}
			if err := os.Chmod(file, 0o000); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo := packFixture(t)
			dest, _ := packInto(t, repo, okScan)
			putFile(t, dest, "notes.txt", "mine\n")
			beside := siblings(t, dest)
			file := filepath.Join(dest, ProvenanceName)

			// readable lets dirState read a file the case shut, and reports
			// whether it was there to open.
			readable := func() { _ = os.Chmod(file, 0o644) }
			var before map[string]string
			beforeSwap = func() {
				spoil(t, file)
				if fi, err := os.Lstat(file); err == nil && fi.Mode().Perm() == 0 {
					readable()
					before = dirState(t, dest)
					if err := os.Chmod(file, 0o000); err != nil {
						t.Fatal(err)
					}
					return
				}
				before = dirState(t, dest)
			}
			t.Cleanup(func() { beforeSwap = nil; readable() })

			_, err := PackReplacing(repo, dest, okScan)
			refusedAsNotALifeboat(t, err)
			readable()
			if before == nil || !sameState(before, dirState(t, dest)) {
				t.Error("the folder at the destination is not as it stood before the swap")
			}
			if got := siblings(t, dest); !slices.Equal(got, beside) {
				t.Errorf("the refused pack left %v beside the lifeboat, want %v", got, beside)
			}
		})
	}
}

// TestPackKeepsFilesArrivingAtAnEmptyDestination: a destination that held
// nothing at the first look and holds another's files at the swap is not
// replaced, with the flag or without it.
func TestPackKeepsFilesArrivingAtAnEmptyDestination(t *testing.T) {
	calls := map[string]func(string, string, SecretScan, ...ProbeOption) (PackResult, error){
		"Pack":          Pack,
		"PackReplacing": PackReplacing,
	}
	for name, call := range calls {
		for start, exists := range map[string]bool{"an empty folder": true, "nothing": false} {
			t.Run(name+" over "+start, func(t *testing.T) {
				repo := packFixture(t)
				t.Setenv("HOME", t.TempDir())
				dest := filepath.Join(t.TempDir(), "lifeboat")
				if exists {
					if err := os.Mkdir(dest, 0o755); err != nil {
						t.Fatal(err)
					}
				}
				var before map[string]string
				beforeSwap = func() {
					putFile(t, dest, "unrelated.txt", "not abcd's\n")
					putFile(t, dest, "sub/other.txt", "not abcd's either\n")
					before = dirState(t, dest)
				}
				t.Cleanup(func() { beforeSwap = nil })

				_, err := call(repo, dest, okScan)
				refusedAsNotALifeboat(t, err)
				if before == nil || !sameState(before, dirState(t, dest)) {
					t.Error("the files that arrived are not as they were")
				}
				if got, want := siblings(t, dest), []string{"lifeboat"}; !slices.Equal(got, want) {
					t.Errorf("beside the destination: %v, want %v", got, want)
				}
			})
		}
	}
}
