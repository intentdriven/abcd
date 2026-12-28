package checklist_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/adapter/scanner/augmenttest"
	"github.com/intentdriven/abcd/internal/core/checklist"
)

// passing_fault_test.go — a file that the read could not use, or that changed
// after it, and that reads whole when the write comes to replace it
// (iss-2612241040232726). The change function runs between the two, so it is
// where each test lets the fault pass.

// heal builds the change that writes data at rel and then adds one entry to
// the list it was handed.
func heal(t *testing.T, root, rel string, data []byte) func(checklist.Result) (checklist.Checklist, error) {
	return func(res checklist.Result) (checklist.Checklist, error) {
		plant(t, abs(root, rel), data)
		c := res.Checklist
		c.Items = append(c.Items, entry("added", "Added", checklist.Working))
		return c, nil
	}
}

func setAside(t *testing.T, root string) []string {
	t.Helper()
	got, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.unreadable-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAWriteNeverReplacesAListThatReadsMoreThanTheChangeWasBuiltOn(t *testing.T) {
	first := entry("first", "First", checklist.Working)
	saved := listAt("30", first, entry("saved-only", "Saved only", checklist.Working))
	for name, tc := range map[string]struct {
		lay    func(t *testing.T) (root, rel string)
		damage bool
	}{
		"half-written at the read": {func(t *testing.T) (string, string) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("10", first)); err != nil {
				t.Fatal(err)
			}
			return root, liveRel
		}, true},
		"two names, the new one half-written": {func(t *testing.T) (string, string) {
			return unmoved(t, listAt("10", first)), liveRel
		}, true},
		"changed after a clean read": {func(t *testing.T) (string, string) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("10", first)); err != nil {
				t.Fatal(err)
			}
			return root, liveRel
		}, false},
		"the copy changed after a clean read": {func(t *testing.T) (string, string) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("10", first)); err != nil {
				t.Fatal(err)
			}
			return root, mirrorRel
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			root, rel := tc.lay(t)
			if tc.damage {
				plant(t, abs(root, rel), []byte("{"))
			}
			data := marshal(t, saved)
			before := tierFiles(t, root)
			before[filepath.Base(rel)] = string(data)

			_, err := checklist.UpdateKept(root, heal(t, root, rel, data))
			if err == nil {
				t.Fatalf("the write went through; %s holds %s", rel, readFile(t, abs(root, rel)))
			}
			if checklist.Wrote(err) {
				t.Errorf("the refusal says something was written: %v", err)
			}
			if after := tierFiles(t, root); !maps.Equal(before, after) {
				t.Errorf("files changed\nbefore: %q\nafter:  %q\nerror: %v", before, after, err)
			}
			if err := addEntry(root, "added"); err != nil {
				t.Fatalf("the same change again: %v", err)
			}
			wantIDs(t, "after the change again", checklist.Read(root).Checklist, "first", "saved-only", "added")
		})
	}
}

// The file that reads again holds no entry the change lacks, but other values
// for them. The read's finding was on another file, so the write is refused,
// and run again it builds on what the file holds.
func TestAListThatReadsAgainAsAnotherFileRefusesTheWrite(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("10", entry("first", "First", checklist.Working))); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, liveRel), []byte("{"))
	saved := marshal(t, listAt("30", entry("first", "First", checklist.Done)))
	var beside checklist.Beside
	if _, err := checklist.UpdateKept(root, heal(t, root, liveRel, saved), &beside); !errors.Is(err, checklist.ErrChanged) {
		t.Fatalf("the write answered %v, want the refusal of a changed file", err)
	}
	if !bytes.Equal(readFile(t, abs(root, liveRel)), saved) {
		t.Errorf("the saved list was not left as it was")
	}
	if err := addEntry(root, "added"); err != nil {
		t.Fatal(err)
	}
	if got := stateOf(checklist.Read(root).Checklist, "first"); got != checklist.Done {
		t.Errorf("first reads %q, want the saved state", got)
	}
}

