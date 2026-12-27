package checklist_test

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// tracked_record_test.go — git is asked about the record of untold entries with
// the list's own files (iss-2612241040232726): while git tracks it, it is not
// read, and nothing is written or moved.

func TestATrackedRecordIsNeitherReadNorWritten(t *testing.T) {
	const kept = checklist.TierRelPath + "/checklist.kept-20260101T000000Z.json"
	for name, unmovedLayout := range map[string]bool{"beside a list": false, "beside a list not yet moved": true} {
		t.Run(name, func(t *testing.T) {
			repo, root := gitCheckout(t, "")
			if unmovedLayout {
				plant(t, abs(root, oldRel), marshal(t, sample()))
				plant(t, abs(root, mirrorRel), marshal(t, sample()))
			} else if err := checklist.WriteForTest(root, sample()); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, kept), marshal(t, sample()))
			plant(t, abs(root, checklist.UntoldRelPath),
				recordOf(t, keptEntry{kind: "differed", file: kept, ids: []string{"wrap-the-store"}}))

			// Untracked, the record is what a read ends by saying.
			if res := checklist.Read(root); !strings.Contains(res.Reason, "differed on wrap-the-store") {
				t.Fatalf("the record is not read at all: %s", res.Reason)
			}
			indexOnly(t, repo, checklist.UntoldRelPath)
			before := tierFiles(t, root)

			res := checklist.Read(root)
			if strings.Contains(res.Reason, "differed on") || len(res.Untold.IDs) != 0 {
				t.Errorf("a tracked record was read: %s", res.Reason)
			}
			err := addEntry(root, "added")
			if !errors.Is(err, checklist.ErrTracked) ||
				!strings.Contains(err.Error(), "`git rm --cached -r -f -- ':(top,literal)"+checklist.UntoldRelPath+"'`") {
				t.Errorf("a write = %v, want ErrTracked with a command that untracks the record alone", err)
			}
			_, err = checklist.Protect(context.Background(), root)
			var open *checklist.OpenError
			if unmovedLayout && (!errors.As(err, &open) || open.File != "checklist.untold.json") {
				t.Errorf("a session start = %v, want the record named", err)
			}
			if after := tierFiles(t, root); !maps.Equal(before, after) {
				t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
			}
		})
	}
}
