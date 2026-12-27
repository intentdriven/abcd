package checklist_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// failed_record_test.go — a record of what is still to be told that the reader will not take
// (iss-2612241040232726).

// TestARecordThatFailsTheChecksIsKept: the record of what is still to be told
// is one the reader will not take.
func TestARecordThatFailsTheChecksIsKept(t *testing.T) {
	const marker = `{"schema":"abcd/checklist-untold/v1","files":[{"name":"checklist.kept-20260101T000000Z.json",` +
		`"kind":"differed","ids":["an-earlier-one"]}]}`
	record := checklist.UntoldRelPath
	for name, spoil := range map[string]func(t *testing.T, root string){
		"others can read it": func(t *testing.T, root string) {
			if err := os.Chmod(abs(root, record), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"it has a second name": func(t *testing.T, root string) {
			if err := os.Link(abs(root, record), abs(root, "second-name.json")); err != nil {
				t.Fatal(err)
			}
		},
		"it does not decode": func(t *testing.T, root string) {
			plant(t, abs(root, record), []byte(marker[:len(marker)-1]+`,"more":1}`))
		},
	} {
		lay := func(t *testing.T) string {
			root := unmoved(t, listAt("10", entry("x", "X", checklist.Done)))
			plant(t, abs(root, liveRel), marshal(t, listAt("20", entry("x", "X", checklist.Working))))
			plant(t, abs(root, record), []byte(marker))
			spoil(t, root)
			return root
		}
		t.Run(name+"/a write", func(t *testing.T) {
			root := lay(t)
			var beside checklist.Beside
			if _, err := checklist.UpdateKept(root, keepAsItIs, &beside); err != nil {
				t.Fatal(err)
			}
			kept := ""
			for f, data := range tierFiles(t, root) {
				if f != path.Base(record) && strings.Contains(data, "an-earlier-one") {
					kept = f
				}
			}
			if kept == "" || !strings.Contains(beside.Differed(), kept) {
				t.Errorf("the record is kept as %q, and the write says %q", kept, beside.Differed())
			}
		})
		t.Run(name+"/a refused move", func(t *testing.T) {
			root := lay(t)
			before := tierFiles(t, root)
			restore := checklist.SwapStepForTest(func(step string) error {
				if step == "mkdir" {
					return errStop
				}
				return nil
			})
			defer restore()
			if err := checklist.Update(root, keepAsItIs); err == nil {
				t.Fatal("the move was not refused")
			}
			if after := tierFiles(t, root); !maps.Equal(before, after) {
				t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
			}
		})
		t.Run(name+"/told", func(t *testing.T) {
			root := lay(t)
			before := string(readFile(t, abs(root, record)))
			checklist.Told(root, checklist.Beside{Files: []string{checklist.TierRelPath + "/checklist.kept-20261226T000000Z.json"}})
			if data, err := os.ReadFile(abs(root, record)); errors.Is(err, fs.ErrNotExist) || string(data) != before {
				t.Errorf("the record was removed or changed: %q, %v", data, err)
			}
		})
	}
}