// failOver registers, for the test, a scanner augmenter that errors on a text
// holding mark, the first times it meets one, and answers how often it did.
// Each scanner gets its own, as the registered one does.
func failOver(t *testing.T, mark string, times int) *int {
	t.Helper()
	failed := new(int)
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter {
		return &augmenttest.Func{F: func(text, _ string) ([]scanner.Finding, error) {
			if *failed < times && strings.Contains(text, mark) {
				*failed++
				return nil, errors.New("the run did not finish")
			}
			return nil, nil
		}}
	}))
	return failed
}

// onlyTheCopyRecords is a list of one dropped item whose commit, tipA, is in
// the last good copy and nowhere else, with no drop tips' file. moved says the
// list has left its old name.
func onlyTheCopyRecords(t *testing.T, moved bool) string {
	t.Helper()
	root := newRepo(t)
	bare := droppedList(checklist.Dropped, "")
	if !moved {
		plant(t, abs(root, oldRel), marshal(t, bare))
	} else if err := checklist.WriteForTest(root, bare); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, mirrorRel), marshal(t, droppedList(checklist.Dropped, tipA)))
	return root
}

// refusedUnchecked fails unless err is the refusal over the last good copy the
// read could not check, with every file of the tier as it was.
func refusedUnchecked(t *testing.T, root string, before map[string]string, err error) {
	t.Helper()
	if !errors.Is(err, checklist.ErrScannerUnavailable) || checklist.Wrote(err) ||
		!strings.Contains(err.Error(), "checklist.last-good.json could not be checked") {
		t.Errorf("the write = %v, want a refusal naming the copy, with nothing written", err)
	}
	if after := tierFiles(t, root); !maps.Equal(before, after) {
		t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
	}
}

// TestAWriteUnderATransientScanFaultChangesNothing: the scanner errors once,
// on the copy's text. The write is refused, and run again it goes through with
// the copy's commit kept.
func TestAWriteUnderATransientScanFaultChangesNothing(t *testing.T) {
	for name, moved := range map[string]bool{"list still at the old name": false, "list already moved": true} {
		t.Run(name, func(t *testing.T) {
			root := onlyTheCopyRecords(t, moved)
			before := tierFiles(t, root)
			failed := failOver(t, tipA, 1)
			err := rewrite(root)
			if *failed != 1 {
				t.Fatal("the scan of the copy never failed")
			}
			refusedUnchecked(t, root, before, err)
			if err := rewrite(root); err != nil {
				t.Fatalf("the same change again: %v", err)
			}
			if got := tipRead(t, root); got != tipA {
				t.Errorf("the commit reads %q, want %s", got, tipA)
			}
		})
	}
}

// TestACheckThatKeepsFailingIsClearedByMovingTheNamedFileAside: the scanner
// errors on the copy's text every time, so each try is refused over it, until
// a person takes that file out of the way.
func TestACheckThatKeepsFailingIsClearedByMovingTheNamedFileAside(t *testing.T) {
	root := onlyTheCopyRecords(t, true)
	before := tierFiles(t, root)
	failOver(t, tipA, 1<<30)
	for range 2 {
		refusedUnchecked(t, root, before, rewrite(root))
	}
	if err := os.Rename(abs(root, mirrorRel), filepath.Join(t.TempDir(), "moved-aside.json")); err != nil {
		t.Fatal(err)
	}
	if err := rewrite(root); err != nil {
		t.Fatalf("with the named file out of the way: %v", err)
	}
}

