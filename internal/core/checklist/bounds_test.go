package checklist

import (
	"fmt"
	"testing"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
)

// bounds_test.go — two bounds only the package's own values can show.

// The note abcd writes is within the size a read takes, however many files a
// move has still to judge.
func TestTheNoteStaysWithinTheSizeARead(t *testing.T) {
	var files []keptFile
	for i := range 3000 {
		files = append(files, keptFile{Name: fmt.Sprintf("checklist.taken-20260101T000000Z-%d.json", i), Kind: kindTaken})
	}
	data, err := encodeUntold(files, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > maxRecordBytes {
		t.Fatalf("the note is %d bytes, over the %d a read takes", len(data), maxRecordBytes)
	}
	var r untoldRecord
	if err := jsonstrict.Decode(data, &r); err != nil || !r.Older || len(r.Files) == 0 {
		t.Fatalf("the note does not say it left files out: %v, older %v, %d files", err, r.Older, len(r.Files))
	}
	if got, want := r.Files[len(r.Files)-1].Name, files[len(files)-1].Name; got != want {
		t.Errorf("the newest file left the note: %s last, not %s", got, want)
	}
}

// Asking for an entry that is not there leaves the index as large as it was.
func TestLookingForNothingDoesNotGrowTheIndex(t *testing.T) {
	x := indexSpares([]Item{{ID: "first-2", Title: "First"}}, func(it Item) string { return it.Title })
	size := len(x)
	for _, id := range []string{"first", "second", "third"} {
		if i, ok := x.take(id, "Nothing", map[int]bool{}, func(int) bool { return true }); ok {
			t.Fatalf("found %d for what is not there", i)
		}
	}
	if len(x) != size {
		t.Errorf("the index grew from %d keys to %d", size, len(x))
	}
}
