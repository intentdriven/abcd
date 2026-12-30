package checklist_test

import (
	"context"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// late_note_test.go — a list already read is answered though git does not
// answer in time about the files on record (iss-2612241040232726).

func TestAReadKeepsItsListWhenTheRecordIsLate(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	onRecord(t, root, "differed", "checklist.kept-20260101T000000Z.json")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	waitFor := endingAtTheRecord(t, cancel, true)
	finished := make(chan struct{})
	var res checklist.Result
	go func() {
		defer close(finished)
		res = checklist.ReadContext(ctx, root)
	}()
	waitFor(finished)
	if res.Source != checklist.FromFile {
		t.Fatalf("the list was dropped: %s %q", res.Source, res.Reason)
	}
	wantIDs(t, "the list", res.Checklist, idsOf(sample())...)
}