// TestASessionStartMovesNothingOverAFileItCouldNotCheck: the move answers with
// the file and the cause, and the next start makes it, commit and all.
func TestASessionStartMovesNothingOverAFileItCouldNotCheck(t *testing.T) {
	root := onlyTheCopyRecords(t, false)
	before := tierFiles(t, root)
	failed := failOver(t, tipA, 1)
	_, err := checklist.Protect(context.Background(), root)
	if *failed != 1 {
		t.Fatal("the scan of the copy never failed")
	}
	var open *checklist.OpenError
	if !errors.As(err, &open) || open.File != "checklist.last-good.json" ||
		!strings.Contains(open.Why, "could not be checked for secrets") {
		t.Errorf("Protect = %v, want the list left where it is over the copy", err)
	}
	if after := tierFiles(t, root); !maps.Equal(before, after) {
		t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
	}
	if _, err := checklist.Protect(context.Background(), root); err != nil || !blocked(root) {
		t.Fatalf("the next start: %v; blocked %v", err, blocked(root))
	}
	if got := tipRead(t, root); got != tipA {
		t.Errorf("the commit reads %q, want %s", got, tipA)
	}
}

// TestAWriteUnderATransientReadFaultChangesNothing: one transient cause costs
// the read the copy. No file of the tier changes, and a rerun saves the
// change with the copy's commit still recorded.
func TestAWriteUnderATransientReadFaultChangesNothing(t *testing.T) {
	causes := map[string]struct {
		says string
		lay  func(t *testing.T, root string)
	}{
		"one failed open": {"could not be read", func(t *testing.T, root string) {
			failed := false
			t.Cleanup(checklist.SwapOpenForTest(func(r *os.Root, rel string, flag int, perm os.FileMode) (*os.File, error) {
				if rel == mirrorRel && !failed {
					failed = true
					return nil, &os.PathError{Op: "open", Path: rel, Err: syscall.EMFILE}
				}
				return r.OpenFile(rel, flag, perm)
			}))
		}},
		"a file swapped on every attempt": {"was replaced each time it was read", func(t *testing.T, root string) {
			data := readFile(t, abs(root, mirrorRel))
			// As many replacements as one read makes attempts.
			left := 8
			t.Cleanup(checklist.SwapOpenForTest(func(r *os.Root, rel string, flag int, perm os.FileMode) (*os.File, error) {
				if rel == mirrorRel && left > 0 {
					left--
					plant(t, abs(root, rel+".next"), data)
					if err := os.Rename(abs(root, rel+".next"), abs(root, rel)); err != nil {
						return nil, err
					}
				}
				return r.OpenFile(rel, flag, perm)
			}))
		}},
	}
	for cause, tc := range causes {
		for write, moved := range map[string]bool{"list still at the old name": false, "list already moved": true} {
			t.Run(cause+", "+write, func(t *testing.T) {
				root := onlyTheCopyRecords(t, moved)
				before := tierFiles(t, root)
				tc.lay(t, root)
				err := rewrite(root)
				if !errors.Is(err, checklist.ErrChanged) || checklist.Wrote(err) ||
					!strings.Contains(err.Error(), "checklist.last-good.json "+tc.says) {
					t.Errorf("the write = %v, want a refusal naming the copy, with nothing written", err)
				}
				if after := tierFiles(t, root); !maps.Equal(before, after) {
					t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
				}
				if err := rewrite(root); err != nil {
					t.Fatalf("the same change again: %v", err)
				}
				if got := tipRead(t, root); got != tipA {
					t.Errorf("the commit reads %q, want %s", got, tipA)
				}
			})
		}
	}
}

