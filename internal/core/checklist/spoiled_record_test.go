package checklist_test

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// spoiled_record_test.go — what a stopped move took from the old name is still
// judged when the record that lists it is one the reader refuses
// (iss-2612241040232726).

// stoppedAfterTaking is a move killed once it has taken the old file, with
// what data answers then in the file it took.
func stoppedAfterTaking(t *testing.T, data func(held checklist.Checklist) checklist.Checklist) (root, taken string) {
	t.Helper()
	held := listAt("10", entry("first", "First", checklist.Working))
	root = unmoved(t, held)
	func() {
		defer holdCollections()()
		defer checklist.SwapStepForTest(func(name string) error {
			if name == "mkdir" {
				plant(t, abs(root, takenRel(t, root)), marshal(t, data(held)))
				panic(killed{name})
			}
			return nil
		})()
		defer func() {
			if _, ok := recover().(killed); !ok {
				t.Fatal("the move was not stopped")
			}
		}()
		_ = rewrite(root)
	}()
	return root, takenRel(t, root)
}

func TestWhatAMoveTookIsJudgedWithoutAReadableRecord(t *testing.T) {
	spoils := map[string]func(t *testing.T, record string){
		"readable by others": func(t *testing.T, record string) { chmod(t, record, 0o644) },
		"under a second name": func(t *testing.T, record string) {
			if err := os.Link(record, record+".bak"); err != nil {
				t.Fatal(err)
			}
		},
		"a folder in its place": func(t *testing.T, record string) {
			if err := os.Remove(record); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(record, 0o700); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, spoil := range spoils {
		t.Run(name+", more than the list holds", func(t *testing.T) {
			root, taken := stoppedAfterTaking(t, func(held checklist.Checklist) checklist.Checklist {
				return listAt("30", held.Items[0], entry("saved-late", "Saved late", checklist.Working))
			})
			spoil(t, abs(root, checklist.UntoldRelPath))
			var beside checklist.Beside
			if err := addEntry(root, "next", &beside); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(abs(root, taken)); err != nil {
				t.Fatalf("%s is gone: %v", taken, err)
			}
			if said := beside.Differed(); !strings.Contains(said, path.Base(taken)) {
				t.Errorf("the write does not name %s: %q", path.Base(taken), said)
			}
		})
		t.Run(name+", all of it in the list", func(t *testing.T) {
			root, taken := stoppedAfterTaking(t, func(held checklist.Checklist) checklist.Checklist { return held })
			spoil(t, abs(root, checklist.UntoldRelPath))
			var beside checklist.Beside
			if err := addEntry(root, "next", &beside); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(abs(root, taken)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s was not judged: %v", taken, err)
			}
		})
	}
}