// TestAWriteUnderALastingCauseSaysWhatTheListLacks: the newer list is at mode
// 000, a lasting cause, so the write goes on from the older copy and renames
// the list. Its notice, in the reader's words, has to name the loss of what
// that file alone had and the way to open it.
func TestAWriteUnderALastingCauseSaysWhatTheListLacks(t *testing.T) {
	first := entry("first", "First", checklist.Working)
	older := listAt("10", first)
	newer := listAt("30", first, entry("only-here", "Only here", checklist.Working))
	for name, tc := range map[string]struct {
		denied string
		lay    func(t *testing.T) string
	}{
		"list still at the old name": {oldRel, func(t *testing.T) string {
			root := unmoved(t, older)
			plant(t, abs(root, oldRel), marshal(t, newer))
			return root
		}},
		"list already moved": {liveRel, func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, older); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, liveRel), marshal(t, newer))
			return root
		}},
	} {
		t.Run(name, func(t *testing.T) {
			root := tc.lay(t)
			p := abs(root, tc.denied)
			// No cleanup puts a mode back at p: after the write the folder may
			// stand there, and a mode-000 file is removed without one.
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := os.ReadFile(p); err == nil {
				t.Skip("this account reads a mode-000 file (root)")
			}
			reason := ""
			kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
				reason = res.Reason
				return res.Checklist, nil
			})
			if err != nil {
				t.Fatalf("the write: %v", err)
			}
			keptName(t, kept)
			if fi, err := os.Lstat(abs(root, oldRel)); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
				t.Errorf("the old name after the write = %v, %v; want the folder at mode 0700", fi, err)
			}
			for _, want := range []string{"is one this account is not permitted to read", "chmod u+r that file instead",
				"a later state only it holds is then not in the list", "done or dropped"} {
				if !strings.Contains(reason, want) {
					t.Errorf("the reason does not say %q: %s", want, reason)
				}
			}
			if ids := idsOf(checklist.Read(root).Checklist); len(ids) != 1 {
				t.Errorf("the list holds %v, want the older copy's one entry", ids)
			}
			if err := os.Chmod(abs(root, kept), 0o600); err != nil {
				t.Fatal(err)
			}
			held, err := checklist.Decode(readFile(t, abs(root, kept)))
			if err != nil {
				t.Fatal(err)
			}
			wantIDs(t, "the file set aside", held, "first", "only-here")
		})
	}
}

// chmodNamed is a chmod a reader's text gives with a file of the tier named.
var chmodNamed = regexp.MustCompile(`chmod (\S+) (?:\.abcd/\.work\.local/)?(checklist[A-Za-z0-9.-]*\.json)`)

// follow does each chmod text names a file for, as it is written, on whatever
// the tier has at that name.
func follow(t *testing.T, root, text string) {
	t.Helper()
	found := chmodNamed.FindAllStringSubmatch(text, -1)
	if len(found) == 0 {
		t.Fatalf("no chmod to follow in: %s", text)
	}
	for _, m := range found {
		p := abs(root, checklist.TierRelPath+"/"+m[2])
		fi, err := os.Lstat(p)
		if err != nil {
			t.Fatalf("%s: %v", m[0], err)
		}
		mode := fi.Mode().Perm()
		switch m[1] {
		case "u+r":
			mode |= 0o400
		case "u+r,go-rwx":
			mode = (mode | 0o400) &^ 0o077
		case "600":
			mode = 0o600
		default:
			t.Fatalf("a mode this test cannot apply: %s", m[0])
		}
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
	}
}

// folderUntouched fails t where the move's folder has lost mode 0700 or its
// note can no longer be opened.
func folderUntouched(t *testing.T, root, after string) {
	t.Helper()
	folder := abs(root, oldRel)
	fi, err := os.Lstat(folder)
	if err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Errorf("after %s the old name = %v, %v; want the folder at mode 0700", after, fi, err)
	}
	if _, err := os.ReadFile(filepath.Join(folder, "the-list-has-moved.txt")); err != nil {
		t.Errorf("after %s the folder cannot be entered: %v", after, err)
	}
}

// reopen gives the move's folder its search bit back at the end, so that a
// failing run can still remove its temporary directory.
func reopen(t *testing.T, root string) {
	t.Cleanup(func() {
		folder := abs(root, oldRel)
		if fi, err := os.Lstat(folder); err == nil && fi.IsDir() {
			_ = os.Chmod(folder, 0o700)
		}
	})
}

// TestAPermissionRemedyIsSafeToFollowAfterTheWrite: a person may read a remedy
// first and act on it only once a write has been made. By then the file has a
// new name and the old one belongs to the move's folder. Every chmod named is
// done as written, the folder is checked after each, and the chmod of the
// write's notice has to open the renamed file.
func TestAPermissionRemedyIsSafeToFollowAfterTheWrite(t *testing.T) {
	first := entry("first", "First", checklist.Working)
	older := listAt("10", first)
	newer := listAt("30", first, entry("only-here", "Only here", checklist.Working))
	for name, moved := range map[string]bool{"list still at the old name": false, "list already moved": true} {
		t.Run(name, func(t *testing.T) {
			var root, denied string
			if moved {
				root, denied = newRepo(t), liveRel
				if err := checklist.WriteForTest(root, older); err != nil {
					t.Fatal(err)
				}
			} else {
				root, denied = unmoved(t, older), oldRel
			}
			p := abs(root, denied)
			plant(t, p, marshal(t, newer))
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := os.ReadFile(p); err == nil {
				t.Skip("this account reads a mode-000 file (root)")
			}
			reopen(t, root)

			// What a read and, before a move, a session start tell a person.
			before := []string{checklist.Read(root).Reason}
			if !moved {
				_, err := checklist.Protect(context.Background(), root)
				var open *checklist.OpenError
				if !errors.As(err, &open) {
					t.Fatalf("Protect = %v, want the list left where it is", err)
				}
				before = append(before, open.Sentence())
			}
			var read checklist.Result
			var beside checklist.Beside
			kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
				read = res
				return res.Checklist, nil
			}, &beside)
			if err != nil {
				t.Fatalf("the write: %v", err)
			}

			for _, text := range before {
				follow(t, root, text)
				folderUntouched(t, root, "the advice given before the write")
			}
			follow(t, root, read.ReasonAfter(beside))
			folderUntouched(t, root, "the advice the write gives")
			held, err := checklist.Decode(readFile(t, abs(root, kept)))
			if err != nil {
				t.Fatal(err)
			}
			wantIDs(t, "the file the advice opened", held, "first", "only-here")
		})
	}
}

// TestASharedModeRemedyIsSafeToFollowAfterTheListMoved: the remedy for a file
// others may read can be acted on late as well. It takes their bits and gives
// the owner the read bit, so it mends the file it is aimed at and, once the
// folder stands at that name, changes nothing.
func TestASharedModeRemedyIsSafeToFollowAfterTheListMoved(t *testing.T) {
	first := entry("first", "First", checklist.Working)
	older := listAt("10", first)
	newer := listAt("30", first, entry("only-here", "Only here", checklist.Working))
	held := func(t *testing.T, root string) []string {
		t.Helper()
		_, err := checklist.Protect(context.Background(), root)
		var open *checklist.OpenError
		if !errors.As(err, &open) {
			t.Fatalf("Protect = %v, want the list left where it is", err)
		}
		return []string{checklist.Read(root).Reason, open.Sentence()}
	}

	t.Run("the list, which a write refuses over", func(t *testing.T) {
		root := unmoved(t, older)
		reopen(t, root)
		// No bit for the owner, so the remedy has to give one as well.
		if err := os.Chmod(abs(root, oldRel), 0o044); err != nil {
			t.Fatal(err)
		}
		texts := held(t, root)
		refused := addEntry(root, "added")
		if !errors.Is(refused, checklist.ErrNotKept) {
			t.Fatalf("the write = %v, want a refusal for the mode", refused)
		}
		texts = append(texts, refused.Error())
		follow(t, root, refused.Error())
		if err := addEntry(root, "added"); err != nil {
			t.Fatalf("the write after doing as the refusal says: %v", err)
		}
		for _, text := range texts {
			follow(t, root, text)
			folderUntouched(t, root, "advice given before the list moved")
		}
	})

	t.Run("the copy, which a write sets aside", func(t *testing.T) {
		root := unmoved(t, older)
		reopen(t, root)
		p := abs(root, mirrorRel)
		plant(t, p, marshal(t, newer))
		if err := os.Chmod(p, 0o644); err != nil {
			t.Fatal(err)
		}
		before := held(t, root)
		var read checklist.Result
		var beside checklist.Beside
		kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
			read = res
			return res.Checklist, nil
		}, &beside)
		if err != nil {
			t.Fatalf("the write: %v", err)
		}
		for _, text := range before {
			follow(t, root, text)
			folderUntouched(t, root, "advice given before the write")
		}
		follow(t, root, read.ReasonAfter(beside))
		folderUntouched(t, root, "the advice the write gives")
		if fi, err := os.Lstat(abs(root, kept)); err != nil || fi.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s = %v, %v; want the file the advice mended to be its owner's alone", kept, fi, err)
		}
		set, err := checklist.Decode(readFile(t, abs(root, kept)))
		if err != nil {
			t.Fatal(err)
		}
		wantIDs(t, "the file set aside", set, "first", "only-here")
	})
}

// A file that was checked and found bad is still set aside by the write that
// replaces it, unchanged.
func TestAWriteStillSetsAsideAFileJudgedBad(t *testing.T) {
	leaking := listAt("10", entry("first", "paste "+token(), checklist.Working))
	for name, bad := range map[string][]byte{"does not decode": []byte("{"), "holds a secret": marshal(t, leaking)} {
		t.Run(name, func(t *testing.T) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("10", entry("first", "First", checklist.Working))); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, mirrorRel), bad)
			kept, err := checklist.UpdateKept(root, keepAsItIs)
			if err != nil || kept == "" {
				t.Fatalf("the write = %q, %v; want the copy set aside", kept, err)
			}
			if !bytes.Equal(readFile(t, abs(root, kept)), bad) {
				t.Errorf("%s does not hold the copy that was replaced", kept)
			}
		})
	}
}

// failingFrom is an opt-in scanner augmenter whose runs fail from the nth on,
// as one that hits its time limit does.
type failingFrom struct {
	nth, runs int
}

func (f *failingFrom) Available() error {
	if f.runs >= f.nth {
		return errors.New("the run did not finish")
	}
	return nil
}

func (f *failingFrom) Scan(string, string) []scanner.Finding {
	f.runs++
	return nil
}

// TestAScannerFaultAtAnyRunNeverMovesAnUnjudgedList: one session start for
// each run of the scanner a clean start makes, with the scanner failing from
// that run on, moves nothing; a start whose runs all succeed moves the list.
func TestAScannerFaultAtAnyRunNeverMovesAnUnjudgedList(t *testing.T) {
	start := func(t *testing.T, nth int) (root string, before map[string]string, runs int, err error) {
		t.Helper()
		root = unmoved(t, sample())
		before = tierFiles(t, root)
		aug := &failingFrom{nth: nth}
		restore := scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return aug })
		defer restore()
		_, err = checklist.Protect(context.Background(), root)
		return root, before, aug.runs, err
	}
	moved := func(t *testing.T, root string, err error) {
		t.Helper()
		if err != nil || !blocked(root) {
			t.Fatalf("a start with no fault: %v; blocked %v", err, blocked(root))
		}
		if got := setAside(t, root); len(got) != 0 {
			t.Fatalf("set aside: %v", got)
		}
		c, derr := checklist.Decode(readFile(t, abs(root, liveRel)))
		if derr != nil {
			t.Fatal(derr)
		}
		wantIDs(t, "the moved list", c, idsOf(sample())...)
	}

	root, _, clean, err := start(t, 1<<30)
	moved(t, root, err)
	if clean == 0 {
		t.Fatal("a clean start ran no scan")
	}
	for nth := 1; nth <= clean; nth++ {
		t.Run(fmt.Sprintf("run %d fails", nth), func(t *testing.T) {
			root, before, _, err := start(t, nth)
			if after := tierFiles(t, root); err == nil || !maps.Equal(before, after) {
				t.Fatalf("Protect = %v\nbefore: %q\nafter:  %q", err, before, after)
			}
		})
	}
	root, _, _, err = start(t, clean+1)
	moved(t, root, err)
}
